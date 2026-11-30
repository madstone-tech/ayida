package gitrepo

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"

	"github.com/madstone-tech/ayida/v2/internal/adapters/gitrepo/gitrepotest"
	"github.com/madstone-tech/ayida/v2/internal/core/usecases"
)

var (
	first = map[string]string{
		"root.ayida.hcl":   "project \"p\" {}\n",
		"arch/a.ayida.hcl": "system \"a\" {}\n",
	}
	second = map[string]string{
		"root.ayida.hcl":   "project \"p\" {}\n",
		"arch/a.ayida.hcl": "system \"a\" {\n  description = \"second\"\n}\n",
	}
)

// TestSnapshotResolvesRevisions covers FR-013: commit identifiers, branch
// names and tag names, and the ~ suffix.
func TestSnapshotResolvesRevisions(t *testing.T) {
	t.Parallel()
	dir, hashes := gitrepotest.NewRepo(t, first, second)
	repo, err := git.PlainOpen(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.CreateTag("v1", plumbing.NewHash(hashes[0]), nil); err != nil {
		t.Fatal(err)
	}
	branch := plumbing.NewHashReference(plumbing.NewBranchReferenceName("feature"), plumbing.NewHash(hashes[0]))
	if err := repo.Storer.SetReference(branch); err != nil {
		t.Fatal(err)
	}
	for rev, want := range map[string]string{
		"HEAD":         hashes[1],
		"HEAD~1":       hashes[0],
		"feature":      hashes[0],
		"v1":           hashes[0],
		hashes[0][:7]:  hashes[0],
		hashes[1]:      hashes[1],
		"refs/tags/v1": hashes[0],
	} {
		snap, err := NewReader().Snapshot(t.Context(), dir, rev)
		if err != nil {
			t.Errorf("%s: %v", rev, err)
			continue
		}
		if snap.Commit != want || snap.Path != "." {
			t.Errorf("%s: commit %s path %q, want %s path \".\"", rev, snap.Commit, snap.Path, want)
		}
	}
}

// TestSnapshotProjectSubdirectory covers FR-015: -p names a directory of the
// repository, also through a symbolic link, and the snapshot holds only it.
func TestSnapshotProjectSubdirectory(t *testing.T) {
	t.Parallel()
	dir, _ := gitrepotest.NewRepo(t, first, second)
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(filepath.Join(dir, "arch"), link); err != nil {
		t.Fatal(err)
	}
	for _, root := range []string{filepath.Join(dir, "arch"), link} {
		snap, err := NewReader().Snapshot(t.Context(), root, "HEAD~1")
		if err != nil {
			t.Fatalf("%s: %v", root, err)
		}
		if snap.Path != "arch" {
			t.Errorf("%s: path %q, want arch", root, snap.Path)
		}
		b, err := fs.ReadFile(snap.FS, "a.ayida.hcl")
		if err != nil || string(b) != first["arch/a.ayida.hcl"] {
			t.Errorf("%s: a.ayida.hcl = %q, %v", root, b, err)
		}
		if _, err := fs.ReadFile(snap.FS, "root.ayida.hcl"); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%s: a file outside the project directory: %v, want fs.ErrNotExist", root, err)
		}
	}
}

// TestSnapshotErrors: each failure wraps its port error, so the use case
// maps it to a reason without reading the message.
func TestSnapshotErrors(t *testing.T) {
	t.Parallel()
	dir, _ := gitrepotest.NewRepo(t, first)
	if _, err := NewReader().Snapshot(t.Context(), dir, "v9.9"); !errors.Is(err, usecases.ErrUnknownRevision) {
		t.Errorf("unknown revision: %v, want ErrUnknownRevision", err)
	}
	if _, err := NewReader().Snapshot(t.Context(), dir, "HEAD~5"); !errors.Is(err, usecases.ErrUnknownRevision) {
		t.Errorf("revision before the first commit: %v, want ErrUnknownRevision", err)
	}
	if _, err := NewReader().Snapshot(t.Context(), t.TempDir(), "HEAD"); !errors.Is(err, usecases.ErrNoRepository) {
		t.Errorf("outside a repository: %v, want ErrNoRepository", err)
	}
}

// TestSnapshotMissingObject: a commit whose blob is not in the object store
// (a shallow or damaged clone) fails the read with ErrMissingObject.
func TestSnapshotMissingObject(t *testing.T) {
	t.Parallel()
	dir, _ := gitrepotest.NewRepo(t, first)
	h := plumbing.ComputeHash(plumbing.BlobObject, []byte(first["arch/a.ayida.hcl"])).String()
	if err := os.Remove(filepath.Join(dir, ".git", "objects", h[:2], h[2:])); err != nil {
		t.Fatal(err)
	}
	snap, err := NewReader().Snapshot(t.Context(), filepath.Join(dir, "arch"), "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fs.ReadFile(snap.FS, "a.ayida.hcl"); !errors.Is(err, usecases.ErrMissingObject) {
		t.Errorf("read: %v, want ErrMissingObject", err)
	}
}
