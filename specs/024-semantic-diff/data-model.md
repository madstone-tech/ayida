# Data Model: Semantic Diff and Changelog

**Feature**: [spec.md](spec.md) | **Research**: [research.md](research.md)

All types are immutable values. Every slice is sorted before it leaves the
package that builds it, so each encoder produces byte-identical output
(FR-022).

## Comparison: `internal/core/usecases/diff_*.go`

Amended on 2026-11-30: this section first placed the comparison in an entity
package. The entity layer may import the standard library only, so the types
live in the use-case layer. The names are `ChangeClass` (constants
`ClassAdded` to `ClassRebound`), `ChangeFamily`, `ChangeDetail`, `Change` and
`NewChange`. The rename map and `compareIRs` are unexported (research R6).

### Class

A string enumeration. The declaration order is the output order (FR-004,
FR-021, FR-022).

| Value | Meaning |
|---|---|
| `added` | The address exists only on the newer side. |
| `removed` | The address exists only on the older side. |
| `renamed` | An element on the older side matched a newer address through `moved`. |
| `rewired` | A relationship at the same address has a different target. |
| `attribute_changed` | At least one attribute differs at the same address. |
| `rebound` | The claims (bindings) of an instance differ. |

`Classes()` returns the six values in this order. `Class.Order()` returns the
index, for sorting.

### Family

The kind of thing that changed: `project`, `element`, `relationship`,
`environment`, `group`, `instance`, `view`, `step`. Changes with the same class
sort by address, so the family is not a sort key.

### Detail

One changed value.

| Field | Type | Rule |
|---|---|---|
| `Attribute` | string | The HCL attribute name (`technology`, `system`, `target`, `node`, `binding`, `tags`, `ignore_warnings`, `attributes.<key>`, `step`). |
| `Old` | string | The rendered old value. Empty when the attribute was not set. |
| `New` | string | The rendered new value. Empty when the attribute is no longer set. |
| `Added` | []string | List attributes only: the values on the newer side only. Sorted. |
| `Removed` | []string | List attributes only: the values on the older side only. Sorted. |

Rendering: strings in double quotes (Go `%q`), addresses and booleans bare,
`arch.Value` in its JSON form, claims as `<kind> <selector>`. A detail never
has both `Old`/`New` and `Added`/`Removed`.

### Change

| Field | Type | Rule |
|---|---|---|
| `Class` | Class | Required. |
| `Family` | Family | Required. |
| `Kind` | string | The element kind (`container`, …) for the `element` family, otherwise empty. For `renamed`, the newer kind. |
| `Address` | arch.Address | The newer address. For `removed`, the older address. |
| `OldAddress` | arch.Address | `renamed` only: the older address. |
| `Details` | []Detail | Sorted by `Attribute`. Empty for `added`, `removed` and `renamed`. Exactly one `target` detail for `rewired`. One `binding` detail for `rebound`, with `Added`/`Removed` claims. |
| `BlastRadius` | []arch.Address | Sorted, without duplicates. Empty for families other than `element` and `relationship`. Filled by the use case, not by `Compare`. |

Validation: `NewChange` refuses a `renamed` change without `OldAddress`, a
`rewired` change without a `target` detail, and a `rebound` change outside the
`instance` family. `Compare` only builds valid changes, so the constructor
guards the invariants for tests and future callers.

### RenameMap

Built from the newer IR's `Moves` by `NewRenameMap(moves []arch.Move)`.

| Method | Result |
|---|---|
| `Resolve(a arch.Address) (arch.Address, bool)` | The final address of `a` along the chain, and whether `a` was renamed. |
| `Rewrite(a arch.Address) arch.Address` | Rewrites an element address, or the source segment of a relationship or step address. Leaves other addresses unchanged. |

Chains resolve to their last address. The walk keeps a visited set and stops
on a cycle.

### Compare

`Compare(older, newer *arch.IR) []Change`

1. Build the `RenameMap` from `newer.Moves`.
2. Rewrite every address and reference of `older` through the map.
3. Compare each family by address (research R7).
4. Sort by `Class.Order()`, then by `Address`, then by `OldAddress`.

`Compare` is pure. It never reads `Range`, `Name` or `LocalName`.

## Use-case layer: `internal/core/usecases`

### Side

One input of a comparison.

| Field | Type | Rule |
|---|---|---|
| `Kind` | string | `commit`, `worktree` or `export`. |
| `Name` | string | What the user gave: `main`, `HEAD~1`, the export path. `worktree` for the files on disk. |
| `Commit` | string | `commit` only: the full commit hash. |
| `Path` | string | `commit` only: the project path in the repository, `.` at the root. |

### DiffRequest

| Field | Type | Rule |
|---|---|---|
| `Root` | string | The project root on disk (`-p`). |
| `Range` | string | The revision argument as typed: empty, `<rev>`, `<a>..<b>`, `<a>..`, `..<b>`. |
| `FromExport` | string | An export path. Refused together with a non-empty `Range`. |
| `ConfineExport` | bool | Set by the MCP tool: `FromExport` must resolve inside `Root`. |
| `BuildVersion` | string | For the disk side's version check. |

`ParseRange(s string) (older, newer string, err error)` turns `Range` into two
side names, with `""` for the disk. It refuses `...` and an argument with more
than one `..`.

### DiffResult

| Field | JSON / TOON key | Rule |
|---|---|---|
| `From` | `from` | The older Side. |
| `To` | `to` | The newer Side. |
| `Counts` | `counts` | One integer per class, keyed by class value. All six keys are always present. |
| `Changes` | `changes` | Sorted changes, with blast radius. |
| `Error` | `error` | In-band failure (`DiffError`). When set, the other fields are empty. |

`DiffResult.ShapeDiagnostics(full bool)` fills `Error.Diagnostics` from
`Error.Diags`, with the existing `shapedOrNil` helper, as `QueryResult` does
(`validate_filter.go:138`). The CLI JSON and TOON output calls it with
`full = true`. The MCP tool calls it with the value of its `ranges` argument.

### DiffError

| Field | JSON / TOON key | Rule |
|---|---|---|
| `Side` | `side` | `from` or `to`. Empty for an argument error. |
| `Input` | `input` | The revision or export path that failed. |
| `Reason` | `reason` | One of `bad_range`, `no_repository`, `unknown_revision`, `missing_object`, `no_source`, `does_not_compile`, `bad_export`, `export_outside_root`. |
| `Message` | `message` | A sentence that names the input and the reason (FR-017). |
| `Diags` | (not encoded) | `does_not_compile` only: the side's first five error diagnostics, sorted with `SortedForOutput`. The limit is a count only. Each diagnostic keeps its full range. |
| `Diagnostics` | `diagnostics` | `[]DiagnosticView`, filled by `ShapeDiagnostics`. Omitted when empty. |

### Ports (added to `ports.go`)

| Port | Method | Adapter |
|---|---|---|
| `HistoryReader` | `Snapshot(ctx, root, rev string) (Snapshot, error)` | `internal/adapters/gitrepo` |
| `SnapshotSource` | `LoadFS(ctx, fsys fs.FS) (*arch.SourceModel, arch.Diagnostics, error)` | `internal/adapters/hclsource` |
| `ExportReader` | `ReadExport(ctx, root, path string, confine bool) (*arch.IR, error)` | `internal/adapters/encoding` |

`Snapshot` holds `Commit string`, `Path string` and `FS fs.FS`. Errors from
`HistoryReader` are typed (`ErrNoRepository`, `ErrUnknownRevision`,
`ErrMissingObject`), so the use case maps them to `DiffError.Reason` without
reading message text.

The name avoids "revision": `RevisionMemory` and `base_revision` already mean
the MCP edit revision.

### DiffDeps

| Field | Type |
|---|---|
| `Source` | `ArchitectureSource` (disk) |
| `Snapshots` | `SnapshotSource` |
| `History` | `HistoryReader` |
| `Exports` | `ExportReader` |

### Functions

| Function | Rule |
|---|---|
| `Diff(ctx, deps DiffDeps, req DiffRequest) (*DiffResult, error)` | Loads both sides, compiles each, calls `archdiff.Compare`, adds blast radii, counts. The `error` return is for programming faults only. Input failures are `DiffResult.Error`. |
| `RenderDiffText(res *DiffResult) []byte` | Text per [contracts/cli.md](contracts/cli.md) C-3. Pure. The CLI writes the bytes and never imports `archdiff`. |
| `RenderChangelog(res *DiffResult) []byte` | Markdown per [contracts/changelog.md](contracts/changelog.md). Pure. |
| `CompactDiff(res *DiffResult) CompactDiffResult` | The MCP default shape per [contracts/mcp.md](contracts/mcp.md). Pure. |

### Changes to existing types

| Type | Change |
|---|---|
| `CompileRequest` | `SkipVersionCheck bool`. Only `Diff` sets it, for commit sides. |
| `queryGraph` | Built with children and incoming indexes. `closure` runs in O(V + E). Same results for `query`. |

## Adapter layer

| Package | New or changed |
|---|---|
| `internal/adapters/gitrepo` (new) | `Reader` implements `HistoryReader`. `treeFS` implements `fs.FS`, `fs.ReadDirFS`, `fs.StatFS` over one git tree. It follows a symbolic link only when the target stays inside the subtree (at most 40 hops) and skips submodule entries (research R3). |
| `internal/adapters/gitrepo/gitrepotest` (new) | `NewRepo(t, commits ...map[string]string) (dir string, hashes []string)`. Test helper only. |
| `internal/adapters/hclsource` | `Discover(fsys fs.FS)`, `LoadFS`, `resolveAllDocs` over `fs.FS`. `Load` and `LoadOverlay` use `os.Root.FS()`. |
| `internal/adapters/encoding` | `ExportFile` implements `ExportReader` with `DecodeIRJSON`. |

## State and lifecycle

The diff keeps no state. Each call opens the repository, reads two snapshots,
compiles, compares, and returns. Nothing is written.
