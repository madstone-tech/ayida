# Contract: the `direction` attribute (language)

Covers FR-001 to FR-008, FR-015 and FR-016. Values and resolution: [data-model.md](../data-model.md).

## L-1. Syntax

```hcl
project "order-management" {
  ayida_version = "~> 2.2"
  direction     = "down"   # every generated view
}

deployment "prod" {
  direction = "right"      # this environment's view; wins over the project
}
```

- Optional on both blocks. The value is a string: `"down"` or `"right"`.
- Any expression that evaluates to a string is accepted, as for `layout` and `outside` (for example
  a `local`).

## L-2. Scope

| View | Takes the project's `direction` | Takes the deployment's `direction` |
|---|---|---|
| `landscape` | yes | no |
| `system-<name>` | yes | no |
| `container-<name>` | yes | no |
| `deployment-<env>` | yes | yes, its own environment's, which wins |
| declared view | no | no |
| declared view with steps | no | no |

A declared view that takes a generated name replaces that view, as today. The replaced view uses
the declared view's own `direction` (default `down`).

## L-3. Defaults

Without either attribute, each generated view keeps its current direction: `right` for the
landscape and deployment views, `down` for system and container views. The output is byte-identical
to the output without this feature (FR-007).

## L-4. Language table and `schema` tool

The `project` and `deployment` entries of the language table list `direction` with the values
`down`, `right` and these notes:

- `project`: `generated views: right by default for the landscape and deployment views, down for system and container views. Declared views keep their own`
- `deployment`: `this environment's deployment view. Wins over the project value`

The MCP `schema` tool shows them. The HCL decoder takes its attribute sets from the same table, so
the "Unsupported attribute" message for a misspelled attribute lists `direction` with the others.

## L-5. Invalid value

A value other than `"down"` or `"right"`:

```text
Error: Invalid direction
  on main.ayida.hcl:3:19:
  3 |   direction     = "up"
                        ^^^^
  "up" is not a valid direction. Allowed values: down, right.
```

- Code `invalid_attribute_value` (existing). Severity error, so `validate` exits 1 and `build`
  writes nothing.
- On a `deployment` block the diagnostic carries the environment's address (`deployment.<name>`);
  on the project it carries none, as for `layout` and `outside`.

## L-6. `ayida fmt`

No change. `fmt` keeps the attribute where the author wrote it and aligns the `=` signs of the
block, as for every attribute.
