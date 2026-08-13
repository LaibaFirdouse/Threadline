package opencode

import (
	"context"
	"path/filepath"
	"sort"
	"strings"

	"threadline/internal/discovery"
)

// Inspect returns the OpenCode projects whose repository is reachable from
// path: the project worktree or one of the project's directories contains
// path (or equals it), after symlink resolution. Each matching project is
// returned as a distinct Repository entry — projects sharing a directory
// (e.g. multiple projects for the same worktree) surface as separate entries
// so the caller can distinguish them instead of guessing.
//
// The catch-all "global" project (worktree "/", no vcs) is excluded unless a
// project_directory row explicitly points at path.
func (s *Source) Inspect(ctx context.Context, path string) ([]discovery.Repository, error) {
	target, err := canonicalPath(path)
	if err != nil {
		return nil, err
	}
	projects, err := s.loadProjects(ctx)
	if err != nil {
		return nil, err
	}
	var repos []discovery.Repository
	for _, p := range projects {
		if !p.reachableFrom(target) {
			continue
		}
		repos = append(repos, discovery.Repository{
			ID:          p.ID,
			Path:        target,
			Worktree:    p.Worktree,
			VCS:         p.VCS,
			Directories: append([]string(nil), p.Directories...),
		})
	}
	return repos, nil
}

// reachableFrom reports whether path is the project worktree, inside the
// worktree, or inside one of the project's directories. The global project is
// skipped unless a directory row matches directly.
func (p projectRow) reachableFrom(path string) bool {
	worktree := canonicalOrClean(p.Worktree)
	if worktree != "" && worktree != "/" {
		if pathWithin(worktree, path) {
			return true
		}
	}
	for _, d := range p.Directories {
		if pathWithin(canonicalOrClean(d), path) {
			return true
		}
	}
	return false
}

// Discover returns candidate OpenCode sessions belonging to repo. A session
// belongs to the repo when its directory is inside the repo root (the
// project worktree or any of the project's directories), after symlink
// resolution. Sessions are returned with metadata (id, title, agent, time
// range, message/part/todo counts) so the user can select.
//
// No sessions is reported as an explicit empty slice — the adapter never
// guesses.
func (s *Source) Discover(ctx context.Context, repo discovery.Repository) ([]discovery.Session, error) {
	roots := repoRoots(repo)
	sessions, err := s.loadSessions(ctx)
	if err != nil {
		return nil, err
	}
	out := []discovery.Session{}
	for _, sr := range sessions {
		dir := canonicalOrClean(sr.Directory)
		if !pathWithinAny(roots, dir) {
			continue
		}
		out = append(out, toSessionDTO(sr))
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].TimeCreated < out[j].TimeCreated
	})
	return out, nil
}

// toSessionDTO converts a sessionRow into the discovery.Session DTO.
func toSessionDTO(sr sessionRow) discovery.Session {
	return discovery.Session{
		ID:           sr.ID,
		Title:        sr.Title,
		Directory:    sr.Directory,
		Path:         sr.Path,
		Agent:        sr.Agent,
		Model:        sr.Model,
		Version:      sr.Version,
		TimeCreated:  sr.TimeCreated,
		TimeUpdated:  sr.TimeUpdated,
		TimeArchived: sr.TimeArchived,
		MessageCount: sr.MessageCount,
		PartCount:    sr.PartCount,
		TodoCount:    sr.TodoCount,
	}
}

// repoRoots returns the canonical roots of a repository: its worktree plus
// its project_directory rows (including 'git_worktree' rows). Empty and
// duplicate roots are removed.
func repoRoots(repo discovery.Repository) []string {
	seen := map[string]bool{}
	var roots []string
	add := func(p string) {
		c := canonicalOrClean(p)
		if c == "" || seen[c] {
			return
		}
		seen[c] = true
		roots = append(roots, c)
	}
	add(repo.Worktree)
	for _, d := range repo.Directories {
		add(d)
	}
	return roots
}

// canonicalPath absolutizes path and resolves symlinks. When the path does
// not exist, the cleaned absolute path is returned so inspection still works.
func canonicalPath(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	return canonicalOrClean(abs), nil
}

// canonicalOrClean resolves symlinks when the path exists; otherwise it
// returns the cleaned path. Missing DB paths (e.g. deleted worktrees) are
// compared by cleaned path.
func canonicalOrClean(p string) string {
	if p == "" {
		return ""
	}
	if resolved, err := filepath.EvalSymlinks(p); err == nil {
		return filepath.Clean(resolved)
	}
	return filepath.Clean(p)
}

// pathWithin reports whether p is inside root (root == p, or p is a
// descendant of root).
func pathWithin(root, p string) bool {
	if root == "" {
		return false
	}
	if root == p {
		return true
	}
	return strings.HasPrefix(p, root+string(filepath.Separator))
}

// pathWithinAny reports whether p is inside any root.
func pathWithinAny(roots []string, p string) bool {
	for _, r := range roots {
		if pathWithin(r, p) {
			return true
		}
	}
	return false
}
