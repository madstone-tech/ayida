# Contract: `ayida diff` and `ayida changelog`

**Requirements**: FR-012 to FR-023

## C-1. Synopsis

```text
ayida diff      [<range>] [--from-export <file>] [--format text|json|toon] [-p <dir>]
ayida changelog [<range>] [--from-export <file>] [-p <dir>]
```

Both commands are in the `building` group. `<range>` follows research R5:

| `<range>` | Older side | Newer side |
|---|---|---|
| (none) | `HEAD` | files on disk |
| `<rev>` | `<rev>` | files on disk |
| `<a>..<b>` | `<a>` | `<b>` |
| `<a>..` | `<a>` | `HEAD` |
| `..<b>` | `HEAD` | `<b>` |

`--from-export <file>`: the export is the older side and the files on disk are
the newer side. A `<range>` with `--from-export` is an error.

## C-2. Exit codes

| Code | When |
|---|---|
| `0` | The comparison succeeded, with or without changes. |
| `1` | A range, revision, export or side failed (C-5). |

No other code (FR-023). `--strict` does not exist on these commands.

## C-3. Text output (`ayida diff`, default)

```text
diff main..HEAD (d33935a..e1c87e7)
+ container.dlq_worker
- container.legacy_cron
= container.api -> container.payments_api
  ! 2 dependents: container.web, person.customer
> container.payments_api.uses.orders  target: container.orders_db -> container.orders_aurora
  ! 2 dependents: container.web, person.customer
~ container.payments_api  technology: "Lambda (Node)" -> "Lambda (Go)"
  ! 2 dependents: container.web, person.customer
~ container.worker  system: system.payments -> system.ledger
@ deployment.prod.instance.api  binding: +terraform module.payments.*, -terraform module.api.*
7 changes: 1 added, 1 removed, 1 renamed, 1 rewired, 2 attribute changed, 1 rebound
```

Rules:

1. Header: `diff <older>..<newer>` with the names as given, then the short
   commit hashes (7 characters) in parentheses for commit sides. The disk side
   is named `worktree`, and an export side uses its path.
2. One line per change in class order, then address order. Marker, one space,
   address. `renamed` prints `<old> -> <new>`.
3. Details follow the address after two spaces, separated by `; `. A scalar
   prints `<attribute>: <old> -> <new>`. An unset side prints `(unset)`. A list
   prints `<attribute>: +<value>, -<value>`.
4. A non-empty blast radius prints on the next line: two spaces, `! `, the
   count, ` dependent` or ` dependents`, `: `, the addresses separated by `, `.
5. Footer: `<n> change(s): ` and the six counts in class order, with
   `attribute changed` for `attribute_changed`. With no changes, the only line
   after the header is `No architecture changes.`
6. Output is byte-identical for the same inputs. There is no colour.

## C-4. Machine output (`ayida diff --format json|toon`)

The `DiffResult` of [diff-result.md](diff-result.md), complete: details and
blast radius addresses. JSON is the encoder's compact form followed by a
newline, as in `ayida query --format json`. Diagnostics in an error always
carry full ranges (constitution principle VI).

## C-5. Errors

Every failure exits with `1`.

- **Text output**: nothing goes to standard output. Standard error gets one
  line, `Error: <message>`, and for `does_not_compile` one line per diagnostic,
  `<file>:<line>: <severity> <code>: <summary>`.
- **JSON or TOON output**: standard output gets the result with only `error`
  (D-2 rule 8), including `diagnostics` with full ranges for
  `does_not_compile`. Standard error stays empty, so a script reads one
  document.

Messages:

| Reason | Message |
|---|---|
| `bad_range` | `"<range>" is not a range: use <rev>, <a>..<b>, <a>.. or ..<b>` (three dots: `merge-base ranges (a...b) are not supported`) |
| `no_repository` | `<dir> is not inside a git repository; use --from-export to compare against an export` |
| `unknown_revision` | `revision "<rev>" not found in <repo>` |
| `missing_object` | `revision "<rev>" is not complete in <repo> (shallow clone?)` |
| `no_source` | `revision "<rev>" has no *.ayida.hcl files at <path>` |
| `does_not_compile` | `<side name> does not compile (<n> errors)` |
| `bad_export` | `<file>: <decode error>` (an unsupported schema version names the version) |
| `export_outside_root` | MCP only, see [mcp.md](mcp.md) |
| range with `--from-export` | `--from-export compares against the files on disk; remove "<range>"` |

## C-6. `ayida changelog`

Accepts C-1 inputs, prints the markdown of [changelog.md](changelog.md) to
standard output, exits per C-2, and reports errors per C-5.

## C-7. Surface tests

- `cmd/root_test.go` `TestCommandSurface` adds `changelog` and `diff`.
- `cmd/root_test.go` `TestRemovedCommandsStayRemoved` drops its `diff` entry.
