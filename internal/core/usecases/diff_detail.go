package usecases

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"

	"github.com/madstone-tech/ayida/v2/internal/core/entities/arch"
)

// changeDetails collects the changed values of one compared pair. Values
// render as the author reads them: strings in double quotes, addresses and
// booleans bare, an arch.Value in its JSON form, a claim as "<kind>
// <selector>".
type changeDetails []ChangeDetail

// str compares a string attribute.
func (d *changeDetails) str(attr, old, new string) {
	if old != new {
		*d = append(*d, ChangeDetail{Attribute: attr, Old: quoteValue(old), New: quoteValue(new)})
	}
}

// addr compares an address attribute.
func (d *changeDetails) addr(attr string, old, new arch.Address) {
	if old != new {
		*d = append(*d, ChangeDetail{Attribute: attr, Old: string(old), New: string(new)})
	}
}

// ref compares a reference to an element or relationship. The older value
// is compared after renames, so a rename alone is no change (FR-003), and it
// is shown as the author wrote it.
func (d *changeDetails) ref(attr string, old, new arch.Address, rn renameMap) {
	if rn.rewrite(old) != new {
		*d = append(*d, ChangeDetail{Attribute: attr, Old: string(old), New: string(new)})
	}
}

// boolean compares a bool attribute. Both sides always print.
func (d *changeDetails) boolean(attr string, old, new bool) {
	if old != new {
		*d = append(*d, ChangeDetail{Attribute: attr, Old: strconv.FormatBool(old), New: strconv.FormatBool(new)})
	}
}

// list compares a list attribute as a set (FR-006).
func (d *changeDetails) list(attr string, old, new []string) {
	added, removed := setDiff(new, old), setDiff(old, new)
	if len(added) > 0 || len(removed) > 0 {
		*d = append(*d, ChangeDetail{Attribute: attr, Added: added, Removed: removed})
	}
}

// addrs compares an address list attribute as a set.
func (d *changeDetails) addrs(attr string, old, new []arch.Address) {
	d.list(attr, addressStrings(old), addressStrings(new))
}

// values compares a keyed attribute map, one detail per key as
// "<attr>.<key>" (contracts/diff-result.md D-2 rule 7).
func (d *changeDetails) values(attr string, old, new []arch.Attribute) {
	o, n := valueMap(old), valueMap(new)
	keys := make([]string, 0, len(o)+len(n))
	for k := range o {
		keys = append(keys, k)
	}
	for k := range n {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range slices.Compact(keys) {
		if o[k] != n[k] {
			*d = append(*d, ChangeDetail{Attribute: attr + "." + k, Old: o[k], New: n[k]})
		}
	}
}

func quoteValue(s string) string {
	if s == "" {
		return ""
	}
	return strconv.Quote(s)
}

// setDiff returns the distinct values of a that b does not hold, sorted.
func setDiff(a, b []string) []string {
	var out []string
	for _, v := range a {
		if !slices.Contains(b, v) && !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	slices.Sort(out)
	return out
}

// valueMap renders each attribute value in its JSON form. A value that does
// not encode renders empty, which still differs from a value that does.
func valueMap(attrs []arch.Attribute) map[string]string {
	out := make(map[string]string, len(attrs))
	for _, a := range attrs {
		b, _ := json.Marshal(a.Value)
		out[a.Key] = string(b)
	}
	return out
}

// claimString renders a claim as "<kind> <selector>". Its position is not
// part of it, so a moved binding block is no change (research R7 rule 8).
func claimString(c arch.Claim) string {
	sel := c.Address
	switch {
	case len(c.Addresses) > 0:
		sel = "[" + strings.Join(c.Addresses, ", ") + "]"
	case sel == "" && len(c.Tags) > 0:
		m := valueMap(c.Tags)
		parts := make([]string, 0, len(c.Tags))
		for _, t := range c.Tags {
			parts = append(parts, strconv.Quote(t.Key)+":"+m[t.Key])
		}
		sel = "{" + strings.Join(parts, ",") + "}"
	}
	return string(c.Kind) + " " + sel
}

func claimStrings(cs []arch.Claim) []string {
	out := make([]string, len(cs))
	for i, c := range cs {
		out[i] = claimString(c)
	}
	return out
}
