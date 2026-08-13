// Package storage holds Threadline analysis session state (in-memory + local
// JSON files; no external database) and the .threadline/ artifact writer
// (context.md + manifest.json). It never writes raw history.
package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	tcontext "threadline/internal/context"
	"threadline/internal/discovery"
)

// Session is a Threadline analysis session.
type Session struct {
	ID               string                       `json:"id"`
	Project          discovery.Repository         `json:"project"`
	SourceSessionIDs []string                     `json:"sourceSessionIds"`
	Status           string                       `json:"status"` // pending|discovering|reading|normalizing|extracting|validating|preparing|ready|failed
	Progress         string                       `json:"progress,omitempty"`
	Context          *tcontext.DevelopmentContext `json:"context,omitempty"`
	Error            string                       `json:"error,omitempty"`
	CreatedAt        string                       `json:"createdAt"`
	UpdatedAt        string                       `json:"updatedAt"`
}

// Store is the in-memory + local-file session store. No external database.
// Backend-internal; other workers do not depend on it.
type Store interface {
	Create(ctx context.Context, s *Session) error
	Get(ctx context.Context, id string) (*Session, error)
	Update(ctx context.Context, s *Session) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context) ([]*Session, error)
}

// StoreStatuses are the session lifecycle values (frozen in backend.md §6).
const (
	StatusPending     = "pending"
	StatusDiscovering = "discovering"
	StatusReading     = "reading"
	StatusNormalizing = "normalizing"
	StatusExtracting  = "extracting"
	StatusValidating  = "validating"
	StatusPreparing   = "preparing"
	StatusReady       = "ready"
	StatusFailed      = "failed"
)

// RunningStatuses are the analyze stages; a session in any of them is
// considered "analysis already running" (HTTP 409).
var RunningStatuses = map[string]bool{
	StatusDiscovering: true,
	StatusReading:     true,
	StatusNormalizing: true,
	StatusExtracting:  true,
	StatusValidating:  true,
	StatusPreparing:   true,
}

// ErrNotFound is returned by Store.Get/Update/Delete for unknown session ids.
var ErrNotFound = fmt.Errorf("storage: session not found")

// ErrConflict is returned by Store.Create when the id already exists.
var ErrConflict = fmt.Errorf("storage: session already exists")

// store implements Store. When dir is non-empty each mutation is mirrored to
// dir/<id>.json; otherwise the store is purely in-memory (used by tests).
type store struct {
	mu  sync.RWMutex
	dir string
	ses map[string]*Session
}

// New returns a Store backed by JSON files under dir. The directory is created
// if missing. Pass "" for a purely in-memory store (tests).
func New(dir string) (Store, error) {
	if dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("storage: create data dir: %w", err)
		}
	}
	s := &store{dir: dir, ses: map[string]*Session{}}
	if err := s.load(); err != nil {
		return nil, err
	}
	return s, nil
}

// NewMemStore returns a purely in-memory Store (no file persistence).
func NewMemStore() Store {
	return &store{ses: map[string]*Session{}}
}

func (s *store) load() error {
	if s.dir == "" {
		return nil
	}
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return fmt.Errorf("storage: read data dir: %w", err)
	}
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".json" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(s.dir, e.Name()))
		if err != nil {
			return fmt.Errorf("storage: read %s: %w", e.Name(), err)
		}
		var sess Session
		if err := json.Unmarshal(data, &sess); err != nil {
			return fmt.Errorf("storage: parse %s: %w", e.Name(), err)
		}
		s.ses[sess.ID] = &sess
	}
	return nil
}

func (s *store) Create(ctx context.Context, sess *Session) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.ses[sess.ID]; ok {
		return ErrConflict
	}
	if sess.CreatedAt == "" {
		sess.CreatedAt = nowISO()
	}
	if sess.UpdatedAt == "" {
		sess.UpdatedAt = sess.CreatedAt
	}
	s.ses[sess.ID] = sess
	return s.persistLocked(sess)
}

func (s *store) Get(ctx context.Context, id string) (*Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sess, ok := s.ses[id]
	if !ok {
		return nil, ErrNotFound
	}
	cp := *sess
	return &cp, nil
}

func (s *store) Update(ctx context.Context, sess *Session) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.ses[sess.ID]; !ok {
		return ErrNotFound
	}
	sess.UpdatedAt = nowISO()
	s.ses[sess.ID] = sess
	return s.persistLocked(sess)
}

func (s *store) Delete(ctx context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.ses[id]; !ok {
		return ErrNotFound
	}
	delete(s.ses, id)
	if s.dir != "" {
		if err := os.Remove(filepath.Join(s.dir, id+".json")); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("storage: remove %s: %w", id, err)
		}
	}
	return nil
}

func (s *store) List(ctx context.Context) ([]*Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*Session, 0, len(s.ses))
	for _, sess := range s.ses {
		cp := *sess
		out = append(out, &cp)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt < out[j].CreatedAt })
	return out, nil
}

func (s *store) persistLocked(sess *Session) error {
	if s.dir == "" {
		return nil
	}
	data, err := json.MarshalIndent(sess, "", "  ")
	if err != nil {
		return fmt.Errorf("storage: encode session: %w", err)
	}
	path := filepath.Join(s.dir, sess.ID+".json")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("storage: write %s: %w", path, err)
	}
	return nil
}

// nowISO returns an ISO-8601 UTC timestamp with millisecond precision,
// matching the format used across Threadline ("2026-08-13T19:45:00.000Z").
func nowISO() string {
	return time.Now().UTC().Format("2006-01-02T15:04:05.000Z07:00")
}
