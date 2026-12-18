# Research: Query the Vocabulary, and Filter by It

**Feature**: `026-query-vocabulary-filters` | **Date**: 2026-12-02

The spec has no open clarification. These are the design decisions the plan needs, each checked
against the code as of `main` at 3dda43e.

## R1 Where the filters live

**Decision**: A new value type `QueryFilter` in a new use-case file
`internal/core/usecases/query_filter.go`, carried as `QueryRequest.Filter`. The file holds the
filter, its validation (`checkFilter`) and the two match functions (`matchElement`,
`matchRelationship`). `listElements` and `listRelationships` in `query_list.go` take the filter and
skip rows that do not match.

**Rationale**: `query.go` is at 198 lines, close to the 200 effective-line budget for a use-case
file. A separate file keeps it there, and keeps filter semantics in one place that the MCP tool and
`ayida query` share through `QueryIR` (FR-019). The listings keep their row type and sort, so a
filtered listing has the same shape as an unfiltered one (FR-018).

**Alternatives considered**: Filtering the rows after `listElements` returns them. Rejected: the
rows carry no technology, tags or owner, so the filter would have to look every row up again in
the IR.

## R2 Where the vocabulary lives

**Decision**: A new use-case file `internal/core/usecases/query_vocabulary.go` with `vocabulary(ir)`
and the result types. `QueryResult` gains one optional field, `Vocabulary`, set only for
`kind: "vocabulary"`.

**Rationale**: The result is a new shape, not a list of elements, so it needs its own field. With
`omitempty`, every other kind encodes byte for byte as before (FR-021).

**Alternatives considered**: A new MCP tool or a new top-level CLI command. Rejected: the vocabulary
is a question about the compiled model like the other query kinds, and the command surface is
pinned (`TestCommandSurface`).

## R3 Shape of the vocabulary

**Decision**:

```text
vocabulary:
  elements:      { technology: [entry], owner: [entry], shape: [entry], tags: [entry] }
  relationships: { technology: [entry], tags: [entry] }
entry: { value, count, addresses: [≤ 20 sorted], more }
```

Within an attribute, entries are sorted by count, highest first, then by value (FR-005). An
attribute with no entries is left out, and so is `relationships` when neither of its attributes has
entries (FR-006). `more` is left out when 0.

**Rationale**: It reads like `validate --summary` (`count`, `addresses`, `more`, FR-004). Keeping
element and relationship values apart (FR-002) matters because they mean different things: element
`technology` is a runtime, relationship `technology` a protocol.

The size on `serverless-reference`, estimated from the export: 33 entries and 63 address mentions,
about 2.6 KB of TOON, which is about 700 tokens at four bytes a token. That is inside SC-003
(1,000 tokens). A test pins it with a byte bound, as `TestCompactDiagnosticsSize` does.

**Alternatives considered**: One flat table of `{subject, attribute, value, count}` rows, which TOON
encodes as a compact table. Rejected because the addresses cannot go in a table row, and without
them an entry says that a spelling exists but not where to fix it.

## R4 Which system an element belongs to

**Decision**: `systemOf(ir, address)` follows `Parent` up to an element of kind `system`. A system
belongs to itself. A person or an external belongs to none. A relationship crosses a system boundary
when both ends have a system and the two differ (FR-014, as clarified).

**Rationale**: `arch.Element.Parent` is set for containers (their system) and components (their
container), and empty for people, systems and externals. Two steps at most, no index needed.

## R5 What `parent` selects

**Decision**: `parent` must name a system or a container (FR-017). An element is inside it when the
`Parent` chain reaches it, so the parent itself is not inside (FR-012). A relationship matches when
its source or its target is inside the parent or is the parent itself (FR-013, as clarified).

An unknown `parent` is refused as `not_found` with `suggestAddresses`. A person, external or
component is refused as `invalid_query`, because nothing is declared inside one.

## R6 Several values in one filter, on both interfaces

**Decision**:

- **MCP**: `tag`, `technology` and `owner` accept a string or an array of strings. The schema
  declares `"type": ["string", "array"]` with string items. A new helper `strOrList` in
  `internal/mcp/tools/helpers.go` decodes both. An empty string, an empty array or an empty item is
  refused (FR-017).
- **CLI**: `--tag`, `--technology` and `--owner` are repeatable flags of type `StringArray`
  (`--technology "AWS Lambda (Go)" --technology "AWS Lambda (Go, arm64)"`).

**Rationale**: `technology` values contain commas (`AWS Lambda (Go, arm64)` in the fixture). Cobra's
`StringSlice` splits on commas and would break such a value in two. `StringArray` does not.

On MCP, a single string is what a client writes for one value, and refusing it would cost a round
trip for no gain. The type union is valid JSON Schema and keeps the unknown-argument check of
issue #22 working, because the arguments are declared (FR-022).

**Alternatives considered**: Plural argument names (`tags`, `technologies`) that take arrays only.
Rejected: the singular names match the attributes in the language and in the vocabulary, and a
single value is the common case.

## R7 Names of the relationship-only filters

**Decision**:

| Filter | MCP argument | CLI flag (on `query relationships`) |
|---|---|---|
| Relationship kind | `relationship_kind` | `--kind` |
| Crosses a system boundary | `crosses_systems` (boolean) | `--crosses-systems` |

**Rationale**: On MCP, `kind` already selects the query kind, so the filter needs another name;
`relationship_kind` parallels the existing `element_kind`. On the CLI, the query kind is the
subcommand, so `--kind` is free, and it already means "the kind of the listed thing" on
`query elements`.

## R8 Which filters apply to which query kind

**Decision**:

| Filter | `elements` | `relationships` | Every other kind |
|---|---|---|---|
| `element_kind` | yes (existing) | refused | refused |
| `tag`, `technology` | yes | yes | refused |
| `owner` | yes | refused: relationships have no owner | refused |
| `parent` | yes | yes | refused |
| `relationship_kind`, `crosses_systems` | refused | yes | refused |

A refusal is `invalid_query` with a detail that names the filter and the kinds it applies to
(FR-016).

`element_kind` on another kind is refused too. Today it is ignored there. That is a behaviour change,
but only for a request that already had no effect, and it is the same principle as issue #22.

**Rationale**: A filter that is silently ignored is the bug issue #22 fixed at the argument level.
The same must hold for an argument that exists but does not apply to the kind asked for.

## R9 The handshake instructions

**Decision**: Add one sentence to `instructions` in `internal/mcp/server.go`:

> Before adding elements, call `query` with kind `vocabulary` and reuse the technology, tag and
> owner values it lists.

The text grows from 40 to 58 words. `TestInitializeInstructions` keeps its limit of 80 and gains a
check for `vocabulary`.

## R10 Text output on the CLI

**Decision**: `ayida query vocabulary` prints one table:

```text
OF            ATTRIBUTE   VALUE                    COUNT
element       technology  Go package               7
element       technology  AWS Lambda (Go)          3
…
relationship  tags        write                    2
```

Rows follow the JSON order (FR-005). Addresses are left out of the text table; `--format json`
gives them. Filtered `elements` and `relationships` keep their existing text columns.

**Rationale**: The text output is for people scanning for drift, and a count next to each spelling
is what shows it. Addresses would make the table too wide to read.

## R11 ADR

**Decision**: No ADR. The feature adds a query kind and filters inside the existing `query` family,
with no new layer, port, dependency or exemption, the same scope as feature 023's listing kinds,
which had none. The decisions are recorded here and in the contract. The changelog records the
`element_kind` refusal (R8).

## R12 Tests that prove the spec

Use-case tests cannot load the fixtures: `internal/core/usecases` may not import
`adapters/hclsource`, and the layer rules apply to test files too. They build a small IR by hand,
as `queryIR()` and `listingIR()` in `query_test.go` do. The counts measured on the fixtures are
checked where the fixtures can be loaded: the MCP tool tests (`fixture()` in
`internal/mcp/tools/read_tools_test.go`) and the CLI tests in `cmd/`.

| Spec | Test |
|---|---|
| FR-001..FR-006 | `query_vocabulary_test.go` on a hand-built IR: entries, counts, order, cap at 20 with `more`, missing attributes left out |
| SC-002 | `internal/mcp/tools/read_tools_test.go` on `serverless-reference`: the two Lambda spellings with 3 and 2 |
| SC-003 | the same test: the TOON answer stays under 4,000 bytes |
| FR-007..FR-018 | `query_filter_test.go`, table-driven on a hand-built IR with two systems, a person and an external: every filter, the boundary and parent rules, every refusal |
| SC-004 | `internal/mcp/tools/read_tools_test.go`: the acceptance counts on `serverless-reference` and `two-systems` |
| FR-016, FR-017, SC-006 | refusal cases with the expected reason and the alternatives in the detail |
| FR-019 | `cmd/query_test.go`: CLI JSON equals the MCP tool's JSON for each new request |
| FR-020 | `TestInitializeInstructions` checks `vocabulary` and the 80-word limit |
| FR-021, SC-005 | existing query tests and golden files unchanged |
| FR-022 | `TestMCPToolSchemasAreClosed` still passes; an e2e call with a misspelt filter is refused |
