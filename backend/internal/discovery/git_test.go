package discovery

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// initGitRepo creates a throwaway git repository in a temp dir and returns its
// root path. The caller owns cleanup.
func initGitRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v failed: %v\n%s", args, err, out)
		}
	}

	run("init", "-q", "-b", "main")
	// Configure a local identity so commit works in sandboxed environments.
	run("config", "user.email", "test@example.com")
	run("config", "user.name", "Test")
	if err := os.WriteFile(filepath.Join(dir, "file.txt"), []byte("hello\n"), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	run("add", ".")
	run("commit", "-q", "-m", "initial")
	run("remote", "add", "origin", "https://github.com/example/demo.git")
	return dir
}

func TestInspectGit(t *testing.T) {
	dir := initGitRepo(t)

	gi, err := InspectGit(dir)
	if err != nil {
		t.Fatalf("InspectGit(%q): %v", dir, err)
	}
	if gi.Root != dir {
		t.Fatalf("root = %q, want %q", gi.Root, dir)
	}
	if gi.VCS != "git" {
		t.Fatalf("vcs = %q, want git", gi.VCS)
	}
	if gi.Branch != "main" {
		t.Fatalf("branch = %q, want main", gi.Branch)
	}
	if len(gi.Head) != 40 {
		t.Fatalf("head = %q, want 40-hex SHA", gi.Head)
	}
	if gi.ShortHead != gi.Head[:7] {
		t.Fatalf("shortHead = %q, want %q", gi.ShortHead, gi.Head[:7])
	}
	if len(gi.Remotes) == 0 || gi.Remotes[0] != "origin https://github.com/example/demo.git" {
		t.Fatalf("remotes = %v, want origin url", gi.Remotes)
	}
}

func TestInspectGitNonRepo(t *testing.T) {
	dir := t.TempDir()
	if _, err := InspectGit(dir); err == nil {
		t.Fatalf("expected error for non-repository %q", dir)
	}
}

func TestParseRemotesDedupes(t *testing.T) {
	out := "origin\thttps://github.com/a/b.git (fetch)\norigin\thttps://github.com/a/b.git (push)\nupstream\thttps://github.com/x/y.git (fetch)\n"
	remotes := parseRemotes(out)
	if len(remotes) != 2 {
		t.Fatalf("remotes = %v, want 2 unique entries", remotes)
	}
	if remotes[0] != "origin https://github.com/a/b.git" {
		t.Fatalf("remotes[0] = %q", remotes[0])
	}
}
