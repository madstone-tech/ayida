// Package gitrepo reads the history of the repository that holds a project,
// in process with go-git, so no git program is needed (feature 024, FR-014).
// It is the only importer of go-git (research R13).
package gitrepo

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/filemode"
	"github.com/go-git/go-git/v5/plumbing/object"

	"github.com/madstone-tech/ayida/v2/internal/core/usecases"
)

// Reader implements usecases.HistoryReader.
type Reader struct{}

// NewReader returns the git history reader.
func NewReader() *Reader { return &Reader{} }

// historyError is a failure with the message the user reads. It unwraps to
// the port error that names the reason.
type historyError struct {
	msg  string
	kind error
}

func (e *historyError) Error() string { return e.msg }
func (e *historyError) Unwrap() error { return e.kind }

// Snapshot returns the project directory root as it is in commit rev
// (research R4). The repository is found from root upwards, linked worktrees
// included, and the project path is root relative to the worktree after
// symbolic links are resolved on both.
func (r *Reader) Snapshot(_ context.Context, root, rev string) (usecases.Snapshot, error) {
	repo, top, rel, err := openRepo(root)
	if err != nil {
		return usecases.Snapshot{}, err
	}
	missing := &historyError{kind: usecases.ErrMissingObject,
		msg: fmt.Sprintf("revision %q is not complete in %s (shallow clone?)", rev, top)}

	tree, hash, err := commitTree(repo, rev)
	switch {
	case errors.Is(err, plumbing.ErrObjectNotFound):
		return usecases.Snapshot{}, missing
	case err != nil:
		return usecases.Snapshot{}, &historyError{kind: usecases.ErrUnknownRevision,
			msg: fmt.Sprintf("revision %q not found in %s", rev, top)}
	}
	rel = filepath.ToSlash(rel)
	sub, err := subtree(repo, tree, rel)
	if err != nil {
		return usecases.Snapshot{}, missing
	}
	return usecases.Snapshot{Commit: hash.String(), Path: rel, FS: newTreeFS(repo.Storer, sub, missing)}, nil
}

// openRepo opens the repository that holds root. It returns the repository,
// its worktree root and the path of root relative to that worktree root.
func openRepo(root string) (repo *git.Repository, top, rel string, err error) {
	dir, err := realPath(root)
	if err != nil {
		return nil, "", "", fmt.Errorf("reading project root %s: %w", root, err)
	}
	noRepo := &historyError{kind: usecases.ErrNoRepository,
		msg: root + " is not inside a git repository; use --from-export to compare against an export"}
	repo, err = git.PlainOpenWithOptions(dir, &git.PlainOpenOptions{DetectDotGit: true, EnableDotGitCommonDir: true})
	if errors.Is(err, git.ErrRepositoryNotExists) {
		return nil, "", "", noRepo
	}
	if err != nil {
		return nil, "", "", fmt.Errorf("opening the repository of %s: %w", root, err)
	}
	wt, err := repo.Worktree()
	if errors.Is(err, git.ErrIsBareRepository) {
		return nil, "", "", noRepo
	}
	if err != nil {
		return nil, "", "", fmt.Errorf("opening the worktree of %s: %w", root, err)
	}
	top, err = realPath(wt.Filesystem.Root())
	if err != nil {
		return nil, "", "", fmt.Errorf("reading the repository root: %w", err)
	}
	rel, err = filepath.Rel(top, dir)
	if err != nil || !filepath.IsLocal(rel) {
		return nil, "", "", noRepo
	}
	return repo, top, rel, nil
}

// commitTree resolves rev to a commit and returns its root tree.
func commitTree(repo *git.Repository, rev string) (*object.Tree, plumbing.Hash, error) {
	h, err := repo.ResolveRevision(plumbing.Revision(rev))
	if err != nil {
		return nil, plumbing.ZeroHash, err
	}
	commit, err := repo.CommitObject(*h)
	if err != nil {
		return nil, plumbing.ZeroHash, err
	}
	tree, err := commit.Tree()
	return tree, *h, err
}

// subtree returns the tree at rel in root. A path the commit does not hold is
// an empty tree, so the loader reports that the revision has no source there.
func subtree(repo *git.Repository, root *object.Tree, rel string) (*object.Tree, error) {
	if rel == "." {
		return root, nil
	}
	e, err := root.FindEntry(rel)
	if err != nil || e.Mode != filemode.Dir {
		return &object.Tree{}, nil
	}
	return object.GetTree(repo.Storer, e.Hash)
}

// realPath returns the absolute path with every symbolic link resolved
// (macOS /tmp is /private/tmp).
func realPath(p string) (string, error) {
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(abs)
}
