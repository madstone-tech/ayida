package usecases

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"testing"
	"testing/fstest"

	"github.com/madstone-tech/ayida/v2/internal/core/entities/arch"
)

// fakeHistory is a concrete HistoryReader: each revision is a snapshot or an
// error.
type fakeHistory map[string]any

func (h fakeHistory) Snapshot(_ context.Context, _, rev string) (Snapshot, error) {
	switch v := h[rev].(type) {
	case Snapshot:
		return v, nil
	case error:
		return Snapshot{}, v
	}
	return Snapshot{}, fmt.Errorf("revision %q not found: %w", rev, ErrUnknownRevision)
}

// fakeSnapshots loads the model named by the file "model" of a snapshot. A
// file that cannot be read is a syntax_error, as in the real loader.
type fakeSnapshots map[string]*arch.SourceModel

func (s fakeSnapshots) LoadFS(_ context.Context, fsys fs.FS) (*arch.SourceModel, arch.Diagnostics, error) {
	b, err := fs.ReadFile(fsys, "model")
	if errors.Is(err, fs.ErrNotExist) {
		return &arch.SourceModel{}, arch.Diagnostics{{Severity: arch.SeverityError, Code: arch.CodeNoSourceFound}}, nil
	}
	if err != nil {
		return &arch.SourceModel{}, arch.Diagnostics{{Severity: arch.SeverityError, Code: arch.CodeSyntaxError, Detail: err.Error()}}, nil
	}
	return s[string(b)], nil, nil
}

// fakeExports reads an export by path.
type fakeExports map[string]any

func (e fakeExports) ReadExport(_ context.Context, _, path string, _ bool) (*arch.IR, error) {
	switch v := e[path].(type) {
	case *arch.IR:
		return v, nil
	case error:
		return nil, v
	}
	return nil, errors.New("no such file")
}

// unreadable fails every open with the given error.
type unreadable struct{ err error }

func (u unreadable) Open(name string) (fs.File, error) {
	return nil, &fs.PathError{Op: "open", Path: name, Err: u.err}
}

// portError is an adapter failure: its message is the user's, and it
// unwraps to the port error that names the reason.
type portError struct {
	msg  string
	kind error
}

func (e portError) Error() string { return e.msg }
func (e portError) Unwrap() error { return e.kind }

func snap(commit, model string) Snapshot {
	return Snapshot{Commit: commit, Path: ".", FS: fstest.MapFS{"model": {Data: []byte(model)}}}
}

// v1 is a small model, v2 adds a technology and asks for a future ayida.
func diffDeps() DiffDeps {
	v2 := smallModel()
	v2.Elements[1].Technology = "Go"
	v2.Project.Version, v2.Project.VersionRange = "~> 9.0", at(9)
	errs := smallModel()
	for i := range 7 {
		errs.Elements = append(errs.Elements, arch.ElementDecl{Kind: arch.KindContainer, Name: fmt.Sprintf("bad%d", i),
			Range: at(20 + i), Parent: ref("system.missing", 20+i)})
	}
	missing := portError{`revision "shallow" is not complete in /repo (shallow clone?)`, ErrMissingObject}
	return DiffDeps{
		Source:    stubSource{model: smallModel()},
		Snapshots: fakeSnapshots{"v1": smallModel(), "v2": v2, "errs": errs},
		History: fakeHistory{
			"HEAD":    snap("2222222222", "v2"),
			"main":    snap("1111111111", "v1"),
			"broken":  snap("3333333333", "errs"),
			"empty":   Snapshot{Commit: "4444444444", Path: "arch", FS: fstest.MapFS{}},
			"shallow": Snapshot{Commit: "5555555555", Path: ".", FS: unreadable{missing}},
			"gone":    fmt.Errorf("x: %w", ErrMissingObject),
			"norepo":  fmt.Errorf("x: %w", ErrNoRepository),
		},
		Exports: fakeExports{
			"base.json": BuildIR(smallModel(), mustResolve(smallModel())),
			"v2.json":   errors.New("unsupported export schema version 2"),
			"../x.json": fmt.Errorf("x: %w", ErrExportOutsideRoot),
		},
	}
}

func runDiff(t *testing.T, req DiffRequest) *DiffResult {
	t.Helper()
	res, err := Diff(t.Context(), diffDeps(), req)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

// TestParseRange covers research R5.
func TestParseRange(t *testing.T) {
	t.Parallel()
	for in, want := range map[string][2]string{
		"":         {"HEAD", ""},
		"main":     {"main", ""},
		"main..v2": {"main", "v2"},
		"main..":   {"main", "HEAD"},
		"..v2":     {"HEAD", "v2"},
		"..":       {"HEAD", "HEAD"},
		"HEAD~1":   {"HEAD~1", ""},
	} {
		older, newer, err := ParseRange(in)
		if err != nil || older != want[0] || newer != want[1] {
			t.Errorf("ParseRange(%q) = %q, %q, %v; want %q, %q", in, older, newer, err, want[0], want[1])
		}
	}
	for _, in := range []string{"a...b", "a..b..c"} {
		if _, _, err := ParseRange(in); err == nil {
			t.Errorf("ParseRange(%q) succeeded, want an error", in)
		}
	}
}

// TestDiffTwoCommits: both sides compile without the version check, the
// sides are named, and counts hold all six classes.
func TestDiffTwoCommits(t *testing.T) {
	t.Parallel()
	res := runDiff(t, DiffRequest{Range: "main..HEAD", BuildVersion: "2.0.0"})
	if res.Error != nil {
		t.Fatalf("error: %+v", res.Error)
	}
	if *res.From != (Side{Kind: "commit", Name: "main", Commit: "1111111111", Path: "."}) ||
		*res.To != (Side{Kind: "commit", Name: "HEAD", Commit: "2222222222", Path: "."}) {
		t.Errorf("sides %+v %+v", res.From, res.To)
	}
	want := DiffCounts{AttributeChanged: 2}
	if *res.Counts != want || len(res.Changes) != 2 {
		t.Fatalf("counts %+v, changes %+v", res.Counts, res.Changes)
	}
	if c := res.Changes[0]; c.Address != "container.c" || c.Details[0].Attribute != "technology" {
		t.Errorf("change %+v", c)
	}
	if c := res.Changes[1]; c.Family != FamilyProject || c.Details[0].Attribute != "ayida_version" {
		t.Errorf("change %+v", c)
	}
}

// TestDiffWorktree: one revision against the disk, which keeps its version
// check.
func TestDiffWorktree(t *testing.T) {
	t.Parallel()
	res := runDiff(t, DiffRequest{Range: "main", BuildVersion: "2.0.0"})
	if res.Error != nil || res.To.Kind != "worktree" || res.To.Name != "worktree" || len(res.Changes) != 0 {
		t.Errorf("result %+v (error %+v)", res, res.Error)
	}
	deps := diffDeps()
	v := smallModel()
	v.Project.Version, v.Project.VersionRange = "~> 9.0", at(9)
	deps.Source = stubSource{model: v}
	res, err := Diff(t.Context(), deps, DiffRequest{BuildVersion: "2.0.0"})
	if err != nil || res.Error == nil || res.Error.Reason != "does_not_compile" || res.Error.Side != "to" {
		t.Errorf("disk side with an unsatisfied version: %+v, %v", res.Error, err)
	}
}

// TestDiffDoesNotCompile: the first five errors, with full ranges, shaped
// per surface (constitution principle VI).
func TestDiffDoesNotCompile(t *testing.T) {
	t.Parallel()
	res := runDiff(t, DiffRequest{Range: "broken..HEAD"})
	e := res.Error
	if e == nil || e.Reason != "does_not_compile" || e.Side != "from" || e.Input != "broken" {
		t.Fatalf("error %+v", e)
	}
	if e.Message != "broken does not compile (7 errors)" || len(e.Diags) != 5 {
		t.Errorf("message %q, %d diagnostics", e.Message, len(e.Diags))
	}
	if res.From != nil || res.Counts != nil || res.Changes != nil {
		t.Errorf("a failed diff holds only the error: %+v", res)
	}
	res.ShapeDiagnostics(false)
	if d := e.Diagnostics[0]; d.At != "arch.ayida.hcl:20" || d.Range != nil || d.Summary != "" {
		t.Errorf("compact %+v", d)
	}
	res.ShapeDiagnostics(true)
	if d := e.Diagnostics[0]; d.Range == nil || d.Range.StartLine != 20 || d.At != "" {
		t.Errorf("full %+v", d)
	}
}

// TestDiffInputErrors: each input failure is in band, with its reason
// (FR-017).
func TestDiffInputErrors(t *testing.T) {
	t.Parallel()
	tests := []struct {
		req    DiffRequest
		side   string
		reason string
		msg    string
	}{
		{DiffRequest{Range: "a...b"}, "", "bad_range", "merge-base ranges (a...b) are not supported"},
		{DiffRequest{Range: "a..b..c"}, "", "bad_range", `"a..b..c" is not a range: use <rev>, <a>..<b>, <a>.. or ..<b>`},
		{DiffRequest{Range: "v9.9"}, "from", "unknown_revision", `revision "v9.9" not found: unknown revision`},
		{DiffRequest{Range: "gone"}, "from", "missing_object", ""},
		{DiffRequest{Range: "shallow"}, "from", "missing_object", `revision "shallow" is not complete in /repo (shallow clone?)`},
		{DiffRequest{Range: "norepo"}, "from", "no_repository", ""},
		{DiffRequest{Range: "main..empty"}, "to", "no_source", `revision "empty" has no *.ayida.hcl files at arch`},
		{DiffRequest{FromExport: "v2.json"}, "from", "bad_export", "v2.json: unsupported export schema version 2"},
		{DiffRequest{FromExport: "../x.json", ConfineExport: true}, "from", "export_outside_root", `"../x.json" is outside the project root`},
		{DiffRequest{FromExport: "base.json", Range: "HEAD"}, "", "bad_range", `--from-export compares against the files on disk; remove "HEAD"`},
	}
	for _, tt := range tests {
		e := runDiff(t, tt.req).Error
		if e == nil || e.Reason != tt.reason || e.Side != tt.side || (tt.msg != "" && e.Message != tt.msg) {
			t.Errorf("%+v: error %+v, want %s on %q: %q", tt.req, e, tt.reason, tt.side, tt.msg)
		}
	}
}

// TestDiffFromExport: the export is the older side.
func TestDiffFromExport(t *testing.T) {
	t.Parallel()
	res := runDiff(t, DiffRequest{FromExport: "base.json"})
	if res.Error != nil || *res.From != (Side{Kind: "export", Name: "base.json"}) || len(res.Changes) != 0 {
		t.Errorf("result %+v (error %+v)", res, res.Error)
	}
}
