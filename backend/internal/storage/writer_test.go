package storage

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"threadline/internal/context"
)

// rawHistoryMarker is a string that must never appear in .threadline/ output;
// the writer derives everything from the DevelopmentContext only.
const rawHistoryMarker = "user said: secret raw history"

// initGit initializes a git repository at dir so manifests record a head.
func initGit(t *testing.T, dir string) {
	t.Helper()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v failed: %v\n%s", args, err, out)
		}
	}
	run("init", "-q", "-b", "main")
	run("config", "user.email", "test@example.com")
	run("config", "user.name", "Test")
	if err := os.WriteFile(filepath.Join(dir, "file.txt"), []byte("hello\n"), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	run("add", ".")
	run("commit", "-q", "-m", "initial")
}

func TestRenderContextMDHeadingsAndOrder(t *testing.T) {
	dc := validDC()
	out, err := RenderContextMD(dc)
	if err != nil {
		t.Fatalf("RenderContextMD: %v", err)
	}

	want := []string{
		"## Project Intent",
		"## Important Decisions",
		"## Discoveries",
		"## Constraints",
		"## Bug History",
		"## Important Relationships",
		"## Current State",
		"## Unfinished Work",
		"## Unresolved Questions",
		"## Next Steps",
	}
	last := -1
	for _, h := range want {
		idx := strings.Index(out, h)
		if idx < 0 {
			t.Fatalf("missing heading %q in:\n%s", h, out)
		}
		if idx < last {
			t.Fatalf("heading %q out of order", h)
		}
		last = idx
	}
}

func TestRenderContextMDItemFormat(t *testing.T) {
	dc := &context.DevelopmentContext{
		Intent: []context.ContextItem{
			{
				ID:         "intent-1",
				Summary:    "Build TaskFlow as a Vite React SPA.",
				Confidence: context.ConfidenceHigh,
				Evidence:   []context.EvidenceRef{{EventID: "evt-user-01"}, {EventID: "evt-user-02"}},
				Status:     context.StatusActive,
				Kind:       context.KindObserved,
			},
		},
	}
	out, err := RenderContextMD(dc)
	if err != nil {
		t.Fatalf("RenderContextMD: %v", err)
	}
	want := "- **intent-1** (high, observed, active) — Build TaskFlow as a Vite React SPA. [evidence: evt-user-01, evt-user-02]"
	if !strings.Contains(out, want) {
		t.Fatalf("item line mismatch.\nwant substring: %s\nin:\n%s", want, out)
	}
}

func TestRenderContextMDRejectsNil(t *testing.T) {
	if _, err := RenderContextMD(nil); err == nil {
		t.Fatalf("expected error for nil context")
	}
}

func TestBuildManifest(t *testing.T) {
	sess := testSession("ses-m")
	sess.SourceSessionIDs = []string{"ses-1", "ses-2"}
	m := BuildManifest(sess, "abc1234", 3)

	if m.Threadline.SchemaVersion != ManifestSchemaVersion {
		t.Fatalf("schemaVersion = %d", m.Threadline.SchemaVersion)
	}
	if m.Source.Type != "opencode" {
		t.Fatalf("source.type = %q", m.Source.Type)
	}
	if len(m.SourceSessionIDs) != 2 || m.SourceSessionIDs[1] != "ses-2" {
		t.Fatalf("sourceSessionIds = %v", m.SourceSessionIDs)
	}
	if m.Repository.Path != "/repo" || m.Repository.Worktree != "/repo" || m.Repository.VCS != "git" || m.Repository.Head != "abc1234" {
		t.Fatalf("repository = %+v", m.Repository)
	}
	if m.ContextVersion != 3 || m.GeneratedAt == "" {
		t.Fatalf("manifest = %+v", m)
	}
}

func TestSaveRepoArtifacts(t *testing.T) {
	worktree := t.TempDir()
	// Make it a git repo so the manifest records a head.
	initGit(t, worktree)

	sess := testSession("ses-save")
	sess.Context = &context.DevelopmentContext{
		Intent: []context.ContextItem{
			{
				ID:         "i-1",
				Summary:    "TaskFlow is a task app.",
				Confidence: context.ConfidenceHigh,
				Evidence:   []context.EvidenceRef{{EventID: "evt-1"}},
				Status:     context.StatusActive,
				Kind:       context.KindObserved,
			},
		},
	}

	written, manifest, err := SaveRepoArtifacts(worktree, sess)
	if err != nil {
		t.Fatalf("SaveRepoArtifacts: %v", err)
	}
	if len(written) != 2 || written[0] != ".threadline/context.md" || written[1] != ".threadline/manifest.json" {
		t.Fatalf("written = %v", written)
	}

	md, err := os.ReadFile(filepath.Join(worktree, ".threadline/context.md"))
	if err != nil {
		t.Fatalf("read context.md: %v", err)
	}
	if !strings.Contains(string(md), "## Project Intent") {
		t.Fatalf("context.md missing section:\n%s", md)
	}
	if manifest.ContextVersion != 1 {
		t.Fatalf("contextVersion = %d, want 1", manifest.ContextVersion)
	}
	if manifest.Repository.Head == "" {
		t.Fatalf("manifest head should be recorded in a git worktree")
	}

	// Second save increments the context version.
	_, manifest2, err := SaveRepoArtifacts(worktree, sess)
	if err != nil {
		t.Fatalf("second SaveRepoArtifacts: %v", err)
	}
	if manifest2.ContextVersion != 2 {
		t.Fatalf("contextVersion = %d, want 2", manifest2.ContextVersion)
	}

	// Manifest round-trips as JSON and never contains raw history: the marker
	// string was never part of the DevelopmentContext and must not appear.
	data, err := os.ReadFile(filepath.Join(worktree, ".threadline/manifest.json"))
	if err != nil {
		t.Fatalf("read manifest.json: %v", err)
	}
	var m ContextManifest
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("manifest not valid JSON: %v", err)
	}
	if m.ContextVersion != 2 {
		t.Fatalf("manifest on disk contextVersion = %d", m.ContextVersion)
	}
	if strings.Contains(string(data), rawHistoryMarker) || strings.Contains(string(md), rawHistoryMarker) {
		t.Fatalf(".threadline output leaked raw history content")
	}
	// context.md is derived purely from the DevelopmentContext.
	if !strings.Contains(string(md), "TaskFlow is a task app.") || !strings.Contains(string(md), "[evidence: evt-1]") {
		t.Fatalf("context.md does not render the DevelopmentContext:\n%s", md)
	}
}

func TestSaveRepoArtifactsNoContext(t *testing.T) {
	sess := testSession("ses-nc")
	if _, _, err := SaveRepoArtifacts(t.TempDir(), sess); err == nil {
		t.Fatalf("expected error saving session without context")
	}
}

func TestSaveRepoArtifactsEmptyWorktree(t *testing.T) {
	sess := testSession("ses-ew")
	sess.Context = validDC()
	sess.Project.Worktree = ""
	if _, _, err := SaveRepoArtifacts("", sess); err == nil {
		t.Fatalf("expected error for empty worktree")
	}
}
