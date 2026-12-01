package usecases

import (
	"testing"

	"github.com/madstone-tech/ayida/v2/internal/core/entities/arch"
)

// TestCompareIdentical: the same architecture, with every source position
// moved, has no change (FR-007).
func TestCompareIdentical(t *testing.T) {
	t.Parallel()
	els, rels := base()
	moved, movedRels := base()
	for i := range moved {
		moved[i].Range.StartLine += 10
		moved[i].Range.File = "other.ayida.hcl"
	}
	for i := range movedRels {
		movedRels[i].Range = arch.SourceRange{File: "x.ayida.hcl", StartLine: 99}
	}
	wantBriefs(t, compareIRs(logical(els, rels), logical(moved, movedRels)))
}

// TestCompareAddedRemoved: an element and its relationships appear and
// vanish at their own addresses (spec edge case "a removed element").
func TestCompareAddedRemoved(t *testing.T) {
	t.Parallel()
	els, rels := base()
	newEls, newRels := base()
	newEls = append(newEls[:2], newEls[3:]...) // drop container.api
	newRels = []arch.Relationship{}            // and both relationships that touch it
	newEls = append(newEls, dEl(arch.KindContainer, "dlq_worker", sysPay))
	wantBriefs(t, compareIRs(logical(els, rels), logical(newEls, newRels)),
		brief{ClassAdded, FamilyElement, "container.dlq_worker", ""},
		brief{ClassRemoved, FamilyElement, conAPI, ""},
		brief{ClassRemoved, FamilyRelationship, "container.api.uses.orders", ""},
		brief{ClassRemoved, FamilyRelationship, "container.web.uses.api", ""},
	)
}

// renamed returns base() with container.api renamed to name and kind.
func renamed(kind arch.ElementKind, name string, parent arch.Address) ([]arch.Element, []arch.Relationship) {
	els, _ := base()
	els[2] = dEl(kind, name, parent, func(e *arch.Element) { e.Technology = "Lambda (Node)" })
	to := els[2].Address
	return els, []arch.Relationship{dRel(conWeb, "api", to), dRel(to, "orders", conDB)}
}

// TestCompareRenameWithMoved covers spec scenario 1.1: one renamed change,
// and the relationships match under their new addresses (FR-002, FR-003).
func TestCompareRenameWithMoved(t *testing.T) {
	t.Parallel()
	els, rels := base()
	newEls, newRels := renamed(arch.KindContainer, "payments_api", sysPay)
	got := compareIRs(logical(els, rels), logical(newEls, newRels, move(conAPI, conPayAPI)))
	wantBriefs(t, got, brief{ClassRenamed, FamilyElement, conPayAPI, conAPI})
	if got[0].Kind != "container" {
		t.Errorf("kind = %q, want container", got[0].Kind)
	}
}

// TestCompareRenameWithoutMoved covers spec scenario 1.2.
func TestCompareRenameWithoutMoved(t *testing.T) {
	t.Parallel()
	els, rels := base()
	newEls, newRels := renamed(arch.KindContainer, "payments_api", sysPay)
	wantBriefs(t, compareIRs(logical(els, rels), logical(newEls, newRels)),
		brief{ClassAdded, FamilyElement, conPayAPI, ""},
		brief{ClassAdded, FamilyRelationship, "container.payments_api.uses.orders", ""},
		brief{ClassRemoved, FamilyElement, conAPI, ""},
		brief{ClassRemoved, FamilyRelationship, "container.api.uses.orders", ""},
		brief{ClassRewired, FamilyRelationship, "container.web.uses.api", ""},
	)
}

// TestCompareRenameChangesKind: a rename from a container to a component is
// one renamed change that shows both kinds, and its relationships match.
// The new parent is a container, so the parent attribute changes too.
func TestCompareRenameChangesKind(t *testing.T) {
	t.Parallel()
	els, rels := base()
	newEls, newRels := renamed(arch.KindComponent, "api", conWeb)
	got := compareIRs(logical(els, rels), logical(newEls, newRels, move(conAPI, "component.api")))
	wantBriefs(t, got,
		brief{ClassRenamed, FamilyElement, "component.api", conAPI},
		brief{ClassAttributeChanged, FamilyElement, "component.api", ""},
	)
	if got[0].Kind != "component" {
		t.Errorf("kind = %q, want component", got[0].Kind)
	}
	wantDetails(t, got[1], ChangeDetail{Attribute: "container", Old: string(sysPay), New: string(conWeb)})
}

// TestCompareRenameChain: a → b in one commit, b → c in the next, with only
// c declared, is one rename from a to c.
func TestCompareRenameChain(t *testing.T) {
	t.Parallel()
	els, rels := base()
	newEls, newRels := renamed(arch.KindContainer, "c", sysPay)
	got := compareIRs(logical(els, rels), logical(newEls, newRels, move(conAPI, "container.b"), move("container.b", "container.c")))
	wantBriefs(t, got, brief{ClassRenamed, FamilyElement, "container.c", conAPI})
}

// TestCompareRenameWithAttribute: the renamed change, and an attribute
// change at the new address.
func TestCompareRenameWithAttribute(t *testing.T) {
	t.Parallel()
	els, rels := base()
	newEls, newRels := renamed(arch.KindContainer, "payments_api", sysPay)
	newEls[2].Technology = "Lambda (Go)"
	got := compareIRs(logical(els, rels), logical(newEls, newRels, move(conAPI, conPayAPI)))
	wantBriefs(t, got,
		brief{ClassRenamed, FamilyElement, conPayAPI, conAPI},
		brief{ClassAttributeChanged, FamilyElement, conPayAPI, ""},
	)
	wantDetails(t, got[1], ChangeDetail{Attribute: "technology", Old: `"Lambda (Node)"`, New: `"Lambda (Go)"`})
}

// TestCompareRewired covers spec scenario 1.3: a new target is a rewire, and
// another attribute of the same relationship is a separate change.
func TestCompareRewired(t *testing.T) {
	t.Parallel()
	els, rels := base()
	_, newRels := base()
	newRels[1] = dRel(conAPI, "orders", conAurora, func(r *arch.Relationship) { r.Description = "Writes orders" })
	got := compareIRs(logical(els, rels), logical(els, newRels))
	wantBriefs(t, got,
		brief{ClassRewired, FamilyRelationship, "container.api.uses.orders", ""},
		brief{ClassAttributeChanged, FamilyRelationship, "container.api.uses.orders", ""},
	)
	wantDetails(t, got[0], ChangeDetail{Attribute: "target", Old: string(conDB), New: string(conAurora)})
	wantDetails(t, got[1], ChangeDetail{Attribute: "description", New: `"Writes orders"`})
}

// TestCompareParentMove covers spec scenario 1.5 and FR-008: the parent
// attribute is named as the author writes it.
func TestCompareParentMove(t *testing.T) {
	t.Parallel()
	old := []arch.Element{
		dEl(arch.KindSystem, "payments", ""), dEl(arch.KindSystem, "ledger", ""),
		dEl(arch.KindContainer, "worker", sysPay), dEl(arch.KindContainer, "web", sysPay),
		dEl(arch.KindComponent, "handler", "container.worker"),
	}
	newer := []arch.Element{
		dEl(arch.KindSystem, "payments", ""), dEl(arch.KindSystem, "ledger", ""),
		dEl(arch.KindContainer, "worker", sysLedger), dEl(arch.KindContainer, "web", sysPay),
		dEl(arch.KindComponent, "handler", conWeb),
	}
	got := compareIRs(logical(old, nil), logical(newer, nil))
	wantBriefs(t, got,
		brief{ClassAttributeChanged, FamilyElement, "component.handler", ""},
		brief{ClassAttributeChanged, FamilyElement, "container.worker", ""},
	)
	wantDetails(t, got[0], ChangeDetail{Attribute: "container", Old: "container.worker", New: string(conWeb)})
	wantDetails(t, got[1], ChangeDetail{Attribute: "system", Old: string(sysPay), New: string(sysLedger)})
}

// TestCompareTags: a list attribute gives the values added and removed
// (FR-006).
func TestCompareTags(t *testing.T) {
	t.Parallel()
	old := []arch.Element{dEl(arch.KindSystem, "s", "", func(e *arch.Element) { e.Tags = []string{"cron", "keep"} })}
	newer := []arch.Element{dEl(arch.KindSystem, "s", "", func(e *arch.Element) { e.Tags = []string{"batch", "keep", "nightly"} })}
	got := compareIRs(logical(old, nil), logical(newer, nil))
	wantBriefs(t, got, brief{ClassAttributeChanged, FamilyElement, "system.s", ""})
	wantDetails(t, got[0], ChangeDetail{Attribute: "tags", Added: []string{"batch", "nightly"}, Removed: []string{"cron"}})
}

// TestCompareProject: the project block is compared, with ignore_warnings as
// a list.
func TestCompareProject(t *testing.T) {
	t.Parallel()
	old := arch.NewIR(arch.Project{Name: "p", AyidaVersion: "~> 2.0"}, nil, nil, nil, nil, nil)
	newer := arch.NewIR(arch.Project{Name: "p", AyidaVersion: "~> 2.1", Footer: "f"}, nil, nil, nil, nil,
		[]string{"orphan_element"})
	got := compareIRs(old, newer)
	wantBriefs(t, got, brief{ClassAttributeChanged, FamilyProject, "project", ""})
	wantDetails(t, got[0],
		ChangeDetail{Attribute: "ayida_version", Old: `"~> 2.0"`, New: `"~> 2.1"`},
		ChangeDetail{Attribute: "footer", New: `"f"`},
		ChangeDetail{Attribute: "ignore_warnings", Added: []string{"orphan_element"}},
	)
}

// TestCompareProjectDirection: adding, changing and removing the project
// direction is one attribute change of the project (feature 025, D-1).
func TestCompareProjectDirection(t *testing.T) {
	t.Parallel()
	ir := func(direction string) *arch.IR {
		return arch.NewIR(arch.Project{Name: "p", Direction: direction}, nil, nil, nil, nil, nil)
	}
	for _, tt := range []struct{ old, new, wantOld, wantNew string }{
		{"", "down", "", `"down"`},
		{"down", "right", `"down"`, `"right"`},
		{"right", "", `"right"`, ""},
	} {
		got := compareIRs(ir(tt.old), ir(tt.new))
		wantBriefs(t, got, brief{ClassAttributeChanged, FamilyProject, "project", ""})
		wantDetails(t, got[0], ChangeDetail{Attribute: "direction", Old: tt.wantOld, New: tt.wantNew})
	}
}
