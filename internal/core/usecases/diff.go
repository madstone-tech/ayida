package usecases

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/madstone-tech/ayida/v2/internal/core/entities/arch"
)

// Side is one input of a comparison: a commit, the files on disk
// ("worktree"), or an export file.
type Side struct {
	Kind string `json:"kind" toon:"kind"`
	Name string `json:"name" toon:"name"`
	// Commit is the full hash, for a commit side only.
	Commit string `json:"commit,omitempty" toon:"commit,omitempty"`
	// Path is the project directory in the repository, for a commit side.
	Path string `json:"path,omitempty" toon:"path,omitempty"`
}

// Side kinds.
const (
	SideCommit   = "commit"
	SideWorktree = "worktree"
	SideExport   = "export"
)

// DiffCounts holds the number of changes of each class. It is a struct, not
// a map, so the keys encode in class order on every run (D-2 rules 2, D-3).
type DiffCounts struct {
	Added            int `json:"added" toon:"added"`
	Removed          int `json:"removed" toon:"removed"`
	Renamed          int `json:"renamed" toon:"renamed"`
	Rewired          int `json:"rewired" toon:"rewired"`
	AttributeChanged int `json:"attribute_changed" toon:"attribute_changed"`
	Rebound          int `json:"rebound" toon:"rebound"`
}

// DiffError is an input that failed (FR-017). Message names the input and
// the reason.
type DiffError struct {
	// Side is "from" or "to"; empty for an argument error.
	Side   string `json:"side,omitempty" toon:"side,omitempty"`
	Input  string `json:"input,omitempty" toon:"input,omitempty"`
	Reason string `json:"reason" toon:"reason"`
	// Message names the input and the reason.
	Message string `json:"message" toon:"message"`
	// Diags are the first five errors of a side that does not compile, with
	// their full ranges. ShapeDiagnostics encodes them as Diagnostics.
	Diags       arch.Diagnostics `json:"-" toon:"-"`
	Diagnostics []DiagnosticView `json:"diagnostics,omitempty" toon:"diagnostics,omitempty"`
}

// DiffRequest names the two sides (research R5).
type DiffRequest struct {
	// Root is the project directory on disk (-p).
	Root string
	// Range is the revision argument as typed: empty, <rev>, <a>..<b>, <a>..
	// or ..<b>.
	Range string
	// FromExport is an export file for the older side. The newer side is then
	// the disk, so a Range is refused.
	FromExport string
	// ConfineExport refuses a FromExport that resolves outside Root (MCP).
	ConfineExport bool
	// BuildVersion is checked against the disk side's ayida_version.
	BuildVersion string
}

// DiffResult is the comparison (contracts/diff-result.md D-1). On an input
// failure it holds only Error.
type DiffResult struct {
	From    *Side       `json:"from,omitempty" toon:"from,omitempty"`
	To      *Side       `json:"to,omitempty" toon:"to,omitempty"`
	Counts  *DiffCounts `json:"counts,omitempty" toon:"counts,omitempty"`
	Changes []Change    `json:"changes,omitempty" toon:"changes,omitempty"`
	Error   *DiffError  `json:"error,omitempty" toon:"error,omitempty"`
}

// ShapeDiagnostics sets the encoded diagnostics of a failed side, compact or
// full. Front ends call it just before encoding a result.
func (r *DiffResult) ShapeDiagnostics(full bool) {
	if r.Error != nil {
		r.Error.Diagnostics = shapedOrNil(r.Error.Diags, full)
	}
}

// DiffDeps are the ports a diff reads.
type DiffDeps struct {
	Source    ArchitectureSource
	Snapshots SnapshotSource
	History   HistoryReader
	Exports   ExportReader
}

// ParseRange turns the revision argument into the older and newer side
// names, with "" for the files on disk (research R5). As in git diff, a
// missing end of a two-dot range is HEAD.
func ParseRange(s string) (older, newer string, err error) {
	switch {
	case strings.Contains(s, "..."):
		return "", "", errors.New("merge-base ranges (a...b) are not supported")
	case strings.Count(s, "..") > 1:
		return "", "", fmt.Errorf("%q is not a range: use <rev>, <a>..<b>, <a>.. or ..<b>", s)
	case s == "":
		return "HEAD", "", nil
	}
	a, b, isRange := strings.Cut(s, "..")
	if !isRange {
		return s, "", nil
	}
	if a == "" {
		a = "HEAD"
	}
	if b == "" {
		b = "HEAD"
	}
	return a, b, nil
}

// Diff compares two sides of the architecture by address (FR-026: the one
// comparison behind diff, changelog and the MCP tool). Each side loads and
// compiles on its own; a side that fails is an in-band Error, so the error
// return is for faults that no input explains.
func Diff(ctx context.Context, deps DiffDeps, req DiffRequest) (*DiffResult, error) {
	from, to, bad := sideSpecs(req)
	if bad != nil {
		return &DiffResult{Error: bad}, nil
	}
	older, fromSide, failed, err := loadSide(ctx, deps, req, from)
	if err != nil || failed != nil {
		return &DiffResult{Error: failed}, err
	}
	newer, toSide, failed, err := loadSide(ctx, deps, req, to)
	if err != nil || failed != nil {
		return &DiffResult{Error: failed}, err
	}
	changes := compareIRs(older, newer)
	addBlastRadius(older, newer, changes)
	if len(changes) == 0 {
		changes = nil
	}
	return &DiffResult{From: &fromSide, To: &toSide, Counts: countChanges(changes), Changes: changes}, nil
}

// sideSpecs reads the request into the two sides to load.
func sideSpecs(req DiffRequest) (from, to sideSpec, bad *DiffError) {
	if req.FromExport != "" {
		if req.Range != "" {
			return from, to, &DiffError{Input: req.Range, Reason: "bad_range",
				Message: fmt.Sprintf("--from-export compares against the files on disk; remove %q", req.Range)}
		}
		return sideSpec{which: "from", export: req.FromExport}, sideSpec{which: "to"}, nil
	}
	older, newer, err := ParseRange(req.Range)
	if err != nil {
		return from, to, &DiffError{Input: req.Range, Reason: "bad_range", Message: err.Error()}
	}
	return sideSpec{which: "from", rev: older}, sideSpec{which: "to", rev: newer}, nil
}

func countChanges(changes []Change) *DiffCounts {
	var c DiffCounts
	for _, ch := range changes {
		switch ch.Class {
		case ClassAdded:
			c.Added++
		case ClassRemoved:
			c.Removed++
		case ClassRenamed:
			c.Renamed++
		case ClassRewired:
			c.Rewired++
		case ClassAttributeChanged:
			c.AttributeChanged++
		case ClassRebound:
			c.Rebound++
		}
	}
	return &c
}
