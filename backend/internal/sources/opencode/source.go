// Package opencode implements the OpenCode adapter: it reads the OpenCode v2
// on-disk store (a SQLite database, opencode.db) READ-ONLY and emits canonical
// HistoryEvent values only.
//
// This is the only package allowed to know the OpenCode v2 format
// (docs/architecture.md §8). It must never extract context, generate
// summaries, modify repository files, or know about AO. It never writes to
// the OpenCode store.
package opencode

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"threadline/internal/discovery"
	"threadline/internal/history"

	_ "modernc.org/sqlite"
)

// DefaultDBEnv is the environment variable that overrides the OpenCode
// database path.
const DefaultDBEnv = "THREADLINE_OPENCODE_DB"

// ErrSessionNotFound is returned by ReadSession when the session id does not
// exist in the store.
var ErrSessionNotFound = errors.New("opencode: session not found")

// Source reads an OpenCode database. It implements discovery.OpenCodeSource.
// The database is opened read-only and is never modified.
type Source struct {
	db     *sqlDB // read-only handle
	dbPath string
}

// New opens the OpenCode database at dbPath read-only and returns a
// discovery.OpenCodeSource.
//
// When dbPath is empty, the default location is used:
// `${XDG_DATA_HOME:-$HOME/.local/share}/opencode/opencode.db`, overridable via
// the THREADLINE_OPENCODE_DB environment variable.
func New(dbPath string) (discovery.OpenCodeSource, error) {
	if dbPath == "" {
		dbPath = DefaultDBPath()
	}
	db, err := openReadOnly(dbPath)
	if err != nil {
		return nil, fmt.Errorf("opencode: open database %q: %w", dbPath, err)
	}
	if err := validateSchema(context.Background(), db); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("opencode: database %q is not a valid OpenCode store: %w", dbPath, err)
	}
	return &Source{db: db, dbPath: dbPath}, nil
}

// DBPath returns the resolved database path.
func (s *Source) DBPath() string { return s.dbPath }

// Close releases the database handle.
func (s *Source) Close() error { return s.db.Close() }

// DefaultDBPath resolves the OpenCode database path:
// THREADLINE_OPENCODE_DB when set, otherwise
// ${XDG_DATA_HOME:-$HOME/.local/share}/opencode/opencode.db.
func DefaultDBPath() string {
	if p := os.Getenv(DefaultDBEnv); p != "" {
		return p
	}
	base := os.Getenv("XDG_DATA_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			home = "."
		}
		base = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(base, "opencode", "opencode.db")
}

// ReadSession returns the canonical history events for one OpenCode session,
// in chronological order. Unknown part types are skipped (never fabricated)
// and reported through the parse report; ReadSession logs skipped rows.
func (s *Source) ReadSession(ctx context.Context, sessionID string) ([]history.HistoryEvent, error) {
	events, report, err := s.ReadSessionWithReport(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if len(report.SkippedRows) > 0 {
		for _, sk := range report.SkippedRows {
			slog.Warn("opencode: skipped source row",
				"sessionId", sessionID, "table", sk.Table, "rowId", sk.RowID,
				"partType", sk.PartType, "reason", sk.Reason)
		}
	}
	return events, nil
}

// ReadSessionWithReport is ReadSession plus the parse report of source rows
// the adapter skipped (unrecognized part types, malformed JSON). Skipped rows
// never produce events.
func (s *Source) ReadSessionWithReport(ctx context.Context, sessionID string) ([]history.HistoryEvent, *ParseReport, error) {
	report := &ParseReport{SessionID: sessionID, SkippedRows: []SkippedRow{}}
	if !s.sessionExists(ctx, sessionID) {
		return nil, report, ErrSessionNotFound
	}
	parts, err := s.loadParts(ctx, sessionID)
	if err != nil {
		return nil, report, err
	}
	fallbacks, err := s.loadFallbackUserMessages(ctx, sessionID)
	if err != nil {
		return nil, report, err
	}

	// One canonical event per source row (§8.5). Assistant message rows emit
	// no event; their content lives entirely in parts.
	var partEvents, fallbackEvents []eventItem
	for _, p := range parts {
		ev, skipped, reason := eventFromPart(p)
		if skipped {
			report.SkippedRows = append(report.SkippedRows, SkippedRow{
				Table: "part", RowID: p.ID, PartType: reason, Reason: "unrecognized part type",
			})
			continue
		}
		partEvents = append(partEvents, eventItem{event: ev, timeMs: p.TimeCreated})
	}
	for _, m := range fallbacks {
		ev, skipped, reason := eventFromUserMessage(m)
		if skipped {
			report.SkippedRows = append(report.SkippedRows, SkippedRow{
				Table: "message", RowID: m.ID, Reason: reason,
			})
			continue
		}
		fallbackEvents = append(fallbackEvents, eventItem{event: ev, timeMs: m.TimeCreated})
	}

	events := mergeEvents(fallbackEvents, partEvents)
	return events, report, nil
}

// eventItem carries an event plus its sort key (ms epoch).
type eventItem struct {
	event  history.HistoryEvent
	timeMs int64
}

// mergeEvents stably merges two already time-ordered event lists. Fallback
// (message-derived) events precede part-derived events on equal timestamps,
// which matches the real store where parts are created at or after their
// parent message.
func mergeEvents(fallbacks, parts []eventItem) []history.HistoryEvent {
	out := make([]history.HistoryEvent, 0, len(fallbacks)+len(parts))
	i, j := 0, 0
	for i < len(fallbacks) && j < len(parts) {
		if fallbacks[i].timeMs <= parts[j].timeMs {
			out = append(out, fallbacks[i].event)
			i++
		} else {
			out = append(out, parts[j].event)
			j++
		}
	}
	for ; i < len(fallbacks); i++ {
		out = append(out, fallbacks[i].event)
	}
	for ; j < len(parts); j++ {
		out = append(out, parts[j].event)
	}
	return out
}

// ParseReport describes source rows the adapter skipped while reading a
// session. Skipped rows are never fabricated into events; the report lets
// callers surface them.
type ParseReport struct {
	SessionID   string       `json:"sessionId"`
	SkippedRows []SkippedRow `json:"skippedRows"`
}

// SkippedRow identifies one skipped source row and why.
type SkippedRow struct {
	Table    string `json:"table"`              // "part" or "message"
	RowID    string `json:"rowId"`              // source row id (part.id / message.id)
	PartType string `json:"partType,omitempty"` // part.type discriminator when known
	Reason   string `json:"reason"`
}
