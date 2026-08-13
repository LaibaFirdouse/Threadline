package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"threadline/internal/context"
	"threadline/internal/discovery"
)

// ContextManifest mirrors schemas/context.ts ContextManifest (frozen).
// It is written to .threadline/manifest.json. It never contains raw history.
type ContextManifest struct {
	Threadline       threadlineInfo `json:"threadline"`
	Source           sourceInfo     `json:"source"`
	SourceSessionIDs []string       `json:"sourceSessionIds"`
	Repository       repoInfo       `json:"repository"`
	GeneratedAt      string         `json:"generatedAt"`
	ContextVersion   int            `json:"contextVersion"`
}

type threadlineInfo struct {
	SchemaVersion int `json:"schemaVersion"`
}

type sourceInfo struct {
	Type string `json:"type"`
}

type repoInfo struct {
	Path     string `json:"path"`
	Worktree string `json:"worktree"`
	VCS      string `json:"vcs"`
	Head     string `json:"head,omitempty"`
}

// ManifestSchemaVersion is the Threadline schema version for the MVP.
const ManifestSchemaVersion = 1

// ManifestSourceType is the source type recorded in the manifest (MVP).
const ManifestSourceType = "opencode"

// manifestSections defines the ten context.md sections in their exact frozen
// order (docs/architecture.md §6.5) and the DevelopmentContext field that
// feeds each one.
var manifestSections = []struct {
	heading string // rendered as "## <heading>" per docs/architecture.md §6.5
	items   func(*context.DevelopmentContext) []context.ContextItem
}{
	{"Project Intent", func(d *context.DevelopmentContext) []context.ContextItem { return d.Intent }},
	{"Important Decisions", func(d *context.DevelopmentContext) []context.ContextItem { return d.Decisions }},
	{"Discoveries", func(d *context.DevelopmentContext) []context.ContextItem { return d.Discoveries }},
	{"Constraints", func(d *context.DevelopmentContext) []context.ContextItem { return d.Constraints }},
	{"Bug History", func(d *context.DevelopmentContext) []context.ContextItem { return d.BugHistory }},
	{"Important Relationships", func(d *context.DevelopmentContext) []context.ContextItem { return d.Relationships }},
	{"Current State", func(d *context.DevelopmentContext) []context.ContextItem { return d.CurrentState }},
	{"Unfinished Work", func(d *context.DevelopmentContext) []context.ContextItem { return d.UnfinishedWork }},
	{"Unresolved Questions", func(d *context.DevelopmentContext) []context.ContextItem { return d.UnresolvedQuestions }},
	{"Next Steps", func(d *context.DevelopmentContext) []context.ContextItem { return d.NextSteps }},
}

// RenderContextMD renders the portable context.md document from a
// DevelopmentContext: exactly the ten frozen headings in order, each item
// rendered as "- **id** (confidence, kind, status) — summary [evidence: ...]".
// It consumes only the DevelopmentContext — never raw history.
func RenderContextMD(dc *context.DevelopmentContext) (string, error) {
	if dc == nil {
		return "", fmt.Errorf("storage: cannot render nil development context")
	}
	var b strings.Builder
	for _, sec := range manifestSections {
		fmt.Fprintf(&b, "## %s\n", sec.heading)
		items := sec.items(dc)
		if len(items) == 0 {
			b.WriteString("\n")
			continue
		}
		for _, it := range items {
			b.WriteString("- **")
			b.WriteString(it.ID)
			b.WriteString("** (")
			b.WriteString(string(it.Confidence))
			b.WriteString(", ")
			b.WriteString(string(it.Kind))
			b.WriteString(", ")
			b.WriteString(string(it.Status))
			b.WriteString(") — ")
			b.WriteString(it.Summary)
			b.WriteString(" [evidence: ")
			if len(it.Evidence) == 0 {
				b.WriteString("none")
			} else {
				for i, ev := range it.Evidence {
					if i > 0 {
						b.WriteString(", ")
					}
					b.WriteString(ev.EventID)
				}
			}
			b.WriteString("]\n")
		}
		b.WriteString("\n")
	}
	return b.String(), nil
}

// BuildManifest assembles the manifest from a session's repository identity.
// head is the git HEAD SHA (best-effort; empty is allowed and omitted).
func BuildManifest(sess *Session, head string, contextVersion int) *ContextManifest {
	return &ContextManifest{
		Threadline:       threadlineInfo{SchemaVersion: ManifestSchemaVersion},
		Source:           sourceInfo{Type: ManifestSourceType},
		SourceSessionIDs: append([]string(nil), sess.SourceSessionIDs...),
		Repository: repoInfo{
			Path:     sess.Project.Path,
			Worktree: sess.Project.Worktree,
			VCS:      sess.Project.VCS,
			Head:     head,
		},
		GeneratedAt:    nowISO(),
		ContextVersion: contextVersion,
	}
}

// SaveRepoArtifacts writes .threadline/context.md and .threadline/manifest.json
// into the repository worktree root for a ready session. It never writes raw
// history: both files are derived solely from the session's DevelopmentContext
// and repository identity. The context version is incremented on every save
// (reads the previous manifest if present). It returns the written relative
// paths and the manifest that was written.
func SaveRepoArtifacts(worktree string, sess *Session) ([]string, *ContextManifest, error) {
	if worktree == "" {
		return nil, nil, fmt.Errorf("storage: repository worktree is empty")
	}
	if sess.Context == nil {
		return nil, nil, fmt.Errorf("storage: session %q has no context to save", sess.ID)
	}

	dir := filepath.Join(worktree, ".threadline")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, nil, fmt.Errorf("storage: create .threadline: %w", err)
	}

	// Repository head is read best-effort at save time; absence is tolerated
	// (the manifest field is optional).
	head := ""
	if gi, err := discovery.InspectGit(worktree); err == nil {
		head = gi.ShortHead
	}

	version := 1
	if existing, err := readManifest(dir); err == nil && existing != nil {
		version = existing.ContextVersion + 1
	}

	md, err := RenderContextMD(sess.Context)
	if err != nil {
		return nil, nil, err
	}

	manifest := BuildManifest(sess, head, version)
	manifestJSON, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return nil, nil, fmt.Errorf("storage: encode manifest: %w", err)
	}

	ctxPath := filepath.Join(dir, "context.md")
	manifestPath := filepath.Join(dir, "manifest.json")
	if err := os.WriteFile(ctxPath, []byte(md), 0o644); err != nil {
		return nil, nil, fmt.Errorf("storage: write %s: %w", ctxPath, err)
	}
	if err := os.WriteFile(manifestPath, append(manifestJSON, '\n'), 0o644); err != nil {
		return nil, nil, fmt.Errorf("storage: write %s: %w", manifestPath, err)
	}
	return []string{".threadline/context.md", ".threadline/manifest.json"}, manifest, nil
}

// readManifest returns the manifest previously written in dir, or nil when it
// does not exist. A malformed manifest returns an error.
func readManifest(dir string) (*ContextManifest, error) {
	data, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("storage: read manifest: %w", err)
	}
	var m ContextManifest
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("storage: parse manifest: %w", err)
	}
	return &m, nil
}
