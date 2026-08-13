package storage

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	tcontext "threadline/internal/context"
	"threadline/internal/discovery"
)

func testSession(id string) *Session {
	return &Session{
		ID:               id,
		Project:          discovery.Repository{ID: "p-1", Path: "/repo", Worktree: "/repo", VCS: "git"},
		SourceSessionIDs: []string{"ses-1"},
		Status:           StatusPending,
		CreatedAt:        "2026-08-13T19:00:00.000Z",
	}
}

func TestStoreCRUD(t *testing.T) {
	ctx := context.Background()
	st, err := New(t.TempDir())
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	sess := testSession("ses-a")
	if err := st.Create(ctx, sess); err != nil {
		t.Fatalf("Create: %v", err)
	}
	// Duplicate create conflicts.
	if err := st.Create(ctx, testSession("ses-a")); err != ErrConflict {
		t.Fatalf("expected ErrConflict, got %v", err)
	}

	got, err := st.Get(ctx, "ses-a")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.ID != "ses-a" || got.Status != StatusPending {
		t.Fatalf("unexpected session: %+v", got)
	}

	got.Status = StatusReady
	if err := st.Update(ctx, got); err != nil {
		t.Fatalf("Update: %v", err)
	}
	got2, _ := st.Get(ctx, "ses-a")
	if got2.Status != StatusReady || got2.UpdatedAt == "" {
		t.Fatalf("update not persisted: %+v", got2)
	}

	if err := st.Delete(ctx, "ses-a"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := st.Get(ctx, "ses-a"); err != ErrNotFound {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}
	if err := st.Update(ctx, testSession("nope")); err != ErrNotFound {
		t.Fatalf("expected ErrNotFound on update, got %v", err)
	}
}

func TestStorePersistsAcrossInstances(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()

	st1, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := st1.Create(ctx, testSession("ses-persist")); err != nil {
		t.Fatalf("Create: %v", err)
	}

	st2, err := New(dir)
	if err != nil {
		t.Fatalf("second New: %v", err)
	}
	got, err := st2.Get(ctx, "ses-persist")
	if err != nil {
		t.Fatalf("Get from reloaded store: %v", err)
	}
	if got.ID != "ses-persist" {
		t.Fatalf("unexpected session: %+v", got)
	}
	// Session file is on disk, one JSON per session.
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != "ses-persist.json" {
		t.Fatalf("unexpected data dir contents: %v", entries)
	}
}

func TestMemStore(t *testing.T) {
	ctx := context.Background()
	st := NewMemStore()
	if err := st.Create(ctx, testSession("mem")); err != nil {
		t.Fatalf("Create: %v", err)
	}
	got, err := st.Get(ctx, "mem")
	if err != nil || got.ID != "mem" {
		t.Fatalf("Get: %v %v", got, err)
	}
}

func TestStoreList(t *testing.T) {
	ctx := context.Background()
	st := NewMemStore()
	for _, id := range []string{"b", "a"} {
		s := testSession(id)
		s.CreatedAt = "2026-08-13T19:0" + id + ":00.000Z"
		if err := st.Create(ctx, s); err != nil {
			t.Fatalf("Create %s: %v", id, err)
		}
	}
	list, err := st.List(ctx)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list) != 2 || list[0].ID != "a" || list[1].ID != "b" {
		t.Fatalf("List not ordered: %+v", list)
	}
}

func TestStoreDataDirCreated(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nested", "threadline")
	st, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if _, ok := st.(Store); !ok {
		t.Fatalf("New did not return a Store")
	}
	if _, err := os.Stat(dir); err != nil {
		t.Fatalf("data dir not created: %v", err)
	}
}

func validDC() *tcontext.DevelopmentContext {
	item := tcontext.ContextItem{
		ID:         "i-1",
		Summary:    "TaskFlow is a task app.",
		Confidence: tcontext.ConfidenceHigh,
		Evidence:   []tcontext.EvidenceRef{{EventID: "evt-1"}},
		Status:     tcontext.StatusActive,
		Kind:       tcontext.KindObserved,
	}
	return &tcontext.DevelopmentContext{Intent: []tcontext.ContextItem{item}}
}
