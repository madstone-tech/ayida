# Implementation Plan: Query the Vocabulary, and Filter by It

**Branch**: `026-query-vocabulary-filters` | **Date**: 2026-12-02 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/026-query-vocabulary-filters/spec.md` (issue #24)

## Summary

`technology`, `tags` and `owner` are free text, nothing shows which values a project uses, and
`query` cannot select by them. This feature adds a `vocabulary` query kind that lists every value
in use, with counts and addresses, and filters on the `elements` and `relationships` listings:
`tag`, `technology` and `owner` (one value or several), `parent` (inside a system or container),
and for relationships `relationship_kind` and `crosses_systems`.

The logic lives in two new use-case files, `query_filter.go` and `query_vocabulary.go`, reached
through `QueryIR`, so `ayida query` and the MCP tool give the same answers. Matching is exact. A
filter on a kind it does not apply to is refused, never ignored. The MCP handshake tells clients to
read the vocabulary before adding elements. Requests without the new kind or filters give
byte-identical output.

## Technical Context

**Language/Version**: Go 1.27.4 (`go.mod`)

**Primary Dependencies**: Cobra (CLI flags, `cmd/` only). No new dependency.

**Storage**: N/A. The compiler is stateless.

**Testing**: `go test` (table-driven use-case tests against the fixtures, `cmd/` end-to-end tests
including golden files, MCP e2e tests over in-memory pipes), `golangci-lint`, `tools/archcheck`.

**Target Platform**: CLI binary (macOS, Linux, Windows), container image, MCP over stdio.

**Project Type**: Compiler and CLI with an MCP server.

**Performance Goals**: One pass over the IR's elements or relationships per request, plus a parent
walk of at most two steps per element. No measurable change on the largest fixture.

**Constraints**:
- Byte-identical output for every existing request (FR-021).
- The vocabulary of `serverless-reference` under 1,000 tokens of TOON (SC-003; tested as under
  4,000 bytes).
- Layer rules, per-function budgets (60 use case, 30 MCP handler, 50 CLI handler) and the 200-line
  budget per use-case file. `query.go` is at 198 lines, so new logic goes in new files.

**Scale/Scope**: 2 new use-case files and their tests; changes to `query.go`, `query_list.go`,
`internal/mcp/tools/{helpers.go,schemas.go,query.go}`, `internal/mcp/server.go`,
`cmd/{query.go,query_cobra.go}`, and their tests; docs (`docs/mcp-integration.md`,
`docs/cli-reference.md`, `docs/llm/patterns.md`), the changelog. No new package, port, command,
MCP tool or diagnostic.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-checked after Phase 1 design.*

| Principle / rule | Check | Result |
|---|---|---|
| I. Clean Architecture | All semantics in `internal/core/usecases`, which imports only `entities/arch` and stdlib. `cmd/` and `internal/mcp/` see use-case types only (`QueryFilter`, `Vocabulary`), never `arch`. | PASS |
| II. Interface-First | No new external dependency or port. | PASS |
| III. Thin Handlers | The MCP handler stays `queryRequest` → `usecases.Query` → encode; the decoding grows in `helpers.go` (exempt). The CLI adds flags in `query_cobra.go` (exempt) and one text table in `cmd/query.go`, split into its own function to stay under 50 lines. | PASS |
| IV. Entity Validation | No entity changes. The checks are about a request, not about the model, and live in the use case beside `checkQuery` and `checkElementKind`, as today. | PASS |
| V. Test-First | Each layer's tests are written first and fail first (research R12). | PASS (plan) |
| VI. Token Efficiency | MCP defaults to TOON. The vocabulary caps addresses at 20 per entry, as `validate --summary` does, and is pinned under 4,000 bytes on the fixture. Filters let a client fetch only the rows it needs. No existing output loses information. | PASS |
| VII. Simplicity & YAGNI | One filter struct, two match functions, one vocabulary function. No query language, no substring or case-folding modes (spec, Assumptions). | PASS |
| File budgets | `query.go` gains about 4 lines (the vocabulary case and the filter check) and stays under 200. The new files are planned at about 120 and 90 effective lines. | PASS (checked by archcheck at implementation) |
| ADR for a new decision | Not needed: no new layer, port, dependency or exemption, the same scope as feature 023's listing kinds (research R11). | PASS |

**Post-design re-check (after Phase 1)**: unchanged, all PASS. One behaviour change came out of
research R8: `element_kind` on a kind other than `elements` is refused instead of ignored. It only
affects requests that had no effect, it follows issue #22's principle, and the changelog records it.

## Project Structure

### Documentation (this feature)

```text
specs/026-query-vocabulary-filters/
├── spec.md              # /speckit-specify, clarified 2026-12-02
├── plan.md              # This file
├── research.md          # Phase 0: R1..R12
├── data-model.md        # Phase 1: QueryFilter, Vocabulary, helpers
├── quickstart.md        # Phase 1: runnable validation
├── contracts/
│   └── query.md         # V-1 vocabulary, V-2 filters, V-3 refusals, V-4 handshake, V-5 stability
├── checklists/
│   └── requirements.md  # spec quality checklist
└── tasks.md             # /speckit-tasks (not created here)
```

### Source Code (repository root)

```text
internal/core/usecases/
├── query.go                    # changed: QueryRequest.Filter, QueryResult.Vocabulary, kind "vocabulary", checkFilter call
├── query_list.go               # changed: listElements / listRelationships take the filter
├── completion_values.go        # changed: RelationshipKindFilters, next to ElementKindFilters
├── query_filter.go             # new: QueryFilter, checkFilter, matchElement, matchRelationship, systemOf, inside
├── query_filter_test.go        # new
├── query_vocabulary.go         # new: Vocabulary types, vocabulary(ir)
└── query_vocabulary_test.go    # new

internal/mcp/
├── server.go                   # changed: one sentence in instructions
├── server_test.go              # changed: TestInitializeInstructions checks vocabulary
└── tools/
    ├── helpers.go              # changed: strOrList, queryRequest decodes the filters
    ├── schemas.go              # changed: QuerySchema declares kind vocabulary and the filters
    ├── query.go                # changed: description mentions the vocabulary and filters
    └── read_tools_test.go      # changed: e2e calls for the vocabulary, filters and refusals

cmd/
├── query_cobra.go              # changed: vocabulary subcommand; --tag, --technology, --owner, --parent, --kind, --crosses-systems
├── query.go                    # changed: vocabulary text table
└── query_test.go               # changed: CLI JSON equals MCP JSON; text output; unchanged goldens

docs/
├── mcp-integration.md          # query section: vocabulary kind, filters, refusals
├── cli-reference.md            # ayida query vocabulary and the new flags
└── llm/patterns.md             # "Checking a design with queries": read the vocabulary first
CHANGELOG.md                    # Added: vocabulary and filters. Changed: element_kind refused on other kinds
```

**Structure Decision**: The existing single-module layout. Semantics in `internal/core/usecases`,
thin wiring in `internal/mcp/tools` and `cmd`, as for every other query kind.

## Implementation Order

Each step starts with its tests, which must fail first.

1. **Filter use case**: `query_filter_test.go` from the acceptance scenarios of User Stories 2 and 3
   and the refusal table (contract V-3); then `query_filter.go` and the `query_list.go` changes.
2. **Vocabulary use case**: `query_vocabulary_test.go` (fixture counts, order, cap, omissions,
   byte bound); then `query_vocabulary.go` and the `query.go` case.
3. **MCP**: schema, `strOrList`, `queryRequest`, description, instructions; e2e tests first.
4. **CLI**: subcommand, flags, text table; tests first, including JSON equal to MCP.
5. **Stability**: run every existing query test and golden file unchanged (FR-021).
6. **Docs and changelog**, then the quickstart end to end.

## Complexity Tracking

No constitution violations to justify.
