package usecases

import (
	"fmt"
	"strings"

	"github.com/madstone-tech/ayida/v2/internal/core/entities/arch"
)

// diffMarkers are the one-character class markers of the text output: ASCII,
// so CI logs show them (research R11).
var diffMarkers = map[ChangeClass]string{
	ClassAdded: "+", ClassRemoved: "-", ClassRenamed: "=",
	ClassRewired: ">", ClassAttributeChanged: "~", ClassRebound: "@",
}

// RenderDiffText renders a successful diff for people (contracts/cli.md
// C-3): a header that names the sides, one line per change, an indented
// blast radius line, and the counts. It is pure, so the CLI only writes the
// bytes.
func RenderDiffText(res *DiffResult) []byte {
	var b strings.Builder
	b.WriteString("diff " + sidesName(res))
	if h := shortHashes(res); h != "" {
		b.WriteString(" (" + h + ")")
	}
	b.WriteByte('\n')
	if len(res.Changes) == 0 {
		b.WriteString("No architecture changes.\n")
		return []byte(b.String())
	}
	for _, c := range res.Changes {
		b.WriteString(diffMarkers[c.Class] + " ")
		if c.Class == ClassRenamed {
			b.WriteString(string(c.OldAddress) + " -> ")
		}
		b.WriteString(string(c.Address))
		if s := detailsText(c.Details); s != "" {
			b.WriteString("  " + s)
		}
		b.WriteByte('\n')
		if n := len(c.BlastRadius); n > 0 {
			fmt.Fprintf(&b, "  ! %d %s: %s\n", n, plural(n, "dependent"), joinAddresses(c.BlastRadius, "", ", "))
		}
	}
	b.WriteString(countsText(res.Counts) + "\n")
	return []byte(b.String())
}

// sidesName is "<older>..<newer>" with the names as given.
func sidesName(res *DiffResult) string { return res.From.Name + ".." + res.To.Name }

// shortHashes lists the 7-character hash of each commit side.
func shortHashes(res *DiffResult) string {
	var hs []string
	for _, s := range []*Side{res.From, res.To} {
		if s.Kind == SideCommit {
			hs = append(hs, s.Commit[:min(7, len(s.Commit))])
		}
	}
	return strings.Join(hs, "..")
}

// detailsText is the details of one change, separated by "; " (C-3 rule 3).
// The MCP compact row uses the same form.
func detailsText(ds []ChangeDetail) string {
	parts := make([]string, 0, len(ds))
	for _, d := range ds {
		if d.Added != nil || d.Removed != nil {
			var vs []string
			for _, v := range d.Added {
				vs = append(vs, "+"+v)
			}
			for _, v := range d.Removed {
				vs = append(vs, "-"+v)
			}
			parts = append(parts, d.Attribute+": "+strings.Join(vs, ", "))
			continue
		}
		parts = append(parts, d.Attribute+": "+orUnset(d.Old)+" -> "+orUnset(d.New))
	}
	return strings.Join(parts, "; ")
}

func orUnset(v string) string {
	if v == "" {
		return "(unset)"
	}
	return v
}

// countsText is "<n> change(s): " and the six counts in class order.
func countsText(c *DiffCounts) string {
	n := c.Added + c.Removed + c.Renamed + c.Rewired + c.AttributeChanged + c.Rebound
	return fmt.Sprintf("%d %s: %d added, %d removed, %d renamed, %d rewired, %d attribute changed, %d rebound",
		n, plural(n, "change"), c.Added, c.Removed, c.Renamed, c.Rewired, c.AttributeChanged, c.Rebound)
}

func plural(n int, word string) string {
	if n == 1 {
		return word
	}
	return word + "s"
}

// joinAddresses wraps each address in quote and joins them with sep.
func joinAddresses(as []arch.Address, quote, sep string) string {
	parts := make([]string, len(as))
	for i, a := range as {
		parts[i] = quote + string(a) + quote
	}
	return strings.Join(parts, sep)
}
