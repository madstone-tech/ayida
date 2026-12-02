package usecases

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/madstone-tech/ayida/v2/internal/core/entities/arch"
	"github.com/madstone-tech/ayida/v2/internal/core/entities/authoring"
)

// LanguageResult describes the architecture language for a client that is
// about to edit it (feature 017, FR-001..FR-003). Addresses and Docs are set
// only when every block is asked for.
type LanguageResult struct {
	OK bool `json:"ok" toon:"ok"`
	// ServerVersion is the serving binary's version; "" for a development
	// build. The MCP tool fills it from the wired appVersion.
	ServerVersion string              `json:"server_version" toon:"server_version"`
	Blocks        []LanguageBlockView `json:"blocks,omitempty" toon:"blocks,omitempty"`
	Addresses     []AddressFormView   `json:"addresses,omitempty" toon:"addresses,omitempty"`
	Docs          string              `json:"docs,omitempty" toon:"docs,omitempty"`
	// Note says how the block is written when it was asked for by its
	// apply_edit target name, such as relationship for uses (issue #23).
	Note  string     `json:"note,omitempty" toon:"note,omitempty"`
	Error *ReadError `json:"error,omitempty" toon:"error,omitempty"`
}

// LanguageBlockView is one block of the language.
type LanguageBlockView struct {
	Name        string             `json:"name" toon:"name"`
	Labels      []string           `json:"labels,omitempty" toon:"labels,omitempty"`
	LabelValues []string           `json:"label_values,omitempty" toon:"label_values,omitempty"`
	In          []string           `json:"in" toon:"in"`
	Attributes  []LanguageAttrView `json:"attributes,omitempty" toon:"attributes,omitempty"`
	// Reserved lists the label values the compiler derives automatically;
	// naming one replaces what it produces (view_shadowed, reported by
	// validate).
	Reserved []string `json:"reserved,omitempty" toon:"reserved,omitempty"`
	Example  string   `json:"example" toon:"example"`
}

// LanguageAttrView is one attribute of a block.
type LanguageAttrView struct {
	Name     string   `json:"name" toon:"name"`
	Type     string   `json:"type" toon:"type"`
	Required bool     `json:"required,omitempty" toon:"required,omitempty"`
	Values   []string `json:"values,omitempty" toon:"values,omitempty"`
	Kinds    []string `json:"kinds,omitempty" toon:"kinds,omitempty"`
	Note     string   `json:"note,omitempty" toon:"note,omitempty"`
}

// AddressFormView is how one apply_edit target is addressed.
type AddressFormView struct {
	Target  string `json:"target" toon:"target"`
	Pattern string `json:"pattern" toon:"pattern"`
	Example string `json:"example" toon:"example"`
	Note    string `json:"note,omitempty" toon:"note,omitempty"`
}

// docsRule is the one path rule a reader of a nested source file does not
// expect, so the description states it outright. It states the same rule as
// the per-attribute note in the language table (arch/schemas.go).
const docsRule = "docs paths are relative to the declaring file, with the project root as a fallback"

// targetAliases maps the apply_edit target names that are not block names to
// the block they edit (issue #23). A client that has learned the word from
// apply_edit or query asks schema for it, and the language spells it
// differently. element has no single block, so it is not here.
var targetAliases = map[string]string{
	string(authoring.TargetRelationship): "uses",
	string(authoring.TargetEnvironment):  "deployment",
	string(authoring.TargetGroup):        "node",
}

// DescribeLanguage returns every block, or only the named one. A block may be
// named by its apply_edit target name. An unknown name is refused with every
// block name, closest first.
func DescribeLanguage(block string) *LanguageResult {
	if block == "" {
		out := &LanguageResult{OK: true, Docs: docsRule}
		for _, b := range arch.Language {
			out.Blocks = append(out.Blocks, blockView(b))
		}
		for _, f := range authoring.AddressForms {
			out.Addresses = append(out.Addresses,
				AddressFormView{Target: string(f.Target), Pattern: f.Pattern, Example: f.Example, Note: f.Note})
		}
		return out
	}
	asked := strings.ToLower(block)
	note := ""
	if name, ok := targetAliases[asked]; ok {
		note = fmt.Sprintf("%s is the apply_edit target; its block is written %s", asked, name)
		asked = name
	}
	b, ok := arch.LanguageBlockNamed(asked)
	if !ok {
		return &LanguageResult{Error: &ReadError{Reason: "unknown_block",
			Detail: "no block named " + block, Suggestions: rankedBlockNames(asked)}}
	}
	return &LanguageResult{OK: true, Note: note, Blocks: []LanguageBlockView{blockView(b)}}
}

// rankedBlockNames returns every block name, closest to asked first. A block
// is as close as its own name or any target alias of it, so relationships
// leads with uses. Ties keep the table's order, which is alphabetical.
func rankedBlockNames(asked string) []string {
	dist := make(map[string]int, len(arch.Language))
	names := make([]string, len(arch.Language))
	for i, b := range arch.Language {
		names[i] = b.Name
		dist[b.Name] = editDistance(asked, b.Name)
	}
	for alias, name := range targetAliases {
		dist[name] = min(dist[name], editDistance(asked, alias))
	}
	slices.SortStableFunc(names, func(a, b string) int { return cmp.Compare(dist[a], dist[b]) })
	return names
}

func blockView(b arch.LanguageBlock) LanguageBlockView {
	v := LanguageBlockView{Name: b.Name, Labels: b.Labels, LabelValues: b.LabelValues, In: b.In,
		Reserved: b.ReservedNames, Example: b.Example}
	for _, a := range b.Attrs {
		v.Attributes = append(v.Attributes, LanguageAttrView{Name: a.Name, Type: a.Type, Required: a.Required,
			Values: a.Values, Kinds: a.Kinds, Note: a.Note})
	}
	return v
}
