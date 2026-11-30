package hclsource

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/madstone-tech/ayida/v2/internal/core/entities/arch"
)

// SourceSuffix identifies an architecture source file. A plain ".hcl" file is
// not source: projects routinely hold unrelated HCL, and silently compiling it
// would be worse than ignoring it (FR-002).
const SourceSuffix = ".ayida.hcl"

// skipDirs are never descended into. dist/ holds generated output, and reading
// it back would let a rendered artefact re-enter the model as authored source
// — exactly the two-sources-of-truth defect this release removes.
var skipDirs = map[string]bool{
	".git":         true,
	"dist":         true,
	"vendor":       true,
	"node_modules": true,
}

// SourceFile is one discovered input.
type SourceFile struct {
	// Rel is project-relative with forward slashes, on every platform. It is
	// also the file's name in the file system it was discovered in.
	Rel string
	// Abs is the path to open on disk. DiscoverDir fills it; a file found by
	// Discover in a snapshot has none.
	Abs string
}

// Discover walks fsys and returns every architecture source file in it,
// sorted by Rel (FR-001, FR-040). The disk and a commit snapshot use this one
// walk, so both sides of a diff find the same files (feature 024, R2).
//
// Finding nothing is not an error: it returns a no_source_found diagnostic so
// the caller can report it alongside anything else it knows (FR-005). The
// error return is reserved for a file system that cannot be walked at all.
func Discover(fsys fs.FS) ([]SourceFile, arch.Diagnostics, error) {
	return discover(fsys, "the project root")
}

// discover is Discover with where naming the walked tree in the
// no_source_found detail: the root path on disk, as before feature 024.
func discover(fsys fs.FS, where string) ([]SourceFile, arch.Diagnostics, error) {
	var (
		files []SourceFile
		diags arch.Diagnostics
	)

	walkErr := fs.WalkDir(fsys, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			if name == "." {
				return err
			}
			// An unreadable directory is a diagnostic against that path, not a
			// reason to abandon the run: the author should see every problem
			// from one invocation (FR-031).
			diags = append(diags, arch.Diagnostic{
				Severity: arch.SeverityError,
				Code:     arch.CodeSyntaxError,
				Summary:  "Cannot read path",
				Detail:   err.Error(),
				Range:    arch.SourceRange{File: name},
			})
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}

		if d.IsDir() {
			if name == "." {
				return nil
			}
			if skipDirs[d.Name()] || strings.HasPrefix(d.Name(), ".") {
				return fs.SkipDir
			}
			return nil
		}

		if isSourceName(d.Name()) {
			files = append(files, SourceFile{Rel: name})
		}
		return nil
	})
	if walkErr != nil {
		return nil, diags, fmt.Errorf("walking project root: %w", walkErr)
	}

	sort.Slice(files, func(i, j int) bool { return files[i].Rel < files[j].Rel })

	if len(files) == 0 {
		diags = append(diags, arch.Diagnostic{
			Severity: arch.SeverityError,
			Code:     arch.CodeNoSourceFound,
			Summary:  "No architecture source found",
			Detail: fmt.Sprintf(
				"No *%s files were found under %s. An architecture is described in "+
					"*%s files; create one, for example arch%s, with a project block.",
				SourceSuffix, where, SourceSuffix, SourceSuffix),
		})
	}

	return files, diags, nil
}

// DiscoverDir is Discover over the directory root on disk, confined to it with
// os.Root, and fills each file's Abs for the callers that write or hash files.
func DiscoverDir(root string) ([]SourceFile, arch.Diagnostics, error) {
	r, err := openRoot(root)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = r.Close() }() // read-only; a close error loses nothing
	files, diags, err := discover(r.FS(), root)
	for i := range files {
		files[i].Abs = filepath.Join(root, filepath.FromSlash(files[i].Rel))
	}
	return files, diags, err
}

// openRoot opens the project root, refusing a path that is not a directory.
func openRoot(root string) (*os.Root, error) {
	info, err := os.Stat(root)
	if err != nil {
		return nil, fmt.Errorf("reading project root %s: %w", root, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("project root %s is not a directory", root)
	}
	r, err := os.OpenRoot(root)
	if err != nil {
		return nil, fmt.Errorf("opening project root %s: %w", root, err)
	}
	return r, nil
}

// isSourceName reports whether a file name is architecture source. The name
// must have a segment before the suffix, so a bare "ayida.hcl" is not source.
func isSourceName(name string) bool {
	return strings.HasSuffix(name, SourceSuffix) && len(name) > len(SourceSuffix)
}
