package usecases

import (
	"github.com/madstone-tech/ayida/v2/internal/core/entities/arch"
)

// compareIRs returns the changes from older to newer, sorted by class, then
// address, then old address (FR-022). The newer side's moved blocks apply
// first: an older element matches the newer element at its last renamed
// address, and every reference to it compares equal to the renamed one
// (FR-002, FR-003). Positions, element names and relationship local names
// are never read: the address holds the name, and a position is not a change
// (FR-007, research R7).
//
// BlastRadius is left empty; addBlastRadius fills it.
func compareIRs(older, newer *arch.IR) []Change {
	rn := newRenameMap(newer.Moves)
	out := compareLogical(older, newer, rn)
	out = append(out, compareDeployment(older, newer, rn)...)
	out = append(out, compareViews(older, newer, rn)...)
	if out == nil {
		out = []Change{}
	}
	sortChanges(out)
	return out
}

// matcher pairs the items of one family by address and compares each pair.
type matcher[T any] struct {
	family ChangeFamily
	// addr is the item's own address.
	addr func(T) arch.Address
	// key is an older item's address on the newer side, after renames.
	key func(T) arch.Address
	// kind is the element kind for the element family, else nil.
	kind func(T) string
	// compare returns the changes of a matched pair, given the original
	// older item.
	compare func(old, new T) []Change
}

// run reports an unmatched older item as removed at its own address, an
// unmatched newer item as added, and compares the rest.
func (m matcher[T]) run(older, newer []T) []Change {
	at := make(map[arch.Address]int, len(newer))
	for i, n := range newer {
		at[m.addr(n)] = i
	}
	matched := make([]bool, len(newer))
	var out []Change
	for _, o := range older {
		i, ok := at[m.key(o)]
		if !ok {
			out = append(out, Change{Class: ClassRemoved, Family: m.family, Kind: m.kindOf(o), Address: m.addr(o)})
			continue
		}
		matched[i] = true
		out = append(out, m.compare(o, newer[i])...)
	}
	for i, n := range newer {
		if !matched[i] {
			out = append(out, Change{Class: ClassAdded, Family: m.family, Kind: m.kindOf(n), Address: m.addr(n)})
		}
	}
	return out
}

func (m matcher[T]) kindOf(v T) string {
	if m.kind == nil {
		return ""
	}
	return m.kind(v)
}

// attributeChange returns one attribute_changed change for d, or none when d is
// empty.
func attributeChange(family ChangeFamily, kind string, at arch.Address, d changeDetails) []Change {
	if len(d) == 0 {
		return nil
	}
	c, _ := NewChange(Change{Class: ClassAttributeChanged, Family: family, Kind: kind, Address: at, Details: d})
	return []Change{c}
}
