# Implementation Plan: Semantic Diff and Changelog

**Branch**: `024-semantic-diff` | **Date**: 2026-11-29 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `/specs/024-semantic-diff/spec.md`

## Summary

Stage 4 of the v1 roadmap: compare two compiled architectures by address.

1. **Engine.** A new entity package, `archdiff`, holds the change types and a
   pure `Compare(older, newer *arch.IR)`. It applies the newer side's `moved`
   chains, rewrites the older side, and compares each family with explicit
   field lists. The use case `Diff` loads the two sides, compiles them, adds a
   blast radius per element or relationship change, and counts.
2. **Sides.** A commit side reads the project subtree of a commit in process
   with go-git v5 (new adapter `gitrepo`), as a lazy `fs.FS`. The disk side and
   the commit side load through one `hclsource` loader over `fs.FS`, so
   discovery and `docs` resolution are identical. An export side decodes with
   the existing `DecodeIRJSON`.
3. **Surfaces.** `ayida diff` (text, JSON, TOON), `ayida changelog` (markdown)
   and an MCP `diff` tool (compact TOON by default) present the one result.
4. **Blast radius.** `queryGraph` gets children and incoming indexes, so its
   closure runs in O(V + E) for `query` and for the diff.

One new dependency (go-git, +5.65 MB binary, research R1) needs ADR-0025 and a
constitution patch amendment.

**Amendment (2026-11-30, implementation)**: The engine of item 1 lives in
`internal/core/usecases` (`diff_change.go`, `diff_rename.go`, `diff_detail.go`,
`diff_compare*.go`), not in `internal/core/entities/archdiff`. The entity layer
may import the standard library only, and the Constitution Check below missed
that rule. See research R6.

## Technical Context

**Language/Version**: Go 1.27+ (`go 1.27.0`, toolchain pinned)

**Primary Dependencies**: hcl/v2, cobra, toon-go (existing). New:
`github.com/go-git/go-git/v5` v5.19.3, in `internal/adapters/gitrepo` only.

**Storage**: Read-only. The git object store of the repository that holds the
project. Nothing is written.

**Testing**: `go test`, table-driven with `t.Parallel()`. Entity tests build IRs
with `arch.NewIR`. Scenario goldens under `testdata/diff/`, with repositories
made by go-git in `t.TempDir()` (research R12). Gates: `task test`,
`task lint`, `task audit-constitution`, core coverage above 80%.

**Target Platform**: Single static binary, macOS (arm64) and Linux CI, and the
distroless release image (no `git`).

**Project Type**: CLI and MCP server in one binary.

**Performance Goals**: SC-004, a diff of two commits of the 1,000-element model
in under 5 s. Budget: two compiles (about 345 ms each, measured in
`performance_test.go`), two snapshot reads (5 to 100 ms each, research R1),
and an O(changes × (V + E)) blast radius (research R8).

**Constraints**: Use-case files at most 200 effective lines and functions at
most 60. Entity files at most 200. Adapter files at most 400. MCP handler
functions at most 30, CLI handler functions at most 50. go-git is denied in
every layer except `adapters`. No `os/exec`.

**Scale/Scope**: 5 stories, 26 requirements, 7 success criteria. About 3 new
packages (`archdiff`, `gitrepo`, `gitrepotest`), 6 new use-case files, 2 CLI
commands, 1 MCP tool, 1 ADR, 4 contracts, 8 scenario goldens.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Gate | Status | Notes |
|---|---|---|
| I. Clean Architecture | PASS | The comparison is in entities, the orchestration in use cases. go-git, file reading and HCL stay in adapters. `cmd` and `internal/mcp` call `usecases.Diff` and present its result. |
| II. Interface-First | PASS | Three new ports in `ports.go`: `HistoryReader`, `SnapshotSource`, `ExportReader`. Wiring in `cmd/wiring.go`. |
| III. Thin Handlers | PASS, with care | `runDiffWith` and `runChangelogWith` parse, call `Diff`, and write the bytes of `RenderDiffText` or `RenderChangelog`. `cmd` never imports `archdiff` (the layer rule forbids entities in `cmd`). MCP argument parsing is in `helpers.go`. |
| IV. Entity Validation | PASS | `archdiff.NewChange` guards the change invariants. `ParseRange` validates the range in the use case, as `QueryRequest` validation does today. |
| V. Test-First | COMMITTED | Each task writes its failing test first. Spec scenarios map to `cmd/diff_scenarios_test.go`. |
| VI. Token Efficiency | PASS | MCP defaults to a compact TOON table with counts first. `detail: "full"` gives the complete shape. The tool is new, so no existing output loses information. |
| VII. Simplicity | PASS | No flag beyond the spec. No rename guessing. No caching. One loader for disk and commits instead of two. |
| External dependencies | JUSTIFIED | go-git: see Complexity Tracking and research R1. |
| Single binary, no runtime dependencies | PASS | go-git is pure Go. No `git` program is needed (FR-014). |
| File budgets | PASS | New files per research R13. `query_graph.go` grows by the index and stays under 200. |
| ADRs | 1 | ADR-0025 (research R14). |

## Project Structure

### Documentation (this feature)

```text
specs/024-semantic-diff/
├── plan.md                    # This file
├── research.md                # Phase 0 (R1–R14)
├── data-model.md              # Phase 1
├── quickstart.md              # Phase 1
├── contracts/
│   ├── cli.md                 # C-1..C-7: ayida diff, ayida changelog
│   ├── diff-result.md         # D-1..D-3: JSON and TOON shape
│   ├── mcp.md                 # M-1..M-4: MCP diff tool
│   └── changelog.md           # L-1..L-2: markdown layout
├── checklists/requirements.md
└── tasks.md                   # /speckit-tasks
```

### Source Code (repository root)

```text
internal/core/entities/archdiff/            # new, stdlib + arch only
├── change.go                               # Class, Family, Change, Detail, NewChange
├── rename.go                               # RenameMap: chains, Rewrite
├── compare.go                              # Compare, sort
├── compare_logical.go                      # project, elements, relationships
├── compare_deployment.go                   # environments, groups, instances, claims
├── compare_views.go                        # declared views, steps
└── detail.go                               # value rendering, list details
internal/core/usecases/
├── ports.go                                # HistoryReader, SnapshotSource, ExportReader, Snapshot
├── diff.go (new)                           # DiffRequest, DiffResult, DiffError, ParseRange, Diff
├── diff_sides.go (new)                     # load a commit, the disk, an export; compile
├── diff_blast.go (new)                     # blast radius over the indexed graph
├── diff_compact.go (new)                   # CompactDiff (MCP default shape)
├── diff_text.go (new)                      # RenderDiffText (contracts/cli.md C-3)
├── changelog.go (new)                      # RenderChangelog
├── compile_architecture.go                 # CompileRequest.SkipVersionCheck
└── query_graph.go                          # children and incoming indexes
internal/adapters/gitrepo/                  # new, the only go-git importer
├── reader.go                               # Reader: open repo, resolve rev, project path
├── treefs.go                               # treeFS: fs.FS, ReadDirFS, StatFS over a tree; symlink and gitlink rules
└── gitrepotest/repo.go                     # test helper: NewRepo
internal/adapters/hclsource/
├── discover.go                             # Discover(fsys fs.FS)
├── decode.go                               # Load/LoadOverlay via os.Root.FS(), LoadFS
├── parse.go                                # read through fsys
└── docs_resolve.go                         # resolve over fs.FS
internal/adapters/encoding/export_file.go   # new: ExportFile implements ExportReader
internal/mcp/tools/
├── diff.go (new)                           # DiffTool
├── schemas.go                              # DiffSchema
└── helpers.go                              # diffRequest(args)
cmd/
├── diff_cobra.go, changelog_cobra.go (new) # flags, registration (building group)
├── diff.go (new)                           # runDiffWith, runChangelogWith
├── diff_test.go, changelog_test.go (new)   # end-to-end with gitrepotest repositories
├── wiring.go                               # newDiffDeps, newMCPTools adds diff
├── root_test.go, mcp_tools_test.go         # surface tests
├── diff_scenarios_test.go (new)            # SC-001, SC-002 goldens
└── diff_perf_test.go (new)                 # SC-004
testdata/diff/<scenario>/{old,new,expected.json}   # 5 roadmap scenarios, rebound, 2 formatting cases
tools/archcheck/rules.yaml, .golangci.yml   # deny go-git outside adapters
.specify/memory/constitution.md             # 1.5.2: go-git row, gitrepo/ and archdiff/; drop ui/ and Lipgloss
docs/
├── adr/0025-semantic-diff.md (new)
├── cli-reference.md, mcp-integration.md, roadmap.md
README.md, llms.txt, CHANGELOG.md           # new commands and tool; Unreleased entry
```

**Structure Decision**: The comparison gets its own entity package, because it
is a new domain value with its own invariants, like `viewmodel`. Git access
gets its own adapter, so go-git has exactly one importer. Everything else
extends the existing package at its established place.

## Complexity Tracking

| Violation | Why Needed | Simpler Alternative Rejected Because |
|---|---|---|
| New third-party dependency (go-git, +5.65 MB, +32 modules) | FR-014 and SC-005: read history with no `git` program, in a distroless image, without `os/exec` | `os/exec git` is forbidden and absent in the image. A hand-written object-store reader (packs, deltas, refs, revision syntax) has a larger correctness risk than a maintained library (research R1). |
| `hclsource` loader moves from `os` paths to `fs.FS` | One discovery and one `docs` resolution for the disk and for commits, so an unchanged element never shows a false `docs` change | A second loader for snapshots would duplicate the walk and docs rules. The existing overlay still reads the disk (research R2). |

## Post-Phase-1 Constitution Re-check

| Gate | Status | Notes |
|---|---|---|
| Layer imports | PASS | `archdiff` imports `arch` only. `usecases` imports `archdiff` and `io/fs` (stdlib). `internal/mcp` gets entity types only through `usecases` return values. go-git is denied outside `adapters` by archcheck and depguard. |
| Budgets | PASS | Each new file has one job (research R13). `Diff` delegates side loading and blast radius to helpers, so it stays under 60 lines. |
| Principle VI | PASS | contracts/mcp.md M-2: counts first, one uniform table, blast radius as a count. |
| Determinism | PASS | Sorted slices only, `counts` is a struct, and the text and markdown writers iterate sorted changes. SC-003 test runs ten times per format. |
| Security | PASS | `treeFS` validates names with `fs.ValidPath` and serves only the project subtree. The MCP `from_export` path is confined to the project root with `os.Root`. Nothing is written. |
