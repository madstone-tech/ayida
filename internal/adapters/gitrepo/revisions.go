package gitrepo

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/go-git/go-git/v5/plumbing"
)

// Ref is one revision name that a diff range can use.
type Ref struct {
	Name string
	Kind string // "current commit", "branch", "tag" or "remote branch"
}

// Revisions lists the revision names of the repository that holds root, for
// shell completion: HEAD, then the local branches, the tags and the
// remote-tracking branches, each group sorted by name. The symbolic HEAD of a
// remote is left out, because the branch it points to is listed.
func (r *Reader) Revisions(root string) ([]Ref, error) {
	repo, _, _, err := openRepo(root)
	if err != nil {
		return nil, err
	}
	iter, err := repo.References()
	if err != nil {
		return nil, fmt.Errorf("listing the references of %s: %w", root, err)
	}
	var branches, tags, remotes []Ref
	err = iter.ForEach(func(ref *plumbing.Reference) error {
		name := ref.Name()
		switch {
		case name.IsBranch():
			branches = append(branches, Ref{Name: name.Short(), Kind: "branch"})
		case name.IsTag():
			tags = append(tags, Ref{Name: name.Short(), Kind: "tag"})
		case name.IsRemote() && ref.Type() == plumbing.HashReference:
			remotes = append(remotes, Ref{Name: name.Short(), Kind: "remote branch"})
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("listing the references of %s: %w", root, err)
	}
	out := []Ref{{Name: "HEAD", Kind: "current commit"}}
	for _, group := range [][]Ref{branches, tags, remotes} {
		slices.SortFunc(group, func(a, b Ref) int { return cmp.Compare(a.Name, b.Name) })
		out = append(out, group...)
	}
	return out, nil
}
