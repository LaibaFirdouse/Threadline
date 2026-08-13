package ao

import (
	"context"
	"fmt"
	"strings"

	contextmodel "threadline/internal/context"
)

// sectionHeading pairs one of the ten frozen context.md section headings
// (docs/architecture.md §6.5) with its DevelopmentContext items. The order is
// exact and must not change.
var sectionHeadings = []string{
	"Project Intent",
	"Important Decisions",
	"Discoveries",
	"Constraints",
	"Bug History",
	"Important Relationships",
	"Current State",
	"Unfinished Work",
	"Unresolved Questions",
	"Next Steps",
}

// renderMarkdown renders the Markdown continuation artifact: a self-contained
// header followed by the ten frozen sections. Each item is rendered with its
// summary, confidence, kind, status, and evidence references (canonical event
// ids only — never raw transcript text).
func (r renderer) renderMarkdown(ctx context.Context, dc *contextmodel.DevelopmentContext) string {
	var b strings.Builder

	b.WriteString("# Threadline — AO Continuation Context\n\n")
	b.WriteString("Self-contained summary of the analyzed work, for a fresh agent session. ")
	b.WriteString("Evidence references are canonical event ids from the source history; ")
	b.WriteString("raw transcripts are intentionally not included.\n\n")
	r.writeHeader(&b)

	for i, heading := range sectionHeadings {
		fmt.Fprintf(&b, "\n## %s\n", heading)
		items := sectionItems(dc, i)
		if len(items) == 0 {
			b.WriteString("\n- _none recorded._\n")
			continue
		}
		for _, it := range items {
			writeItem(&b, it)
		}
	}

	return b.String()
}

// writeHeader renders the artifact header (project identity, source type,
// timestamp, schema version) so the artifact is self-contained.
func (r renderer) writeHeader(b *strings.Builder) {
	h := r.headerInfo()

	fmt.Fprintf(b, "- Generated for: %s\n", h.generatedFor)
	fmt.Fprintf(b, "- Source type: %s\n", h.sourceType)
	fmt.Fprintf(b, "- Generated at: %s\n", h.generatedAt)
	fmt.Fprintf(b, "- Schema version: %d\n", h.schemaVersion)
	if h.repository != nil {
		repo := h.repository
		parts := []string{"path: " + repo.Path, "worktree: " + repo.Worktree, "vcs: " + repo.VCS}
		if repo.Head != "" {
			parts = append(parts, "head: "+repo.Head)
		}
		fmt.Fprintf(b, "- Repository: %s\n", strings.Join(parts, ", "))
	}
	if len(h.sourceSessionIDs) > 0 {
		fmt.Fprintf(b, "- Source sessions: %s\n", strings.Join(h.sourceSessionIDs, ", "))
	}
}

// writeItem renders one context item on a single line, compactly:
//
//   - **<id>** (confidence, kind, status) — summary [evidence: evt-1, evt-2]
func writeItem(b *strings.Builder, it contextmodel.ContextItem) {
	fmt.Fprintf(b, "\n- **%s** (%s, %s, %s) — %s", it.ID, it.Confidence, it.Kind, it.Status, it.Summary)
	if len(it.Evidence) > 0 {
		evs := make([]string, 0, len(it.Evidence))
		for _, ev := range it.Evidence {
			if ev.Description != "" {
				evs = append(evs, ev.EventID+" ("+ev.Description+")")
			} else {
				evs = append(evs, ev.EventID)
			}
		}
		fmt.Fprintf(b, " [evidence: %s]", strings.Join(evs, ", "))
	}
	b.WriteString("\n")
}

// sectionItems returns the items of the i-th frozen section, in section order.
func sectionItems(dc *contextmodel.DevelopmentContext, i int) []contextmodel.ContextItem {
	switch i {
	case 0:
		return dc.Intent
	case 1:
		return dc.Decisions
	case 2:
		return dc.Discoveries
	case 3:
		return dc.Constraints
	case 4:
		return dc.BugHistory
	case 5:
		return dc.Relationships
	case 6:
		return dc.CurrentState
	case 7:
		return dc.UnfinishedWork
	case 8:
		return dc.UnresolvedQuestions
	case 9:
		return dc.NextSteps
	default:
		return nil
	}
}
