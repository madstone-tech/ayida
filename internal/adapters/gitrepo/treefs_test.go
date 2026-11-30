package gitrepo

import (
	"errors"
	"io"
	"io/fs"
	"slices"
	"sort"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/filemode"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/go-git/go-git/v5/plumbing/storer"
	"github.com/go-git/go-git/v5/storage/memory"

	"github.com/madstone-tech/ayida/v2/internal/core/usecases"
)

// entry is one tree entry of a test tree: a blob (with the target path for a
// symbolic link) or a gitlink.
type entry struct {
	mode filemode.FileMode
	data string
}

func file(data string) entry   { return entry{filemode.Regular, data} }
func link(target string) entry { return entry{filemode.Symlink, target} }

// newTestFS stores the entries in memory as git objects and returns the
// treeFS over their root tree.
func newTestFS(t *testing.T, entries map[string]entry) fs.FS {
	t.Helper()
	s := memory.NewStorage()
	return newTreeFS(s, writeTree(t, s, entries), usecases.ErrMissingObject)
}

func writeTree(t *testing.T, s storer.EncodedObjectStorer, entries map[string]entry) *object.Tree {
	t.Helper()
	subdirs := map[string]map[string]entry{}
	var tree object.Tree
	for name, e := range entries {
		if dir, rest, ok := strings.Cut(name, "/"); ok {
			if subdirs[dir] == nil {
				subdirs[dir] = map[string]entry{}
			}
			subdirs[dir][rest] = e
			continue
		}
		h := plumbing.NewHash("1111111111111111111111111111111111111111")
		if e.mode != filemode.Submodule {
			h = store(t, s, plumbing.BlobObject, func(w io.Writer) error { _, err := io.WriteString(w, e.data); return err })
		}
		tree.Entries = append(tree.Entries, object.TreeEntry{Name: name, Mode: e.mode, Hash: h})
	}
	for dir, sub := range subdirs {
		st := writeTree(t, s, sub)
		tree.Entries = append(tree.Entries, object.TreeEntry{Name: dir, Mode: filemode.Dir, Hash: st.Hash})
	}
	sort.Sort(object.TreeEntrySorter(tree.Entries))
	h := store(t, s, plumbing.TreeObject, nil, &tree)
	out, err := object.GetTree(s, h)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// store writes one object: a blob through write, or tree.
func store(t *testing.T, s storer.EncodedObjectStorer, typ plumbing.ObjectType, write func(io.Writer) error, tree ...*object.Tree) plumbing.Hash {
	t.Helper()
	obj := s.NewEncodedObject()
	if len(tree) > 0 {
		if err := tree[0].Encode(obj); err != nil {
			t.Fatal(err)
		}
	} else {
		obj.SetType(typ)
		w, err := obj.Writer()
		if err != nil {
			t.Fatal(err)
		}
		if err := write(w); err != nil {
			t.Fatal(err)
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
	}
	h, err := s.SetEncodedObject(obj)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

// TestTreeFSConforms runs the standard file system checks on nested
// directories.
func TestTreeFSConforms(t *testing.T) {
	t.Parallel()
	fsys := newTestFS(t, map[string]entry{
		"a.ayida.hcl":     file("a"),
		"dir/b.ayida.hcl": file("bb"),
		"dir/sub/c.md":    file("ccc"),
		"dir/sub/d-e.md":  file(""),
		"dir-x/f.md":      file("f"),
	})
	if err := fstest.TestFS(fsys, "a.ayida.hcl", "dir/b.ayida.hcl", "dir/sub/c.md", "dir/sub/d-e.md", "dir-x/f.md"); err != nil {
		t.Fatal(err)
	}
}

// TestTreeFSRejectsInvalidNames: only fs.ValidPath names open.
func TestTreeFSRejectsInvalidNames(t *testing.T) {
	t.Parallel()
	fsys := newTestFS(t, map[string]entry{"a.md": file("a")})
	for _, name := range []string{"../x", "/a.md", "./a.md", "a.md/"} {
		if _, err := fsys.Open(name); err == nil {
			t.Errorf("Open(%q) succeeded, want an error", name)
		}
	}
}

// TestTreeFSSymbolicLinks follows research R3: a link resolves only inside
// the snapshot, and a submodule is not there at all.
func TestTreeFSSymbolicLinks(t *testing.T) {
	t.Parallel()
	fsys := newTestFS(t, map[string]entry{
		"a.ayida.hcl":     file("a"),
		"dir/b.ayida.hcl": file("b"),
		"to-b.ayida.hcl":  link("dir/b.ayida.hcl"),
		"dir/up.md":       link("../a.ayida.hcl"),
		"to-dir":          link("dir"),
		"out.md":          link("../outside.md"),
		"abs.md":          link("/etc/passwd"),
		"dangling.md":     link("nope.md"),
		"loop1":           link("loop2"),
		"loop2":           link("loop1"),
		"vendored":        {filemode.Submodule, ""},
	})
	for name, want := range map[string]string{"to-b.ayida.hcl": "b", "dir/up.md": "a", "to-dir/b.ayida.hcl": "b"} {
		if b, err := fs.ReadFile(fsys, name); err != nil || string(b) != want {
			t.Errorf("%s = %q, %v; want %q", name, b, err, want)
		}
	}
	for _, name := range []string{"out.md", "abs.md", "dangling.md", "loop1", "vendored", "vendored/x"} {
		if _, err := fs.ReadFile(fsys, name); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%s: %v, want fs.ErrNotExist", name, err)
		}
	}
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	if slices.Contains(names, "vendored") || !slices.IsSorted(names) {
		t.Errorf("ReadDir(.) = %v, want sorted and without the submodule", names)
	}
}
