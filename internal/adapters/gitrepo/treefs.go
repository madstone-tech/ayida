package gitrepo

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/filemode"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/go-git/go-git/v5/plumbing/storer"
)

// maxHops bounds the symbolic links followed for one name, as the operating
// system does, so a loop ends (research R3).
const maxHops = 40

// treeFS is a read-only fs.FS over one git tree: the project directory of a
// commit (research R3). It lists a directory when asked and reads a blob only
// when a file is opened, so large files the loader never opens are never read.
//
// A symbolic link is followed only while its target stays inside the tree, so
// the snapshot holds the same files that os.Root gives on disk. A submodule
// has no blob and is not listed.
type treeFS struct {
	s    storer.EncodedObjectStorer
	root *object.Tree
	// missing is the error for an object the store does not hold; it wraps
	// usecases.ErrMissingObject.
	missing error
}

func newTreeFS(s storer.EncodedObjectStorer, root *object.Tree, missing error) *treeFS {
	return &treeFS{s: s, root: root, missing: missing}
}

// node is a resolved name: a directory, or the entry of a file.
type node struct {
	dir   *object.Tree
	entry object.TreeEntry
}

// Open implements fs.FS.
func (f *treeFS) Open(name string) (fs.File, error) {
	n, err := f.resolve("open", name)
	if err != nil {
		return nil, err
	}
	if n.dir != nil {
		entries, err := f.list("open", name, n.dir)
		if err != nil {
			return nil, err
		}
		return &dirFile{info: dirInfo(name), entries: entries}, nil
	}
	data, err := f.blob(n.entry.Hash)
	if err != nil {
		return nil, f.fail("open", name, err)
	}
	info := fileInfo{name: path.Base(name), size: int64(len(data)), mode: fileMode(n.entry.Mode)}
	return &blobFile{info: info, Reader: bytes.NewReader(data)}, nil
}

// ReadDir implements fs.ReadDirFS.
func (f *treeFS) ReadDir(name string) ([]fs.DirEntry, error) {
	n, err := f.resolve("readdir", name)
	if err != nil {
		return nil, err
	}
	if n.dir == nil {
		return nil, &fs.PathError{Op: "readdir", Path: name, Err: errors.New("not a directory")}
	}
	return f.list("readdir", name, n.dir)
}

// Stat implements fs.StatFS. It follows symbolic links, as os.Stat does.
func (f *treeFS) Stat(name string) (fs.FileInfo, error) {
	n, err := f.resolve("stat", name)
	if err != nil {
		return nil, err
	}
	if n.dir != nil {
		return dirInfo(name), nil
	}
	size, err := f.s.EncodedObjectSize(n.entry.Hash)
	if err != nil {
		return nil, f.fail("stat", name, err)
	}
	return fileInfo{name: path.Base(name), size: size, mode: fileMode(n.entry.Mode)}, nil
}

// resolve walks name from the root, following symbolic links that stay
// inside the tree.
func (f *treeFS) resolve(op, name string) (node, error) {
	if !fs.ValidPath(name) {
		return node{}, &fs.PathError{Op: op, Path: name, Err: fs.ErrInvalid}
	}
	notExist := &fs.PathError{Op: op, Path: name, Err: fs.ErrNotExist}
	parts, dir, at, hops := split(name), f.root, []string(nil), 0
	for i := 0; i < len(parts); i++ {
		e, ok := find(dir, parts[i])
		switch {
		case !ok:
			return node{}, notExist
		case e.Mode == filemode.Dir:
			sub, err := object.GetTree(f.s, e.Hash)
			if err != nil {
				return node{}, f.fail(op, name, err)
			}
			dir, at = sub, append(at, parts[i])
		case e.Mode == filemode.Symlink:
			if hops++; hops > maxHops {
				return node{}, notExist
			}
			target, err := f.blob(e.Hash)
			if err != nil {
				return node{}, f.fail(op, name, err)
			}
			joined := path.Join(path.Join(at...), string(target))
			if path.IsAbs(string(target)) || !fs.ValidPath(joined) {
				return node{}, notExist
			}
			parts, dir, at, i = append(split(joined), parts[i+1:]...), f.root, nil, -1
		case isFile(e.Mode) && i == len(parts)-1:
			return node{entry: e}, nil
		default:
			// A file used as a directory, or a submodule.
			return node{}, notExist
		}
	}
	return node{dir: dir}, nil
}

// list returns a directory's entries sorted by name, without submodules.
func (f *treeFS) list(op, name string, dir *object.Tree) ([]fs.DirEntry, error) {
	out := make([]fs.DirEntry, 0, len(dir.Entries))
	for _, e := range dir.Entries {
		if e.Mode == filemode.Dir || e.Mode == filemode.Symlink || isFile(e.Mode) {
			out = append(out, dirEntry{fs: f, entry: e, dir: name})
		}
	}
	// Git orders a directory as if its name ended in "/"; fs.ReadDir sorts by
	// name.
	slices.SortFunc(out, func(a, b fs.DirEntry) int { return strings.Compare(a.Name(), b.Name()) })
	return out, nil
}

// blob reads one blob whole.
func (f *treeFS) blob(h plumbing.Hash) ([]byte, error) {
	b, err := object.GetBlob(f.s, h)
	if err != nil {
		return nil, err
	}
	r, err := b.Reader()
	if err != nil {
		return nil, err
	}
	defer func() { _ = r.Close() }() // read-only; a close error loses nothing
	return io.ReadAll(r)
}

// fail wraps a store error, mapping a missing object to f.missing.
func (f *treeFS) fail(op, name string, err error) error {
	if errors.Is(err, plumbing.ErrObjectNotFound) {
		err = f.missing
	}
	return &fs.PathError{Op: op, Path: name, Err: err}
}

func split(name string) []string {
	if name == "." {
		return nil
	}
	return strings.Split(name, "/")
}

func find(dir *object.Tree, name string) (object.TreeEntry, bool) {
	for _, e := range dir.Entries {
		if e.Name == name {
			return e, true
		}
	}
	return object.TreeEntry{}, false
}

func isFile(m filemode.FileMode) bool {
	return m == filemode.Regular || m == filemode.Executable || m == filemode.Deprecated
}

func fileMode(m filemode.FileMode) fs.FileMode {
	if m == filemode.Executable {
		return 0o555
	}
	return 0o444
}

// dirEntry is one listed entry. Info is read only when asked, and describes
// a symbolic link itself, as os.Lstat does.
type dirEntry struct {
	fs    *treeFS
	entry object.TreeEntry
	dir   string
}

func (d dirEntry) Name() string { return d.entry.Name }
func (d dirEntry) IsDir() bool  { return d.entry.Mode == filemode.Dir }
func (d dirEntry) Type() fs.FileMode {
	switch d.entry.Mode {
	case filemode.Dir:
		return fs.ModeDir
	case filemode.Symlink:
		return fs.ModeSymlink
	}
	return 0
}

func (d dirEntry) Info() (fs.FileInfo, error) {
	name := path.Join(d.dir, d.entry.Name)
	if d.IsDir() {
		return dirInfo(name), nil
	}
	size, err := d.fs.s.EncodedObjectSize(d.entry.Hash)
	if err != nil {
		return nil, d.fs.fail("stat", name, err)
	}
	mode := fileMode(d.entry.Mode)
	if d.entry.Mode == filemode.Symlink {
		mode = fs.ModeSymlink | 0o777
	}
	return fileInfo{name: d.entry.Name, size: size, mode: mode}, nil
}

// fileInfo describes a file or directory of the snapshot. A commit records no
// modification time per file, so it is zero.
type fileInfo struct {
	name string
	size int64
	mode fs.FileMode
}

func dirInfo(name string) fileInfo {
	return fileInfo{name: path.Base(name), mode: fs.ModeDir | 0o555}
}

func (i fileInfo) Name() string       { return i.name }
func (i fileInfo) Size() int64        { return i.size }
func (i fileInfo) Mode() fs.FileMode  { return i.mode }
func (i fileInfo) ModTime() time.Time { return time.Time{} }
func (i fileInfo) IsDir() bool        { return i.mode.IsDir() }
func (i fileInfo) Sys() any           { return nil }

// blobFile is an opened file: its bytes are already read.
type blobFile struct {
	info fileInfo
	*bytes.Reader
}

func (b *blobFile) Stat() (fs.FileInfo, error) { return b.info, nil }
func (b *blobFile) Close() error               { return nil }

// dirFile is an opened directory.
type dirFile struct {
	info    fileInfo
	entries []fs.DirEntry
	offset  int
}

func (d *dirFile) Stat() (fs.FileInfo, error) { return d.info, nil }
func (d *dirFile) Close() error               { return nil }
func (d *dirFile) Read([]byte) (int, error) {
	return 0, &fs.PathError{Op: "read", Path: d.info.name, Err: errors.New("is a directory")}
}

// ReadDir implements fs.ReadDirFile.
func (d *dirFile) ReadDir(n int) ([]fs.DirEntry, error) {
	rest := d.entries[d.offset:]
	if n <= 0 {
		d.offset = len(d.entries)
		return rest, nil
	}
	if len(rest) == 0 {
		return nil, io.EOF
	}
	n = min(n, len(rest))
	d.offset += n
	return rest[:n], nil
}
