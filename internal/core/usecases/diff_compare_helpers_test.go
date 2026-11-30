package usecases

import (
	"reflect"
	"testing"

	"github.com/madstone-tech/ayida/v2/internal/core/entities/arch"
)

// Builders for compact IR literals. Every element and relationship gets a
// distinct Range, so a test that passes cannot depend on positions matching.

func dEl(kind arch.ElementKind, name string, parent arch.Address, mods ...func(*arch.Element)) arch.Element {
	e := arch.Element{Address: arch.NewElementAddress(kind, name), Kind: kind, Name: name, Parent: parent,
		Range: arch.SourceRange{File: "a.ayida.hcl", StartLine: len(name)}}
	for _, m := range mods {
		m(&e)
	}
	return e
}

func dRel(src arch.Address, local string, target arch.Address, mods ...func(*arch.Relationship)) arch.Relationship {
	r := arch.Relationship{Address: arch.NewRelationshipAddress(src, local), Source: src, Target: target,
		LocalName: local, Range: arch.SourceRange{File: "b.ayida.hcl", StartLine: len(local)}}
	for _, m := range mods {
		m(&r)
	}
	return r
}

func logical(els []arch.Element, rels []arch.Relationship, moves ...arch.Move) *arch.IR {
	ir := arch.NewIR(arch.Project{Name: "p"}, els, rels, nil, nil, nil)
	ir.Moves = moves
	return ir
}

func move(from, to arch.Address) arch.Move { return arch.Move{From: from, To: to} }

const (
	sysPay    = arch.Address("system.payments")
	sysLedger = arch.Address("system.ledger")
	conAPI    = arch.Address("container.api")
	conPayAPI = arch.Address("container.payments_api")
	conWeb    = arch.Address("container.web")
	conDB     = arch.Address("container.orders_db")
	conAurora = arch.Address("container.orders_aurora")
)

// base is a small model: web uses api, api uses the orders database.
func base() ([]arch.Element, []arch.Relationship) {
	return []arch.Element{
		dEl(arch.KindSystem, "payments", ""),
		dEl(arch.KindSystem, "ledger", ""),
		dEl(arch.KindContainer, "api", sysPay, func(e *arch.Element) { e.Technology = "Lambda (Node)" }),
		dEl(arch.KindContainer, "web", sysPay),
		dEl(arch.KindContainer, "orders_db", sysPay),
		dEl(arch.KindContainer, "orders_aurora", sysPay),
	}, []arch.Relationship{
		dRel(conWeb, "api", conAPI),
		dRel(conAPI, "orders", conDB),
	}
}

// brief is a change without details, for compact expectations.
type brief struct {
	Class   ChangeClass
	Family  ChangeFamily
	Address arch.Address
	Old     arch.Address
}

func briefs(cs []Change) []brief {
	out := make([]brief, 0, len(cs))
	for _, c := range cs {
		out = append(out, brief{c.Class, c.Family, c.Address, c.OldAddress})
	}
	return out
}

func wantBriefs(t *testing.T, got []Change, want ...brief) {
	t.Helper()
	if want == nil {
		want = []brief{}
	}
	if g := briefs(got); !reflect.DeepEqual(g, want) {
		t.Errorf("changes:\n got %+v\nwant %+v", g, want)
	}
}

func wantDetails(t *testing.T, c Change, want ...ChangeDetail) {
	t.Helper()
	if !reflect.DeepEqual(c.Details, want) {
		t.Errorf("%s %s details:\n got %+v\nwant %+v", c.Class, c.Address, c.Details, want)
	}
}
