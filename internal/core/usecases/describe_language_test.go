package usecases

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/madstone-tech/ayida/v2/internal/core/entities/arch"
)

func TestDescribeLanguageAll(t *testing.T) {
	t.Parallel()
	res := DescribeLanguage("")
	if !res.OK || res.Error != nil {
		t.Fatalf("not ok: %+v", res.Error)
	}
	if len(res.Blocks) != len(arch.Language) {
		t.Errorf("%d blocks, want %d", len(res.Blocks), len(arch.Language))
	}
	if len(res.Addresses) == 0 {
		t.Error("no address forms")
	}
	if !strings.Contains(res.Docs, "relative to the declaring file") || !strings.Contains(res.Docs, "project root as a fallback") {
		t.Errorf("docs rule %q", res.Docs)
	}
	i := slices.IndexFunc(res.Blocks, func(b LanguageBlockView) bool { return b.Name == "binding" })
	if got := res.Blocks[i].LabelValues; !slices.Equal(got, []string{"terraform", "cloudformation"}) {
		t.Errorf("binding label values %v", got)
	}
}

func TestDescribeLanguageOneBlock(t *testing.T) {
	t.Parallel()
	res := DescribeLanguage("view")
	if !res.OK || len(res.Blocks) != 1 || res.Blocks[0].Name != "view" {
		t.Fatalf("got %+v", res)
	}
	if res.Addresses != nil || res.Docs != "" {
		t.Error("a one-block answer carries the address forms or the docs rule")
	}
	var layout LanguageAttrView
	for _, a := range res.Blocks[0].Attributes {
		if a.Name == "layout" {
			layout = a
		}
	}
	if !slices.Equal(layout.Values, []string{"dagre", "elk"}) {
		t.Errorf("view.layout values %v", layout.Values)
	}
	reserved := res.Blocks[0].Reserved
	if len(reserved) == 0 || !strings.Contains(reserved[0], "landscape") {
		t.Errorf("view block carries no reserved names: %v", reserved)
	}
}

func TestDescribeLanguageUnknownBlock(t *testing.T) {
	t.Parallel()
	res := DescribeLanguage("sequence")
	if res.OK || res.Error == nil || res.Error.Reason != "unknown_block" {
		t.Fatalf("got %+v", res)
	}
	if !slices.Contains(res.Error.Suggestions, "view") || len(res.Error.Suggestions) != len(arch.Language) {
		t.Errorf("suggestions %v", res.Error.Suggestions)
	}
}

// TestDescribeLanguageTargetAliases is issue #23: the apply_edit target names
// that are not block names answer for their block, and say how it is written.
func TestDescribeLanguageTargetAliases(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct{ asked, block string }{
		{"relationship", "uses"},
		{"environment", "deployment"},
		{"group", "node"},
		{"Relationship", "uses"},
	} {
		res := DescribeLanguage(tt.asked)
		if !res.OK || len(res.Blocks) != 1 || res.Blocks[0].Name != tt.block {
			t.Errorf("%s: got %+v, want the %s block", tt.asked, res, tt.block)
			continue
		}
		if !strings.Contains(res.Note, "written "+tt.block) {
			t.Errorf("%s: note %q does not say the block is written %s", tt.asked, res.Note, tt.block)
		}
	}
	if res := DescribeLanguage("view"); res.Note != "" {
		t.Errorf("a real block name carries a note: %q", res.Note)
	}
}

// TestDescribeLanguageRanksSuggestions is issue #23: an unknown block still
// lists every block name, closest first, so the first one is worth trying.
func TestDescribeLanguageRanksSuggestions(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct{ asked, first string }{
		{"views", "view"},
		{"relationships", "uses"},
		{"deploy", "deployment"},
		{"instances", "instance"},
	} {
		res := DescribeLanguage(tt.asked)
		if res.OK || res.Error == nil || res.Error.Reason != "unknown_block" {
			t.Fatalf("%s: got %+v", tt.asked, res)
		}
		s := res.Error.Suggestions
		if len(s) != len(arch.Language) || s[0] != tt.first {
			t.Errorf("%s: suggestions %v, want %d names led by %s", tt.asked, s, len(arch.Language), tt.first)
		}
	}
}

// TestDescribeLanguageIsStable is FR-006: the same answer, byte for byte.
func TestDescribeLanguageIsStable(t *testing.T) {
	t.Parallel()
	first, _ := json.Marshal(DescribeLanguage(""))
	for range 20 {
		next, _ := json.Marshal(DescribeLanguage(""))
		if !bytes.Equal(first, next) {
			t.Fatal("the language description differs between calls")
		}
	}
}
