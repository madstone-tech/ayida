# Contract: MCP `diff` tool

**Requirements**: FR-024, FR-025, FR-026, constitution principle VI

## M-1. Arguments

| Argument | Type | Default | Meaning |
|---|---|---|---|
| `from` | string | `HEAD` | Older revision. |
| `to` | string | files on disk | Newer revision. Omit for the files on disk. |
| `from_export` | string | | Export path, relative to the project root. Refused with `from` or `to`. |
| `detail` | `compact` \| `full` | `compact` | `full` returns the CLI JSON shape of [diff-result.md](diff-result.md). |
| `ranges` | `line` \| `full` | `line` | Diagnostics of a `does_not_compile` error: `line` gives the compact form (severity, code, detail, address, `file:line`), `full` adds the summary and full source ranges. The same argument and shapes as every tool that returns diagnostics (constitution principle VI, ADR-0016). |
| `format` | `toon` \| `json` | `toon` | Encoding, as on every tool (ADR-0011). |

`from` and `to` map to the CLI range: both set is `<from>..<to>`, only `from`
is `<from>`, neither is the no-argument form.

## M-2. Compact result (default)

```text
from: main (d33935a)
to: worktree
counts:
  added: 1
  removed: 0
  renamed: 1
  rewired: 1
  attribute_changed: 1
  rebound: 0
changes[4]{class,address,old,summary,blast}:
  added,container.dlq_worker,"","",1
  renamed,container.payments_api,container.api,"",2
  rewired,container.payments_api.uses.orders,"","target: container.orders_db -> container.orders_aurora",2
  attribute_changed,container.worker,"","system: system.payments -> system.ledger; tags: +batch, -cron",0
```

> **Amended 2026-12-01 (issue #13):** ayida writes TOON spec v4.4 (toon-go 1.x). The array
> length reads `changes[4]`, without the `#` of spec v3. The rows do not change.

Rules:

1. `counts` comes before `changes` (FR-025).
2. Each row is uniform, so TOON writes one table: `class`, `address`, `old`
   (the old address of a rename), `summary` (the details as one string, in the
   text form of [cli.md](cli.md) C-3 rule 3), and `blast` (the blast radius
   count).
3. `from` and `to` are one string each: the side name and, for a commit, the
   short hash.

## M-3. Errors

An input failure is an in-band result, not a JSON-RPC error:
`error: {side, input, reason, message, diagnostics}` (D-2 rule 8).
`diagnostics` appears for `does_not_compile` only: the side's first five
errors, shaped by `ranges` (M-1). `from_export` that resolves outside the
project root fails with reason `export_outside_root` and the message
`"<path>" is outside the project root`.

## M-4. Registration and docs

- `cmd/wiring.go` `newMCPTools` adds `tools.NewDiffTool(diffDeps, enc)`.
- `cmd/mcp_tools_test.go` `TestMCPToolSet` adds `diff`.
- `docs/mcp-integration.md` says nine tools and gets a `diff` section.
- The tool description names the defaults: "Compare two revisions of the
  architecture, or a revision with the files on disk. Defaults to HEAD against
  the files on disk."
