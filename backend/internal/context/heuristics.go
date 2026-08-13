package context

// heuristics.go implements the deterministic, offline extraction engine.
//
// The engine reads a canonical HistoryEvent stream once and reasons across it:
// user messages state intent and make decisions, tool calls and file changes
// show what was actually done, errors and later corrections show what failed
// and what was fixed, and session markers frame the timeline. The output is a
// DevelopmentContext whose items always carry evidence references to real
// event ids and never invent facts that are not present in the stream.

import (
	"regexp"
	"sort"
	"strconv"
	"strings"

	"threadline/internal/history"
)

// Section identifiers. They match the DevelopmentContext field names and the
// rendered .threadline/context.md headings (docs/architecture.md §6.5).
const (
	sectionIntent              = "intent"
	sectionDecisions           = "decisions"
	sectionDiscoveries         = "discoveries"
	sectionConstraints         = "constraints"
	sectionBugHistory          = "bugHistory"
	sectionRelationships       = "relationships"
	sectionCurrentState        = "currentState"
	sectionUnfinishedWork      = "unfinishedWork"
	sectionUnresolvedQuestions = "unresolvedQuestions"
	sectionNextSteps           = "nextSteps"
)

const (
	maxItemsPerSection = 10
	maxSummaryRunes    = 240
)

// ---------------------------------------------------------------------------
// Cue vocabulary
// ---------------------------------------------------------------------------

var directiveCues = []string{
	"build", "create", "add", "implement", "make", "write", "set up", "setup",
	"support", "ensure", "update", "fix", "start", "migrate", "refactor",
	"integrate", "connect", "wire", "develop", "design", "introduce",
}

// redefCues mark a user message that redefines the goal itself. They are
// intentionally specific: bare "actually"/"instead" usually change a decision,
// not the goal, and must not retire the project intent.
var redefCues = []string{
	"change of plans", "forget about", "forget the", "forget it", "scrap",
	"ignore", "never mind", "rework", "from scratch", "different approach",
	"start over", "instead build", "instead create", "instead make",
	"actually build", "actually make", "new direction", "different plan",
}

// decisionCues mark statements that choose an approach, tool, or direction.
var decisionCues = []string{
	"use", "using", "instead of", "prefer", "will use", "we'll use",
	"i'll use", "i will use", "switch to", "switching to", "switched to",
	"go with", "going with", "stick with", "decided", "decision", "choose",
	"chose", "opting for", "migrate to", "migrating to", "replace", "replacing",
}

// contradictionCues mark messages that reverse an earlier choice.
var contradictionCues = []string{
	"instead", "switch", "don't", "do not", "drop", "remove", "removing",
	"replace", "revert", "stop", "forget", "never mind", "actually", "scrap",
	"change", "no longer", "rather than", "never", "without",
}

var constraintCues = []string{
	"must not", "must", "cannot", "can't", "don't", "do not", "never",
	"only", "keep", "limit", "avoid", "require", "requires", "mandatory",
	"without", "needs to be", "should not", "stick to", "no external",
}

var discoveryCues = []string{
	"found", "discovered", "looks like", "it seems", "is using", "uses",
	"version", "installed", "located", "learned", "turns out", "confirmed",
	"not present", "missing", "configured", "available",
}

var nextStepCues = []string{
	"next", "next step", "up next", "i will", "i'll", "we will", "we'll",
	"plan to", "will start", "going to", "will add", "will implement",
	"will fix", "will create", "will write", "will update", "will build",
	"first i", "then i", "to add", "to implement", "to fix", "to build",
}

var unfinishedCues = []string{
	"still need", "still have", "still to", "remaining", "todo", "todos",
	"left to do", "not done", "not yet", "pending", "outstanding", "yet to",
	"haven't", "missing", "needs to be", "need to add", "need to fix",
	"not finished", "incomplete",
}

var uncertaintyCues = []string{
	"not sure", "not certain", "unsure", "uncertain", "unclear", "maybe",
	"might", "need to check", "need to verify", "i don't know", "i do not know",
	"could be", "probably", "unknown", "need to figure out", "not certain",
	"to be determined", "open question",
}

var fixCues = []string{
	"fixed", "fixed it", "solved", "resolved", "works now", "passing",
	"no longer", "corrected", "resolves", "fixed the", "all green",
}

// hardLimitCues inside error events reveal durable environment constraints.
var hardLimitCues = []string{
	"permission denied", "command not found", "no such file", "out of memory",
	"no space left", "read-only", "unauthorized", "forbidden", "timed out",
	"failed to connect", "requires", "minimum version", "not compatible",
	"unrecognized", "not installed",
}

// ---------------------------------------------------------------------------
// Metadata helpers (adapter contract, docs/architecture.md §8.5)
// ---------------------------------------------------------------------------

func metaString(ev history.HistoryEvent, key string) string {
	if ev.Metadata == nil {
		return ""
	}
	if v, ok := ev.Metadata[key].(string); ok {
		return v
	}
	return ""
}

func metaStrings(ev history.HistoryEvent, key string) []string {
	if ev.Metadata == nil {
		return nil
	}
	raw, ok := ev.Metadata[key].([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(raw))
	for _, v := range raw {
		if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
			out = append(out, strings.TrimSpace(s))
		}
	}
	return out
}

func mMap(m map[string]any, key string) map[string]any {
	if m == nil {
		return nil
	}
	if v, ok := m[key].(map[string]any); ok {
		return v
	}
	return nil
}

func mStr(m map[string]any, key string) string {
	if m == nil {
		return ""
	}
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

func toolName(ev history.HistoryEvent) string { return metaString(ev, "tool") }

// stateInput returns the tool part's state.input map.
func stateInput(ev history.HistoryEvent) map[string]any {
	return mMap(mMap(ev.Metadata, "state"), "input")
}

func stateStatus(ev history.HistoryEvent) string {
	return mStr(mMap(ev.Metadata, "state"), "status")
}

// inputString reads a string from a tool input map, trying common key names.
func inputString(input map[string]any, keys ...string) string {
	for _, k := range keys {
		if v := mStr(input, k); v != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

// ---------------------------------------------------------------------------
// Text helpers
// ---------------------------------------------------------------------------

var filePathRe = regexp.MustCompile(`(?i)([A-Za-z0-9_./~-]+\.(?:go|ts|tsx|js|jsx|py|rs|mod|json|css|scss|html|md|sh|yml|yaml|toml|sql|vue|svelte|java|kt|c|cpp|h|hpp))`)

var installCmdRe = regexp.MustCompile(`(?i)^(?:go get|go install|npm (?:i|install)|npm uninstall|npm remove|yarn add|yarn remove|pnpm add|pnpm remove|pip install|pip uninstall|uv add|cargo add|gem install|brew install)\s+([^;&|]+)`)

var testCmdRe = regexp.MustCompile(`(?i)^(?:go test|go build|npm (?:run )?(?:test|build)|yarn (?:test|build)|pnpm (?:run )?(?:test|build)|pytest|cargo test|make (?:test|check)|gradle (?:test|build)|mvn (?:test|package))`)

var versionCmdRe = regexp.MustCompile(`(?i)(?:^|[^a-z])(?:go version|node --?version|npm --?version|python --?version|python3 --?version|ruby --?version|docker --?version|git --?version|java --?version)($|[^a-z])`)

var entityRe = regexp.MustCompile(`(?i)(?:use|using|switch(?:ing)? to|instead of|go(?:ing)? with|stick with|migrat(?:e|ing) to|replac(?:e|ing)|add(?:ing)?|install(?:ing)?|prefer)\s+([a-z0-9_./@-]+(?:\s+[a-z0-9_./@-]+)?)`)

var negateRe = regexp.MustCompile(`(?i)(?:\bno\b\s+|\bnot\b\s+|instead of\s+|drop(?:ping)?\s+|remov(?:e|ing)\s+|switch(?:ing)? from\s+|stop(?:ped)? using\s+|rather than\s+|forget\s+|without\s+|never\s+|scrap(?:ping)?\s+|revert(?:ing)?\s+|away from\s+|no longer (?:use|using|support)\s+|don'?t (?:use|using)?\s+|do not (?:use|using)?\s+)(?:a |an |the )?`)

var stopwords = map[string]bool{
	"a": true, "an": true, "the": true, "and": true, "or": true, "but": true,
	"in": true, "on": true, "at": true, "with": true, "from": true, "by": true,
	"is": true, "are": true, "was": true, "were": true, "be": true, "been": true,
	"it": true, "this": true, "that": true, "these": true, "those": true,
	"i": true, "we": true, "you": true, "he": true, "she": true, "they": true,
	"me": true, "us": true, "my": true, "our": true, "your": true, "his": true,
	"her": true, "their": true, "them": true, "will": true, "would": true,
	"can": true, "could": true, "should": true, "may": true, "might": true,
	"must": true, "not": true, "no": true, "do": true, "does": true, "did": true,
	"have": true, "has": true, "had": true, "as": true, "so": true, "if": true,
	"then": true, "than": true, "too": true, "very": true, "just": true,
	"about": true, "into": true, "over": true, "under": true, "again": true,
	"more": true, "most": true, "other": true, "some": true, "such": true,
	"only": true, "own": true, "same": true, "off": true, "out": true, "up": true,
	"down": true, "to": true, "of": true, "for": true, "all": true,
	"any": true, "both": true, "each": true, "few": true, "here": true,
	"there": true, "how": true, "what": true, "why": true, "when": true,
	"where": true, "which": true, "who": true, "whom": true, "while": true,
	"because": true, "before": true, "after": true, "during": true, "also": true,
	"ever": true, "every": true, "once": true, "since": true, "still": true,
	"through": true, "until": true, "yet": true, "though": true, "much": true,
}

var genericVerbs = map[string]bool{
	"add": true, "added": true, "use": true, "using": true, "used": true,
	"make": true, "made": true, "create": true, "created": true,
	"remove": true, "removed": true, "removing": true, "set": true, "get": true,
	"put": true, "take": true, "took": true, "see": true, "saw": true, "go": true,
	"run": true, "ran": true, "need": true, "needs": true, "want": true, "wanted": true,
	"like": true, "work": true, "works": true, "working": true, "write": true,
	"wrote": true, "written": true, "read": true, "edit": true, "edited": true,
	"fix": true, "fixed": true, "update": true, "updated": true, "change": true,
	"changed": true, "build": true, "built": true, "do": true, "done": true,
	"give": true, "let": true, "know": true, "think": true, "tell": true, "told": true,
	"ask": true, "asked": true, "call": true, "called": true, "check": true,
	"checked": true, "start": true, "started": true, "end": true, "ended": true,
	"show": true, "shown": true, "find": true, "found": true, "look": true,
	"looked": true, "open": true, "close": true, "closed": true, "install": true,
	"installed": true, "delete": true, "deleted": true, "keep": true, "kept": true,
	"move": true, "moved": true, "copy": true, "copied": true, "paste": true,
	"include": true, "exclude": true, "require": true, "requires": true,
	"ensure": true, "support": true, "handle": true, "implement": true,
	"implemented": true, "design": true, "develop": true, "developed": true,
	"integrate": true, "wire": true, "wired": true, "connect": true, "connected": true,
	"refactor": true, "migrate": true, "migrating": true, "switch": true,
	"switching": true, "switched": true, "choose": true, "chose": true,
	"prefer": true, "preferred": true, "decide": true, "decided": true,
	"stop": true, "stopped": true, "drop": true, "dropped": true, "revert": true,
	"reverted": true, "replace": true, "replaced": true, "replacing": true,
	"say": true, "said": true, "try": true, "tried": true, "test": true,
	"tested": true, "testing": true, "fail": true, "failed": true, "error": true,
	"errors": true, "bug": true, "bugs": true, "issue": true, "issues": true,
	"todo": true, "todos": true, "help": true, "should": true, "would": true,
	"could": true, "will": true, "just": true, "really": true, "actually": true,
	"instead": true, "never": true, "without": true, "rather": true, "than": true,
	"also": true, "then": true, "next": true, "first": true, "last": true,
	"finally": true, "please": true, "okay": true, "ok": true, "yes": true, "no": true,
	"fine": true, "good": true, "great": true, "maybe": true, "back": true,
	"talk": true, "talks": true, "talking": true, "walk": true, "going": true,
	"gone": true, "comes": true, "come": true, "came": true, "gets": true,
	"got": true, "gotten": true, "doing": true, "having": true, "being": true,
	"am": true, "become": true, "became": true, "becomes": true, "does": true,
	"did": true, "has": true, "have": true, "had": true, "is": true, "are": true,
	"was": true, "were": true, "be": true, "been": true,
}

func isStopword(w string) bool    { return stopwords[w] }
func isGenericVerb(w string) bool { return genericVerbs[w] }

func isNumeric(w string) bool {
	_, err := strconv.Atoi(w)
	return err == nil
}

// stripPunct lowers text and removes punctuation, keeping letters, digits,
// spaces, and a few separators that occur inside identifiers.
func stripPunct(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == ' ', r == '_',
			r == '.', r == '/', r == '-', r == '@':
			return r
		case r >= 'A' && r <= 'Z':
			return r + ('a' - 'A')
		default:
			return ' '
		}
	}, s)
}

// matchableTokens returns the meaningful tokens of a text: lowercased words
// minus stop words and generic verbs, usable for overlap matching.
func matchableTokens(text string) map[string]bool {
	out := map[string]bool{}
	for _, w := range strings.Fields(stripPunct(text)) {
		w = strings.Trim(w, "./-@_")
		if len(w) < 2 || isStopword(w) || isGenericVerb(w) || isNumeric(w) {
			continue
		}
		out[w] = true
	}
	return out
}

// entityTokens extracts the named things referenced by choice statements,
// e.g. "use SQLite" -> {sqlite}, "instead of PostgreSQL" -> {postgresql}.
func entityTokens(sentence string) map[string]bool {
	out := map[string]bool{}
	for _, m := range entityRe.FindAllStringSubmatch(sentence, -1) {
		if len(m) < 2 {
			continue
		}
		for _, w := range strings.Fields(stripPunct(m[1])) {
			w = strings.Trim(w, "./-@_")
			if len(w) < 2 || isStopword(w) || isGenericVerb(w) {
				continue
			}
			out[w] = true
		}
	}
	return out
}

// negates reports whether text contains an explicit negative assertion about
// entity, e.g. "instead of PostgreSQL", "remove pg", "don't use sqlite".
func negates(text, entity string) bool {
	pattern := negateRe.String() + regexp.QuoteMeta(entity)
	re, err := regexp.Compile(pattern)
	if err != nil {
		return false
	}
	return re.MatchString(strings.ToLower(text))
}

func containsAnyFold(s string, cues []string) bool {
	lower := strings.ToLower(s)
	for _, c := range cues {
		if strings.Contains(lower, c) {
			return true
		}
	}
	return false
}

// cueSentences returns the sentences of text that contain at least one cue.
// Sentences are split first so that "Use React and Go." inside a longer goal
// message is recognized as its own decision statement. A short message that
// reads as a single statement falls back to being treated as one sentence.
func cueSentences(text string, cues []string) []string {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	sents := splitSentences(text)
	var out []string
	for _, s := range sents {
		if containsAnyFold(s, cues) {
			out = append(out, s)
		}
	}
	if len(out) > 0 {
		return out
	}
	if len(text) <= 160 && containsAnyFold(text, cues) {
		return []string{text}
	}
	return nil
}

func splitSentences(text string) []string {
	parts := strings.FieldsFunc(text, func(r rune) bool {
		return r == '.' || r == '!' || r == '?' || r == ';' || r == '\n'
	})
	var out []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func truncate(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}

func normalizeSpace(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func extractFilePaths(s string) []string {
	seen := map[string]bool{}
	var out []string
	for _, m := range filePathRe.FindAllStringSubmatch(s, -1) {
		if len(m) < 2 {
			continue
		}
		p := strings.TrimPrefix(m[1], "./")
		if !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	return out
}

func tokensOverlap(a, b map[string]bool) bool {
	for t := range a {
		if b[t] {
			return true
		}
	}
	return false
}

func tokensOverlapCount(a, b map[string]bool, min int) bool {
	n := 0
	for t := range a {
		if b[t] {
			n++
			if n >= min {
				return true
			}
		}
	}
	return false
}

// ---------------------------------------------------------------------------
// Draft model
// ---------------------------------------------------------------------------

// draft is an item under construction. Refs are validated against real event
// ids before the draft becomes a ContextItem.
type draft struct {
	section string
	summary string
	kind    ItemKind
	status  Status
	refs    []EvidenceRef
	order   int // event index of first evidence

	entities map[string]bool // named things in the statement (decisions)
	tokens   map[string]bool // meaningful tokens (bug/question matching)
	files    []string        // file paths mentioned (errors)
	cmd      string          // failing command (errors)
	norm     string          // normalized text for dedupe (errors)
}

func (d *draft) addRef(id, desc string) {
	for _, r := range d.refs {
		if r.EventID == id {
			return
		}
	}
	d.refs = append(d.refs, EvidenceRef{EventID: id, Description: desc})
}

func (d *draft) confidence() Confidence {
	switch d.kind {
	case KindObserved:
		return ConfidenceHigh
	case KindDerived:
		return ConfidenceMedium
	default:
		return ConfidenceLow
	}
}

// ---------------------------------------------------------------------------
// Analyzer
// ---------------------------------------------------------------------------

type analyzer struct {
	events   []history.HistoryEvent
	sections map[string][]*draft
	seen     map[string]bool // dedupe key -> true

	fileRead       map[string]int // file -> event index of first read
	fileChange     map[string][]int
	lastCmd        string
	lastCmdIdx     int
	lastTest       string
	lastTestIdx    int
	lastTestOK     bool
	lastStep       string
	compacted      bool
	completedTodos []string
	remainingTodos []string
}

func analyzeHeuristics(sessionID string, events []history.HistoryEvent) *DevelopmentContext {
	a := &analyzer{
		events:      events,
		sections:    map[string][]*draft{},
		seen:        map[string]bool{},
		fileRead:    map[string]int{},
		fileChange:  map[string][]int{},
		lastCmdIdx:  -1,
		lastTestIdx: -1,
	}
	for i, ev := range events {
		a.process(i, ev)
	}
	a.resolveContradictions()
	a.resolveBugs()
	a.resolveQuestions()
	a.addDerivedItems()
	return a.build()
}

func (a *analyzer) add(section string, d *draft) {
	key := section + "\x00" + normalizeSpace(strings.ToLower(d.summary))
	if a.seen[key] {
		return
	}
	a.seen[key] = true
	a.sections[section] = append(a.sections[section], d)
}

func (a *analyzer) newDraft(section, summary string, kind ItemKind, status Status, evID, desc string) *draft {
	d := &draft{
		section:  section,
		summary:  summary,
		kind:     kind,
		status:   status,
		order:    a.indexOf(evID),
		entities: map[string]bool{},
		tokens:   map[string]bool{},
	}
	d.addRef(evID, desc)
	return d
}

func (a *analyzer) indexOf(id string) int {
	for i, ev := range a.events {
		if ev.ID == id {
			return i
		}
	}
	return -1
}

func (a *analyzer) process(i int, ev history.HistoryEvent) {
	switch ev.Type {
	case history.EventMessage:
		a.processMessage(i, ev)
	case history.EventToolCall:
		a.processToolCall(i, ev)
	case history.EventFileChange:
		a.processFileChange(i, ev)
	case history.EventError:
		a.processError(i, ev)
	case history.EventSession:
		a.processSession(i, ev)
	case history.EventReasoning:
		// Reasoning is corroboration only: it never creates items, because
		// hidden thinking frequently contains paths that were later
		// discarded. See heuristics design notes in docs/workers/context-engine.md.
	}
}

func (a *analyzer) processMessage(i int, ev history.HistoryEvent) {
	text := strings.TrimSpace(ev.Content)
	if text == "" {
		return
	}
	switch ev.Actor {
	case history.ActorUser:
		a.processUserMessage(i, ev, text)
	case history.ActorAgent:
		a.processAgentMessage(i, ev, text)
	}
}

func (a *analyzer) processUserMessage(i int, ev history.HistoryEvent, text string) {
	// Intent.
	if !a.sectionHas(sectionIntent) {
		d := a.newDraft(sectionIntent, "User requested: "+truncate(text, maxSummaryRunes),
			KindObserved, StatusActive, ev.ID, "initial user intent message")
		a.add(sectionIntent, d)
	} else if containsAnyFold(text, redefCues) && containsAnyFold(text, directiveCues) {
		// A later message redefines the goal: prior intent no longer
		// reflects current context. Both the redefinition cues and a new
		// directive must be present, otherwise the message only adjusts a
		// decision and the project intent survives.
		for _, d := range a.sections[sectionIntent] {
			if d.status == StatusActive {
				d.status = StatusResolved
				d.addRef(ev.ID, "later user message redefines the goal")
			}
		}
		d := a.newDraft(sectionIntent, "User requested: "+truncate(text, maxSummaryRunes),
			KindObserved, StatusActive, ev.ID, "redefined user intent")
		a.add(sectionIntent, d)
	} else if containsAnyFold(text, directiveCues) {
		d := a.newDraft(sectionIntent, "User requested: "+truncate(text, maxSummaryRunes),
			KindObserved, StatusActive, ev.ID, "follow-up user directive")
		a.add(sectionIntent, d)
	}

	// Decisions.
	for _, s := range cueSentences(text, decisionCues) {
		d := a.newDraft(sectionDecisions, "Decision: "+truncate(s, maxSummaryRunes),
			KindObserved, StatusActive, ev.ID, "user decision statement")
		d.entities = entityTokens(s)
		d.tokens = matchableTokens(s)
		a.add(sectionDecisions, d)
	}

	// Constraints.
	for _, s := range cueSentences(text, constraintCues) {
		d := a.newDraft(sectionConstraints, "Constraint: "+truncate(s, maxSummaryRunes),
			KindObserved, StatusActive, ev.ID, "user constraint statement")
		a.add(sectionConstraints, d)
	}

	// Questions.
	if strings.HasSuffix(text, "?") {
		d := a.newDraft(sectionUnresolvedQuestions, "Question asked: "+truncate(text, maxSummaryRunes),
			KindObserved, StatusUncertain, ev.ID, "user question")
		d.tokens = matchableTokens(text)
		a.add(sectionUnresolvedQuestions, d)
	}
}

func (a *analyzer) processAgentMessage(i int, ev history.HistoryEvent, text string) {
	// Discoveries.
	for _, s := range cueSentences(text, discoveryCues) {
		d := a.newDraft(sectionDiscoveries, "Agent reported: "+truncate(s, maxSummaryRunes),
			KindObserved, StatusActive, ev.ID, "agent finding")
		a.add(sectionDiscoveries, d)
	}

	// Decisions.
	for _, s := range cueSentences(text, decisionCues) {
		d := a.newDraft(sectionDecisions, "Decision: "+truncate(s, maxSummaryRunes),
			KindObserved, StatusActive, ev.ID, "agent decision statement")
		d.entities = entityTokens(s)
		d.tokens = matchableTokens(s)
		a.add(sectionDecisions, d)
	}

	// Unfinished work.
	for _, s := range cueSentences(text, unfinishedCues) {
		d := a.newDraft(sectionUnfinishedWork, "Still to do: "+truncate(s, maxSummaryRunes),
			KindObserved, StatusActive, ev.ID, "agent progress statement")
		a.add(sectionUnfinishedWork, d)
	}

	// Next steps.
	for _, s := range cueSentences(text, nextStepCues) {
		d := a.newDraft(sectionNextSteps, "Agent planned: "+truncate(s, maxSummaryRunes),
			KindObserved, StatusActive, ev.ID, "agent next-step statement")
		a.add(sectionNextSteps, d)
	}

	// Uncertainty.
	if containsAnyFold(text, uncertaintyCues) {
		sents := splitSentences(text)
		target := text
		if len(sents) > 0 {
			target = sents[0]
		}
		d := a.newDraft(sectionUnresolvedQuestions, "Agent uncertain: "+truncate(target, maxSummaryRunes),
			KindInferred, StatusUncertain, ev.ID, "agent uncertainty")
		d.tokens = matchableTokens(text)
		a.add(sectionUnresolvedQuestions, d)
	}
}

func (a *analyzer) processToolCall(i int, ev history.HistoryEvent) {
	tool := toolName(ev)
	input := stateInput(ev)

	switch tool {
	case "read":
		fp := inputString(input, "filePath", "file_path", "path")
		if fp != "" {
			if _, ok := a.fileRead[fp]; !ok {
				a.fileRead[fp] = i
			}
			d := a.newDraft(sectionDiscoveries, "Inspected file "+fp,
				KindObserved, StatusActive, ev.ID, "file read")
			a.add(sectionDiscoveries, d)
		}
	case "grep":
		q := inputString(input, "pattern", "query", "q")
		if q != "" {
			d := a.newDraft(sectionDiscoveries, "Searched the codebase for "+q,
				KindObserved, StatusActive, ev.ID, "grep search")
			a.add(sectionDiscoveries, d)
		}
	case "glob":
		q := inputString(input, "pattern", "glob", "query")
		if q != "" {
			d := a.newDraft(sectionDiscoveries, "Listed files matching "+q,
				KindObserved, StatusActive, ev.ID, "glob search")
			a.add(sectionDiscoveries, d)
		}
	case "bash":
		cmd := inputString(input, "command", "cmd")
		if cmd == "" {
			return
		}
		a.lastCmd = cmd
		a.lastCmdIdx = i
		status := stateStatus(ev)
		if testCmdRe.MatchString(cmd) {
			a.lastTest = cmd
			a.lastTestIdx = i
			a.lastTestOK = strings.EqualFold(status, "completed")
		}
		if m := installCmdRe.FindStringSubmatch(cmd); len(m) > 1 {
			pkg := strings.TrimSpace(m[1])
			if pkg != "" {
				// First non-flag token is the package name.
				for _, t := range strings.Fields(pkg) {
					if !strings.HasPrefix(t, "-") && !strings.HasPrefix(t, "--") {
						pkg = strings.Trim(t, `"'`)
						break
					}
				}
				a.processDependency(cmd, pkg, ev)
			}
		}
		if versionCmdRe.MatchString(cmd) {
			first := firstLine(ev.Content)
			if first != "" {
				d := a.newDraft(sectionDiscoveries, "Environment: "+truncate(first, maxSummaryRunes),
					KindObserved, StatusActive, ev.ID, "version output")
				a.add(sectionDiscoveries, d)
			}
		}
	case "write":
		fp := inputString(input, "filePath", "file_path", "path")
		if fp != "" {
			a.recordFileChange(fp, i)
			d := a.newDraft(sectionCurrentState, "Wrote file "+fp,
				KindObserved, StatusActive, ev.ID, "file write")
			a.add(sectionCurrentState, d)
		}
	case "edit":
		fp := inputString(input, "filePath", "file_path", "path", "file")
		if fp != "" {
			a.recordFileChange(fp, i)
			d := a.newDraft(sectionCurrentState, "Edited file "+fp,
				KindObserved, StatusActive, ev.ID, "file edit")
			a.add(sectionCurrentState, d)
		}
	case "todowrite":
		a.processTodos(ev)
	case "question":
		q := inputString(input, "question", "prompt", "text")
		if q == "" {
			q = strings.TrimSpace(ev.Content)
		}
		if q != "" {
			d := a.newDraft(sectionUnresolvedQuestions, "Question asked: "+truncate(q, maxSummaryRunes),
				KindObserved, StatusUncertain, ev.ID, "question tool")
			d.tokens = matchableTokens(q)
			a.add(sectionUnresolvedQuestions, d)
		}
	}
}

// processDependency records an installed package as a decision and resolves an
// earlier dependency decision when the same package is removed.
func (a *analyzer) processDependency(cmd, pkg string, ev history.HistoryEvent) {
	lower := strings.ToLower(cmd)
	removal := strings.Contains(lower, "uninstall") || strings.Contains(lower, "remove")
	if removal {
		for _, d := range a.sections[sectionDecisions] {
			if d.entities[pkg] || d.tokens[pkg] {
				d.status = StatusResolved
				d.addRef(ev.ID, "package removed")
			}
		}
		return
	}
	d := a.newDraft(sectionDecisions, "Added dependency "+pkg,
		KindDerived, StatusActive, ev.ID, "package install command")
	d.entities[pkg] = true
	d.tokens = matchableTokens(pkg)
	a.add(sectionDecisions, d)
}

func (a *analyzer) processTodos(ev history.HistoryEvent) {
	input := stateInput(ev)
	raw, ok := input["todos"].([]any)
	if !ok {
		return
	}
	for _, r := range raw {
		t, ok := r.(map[string]any)
		if !ok {
			continue
		}
		content := strings.TrimSpace(mStr(t, "content"))
		if content == "" {
			continue
		}
		status := strings.ToLower(mStr(t, "status"))
		if status != "completed" && status != "done" {
			if !containsString(a.remainingTodos, content) {
				a.remainingTodos = append(a.remainingTodos, content)
			}
			d := a.newDraft(sectionUnfinishedWork, "Todo: "+truncate(content, maxSummaryRunes),
				KindObserved, StatusActive, ev.ID, "incomplete todo item")
			a.add(sectionUnfinishedWork, d)
		} else {
			if !containsString(a.completedTodos, content) {
				a.completedTodos = append(a.completedTodos, content)
			}
			d := a.newDraft(sectionCurrentState, "Completed: "+truncate(content, maxSummaryRunes),
				KindObserved, StatusActive, ev.ID, "completed todo item")
			a.add(sectionCurrentState, d)
		}
	}
}

func (a *analyzer) processFileChange(i int, ev history.HistoryEvent) {
	files := metaStrings(ev, "files")
	if len(files) == 0 {
		return
	}
	for _, f := range files {
		a.recordFileChange(f, i)
	}
	// Co-change relationships.
	if len(files) >= 2 {
		sorted := append([]string(nil), files...)
		sort.Strings(sorted)
		d := a.newDraft(sectionRelationships,
			"Files "+strings.Join(sorted, ", ")+" are modified together",
			KindDerived, StatusActive, ev.ID, "single patch touching multiple files")
		a.add(sectionRelationships, d)
	}
}

func (a *analyzer) recordFileChange(fp string, i int) {
	a.fileChange[fp] = append(a.fileChange[fp], i)
}

func fileChangeDesc(ev history.HistoryEvent) string {
	switch ev.Type {
	case history.EventFileChange:
		return "file change event"
	case history.EventToolCall:
		return "file write/edit tool call"
	default:
		return "file change"
	}
}

func (a *analyzer) processError(i int, ev history.HistoryEvent) {
	msg := strings.TrimSpace(ev.Content)
	if msg == "" {
		msg = "tool failed: " + toolName(ev)
	}
	norm := normalizeSpace(strings.ToLower(msg))

	// Deduplicate identical errors: the first occurrence becomes the item and
	// repeats accumulate evidence refs.
	for _, d := range a.sections[sectionBugHistory] {
		if d.norm == norm {
			d.addRef(ev.ID, "same error recurred")
			return
		}
	}

	d := a.newDraft(sectionBugHistory, "Bug: "+truncate(msg, maxSummaryRunes),
		KindObserved, StatusActive, ev.ID, "error event")
	d.files = extractFilePaths(msg)
	d.tokens = matchableTokens(msg)
	d.norm = norm
	input := mMap(ev.Metadata, "input")
	d.cmd = normalizeSpace(inputString(input, "command", "cmd"))
	a.add(sectionBugHistory, d)

	// Errors that reveal hard environment limits are also constraints.
	if containsAnyFold(msg, hardLimitCues) {
		c := a.newDraft(sectionConstraints, "Environment constraint: "+truncate(msg, maxSummaryRunes),
			KindDerived, StatusActive, ev.ID, "error indicating a hard limit")
		a.add(sectionConstraints, c)
	}
}

func (a *analyzer) processSession(i int, ev history.HistoryEvent) {
	kind := metaString(ev, "kind")
	switch kind {
	case "step-finish":
		reason := metaString(ev, "reason")
		if reason == "" {
			reason = "unknown"
		}
		a.lastStep = reason
	case "compaction":
		a.compacted = true
	}
}

// ---------------------------------------------------------------------------
// Contradiction, bug, and question resolution
// ---------------------------------------------------------------------------

func (a *analyzer) resolveContradictions() {
	for _, d := range a.sections[sectionDecisions] {
		if d.status != StatusActive {
			continue
		}
		start := d.order + 1
		if start < 0 {
			start = 0
		}
		for i := start; i < len(a.events); i++ {
			ev := a.events[i]
			if ev.Type != history.EventMessage {
				continue
			}
			text := strings.TrimSpace(ev.Content)
			if text == "" || !containsAnyFold(text, contradictionCues) {
				continue
			}
			// A decision is contradicted only when a named entity of the
			// decision is explicitly negated by the later message.
			negated := false
			for e := range d.entities {
				if negates(text, e) {
					negated = true
					break
				}
			}
			if !negated {
				continue
			}
			d.status = StatusResolved
			d.addRef(ev.ID, "later statement contradicts this decision")
			break
		}
	}
}

func (a *analyzer) resolveBugs() {
	for _, b := range a.sections[sectionBugHistory] {
		if b.status != StatusActive {
			continue
		}
		start := b.order + 1
		if start < 0 {
			start = 0
		}
		for i := start; i < len(a.events); i++ {
			ev := a.events[i]
			if a.resolvesBug(b, ev) {
				b.status = StatusResolved
				b.addRef(ev.ID, "later event resolves this")
				break
			}
		}
	}
}

func (a *analyzer) resolvesBug(b *draft, ev history.HistoryEvent) bool {
	switch ev.Type {
	case history.EventFileChange:
		files := metaStrings(ev, "files")
		for _, f := range files {
			if containsString(b.files, f) {
				return true
			}
		}
	case history.EventToolCall:
		tool := toolName(ev)
		input := stateInput(ev)
		if tool == "edit" || tool == "write" {
			fp := inputString(input, "filePath", "file_path", "path", "file")
			if fp != "" && containsString(b.files, fp) {
				return true
			}
		}
		if tool == "bash" && b.cmd != "" {
			cmd := normalizeSpace(inputString(input, "command", "cmd"))
			if cmd != "" && cmd == b.cmd && strings.EqualFold(stateStatus(ev), "completed") {
				return true
			}
		}
	case history.EventMessage:
		text := strings.TrimSpace(ev.Content)
		if text != "" && containsAnyFold(text, fixCues) && tokensOverlap(b.tokens, matchableTokens(text)) {
			return true
		}
	}
	return false
}

func (a *analyzer) resolveQuestions() {
	for _, q := range a.sections[sectionUnresolvedQuestions] {
		if q.status != StatusUncertain {
			continue
		}
		start := q.order + 1
		if start < 0 {
			start = 0
		}
		for i := start; i < len(a.events); i++ {
			ev := a.events[i]
			if ev.Type != history.EventMessage || ev.Actor != history.ActorAgent {
				continue
			}
			text := strings.TrimSpace(ev.Content)
			if text == "" || strings.HasSuffix(text, "?") {
				continue
			}
			// An answer must share at least two meaningful tokens with the
			// question; a single shared word is too weak to retire it.
			if tokensOverlapCount(q.tokens, matchableTokens(text), 2) {
				q.status = StatusResolved
				q.addRef(ev.ID, "question answered by later agent message")
				break
			}
		}
	}
}

// ---------------------------------------------------------------------------
// Derived items assembled after the event stream is fully processed
// ---------------------------------------------------------------------------

func (a *analyzer) addDerivedItems() {
	a.addFileStateItems()
	a.addDerivedUnfinished()
	a.addDerivedNextSteps()
}

func (a *analyzer) addFileStateItems() {
	// Most recent state per modified file, most recently touched first.
	type fileState struct {
		file string
		last int
		refs []EvidenceRef
	}
	states := make([]fileState, 0, len(a.fileChange))
	for f, idxs := range a.fileChange {
		last := idxs[len(idxs)-1]
		fs := fileState{file: f, last: last}
		for _, i := range idxs {
			ev := a.events[i]
			fs.refs = append(fs.refs, EvidenceRef{EventID: ev.ID, Description: fileChangeDesc(ev)})
		}
		states = append(states, fs)
	}
	// Deterministic order: most recently touched first, ties broken by path.
	sort.Slice(states, func(i, j int) bool {
		if states[i].last != states[j].last {
			return states[i].last > states[j].last
		}
		return states[i].file < states[j].file
	})
	for n, fs := range states {
		if n >= maxItemsPerSection {
			break
		}
		d := &draft{
			section: sectionCurrentState,
			summary: "File " + fs.file + " was modified (last change)",
			kind:    KindDerived,
			status:  StatusActive,
			refs:    fs.refs,
			order:   fs.last,
		}
		a.add(sectionCurrentState, d)
	}

	if a.lastTest != "" && a.lastTestIdx >= 0 {
		status := "failed"
		if a.lastTestOK {
			status = "passed"
		}
		d := &draft{
			section: sectionCurrentState,
			summary: "Last test run: " + truncate(a.lastTest, maxSummaryRunes) + " — " + status,
			kind:    KindObserved,
			status:  StatusActive,
			order:   a.lastTestIdx,
		}
		d.addRef(a.events[a.lastTestIdx].ID, "test command result")
		a.add(sectionCurrentState, d)
	}

	// The last command is only reported when it is not already covered by
	// the test-run item above.
	if a.lastCmd != "" && a.lastCmdIdx >= 0 && !testCmdRe.MatchString(a.lastCmd) {
		d := &draft{
			section: sectionCurrentState,
			summary: "Last command run: " + truncate(a.lastCmd, maxSummaryRunes),
			kind:    KindObserved,
			status:  StatusActive,
			order:   a.lastCmdIdx,
		}
		d.addRef(a.events[a.lastCmdIdx].ID, "bash command")
		a.add(sectionCurrentState, d)
	}

	if a.lastStep != "" {
		idx := -1
		for i := len(a.events) - 1; i >= 0; i-- {
			if a.events[i].Type == history.EventSession && metaString(a.events[i], "kind") == "step-finish" {
				idx = i
				break
			}
		}
		d := &draft{
			section: sectionCurrentState,
			summary: "Session step finished (reason: " + a.lastStep + ")",
			kind:    KindObserved,
			status:  StatusActive,
			order:   idx,
		}
		if idx >= 0 {
			d.addRef(a.events[idx].ID, "step finish marker")
		}
		a.add(sectionCurrentState, d)
	}

	if a.compacted {
		idx := -1
		for i := len(a.events) - 1; i >= 0; i-- {
			if a.events[i].Type == history.EventSession && metaString(a.events[i], "kind") == "compaction" {
				idx = i
				break
			}
		}
		d := &draft{
			section: sectionCurrentState,
			summary: "Session was compacted during analysis",
			kind:    KindObserved,
			status:  StatusActive,
			order:   idx,
		}
		if idx >= 0 {
			d.addRef(a.events[idx].ID, "compaction marker")
		}
		a.add(sectionCurrentState, d)
	}
}

func (a *analyzer) addDerivedUnfinished() {
	// Bugs still active at the end of the stream are unfinished work.
	open := 0
	for _, b := range a.sections[sectionBugHistory] {
		if b.status != StatusActive {
			continue
		}
		open++
		if open > 3 {
			break
		}
		d := &draft{
			section: sectionUnfinishedWork,
			summary: "Open issue remains: " + truncate(strings.TrimPrefix(b.summary, "Bug: "), maxSummaryRunes),
			kind:    KindDerived,
			status:  StatusActive,
			order:   b.order,
			refs:    append([]EvidenceRef(nil), b.refs...),
		}
		a.add(sectionUnfinishedWork, d)
	}
}

func (a *analyzer) addDerivedNextSteps() {
	if len(a.remainingTodos) > 0 {
		names := a.remainingTodos
		if len(names) > 3 {
			names = names[:3]
		}
		d := &draft{
			section: sectionNextSteps,
			summary: "Complete remaining todos: " + strings.Join(names, "; "),
			kind:    KindDerived,
			status:  StatusActive,
			order:   len(a.events),
		}
		// Reference the todo events that carry the remaining items.
		for i := len(a.events) - 1; i >= 0; i-- {
			if len(d.refs) >= 3 {
				break
			}
			ev := a.events[i]
			if ev.Type == history.EventToolCall && toolName(ev) == "todowrite" {
				d.addRef(ev.ID, "todo list")
			}
		}
		a.add(sectionNextSteps, d)
	}

	open := 0
	for _, b := range a.sections[sectionBugHistory] {
		if b.status != StatusActive {
			continue
		}
		open++
		if open > 3 {
			break
		}
		d := &draft{
			section: sectionNextSteps,
			summary: "Fix open issue: " + truncate(strings.TrimPrefix(b.summary, "Bug: "), maxSummaryRunes),
			kind:    KindDerived,
			status:  StatusActive,
			order:   b.order,
			refs:    append([]EvidenceRef(nil), b.refs...),
		}
		a.add(sectionNextSteps, d)
	}

	openQ := 0
	for _, q := range a.sections[sectionUnresolvedQuestions] {
		if q.status != StatusUncertain {
			continue
		}
		openQ++
		if openQ > 2 {
			break
		}
		topic := strings.TrimPrefix(q.summary, "Question asked: ")
		topic = strings.TrimPrefix(topic, "Agent uncertain: ")
		d := &draft{
			section: sectionNextSteps,
			summary: "Resolve question: " + truncate(topic, maxSummaryRunes),
			kind:    KindDerived,
			status:  StatusActive,
			order:   q.order,
			refs:    append([]EvidenceRef(nil), q.refs...),
		}
		a.add(sectionNextSteps, d)
	}
}

// ---------------------------------------------------------------------------
// Assembly
// ---------------------------------------------------------------------------

func (a *analyzer) build() *DevelopmentContext {
	dc := &DevelopmentContext{
		Intent:              []ContextItem{},
		Decisions:           []ContextItem{},
		Discoveries:         []ContextItem{},
		Constraints:         []ContextItem{},
		BugHistory:          []ContextItem{},
		Relationships:       []ContextItem{},
		CurrentState:        []ContextItem{},
		UnfinishedWork:      []ContextItem{},
		UnresolvedQuestions: []ContextItem{},
		NextSteps:           []ContextItem{},
	}
	assign := func(section string, dst *[]ContextItem) {
		drafts := a.sections[section]
		for n, d := range drafts {
			if n >= maxItemsPerSection {
				break
			}
			*dst = append(*dst, ContextItem{
				ID:         section + "-" + strconv.Itoa(n+1),
				Summary:    d.summary,
				Confidence: d.confidence(),
				Evidence:   d.refs,
				Status:     d.status,
				Kind:       d.kind,
			})
		}
	}
	assign(sectionIntent, &dc.Intent)
	assign(sectionDecisions, &dc.Decisions)
	assign(sectionDiscoveries, &dc.Discoveries)
	assign(sectionConstraints, &dc.Constraints)
	assign(sectionBugHistory, &dc.BugHistory)
	assign(sectionRelationships, &dc.Relationships)
	assign(sectionCurrentState, &dc.CurrentState)
	assign(sectionUnfinishedWork, &dc.UnfinishedWork)
	assign(sectionUnresolvedQuestions, &dc.UnresolvedQuestions)
	assign(sectionNextSteps, &dc.NextSteps)
	return dc
}

func (a *analyzer) sectionHas(section string) bool {
	return len(a.sections[section]) > 0
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if idx := strings.IndexAny(s, "\n\r"); idx >= 0 {
		return strings.TrimSpace(s[:idx])
	}
	return s
}

func containsString(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
