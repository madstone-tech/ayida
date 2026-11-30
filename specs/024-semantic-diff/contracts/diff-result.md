# Contract: Diff result (JSON and TOON)

**Requirements**: FR-004, FR-006, FR-009, FR-020, FR-022

`ayida diff --format json|toon` and the MCP `diff` tool with `detail: "full"`
return this shape. Keys are camelCase, as in `QueryResult`.

## D-1. Shape

```json
{
  "from": {"kind": "commit", "name": "main", "commit": "d33935a83be549cee32039183b1b4d915634e805", "path": "."},
  "to": {"kind": "worktree", "name": "worktree"},
  "counts": {"added": 1, "removed": 0, "renamed": 1, "rewired": 1, "attribute_changed": 1, "rebound": 0},
  "changes": [
    {"class": "added", "family": "element", "kind": "container", "address": "container.dlq_worker",
     "blastRadius": ["container.web"]},
    {"class": "renamed", "family": "element", "kind": "container", "address": "container.payments_api",
     "oldAddress": "container.api", "blastRadius": ["container.web", "person.customer"]},
    {"class": "rewired", "family": "relationship", "address": "container.payments_api.uses.orders",
     "details": [{"attribute": "target", "old": "container.orders_db", "new": "container.orders_aurora"}],
     "blastRadius": ["container.web", "person.customer"]},
    {"class": "attribute_changed", "family": "element", "kind": "container", "address": "container.worker",
     "details": [{"attribute": "system", "old": "system.payments", "new": "system.ledger"},
                 {"attribute": "tags", "added": ["batch"], "removed": ["cron"]}]}
  ]
}
```

## D-2. Rules

1. `from` and `to` are always present. `commit` and `path` appear for commit
   sides only.
2. `counts` always has all six keys, in class order.
3. `changes` is sorted by class order, then `address`, then `oldAddress`.
4. Optional keys (`kind`, `oldAddress`, `details`, `blastRadius`, `old`,
   `new`, `added`, `removed`) are omitted when empty.
5. A `rewired` change has exactly one detail, `target`. Its other attribute
   changes are a separate `attribute_changed` change at the same address.
6. A `rebound` change has one detail, `binding`, with `added` and `removed`
   claims rendered as `<kind> <selector>`.
7. Attribute names are the HCL names: `system` and `container` for a parent,
   `node` for an instance's placement group, `of` for an instance's element,
   `attributes.<key>` for an instance attribute, `ignore_warnings` for the
   project's ignore list.
8. With an input failure, the result holds only `error`. For
   `does_not_compile`, `error.diagnostics` lists the side's first five errors.
   CLI output carries full ranges. The MCP tool shapes them by its `ranges`
   argument ([mcp.md](mcp.md) M-1).

```json
{"error": {"side": "from", "input": "v9.9", "reason": "unknown_revision",
           "message": "revision \"v9.9\" not found in /work/repo"}}
```

## D-3. Determinism

The same two sides give byte-identical JSON and TOON on every run and machine
(SC-003). No map reaches an encoder: `counts` is a struct with six fields.
