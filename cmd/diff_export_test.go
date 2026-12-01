package cmd

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// TestDiffFromExport covers user story 3 scenario 1: outside a repository,
// the diff from an export equals the diff from the commit that held the same
// files.
func TestDiffFromExport(t *testing.T) {
	t.Parallel()
	files := readTree(t, filepath.Join("..", "testdata", "diff", "attribute", "old"))
	plain := project(t, files)
	base := filepath.Join(t.TempDir(), "base.json")
	if code, _, stderr := runExportIn(t, plain, "json", base); code != 0 {
		t.Fatalf("export: exit %d: %s", code, stderr)
	}
	repo := commitFixture(t, "attribute", "")
	for _, dir := range []string{plain, repo} {
		editFile(t, filepath.Join(dir, "containers.ayida.hcl"), `"Lambda (Node)"`, `"Lambda (Go)"`)
	}
	fromExport, _ := diffChanges(t, DiffOptions{Root: plain, FromExport: base})
	fromHead, _ := diffChanges(t, DiffOptions{Root: repo, Range: "HEAD"})
	if len(fromHead) != 1 || !reflect.DeepEqual(fromExport, fromHead) {
		t.Errorf("--from-export: %+v\ndiff HEAD:     %+v", fromExport, fromHead)
	}
}

// TestDiffFromExportErrors: a range with --from-export, and a revision
// outside a repository, fail with the messages of contracts/cli.md C-5.
func TestDiffFromExportErrors(t *testing.T) {
	t.Parallel()
	plain := project(t, readTree(t, filepath.Join("..", "testdata", "diff", "attribute", "old")))
	for _, tt := range []struct {
		opts DiffOptions
		msg  string
	}{
		{DiffOptions{Root: plain, FromExport: "base.json", Range: "HEAD"},
			"Error: --from-export compares against the files on disk; remove \"HEAD\"\n"},
		{DiffOptions{Root: plain, Range: "HEAD"},
			"Error: " + plain + " is not inside a git repository; use --from-export to compare against an export\n"},
		{DiffOptions{Root: plain, FromExport: filepath.Join(plain, "missing.json")},
			"Error: " + filepath.Join(plain, "missing.json") + ": open "},
	} {
		code, out, stderr := runDiffIn(t, tt.opts)
		if code != 1 || out != "" || !strings.HasPrefix(stderr, tt.msg) {
			t.Errorf("%+v: exit %d, stdout %q, stderr %q; want 1 and %q", tt.opts, code, out, stderr, tt.msg)
		}
	}
}

// TestDiffFromExportDirection: an export carries the project direction, so a
// diff against it reports a changed direction (feature 025, E-1, D-1).
func TestDiffFromExportDirection(t *testing.T) {
	t.Parallel()
	root := project(t, directionFiles())
	base := filepath.Join(t.TempDir(), "base.json")
	if code, _, stderr := runExportIn(t, root, "json", base); code != 0 {
		t.Fatalf("export: exit %d: %s", code, stderr)
	}
	editFile(t, filepath.Join(root, "arch.ayida.hcl"), `direction     = "down"`, `direction     = "right"`)
	changes, _ := diffChanges(t, DiffOptions{Root: root, FromExport: base})
	if len(changes) != 1 || changes[0].Class != "attribute_changed" || changes[0].Address != "project" {
		t.Fatalf("changes = %+v, want one attribute change of the project", changes)
	}
	if _, out, _ := runDiffIn(t, DiffOptions{Root: root, FromExport: base, Format: "json"}); !strings.Contains(out, `"direction"`) {
		t.Errorf("the change does not name direction:\n%s", out)
	}
}
