package cmd

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/madstone-tech/ayida/v2/internal/adapters/gitrepo/gitrepotest"
)

// genfixtureFiles builds the tools/genfixture shape in memory: about one
// system per twelve elements, then containers and components half and half,
// each container calling the next, spread over 200 files in ten
// directories. An element i for which changed(i) is true gets a new
// description.
func genfixtureFiles(elements int, changed func(int) bool) map[string]string {
	systems := max(elements/12, 1)
	containers := (elements - systems) / 2
	desc := func(i int) string {
		if changed(i) {
			return fmt.Sprintf("Synthetic element %d, edited", i)
		}
		return fmt.Sprintf("Synthetic element %d", i)
	}
	decls := make([]string, 0, elements)
	for i := range elements {
		switch {
		case i < systems:
			decls = append(decls, fmt.Sprintf("system \"sys_%d\" {\n  description = %q\n}\n", i, desc(i)))
		case i < systems+containers:
			c := i - systems
			decls = append(decls, fmt.Sprintf("container \"con_%d\" {\n  system      = system.sys_%d\n  description = %q\n  uses \"next\" {\n    target = container.con_%d\n  }\n}\n",
				c, c%systems, desc(i), (c+1)%containers))
		default:
			k := i - systems - containers
			decls = append(decls, fmt.Sprintf("component \"cmp_%d\" {\n  container   = container.con_%d\n  description = %q\n}\n", k, k%containers, desc(i)))
		}
	}
	files := map[string]string{"project.ayida.hcl": "project \"synthetic\" {}\n"}
	const shards = 200
	per := (len(decls) + shards - 1) / shards
	for f := 0; f*per < len(decls); f++ {
		files[fmt.Sprintf("group_%02d/part_%04d.ayida.hcl", f%10, f)] = strings.Join(decls[f*per:min((f+1)*per, len(decls))], "\n")
	}
	return files
}

// TestPerformanceDiff is SC-004: a diff of two commits of the 1,000-element
// model finishes in under 5 s on a developer laptop. The second case changes
// every element, the worst case for the blast radius (research R8). As in
// TestPerformanceBuild, the budget is logged, not enforced, on CI runners.
func TestPerformanceDiff(t *testing.T) {
	if testing.Short() || raceEnabled {
		t.Skip("performance test: skipped under -short and -race, whose overhead invalidates wall-clock budgets")
	}
	for name, tt := range map[string]struct {
		changed func(int) bool
		want    int
	}{
		"every tenth element": {func(i int) bool { return i%10 == 0 }, 100},
		"every element":       {func(int) bool { return true }, 1000},
	} {
		before := genfixtureFiles(1000, func(int) bool { return false })
		dir, _ := gitrepotest.NewRepo(t, before, genfixtureFiles(1000, tt.changed))
		start := time.Now()
		code, out, stderr := runDiffIn(t, DiffOptions{Root: dir, Range: "HEAD~1..HEAD", Format: "json"})
		took := time.Since(start)
		want := fmt.Sprintf(`"attribute_changed":%d,`, tt.want)
		if code != 0 || !strings.Contains(out, want) {
			t.Fatalf("%s: exit %d, want %s: %s", name, code, want, stderr)
		}
		t.Logf("%s: diff of two 1,000-element commits in %v", name, took)
		if took > 5*time.Second {
			if os.Getenv("CI") == "true" {
				t.Logf("NOTE: %s took %v, over the 5s developer-hardware budget; not enforced on CI runners", name, took)
			} else {
				t.Errorf("%s took %v, budget 5s (SC-004)", name, took)
			}
		}
	}
}
