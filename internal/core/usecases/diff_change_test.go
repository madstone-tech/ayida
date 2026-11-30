package usecases

import (
	"reflect"
	"testing"
)

// TestClassesOrder pins the output order (FR-004, FR-022).
func TestClassesOrder(t *testing.T) {
	t.Parallel()
	want := []ChangeClass{"added", "removed", "renamed", "rewired", "attribute_changed", "rebound"}
	if got := ChangeClasses(); !reflect.DeepEqual(got, want) {
		t.Errorf("ChangeClasses() = %v, want %v", got, want)
	}
	for i, c := range want {
		if c.Order() != i {
			t.Errorf("%s.Order() = %d, want %d", c, c.Order(), i)
		}
	}
}

// TestNewChangeGuardsInvariants: the constructor refuses a change that no
// comparison could produce.
func TestNewChangeGuardsInvariants(t *testing.T) {
	t.Parallel()
	target := []ChangeDetail{{Attribute: "target", Old: "container.a", New: "container.b"}}
	tests := []struct {
		name string
		in   Change
		ok   bool
	}{
		{"renamed with old address", Change{Class: ClassRenamed, Family: FamilyElement, Address: conPayAPI, OldAddress: conAPI}, true},
		{"renamed without old address", Change{Class: ClassRenamed, Family: FamilyElement, Address: conPayAPI}, false},
		{"rewired with target", Change{Class: ClassRewired, Family: FamilyRelationship, Address: "container.api.uses.x", Details: target}, true},
		{"rewired without target", Change{Class: ClassRewired, Family: FamilyRelationship, Address: "container.api.uses.x"}, false},
		{"rebound on an instance", Change{Class: ClassRebound, Family: FamilyInstance, Address: "deployment.prod.instance.api",
			Details: []ChangeDetail{{Attribute: "binding", Added: []string{"terraform a"}}}}, true},
		{"rebound on an element", Change{Class: ClassRebound, Family: FamilyElement, Address: conAPI}, false},
		{"unknown class", Change{Class: "moved", Family: FamilyElement, Address: conAPI}, false},
		{"no family", Change{Class: ClassAdded, Address: conAPI}, false},
		{"no address", Change{Class: ClassAdded, Family: FamilyElement}, false},
	}
	for _, tt := range tests {
		_, err := NewChange(tt.in)
		if (err == nil) != tt.ok {
			t.Errorf("%s: err = %v, want ok=%v", tt.name, err, tt.ok)
		}
	}
}

// TestNewChangeSortsDetails: details come out sorted by attribute.
func TestNewChangeSortsDetails(t *testing.T) {
	t.Parallel()
	c, err := NewChange(Change{Class: ClassAttributeChanged, Family: FamilyElement, Address: conAPI,
		Details: []ChangeDetail{{Attribute: "technology", Old: `"a"`}, {Attribute: "owner", New: `"b"`}}})
	if err != nil {
		t.Fatal(err)
	}
	if c.Details[0].Attribute != "owner" || c.Details[1].Attribute != "technology" {
		t.Errorf("changeDetails not sorted: %+v", c.Details)
	}
}
