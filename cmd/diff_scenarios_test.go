package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/madstone-tech/ayida/v2/internal/adapters/gitrepo/gitrepotest"
	"github.com/madstone-tech/ayida/v2/internal/core/usecases"
)

// readTree reads every file under dir into a map of slash paths.
func readTree(t *testing.T, dir string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, path)
		files[filepath.ToSlash(rel)] = string(b)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// fixtureRepo commits testdata/diff/<name>/old and then new, and returns the
// repository and the range between the two commits as short hashes.
func fixtureRepo(t *testing.T, name string) (dir, rng string) {
	t.Helper()
	base := filepath.Join("..", "testdata", "diff", name)
	dir, hashes := gitrepotest.NewRepo(t, readTree(t, filepath.Join(base, "old")), readTree(t, filepath.Join(base, "new")))
	return dir, hashes[0][:7] + ".." + hashes[1][:7]
}

func runDiffIn(t *testing.T, opts DiffOptions) (code int, stdout, stderr string) {
	t.Helper()
	var out, errBuf bytes.Buffer
	opts.Stdout, opts.Stderr = &out, &errBuf
	code, err := runDiffWith(t.Context(), opts)
	if err != nil {
		t.Fatalf("runDiffWith: %v", err)
	}
	return code, out.String(), errBuf.String()
}

// wireChange is the part of a JSON change these tests read.
type wireChange struct {
	Class       string   `json:"class"`
	Address     string   `json:"address"`
	OldAddress  string   `json:"oldAddress"`
	BlastRadius []string `json:"blastRadius"`
}

type wireResult struct {
	Changes []wireChange `json:"changes"`
}

// TestDiffScenarios covers SC-001, SC-002 and SC-007 with the roadmap
// scenarios (spec scenarios 1.1 to 1.7).
func TestDiffScenarios(t *testing.T) {
	t.Parallel()
	callers := []string{"container.web", "person.customer"}
	scenarios := map[string][]wireChange{
		"rename-moved":    {{Class: "renamed", Address: "container.payments_api", OldAddress: "container.api", BlastRadius: callers}},
		"rename-no-moved": {{Class: "added", Address: "container.batch_worker"}, {Class: "removed", Address: "container.worker"}},
		"rewire":          {{Class: "rewired", Address: "container.api.uses.orders", BlastRadius: callers}},
		"attribute":       {{Class: "attribute_changed", Address: "container.api", BlastRadius: callers}},
		"parent-move":     {{Class: "attribute_changed", Address: "container.worker"}},
		"rebound":         {{Class: "rebound", Address: "deployment.prod.instance.api"}},
		"format-only":     nil,
		"file-move":       nil,
	}
	for name, want := range scenarios {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir, rng := fixtureRepo(t, name)
			code, out, stderr := runDiffIn(t, DiffOptions{Root: dir, Range: rng, Format: "json"})
			if code != usecases.ExitSuccess || stderr != "" {
				t.Fatalf("exit %d, stderr %q", code, stderr)
			}
			var got wireResult
			if err := json.Unmarshal([]byte(out), &got); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got.Changes, want) {
				t.Errorf("changes:\n got %+v\nwant %+v", got.Changes, want)
			}
			golden := filepath.Join("..", "testdata", "diff", name, "expected.json")
			if *update {
				if err := os.WriteFile(golden, []byte(out), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if b, err := os.ReadFile(golden); err != nil || string(b) != out {
				t.Errorf("output differs from %s (run with -update after review):\n%s", golden, out)
			}
			_, text, _ := runDiffIn(t, DiffOptions{Root: dir, Range: rng, Format: "text"})
			checkTextNames(t, text, got.Changes)
		})
	}
}

// checkTextNames: the text output names every changed address and each
// blast radius, with its count (SC-007).
func checkTextNames(t *testing.T, text string, changes []wireChange) {
	t.Helper()
	for _, c := range changes {
		for _, a := range []string{c.Address, c.OldAddress} {
			if a != "" && !strings.Contains(text, " "+a) {
				t.Errorf("text does not name %s:\n%s", a, text)
			}
		}
		if n := len(c.BlastRadius); n > 0 {
			noun := map[bool]string{true: "dependent", false: "dependents"}[n == 1]
			line := fmt.Sprintf("  ! %d %s: %s\n", n, noun, strings.Join(c.BlastRadius, ", "))
			if !strings.Contains(text, line) {
				t.Errorf("text lacks %q:\n%s", line, text)
			}
		}
	}
	if len(changes) == 0 && !strings.HasSuffix(text, "\nNo architecture changes.\n") {
		t.Errorf("an empty diff says so:\n%s", text)
	}
}
