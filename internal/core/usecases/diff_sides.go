package usecases

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"slices"

	"github.com/madstone-tech/ayida/v2/internal/core/entities/arch"
)

// sideSpec says how to load one side of a diff: an export, a revision, or,
// with both empty, the files on disk.
type sideSpec struct {
	which  string // "from" or "to"
	rev    string
	export string
}

// maxSideDiags is how many errors a side that does not compile reports.
const maxSideDiags = 5

// loadSide loads and compiles one side. An input failure is a *DiffError;
// the error return is for a fault no input explains.
func loadSide(ctx context.Context, deps DiffDeps, req DiffRequest, s sideSpec) (*arch.IR, Side, *DiffError, error) {
	switch {
	case s.export != "":
		return exportSide(ctx, deps, req, s)
	case s.rev == "":
		// The disk keeps the version check, as validate does (research R9).
		side := Side{Kind: SideWorktree, Name: SideWorktree}
		res, err := CompileArchitecture(ctx, deps.Source, CompileRequest{Root: req.Root, BuildVersion: req.BuildVersion})
		return compiledSide(res, err, side, s)
	}
	return commitSide(ctx, deps, req, s)
}

// commitSide reads the project directory of a commit and compiles it
// without the version check: a commit written for an older release still
// parses (research R9).
func commitSide(ctx context.Context, deps DiffDeps, req DiffRequest, s sideSpec) (*arch.IR, Side, *DiffError, error) {
	snap, err := deps.History.Snapshot(ctx, req.Root, s.rev)
	if err != nil {
		return failSide(s, s.rev, err)
	}
	side := Side{Kind: SideCommit, Name: s.rev, Commit: snap.Commit, Path: snap.Path}
	fsys := &recordingFS{FS: snap.FS}
	res, err := CompileArchitecture(ctx, snapshotSource{deps.Snapshots, fsys}, CompileRequest{SkipVersionCheck: true})
	switch {
	case err != nil:
		return nil, Side{}, nil, err
	case fsys.missing != nil:
		// A blob the clone does not hold reads as a syntax error; the
		// revision is incomplete, not wrong.
		return failSide(s, s.rev, fsys.missing)
	case slices.ContainsFunc(res.Diags, func(d arch.Diagnostic) bool { return d.Code == arch.CodeNoSourceFound }):
		return nil, Side{}, &DiffError{Side: s.which, Input: s.rev, Reason: "no_source",
			Message: fmt.Sprintf("revision %q has no *.ayida.hcl files at %s", s.rev, snap.Path)}, nil
	}
	return compiledSide(res, nil, side, s)
}

// exportSide decodes an export. It is already compiled.
func exportSide(ctx context.Context, deps DiffDeps, req DiffRequest, s sideSpec) (*arch.IR, Side, *DiffError, error) {
	ir, err := deps.Exports.ReadExport(ctx, req.Root, s.export, req.ConfineExport)
	switch {
	case errors.Is(err, ErrExportOutsideRoot):
		return nil, Side{}, &DiffError{Side: s.which, Input: s.export, Reason: "export_outside_root",
			Message: fmt.Sprintf("%q is outside the project root", s.export)}, nil
	case err != nil:
		return nil, Side{}, &DiffError{Side: s.which, Input: s.export, Reason: "bad_export",
			Message: s.export + ": " + err.Error()}, nil
	}
	return ir, Side{Kind: SideExport, Name: s.export}, nil, nil
}

// compiledSide builds the IR of a compiled side, or reports its first
// errors when it does not compile: a partial architecture is never compared.
func compiledSide(res *CompileResult, err error, side Side, s sideSpec) (*arch.IR, Side, *DiffError, error) {
	if err != nil {
		return nil, Side{}, nil, err
	}
	if !res.HasErrors() {
		return BuildIR(res.Model, res.Resolved), side, nil, nil
	}
	errs := slices.DeleteFunc(res.Diags.SortedForOutput(), func(d arch.Diagnostic) bool { return d.Severity != arch.SeverityError })
	return nil, Side{}, &DiffError{Side: s.which, Input: side.Name, Reason: "does_not_compile",
		Message: fmt.Sprintf("%s does not compile (%d errors)", side.Name, len(errs)),
		Diags:   errs[:min(maxSideDiags, len(errs))]}, nil
}

// failSide maps a HistoryReader error to its reason. The adapter's message
// names the input; an error with no port reason is a fault.
func failSide(s sideSpec, input string, err error) (*arch.IR, Side, *DiffError, error) {
	reason := ""
	switch {
	case errors.Is(err, ErrNoRepository):
		reason = "no_repository"
	case errors.Is(err, ErrUnknownRevision):
		reason = "unknown_revision"
	case errors.Is(err, ErrMissingObject):
		reason = "missing_object"
	default:
		return nil, Side{}, nil, err
	}
	return nil, Side{}, &DiffError{Side: s.which, Input: input, Reason: reason, Message: err.Error()}, nil
}

// snapshotSource compiles a snapshot through the ArchitectureSource port.
type snapshotSource struct {
	src  SnapshotSource
	fsys fs.FS
}

func (s snapshotSource) Load(ctx context.Context, _ string) (*arch.SourceModel, arch.Diagnostics, error) {
	return s.src.LoadFS(ctx, s.fsys)
}

// recordingFS keeps the first missing-object error of a read, which the
// loader would otherwise report only as an unreadable file.
type recordingFS struct {
	fs.FS
	missing error
}

func (r *recordingFS) Open(name string) (fs.File, error) {
	f, err := r.FS.Open(name)
	r.record(err)
	return f, err
}

func (r *recordingFS) ReadDir(name string) ([]fs.DirEntry, error) {
	entries, err := fs.ReadDir(r.FS, name)
	r.record(err)
	return entries, err
}

func (r *recordingFS) Stat(name string) (fs.FileInfo, error) {
	info, err := fs.Stat(r.FS, name)
	r.record(err)
	return info, err
}

func (r *recordingFS) record(err error) {
	if r.missing != nil || !errors.Is(err, ErrMissingObject) {
		return
	}
	var pe *fs.PathError
	if errors.As(err, &pe) {
		err = pe.Err
	}
	r.missing = err
}
