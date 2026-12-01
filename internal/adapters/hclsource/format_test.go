package hclsource

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/madstone-tech/ayida/v2/internal/core/entities/arch"
)

const messy = `system    "billing"   {
# keep this comment exactly here
      description="Billing"
        owner = "finance"   # trailing comment
}

   container "api" {
system=system.billing
}
`

func TestFormatCanonicalises(t *testing.T) {
	t.Parallel()

	root := writeTree(t, map[string]string{"a.ayida.hcl": messy})
	changed, diags, err := NewFormatter().Format(context.Background(), root)
	if err != nil {
		t.Fatalf("Format: %v", err)
	}
	if diags.HasErrors() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if len(changed) != 1 || changed[0] != "a.ayida.hcl" {
		t.Fatalf("changed = %v, want [a.ayida.hcl]", changed)
	}

	out := readFile(t, root, "a.ayida.hcl")

	// Comments survive, in place. This is the property the whole authoring
	// stage depends on: an agent editing a hand-written file must not destroy
	// the human's annotations.
	for _, want := range []string{
		"# keep this comment exactly here",
		"# trailing comment",
	} {
		if !containsStr(out, want) {
			t.Errorf("comment lost: %q\n%s", want, out)
		}
	}
	// Declaration order is preserved.
	if indexOfStr(out, `system "billing"`) > indexOfStr(out, `container "api"`) {
		t.Errorf("declarations were reordered:\n%s", out)
	}
	// Alignment is canonical.
	if containsStr(out, `description="Billing"`) {
		t.Errorf("assignment not canonicalised:\n%s", out)
	}
}

// TestFormatIsIdempotent covers SC-007. A formatter that keeps changing its
// own output cannot be used as a CI gate.
func TestFormatIsIdempotent(t *testing.T) {
	t.Parallel()

	root := writeTree(t, map[string]string{"a.ayida.hcl": messy})
	f := NewFormatter()

	if _, _, err := f.Format(context.Background(), root); err != nil {
		t.Fatalf("first Format: %v", err)
	}
	afterFirst := readFile(t, root, "a.ayida.hcl")

	changed, _, err := f.Format(context.Background(), root)
	if err != nil {
		t.Fatalf("second Format: %v", err)
	}
	if len(changed) != 0 {
		t.Errorf("second run reported %v as changed; formatting is not idempotent", changed)
	}
	if readFile(t, root, "a.ayida.hcl") != afterFirst {
		t.Error("the second run rewrote the file")
	}
}

// TestFormatAlignsDirection: fmt keeps direction where the author wrote it and
// aligns it with the other attributes of the block (feature 025, FR-015).
func TestFormatAlignsDirection(t *testing.T) {
	t.Parallel()

	src := "project \"p\" {\n  description = \"x\"\n  direction=\"down\"\n}\n\n" +
		"deployment \"prod\" {\n  provider = \"aws\"\n  direction=\"right\"\n}\n"
	want := "project \"p\" {\n  description = \"x\"\n  direction   = \"down\"\n}\n\n" +
		"deployment \"prod\" {\n  provider  = \"aws\"\n  direction = \"right\"\n}\n"
	root := writeTree(t, map[string]string{"a.ayida.hcl": src})
	f := NewFormatter()
	if _, diags, err := f.Format(context.Background(), root); err != nil || diags.HasErrors() {
		t.Fatalf("Format: %v %v", err, diags)
	}
	if got := readFile(t, root, "a.ayida.hcl"); got != want {
		t.Fatalf("formatted:\n%s\nwant:\n%s", got, want)
	}
	if changed, _, err := f.Format(context.Background(), root); err != nil || len(changed) != 0 {
		t.Errorf("second Format changed %v (err %v), want nothing", changed, err)
	}
}

func TestFormatLeavesCanonicalFilesAlone(t *testing.T) {
	t.Parallel()

	canonical := "system \"billing\" {\n  description = \"Billing\"\n}\n"
	root := writeTree(t, map[string]string{"a.ayida.hcl": canonical})

	changed, _, err := NewFormatter().Format(context.Background(), root)
	if err != nil {
		t.Fatalf("Format: %v", err)
	}
	if len(changed) != 0 {
		t.Errorf("a canonical file was reported as changed: %v", changed)
	}
	if got := readFile(t, root, "a.ayida.hcl"); got != canonical {
		t.Errorf("a canonical file was rewritten:\n%q", got)
	}
}

// TestFormatRefusesUnparseableFile covers FR-035. hclwrite.Format is purely
// lexical and would happily rewrite a broken file, so the parse check is what
// makes running fmt over a whole project safe.
func TestFormatRefusesUnparseableFile(t *testing.T) {
	t.Parallel()

	broken := "system \"oops\" {\n"
	root := writeTree(t, map[string]string{
		"broken.ayida.hcl": broken,
		"fine.ayida.hcl":   messy,
	})

	changed, diags, err := NewFormatter().Format(context.Background(), root)
	if err != nil {
		t.Fatalf("Format: %v", err)
	}

	if got := readFile(t, root, "broken.ayida.hcl"); got != broken {
		t.Errorf("an unparseable file was rewritten:\n%q", got)
	}
	if !diags.HasErrors() {
		t.Error("no diagnostic for the unparseable file")
	}
	for _, d := range diags {
		if d.Code != arch.CodeSyntaxError {
			t.Errorf("code = %q, want %q", d.Code, arch.CodeSyntaxError)
		}
		if d.Range.StartLine < 1 {
			t.Error("the diagnostic has no source position")
		}
	}
	// A broken file must not stop its siblings being formatted.
	if len(changed) != 1 || changed[0] != "fine.ayida.hcl" {
		t.Errorf("changed = %v, want [fine.ayida.hcl]", changed)
	}
}

// TestCheckWritesNothing covers FR-035a.
func TestCheckWritesNothing(t *testing.T) {
	t.Parallel()

	root := writeTree(t, map[string]string{
		"a.ayida.hcl": messy,
		"b.ayida.hcl": messy,
		"c.ayida.hcl": "system \"ok\" {\n  description = \"fine\"\n}\n",
	})

	changed, _, err := NewFormatter().Check(context.Background(), root)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if len(changed) != 2 || changed[0] != "a.ayida.hcl" || changed[1] != "b.ayida.hcl" {
		t.Errorf("changed = %v, want [a.ayida.hcl b.ayida.hcl] in sorted order", changed)
	}
	for _, name := range []string{"a.ayida.hcl", "b.ayida.hcl"} {
		if readFile(t, root, name) != messy {
			t.Errorf("%s was modified by Check", name)
		}
	}
}

// TestFormatPreservesFileMode: a formatter should be the least invasive tool
// in the chain.
func TestFormatPreservesFileMode(t *testing.T) {
	t.Parallel()

	root := writeTree(t, map[string]string{"a.ayida.hcl": messy})
	path := filepath.Join(root, "a.ayida.hcl")
	if err := os.Chmod(path, 0o600); err != nil {
		t.Fatal(err)
	}

	if _, _, err := NewFormatter().Format(context.Background(), root); err != nil {
		t.Fatalf("Format: %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Errorf("file mode = %v, want 0600", got)
	}
}

func readFile(t *testing.T, root, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, name))
	if err != nil {
		t.Fatalf("reading %s: %v", name, err)
	}
	return string(b)
}

func containsStr(s, sub string) bool { return indexOfStr(s, sub) >= 0 }

func indexOfStr(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
