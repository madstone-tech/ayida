// Package gitrepotest creates git repositories for tests with go-git, so no
// test needs a git program (feature 024, research R12).
package gitrepotest

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
)

// NewRepo initialises a repository in a new temporary directory and commits
// each file map in order. A map is the complete tree of its commit: a file of
// the previous commit that the map does not hold is deleted. Keys are
// slash-separated paths relative to the repository root. It returns the
// repository directory and the full hash of each commit, oldest first.
func NewRepo(t testing.TB, commits ...map[string]string) (dir string, hashes []string) {
	t.Helper()
	dir = t.TempDir()
	if _, err := git.PlainInit(dir, false); err != nil {
		t.Fatalf("git init: %v", err)
	}
	for _, files := range commits {
		hashes = append(hashes, Commit(t, dir, files))
	}
	return dir, hashes
}

// Commit makes files the complete tree of the repository at dir and commits
// it. It returns the full hash of the commit.
func Commit(t testing.TB, dir string, files map[string]string) string {
	t.Helper()
	repo, err := git.PlainOpen(dir)
	if err != nil {
		t.Fatalf("git open: %v", err)
	}
	wt, err := repo.Worktree()
	if err != nil {
		t.Fatalf("worktree: %v", err)
	}
	idx, err := repo.Storer.Index()
	if err != nil {
		t.Fatalf("git index: %v", err)
	}
	for _, e := range idx.Entries {
		if _, keep := files[e.Name]; !keep {
			if _, err := wt.Remove(e.Name); err != nil {
				t.Fatalf("git rm %s: %v", e.Name, err)
			}
		}
	}
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		full := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(files[name]), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := wt.Add(name); err != nil {
			t.Fatalf("git add %s: %v", name, err)
		}
	}
	// A fixed time keeps the hashes stable from run to run.
	when := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	sig := &object.Signature{Name: "ayida test", Email: "test@ayida.invalid", When: when}
	h, err := wt.Commit(fmt.Sprintf("commit with %d files", len(files)),
		&git.CommitOptions{Author: sig, Committer: sig, AllowEmptyCommits: true})
	if err != nil {
		t.Fatalf("git commit: %v", err)
	}
	return h.String()
}

// Ref points the full reference name, for example refs/heads/feature,
// refs/tags/v1.0.0 or refs/remotes/origin/main, at the HEAD commit of the
// repository at dir.
func Ref(t testing.TB, dir, name string) {
	t.Helper()
	repo, err := git.PlainOpen(dir)
	if err != nil {
		t.Fatalf("git open: %v", err)
	}
	head, err := repo.Head()
	if err != nil {
		t.Fatalf("git rev-parse HEAD: %v", err)
	}
	if err := repo.Storer.SetReference(plumbing.NewHashReference(plumbing.ReferenceName(name), head.Hash())); err != nil {
		t.Fatalf("git update-ref %s: %v", name, err)
	}
}

// SymbolicRef points the full reference name at target, as a clone points
// refs/remotes/origin/HEAD at the default branch of the remote.
func SymbolicRef(t testing.TB, dir, name, target string) {
	t.Helper()
	repo, err := git.PlainOpen(dir)
	if err != nil {
		t.Fatalf("git open: %v", err)
	}
	ref := plumbing.NewSymbolicReference(plumbing.ReferenceName(name), plumbing.ReferenceName(target))
	if err := repo.Storer.SetReference(ref); err != nil {
		t.Fatalf("git symbolic-ref %s: %v", name, err)
	}
}
