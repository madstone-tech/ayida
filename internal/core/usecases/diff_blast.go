package usecases

import (
	"slices"

	"github.com/madstone-tech/ayida/v2/internal/core/entities/arch"
)

// addBlastRadius sets the blast radius of each element and relationship
// change: every element that depends on the changed element, transitively,
// with the containment rule of `ayida query dependents --transitive`
// (FR-009). A relationship's changed element is its source. A removed change
// reads the older side, where its dependents still exist; every other change
// reads the newer side (FR-010). Each graph is built once.
func addBlastRadius(older, newer *arch.IR, changes []Change) {
	var graphs [2]*queryGraph
	graph := func(removed bool) (*arch.IR, *queryGraph) {
		side, ir := 1, newer
		if removed {
			side, ir = 0, older
		}
		if graphs[side] == nil {
			graphs[side] = newQueryGraph(ir)
		}
		return ir, graphs[side]
	}
	for i := range changes {
		c := &changes[i]
		ir, g := graph(c.Class == ClassRemoved)
		root, ok := blastRoot(ir, c)
		if !ok {
			continue
		}
		dist := g.closure(root, true, true)
		c.BlastRadius = make([]arch.Address, 0, len(dist))
		for a := range dist {
			c.BlastRadius = append(c.BlastRadius, a)
		}
		slices.Sort(c.BlastRadius)
		if len(c.BlastRadius) == 0 {
			c.BlastRadius = nil
		}
	}
}

// blastRoot is the element whose dependents a change affects.
func blastRoot(ir *arch.IR, c *Change) (arch.Address, bool) {
	switch c.Family {
	case FamilyElement:
		return c.Address, true
	case FamilyRelationship:
		r, ok := ir.Relationship(c.Address)
		return r.Source, ok
	}
	return "", false
}
