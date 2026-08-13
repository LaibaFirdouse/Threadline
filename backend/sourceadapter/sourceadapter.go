// Package sourceadapter defines the SourceAdapter interface for the first
// pipeline stage: converting source-specific history into canonical
// HistoryEvent values.
//
// Pipeline: Agent History -> SourceAdapter -> Canonical History Events
//
// Each agent/tool (OpenCode, GitHub Copilot, Claude Code, Codex, ...) gets its
// own adapter implementation. The context engine must never depend on a
// source-specific format. No real parsing is implemented in the skeleton.
package sourceadapter

import "threadline/contracts"

// SourceAdapter converts source-specific agent history into canonical
// []contracts.HistoryEvent.
type SourceAdapter interface {
	// Convert turns raw source history (implementation-specific input, e.g. a
	// session file path or payload) into canonical HistoryEvent values.
	Convert(raw any) ([]contracts.HistoryEvent, error)
}
