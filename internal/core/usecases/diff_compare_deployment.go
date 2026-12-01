package usecases

import (
	"github.com/madstone-tech/ayida/v2/internal/core/entities/arch"
)

// compareDeployment compares environments, placement groups and instances,
// each family by its own address. A group or an instance is matched across
// environments by address, which names its environment.
func compareDeployment(older, newer *arch.IR, rn renameMap) []Change {
	out := matcher[arch.Environment]{
		family:  FamilyEnvironment,
		addr:    func(e arch.Environment) arch.Address { return e.Address },
		key:     func(e arch.Environment) arch.Address { return e.Address },
		compare: compareEnvironment,
	}.run(older.Environments, newer.Environments)
	out = append(out, matcher[arch.Group]{
		family:  FamilyGroup,
		addr:    func(g arch.Group) arch.Address { return g.Address },
		key:     func(g arch.Group) arch.Address { return g.Address },
		compare: compareGroup,
	}.run(allGroups(older), allGroups(newer))...)
	return append(out, matcher[arch.Instance]{
		family:  FamilyInstance,
		addr:    func(i arch.Instance) arch.Address { return i.Address },
		key:     func(i arch.Instance) arch.Address { return i.Address },
		compare: func(o, n arch.Instance) []Change { return compareInstance(o, n, rn) },
	}.run(allInstances(older), allInstances(newer))...)
}

func compareEnvironment(o, n arch.Environment) []Change {
	var d changeDetails
	d.str("provider", o.Provider, n.Provider)
	d.str("account", o.Account, n.Account)
	d.str("region", o.Region, n.Region)
	d.str("outside", o.Outside, n.Outside)
	d.str("direction", o.Direction, n.Direction)
	return attributeChange(FamilyEnvironment, "", n.Address, d)
}

// compareGroup compares a group's own attributes. Its contents are not
// compared here: an instance reports its own placement as node.
func compareGroup(o, n arch.Group) []Change {
	var d changeDetails
	d.str("title", o.Title, n.Title)
	d.str("technology", o.Technology, n.Technology)
	d.str("description", o.Description, n.Description)
	d.list("tags", o.Tags, n.Tags)
	return attributeChange(FamilyGroup, "", n.Address, d)
}

// compareInstance reports new claims as rebound, and its other attributes as
// attribute_changed: of, node, planned, technology and each key of
// attributes (spec assumption, research R7 rules 6 and 8).
func compareInstance(o, n arch.Instance, rn renameMap) []Change {
	var d changeDetails
	d.ref("of", o.Of, n.Of, rn)
	d.addr("node", o.PlacedIn, n.PlacedIn)
	d.boolean("planned", o.Planned, n.Planned)
	d.str("technology", o.Technology, n.Technology)
	d.values("attributes", o.Attributes, n.Attributes)
	out := attributeChange(FamilyInstance, "", n.Address, d)
	var binding changeDetails
	binding.list("binding", claimStrings(o.Claims), claimStrings(n.Claims))
	if len(binding) > 0 {
		out = append(out, Change{Class: ClassRebound, Family: FamilyInstance, Address: n.Address, Details: binding})
	}
	return out
}

// allGroups lists every placement group of every environment, nested ones
// included.
func allGroups(ir *arch.IR) []arch.Group {
	var out []arch.Group
	var walk func([]arch.Group)
	walk = func(gs []arch.Group) {
		for _, g := range gs {
			out = append(out, g)
			walk(g.Groups)
		}
	}
	for _, env := range ir.Environments {
		walk(env.Groups)
	}
	return out
}

// allInstances lists every instance of every environment.
func allInstances(ir *arch.IR) []arch.Instance {
	var out []arch.Instance
	for _, env := range ir.Environments {
		out = append(out, env.Instances...)
	}
	return out
}
