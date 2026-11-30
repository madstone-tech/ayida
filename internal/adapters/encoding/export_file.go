package encoding

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/madstone-tech/ayida/v2/internal/core/entities/arch"
	"github.com/madstone-tech/ayida/v2/internal/core/usecases"
)

// ExportFile implements usecases.ExportReader: it reads a JSON export, the
// older side of `ayida diff --from-export` (feature 024, research R10).
type ExportFile struct{}

var _ usecases.ExportReader = ExportFile{}

// ReadExport reads and decodes the export at path. With confine, path is
// resolved against root and must stay inside it, through os.Root, so a
// symbolic link cannot lead out either. Without it, path is read as given.
// DecodeIRJSON refuses an unknown schemaVersion and names it (FR-017).
func (ExportFile) ReadExport(_ context.Context, root, path string, confine bool) (*arch.IR, error) {
	var (
		data []byte
		err  error
	)
	if confine {
		data, err = readConfined(root, path)
	} else {
		data, err = os.ReadFile(path)
	}
	if err != nil {
		return nil, err
	}
	return DecodeIRJSON(data)
}

func readConfined(root, path string) ([]byte, error) {
	if filepath.IsAbs(path) {
		absRoot, err := filepath.Abs(root)
		if err != nil {
			return nil, err
		}
		if path, err = filepath.Rel(absRoot, path); err != nil {
			return nil, fmt.Errorf("%s: %w", path, usecases.ErrExportOutsideRoot)
		}
	}
	if !filepath.IsLocal(path) {
		return nil, fmt.Errorf("%s: %w", path, usecases.ErrExportOutsideRoot)
	}
	r, err := os.OpenRoot(root)
	if err != nil {
		return nil, err
	}
	defer func() { _ = r.Close() }() // read-only; a close error loses nothing
	return r.ReadFile(path)
}
