// Package discovery defines the repository/session DTOs and the source
// interface implemented by backend/internal/sources/opencode. The Go types
// mirror the frozen contracts in docs/workers/backend.md §2.
package discovery

import (
	"context"

	"threadline/internal/history"
)

// Repository is a local repository that can hold OpenCode history.
type Repository struct {
	ID          string   `json:"id"`                    // project.id from opencode.db
	Path        string   `json:"path"`                  // user-chosen local path
	Worktree    string   `json:"worktree"`              // project.worktree
	VCS         string   `json:"vcs"`                   // project.vcs ("git" | "")
	Directories []string `json:"directories,omitempty"` // project_directory.directory rows
}

// Session is a discovered OpenCode session candidate.
type Session struct {
	ID           string `json:"id"` // session.id
	Title        string `json:"title"`
	Directory    string `json:"directory"`
	Path         string `json:"path"`
	Agent        string `json:"agent"`
	Model        string `json:"model"` // raw model JSON string (session.model)
	Version      string `json:"version"`
	TimeCreated  int64  `json:"timeCreated"`            // ms epoch
	TimeUpdated  int64  `json:"timeUpdated"`            // ms epoch
	TimeArchived *int64 `json:"timeArchived,omitempty"` // ms epoch
	MessageCount int    `json:"messageCount"`
	PartCount    int    `json:"partCount"`
	TodoCount    int    `json:"todoCount"`
}

// OpenCodeSource is implemented by backend/internal/sources/opencode.
//
// The adapter is source-specific. It must never extract context, generate
// summaries, modify repository files, or know about AO. It outputs canonical
// history events only.
type OpenCodeSource interface {
	// Inspect returns repositories that hold OpenCode history reachable from path.
	Inspect(ctx context.Context, path string) ([]Repository, error)
	// Discover returns candidate sessions belonging to repo.
	Discover(ctx context.Context, repo Repository) ([]Session, error)
	// ReadSession returns the canonical history events for one session.
	ReadSession(ctx context.Context, sessionID string) ([]history.HistoryEvent, error)
}
