# Contract: `ayida changelog` markdown

**Requirements**: FR-021, FR-022, FR-026, SC-003, SC-006

## L-1. Layout

```markdown
# Architecture changes: main..worktree

7 changes: 1 added, 1 removed, 1 renamed, 1 rewired, 2 attribute changed, 1 rebound.

## Added

- `container.dlq_worker` (container). Affects 1 element: `container.web`.

## Removed

- `container.legacy_cron` (container).

## Renamed

- `container.api` to `container.payments_api` (container). Affects 2 elements: `container.web`, `person.customer`.

## Rewired

- `container.payments_api.uses.orders`: target `container.orders_db` to `container.orders_aurora`. Affects 2 elements: `container.web`, `person.customer`.

## Changed attributes

- `container.payments_api`: technology "Lambda (Node)" to "Lambda (Go)". Affects 2 elements: `container.web`, `person.customer`.
- `container.worker`: system `system.payments` to `system.ledger`.

## Rebound

- `deployment.prod.instance.api`: binding added `terraform module.payments.*`, removed `terraform module.api.*`.
```

## L-2. Rules

1. The title names the sides as the text header does ([cli.md](cli.md) C-3
   rule 1), without commit hashes.
2. The summary line uses the text footer counts, with a full stop.
3. One `##` section per class that has changes, in class order. Section names:
   Added, Removed, Renamed, Rewired, Changed attributes, Rebound.
4. One bullet per change, in the order of `DiffResult.Changes`. Addresses and
   claims are in backticks. Several details of one change are separated by
   `; `.
5. A non-empty blast radius ends the bullet: `Affects <n> element(s): ` and the
   addresses in backticks, separated by `, `.
6. With no changes, the document is the title, a blank line, and
   `No architecture changes.`
7. The file ends with exactly one newline. The bytes are identical for the same
   inputs.
8. The bullets come from `DiffResult.Changes` only, so the changelog lists
   exactly the changes of `ayida diff --format json` (SC-006).
