# Implementation Plan: Direction of Generated Views

**Branch**: `025-generated-view-direction` | **Date**: 2026-12-01 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/025-generated-view-direction/spec.md` (issue #12)

## Summary

A project cannot fix the shape of its generated landscape and deployment diagrams today: they are
always laid out `right`, and no setting or declared view replaces them without loss (spec, Context).
This feature adds one optional `direction` attribute (`"down"` | `"right"`) on the `project` block
(every generated view) and on the `deployment` block (that environment's view, which wins). It
follows the path that `layout` and `outside` already take: the language table, the HCL decoder, the
source model, the IR and export, one `cmp.Or` chain per generated view in `resolve_views.go`,
`invalid_attribute_value` validation, the MCP edit schema, and the semantic diff. The `wide_view`
hint stops for views whose direction the author set, and names `direction = "down"` as the fix for
generated landscape and deployment views. Without the attribute, every output stays byte-identical.

## Technical Context

**Language/Version**: Go 1.27.4 (`go.mod`)

**Primary Dependencies**: hcl/v2 and go-cty (decoding, `adapters/hclsource`), d2 0.10.1 (rendering,
`adapters/d2`, unchanged). No new dependency.

**Storage**: N/A. The compiler is stateless. Source is `*.ayida.hcl`.

**Testing**: `go test` (unit tests per layer, golden files in `cmd/` and `internal/adapters/*`
without `-update`), `go test -race`, `golangci-lint`, `tools/archcheck` (both rule sets).

**Target Platform**: CLI binary (macOS, Linux, Windows), container image, MCP over stdio.

**Project Type**: Compiler and CLI with an MCP server.

**Performance Goals**: No measurable change. One `cmp.Or` per generated view, and one lookup per wide
view in the hint.

**Constraints**:
- Byte-identical output for every project that does not set the attribute: diagrams, pages,
  markdown, export, diagnostics (FR-007).
- Clean Architecture layer rules and file and function budgets (constitution).

**Scale/Scope**: 16 Go code files and 18 test files (one new: `build_ir_test.go`) across
`entities/arch`, `entities/authoring`, `usecases`, `adapters/hclsource`, `cmd` and `mcp/tools`,
plus `docs/language.md`, `docs/mcp-integration.md`, ADR-0026 and the changelog. No new package,
port, command, MCP tool or diagnostic code.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-checked after Phase 1 design.*

| Principle / rule | Check | Result |
|---|---|---|
| I. Clean Architecture | Changes in `entities` (stdlib only), `usecases` and `adapters/hclsource`. No new import across layers. | PASS |
| II. Interface-First | No new external dependency or port. | PASS |
| III. Thin Handlers | No CLI or MCP handler changes. The MCP `schema` and `apply_edit` tools read the entity tables. | PASS |
| IV. Entity Validation | The rules live in entities: the value sets (`arch.Directions`, `authoring.enumAttrs`) and the checks (`arch.ValidDirection`, `authoring.checkEnum`). The use case `validate_render_attrs.go` only turns a failed check into a diagnostic with its range and address, as it does for `layout` and `outside`. | PASS |
| V. Test-First | Each layer's tests are written first and fail first (Implementation order, below). | PASS (plan) |
| VI. Token Efficiency | The export and MCP output gain one optional field only when it is set. The `wide_view` hint drops advice that is wrong for generated landscape and deployment views (contract H-4). That text carries no information about the model, so the "previous shape on request" clause does not apply. ADR-0026 and the changelog record the change. | PASS |
| VII. Simplicity & YAGNI | `cmp.Or` chains, no new abstraction, no flag. | PASS |
| File budgets | `wide_view.go` grows by about 20 effective lines, which keeps it well inside 200 per file and 60 per function (the advice moves into a small helper). Every other file grows by a few lines. | PASS (checked by archcheck at implementation) |
| ADR for a new decision | ADR-0026 (research R10). | PASS (planned) |

**Post-design re-check (after Phase 1)**: unchanged, all PASS. The design added no layer crossing
and no new file outside the existing packages. Research R3 corrected one spec requirement (FR-014,
export), which keeps the existing export pattern and needs no constitution change.

## Project Structure

### Documentation (this feature)

```text
specs/025-generated-view-direction/
├── spec.md              # /speckit-specify (amended 2026-12-01, FR-014)
├── plan.md              # This file
├── research.md          # Phase 0
├── data-model.md        # Phase 1
├── quickstart.md        # Phase 1
├── contracts/
│   ├── language.md      # L-1..L-6: syntax, scope, defaults, schema notes, invalid value, fmt
│   ├── diagnostics.md   # H-1..H-4: wide_view suppression and advice (amends 018 R-2)
│   └── interfaces.md    # M-1, M-2, D-1, E-1: apply_edit, schema, diff, export
├── checklists/requirements.md
└── tasks.md             # /speckit-tasks (not created here)
```

### Source Code (repository root)

```text
internal/core/entities/arch/
├── schemas.go                    # Language: direction on project and deployment (L-4)
├── source_model.go               # ProjectDecl.Direction, DirectionRange
├── source_model_deployment.go    # EnvironmentDecl.Direction, DirectionRange
├── ir_element.go                 # Project.Direction (json/toon omitempty)
├── ir_deployment.go              # Environment.Direction (json/toon omitempty)
└── schemas_test.go               # enum table rows; pinned project attribute list
internal/core/entities/authoring/
├── edit_schema.go                # legalAttrs: direction on project and environment
└── render_attrs.go               # enumAttrs: direction on project and environment
internal/core/usecases/
├── build_ir.go                   # copy Project.Direction
├── build_ir_deployment.go        # copy Environment.Direction
├── resolve_views.go              # cmp.Or chains for generated views (research R2)
├── validate_render_attrs.go      # invalid_attribute_value for project and environment
├── wide_view.go                  # suppression and advice (H-1, H-2)
├── build_ir_test.go              # new: project Direction copy
├── diff_compare_logical.go       # project direction change
└── diff_compare_deployment.go    # environment direction change
internal/adapters/hclsource/
├── decode_project.go             # read direction with its range
└── decode_deployment.go          # case "direction"
docs/
├── language.md                   # project and deployment tables, view section, wide_view row
├── mcp-integration.md            # apply_edit table: direction on project and environment
└── adr/0026-generated-view-direction.md
CHANGELOG.md                      # [Unreleased] Added, Changed (wide_view advice)
```

**Structure Decision**: The existing single-module layout. Every change sits in a package that
already handles `layout` and `outside`. Tests sit next to the code (`*_test.go`), and the
end-to-end checks use the existing `cmd/` tests and golden files.

## Implementation order (test-first)

1. **Entities.** `schemas_test.go` (enum rows, pinned attribute list) and `authoring` tests
   (`direction` legal and enum-checked on `project` and `environment`) fail. Then add the fields,
   the language entries and the edit-schema entries.
2. **Decoding.** `hclsource` decode tests: `direction` on `project` and `deployment` is read with
   its range. An unknown attribute message lists `direction`. Then decode.
3. **IR, resolution, validation.** `usecases` tests:
   - `resolve_views`: defaults unchanged; the project value reaches all four generated kinds; the
     deployment value wins for its view only; declared and step views unchanged;
   - `validate_render_attrs`: `"up"` on project and deployment gives `invalid_attribute_value` at
     the right range and address;
   - `build_ir`: the value is copied, `""` stays `""`.
   Then implement.
4. **Hint.** `wide_view` tests for H-1 and H-2: suppression per source, landscape advice,
   deployment advice with address and range, system and container advice unchanged, declared views
   unchanged. Then implement.
5. **Diff and export.** `diff_compare_*` tests for D-1 (project and environment, add, change,
   remove). An export test for E-1 (field present when set, absent when not). Then implement.
6. **End to end.** `cmd/` tests: build `microservices` with `direction = "down"` and assert no
   `wide_view` and `direction: down` in both `.d2` files (Q-1). Every existing golden test passes
   unchanged (Q-3).
7. **Docs.** `docs/language.md`, ADR-0026, `CHANGELOG.md`. Run quickstart Q-1 to Q-7.

## Complexity Tracking

No constitution violation needs a justification.
