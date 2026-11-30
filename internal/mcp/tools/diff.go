package tools

import (
	"context"

	"github.com/madstone-tech/ayida/v2/internal/core/usecases"
)

// DiffTool compares two revisions of the architecture, or a revision or an
// export with the files on disk (feature 024). It presents usecases.Diff,
// the comparison of `ayida diff` and `ayida changelog` (FR-026).
type DiffTool struct {
	deps    usecases.DiffDeps
	root    string
	version string
	enc     usecases.OutputEncoder
}

// NewDiffTool returns the diff tool for the project at root. version is the
// running ayida version, checked against the disk side's ayida_version.
func NewDiffTool(deps usecases.DiffDeps, root, version string, enc usecases.OutputEncoder) *DiffTool {
	return &DiffTool{deps: deps, root: root, version: version, enc: enc}
}

// Name implements mcp.Tool.
func (t *DiffTool) Name() string { return "diff" }

// Description implements mcp.Tool.
func (t *DiffTool) Description() string {
	return "Compare two revisions of the architecture, or a revision with the files on disk. Defaults to HEAD against the files on disk. " +
		"Lists what was added, removed, renamed, rewired, changed or rebound, with the counts first and the number of dependents of each change. " +
		"from_export compares a JSON export instead of a revision."
}

// InputSchema implements mcp.Tool.
func (t *DiffTool) InputSchema() map[string]any { return DiffSchema }

// Call implements mcp.Tool. An input that fails is an in-band error, not a
// JSON-RPC error (contracts/mcp.md M-3).
func (t *DiffTool) Call(ctx context.Context, args map[string]any) (any, error) {
	a, err := diffRequest(args)
	if err != nil {
		return nil, err
	}
	a.req.Root, a.req.BuildVersion, a.req.ConfineExport = t.root, t.version, true
	res, err := usecases.Diff(ctx, t.deps, a.req)
	if err != nil {
		return nil, err
	}
	res.ShapeDiagnostics(a.ranges)
	if a.full || res.Error != nil {
		return encodeResult(t.enc, res, a.format)
	}
	return encodeResult(t.enc, usecases.CompactDiff(res), a.format)
}
