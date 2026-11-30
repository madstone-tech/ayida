package cmd

import (
	"bytes"
	"regexp"
	"slices"
	"testing"
)

func runChangelogIn(t *testing.T, opts DiffOptions) (code int, stdout, stderr string) {
	t.Helper()
	var out, errBuf bytes.Buffer
	opts.Stdout, opts.Stderr = &out, &errBuf
	code, err := runChangelogWith(t.Context(), opts)
	if err != nil {
		t.Fatalf("runChangelogWith: %v", err)
	}
	return code, out.String(), errBuf.String()
}

// bulletAddress is the first address of a changelog bullet.
var bulletAddress = regexp.MustCompile("(?m)^- `([^`]+)`(?: to `([^`]+)`)?")

// TestChangelogListsTheDiff covers SC-006 and SC-003: the changelog lists
// exactly the changes of the JSON output, and two runs are identical.
func TestChangelogListsTheDiff(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"attribute", "rename-moved", "rename-no-moved"} {
		dir, rng := fixtureRepo(t, name)
		changes, _ := diffChanges(t, DiffOptions{Root: dir, Range: rng})
		var want []string
		for _, c := range changes {
			want = append(want, c.Address)
		}
		code, md, stderr := runChangelogIn(t, DiffOptions{Root: dir, Range: rng})
		if code != 0 || stderr != "" {
			t.Fatalf("%s: exit %d: %s", name, code, stderr)
		}
		var got []string
		for _, m := range bulletAddress.FindAllStringSubmatch(md, -1) {
			addr := m[1]
			if m[2] != "" { // a rename lists the old address first
				addr = m[2]
			}
			got = append(got, addr)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: changelog lists %v, JSON lists %v:\n%s", name, got, want, md)
		}
		if _, again, _ := runChangelogIn(t, DiffOptions{Root: dir, Range: rng}); again != md {
			t.Errorf("%s: two runs differ", name)
		}
	}
}

// TestChangelogError: an input failure prints no markdown and exits 1.
func TestChangelogError(t *testing.T) {
	t.Parallel()
	dir, _ := fixtureRepo(t, "attribute")
	code, out, stderr := runChangelogIn(t, DiffOptions{Root: dir, Range: "a...b"})
	if code != 1 || out != "" || stderr != "Error: merge-base ranges (a...b) are not supported\n" {
		t.Errorf("exit %d, stdout %q, stderr %q", code, out, stderr)
	}
}
