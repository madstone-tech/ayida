package cmd

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/madstone-tech/ayida/v2/internal/core/usecases"
)

// microservicesWithDirection copies examples/microservices and, when
// direction is not "", sets it on the project block. The example keeps its
// own ayida_version constraint.
func microservicesWithDirection(t *testing.T, direction string) string {
	t.Helper()
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS("../examples/microservices")); err != nil {
		t.Fatal(err)
	}
	if direction == "" {
		return root
	}
	main := filepath.Join(root, "main.ayida.hcl")
	b, err := os.ReadFile(main)
	if err != nil {
		t.Fatal(err)
	}
	loc := projectOpen.FindIndex(b)
	if loc == nil {
		t.Fatal("no project block in main.ayida.hcl")
	}
	edited := string(b[:loc[1]]) + "\n  direction = \"" + direction + "\"" + string(b[loc[1]:])
	if err := os.WriteFile(main, []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

var svgViewBox = regexp.MustCompile(`viewBox="0 0 (\d+) (\d+)"`)

// svgRatio is the width-to-height ratio of an SVG's outer viewBox.
func svgRatio(t *testing.T, path string) float64 {
	t.Helper()
	m := svgViewBox.FindStringSubmatch(readString(t, path))
	if m == nil {
		t.Fatalf("%s: no viewBox", path)
	}
	w, _ := strconv.ParseFloat(m[1], 64)
	h, _ := strconv.ParseFloat(m[2], 64)
	return w / h
}

// shapeLines are a D2 file's lines without its direction line, sorted: the
// nodes, edges and labels it draws.
func shapeLines(t *testing.T, path string) []string {
	t.Helper()
	lines := slices.DeleteFunc(strings.Split(readString(t, path), "\n"), func(l string) bool {
		return strings.HasPrefix(strings.TrimSpace(l), "direction:")
	})
	slices.Sort(lines)
	return lines
}

// TestBuildProjectDirectionDown is US1 end to end: direction = "down" on the
// project lays out the landscape and deployment views top to bottom, removes
// the wide_view hint, and draws the same content (feature 025, SC-001,
// SC-002).
func TestBuildProjectDirectionDown(t *testing.T) {
	t.Parallel()
	out := t.TempDir()
	r := runBuildIn(t, microservicesWithDirection(t, "down"), out, "d2,svg")
	if r.code != usecases.ExitSuccess {
		t.Fatalf("exit = %d\n%s", r.code, r.stderr)
	}
	if strings.Contains(r.stderr, "too wide to read") {
		t.Errorf("wide_view hint with direction = \"down\":\n%s", r.stderr)
	}
	before := t.TempDir()
	if r := runBuildIn(t, microservicesWithDirection(t, ""), before, "d2"); r.code != usecases.ExitSuccess {
		t.Fatalf("build without direction: exit = %d\n%s", r.code, r.stderr)
	}
	for _, view := range []string{"landscape", "deployment-prod"} {
		d2 := filepath.Join(out, "diagrams", view+".d2")
		if !strings.Contains(readString(t, d2), "\ndirection: down\n") {
			t.Errorf("%s.d2 has no direction: down", view)
		}
		if ratio := svgRatio(t, filepath.Join(out, "diagrams", view+".svg")); ratio >= 1.5 {
			t.Errorf("%s.svg width/height = %.2f, want below 1.5 (SC-001)", view, ratio)
		}
		if !slices.Equal(shapeLines(t, d2), shapeLines(t, filepath.Join(before, "diagrams", view+".d2"))) {
			t.Errorf("%s.d2 draws other content than without direction (SC-002)", view)
		}
	}
}
