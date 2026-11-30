package usecases

import (
	"strconv"

	"github.com/madstone-tech/ayida/v2/internal/core/entities/arch"
)

// compareViews compares the declared views and the steps of their flows,
// each at its own address.
func compareViews(older, newer *arch.IR, rn renameMap) []Change {
	out := matcher[arch.View]{
		family:  FamilyView,
		addr:    func(v arch.View) arch.Address { return v.Address },
		key:     func(v arch.View) arch.Address { return v.Address },
		compare: func(o, n arch.View) []Change { return compareView(o, n, rn) },
	}.run(older.Views, newer.Views)
	return append(out, matcher[arch.Step]{
		family:  FamilyStep,
		addr:    func(s arch.Step) arch.Address { return s.Address },
		key:     func(s arch.Step) arch.Address { return s.Address },
		compare: func(o, n arch.Step) []Change { return compareStep(o, n, rn) },
	}.run(allSteps(older), allSteps(newer))...)
}

func compareView(o, n arch.View, rn renameMap) []Change {
	var d changeDetails
	d.str("title", o.Title, n.Title)
	d.str("description", o.Description, n.Description)
	d.addrs("include", rn.rewriteAll(o.Include), n.Include)
	d.addrs("exclude", rn.rewriteAll(o.Exclude), n.Exclude)
	d.list("tags", o.Tags, n.Tags)
	d.str("direction", o.Direction, n.Direction)
	d.str("layout", o.Layout, n.Layout)
	d.str("style", o.Style, n.Style)
	return attributeChange(FamilyView, "", n.Address, d)
}

// compareStep compares what the author writes on a step. Its position in
// the flow is its meaning, so a new position is a change named step. The
// relationship the compiler chose for it is derived and not compared.
func compareStep(o, n arch.Step, rn renameMap) []Change {
	var d changeDetails
	d.ref("from", o.From, n.From, rn)
	d.ref("to", o.To, n.To, rn)
	d.ref("via", o.Via, n.Via, rn)
	d.boolean("reply", o.Reply, n.Reply)
	d.str("description", o.Description, n.Description)
	if o.Number != n.Number {
		d = append(d, ChangeDetail{Attribute: "step", Old: strconv.Itoa(o.Number), New: strconv.Itoa(n.Number)})
	}
	return attributeChange(FamilyStep, "", n.Address, d)
}

// allSteps lists the steps of every view.
func allSteps(ir *arch.IR) []arch.Step {
	var out []arch.Step
	for _, v := range ir.Views {
		out = append(out, v.Steps...)
	}
	return out
}
