# Data Model: Direction of Generated Views

Phase 1 of [plan.md](plan.md). The feature adds one optional field at each of two levels, and one
resolution rule. No new entity, port or adapter.

## Values

`arch.Directions` = `["down", "right"]` (exists, `arch/render_attrs.go`). `authoring.Directions`
mirrors it (exists; a parity test keeps them equal). The empty string means "not set".

## Source model (`internal/core/entities/arch`)

| Type | New fields | Next to | Set by |
|---|---|---|---|
| `ProjectDecl` (`source_model.go`) | `Direction string`, `DirectionRange SourceRange` | `Layout`, `Outside` | `hclsource/decode_project.go` |
| `EnvironmentDecl` (`source_model_deployment.go`) | `Direction string`, `DirectionRange SourceRange` | `Outside` | `hclsource/decode_deployment.go` |

The ranges point at the attribute's value, as `LayoutRange` and `OutsideRange` do. Diagnostics use
them.

## IR (`internal/core/entities/arch`)

| Type | New field | JSON / TOON tag |
|---|---|---|
| `Project` (`ir_element.go`) | `Direction string` | `direction,omitempty` |
| `Environment` (`ir_deployment.go`) | `Direction string` | `direction,omitempty` |

`build_ir.go` and `build_ir_deployment.go` copy the authored value, as they copy `Outside`. The IR
stores the authored value, not the resolved one. `""` stays `""`, so the export of a project without
the attribute does not change (FR-007, FR-014).

## Language table (`arch.Language`, `schemas.go`)

| Block | New `LanguageAttr` |
|---|---|
| `project` | `{Name: "direction", Type: AttrString, Values: Directions, Note: <generated views and their defaults>}` |
| `deployment` | `{Name: "direction", Type: AttrString, Values: Directions, Note: <this environment's view; wins over the project value>}` |

The exact note texts are in [contracts/language.md](contracts/language.md) (L-4).

## Edit schema (`internal/core/entities/authoring`)

| Map | Target | Added |
|---|---|---|
| `legalAttrs` (`edit_schema.go`) | `TargetProject`, `TargetEnvironment` | `"direction": ValueString` |
| `enumAttrs` (`render_attrs.go`) | `TargetProject`, `TargetEnvironment` | `"direction": Directions` |

## Resolution rule (`viewmodel.View.Direction`)

`derivedViews` in `usecases/resolve_views.go` sets the direction of each generated view:

| View | Direction |
|---|---|
| `landscape` | project → `right` |
| `system-<name>` | project → `down` |
| `container-<name>` | project → `down` |
| `deployment-<env>` | environment → project → `right` |
| declared view (unchanged) | its own `direction` → `down` |

"A → B" means the first value that is set. Views with steps keep their own rules: the D2 sequence
layout ignores the direction, and the `wide_view` hint skips them (unchanged).

## Validation rules

| Rule | Where | Diagnostic |
|---|---|---|
| A set value is `down` or `right` | `usecases/validate_render_attrs.go`, project and each environment | `invalid_attribute_value` error (existing code), at `DirectionRange`, naming the attribute and both values |
| An MCP edit sets only `down` or `right` | `authoring.checkEnum` | `apply_edit` refusal, as for `outside` |

No new diagnostic code. `arch.AllCodes` does not change.

## State

None. The compiler is stateless. `ayida serve` picks up a change on its next rebuild, like any
other source change.
