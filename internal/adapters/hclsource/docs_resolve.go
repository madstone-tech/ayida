package hclsource

import (
	"io/fs"
	"os"
	"path"

	"github.com/madstone-tech/ayida/v2/internal/core/entities/arch"
)

// resolveAllDocs resolves every element's docs path against the project's
// files, confined to the project (feature 018, R9). Overlaid source files are
// resolved the same way: docs files are never overlaid. The disk and a commit
// snapshot resolve through this one function, so an unchanged element never
// shows a docs change between them (feature 024, R2).
func resolveAllDocs(fsys fs.FS, model *arch.SourceModel) {
	for i := range model.Elements {
		e := &model.Elements[i]
		if e.Docs != "" {
			e.DocsPath, e.DocsVia, e.DocsCandidates = resolveDocs(fsys, e.Range.File, e.Docs)
		}
	}
}

// resolveDocs resolves one docs path declared in file (relative to the root,
// forward slashes): from the file's directory first, then from the root. It
// stats at most two paths. A path from a file at the root, or found only from
// the root, is returned as written, so 1.1.0 models export unchanged.
func resolveDocs(fsys fs.FS, file, docs string) (string, arch.DocsVia, [2]string) {
	dir := path.Dir(file)
	cands := [2]string{path.Clean(path.Join(dir, docs)), path.Clean(docs)}
	near, inFile := stat(fsys, cands[0])
	far, inRoot := stat(fsys, cands[1])
	switch {
	case inFile && (dir == "." || cands[0] == cands[1]):
		return docs, arch.DocsFile, cands
	case inFile && inRoot && !os.SameFile(near, far):
		// A snapshot has no file identity, so SameFile is false there: two
		// candidates that both exist are "both", as two distinct files on disk.
		return cands[0], arch.DocsBoth, cands
	case inFile:
		return cands[0], arch.DocsFile, cands
	case inRoot:
		return docs, arch.DocsRoot, cands
	}
	return "", arch.DocsMissing, cands
}

// stat reports whether rel names a regular file in fsys. A path that leaves
// the root is not found, whatever is there.
func stat(fsys fs.FS, rel string) (fs.FileInfo, bool) {
	if !fs.ValidPath(rel) {
		return nil, false
	}
	info, err := fs.Stat(fsys, rel)
	if err != nil || info.IsDir() {
		return nil, false
	}
	return info, true
}
