package encoding

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/madstone-tech/ayida/v2/internal/core/usecases"
)

// TestReadExport: an export written by EncodeIRJSON reads back, from a path
// inside the root with or without confinement.
func TestReadExport(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	b, err := EncodeIRJSON(sampleIR())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "releases"), 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "releases", "1.json")
	if err := os.WriteFile(path, b, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		path    string
		confine bool
	}{{path, false}, {"releases/1.json", true}, {path, true}} {
		ir, err := ExportFile{}.ReadExport(t.Context(), root, tt.path, tt.confine)
		if err != nil {
			t.Fatalf("%+v: %v", tt, err)
		}
		if !reflect.DeepEqual(ir.Elements, sampleIR().Elements) {
			t.Errorf("%+v: elements %+v", tt, ir.Elements)
		}
	}
}

// TestReadExportSchemaVersion covers user story 3 scenario 2: the version is
// in the message.
func TestReadExportSchemaVersion(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "v2.json")
	if err := os.WriteFile(path, []byte(`{"schemaVersion": 2}`), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := ExportFile{}.ReadExport(t.Context(), "", path, false)
	if err == nil || !strings.Contains(err.Error(), "version 2") {
		t.Errorf("err = %v, want one that names version 2", err)
	}
}

// TestReadExportConfined: the MCP tool reads only inside the project root.
func TestReadExportConfined(t *testing.T) {
	t.Parallel()
	parent := t.TempDir()
	root := filepath.Join(parent, "project")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(parent, "outside.json")
	if err := os.WriteFile(outside, []byte(`{"schemaVersion": 1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"../outside.json", outside} {
		if _, err := (ExportFile{}).ReadExport(t.Context(), root, path, true); !errors.Is(err, usecases.ErrExportOutsideRoot) {
			t.Errorf("%s: %v, want ErrExportOutsideRoot", path, err)
		}
	}
}
