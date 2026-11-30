package gitrepo

import (
	"errors"
	"path/filepath"
	"slices"
	"testing"

	"github.com/madstone-tech/ayida/v2/internal/adapters/gitrepo/gitrepotest"
	"github.com/madstone-tech/ayida/v2/internal/core/usecases"
)

// TestRevisionsListsEveryKindOfRef: shell completion offers HEAD first, then
// the branches, the tags and the remote-tracking branches, each sorted. The
// symbolic origin/HEAD would duplicate origin/main, so it is left out.
func TestRevisionsListsEveryKindOfRef(t *testing.T) {
	t.Parallel()
	dir, _ := gitrepotest.NewRepo(t, first)
	for _, name := range []string{"refs/heads/zeta", "refs/heads/alpha", "refs/tags/v1.0.0",
		"refs/tags/v0.9.0", "refs/remotes/origin/main"} {
		gitrepotest.Ref(t, dir, name)
	}
	gitrepotest.SymbolicRef(t, dir, "refs/remotes/origin/HEAD", "refs/remotes/origin/main")

	// The project is a subdirectory: the repository is found above it.
	got, err := NewReader().Revisions(filepath.Join(dir, "arch"))
	if err != nil {
		t.Fatal(err)
	}
	want := []Ref{
		{"HEAD", "current commit"},
		{"alpha", "branch"}, {"master", "branch"}, {"zeta", "branch"},
		{"v0.9.0", "tag"}, {"v1.0.0", "tag"},
		{"origin/main", "remote branch"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("Revisions:\n got %v\nwant %v", got, want)
	}
}

func TestRevisionsOutsideARepository(t *testing.T) {
	t.Parallel()
	_, err := NewReader().Revisions(t.TempDir())
	if !errors.Is(err, usecases.ErrNoRepository) {
		t.Errorf("err = %v, want ErrNoRepository", err)
	}
}
