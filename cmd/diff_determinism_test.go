package cmd

import "testing"

// TestDiffDeterminism covers SC-003: ten runs give identical bytes in each
// format.
func TestDiffDeterminism(t *testing.T) {
	t.Parallel()
	dir, rng := fixtureRepo(t, "attribute")
	for _, format := range []string{"text", "json", "toon"} {
		_, first, _ := runDiffIn(t, DiffOptions{Root: dir, Range: rng, Format: format})
		if first == "" {
			t.Fatalf("%s: no output", format)
		}
		for range 9 {
			if _, again, _ := runDiffIn(t, DiffOptions{Root: dir, Range: rng, Format: format}); again != first {
				t.Fatalf("%s output changed between runs:\n%s\n---\n%s", format, first, again)
			}
		}
	}
}
