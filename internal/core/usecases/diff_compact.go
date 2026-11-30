package usecases

// CompactDiffResult is the MCP diff tool's default shape (contracts/mcp.md
// M-2, constitution principle VI): the counts before the changes, and one
// uniform row per change, so TOON writes a single table. A blast radius is a
// count here; detail: "full" gives the addresses.
type CompactDiffResult struct {
	From    string          `json:"from" toon:"from"`
	To      string          `json:"to" toon:"to"`
	Counts  DiffCounts      `json:"counts" toon:"counts"`
	Changes []CompactChange `json:"changes,omitempty" toon:"changes,omitempty"`
}

// CompactChange is one row. Every field is always encoded, so each row has
// the same keys.
type CompactChange struct {
	Class   string `json:"class" toon:"class"`
	Address string `json:"address" toon:"address"`
	// Old is the old address of a rename.
	Old string `json:"old" toon:"old"`
	// Summary is the details in the text form of contracts/cli.md C-3.
	Summary string `json:"summary" toon:"summary"`
	// Blast is the number of elements in the blast radius.
	Blast int `json:"blast" toon:"blast"`
}

// CompactDiff shapes a successful diff for the MCP tool. It only presents
// res (FR-026).
func CompactDiff(res *DiffResult) CompactDiffResult {
	out := CompactDiffResult{From: compactSide(res.From), To: compactSide(res.To), Counts: *res.Counts}
	for _, c := range res.Changes {
		out.Changes = append(out.Changes, CompactChange{
			Class: string(c.Class), Address: string(c.Address), Old: string(c.OldAddress),
			Summary: detailsText(c.Details), Blast: len(c.BlastRadius),
		})
	}
	return out
}

// compactSide is the side name, with the short hash of a commit.
func compactSide(s *Side) string {
	if s.Kind == SideCommit {
		return s.Name + " (" + s.Commit[:min(7, len(s.Commit))] + ")"
	}
	return s.Name
}
