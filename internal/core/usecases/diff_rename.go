package usecases

import (
	"strings"

	"github.com/madstone-tech/ayida/v2/internal/core/entities/arch"
)

// renameMap holds the renames of the newer side's moved blocks (FR-002).
// The older side's moved blocks are history the newer side already holds.
type renameMap struct {
	next map[arch.Address]arch.Address
}

// newRenameMap builds the map from the moves of the newer IR.
func newRenameMap(moves []arch.Move) renameMap {
	m := renameMap{next: make(map[arch.Address]arch.Address, len(moves))}
	for _, mv := range moves {
		m.next[mv.From] = mv.To
	}
	return m
}

// resolve follows a's chain of renames to its last address, and reports
// whether a was renamed. Validation refuses a cycle (moved_from_declared),
// but the walk stops on one anyway.
func (m renameMap) resolve(a arch.Address) (arch.Address, bool) {
	cur, seen := a, map[arch.Address]bool{a: true}
	for {
		to, ok := m.next[cur]
		if !ok || seen[to] {
			return cur, cur != a
		}
		seen[to] = true
		cur = to
	}
}

// rewrite returns an element address after its renames, and a relationship
// address with its source segment renamed. Every other address holds no
// element segment and comes back unchanged.
func (m renameMap) rewrite(a arch.Address) arch.Address {
	if len(m.next) == 0 || !arch.ValidElementKind(a.Prefix()) {
		return a
	}
	s := string(a)
	kind, rest, _ := strings.Cut(s, ".")
	name, tail, hasTail := strings.Cut(rest, ".")
	to, _ := m.resolve(arch.Address(kind + "." + name))
	if !hasTail {
		return to
	}
	return arch.Address(string(to) + "." + tail)
}

// rewriteAll rewrites each address of a list.
func (m renameMap) rewriteAll(as []arch.Address) []arch.Address {
	out := make([]arch.Address, len(as))
	for i, a := range as {
		out[i] = m.rewrite(a)
	}
	return out
}
