# Research: Direction of Generated Views

Phase 0 of [plan.md](plan.md). Each decision cites the code or the measurement it rests on. The
code references are to `main` at `e360ee9` (d2 0.10.1).

## R1. One attribute, generated views only

**Decision**: `direction` (`"down"` | `"right"`) on the `project` block and on the `deployment`
block. The project value applies to every generated view. The deployment value applies to the view
of its environment and wins. Declared views never take either value.

**Rationale**: The user chose one attribute (spec, Clarifications). `layout` and `outside` already
work at these two levels with the same precedence (ADR-0022). A declared view has its own
`direction` and defaults to `down` (`resolve_views.go:111`). If it took the project value, a project
that sets `"right"` would turn its declared views sideways, without any change in their blocks.

**Alternatives considered**:
- Separate `landscape_direction` and `deployment_direction`: the user rejected them.
- Project value also for declared views without their own `direction`: rejected, see above. It would
  also change existing declared views when a project adds the attribute.

## R2. Where the direction of a generated view is decided

**Decision**: In `derivedViews` (`internal/core/usecases/resolve_views.go`), replace the three fixed
values with `cmp.Or` chains:

| Generated view | Today | With this feature |
|---|---|---|
| `landscape` (line 32) | `arch.DirRight` | `cmp.Or(ir.Project.Direction, arch.DirRight)` |
| `system-<name>`, `container-<name>` (line 43) | `arch.DirDown` | `cmp.Or(ir.Project.Direction, arch.DirDown)` |
| `deployment-<env>` (line 59) | `arch.DirRight` | `cmp.Or(env.Direction, ir.Project.Direction, arch.DirRight)` |

**Rationale**: The same function resolves `layout` (line 64) and `outside` (line 51) in this way.
With both values empty, each chain returns today's constant, so the views and every byte rendered
from them stay the same (FR-005, FR-007).

**Alternatives considered**: Resolve in the D2 emitter. Rejected: the emitter receives a resolved
`viewmodel.View` and must stay a pure projection of it.

## R3. The IR and the export carry the attribute

**Decision**: Add `Direction string` with `json:"direction,omitempty" toon:"direction,omitempty"` to
`arch.Project` (`ir_element.go`) and `arch.Environment` (`ir_deployment.go`), next to `Layout` and
`Outside`. The export schema version stays 1.

**Rationale**: The spec assumed that the export carries no rendering attributes. That is wrong. A
project with `layout = "dagre"` and `outside = "collapsed"` exports
`"project": {"layout": "dagre", "outside": "collapsed", …}` at `schemaVersion` 1 (verified with
2.1.1). `ayida diff --from-export` compares against an export, so FR-013 needs the value in the
export. `omitempty` keeps the export of a project without the attribute byte-identical (FR-007).
`layout`, `outside` and `footer` were added in the same way without a new schema version.

**Spec impact**: FR-014 and one assumption are corrected (spec amendment of 2026-12-01).

**Note**: `specs/013-hcl-compiler-core/contracts/ir.schema.json` is historical. Its `project` object
already lacks `footer`, `layout` and `outside`, and no test validates against it. It stays as it is.

## R4. The language table is the single list of attributes

**Decision**: Add `direction` to the `project` and `deployment` entries of `arch.Language`
(`internal/core/entities/arch/schemas.go`).

**Rationale**: `hclsource/schema.go` builds every block's HCL body schema from `arch.Language`
(`languageAttrs`, line 70). So the same entry makes HCL accept the attribute, makes the
"Unsupported attribute … Supported attributes are" message list it, and makes the MCP `schema` tool
show it with its values and note (FR-012). The decoders read the value from the decoded content:
`decode_project.go` (an `if` like `outside`, line 63) and `decode_deployment.go` (a `case` in the
attribute switch, line 40).

## R5. Validation

**Decision**:
- Compile: `validate_render_attrs.go` checks the project value and each environment value with
  `arch.ValidDirection` and reports `invalid_attribute_value` through `invalidValue`, as it does for
  `layout` and `outside` (FR-008).
- MCP `apply_edit`: add `"direction": ValueString` to `TargetProject` and `TargetEnvironment` in
  `authoring/edit_schema.go`, and `"direction": Directions` to both in `enumAttrs`
  (`authoring/render_attrs.go`). `checkEnum` then refuses any other value before the edit is applied
  (FR-011).

**Rationale**: Both paths exist for `outside` and give the same messages. `authoring.Directions`
already exists (for the view target), and a parity test keeps it equal to `arch.Directions`.

## R6. The `wide_view` hint

**Decision**: In `WideViewHints` / `wideViewHint` (`internal/core/usecases/wide_view.go`), for a
generated view:

1. Find where its direction comes from. A deployment view checks its environment's
   `EnvironmentDecl.Direction`, then `Project.Direction`. Every other generated view checks
   `Project.Direction`.
2. If one of them is set, give no hint, as for a declared view that sets its own direction (FR-009).
3. Otherwise word the advice by view kind (FR-010):
   - landscape: set `direction = "down"` on the project;
   - deployment: set `direction = "down"` on `deployment "<name>"` or on the project. The diagnostic
     gets the environment's address and the deployment block's range, so an editor or an assistant
     can go to the line;
   - system and container views (default `down`): today's advice, `layout = "dagre"` on the project,
     or a declared view of these elements with a direction.

The declared-view branch does not change.

**Rationale**: `down` removes the hint for both views of the motivating example (R9). For system and
container views, `down` is already the default, so `direction` cannot be the advice there. The
project's `layout` still does not suppress the hint (unchanged).

**Alternatives considered**: Always name the project only. Rejected: for a deployment view the
deployment block is the narrower fix, and `outside` taught users that the deployment value wins.

## R7. Semantic diff

**Decision**: Add `d.str("direction", o.Direction, n.Direction)` to the project comparison
(`diff_compare_logical.go`, next to `layout` and `outside`) and to the environment comparison
(`diff_compare_deployment.go`, next to `outside`) (FR-013).

**Rationale**: The comparison reads the IR. With R3, the IR from a commit, from the working tree and
from an export all carry the value. The change is reported as an attribute change on `project` or on
`deployment.<name>` (family `environment`), as for `outside`.

## R8. `ayida fmt`

**Decision**: No change.

**Rationale**: `hclsource/format.go` formats with the generic HCL writer. It keeps attributes in the
order the author wrote them and aligns the `=` signs. It has no list of attributes (FR-015).

## R9. Measurements on the current renderer (d2 0.10.1)

`main` renders with d2 0.10.1 since PR #14. The spec's Context figures come from 2.1.1 (d2 0.7.1).
Measured again on `e360ee9`, through ayida's own d2 render path:

| View (`examples/microservices`) | `right` (today) | `down` |
|---|---|---|
| `landscape` | 5,129 × 584, ratio 8.8, `wide_view` | 1,585 × 2,314, ratio 0.68 |
| `deployment-prod` | 5,222 × 1,249, ratio 4.2, `wide_view` | 2,588 × 2,752, ratio 0.94 |

SC-001 (ratio below 1.5, no `wide_view`) holds with margin on the current renderer.

## R10. Architecture decision record

**Decision**: Write ADR-0026 "Direction of generated views". It records R1 (scope and precedence),
R6 (hint suppression and advice), and the trade-off of `"right"` for system and container views.

**Rationale**: The constitution requires an ADR for a new architectural decision. The decision
extends ADR-0022 (readable defaults), which introduced the project → deployment precedence for
`outside`.

## R11. Documentation

**Decision**: Update:
- `docs/language.md`: the `project` attribute table and its prose (next to `layout` and `outside`),
  the `deployment` attribute table, the `view` section on generated directions (lines 342–350), and
  the `wide_view` row in the diagnostics table (line 749);
- `CHANGELOG.md` `[Unreleased]` → Added;
- `llms.txt` and `docs/mcp-integration.md` only if they list the `project` attributes (to check
  during implementation).

## R12. Out of scope, recorded

- The constitution's Technology Stack still says "`go 1.27.0` in go.mod". PR #14 raised it to 1.27.4.
  This needs a constitution PATCH amendment, separate from this feature.
- The historical `ir.schema.json` contract (R3).
