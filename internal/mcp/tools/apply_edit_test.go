package tools

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/madstone-tech/ayida/v2/internal/adapters/encoding"
)

// readRevision returns the revision from a validate call.
func readRevision(t *testing.T, svcTools toolCaller) string {
	t.Helper()
	return callJSON(t, svcTools, map[string]any{})["revision"].(string)
}

func edit(op, target, address string, extra ...any) map[string]any {
	e := map[string]any{"op": op, "target": target, "address": address}
	for i := 0; i < len(extra); i += 2 {
		e[extra[i].(string)] = extra[i+1]
	}
	return e
}

func TestApplyEditTool(t *testing.T) {
	t.Parallel()
	root := fixture(t, "two-systems")
	svc, enc := newService(root), encoding.NewEncoder()
	apply, validate := NewApplyEditTool(svc, enc), NewValidateTool(svc, enc)
	rev := readRevision(t, validate)
	mainBefore, _ := os.ReadFile(filepath.Join(root, "main.ayida.hcl"))

	preview := callJSON(t, apply, map[string]any{"base_revision": rev, "preview": true, "edits": []any{
		edit("add", "element", "container.cache", "set", map[string]any{"system": "system.shop", "technology": "Redis"}),
	}})
	files := preview["files"].([]any)
	if preview["ok"] != true || preview["preview"] != true || len(files) != 1 ||
		!strings.Contains(files[0].(map[string]any)["diff"].(string), "+container \"cache\" {") {
		t.Fatalf("preview: %v", preview)
	}
	if now, _ := os.ReadFile(filepath.Join(root, "main.ayida.hcl")); string(now) != string(mainBefore) {
		t.Fatal("preview wrote to disk")
	}

	refusals := map[string]map[string]any{
		"invalid_edit":        edit("add", "element", "system.x", "set", map[string]any{"region": "eu"}),
		"not_found":           edit("remove", "relationship", "container.api.uses.nope"),
		"address_in_use":      edit("add", "element", "system.shop"),
		"dangling_references": edit("remove", "element", "container.ledger"),
		"compile_errors":      edit("update", "relationship", "container.api.uses.orders", "set", map[string]any{"target": "container.nowhere"}),
	}
	for reason, e := range refusals {
		got := callJSON(t, apply, map[string]any{"base_revision": rev, "edits": []any{e}})
		r, _ := got["refusal"].(map[string]any)
		if got["ok"] != false || r["reason"] != reason {
			t.Errorf("%s: %v", reason, got)
		}
	}
	stale := callJSON(t, apply, map[string]any{"base_revision": "r1-0123456789abcdef", "edits": []any{edit("add", "element", "system.x")}})
	if stale["refusal"].(map[string]any)["reason"] != "stale_revision" {
		t.Errorf("unknown revision: %v", stale)
	}

	done := callJSON(t, apply, map[string]any{"base_revision": rev, "edits": []any{
		edit("add", "element", "container.cache", "set", map[string]any{"system": "system.shop"}),
		edit("add", "relationship", "container.api.uses.cache", "set", map[string]any{"target": "container.cache"}),
	}})
	if done["ok"] != true || done["revision"] == rev {
		t.Fatalf("apply: %v", done)
	}
	if now, _ := os.ReadFile(filepath.Join(root, "main.ayida.hcl")); !strings.Contains(string(now), "target = container.cache") {
		t.Error("the edit was not written")
	}
	if v := callJSON(t, validate, map[string]any{}); v["ok"] != true {
		t.Errorf("the written project does not compile: %v", v["diagnostics"])
	}

	view := callJSON(t, apply, map[string]any{"base_revision": readRevision(t, validate), "edits": []any{
		edit("add", "view", "view.checkout", "set", map[string]any{"include": []any{"container.api", "external.bank"}, "tags": []any{"pci"}}),
	}})
	if view["ok"] != true {
		t.Fatalf("add view: %v", view["refusal"])
	}
	titled := callJSON(t, apply, map[string]any{"base_revision": readRevision(t, validate), "edits": []any{
		edit("update", "element", "container.api", "set", map[string]any{"title": "Orders API"}),
	}})
	if titled["ok"] != true {
		t.Fatalf("set title: %v", titled["refusal"])
	}
	empty := callJSON(t, apply, map[string]any{"base_revision": readRevision(t, validate), "edits": []any{
		edit("update", "element", "container.api", "set", map[string]any{"title": ""}),
	}})
	if r, _ := empty["refusal"].(map[string]any); r["reason"] != "invalid_edit" {
		t.Errorf("an empty title is refused: %v", empty)
	}
	shaped := callJSON(t, apply, map[string]any{"base_revision": readRevision(t, validate), "edits": []any{
		edit("update", "element", "container.orders_db", "set", map[string]any{"shape": "database"}),
	}})
	if shaped["ok"] != true {
		t.Fatalf("set shape: %v", shaped["refusal"])
	}
	onSystem := callJSON(t, apply, map[string]any{"base_revision": readRevision(t, validate), "edits": []any{
		edit("update", "element", "system.shop", "set", map[string]any{"shape": "database"}),
	}})
	if r, _ := onSystem["refusal"].(map[string]any); r["reason"] != "invalid_edit" || !strings.Contains(fmt.Sprint(r["detail"]), "set.shape") {
		t.Errorf("shape on a system is refused naming set.shape: %v", onSystem)
	}
	kinded := callJSON(t, apply, map[string]any{"base_revision": readRevision(t, validate), "edits": []any{
		edit("update", "relationship", "container.api.uses.orders", "set", map[string]any{"kind": "async", "tags": []any{"write"}}),
	}})
	if kinded["ok"] != true {
		t.Fatalf("set kind and tags: %v", kinded["refusal"])
	}
	badKind := callJSON(t, apply, map[string]any{"base_revision": readRevision(t, validate), "edits": []any{
		edit("update", "relationship", "container.api.uses.orders", "set", map[string]any{"kind": "event"}),
	}})
	if r, _ := badKind["refusal"].(map[string]any); r["reason"] != "invalid_edit" || !strings.Contains(fmt.Sprint(r["detail"]), "sync, async, trigger") {
		t.Errorf("an unknown kind is refused listing the allowed ones: %v", badKind)
	}
	desc := callJSON(t, NewDescribeTool(svc, enc, ServerInfo{Version: "1.0.0", Root: "."}), map[string]any{"level": "full"})
	if !strings.Contains(fmt.Sprint(desc["elements"]), "Orders API") {
		t.Errorf("describe shows the title: %v", desc["elements"])
	}
	if !strings.Contains(fmt.Sprint(desc["views"]), "view.checkout") || !strings.Contains(fmt.Sprint(desc["views"]), "external.bank") {
		t.Errorf("describe lists the new view: %v", desc["views"])
	}
}

// TestApplyEditDirection is feature 025, contract M-1: direction is set,
// refused outside its values, and cleared, on the project and on a deployment.
func TestApplyEditDirection(t *testing.T) {
	t.Parallel()
	root := fixture(t, "two-systems")
	svc, enc := newService(root), encoding.NewEncoder()
	apply, validate := NewApplyEditTool(svc, enc), NewValidateTool(svc, enc)
	run := func(e map[string]any) map[string]any {
		return callJSON(t, apply, map[string]any{"base_revision": readRevision(t, validate), "edits": []any{e}})
	}
	read := func(file string) string {
		b, _ := os.ReadFile(filepath.Join(root, file))
		return string(b)
	}
	set := run(edit("update", "project", "project", "set", map[string]any{"direction": "down"}))
	if set["ok"] != true || !regexp.MustCompile(`direction\s*= "down"`).MatchString(read("main.ayida.hcl")) {
		t.Fatalf("set project direction: %v\n%s", set, read("main.ayida.hcl"))
	}
	env := run(edit("update", "environment", "deployment.prod", "set", map[string]any{"direction": "right"}))
	prod := read("deploy.ayida.hcl")[strings.Index(read("deploy.ayida.hcl"), `deployment "prod"`):]
	if env["ok"] != true || !regexp.MustCompile(`direction\s*= "right"`).MatchString(prod) {
		t.Fatalf("set deployment direction: %v\n%s", env, prod)
	}
	for _, target := range [][2]string{{"project", "project"}, {"environment", "deployment.prod"}} {
		bad := run(edit("update", target[0], target[1], "set", map[string]any{"direction": "up"}))
		if r, _ := bad["refusal"].(map[string]any); r["reason"] != "invalid_edit" || !strings.Contains(fmt.Sprint(r["detail"]), "down, right") {
			t.Errorf("%s direction up is refused listing the allowed values: %v", target[0], bad)
		}
	}
	cleared := run(edit("update", "project", "project", "clear", []any{"direction"}))
	if cleared["ok"] != true || strings.Contains(read("main.ayida.hcl"), "direction") {
		t.Errorf("clear project direction: %v\n%s", cleared, read("main.ayida.hcl"))
	}
	if v := callJSON(t, validate, map[string]any{}); v["ok"] != true {
		t.Errorf("the written project does not compile: %v", v["diagnostics"])
	}
}

// TestOneAttributeEditDiff is SC-005 and FR-015: one new attribute is one +
// line, the realigned siblings are listed as whitespace, and a refusal still
// carries the full diagnostics.
func TestOneAttributeEditDiff(t *testing.T) {
	t.Parallel()
	svc, enc := newService(fixture(t, "first-run")), encoding.NewEncoder()
	apply := NewApplyEditTool(svc, enc)
	rev := readRevision(t, NewValidateTool(svc, enc))
	got := callJSON(t, apply, map[string]any{"base_revision": rev, "preview": true, "edits": []any{
		edit("update", "relationship", "container.timer.uses.start", "set", map[string]any{"description": "Starts a run"}),
	}})
	files, _ := got["files"].([]any)
	if len(files) != 1 {
		t.Fatalf("preview: %v", got)
	}
	f := files[0].(map[string]any)
	plus := 0
	for line := range strings.SplitSeq(f["diff"].(string), "\n") {
		if strings.HasPrefix(line, "+") && !strings.HasPrefix(line, "+++") {
			plus++
		}
	}
	if ws, _ := f["whitespace"].([]any); plus != 1 || len(ws) == 0 {
		t.Errorf("want one + line and realigned lines as whitespace, got %d + lines, whitespace %v:\n%s", plus, f["whitespace"], f["diff"])
	}

	refused := callJSON(t, apply, map[string]any{"base_revision": rev, "edits": []any{
		edit("update", "relationship", "container.timer.uses.start", "set", map[string]any{"target": "container.nowhere"}),
	}})
	diags, _ := refused["diagnostics"].([]any)
	if r, _ := refused["refusal"].(map[string]any); r["reason"] != "compile_errors" || len(diags) < 10 {
		t.Errorf("a refusal keeps refusal and the full diagnostics: %v", refused)
	}
	if _, ok := refused["diagnostics_added"]; ok {
		t.Errorf("a refusal has no delta: %v", refused)
	}
}
