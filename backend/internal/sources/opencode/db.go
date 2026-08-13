package opencode

import (
	"context"
	"database/sql"
	"fmt"
)

// sqlDB aliases database/sql.DB so the Source type exposes a Close without
// importing database/sql into its public surface.
type sqlDB = sql.DB

// openReadOnly opens an SQLite database strictly read-only. The DSN forces
// mode=ro and pins query_only, so the adapter can never write to the store.
func openReadOnly(path string) (*sql.DB, error) {
	dsn := fmt.Sprintf("file:%s?mode=ro&_pragma=query_only(1)&_pragma=busy_timeout(5000)", path)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(4)
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}

// requiredTables are the OpenCode v2 tables the adapter reads.
var requiredTables = []string{
	"project", "project_directory", "session", "message", "part", "todo",
}

// validateSchema verifies the store exposes the tables the adapter reads.
func validateSchema(ctx context.Context, db *sql.DB) error {
	rows, err := db.QueryContext(ctx, `SELECT name FROM sqlite_master WHERE type='table'`)
	if err != nil {
		return err
	}
	defer rows.Close()
	present := map[string]bool{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return err
		}
		present[name] = true
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, t := range requiredTables {
		if !present[t] {
			return fmt.Errorf("missing table %q", t)
		}
	}
	return nil
}

// projectRow is a project plus its project_directory rows.
type projectRow struct {
	ID          string
	Worktree    string
	VCS         string
	Directories []string
}

// loadProjects returns all projects with their associated directories.
func (s *Source) loadProjects(ctx context.Context) ([]projectRow, error) {
	projs, err := s.db.QueryContext(ctx,
		`SELECT id, COALESCE(worktree, ''), COALESCE(vcs, '') FROM project`)
	if err != nil {
		return nil, err
	}
	defer projs.Close()
	var out []projectRow
	for projs.Next() {
		var p projectRow
		if err := projs.Scan(&p.ID, &p.Worktree, &p.VCS); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	if err := projs.Err(); err != nil {
		return nil, err
	}
	dirs, err := s.db.QueryContext(ctx,
		`SELECT project_id, COALESCE(directory, '') FROM project_directory`)
	if err != nil {
		return nil, err
	}
	defer dirs.Close()
	byProject := map[string]*projectRow{}
	for i := range out {
		byProject[out[i].ID] = &out[i]
	}
	for dirs.Next() {
		var pid, dir string
		if err := dirs.Scan(&pid, &dir); err != nil {
			return nil, err
		}
		if dir == "" {
			continue
		}
		if p, ok := byProject[pid]; ok {
			p.Directories = append(p.Directories, dir)
		}
	}
	return out, dirs.Err()
}

// sessionRow is one row of the session table plus per-session counts.
type sessionRow struct {
	ID           string
	ProjectID    string
	Directory    string
	Path         string
	Title        string
	Agent        string
	Model        string
	Version      string
	TimeCreated  int64
	TimeUpdated  int64
	TimeArchived *int64
	MessageCount int
	PartCount    int
	TodoCount    int
}

// loadSessions returns all sessions with their message/part/todo counts.
func (s *Source) loadSessions(ctx context.Context) ([]sessionRow, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT
			id,
			COALESCE(project_id, ''),
			COALESCE(directory, ''),
			COALESCE(path, ''),
			COALESCE(title, ''),
			COALESCE(agent, ''),
			COALESCE(model, ''),
			COALESCE(version, ''),
			COALESCE(time_created, 0),
			COALESCE(time_updated, 0),
			time_archived,
			(SELECT COUNT(*) FROM message m WHERE m.session_id = session.id),
			(SELECT COUNT(*) FROM part p WHERE p.session_id = session.id),
			(SELECT COUNT(*) FROM todo t WHERE t.session_id = session.id)
		FROM session`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []sessionRow
	for rows.Next() {
		var r sessionRow
		var archived sql.NullInt64
		if err := rows.Scan(
			&r.ID, &r.ProjectID, &r.Directory, &r.Path, &r.Title, &r.Agent,
			&r.Model, &r.Version, &r.TimeCreated, &r.TimeUpdated, &archived,
			&r.MessageCount, &r.PartCount, &r.TodoCount,
		); err != nil {
			return nil, err
		}
		if archived.Valid {
			r.TimeArchived = &archived.Int64
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// sessionExists reports whether the session id exists.
func (s *Source) sessionExists(ctx context.Context, sessionID string) bool {
	var one int
	err := s.db.QueryRowContext(ctx,
		`SELECT 1 FROM session WHERE id = ? LIMIT 1`, sessionID).Scan(&one)
	return err == nil
}

// partRow is one row of the part table joined with its parent message role
// (used to decide the actor of text parts).
type partRow struct {
	ID          string
	MessageID   string
	SessionID   string
	TimeCreated int64
	Data        []byte
	ParentRole  string // parent message role: "user", "assistant", or ""
}

// loadParts returns all parts of a session in chronological order
// (time_created, then rowid for stability).
func (s *Source) loadParts(ctx context.Context, sessionID string) ([]partRow, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT p.id, COALESCE(p.message_id, ''), p.session_id, p.time_created, p.data,
		       COALESCE(json_extract(m.data, '$.role'), '')
		FROM part p
		LEFT JOIN message m ON m.id = p.message_id
		WHERE p.session_id = ?
		ORDER BY p.time_created, p.rowid`, sessionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []partRow
	for rows.Next() {
		var r partRow
		if err := rows.Scan(&r.ID, &r.MessageID, &r.SessionID, &r.TimeCreated, &r.Data, &r.ParentRole); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// userMessageRow is a user message that must emit the §8.5 fallback event.
type userMessageRow struct {
	ID          string
	SessionID   string
	TimeCreated int64
	Data        []byte
}

// loadFallbackUserMessages returns user messages that have no text part
// (including user messages with no parts at all). Each maps to one canonical
// message event with empty content (§8.5).
func (s *Source) loadFallbackUserMessages(ctx context.Context, sessionID string) ([]userMessageRow, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, session_id, time_created, data
		FROM message m
		WHERE m.session_id = ?
		  AND json_extract(m.data, '$.role') = 'user'
		  AND NOT EXISTS (
		      SELECT 1 FROM part p
		      WHERE p.message_id = m.id AND json_extract(p.data, '$.type') = 'text')
		ORDER BY time_created, rowid`, sessionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []userMessageRow
	for rows.Next() {
		var r userMessageRow
		if err := rows.Scan(&r.ID, &r.SessionID, &r.TimeCreated, &r.Data); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
