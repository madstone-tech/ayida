package usecases

import (
	"testing"

	"github.com/madstone-tech/ayida/v2/internal/core/entities/arch"
)

const (
	viewFlow = arch.Address("view.flow")
	stepCall = arch.Address("view.flow.step.call")
	stepSave = arch.Address("view.flow.step.save")
)

func flow(mods ...func(*arch.View)) arch.View {
	v := arch.View{Address: viewFlow, Name: "flow", Title: "Flow", Include: []arch.Address{conAPI, conWeb},
		Steps: []arch.Step{
			{Address: stepCall, Name: "call", Number: 1, From: conWeb, To: conAPI, Via: "container.web.uses.api",
				Relationship: "container.web.uses.api", Range: arch.SourceRange{File: "v.ayida.hcl", StartLine: 3}},
			{Address: stepSave, Name: "save", Number: 2, From: conAPI, To: conDB,
				Relationship: "container.api.uses.orders", Range: arch.SourceRange{File: "v.ayida.hcl", StartLine: 7}},
		}}
	for _, m := range mods {
		m(&v)
	}
	return v
}

func viewed(views []arch.View, moves ...arch.Move) *arch.IR {
	els, rels := base()
	ir := arch.NewIR(arch.Project{Name: "p"}, els, rels, nil, views, nil)
	ir.Moves = moves
	return ir
}

// TestCompareViewsAddedRemoved: a declared view and its steps.
func TestCompareViewsAddedRemoved(t *testing.T) {
	t.Parallel()
	wantBriefs(t, compareIRs(viewed([]arch.View{flow()}), viewed(nil)),
		brief{ClassRemoved, FamilyView, viewFlow, ""},
		brief{ClassRemoved, FamilyStep, stepCall, ""},
		brief{ClassRemoved, FamilyStep, stepSave, ""},
	)
}

// TestCompareViewAttributes: list details for include and exclude.
func TestCompareViewAttributes(t *testing.T) {
	t.Parallel()
	newer := flow(func(v *arch.View) {
		v.Include = []arch.Address{conAPI, conDB}
		v.Exclude = []arch.Address{"container.orders_aurora"}
		v.Title = "Order flow"
	})
	got := compareIRs(viewed([]arch.View{flow()}), viewed([]arch.View{newer}))
	wantBriefs(t, got, brief{ClassAttributeChanged, FamilyView, viewFlow, ""})
	wantDetails(t, got[0],
		ChangeDetail{Attribute: "exclude", Added: []string{"container.orders_aurora"}},
		ChangeDetail{Attribute: "include", Added: []string{string(conDB)}, Removed: []string{string(conWeb)}},
		ChangeDetail{Attribute: "title", Old: `"Flow"`, New: `"Order flow"`},
	)
}

// TestCompareSteps: a step added, removed and changed at its own address.
func TestCompareSteps(t *testing.T) {
	t.Parallel()
	newer := flow(func(v *arch.View) {
		v.Steps = []arch.Step{
			{Address: "view.flow.step.auth", Name: "auth", Number: 1, From: conWeb, To: conWeb},
			{Address: stepCall, Name: "call", Number: 2, From: conWeb, To: conAPI, Via: "container.web.uses.api",
				Relationship: "container.web.uses.api", Reply: true, Description: "Calls"},
		}
	})
	got := compareIRs(viewed([]arch.View{flow()}), viewed([]arch.View{newer}))
	wantBriefs(t, got,
		brief{ClassAdded, FamilyStep, "view.flow.step.auth", ""},
		brief{ClassRemoved, FamilyStep, stepSave, ""},
		brief{ClassAttributeChanged, FamilyStep, stepCall, ""},
	)
	wantDetails(t, got[2],
		ChangeDetail{Attribute: "description", New: `"Calls"`},
		ChangeDetail{Attribute: "reply", Old: "false", New: "true"},
		ChangeDetail{Attribute: "step", Old: "1", New: "2"},
	)
}

// TestCompareViewsFollowRenames: a renamed element in an include and in a
// step is not a view change (FR-003).
func TestCompareViewsFollowRenames(t *testing.T) {
	t.Parallel()
	els, rels := renamed(arch.KindContainer, "payments_api", sysPay)
	view := flow(func(v *arch.View) {
		v.Include = []arch.Address{conPayAPI, conWeb}
		v.Steps[0].To = conPayAPI
		v.Steps[1].From, v.Steps[1].Relationship = conPayAPI, "container.payments_api.uses.orders"
	})
	newer := arch.NewIR(arch.Project{Name: "p"}, els, rels, nil, []arch.View{view}, nil)
	newer.Moves = []arch.Move{move(conAPI, conPayAPI)}
	wantBriefs(t, compareIRs(viewed([]arch.View{flow()}), newer),
		brief{ClassRenamed, FamilyElement, conPayAPI, conAPI})
}
