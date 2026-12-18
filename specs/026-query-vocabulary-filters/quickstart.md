# Quickstart: Validate the Vocabulary and Filters

**Feature**: `026-query-vocabulary-filters`

Run from the repository root after implementation. Each step names the spec item it proves. The
expected counts were measured on `testdata/projects/serverless-reference` with ayida 2.2.0.

## Setup

```bash
go build -o ./bin/ayida .
P=testdata/projects/serverless-reference
```

## 1. The vocabulary shows the drift (User Story 1, SC-002)

```bash
./bin/ayida query vocabulary -p $P
```

Expect `element technology AWS Lambda (Go) 3` and `element technology AWS Lambda (Go, arm64) 2`,
12 element technology rows in all, `element owner platform 1`, and relationship rows for
`technology` and `tags` (`write 2`).

```bash
./bin/ayida query vocabulary -p $P --format json
```

Expect each entry with `value`, `count` and `addresses`, ordered by count, then value
([contract V-1](contracts/query.md)).

## 2. Filter elements (User Story 2)

```bash
./bin/ayida query elements -p $P --tag lambda                       # 5 rows
./bin/ayida query elements -p $P --technology "AWS Lambda (Go)" \
                                 --technology "AWS Lambda (Go, arm64)" # 5 rows: the comma survives
./bin/ayida query elements -p $P --technology Lambda                # no rows, exit 0
./bin/ayida query elements -p $P --parent container.read_api        # 7 components, not the container
./bin/ayida query elements -p $P --kind container --tag lambda      # both filters apply
```

## 3. Filter relationships (User Story 3)

```bash
./bin/ayida query relationships -p $P --tag write                   # 2 rows
./bin/ayida query relationships -p $P --kind sync                   # includes rows with no declared kind
./bin/ayida query relationships -p $P --crosses-systems             # none: the fixture has one system
./bin/ayida query relationships -p testdata/projects/two-systems --crosses-systems
                                                                    # 1 row: container.api.uses.charge
./bin/ayida query relationships -p testdata/projects/two-systems \
    --parent system.payments --crosses-systems                      # the same row: an incoming link counts
./bin/ayida query relationships -p testdata/projects/two-systems --parent system.payments
                                                                    # 5 rows, external.bank included
```

`two-systems` has 10 relationships. Only `container.api.uses.charge` (shop to payments) crosses:
`person.customer.uses.browses` and `container.gateway.uses.acquire` (to `external.bank`) do not,
because people and externals belong to no system.

## 4. Refusals name the fix (Edge Cases, SC-006)

```bash
./bin/ayida query relationships -p $P --owner platform     # not a relationships flag: cobra refuses it
./bin/ayida query relationships -p $P --kind event         # invalid_query, lists sync, async, trigger
./bin/ayida query elements -p $P --parent container.raed_api  # unknown address, did you mean container.read_api?
./bin/ayida query elements -p $P --parent person.staff     # invalid_query: a parent must be a system or a container
```

Each exits 1 with the message on stderr.

## 5. Same answers through MCP (User Story 4, FR-019, FR-020, FR-022)

Start `./bin/ayida mcp --project $P` in an MCP client, or drive it over stdio, and check:

- `initialize`: the instructions mention `vocabulary`.
- `query {"kind": "vocabulary", "format": "json"}` equals `ayida query vocabulary --format json`.
- `query {"kind": "elements", "technology": ["AWS Lambda (Go)", "AWS Lambda (Go, arm64)"]}`
  returns 5 elements; `"technology": "AWS Lambda (Go)"` returns 3.
- `query {"kind": "relationships", "owner": "platform"}` is refused as `invalid_query`, naming
  `elements`.
- `query {"kind": "dependents", "address": "container.table", "tag": "x"}` is refused as
  `invalid_query`.
- `query {"kind": "elements", "tags": "lambda"}` (a misspelt argument) is a JSON-RPC `-32602`.

## 6. Nothing else changed (User Story 5, SC-005)

```bash
go test ./...        # existing query tests and golden files pass unchanged
```

## 7. Size (SC-003)

```bash
./bin/ayida query vocabulary -p $P --format toon | wc -c   # under 4,000 bytes
```
