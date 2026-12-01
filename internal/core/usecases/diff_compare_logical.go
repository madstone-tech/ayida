package usecases

import (
	"github.com/madstone-tech/ayida/v2/internal/core/entities/arch"
)

// compareLogical compares the project, the elements and the relationships.
func compareLogical(older, newer *arch.IR, rn renameMap) []Change {
	out := compareProject(older, newer)
	out = append(out, matcher[arch.Element]{
		family:  FamilyElement,
		addr:    func(e arch.Element) arch.Address { return e.Address },
		key:     func(e arch.Element) arch.Address { a, _ := rn.resolve(e.Address); return a },
		kind:    func(e arch.Element) string { return string(e.Kind) },
		compare: func(o, n arch.Element) []Change { return compareElement(o, n, rn) },
	}.run(older.Elements, newer.Elements)...)
	return append(out, matcher[arch.Relationship]{
		family:  FamilyRelationship,
		addr:    func(r arch.Relationship) arch.Address { return r.Address },
		key:     func(r arch.Relationship) arch.Address { return rn.rewrite(r.Address) },
		compare: func(o, n arch.Relationship) []Change { return compareRelationship(o, n, rn) },
	}.run(older.Relationships, newer.Relationships)...)
}

// compareProject compares the project block. Its ignore list is the
// project's ignore_warnings.
func compareProject(older, newer *arch.IR) []Change {
	o, n := older.Project, newer.Project
	var d changeDetails
	d.str("name", o.Name, n.Name)
	d.str("description", o.Description, n.Description)
	d.str("footer", o.Footer, n.Footer)
	d.str("ayida_version", o.AyidaVersion, n.AyidaVersion)
	d.str("layout", o.Layout, n.Layout)
	d.str("outside", o.Outside, n.Outside)
	d.str("direction", o.Direction, n.Direction)
	d.list("ignore_warnings", older.Ignores, newer.Ignores)
	return attributeChange(FamilyProject, "", ProjectAddress, d)
}

// compareElement reports a rename through moved, and the attributes that
// differ at the newer address (research R7 rule 9).
func compareElement(o, n arch.Element, rn renameMap) []Change {
	var out []Change
	if o.Address != n.Address {
		out = append(out, Change{Class: ClassRenamed, Family: FamilyElement, Kind: string(n.Kind),
			Address: n.Address, OldAddress: o.Address})
	}
	var d changeDetails
	d.ref(parentAttr(n.Kind, o.Kind), o.Parent, n.Parent, rn)
	d.str("description", o.Description, n.Description)
	d.str("owner", o.Owner, n.Owner)
	d.str("technology", o.Technology, n.Technology)
	d.list("tags", o.Tags, n.Tags)
	d.str("docs", o.Docs, n.Docs)
	d.str("title", o.Title, n.Title)
	d.str("shape", o.Shape, n.Shape)
	return append(out, attributeChange(FamilyElement, string(n.Kind), n.Address, d)...)
}

// parentAttr is the HCL attribute that names an element's parent: system for
// a container, container for a component (FR-008). The first kind that has
// one decides, so a rename that changes the kind still names it.
func parentAttr(kinds ...arch.ElementKind) string {
	for _, k := range kinds {
		switch k {
		case arch.KindContainer:
			return "system"
		case arch.KindComponent:
			return "container"
		}
	}
	return "parent"
}

// compareRelationship reports a new target as rewired, and every other
// attribute as a separate change (research R7 rule 7).
func compareRelationship(o, n arch.Relationship, rn renameMap) []Change {
	var out []Change
	var target changeDetails
	target.ref("target", o.Target, n.Target, rn)
	if len(target) > 0 {
		out = append(out, Change{Class: ClassRewired, Family: FamilyRelationship, Address: n.Address, Details: target})
	}
	var d changeDetails
	d.str("description", o.Description, n.Description)
	d.str("technology", o.Technology, n.Technology)
	d.str("kind", o.Kind, n.Kind)
	d.list("tags", o.Tags, n.Tags)
	return append(out, attributeChange(FamilyRelationship, "", n.Address, d)...)
}
