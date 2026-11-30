---

description: "Task list for 024: semantic diff, changelog and the MCP diff tool"
---

# Tasks: Semantic Diff and Changelog

**Input**: Design documents from `/specs/024-semantic-diff/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/ (4), quickstart.md. All present.

**Tests**: Included. Constitution principle V (test-first) applies. A test task says "expect RED". The implementation tasks after it make it green.

**Organization**: One phase per user story, in spec priority order. Phase 2 builds the engine that every story presents, so it is larger than usual.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependency on an unfinished task)
- **[Story]**: The spec user story (US1 to US5)
- Paths are repository-relative

## Path Conventions

Single Go module at the repository root. Layers: `internal/core/entities/*` (stdlib only), `internal/core/usecases/*`, `internal/adapters/*`, `internal/mcp/tools/*`, `cmd/*`. Golden regeneration: `go test ./cmd/ -run Diff -update`.

Budgets (constitution): use-case and entity files at most 200 effective lines, use-case functions at most 60, adapter files at most 400, CLI handler functions at most 50, MCP handler functions at most 30.

## Shared files across stories

Do these edits in story order so they do not conflict:

| File | Stories |
|---|---|
| `cmd/diff.go`, `cmd/diff_cobra.go` | US1 (range, `--format`), US2 (disk side), US3 (`--from-export`) |
| `cmd/wiring.go` | US1 (`newDiffDeps`), US3 (`Exports`), US5 (`newMCPTools`) |
| `cmd/root_test.go` | US1 (`diff`), US4 (`changelog`) |
| `docs/cli-reference.md` | US1, US2, US3, US4 |
| `internal/core/usecases/diff_sides.go` | US1 (commit side), US2 (disk side), US3 (export side) |

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Start from a green baseline, add the dependency, and fence it in.

- [X] T001 Record the baseline on branch `024-semantic-diff`: run `go test ./...`, `golangci-lint run ./...` and `task audit-constitution`, and confirm `git status` is clean
- [X] T002 Run `go list -m -versions github.com/go-git/go-git/v5` and confirm that v5.19.3 is still the latest stable v5 release; if a newer v5 patch exists, use it and record it in research R1. Do not change `go.mod` here: `go mod tidy` removes a module that nothing imports, so the `go get` runs in T014 with the first import
- [X] T003 [P] Deny `github.com/go-git/go-git/v5/**` in `forbiddenExternalImports` of the `core/entities`, `core/usecases`, `mcp`, `api` and `cmd` layers in `tools/archcheck/rules.yaml`, with a `desc` that names `internal/adapters/gitrepo` as the only importer (research R13)
- [X] T004 [P] Add `github.com/go-git/go-git/v5` to the shared `&deny-parser-renderer` deny list in `.golangci.yml`, with the same `desc` as T003
- [X] T005 [P] Amend `.specify/memory/constitution.md` to 1.5.2: add a go-git row to "External Dependencies" (port `HistoryReader`, adapter `adapters/gitrepo/`), add `gitrepo/` under adapters and `archdiff/` under entities in "File Organization", remove the `ui/  # Lipgloss styles` line and the "TUI/styling: Lipgloss" stack entry (both deleted in `e1c87e7`), and update the Sync Impact Report header and the version line (research R14)

**Checkpoint**: `task audit-constitution` and `golangci-lint run ./...` still pass. The go-git version is confirmed. T014 adds it to `go.mod` with its first import.

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: The comparison engine, the source loader over `fs.FS`, git access and the blast radius. Every story presents the result of this phase.

**⚠️ CRITICAL**: No user story work can begin until this phase is complete.

### Source loader over `fs.FS` (research R2)

- [X] T006 Write tests in `internal/adapters/hclsource/load_fs_test.go` (expect RED): `LoadFS` over an `fstest.MapFS` with two `*.ayida.hcl` files and a `docs/api.md` returns the same `SourceModel` (files, elements, resolved `DocsPath`) as `Load` on the same files written to `t.TempDir()`; skip rules hold (`.git`, `dist`, `vendor`, `node_modules`, dot directories); an empty file system gives the `no_source_found` error diagnostic
- [X] T007 Change `Discover` in `internal/adapters/hclsource/discover.go` to `Discover(fsys fs.FS)` with `fs.WalkDir`, keeping the skip rules and `isSourceName`. `SourceFile.Abs` stays filled by the disk callers only
- [X] T008 Change `internal/adapters/hclsource/parse.go` to read files through `fs.ReadFile(fsys, rel)` when the overlay misses
- [X] T009 Change `resolveAllDocs` and `resolveDocs` in `internal/adapters/hclsource/docs_resolve.go` to stat through `fs.Stat(fsys, …)`; keep `os.SameFile(near, far)` for the "both" case
- [X] T010 In `internal/adapters/hclsource/decode.go`, make `Load` and `LoadOverlay` open `os.OpenRoot(root)` and pass `root.FS()`, fill `SourceFile.Abs` from the root, and add `LoadFS(ctx context.Context, fsys fs.FS) (*arch.SourceModel, arch.Diagnostics, error)`. Run `go test ./internal/adapters/hclsource/ ./cmd/` and confirm T006 and every existing golden pass unchanged

### Ports and compile option

- [X] T011 Add to `internal/core/usecases/ports.go`: `Snapshot{Commit, Path string; FS fs.FS}`, `HistoryReader{Snapshot(ctx, root, rev string) (Snapshot, error)}`, `SnapshotSource{LoadFS(ctx, fsys fs.FS) (*arch.SourceModel, arch.Diagnostics, error)}`, `ExportReader{ReadExport(ctx, root, path string, confine bool) (*arch.IR, error)}`, and the sentinel errors `ErrNoRepository`, `ErrUnknownRevision`, `ErrMissingObject`, `ErrExportOutsideRoot` (data-model "Ports")
- [X] T012 Write a test in `internal/core/usecases/compile_architecture_test.go` (expect RED): with `SkipVersionCheck: true`, a model with `ayida_version = "~> 9.0"` compiles without `version_unsatisfied`; without it, the error stays
- [X] T013 Add `SkipVersionCheck bool` to `CompileRequest` in `internal/core/usecases/compile_architecture.go` and skip `ValidateProjectVersion` when it is set (research R9)

### Git access (research R1, R3, R4)

- [X] T014 [P] Create the test helper `internal/adapters/gitrepo/gitrepotest/repo.go`: `NewRepo(t testing.TB, commits ...map[string]string) (dir string, hashes []string)` initialises a repository in `t.TempDir()` with go-git and commits each file map in order (research R12). This is the first go-git import: run `go get github.com/go-git/go-git/v5@v5.19.3` (or the version from T002) and `go mod tidy` in this task
- [X] T015 [P] Write tests in `internal/adapters/gitrepo/reader_test.go` (expect RED), using `gitrepotest`: `Snapshot` resolves `HEAD`, `HEAD~1`, a branch, a tag and a short hash; a project subdirectory gives `Path` relative to the worktree root, also through a symbolic link to the directory; an unknown revision wraps `ErrUnknownRevision`; a directory outside any repository wraps `ErrNoRepository`; reading a file outside the subtree gives `fs.ErrNotExist`; after deleting the loose object file of one `*.ayida.hcl` blob under `.git/objects/`, reading that file wraps `ErrMissingObject` (spec edge case "shallow clone"). Add `internal/adapters/gitrepo/leak_main_test.go` with `func TestMain(m *testing.M) { leakcheck.Main(m) }` (constitution quality gate, research R13)
- [X] T016 [P] Write tests in `internal/adapters/gitrepo/treefs_test.go` (expect RED): `fstest.TestFS` passes on a snapshot with nested directories; `fs.ValidPath` rejects `../x` and absolute names; a symbolic link to a file inside the subtree reads the target's bytes; a symbolic link that leaves the subtree, a missing target and a link loop each give `fs.ErrNotExist`; a submodule (gitlink) entry is not listed (research R3)
- [X] T017 Implement `treeFS` in `internal/adapters/gitrepo/treefs.go`: `fs.FS`, `fs.ReadDirFS` and `fs.StatFS` over one `*object.Tree`, listing entries on demand and reading a blob only on `Open`. Follow a symbolic link (mode `120000`) only when its target stays inside the subtree, "up to 40 hops", and skip gitlinks (mode `160000`) (research R3)
- [X] T018 Implement `Reader` in `internal/adapters/gitrepo/reader.go`: `PlainOpenWithOptions{DetectDotGit: true, EnableDotGitCommonDir: true}`, the project path from `filepath.EvalSymlinks` on the worktree root and the root, `ResolveRevision`, the commit tree, `Tree(path)` for a subdirectory, and the typed errors of T011 (go-git's object-not-found error while reading a tree or blob maps to `ErrMissingObject`). Confirm T015 and T016 pass

### Comparison engine: `internal/core/entities/archdiff` (research R6, R7)

> Amended on 2026-11-30: T019 to T030 were built in `internal/core/entities/archdiff`, then moved to `internal/core/usecases/diff_change.go`, `diff_rename.go`, `diff_detail.go` and `diff_compare*.go` (with their tests), because the entity layer may import the standard library only (research R6 amendment).

- [X] T019 [P] Write tests in `internal/core/entities/archdiff/change_test.go` (expect RED): `Classes()` returns `added, removed, renamed, rewired, attribute_changed, rebound` in that order; `NewChange` refuses "a `renamed` change without `OldAddress`, a `rewired` change without a `target` detail, and a `rebound` change outside the `instance` family"
- [X] T020 [P] Write tests in `internal/core/entities/archdiff/rename_test.go` (expect RED): a chain `a → b`, `b → c` resolves `a` to `c`; a cycle stops; `Rewrite` changes `container.api`, the source segment of `container.api.uses.orders`, and the element segment of a step address, and leaves `deployment.prod.instance.api` alone
- [X] T021 [P] Write tests in `internal/core/entities/archdiff/compare_logical_test.go` (expect RED), building IRs with `arch.NewIR`: identical IRs give no change; different `Range` only gives no change; added and removed elements; a rename through `moved` gives one `renamed` change and no change for its relationships; a rename without `moved` gives `added` plus `removed`; a rename that changes the kind (`container.api` to `component.api` through `moved`) gives one `renamed` change with `Kind` `component`, `OldAddress` `container.api`, and no change for its relationships (spec edge case); a renamed element with a new `technology` gives `renamed` plus `attribute_changed` at the new address; a new `Target` gives `rewired` with one `target` detail, and a new `description` on the same relationship gives a separate `attribute_changed`; a container with a new parent gives `attribute_changed` on `system`, a component on `container` (FR-008); `tags` give `Added`/`Removed`; a removed element's relationships are each `removed`; a new `ignore_warnings` list on the project
- [X] T022 [P] Write tests in `internal/core/entities/archdiff/compare_deployment_test.go` (expect RED): environment attribute changes; group added and removed; an instance with new claims gives one `rebound` change with a `binding` detail ("claims as `<kind> <selector>`"); a new `Of` gives `attribute_changed` on `of`; a new `PlacedIn` gives `attribute_changed` on `node`; instance attributes compare by key as `attributes.<key>`; a renamed element referenced by `Of` gives no instance change
- [X] T023 [P] Write tests in `internal/core/entities/archdiff/compare_views_test.go` (expect RED): declared view added and removed; `include`/`exclude` list details; a step added, removed and changed at its own address; a renamed element in a view include gives no view change
- [X] T024 Implement `internal/core/entities/archdiff/change.go`: `Class`, `Classes()`, `Class.Order()`, `Family` (`project`, `element`, `relationship`, `environment`, `group`, `instance`, `view`, `step`), `Detail`, `Change` with `json` and `toon` tags per contracts/diff-result.md D-1 (omit empty optional keys), and `NewChange`
- [X] T025 Implement `internal/core/entities/archdiff/rename.go`: `NewRenameMap(moves []arch.Move)`, `Resolve`, `Rewrite`, with a visited set
- [X] T026 Implement `internal/core/entities/archdiff/detail.go`: scalar and list details, and value rendering: "strings in double quotes (Go `%q`), addresses and booleans bare, `arch.Value` in its JSON form, claims as `<kind> <selector>`. A detail never has both `Old`/`New` and `Added`/`Removed`." Details sort by `Attribute`
- [X] T027 Implement `internal/core/entities/archdiff/compare_logical.go`: rewrite the older IR through the rename map, then compare the project, elements and relationships with explicit field lists. Never read `Range`, `Name` or `LocalName`
- [X] T028 Implement `internal/core/entities/archdiff/compare_deployment.go`: environments, groups, instances and claims (claims compare without `Range`)
- [X] T029 Implement `internal/core/entities/archdiff/compare_views.go`: declared views and steps
- [X] T030 Implement `Compare(older, newer *arch.IR) []Change` in `internal/core/entities/archdiff/compare.go`: build the rename map from `newer.Moves`, call the three family comparisons, and sort by `Class.Order()`, then `Address`, then `OldAddress`. Confirm T019 to T023 pass and `go test -cover ./internal/core/entities/archdiff/` is above 80%

### Blast radius (research R8)

- [X] T031 Write tests in `internal/core/usecases/query_graph_test.go` (expect RED): on a 300-element IR the indexed closure returns the same sets as the current `queryGraph.closure` for every element, in both directions; a cycle terminates. Keep `query_test.go` unchanged as the regression gate
- [X] T032 Add the children and incoming indexes to `newQueryGraph` in `internal/core/usecases/query_graph.go`, and rewrite `direct` to use them, so `closure` runs in O(V + E). Confirm T031 and `query_test.go` pass
- [X] T033 Write tests in `internal/core/usecases/diff_blast_test.go` (expect RED): an element change uses the element as root; a relationship change uses its source; a `removed` change uses the older IR and every other change the newer IR (FR-010); other families get an empty radius; the radius is sorted and has no duplicates
- [X] T034 Implement `addBlastRadius(older, newer *arch.IR, changes []archdiff.Change)` in `internal/core/usecases/diff_blast.go` with one `queryGraph` per side

### Diff use case

- [X] T035 Write tests in `internal/core/usecases/diff_test.go` (expect RED), with concrete port doubles: `ParseRange` for the six rows of research R5 and refusals of `a...b` and `a..b..c`; two commit sides compile through `SnapshotSource` with `SkipVersionCheck`; an older side that does not compile gives `DiffError{Reason: "does_not_compile"}` whose `Diags` holds at most five error diagnostics with their full ranges, `ShapeDiagnostics(false)` gives the compact `DiagnosticView` form and `ShapeDiagnostics(true)` the full form (constitution principle VI); `ErrUnknownRevision`, `ErrNoRepository` and `ErrMissingObject` map to `unknown_revision`, `no_repository` and `missing_object`; a snapshot with no source gives `no_source`; `Counts` always holds all six classes
- [X] T036 Implement `internal/core/usecases/diff.go`: `Side` (`kind`, `name`, `commit`, `path`), `DiffCounts` (a struct with six fields, keys per D-2 rule 2), `DiffError` (reasons `bad_range`, `no_repository`, `unknown_revision`, `missing_object`, `no_source`, `does_not_compile`, `bad_export`, `export_outside_root`), `DiffRequest`, `DiffResult`, `DiffDeps`, `ParseRange`, and `Diff` (load sides, `archdiff.Compare`, `addBlastRadius`, count). `Diff` stays at most 60 lines
- [X] T037 Implement the commit side in `internal/core/usecases/diff_sides.go`: `HistoryReader.Snapshot`, then `CompileArchitecture` through a small `ArchitectureSource` wrapper over `SnapshotSource.LoadFS`, then `BuildIR`. Confirm T035 passes

**Checkpoint**: `go test ./internal/...` passes. The engine compares two commits from a use-case test. No command exists yet.

---

## Phase 3: User Story 1 - Review the architecture change in a pull request (Priority: P1) 🎯 MVP

**Goal**: `ayida diff <a>..<b>` prints the classified changes with blast radius, as text, JSON or TOON.

**Independent Test**: In a repository with two commits of a fixture project, run `ayida diff <first>..<second>`. Each scenario fixture gives the expected change classes, and a commit that only reformats the source gives an empty diff.

### Tests for User Story 1

- [X] T038 [P] [US1] Create the scenario fixtures under `testdata/diff/`, each with `old/` and `new/` trees of `*.ayida.hcl` files: `rename-moved`, `rename-no-moved`, `rewire`, `attribute`, `parent-move`, `rebound`, `format-only` (reformatting, reordered declarations, edited comments) and `file-move` (a declaration moved to another file)
- [X] T039 [US1] Write `cmd/diff_scenarios_test.go` (expect RED): for each fixture, build a repository with `gitrepotest.NewRepo(old, new)`, run `runDiffWith` on `<first>..<second>` with `--format json`, and compare with `testdata/diff/<fixture>/expected.json` (`-update` writes it). Assert by hand, before the first `-update`, that `format-only` and `file-move` have empty `changes` (SC-002) and that each roadmap scenario has exactly its expected change (SC-001, spec scenarios 1.1 to 1.6). For each fixture, also run the text format and assert that every changed address and every blast radius address of the JSON appears in the text, with the matching dependent count (SC-007)
- [X] T040 [P] [US1] Write `internal/core/usecases/diff_text_test.go` (expect RED): `RenderDiffText` on a fixed `DiffResult` matches contracts/cli.md C-3 byte for byte: header with short hashes, markers `+ - = > ~ @`, `(unset)`, list details `+v, -v`, the `!` blast line with `dependent`/`dependents`, the footer, and `No architecture changes.` for an empty diff
- [X] T041 [P] [US1] Write `cmd/diff_determinism_test.go` (expect RED): ten runs of `ayida diff --format text|json|toon` on the `attribute` fixture give identical bytes (SC-003)
- [X] T042 [P] [US1] Update `cmd/root_test.go` (expect RED): `TestCommandSurface` wants `diff`; `TestRemovedCommandsStayRemoved` drops its `"diff"` entry

### Implementation for User Story 1

- [X] T043 [US1] Add `newDiffDeps(root string) usecases.DiffDeps` to `cmd/wiring.go` with `hclsource.New()` as `Source` and `Snapshots`, and `gitrepo.NewReader()` as `History`
- [X] T044 [US1] Create `cmd/diff_cobra.go`: `diff [<range>]` in the `building` group, `--format text|json|toon` (default `text`), `SilenceUsage` and `SilenceErrors`, exit with the code from `runDiffWith` (contracts/cli.md C-1, C-2)
- [X] T045 [US1] Create `cmd/diff.go`: `DiffOptions` and `runDiffWith(ctx, opts) (int, error)`: call `usecases.Diff`; on `DiffResult.Error` in text format, write `Error: <message>` and one line per diagnostic (`<file>:<line>: <severity> <code>: <summary>`) to standard error; on `DiffResult.Error` in `json`/`toon`, call `ShapeDiagnostics(true)` and write the encoded result to standard output (contracts/cli.md C-5); return `1` in both cases; on success, encode the full result with `encoding.NewEncoder()` followed by a newline for `json`/`toon`, else write the bytes of `usecases.RenderDiffText`. `cmd/diff.go` imports no `internal/core/entities/**` package. At most 50 effective lines
- [X] T046 [US1] Implement `RenderDiffText(res *DiffResult) []byte` in `internal/core/usecases/diff_text.go` per contracts/cli.md C-3. Confirm T039 to T042 pass, then run `-update` once and review every `expected.json` against spec scenarios 1.1 to 1.7
- [X] T047 [US1] Add the `## ayida diff` section to `docs/cli-reference.md` (synopsis, range table, `--format`, exit codes, a text example) and add `diff` to the command list at the top

**Checkpoint**: US1 is usable on its own: `ayida diff a..b` works in any repository.

---

## Phase 4: User Story 2 - Check uncommitted edits before a commit (Priority: P1)

**Goal**: `ayida diff` and `ayida diff <rev>` compare a commit with the files on disk.

**Independent Test**: Commit a fixture project, edit one attribute on disk, run `ayida diff HEAD`, and check that the result has that one change.

### Tests for User Story 2

- [X] T048 [P] [US2] Write `cmd/diff_worktree_test.go` (expect RED): after one commit and one edit on disk, `ayida diff` and `ayida diff HEAD` each give one `attribute_changed` change and name the newer side `worktree`; an uncommitted new `*.ayida.hcl` file shows its elements as `added`; with the project in `arch/` of the repository, `-p <repo>/arch` reads `arch/` from the commit (FR-015); `HEAD..` compares `HEAD` with `HEAD`, which is empty

### Implementation for User Story 2

- [X] T049 [US2] Add the disk side to `internal/core/usecases/diff_sides.go`: an empty side name compiles `req.Root` through `deps.Source` with the version check on, as `validate` does (research R9). Confirm T048 passes
- [X] T050 [US2] Document the one-argument and no-argument forms and `-p` behaviour in `docs/cli-reference.md` under `## ayida diff`

**Checkpoint**: US1 and US2 both work. This is the P1 release scope.

---

## Phase 5: User Story 3 - Compare against an exported architecture (Priority: P2)

**Goal**: `ayida diff --from-export <file>` compares an export with the files on disk, without repository history.

**Independent Test**: Export a fixture project, change the source, run the diff with `--from-export`, and check that the result equals the diff between the two revisions.

### Tests for User Story 3

- [X] T051 [P] [US3] Write `internal/adapters/encoding/export_file_test.go` (expect RED): `ReadExport` decodes an export written by `EncodeIRJSON`; an export with `schemaVersion: 2` fails with the version in the message; with `confine: true`, `../outside.json` and an absolute path outside the root wrap `ErrExportOutsideRoot`
- [X] T052 [P] [US3] Write `cmd/diff_export_test.go` (expect RED): in a directory that is not a repository, `ayida diff --from-export base.json` after one edit gives the same `changes` as `ayida diff HEAD` in a repository with the same files (US3 scenario 1); `--from-export base.json HEAD` exits `1` with the message of contracts/cli.md C-5; a revision argument outside a repository suggests `--from-export`

### Implementation for User Story 3

- [X] T053 [US3] Implement `ExportFile` in `internal/adapters/encoding/export_file.go`: read the path (through `os.OpenRoot(root)` when `confine` is set) and decode with `DecodeIRJSON`
- [X] T054 [US3] Add the export side to `internal/core/usecases/diff_sides.go` (`bad_export`, `export_outside_root`) and refuse a non-empty `Range` with `FromExport` in `internal/core/usecases/diff.go`; add `Exports: encoding.ExportFile{}` in `cmd/wiring.go`
- [X] T055 [US3] Add `--from-export <file>` to `cmd/diff_cobra.go` and pass it through `cmd/diff.go`. Confirm T051 and T052 pass
- [X] T056 [US3] Document `--from-export` in `docs/cli-reference.md` under `## ayida diff`

**Checkpoint**: The diff works without git history.

---

## Phase 6: User Story 4 - Publish a changelog of the architecture (Priority: P2)

**Goal**: `ayida changelog` prints the diff as markdown.

**Independent Test**: Run `ayida changelog` and `ayida diff --format json` on the same two revisions. The changelog lists exactly the changes in the JSON, and two runs give identical bytes.

### Tests for User Story 4

- [X] T057 [P] [US4] Write `internal/core/usecases/changelog_test.go` (expect RED): `RenderChangelog` on a fixed `DiffResult` matches contracts/changelog.md L-1 byte for byte; section order and names follow L-2 rule 3; an empty diff gives the title, a blank line and `No architecture changes.`; the output ends with exactly one newline
- [X] T058 [P] [US4] Write `cmd/changelog_test.go` (expect RED): on the `attribute` and `rename-moved` fixtures, every address in `ayida diff --format json` appears in the changelog and no other change appears (SC-006); `TestCommandSurface` in `cmd/root_test.go` wants `changelog`

### Implementation for User Story 4

- [X] T059 [US4] Implement `RenderChangelog(res *DiffResult) []byte` in `internal/core/usecases/changelog.go`, reading only `res.Changes`, `res.Counts`, `res.From` and `res.To`
- [X] T060 [US4] Create `cmd/changelog_cobra.go` (`changelog [<range>]`, `--from-export`, `building` group) and `runChangelogWith` in `cmd/diff.go`, sharing the error path with `runDiffWith`. Confirm T057 and T058 pass
- [X] T061 [US4] Add the `## ayida changelog` section to `docs/cli-reference.md` and add `changelog` to the command list

**Checkpoint**: All CLI surfaces are complete.

---

## Phase 7: User Story 5 - An assistant asks what changed (Priority: P3)

**Goal**: An MCP `diff` tool with compact TOON by default.

**Independent Test**: Call the `diff` tool after an `apply_edit` on a fixture project. The result has the edit's changes in TOON by default and in JSON when the call sets `format`.

### Tests for User Story 5

- [X] T062 [P] [US5] Write `internal/core/usecases/diff_compact_test.go` (expect RED): `CompactDiff` gives `from`/`to` strings with short hashes, `counts` first, and one row per change with `class`, `address`, `old`, `summary` (the text detail form) and `blast` (a count), per contracts/mcp.md M-2
- [X] T063 [P] [US5] Write `internal/mcp/tools/diff_test.go` (expect RED): no arguments compares `HEAD` with the files on disk; `from` alone and `from` with `to`; `from_export` with `from` is refused; `from_export: "../x.json"` gives the in-band `export_outside_root` error; `detail: "full"` and `format: "json"` give the D-1 shape; an unknown revision is an in-band `error`, not a JSON-RPC error; an older revision that does not compile returns `error.diagnostics` in the compact form by default and with full ranges when the call sets `ranges: "full"`, and `ranges: "bogus"` is refused (contracts/mcp.md M-1, M-3)
- [X] T064 [P] [US5] Update `cmd/mcp_tools_test.go` (expect RED): `TestMCPToolSet` wants `diff`

### Implementation for User Story 5

- [X] T065 [US5] Implement `CompactDiff(res *DiffResult) CompactDiffResult` in `internal/core/usecases/diff_compact.go`, with `json` and `toon` tags so toon-go writes one uniform `changes` table
- [X] T066 [US5] Add `DiffSchema` (`from`, `to`, `from_export`, `detail` enum `compact|full` default `compact`, the shared `rangesProp`, and the shared `formatProp`) to `internal/mcp/tools/schemas.go`, and `diffRequest(args)` to `internal/mcp/tools/helpers.go` (contracts/mcp.md M-1)
- [X] T067 [US5] Create `DiffTool` in `internal/mcp/tools/diff.go`: `Name() "diff"`, the description of contracts/mcp.md M-4, `Call` at most 30 effective lines (parse, `usecases.Diff` with `ConfineExport: true`, `res.ShapeDiagnostics(fullRanges(args))`, `CompactDiff` unless `detail: "full"`, `encodeResult`)
- [X] T068 [US5] Register `tools.NewDiffTool(newDiffDeps(root), enc)` in `newMCPTools` in `cmd/wiring.go`. Confirm T062 to T064 pass
- [X] T069 [US5] Update `docs/mcp-integration.md`: "nine tools", add `diff` to the read tools list, and add a `## diff` section with the argument table and a compact example

**Checkpoint**: All five stories work.

---

## Phase 8: Polish & Cross-Cutting Concerns

- [X] T070 [P] Write `cmd/diff_perf_test.go` with `TestPerformanceDiff`: generate the 1,000-element model with the `tools/genfixture` shape, commit it, change every tenth element and commit again, and log the diff time under a 5 s budget (SC-004; not enforced when `CI=true`, as in `cmd/build_perf_test.go`). A second case changes every element (research R8)
- [X] T071 [P] Write `docs/adr/0025-semantic-diff.md`: in-process git with go-git (R1, size and module cost), one loader over `fs.FS` (R2), and the version-check skip for historical sides (R9)
- [X] T072 [P] Update `README.md`: add `ayida diff` and `ayida changelog` to the command table and the example block, say "nine tools" and add `diff` to the MCP tool list, and mark "Semantic diff" shipped in the roadmap table
- [X] T073 [P] Update `llms.txt`: add `diff` and `changelog` to the CLI reference line, and correct the MCP line to the nine tools
- [X] T074 [P] Update `docs/roadmap.md`: move "Semantic diff" from Planned to the Shipped table with feature 024
- [X] T075 [P] Add the diff and changelog entries to `## [Unreleased]` in `CHANGELOG.md` (Added: `ayida diff`, `ayida changelog`, MCP `diff`; Changed: `query dependents --transitive` is faster on large models, with the same results)
- [X] T076 Run the quickstart sections 2, 3 and 5 by hand (`specs/024-semantic-diff/quickstart.md`) and record any difference from the contracts as a fix task
- [X] T077 Build the container image and run `docker run --rm -v "$WORK/m:/workspace" ayida:dev diff HEAD~1..HEAD` (SC-005)
- [X] T078 Run the final gates once: `gofmt -l .`, `go vet ./...`, `go test ./...`, `golangci-lint run ./...`, `task audit-constitution`, and `go test -cover ./internal/core/...` above 80%

---

## Dependencies & Execution Order

### Phase dependencies

- **Setup (Phase 1)**: no dependencies. T003, T004 and T005 run in parallel after T002.
- **Foundational (Phase 2)**: depends on Phase 1. Blocks every story.
  - Loader: T006 → T007, T008, T009 → T010.
  - Ports and compile option: T011, then T012 → T013.
  - Git: T014, T015, T016 in parallel (after T011) → T017 → T018.
  - Engine: T019 to T023 in parallel → T024 → T025, T026 → T027, T028, T029 → T030.
  - Blast radius: T031 → T032 → T033 → T034 (needs T030).
  - Use case: T035 → T036 → T037 (needs T010, T013, T018, T030, T034).
- **US1 (Phase 3)**: depends on Phase 2.
- **US2 (Phase 4)**: depends on US1 (shares `cmd/diff.go` and `diff_sides.go`).
- **US3 (Phase 5)**: depends on US1. Independent of US2.
- **US4 (Phase 6)**: depends on US1. Independent of US2 and US3.
- **US5 (Phase 7)**: depends on Phase 2 and on T043 (`newDiffDeps`). Independent of US2 to US4.
- **Polish (Phase 8)**: after the stories in scope.

### Story completion order

```mermaid
graph LR
  S[Setup] --> F[Foundational]
  F --> US1
  US1 --> US2
  US1 --> US3
  US1 --> US4
  F --> US5
  US1 -. newDiffDeps .-> US5
  US2 --> P[Polish]
  US3 --> P
  US4 --> P
  US5 --> P
```

### Within each story

Tests first (expect RED), then the use case, then the command or tool, then the docs.

### Accepted decisions from the analysis

- US2 depends on US1 through `cmd/diff.go` and `diff_sides.go`. Both stories are P1 and ship together, so US2 is not released alone.
- T070 does not enforce the 5 s budget when `CI=true`, as `cmd/build_perf_test.go` does not. SC-004 is defined for a developer laptop, and shared CI machines give unstable times.

---

## Parallel Examples

### Phase 2 engine tests

```text
T019 archdiff/change_test.go
T020 archdiff/rename_test.go
T021 archdiff/compare_logical_test.go
T022 archdiff/compare_deployment_test.go
T023 archdiff/compare_views_test.go
```

### Phase 2 git and loader (different packages)

```text
T006 → T010   internal/adapters/hclsource
T014 → T018   internal/adapters/gitrepo
```

### User Story 1 tests

```text
T038 testdata/diff fixtures
T040 internal/core/usecases/diff_text_test.go
T041 cmd/diff_determinism_test.go
T042 cmd/root_test.go
```

### After US1: three stories in parallel

```text
US3 (T051–T056)  encoding/export_file.go, --from-export
US4 (T057–T061)  usecases/changelog.go, cmd/changelog_cobra.go
US5 (T062–T069)  usecases/diff_compact.go, mcp/tools/diff.go
```

US3 and US4 both edit `docs/cli-reference.md` and `cmd/diff.go`. Merge those two files in story order.

---

## Implementation Strategy

### MVP (P1)

1. Phase 1 and Phase 2.
2. US1: `ayida diff a..b`. Stop and run the scenario goldens (SC-001, SC-002, SC-003).
3. US2: the disk side. P1 scope is complete: pull-request review and pre-commit checks.

### Incremental delivery

4. US3 (`--from-export`) and US4 (`changelog`), in either order.
5. US5 (MCP `diff`).
6. Phase 8: performance, ADR, docs, image check, final gates.

### Requirement coverage

| Requirement | Tasks |
|---|---|
| FR-001 to FR-008 | T019–T030, T039 |
| FR-009 to FR-011 | T031–T034 |
| FR-012, FR-013, FR-015 | T015, T018, T035, T048, T049 |
| FR-014, SC-005 | T014–T018, T077 |
| FR-016, FR-017 | T035, T051–T055 |
| FR-018 to FR-020, FR-022 | T040, T041, T045, T046 |
| FR-021 | T057–T060 |
| FR-023 | T044, T045, T052 |
| FR-024, FR-025 | T062–T068 |
| FR-026, SC-006 | T058, T059, T065 |
| SC-001, SC-002 | T038, T039 |
| SC-003 | T041 |
| SC-004 | T032, T070 |
| SC-007 | T039 (text assertions per fixture), T040 |
