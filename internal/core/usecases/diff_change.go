package usecases

import (
	"cmp"
	"errors"
	"fmt"
	"slices"

	"github.com/madstone-tech/ayida/v2/internal/core/entities/arch"
)

// ChangeClass is the kind of a change. The declaration order is the output
// order (FR-004, FR-021, FR-022).
type ChangeClass string

// The six change classes, in output order.
const (
	ClassAdded            ChangeClass = "added"
	ClassRemoved          ChangeClass = "removed"
	ClassRenamed          ChangeClass = "renamed"
	ClassRewired          ChangeClass = "rewired"
	ClassAttributeChanged ChangeClass = "attribute_changed"
	ClassRebound          ChangeClass = "rebound"
)

var changeClasses = []ChangeClass{ClassAdded, ClassRemoved, ClassRenamed, ClassRewired, ClassAttributeChanged, ClassRebound}

// ChangeClasses returns the six classes in output order.
func ChangeClasses() []ChangeClass { return slices.Clone(changeClasses) }

// Order is the position of c in ChangeClasses, for sorting; -1 for an
// unknown class.
func (c ChangeClass) Order() int { return slices.Index(changeClasses, c) }

// String implements fmt.Stringer, so the TOON encoder writes the value.
func (c ChangeClass) String() string { return string(c) }

// ChangeFamily is the kind of thing that changed.
type ChangeFamily string

// The families a change can belong to (FR-005).
const (
	FamilyProject      ChangeFamily = "project"
	FamilyElement      ChangeFamily = "element"
	FamilyRelationship ChangeFamily = "relationship"
	FamilyEnvironment  ChangeFamily = "environment"
	FamilyGroup        ChangeFamily = "group"
	FamilyInstance     ChangeFamily = "instance"
	FamilyView         ChangeFamily = "view"
	FamilyStep         ChangeFamily = "step"
)

var changeFamilies = []ChangeFamily{FamilyProject, FamilyElement, FamilyRelationship, FamilyEnvironment,
	FamilyGroup, FamilyInstance, FamilyView, FamilyStep}

// String implements fmt.Stringer, so the TOON encoder writes the value.
func (f ChangeFamily) String() string { return string(f) }

// ProjectAddress is the address the project block's changes carry.
const ProjectAddress arch.Address = "project"

// ChangeDetail is one changed value, named by its HCL attribute. A scalar has
// Old and New, rendered, empty when unset. A list has the values Added and
// Removed, sorted. A detail never has both forms.
type ChangeDetail struct {
	Attribute string   `json:"attribute" toon:"attribute"`
	Old       string   `json:"old,omitempty" toon:"old,omitempty"`
	New       string   `json:"new,omitempty" toon:"new,omitempty"`
	Added     []string `json:"added,omitempty" toon:"added,omitempty"`
	Removed   []string `json:"removed,omitempty" toon:"removed,omitempty"`
}

// Change is one difference between the two sides (contracts/diff-result.md
// D-1). Address is the newer address, or the older one for removed.
// OldAddress is set for renamed only. Kind is the element kind, the newer
// one for renamed. BlastRadius is filled after the comparison.
type Change struct {
	Class       ChangeClass    `json:"class" toon:"class"`
	Family      ChangeFamily   `json:"family" toon:"family"`
	Kind        string         `json:"kind,omitempty" toon:"kind,omitempty"`
	Address     arch.Address   `json:"address" toon:"address"`
	OldAddress  arch.Address   `json:"oldAddress,omitempty" toon:"oldAddress,omitempty"`
	Details     []ChangeDetail `json:"details,omitempty" toon:"details,omitempty"`
	BlastRadius []arch.Address `json:"blastRadius,omitempty" toon:"blastRadius,omitempty"`
}

// NewChange validates c and returns it with its details sorted by attribute.
// It refuses a change that no comparison produces: a renamed change without
// OldAddress, a rewired change without a target detail, and a rebound change
// outside the instance family. The comparison builds only valid changes; the
// constructor guards the rules for tests and future callers.
func NewChange(c Change) (Change, error) {
	switch {
	case c.Class.Order() < 0:
		return Change{}, fmt.Errorf("unknown change class %q", c.Class)
	case !slices.Contains(changeFamilies, c.Family):
		return Change{}, fmt.Errorf("unknown change family %q", c.Family)
	case c.Address == "":
		return Change{}, errors.New("a change needs an address")
	case c.Class == ClassRenamed && c.OldAddress == "":
		return Change{}, fmt.Errorf("renamed change %s has no old address", c.Address)
	case c.Class == ClassRewired && !slices.ContainsFunc(c.Details, func(d ChangeDetail) bool { return d.Attribute == "target" }):
		return Change{}, fmt.Errorf("rewired change %s has no target detail", c.Address)
	case c.Class == ClassRebound && c.Family != FamilyInstance:
		return Change{}, fmt.Errorf("rebound change %s is not an instance", c.Address)
	}
	c.Details = slices.Clone(c.Details)
	slices.SortFunc(c.Details, func(a, b ChangeDetail) int { return cmp.Compare(a.Attribute, b.Attribute) })
	return c, nil
}

// sortChanges orders changes by class, then address, then old address
// (FR-022).
func sortChanges(cs []Change) {
	slices.SortFunc(cs, func(a, b Change) int {
		return cmp.Or(cmp.Compare(a.Class.Order(), b.Class.Order()),
			a.Address.Compare(b.Address), a.OldAddress.Compare(b.OldAddress))
	})
}
