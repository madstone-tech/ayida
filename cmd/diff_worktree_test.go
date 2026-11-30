package cmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/madstone-tech/ayida/v2/internal/adapters/gitrepo/gitrepotest"
)

// diffChanges runs a JSON diff and returns its changes and its newer side.
func diffChanges(t *testing.T, opts DiffOptions) (changes []wireChange, to string) {
	t.Helper()
	opts.Format = "json"
	code, out, stderr := runDiffIn(t, opts)
	if code != 0 {
		t.Fatalf("exit %d: %s%s", code, out, stderr)
	}
	var res struct {
		To      struct{ Kind, Name string } `json:"to"`
		Changes []wireChange                `json:"changes"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatal(err)
	}
	return res.Changes, res.To.Kind + "/" + res.To.Name
}

// commitFixture commits the old tree of a scenario, under prefix.
func commitFixture(t *testing.T, name, prefix string) string {
	t.Helper()
	files := map[string]string{}
	for rel, body := range readTree(t, filepath.Join("..", "testdata", "diff", name, "old")) {
		files[prefix+rel] = body
	}
	dir, _ := gitrepotest.NewRepo(t, files)
	return dir
}

func editFile(t *testing.T, path, old, new string) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(strings.Replace(string(b), old, new, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestDiffWorktree covers user story 2: a revision against the files on
// disk.
func TestDiffWorktree(t *testing.T) {
	t.Parallel()
	dir := commitFixture(t, "attribute", "")
	editFile(t, filepath.Join(dir, "containers.ayida.hcl"), `"Lambda (Node)"`, `"Lambda (Go)"`)
	want := []wireChange{{Class: "attribute_changed", Address: "container.api",
		BlastRadius: []string{"container.web", "person.customer"}}}
	for _, rng := range []string{"", "HEAD"} {
		got, to := diffChanges(t, DiffOptions{Root: dir, Range: rng})
		if !reflect.DeepEqual(got, want) || to != "worktree/worktree" {
			t.Errorf("diff %q: %+v to %s, want %+v to worktree", rng, got, to, want)
		}
	}
	if got, _ := diffChanges(t, DiffOptions{Root: dir, Range: "HEAD.."}); got != nil {
		t.Errorf("HEAD.. compares HEAD with HEAD: %+v", got)
	}
}

// TestDiffWorktreeNewFile: an uncommitted source file is on the newer side.
func TestDiffWorktreeNewFile(t *testing.T) {
	t.Parallel()
	dir := commitFixture(t, "attribute", "")
	body := "container \"queue\" {\n  system = system.payments\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "queue.ayida.hcl"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	got, _ := diffChanges(t, DiffOptions{Root: dir})
	if want := []wireChange{{Class: "added", Address: "container.queue"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("changes %+v, want %+v", got, want)
	}
}

// TestDiffWorktreeSubdirectory covers FR-015: -p names a directory of the
// repository, and each revision is read from it.
func TestDiffWorktreeSubdirectory(t *testing.T) {
	t.Parallel()
	dir := commitFixture(t, "rebound", "arch/")
	editFile(t, filepath.Join(dir, "arch", "deployment.ayida.hcl"), "module.api.*", "module.payments.*")
	got, _ := diffChanges(t, DiffOptions{Root: filepath.Join(dir, "arch"), Range: "HEAD"})
	if want := []wireChange{{Class: "rebound", Address: "deployment.prod.instance.api"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("changes %+v, want %+v", got, want)
	}
}
