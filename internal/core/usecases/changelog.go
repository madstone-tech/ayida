package usecases

import (
	"fmt"
	"strings"
)

// changelogSections names the markdown section of each class (contracts/
// changelog.md L-2 rule 3).
var changelogSections = map[ChangeClass]string{
	ClassAdded: "Added", ClassRemoved: "Removed", ClassRenamed: "Renamed",
	ClassRewired: "Rewired", ClassAttributeChanged: "Changed attributes", ClassRebound: "Rebound",
}

// RenderChangelog renders a successful diff as markdown (contracts/
// changelog.md): a title, the counts, and one section per class that has
// changes, in class order, with one bullet per change. It reads only the
// sides, the counts and the changes, so it lists exactly the changes of the
// JSON output (SC-006).
func RenderChangelog(res *DiffResult) []byte {
	var b strings.Builder
	b.WriteString("# Architecture changes: " + sidesName(res) + "\n\n")
	if len(res.Changes) == 0 {
		b.WriteString("No architecture changes.\n")
		return []byte(b.String())
	}
	b.WriteString(countsText(res.Counts) + ".\n")
	var section ChangeClass
	for _, c := range res.Changes {
		if c.Class != section {
			section = c.Class
			b.WriteString("\n## " + changelogSections[c.Class] + "\n\n")
		}
		b.WriteString("- " + changelogEntry(c))
		if n := len(c.BlastRadius); n > 0 {
			fmt.Fprintf(&b, ". Affects %d %s: %s", n, plural(n, "element"), joinAddresses(c.BlastRadius, "`", ", "))
		}
		b.WriteString(".\n")
	}
	return []byte(b.String())
}

// changelogEntry is one bullet without its blast radius: the address in
// backticks and, for a rename, the old address first. An entry without
// details (added, removed, renamed) names the element kind; an entry with
// details lists them, separated by "; ".
func changelogEntry(c Change) string {
	s := "`" + string(c.Address) + "`"
	if c.Class == ClassRenamed {
		s = "`" + string(c.OldAddress) + "` to " + s
	}
	if len(c.Details) == 0 {
		if c.Kind != "" {
			s += " (" + c.Kind + ")"
		}
		return s
	}
	parts := make([]string, 0, len(c.Details))
	for _, d := range c.Details {
		parts = append(parts, changelogDetail(d))
	}
	return s + ": " + strings.Join(parts, "; ")
}

// changelogDetail renders one detail: "<attr> <old> to <new>", or for a list
// "<attr> added <values>, removed <values>".
func changelogDetail(d ChangeDetail) string {
	if d.Added == nil && d.Removed == nil {
		return d.Attribute + " " + mdValue(d.Old) + " to " + mdValue(d.New)
	}
	var parts []string
	if len(d.Added) > 0 {
		parts = append(parts, "added "+mdValues(d.Added))
	}
	if len(d.Removed) > 0 {
		parts = append(parts, "removed "+mdValues(d.Removed))
	}
	return d.Attribute + " " + strings.Join(parts, ", ")
}

// mdValue shows a quoted string as written and any other value, such as an
// address or a claim, in backticks.
func mdValue(v string) string {
	switch {
	case v == "":
		return "(unset)"
	case strings.HasPrefix(v, `"`):
		return v
	}
	return "`" + v + "`"
}

func mdValues(vs []string) string {
	out := make([]string, len(vs))
	for i, v := range vs {
		out[i] = mdValue(v)
	}
	return strings.Join(out, ", ")
}
