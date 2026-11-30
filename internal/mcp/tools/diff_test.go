package tools

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/madstone-tech/ayida/v2/internal/adapters/encoding"
	"github.com/madstone-tech/ayida/v2/internal/adapters/gitrepo"
	"github.com/madstone-tech/ayida/v2/internal/adapters/gitrepo/gitrepotest"
	"github.com/madstone-tech/ayida/v2/internal/adapters/hclsource"
	"github.com/madstone-tech/ayida/v2/internal/core/usecases"
)

const (
	diffBroken = "project \"p\" {}\nsystem \"s\" {}\ncontainer \"api\" {\n  system = system.nope\n}\n"
	diffV1     = "project \"p\" {}\nsystem \"s\" {}\ncontainer \"api\" {\n  system     = system.s\n  technology = \"Go\"\n}\n"
	diffV2     = "project \"p\" {}\nsystem \"s\" {}\ncontainer \"api\" {\n  system     = system.s\n  technology = \"Rust\"\n}\n"
)

// newDiffTool commits a project that does not compile, then v1, then writes
// v2 to disk. It wires real adapters the way cmd/wiring.go does.
func newDiffTool(t *testing.T) (*DiffTool, string) {
	t.Helper()
	dir, _ := gitrepotest.NewRepo(t, map[string]string{"a.ayida.hcl": diffBroken}, map[string]string{"a.ayida.hcl": diffV1})
	if err := os.WriteFile(filepath.Join(dir, "a.ayida.hcl"), []byte(diffV2), 0o644); err != nil {
		t.Fatal(err)
	}
	src := hclsource.New()
	deps := usecases.DiffDeps{Source: src, Snapshots: src, History: gitrepo.NewReader(), Exports: encoding.ExportFile{}}
	return NewDiffTool(deps, dir, "2.0.0", encoding.NewEncoder()), dir
}

// TestDiffToolDefaults covers user story 5 scenarios 1 and 2: HEAD against
// the disk, TOON with the counts before the rows.
func TestDiffToolDefaults(t *testing.T) {
	t.Parallel()
	tool, _ := newDiffTool(t)
	out, err := tool.Call(t.Context(), map[string]any{})
	if err != nil {
		t.Fatal(err)
	}
	s := out.(string)
	counts, changes := strings.Index(s, "counts:"), strings.Index(s, "changes[#1]{class,address,old,summary,blast}:")
	if counts < 0 || changes < counts || !strings.Contains(s, "\nto: worktree\n") ||
		!strings.Contains(s, `attribute_changed,container.api,"","technology: \"Go\" -> \"Rust\"",0`) {
		t.Errorf("compact TOON result:\n%s", s)
	}
}

// TestDiffToolRanges: from alone, and from with to, with the full shape.
func TestDiffToolRanges(t *testing.T) {
	t.Parallel()
	tool, _ := newDiffTool(t)
	m := callJSON(t, tool, map[string]any{"from": "HEAD", "detail": "full"})
	if m["to"].(map[string]any)["kind"] != "worktree" || len(m["changes"].([]any)) != 1 {
		t.Errorf("from HEAD: %v", m)
	}
	m = callJSON(t, tool, map[string]any{"from": "HEAD", "to": "HEAD", "detail": "full"})
	if m["to"].(map[string]any)["kind"] != "commit" || m["changes"] != nil {
		t.Errorf("HEAD to HEAD: %v", m)
	}
	m = callJSON(t, tool, map[string]any{})
	if m["from"] == "" || m["changes"].([]any)[0].(map[string]any)["summary"] != `technology: "Go" -> "Rust"` {
		t.Errorf("compact JSON: %v", m)
	}
}

// TestDiffToolErrors covers contracts/mcp.md M-3: in-band errors, the
// diagnostics shaped by ranges, and refused arguments.
func TestDiffToolErrors(t *testing.T) {
	t.Parallel()
	tool, _ := newDiffTool(t)
	e := callJSON(t, tool, map[string]any{"from": "v9.9"})["error"].(map[string]any)
	if e["reason"] != "unknown_revision" || e["side"] != "from" || e["input"] != "v9.9" {
		t.Errorf("unknown revision: %v", e)
	}
	e = callJSON(t, tool, map[string]any{"from_export": "../x.json"})["error"].(map[string]any)
	if e["reason"] != "export_outside_root" || e["message"] != `"../x.json" is outside the project root` {
		t.Errorf("export outside the root: %v", e)
	}
	e = callJSON(t, tool, map[string]any{"from": "HEAD~1"})["error"].(map[string]any)
	d := e["diagnostics"].([]any)[0].(map[string]any)
	if e["reason"] != "does_not_compile" || d["at"] != "a.ayida.hcl:4" || d["range"] != nil {
		t.Errorf("compact diagnostics: %v", e)
	}
	e = callJSON(t, tool, map[string]any{"from": "HEAD~1", "ranges": "full"})["error"].(map[string]any)
	if d := e["diagnostics"].([]any)[0].(map[string]any); d["range"] == nil || d["summary"] == "" {
		t.Errorf("full diagnostics: %v", d)
	}
	for _, args := range []map[string]any{
		{"from_export": "base.json", "from": "HEAD"},
		{"from_export": "base.json", "to": "HEAD"},
		{"ranges": "bogus"},
		{"detail": "everything"},
	} {
		if _, err := tool.Call(t.Context(), args); err == nil {
			t.Errorf("%v: accepted, want an argument error", args)
		}
	}
}
