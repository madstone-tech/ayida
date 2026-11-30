# ADR-0025: Semantic diff: in-process git and snapshot sources

**Status:** Accepted
**Date:** 2026-11-30
**Feature:** [024-semantic-diff](../../specs/024-semantic-diff/spec.md)
**Contract:** [contracts/cli.md](../../specs/024-semantic-diff/contracts/cli.md)
**Research:** [research.md](../../specs/024-semantic-diff/research.md) (R1, R2, R9)
**Related:** [ADR-0012](0012-hcl-source-of-truth.md) (HCL is the source)

## Context

`ayida diff` and `ayida changelog` compile two revisions of the architecture and compare them by
address. Most revisions come from git history, so ayida must read commits. Three constraints
apply:

- The release image is `gcr.io/distroless/static-debian12:nonroot`. It has no `git` program.
- The constitution forbids `os/exec` in every layer.
- The IR stores the resolved `docs` path. If the disk side and a commit side resolve `docs` with
  different code, an unchanged element can show a false `docs` change.

A fourth problem comes from the `ayida_version` constraint. A commit written for ayida 2.x has a
constraint that ayida 3.x does not satisfy. The version check turns that into an error, so every
3.x diff against the commit would fail, although its source still parses.

## Decision

1. **R1 Read git history in process with go-git.** ayida uses `github.com/go-git/go-git/v5` at
   v5.19.3, the latest stable release. The `HistoryReader` port has one adapter,
   `internal/adapters/gitrepo`, and a layer rule keeps go-git out of every other package. The
   adapter finds the repository from the project directory, with linked worktrees. It resolves
   revisions with go-git (hashes, branches, tags, remote branches, `~` and `^`). It reads each
   commit at the project path, relative to the repository root.

   The dependency has a cost. The binary grows from 45,420,018 to 51,072,466 bytes (+5.65 MB,
   +12%), and the dependency graph gains 32 modules.

   We rejected these alternatives:
   - **Run `git` through `os/exec`.** The constitution forbids it, and it fails in the container
     image.
   - **go-git v6.** It is at `v6.0.0-beta.1`. A beta is not a release dependency.
   - **A hand-written reader of the git object store.** It needs loose objects, pack files with
     delta chains, pack indexes, packed refs, linked worktrees and the revision syntax. A defect
     corrupts the older side without a visible error. We rejected it for correctness risk.

2. **R2 One source loader over `fs.FS`.** `hclsource` discovers, parses and resolves `docs`
   paths through an `fs.FS`. `Load` and `LoadOverlay` open the project with `os.OpenRoot` and
   read `root.FS()`, so the disk side keeps its confinement. `LoadFS` loads a commit snapshot
   through the same code. Thus the disk side and a commit side cannot resolve `docs` differently,
   and one discovery rule applies to both.

   We rejected these alternatives:
   - **Check out the commit into a temporary directory.** It writes to disk, needs cleanup, and is
     slower for large trees.
   - **Put the snapshot files in the existing overlay.** `LoadOverlay` discovers the disk files
     first. Unchanged disk files would leak into the commit side, and `docs` would resolve against
     the disk.

3. **R9 No version check for a commit side.** `CompileRequest` has `SkipVersionCheck`. Only the
   diff use case sets it, and only for commit sides. The disk side keeps the check, as `validate`
   does. An export side is already compiled, so no check applies. An empty build version is not a
   way to skip the check, because it fails as an invalid constraint.

4. **The comparison lives in the use-case layer.** An entity package may import the standard
   library only, and the comparison reads the IR. Thus the comparison lives in
   `internal/core/usecases`, and no constitution change is needed.

## Consequences

**Positive:**
- `ayida diff` and `ayida changelog` work without a `git` program, in CI and in the container
  image.
- The disk side and a commit side load through one code path, so a change in the loader applies
  to both.
- An old commit stays comparable after its `ayida_version` constraint stops matching the binary.

**Negative:**
- The binary is 5.65 MB larger, and the build has 32 more modules to keep up to date.
- A commit side has no source snippets in its diagnostics, because the diagnostics renderer reads
  files from the disk.
- The diff does not report that an old commit needs a different ayida version.

**Mitigations:**
- The layer rule in `tools/archcheck/rules.yaml` and `depguard` keeps go-git inside
  `internal/adapters/gitrepo`, so a later change of the git library touches one package.
- A commit side reports each diagnostic with its file and line.
- The files on disk keep the version check, so `validate` and `diff` agree on the current source.
