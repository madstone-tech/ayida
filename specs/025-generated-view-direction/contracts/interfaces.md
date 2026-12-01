# Contract: MCP, diff and export

Covers FR-011 to FR-014.

## M-1. MCP `apply_edit`

`direction` becomes a legal attribute of two targets:

```json
{"op": "update", "target": "project", "set": {"direction": "down"}}
{"op": "update", "target": "environment", "address": "deployment.prod", "set": {"direction": "right"}}
```

- The value must be `"down"` or `"right"`. Any other value is refused before the source changes,
  with the same refusal as an invalid `outside`, naming the allowed values.
- `"clear": ["direction"]` removes the attribute, as for every optional attribute.
- The result follows ADR-0023 (counts, changed lines). The next `build` uses the value.

## M-2. MCP `schema`

The `project` and `deployment` blocks list `direction` with its values and the notes of contract
[L-4](language.md). No other block changes.

## D-1. `ayida diff`, `ayida changelog`, MCP `diff`

A change of `direction` is an attribute change, as for `layout` and `outside`:

| Change | Family | Address | Attribute |
|---|---|---|---|
| on the project | `project` | (project) | `direction` |
| on `deployment "prod"` | `environment` | `deployment.prod` | `direction` |

Adding, removing and changing the value are all reported, with the old and new value (`""` when
not set). The text, JSON and TOON shapes are those of feature 024. They gain no new field.

## E-1. `ayida export`

```json
"project": {"name": "order-management", "ayidaVersion": "~> 2.2", "direction": "down"},
"environments": [{"address": "deployment.prod", "name": "prod", "direction": "right", "instances": [...]}]
```

- `direction` appears only when it is set (`omitempty`), next to `layout` and `outside`. So the
  export of a project without it is byte-identical (FR-007), and `schemaVersion` stays 1.
- `ayida diff --from-export` reads it back, so D-1 also works against an export.
