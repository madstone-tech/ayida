package usecases

import (
	"slices"
	"testing"

	"github.com/madstone-tech/ayida/v2/internal/core/entities/arch"
)

// blastIR: customer → web → api → db, and a worker inside the payments
// system that also calls api. In the newer side, web no longer calls api.
func blastIRs() (older, newer *arch.IR) {
	s := arch.Address("system.payments")
	cust, web, api, db, worker := arch.Address("person.customer"), arch.Address("container.web"),
		arch.Address("container.api"), arch.Address("container.db"), arch.Address("component.worker")
	els := []arch.Element{
		el(arch.KindPerson, "customer", ""), el(arch.KindSystem, "payments", ""),
		el(arch.KindContainer, "web", s), el(arch.KindContainer, "api", s), el(arch.KindContainer, "db", s),
		el(arch.KindComponent, "worker", api),
	}
	rels := []arch.Relationship{
		rl(cust, "web", web, "", ""), rl(web, "api", api, "", ""), rl(api, "db", db, "", ""),
		rl(worker, "db", db, "", ""), rl(db, "api", api, "", ""), // a cycle
	}
	older = arch.NewIR(arch.Project{Name: "p"}, els, rels, nil, nil, nil)
	newer = arch.NewIR(arch.Project{Name: "p"}, els, slices.Delete(slices.Clone(rels), 1, 2), nil, nil, nil)
	return older, newer
}

// TestBlastRadius covers FR-009 to FR-011.
func TestBlastRadius(t *testing.T) {
	t.Parallel()
	older, newer := blastIRs()
	changes := []Change{
		{Class: ClassAttributeChanged, Family: FamilyElement, Address: "container.api"},
		{Class: ClassRemoved, Family: FamilyRelationship, Address: "container.web.uses.api"},
		{Class: ClassAttributeChanged, Family: FamilyRelationship, Address: "container.api.uses.db"},
		{Class: ClassRemoved, Family: FamilyElement, Address: "container.api"},
		{Class: ClassAttributeChanged, Family: FamilyElement, Address: "component.worker"},
		{Class: ClassAttributeChanged, Family: FamilyEnvironment, Address: "deployment.prod"},
	}
	addBlastRadius(older, newer, changes)
	want := [][]arch.Address{
		// Newer side: db calls api, and worker calls db. Worker is inside api,
		// and query dependents --transitive reports it too (same rule).
		{"component.worker", "container.db"},
		// A removed relationship's source, on the older side.
		{"person.customer"},
		// The source of api.uses.db is api, on the newer side.
		{"component.worker", "container.db"},
		// Removed: the older side, where web and customer still call api.
		{"component.worker", "container.db", "container.web", "person.customer"},
		// Nothing calls worker.
		nil,
		// Not an element or a relationship.
		nil,
	}
	for i, c := range changes {
		if !slices.Equal(c.BlastRadius, want[i]) {
			t.Errorf("%s %s: blast radius %v, want %v", c.Class, c.Address, c.BlastRadius, want[i])
		}
	}
}
