package discovery

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// ErrNotRepository indicates the inspected path is not inside a git worktree.
var ErrNotRepository = errors.New("discovery: not a git repository")

// GitInfo is the repository identity derived from local git inspection:
// worktree root, VCS name, current branch, HEAD, and remotes.
//
// The HTTP API returns a reduced view (branch + head) per the frozen contract;
// the full struct is used internally (e.g. to fill manifest.repository).
type GitInfo struct {
	Root      string   `json:"root"`   // git worktree root
	VCS       string   `json:"vcs"`    // "git" when git reports a repo
	Branch    string   `json:"branch"` // current branch; "detached" when none
	Head      string   `json:"head"`   // full HEAD SHA
	ShortHead string   `json:"-"`      // short HEAD SHA (e.g. "c4935eb")
	Remotes   []string `json:"remotes,omitempty"`
}

// LocalID derives a stable, URL-safe repository id for a local path when the
// source has no OpenCode project record for it (used by the backend stub and
// by the inspect fallback). The real adapter replaces these with
// project.id values from opencode.db.
func LocalID(root string) string {
	sum := sha256.Sum256([]byte(root))
	return "local-" + hex.EncodeToString(sum[:])[:16]
}

// InspectGit inspects the repository at path using the git CLI. It returns
// ErrNotRepository (wrapped) when path is not inside a git worktree.
func InspectGit(path string) (*GitInfo, error) {
	root, err := gitOutput(path, "rev-parse", "--show-toplevel")
	if err != nil {
		return nil, fmt.Errorf("%w: %q: %v", ErrNotRepository, path, err)
	}

	branch, err := gitOutput(path, "symbolic-ref", "--short", "HEAD")
	if err != nil {
		branch = "detached"
	}

	head, err := gitOutput(path, "rev-parse", "HEAD")
	if err != nil {
		return nil, fmt.Errorf("discovery: no HEAD commit in %q: %w", root, err)
	}
	shortHead := head
	if len(shortHead) > 7 {
		shortHead = shortHead[:7]
	}

	gi := &GitInfo{
		Root:      strings.TrimSpace(root),
		VCS:       "git",
		Branch:    strings.TrimSpace(branch),
		Head:      strings.TrimSpace(head),
		ShortHead: shortHead,
		Remotes:   []string{},
	}

	if out, err := gitOutput(path, "remote", "-v"); err == nil {
		gi.Remotes = parseRemotes(out)
	}
	return gi, nil
}

// parseRemotes extracts remote names+URLs from `git remote -v` output.
// Rows look like: "origin\thttps://github.com/foo/bar.git (fetch)".
func parseRemotes(out string) []string {
	var remotes []string
	seen := map[string]bool{}
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		key := fields[0] + " " + fields[1]
		if !seen[key] {
			seen[key] = true
			remotes = append(remotes, strings.TrimSpace(key))
		}
	}
	return remotes
}

// gitOutput runs `git -C dir args...` and returns combined output.
func gitOutput(dir string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", dir}, args...)...)
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git %s failed: %w (%s)", strings.Join(args, " "), err, strings.TrimSpace(buf.String()))
	}
	return buf.String(), nil
}

// IsDir reports whether path exists and is a directory. Used to reject
// non-directory inspect targets before touching git.
func IsDir(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && fi.IsDir()
}
