# Research: Semantic Diff and Changelog

**Feature**: [spec.md](spec.md) | **Plan**: [plan.md](plan.md) | **Date**: 2026-11-29

Each entry gives the decision, the reason, and the alternatives that were
rejected. Measurements were taken on 2026-11-29 on the development machine
(macOS, arm64) against this repository.

## R1. Read git history in process with go-git v5

**Decision**: Add `github.com/go-git/go-git/v5` at v5.19.3, the latest stable
release. Confine it to one new adapter package, `internal/adapters/gitrepo`.

**Rationale**:

- FR-014 and SC-005 forbid an external `git` program. The release image is
  `gcr.io/distroless/static-debian12:nonroot` (`Dockerfile.release:13`), which
  has no `git`. The constitution also forbids `os/exec` in every layer.
- A probe (`/tmp/gogitprobe`, not committed) opened this repository with
  `PlainOpenWithOptions{DetectDotGit: true, EnableDotGitCommonDir: true}`,
  resolved `HEAD`, `HEAD^`, `main~1`, `origin/main`, a short hash and the tag
  `v1.6.0` (in `../loko`) with `ResolveRevision`. It then read every
  `*.ayida.hcl` blob under a project subdirectory in 5 to 100 ms.
- Cost, measured by building the binary with and without a go-git call:
  45,420,018 bytes before and 51,072,466 bytes after (+5.65 MB, +12%). The
  dependency graph gains 32 modules.
- go-git v6 is at `v6.0.0-beta.1`. A beta is not a release dependency.

**Alternatives considered**:

- **Run `git` through `os/exec`**: forbidden by the constitution, and it fails
  in the container image.
- **A hand-written reader of the git object store**: it needs loose objects,
  pack files with delta chains, pack indexes, packed refs, linked worktrees and
  the revision syntax (`~`, `^`, tags, remote branches). The surface is large,
  and a defect corrupts the "older side" without a visible error. Rejected for
  correctness risk.
- **Only `--from-export`**: user stories 1 and 2 need repository history.

## R2. One source loader over `fs.FS` for the disk and for a commit

**Decision**: Change `hclsource` so that discovery, parsing and `docs` path
resolution read through an `fs.FS`:

- `Discover(fsys fs.FS)` walks with `fs.WalkDir`. It keeps the skip rules
  (`.git`, `dist`, `vendor`, `node_modules`, dot directories) and the
  `*.ayida.hcl` name rule.
- `Load(ctx, root)` and `LoadOverlay` open `os.OpenRoot(root)` and use
  `root.FS()`, so the disk path keeps its confinement.
- A new `LoadFS(ctx, fsys)` loads a commit snapshot.
- `resolveAllDocs` stats candidates with `fs.Stat`. `os.SameFile` still
  compares the two candidates, which works for `os.Root` file information and
  returns false for a snapshot (a snapshot has no hard links or symbolic links
  to compare).

**Rationale**: The IR stores the resolved docs path (`build_ir.go:61`,
`Docs: cmp.Or(d.DocsPath, d.Docs)`). If the disk side and a commit side
resolve `docs` with different code, an unchanged element can show a false
`docs` change. One loader removes that risk and keeps one discovery rule.
`SourceFile.Abs` stays filled for disk loads, because the editor and the
formatter write through it (`format.go:75`, `edit_plan.go:82`).

**Alternatives considered**:

- **Check out the commit into a temporary directory**: it writes to disk,
  needs cleanup, and is slower for large trees.
- **Put the snapshot files in the existing overlay**: `LoadOverlay` still runs
  `Discover(root)` on disk first (`decode.go:39-67`). Unchanged disk files
  would leak into the commit side, and `docs` would resolve against the disk.

## R3. A commit snapshot is a lazy `fs.FS` over the project subtree

**Decision**: `gitrepo` implements a read-only `fs.FS` (with `fs.ReadDirFS`
and `fs.StatFS`) over the git tree of the project directory in the commit.
The adapter lists tree entries when the walk asks for a directory and reads a
blob only when the loader opens the file. It returns `fs.ErrNotExist` for
paths outside the subtree, and it validates every name with `fs.ValidPath`.

**Rationale**: A project subtree can hold large files (images, `dist/`) that
the loader never opens. Reading only `*.ayida.hcl` blobs and the `docs`
candidates keeps memory proportional to the source.

Entries that are not regular files follow fixed rules, so a commit reads the
same bytes as the disk:

- **Symbolic link** (mode `120000`): the adapter follows it when the target,
  resolved against the link's directory, stays inside the project subtree, up
  to 40 hops. A target outside the subtree, a missing target or a loop gives
  `fs.ErrNotExist`. On disk, `os.Root` refuses a link that escapes the root in
  the same way, so both sides see the same file set.
- **Submodule** (gitlink, mode `160000`): skipped. It has no blob, and
  submodules are out of scope (spec assumption).

**Alternatives considered**: Read every blob into a map at once. It is
simpler, but it reads binary assets that the diff does not need.

## R4. Map the project directory to a path in the repository

**Decision**: `gitrepo` finds the repository from the project root with
`DetectDotGit` and `EnableDotGitCommonDir` (linked worktrees). It computes the
project path relative to the worktree root after `filepath.EvalSymlinks` on
both paths (macOS `/tmp` is `/private/tmp`). The snapshot is the tree at that
path in the commit. A bare repository, or a project outside the worktree,
fails with a message.

**Rationale**: FR-015. The probe returned `rel=examples/microservices` for
`-p examples/microservices` and `rel=.` at the repository root.

## R5. Revision arguments

**Decision**:

| Argument | Older side | Newer side |
|---|---|---|
| (none) | `HEAD` | files on disk |
| `<rev>` | `<rev>` | files on disk |
| `<a>..<b>` | `<a>` | `<b>` |
| `<a>..` | `<a>` | `HEAD` |
| `..<b>` | `HEAD` | `<b>` |
| `--from-export <file>` | the export | files on disk |

`<a>...<b>` (three dots) is refused with a message, because a merge-base
comparison is out of scope. `--from-export` together with a revision argument
is refused (FR-016). A revision resolves with go-git's `ResolveRevision`, so
branch names, tags, remote branches, full or short hashes and `~`/`^`
suffixes all work.

**Rationale**: `<a>..` and `..<b>` follow `git diff` notation, so users do not
need to learn a second rule. The no-argument and one-argument forms are FR-012.

## R6. Where the comparison lives

**Decision**: A new entity package, `internal/core/entities/archdiff`
(stdlib and `arch` only), holds the change types and the pure comparison
`Compare(older, newer *arch.IR) []Change`. The use case
`usecases.Diff` loads the two sides, calls `Compare`, adds each blast radius,
and returns the result. The CLI, the changelog and the MCP tool present it.

**Rationale**: The comparison is a pure function of two immutable values,
like `viewmodel.PlanCommit`, which already lives in the entity layer. Entity
tests build IRs with `arch.NewIR` and need no ports. FR-026 needs one engine
behind three surfaces.

**Alternatives considered**: Put the comparison in `usecases`. It would mix the
compare rules with side loading, and the use-case file budget (200 lines) would
force several files that each hold part of both jobs.

**Amendment (2026-11-30, implementation)**: The comparison moved to
`internal/core/usecases` (`diff_change.go`, `diff_rename.go`, `diff_detail.go`,
`diff_compare*.go`). The `core/entities` layer rule and the constitution allow
the standard library only, so an entity package cannot import `arch`. No other
entity package imports `arch`, and `viewmodel` does not. Every file stays under
the 200-line budget. The types are `usecases.Change`, `ChangeClass`,
`ChangeFamily` and `ChangeDetail`. ADR-0025 records the decision.

## R7. Matching rules

**Decision**:

1. Build the rename map from the newer side's `IR.Moves`. Resolve each chain
   (`a → b`, `b → c` gives `a → c`) with a visited set. A cycle cannot pass
   `ValidateMoved` (`moved_from_declared`), but the walk stops on one anyway.
2. Rewrite the older side through the map before comparing: element addresses,
   the source segment of relationship addresses (`container.api.uses.orders`
   becomes `container.payments_api.uses.orders`), and every reference
   (`Parent`, relationship `Source` and `Target`, instance `Of`, view
   `Include` and `Exclude`, step `From`, `To`, `Via` and `Relationship`).
3. Compare entity families by address: project, elements, relationships,
   environments, placement groups, instances, declared views, steps.
4. Never compare `Range`, `Name` or `LocalName`. The address already holds the
   name, and positions are not changes (FR-007).
5. Compare explicit field lists per family, not reflection. Each field reports
   the HCL attribute name that the author writes: a container's `Parent` is
   `system`, a component's `Parent` is `container` (FR-008), an instance's
   `PlacedIn` is `node`, `IR.Ignores` is the project's `ignore_warnings`.
6. List attributes (`tags`, view `include`/`exclude`) report the values added
   and removed. Instance `attributes` compare by key, with values rendered by
   the existing `arch.Value` JSON form.
7. A relationship with a different `Target` at the same address is `rewired`.
   Its other attribute changes are a separate `attribute_changed` change.
8. Different `Claims` on an instance are `rebound`. Claims compare without
   their `Range`.
9. A renamed element gives one `renamed` change, plus one
   `attribute_changed` change at the new address when its attributes also
   differ.
10. A removed element's relationships are reported as removed, each at its own
    address (spec edge case).

**Rationale**: Explicit field lists make each reported attribute name a
decision that a test pins. Reflection would report Go field names and would
silently start to compare a new field such as a future `Range`-like value.

## R8. Blast radius with an indexed reverse closure

**Decision**: Reuse the containment rule of `queryGraph` (`query_graph.go`),
and replace its linear `direct` scan with an index built once per IR: the
children of each element and the incoming relationships of each element.
`closure` then runs in O(V + E). `query dependents --transitive` and the diff
use the same code. The roots are: an element change uses the element, a
relationship change uses its source. Other families have an empty blast
radius (FR-009). A `removed` change uses the older IR, every other change the
newer IR (FR-010).

**Rationale**: Today `direct` scans every relationship for each visited node
(`query_graph.go:46-61`). For a diff that changes many elements, the
per-change closure becomes O(changes × V × E). The worst case on the
1,000-element model (every element changed) would not meet SC-004. One indexed
graph serves both commands, so there is still one containment rule.

**Alternatives considered**: Memoize closures per root. It still pays the
linear scan per node, and it adds a cache to keep correct.

## R9. Compiling a historical side

**Decision**: Each commit side compiles without the `ayida_version` check.
(An export side is already compiled, so no check applies.) `CompileRequest`
gains `SkipVersionCheck bool`, and only `usecases.Diff` sets it, for commit
sides. The disk side keeps the check, as
`validate` does. A side with error diagnostics fails the diff with the side
name, the reason, and its first five error diagnostics. The result keeps the
full diagnostics and shapes them per surface, as `query` does: CLI JSON and
TOON carry full ranges (constitution principle VI), the MCP tool gives the
compact form unless the call sets `ranges: "full"`, and the CLI text output
prints one line per diagnostic (`file:line: severity code: summary`). A commit
side has no source snippets, because the diagnostics renderer reads files from
the disk.

**Rationale**: `ValidateProjectVersion` (`validate_structure.go:168`) turns a
constraint that the running binary does not satisfy into an error. A commit
written for ayida 2.x would block every 3.x diff against it, although its
source still parses. An empty build version is not a skip: it fails as an
invalid constraint.

## R10. `--from-export`

**Decision**: A new port, `ExportReader`, reads and decodes an export file. The
`encoding` adapter implements it with the existing `DecodeIRJSON`
(`json.go:47`), which already refuses an unknown `schemaVersion` with the
version in the message (FR-017). The CLI reads any path. The MCP tool resolves
`from_export` against the project root and refuses a path that leaves it (an
`os.Root` open).

The export wire format does not carry `IR.Moves` (`irWire`, `json.go:59-72`).
The diff does not need it: the export is always the older side, and only the
newer side's moves apply (spec assumption).

## R11. Output shapes

**Decision**:

- **Text** (CLI default): one line per change, a one-character class marker,
  the address, and the details. ASCII markers so that CI logs show them: `+`
  added, `-` removed, `=` renamed, `>` rewired, `~` attribute changed, `@`
  rebound. A blast radius follows on an indented `!` line. A header names both
  sides, and a footer gives the counts. See
  [contracts/cli.md](contracts/cli.md). The pure function
  `usecases.RenderDiffText(res *DiffResult) []byte` builds it, next to
  `RenderChangelog`. The CLI only writes the bytes, because the `cmd` layer may
  not import `internal/core/entities/**` and so cannot switch on
  `archdiff.Class` values.
- **JSON and TOON** (`--format`): the full `DiffResult`, with details and blast
  radius addresses. See [contracts/diff-result.md](contracts/diff-result.md).
- **MCP** (TOON default): counts first, then one compact row per change with a
  one-line summary and the blast radius count. `detail: "full"` returns the
  CLI JSON shape. See [contracts/mcp.md](contracts/mcp.md).
- **Changelog**: markdown, one section per class, in class order. See
  [contracts/changelog.md](contracts/changelog.md).

**Rationale**: Principle VI. The compact MCP row keeps a large diff small: a
blast radius can list hundreds of addresses for each change. The tool is new,
so the compact default removes no existing information.

## R12. Test fixtures without a `git` program

**Decision**: A test helper package, `internal/adapters/gitrepo/gitrepotest`,
creates a repository in `t.TempDir()` with go-git and commits a sequence of
file trees. The scenario tests in `cmd/diff_scenarios_test.go` build one
repository per scenario from `testdata/diff/<scenario>/{old,new}/` and compare
`ayida diff --format json` with `testdata/diff/<scenario>/expected.json`
(`-update` rewrites it, as in the other golden tests).

**Rationale**: CI and the container image have no guarantee of a `git`
program, and depguard keeps go-git out of `cmd`. A helper in the adapter layer
can import go-git, and `cmd` tests may import adapters.

## R13. Layer rules and budgets

**Decision**:

- Add `github.com/go-git/go-git/v5` to `forbiddenExternalImports` of every
  layer except `adapters` in `tools/archcheck/rules.yaml`, and to the shared
  `&deny-parser-renderer` list in `.golangci.yml`.
- New use-case files stay under 200 effective lines each: `diff.go`
  (request, result, orchestration), `diff_sides.go` (side loading),
  `diff_blast.go` (blast radius), `diff_compact.go` (MCP compact shape),
  `changelog.go` (markdown).
- `archdiff` splits by family: `change.go`, `rename.go`, `compare.go`,
  `compare_logical.go`, `compare_deployment.go`, `compare_views.go`,
  `detail.go`.
- The CLI handlers `runDiffWith` and `runChangelogWith` stay under 50 lines.
  They write the bytes of `usecases.RenderDiffText` and `RenderChangelog`
  (`diff_text.go`, `changelog.go`), so `cmd` needs no `archdiff` import. The
  MCP `diff.Call` stays under 30 lines with argument parsing in `helpers.go`.
- `internal/adapters/gitrepo/leak_main_test.go` runs `leakcheck.Main`, so a
  goroutine that go-git starts and leaves running fails the tests (constitution
  quality gate). Whether go-git starts goroutines while it reads packs is not
  verified; the test costs nothing if it does not.

## R14. ADR and constitution

**Decision**: ADR-0025, "Semantic diff: in-process git and snapshot sources",
records R1, R2 and R9. The constitution gets a patch amendment (1.5.1 to
1.5.2): go-git joins the External Dependencies table, and two stale entries go.
The `ui/` line and the Lipgloss stack entry describe the package that the
rename commit `e1c87e7` deleted.

**Rationale**: The constitution requires an ADR for a new architectural
decision and lists each external dependency with its port and adapter.
