package hclsource

import (
	"reflect"
	"testing"
	"testing/fstest"

	"github.com/madstone-tech/ayida/v2/internal/core/entities/arch"
)

// TestLoadFSMatchesLoad: a commit snapshot and the same files on disk load to
// the same model, so the diff never reports a change that only the loader
// made (feature 024, research R2).
func TestLoadFSMatchesLoad(t *testing.T) {
	t.Parallel()
	files := map[string]string{
		"main.ayida.hcl":              "project \"p\" {}\nsystem \"shop\" {\n  docs = \"docs/api.md\"\n}\n",
		"payments/payments.ayida.hcl": "system \"payments\" {\n  docs = \"docs/api.md\"\n}\n",
		"docs/api.md":                 "# API\n",
		"payments/docs/api.md":        "# Payments API\n",
	}
	mapFS := fstest.MapFS{}
	for name, body := range files {
		mapFS[name] = &fstest.MapFile{Data: []byte(body)}
	}

	fromFS, fsDiags, err := New().LoadFS(t.Context(), mapFS)
	if err != nil {
		t.Fatal(err)
	}
	fromDisk, diskDiags, err := New().Load(t.Context(), writeTree(t, files))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(fsDiags, diskDiags) {
		t.Errorf("diagnostics differ:\n fs: %v\ndisk: %v", fsDiags, diskDiags)
	}
	if !reflect.DeepEqual(fromFS, fromDisk) {
		t.Errorf("models differ:\n fs: %+v\ndisk: %+v", fromFS, fromDisk)
	}
	if got := fromFS.Elements[1]; got.DocsPath != "payments/docs/api.md" || got.DocsVia != arch.DocsBoth {
		t.Errorf("docs of %s = %q (%s), want payments/docs/api.md (both)", got.Address(), got.DocsPath, got.DocsVia)
	}
}

// TestLoadFSSkipRules: the snapshot walk skips what the disk walk skips.
func TestLoadFSSkipRules(t *testing.T) {
	t.Parallel()
	mapFS := fstest.MapFS{
		"main.ayida.hcl":                     {Data: []byte("project \"p\" {}\n")},
		".git/x.ayida.hcl":                   {Data: []byte("system \"git\" {}\n")},
		"dist/x.ayida.hcl":                   {Data: []byte("system \"dist\" {}\n")},
		"vendor/x.ayida.hcl":                 {Data: []byte("system \"vendor\" {}\n")},
		"node_modules/x.ayida.hcl":           {Data: []byte("system \"nm\" {}\n")},
		".hidden/deep/x.ayida.hcl":           {Data: []byte("system \"hidden\" {}\n")},
		"notes.hcl":                          {Data: []byte("system \"notes\" {}\n")},
		"systems/payments/billing.ayida.hcl": {Data: []byte("system \"billing\" {}\n")},
	}
	m, diags, err := New().LoadFS(t.Context(), mapFS)
	if err != nil || len(diags) != 0 {
		t.Fatal(err, diags)
	}
	if want := []string{"main.ayida.hcl", "systems/payments/billing.ayida.hcl"}; !reflect.DeepEqual(m.Files, want) {
		t.Errorf("files = %v, want %v", m.Files, want)
	}
}

// TestLoadFSEmpty: a snapshot without source reports no_source_found.
func TestLoadFSEmpty(t *testing.T) {
	t.Parallel()
	_, diags, err := New().LoadFS(t.Context(), fstest.MapFS{"README.md": {Data: []byte("# x\n")}})
	if err != nil {
		t.Fatal(err)
	}
	if len(diags) != 1 || diags[0].Code != arch.CodeNoSourceFound || diags[0].Severity != arch.SeverityError {
		t.Fatalf("want one no_source_found error, got %v", diags)
	}
}
