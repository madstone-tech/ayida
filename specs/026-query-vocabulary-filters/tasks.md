---

description: "Task list for feature 026: query the vocabulary, and filter by it"
---

# Tasks: Query the Vocabulary, and Filter by It

**Input**: Design documents from `specs/026-query-vocabulary-filters/`

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md),
[data-model.md](data-model.md), [contracts/query.md](contracts/query.md), [quickstart.md](quickstart.md)

**Tests**: Included. Constitution principle V (Test-First) requires them: in every phase the test
tasks come first and must fail before the implementation tasks start.

**Organization**: Tasks are grouped by user story, so each story can be implemented and tested on
its own after the foundation.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependency on an unfinished task)
- **[Story]**: The user story from spec.md (US1 to US5)
- Every task names its exact file paths

## Path Conventions

Single Go module at the repository root (plan.md, Project Structure). Tests sit next to the code
as `*_test.go`. Use-case tests build their IR by hand (`queryIR()`, `listingIR()` in
`internal/core/usecases/query_test.go`); tests on the real fixtures live in
`internal/mcp/tools/read_tools_test.go` (helper `fixture(t, name)`) and `cmd/query_test.go`
(research R12).

---

## Phase 1: Setup

**Purpose**: Record the output of the current `main` so that US5 can prove byte-identity.

- [ ] T001 Build the baseline binary from the merge base (`git merge-base HEAD origin/main`) into the session's scratch directory, then for every project in `examples/*/` and `testdata/projects/*/` save the output of `ayida query <kind> --format json` and the default text output for `orphans`, `coupling`, `views`, `elements`, `elements --kind container`, `relationships`, plus `dependents`/`dependencies`/`flows` for one address per project that has relationships. This is a local working copy, not a committed file.

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: The request carries a filter, the result carries a vocabulary, and requests that use
neither behave as before. Every user story needs these types.

**⚠️ CRITICAL**: No user story work starts before this phase is complete.

### Tests for the foundation (write first, must fail)

- [ ] T002 In `internal/core/usecases/query_test.go`, add `TestZeroFilterChangesNothing`: for every kind exercised in the file (`dependents`, `dependencies`, `path`, `orphans`, `coupling`, `views`, `elements`, `relationships`) on `queryIR()` and `listingIR()`, a request with `Filter: QueryFilter{}` gives a result whose JSON encoding equals the same request before the field existed (compare against a request built without setting `Filter`), and `Vocabulary` is nil (FR-021).

### Implementation for the foundation

- [ ] T003 Create `internal/core/usecases/query_filter.go` with the `QueryFilter` type from data-model.md: `Tags []string`, `Technologies []string`, `Owners []string`, `Parent string`, `RelationshipKind string`, `CrossesSystems bool`, each with a doc comment stating its rule ("matches when the row has any of the tags", "matches when `Technology` equals any value", "matches when `Owner` equals any value", "an address of a system or a container", "`sync`, `async` or `trigger`; `sync` matches an empty `Kind`", "both ends belong to systems, and different ones"). Add `func (f QueryFilter) IsZero() bool`.
- [ ] T004 Create `internal/core/usecases/query_vocabulary.go` with the types from data-model.md: `Vocabulary{Elements ElementVocabulary; Relationships *RelationshipVocabulary}`, `ElementVocabulary{Technology, Owner, Shape, Tags []VocabularyEntry}`, `RelationshipVocabulary{Technology, Tags []VocabularyEntry}`, `VocabularyEntry{Value string; Count int; Addresses []string; More int}`, with `json`/`toon` tags `elements`, `relationships,omitempty`, `technology,omitempty`, `owner,omitempty`, `shape,omitempty`, `tags,omitempty`, `value`, `count`, `addresses`, `more,omitempty` (contract V-1).
- [ ] T005 In `internal/core/usecases/query.go`, add `Filter QueryFilter` to `QueryRequest` and `Vocabulary *Vocabulary` with tag `json:"vocabulary,omitempty" toon:"vocabulary,omitempty"` to `QueryResult` (after `Relationships`), and extend the `Kind` comment with `vocabulary` (depends on T003, T004).
- [ ] T006 [P] In `internal/core/usecases/completion_values.go`, add `RelationshipKindFilters() []string` returning `sync`, `async`, `trigger` (from `arch.RelSync` and the other relationship kind constants), next to `ElementKindFilters`.

**Checkpoint**: `go test ./internal/core/usecases/` passes; T002 passes; `query.go` stays under 200 effective lines (`go run ./tools/archcheck`).

---

## Phase 3: User Story 1 - See the vocabulary before adding to the model (Priority: P1) 🎯 MVP

**Goal**: `kind: "vocabulary"` lists every value in use with counts and addresses, and the MCP
handshake tells clients to read it first.

**Independent Test**: `ayida query vocabulary` on `serverless-reference` shows both Lambda spellings
with counts 3 and 2 (quickstart step 1); an MCP client's `initialize` mentions `vocabulary`.

### Tests for User Story 1 (write first, must fail)

- [ ] T007 [P] [US1] Create `internal/core/usecases/query_vocabulary_test.go` on a hand-built IR (a system, containers with technologies spelt two ways, components, a person, an external, tagged elements and relationships, one owner): `QueryIR(ir, QueryRequest{Kind: "vocabulary"})` returns `ok: true` and one entry per distinct non-empty value for element `technology`, `owner`, `shape`, `tags` and relationship `technology`, `tags` (FR-001, FR-002); each entry's `Count` and sorted `Addresses` (FR-003); entries "sorted by `Count` descending, then `Value` ascending" (FR-005); "A tag counts once per element or relationship"; an IR with 25 elements sharing one technology gives 20 addresses and `More: 5` (FR-004); an IR with no owner has no `Owner` entries, and an IR with no relationship values has `Relationships == nil` (FR-006); an IR with only a project gives `ok: true` and an empty `Elements`.
- [ ] T008 [P] [US1] In `internal/core/usecases/query_vocabulary_test.go`, add `TestVocabularyRefusesFilters`: `kind: "vocabulary"` with any filter field set, and with `ElementKind` set, is refused as `invalid_query` (contract V-1: "It takes no address and no filter").
- [ ] T009 [P] [US1] In `internal/mcp/tools/read_tools_test.go`, add `TestQueryVocabulary` on `fixture(t, "serverless-reference")`: JSON result lists `AWS Lambda (Go)` with count 3 and `AWS Lambda (Go, arm64)` with count 2 under `vocabulary.elements.technology`, 12 element technology entries in all, `platform` under `owner` with count 1, and `write` with count 2 under `vocabulary.relationships.tags` (SC-002); the TOON answer (`format` omitted) is under 4,000 bytes (SC-003).
- [ ] T010 [P] [US1] In `internal/mcp/server_test.go`, extend `TestInitializeInstructions` to require `vocabulary` in the instructions; keep its "under 80 words" check (FR-020, contract V-4).

### Implementation for User Story 1

- [ ] T011 [US1] In `internal/core/usecases/query_vocabulary.go`, implement `vocabulary(ir *arch.IR) *Vocabulary`: one pass over `ir.Elements` and one over `ir.Relationships`, collecting addresses per (attribute, value); a helper `entries(map[string][]string) []VocabularyEntry` sorts addresses, caps them at 20 with `More = Count - 20` when positive, and orders entries by count descending then value; leave out empty attributes and set `Relationships` only when it has an entry (FR-001..FR-006). Keep each function under 60 effective lines (depends on T004).
- [ ] T012 [US1] In `internal/core/usecases/query.go`, add `"vocabulary"` to `checkQuery` (no address; refuse any set filter or `ElementKind` with `invalid_query`, detail naming the filter and "vocabulary takes no filter") and `case "vocabulary": out.Vocabulary = vocabulary(ir)` to `QueryIR`; add `vocabulary` to the list in the unknown-kind detail (depends on T005, T011).
- [ ] T013 [US1] In `internal/mcp/tools/schemas.go`, add `"vocabulary"` to the `kind` enum of `QuerySchema`; in `internal/mcp/tools/query.go`, extend the description with one sentence: "vocabulary lists the technology, owner, shape and tag values in use, with counts and addresses: read it before adding elements, and reuse its values."
- [ ] T014 [US1] In `internal/mcp/server.go`, append to `instructions`: "Before adding elements, call `query` with kind `vocabulary` and reuse the technology, tag and owner values it lists." (research R9; 58 words in all).

**Checkpoint**: T007–T010 pass. Quickstart step 1 works through MCP.

---

## Phase 4: User Story 2 - Find elements by technology, tag, owner or place (Priority: P1)

**Goal**: The `elements` listing takes `tag`, `technology`, `owner` and `parent`, with exact
matching and several values per filter.

**Independent Test**: Quickstart step 2 through MCP: 5 elements tagged `lambda`, 5 with either Lambda
spelling in one request, none with `Lambda`, 7 inside `container.read_api`.

### Tests for User Story 2 (write first, must fail)

- [ ] T015 [P] [US2] Create `internal/core/usecases/query_filter_test.go` with a hand-built IR `filterIR()`: two systems with containers and components, a person, an external, technologies spelt two ways, tags, one owner, and relationships inside a system, between systems, from the person and to the external. Add `TestFilterElements`, table-driven: a tag selects exactly the tagged elements; two technologies select the union; `Lambda` matches nothing while `AWS Lambda (Go)` exists ("Matching is exact and case-sensitive"); `owner` selects the owned element; `parent` on a container gives its components and not the container, on a system gives its containers and their components (FR-012); `ElementKind` plus a tag gives the intersection (FR-011); a filter that matches nothing gives `ok: true` and an empty list; rows equal the unfiltered rows for the same addresses, in address order (FR-018).
- [ ] T016 [P] [US2] In `internal/core/usecases/query_filter_test.go`, add `TestFilterRefusals` for the element side: an empty string in `Tags`, `Technologies` or `Owners` is `invalid_query`; an undeclared `Parent` is `not_found` with suggestions from `suggestAddresses`; a `Parent` that is a person, an external or a component is `invalid_query` with a detail saying a parent must be a system or a container; `RelationshipKind` or `CrossesSystems` on `elements` is `invalid_query` naming `relationships`; `Tags` on `dependents` and on `coupling` is `invalid_query` naming `elements, relationships`; `ElementKind` on `relationships` is `invalid_query` naming `elements` (research R8, contract V-3).
- [ ] T017 [P] [US2] In `internal/mcp/tools/read_tools_test.go`, add `TestQueryElementFilters` on `fixture(t, "serverless-reference")`: `tag: "lambda"` → 5 elements; `technology: ["AWS Lambda (Go)", "AWS Lambda (Go, arm64)"]` → 5; `technology: "AWS Lambda (Go)"` → 3; `technology: "Lambda"` → 0 and `ok: true`; `parent: "container.read_api"` → 7 components; `owner: "platform"` → 1; `technology: []` and `technology: ""` → `invalid_query` (SC-004, R6).

### Implementation for User Story 2

- [ ] T018 [US2] In `internal/core/usecases/query_filter.go`, implement `checkFilter(ir *arch.IR, req QueryRequest) *ReadError` in the order of data-model.md, Validation: 1. "Each set field must apply to `Kind` (R8) → else `invalid_query`, naming the kinds it applies to"; 2. "No empty value in `Tags`, `Technologies` or `Owners` → else `invalid_query`"; 3. "`RelationshipKind` in `sync`, `async`, `trigger` → else `invalid_query`, listing the three"; 4. "`Parent` declared → else `not_found` with `suggestAddresses`"; 5. "`Parent` of kind system or container → else `invalid_query`". Implement the applicability table of research R8 as data (a map from filter name to the kinds it applies to), so the detail text comes from the same table (depends on T003).
- [ ] T019 [US2] In `internal/core/usecases/query_filter.go`, implement `inside(ir, a, parent arch.Address) bool` (follows `Parent` up from `a`, never true for `a == parent`) and `matchElement(ir *arch.IR, e arch.Element, f QueryFilter) bool` (tags: any shared tag; technologies and owners: equal to any value; parent: `inside`) (depends on T003).
- [ ] T020 [US2] In `internal/core/usecases/query.go`, call `checkFilter` from `QueryIR` after `checkQuery` (move the existing `checkElementKind` call into `checkFilter`'s applicability check only if that keeps the `element_kind` detail text unchanged for `elements`); in `internal/core/usecases/query_list.go`, change `listElements(ir, kind)` to `listElements(ir, kind, f QueryFilter)` and skip elements for which `matchElement` is false (depends on T018, T019).
- [ ] T021 [US2] In `internal/mcp/tools/helpers.go`, add `strOrList(args map[string]any, key string) ([]string, error)`: absent → nil; a string → one item; an array of strings → its items; any other type → `argError(key, "must be a string or an array of strings")`. Empty strings and empty arrays are passed through, so the use case refuses them with `invalid_query` (FR-017). In `queryRequest`, decode `tag`, `technology`, `owner` with `strOrList` and `parent` with `optStr` into `req.Filter` (depends on T003).
- [ ] T022 [US2] In `internal/mcp/tools/schemas.go`, add to `QuerySchema`: `tag`, `technology`, `owner` as `{"type": ["string", "array"], "items": {"type": "string"}, "description": …}` and `parent` as a string, each description naming the kinds it applies to (contract V-2); in `internal/mcp/tools/query.go`, extend the description to mention the filters.

**Checkpoint**: T015–T017 pass. Quickstart step 2 works through MCP.

---

## Phase 5: User Story 5 - Existing queries do not change (Priority: P1)

**Goal**: Byte-identical output for every request that uses neither the vocabulary nor a filter.

**Independent Test**: Compare against the T001 baseline.

- [ ] T023 [US5] Run `go test ./...` without `-update`: every existing query test and golden file in `cmd/` passes unchanged (FR-021).
- [ ] T024 [US5] Rebuild the branch binary and repeat every command recorded in T001; compare each output byte for byte with the baseline. Any difference is a defect (SC-005). Run again after Phase 6 and Phase 7.

**Checkpoint**: no difference from the baseline.

---

## Phase 6: User Story 3 - Find relationships by tag, technology, kind or boundary (Priority: P2)

**Goal**: The `relationships` listing takes `tag`, `technology`, `parent`, `relationship_kind` and
`crosses_systems`.

**Independent Test**: Quickstart step 3 through MCP on `serverless-reference` and `two-systems`.

### Tests for User Story 3 (write first, must fail)

- [ ] T025 [P] [US3] In `internal/core/usecases/query_filter_test.go`, add `TestFilterRelationships` on `filterIR()`: a tag selects the tagged relationships; `RelationshipKind: "sync"` includes relationships with an empty `Kind` (FR-015); `CrossesSystems` selects only relationships whose ends are in two different systems, never one from the person or to the external (FR-014, as clarified); `Parent` on a system selects relationships with either end inside it or at it, incoming and outgoing (FR-013); `Parent` plus `CrossesSystems` gives every link between that system and another, both directions, and nothing else (User Story 3, scenario 5); `Owners` on `relationships` is `invalid_query` naming `elements`; `RelationshipKind: "event"` is `invalid_query` listing `sync, async, trigger`.
- [ ] T026 [P] [US3] In `internal/mcp/tools/read_tools_test.go`, add `TestQueryRelationshipFilters`: on `serverless-reference`, `tag: "write"` → 2 relationships; on `fixture(t, "two-systems")`, `crosses_systems: true` → exactly `container.api.uses.charge`; `parent: "system.payments"` with `crosses_systems: true` → the same row; `parent: "system.payments"` → 5 relationships, `container.gateway.uses.acquire` included (quickstart step 3, SC-004).

### Implementation for User Story 3

- [ ] T027 [US3] In `internal/core/usecases/query_filter.go`, implement `systemOf(ir, a) (arch.Address, bool)` ("follows `Parent` up to an element of kind `system`. A system belongs to itself. A person or an external belongs to none", research R4) and `matchRelationship(ir *arch.IR, r arch.Relationship, f QueryFilter) bool` (tags, technologies, `RelationshipKind` with `cmp.Or(r.Kind, arch.RelSync)`, `Parent` when source or target is the parent or `inside` it, `CrossesSystems` when both ends have a system and they differ) (depends on T019).
- [ ] T028 [US3] In `internal/core/usecases/query_list.go`, change `listRelationships(ir)` to `listRelationships(ir, f QueryFilter)` and skip relationships for which `matchRelationship` is false; update the call in `query.go` (depends on T027).
- [ ] T029 [US3] In `internal/mcp/tools/helpers.go`, decode `relationship_kind` (`optStr`) and `crosses_systems` (`boolArg`) into `req.Filter`; in `internal/mcp/tools/schemas.go`, add `relationship_kind` as `{"type": "string", "enum": ["sync", "async", "trigger"]}` and `crosses_systems` as a boolean with `default: false`, each description saying it applies to `relationships` only (research R7, contract V-2).

**Checkpoint**: T025–T026 pass. Re-run T024.

---

## Phase 7: User Story 4 - The same on the command line (Priority: P2)

**Goal**: `ayida query vocabulary` and the filter flags, with the same JSON as MCP.

**Independent Test**: Quickstart steps 1–4 with the CLI; JSON equal to MCP for each request.

### Tests for User Story 4 (write first, must fail)

- [ ] T030 [P] [US4] In `cmd/query_test.go`, extend `TestQueryMatchesMCP` with the new requests: `vocabulary`; `elements` with `--tag`, two `--technology` values, `--owner`, `--parent`; `relationships` with `--tag`, `--kind sync`, `--crosses-systems`, `--parent`. For each, `queryFor(..., "json", req)` equals the MCP tool's JSON (FR-019).
- [ ] T031 [P] [US4] In `cmd/query_test.go`, add `TestQueryVocabularyText`: on `serverless-reference`, the text output has the header `OF ATTRIBUTE VALUE COUNT`, a row `element technology AWS Lambda (Go) 3`, a row `relationship tags write 2`, rows in the JSON order, and no addresses (research R10). Add `TestQueryFilterFlags`: `--technology "AWS Lambda (Go, arm64)"` is one value (the comma is not split, research R6); `query relationships --kind event` exits 1 with `sync, async, trigger` on stderr; `query elements --parent container.raed_api` exits 1 and suggests `container.read_api`; `query relationships --owner x` is refused by the flag parser; extend `TestQueryListingSubcommands` with `vocabulary`.

### Implementation for User Story 4

- [ ] T032 [US4] In `cmd/query_cobra.go`, add the `vocabulary` subcommand (`querySubcommand("vocabulary", "", "List the technology, owner, shape and tag values in use, with counts", cobra.NoArgs, cobra.NoFileCompletions)`); on `elements` add `--tag`, `--technology`, `--owner` as `StringArrayVar` (not `StringSliceVar`: values contain commas) and `--parent` with `completeAddresses`; on `relationships` add `--tag`, `--technology`, `--parent`, `--kind` (completion `usecases.RelationshipKindFilters()`) and `--crosses-systems`; copy the flag values into `QueryRequest.Filter` where the request is built; add examples `ayida query vocabulary` and `ayida query elements --tag lambda` to the long help.
- [ ] T033 [US4] In `cmd/query.go`, add `case "vocabulary":` to `writeQueryText` calling a new `writeVocabularyRows(rows *strings.Builder, v *usecases.Vocabulary)` that writes `OF\tATTRIBUTE\tVALUE\tCOUNT` and one row per entry in the order element technology, owner, shape, tags, then relationship technology, tags (research R10). Keep each function under 50 effective lines.

**Checkpoint**: T030–T031 pass. Re-run T024.

---

## Phase 8: Polish & Cross-Cutting Concerns

**Purpose**: Documentation and the full gates.

- [ ] T034 [P] Update `docs/mcp-integration.md`, section `query`: add `vocabulary` to the `kind` row and a paragraph on its result (contract V-1); add rows for `tag`, `technology`, `owner`, `parent`, `relationship_kind`, `crosses_systems` with the kinds each applies to; state exact matching, several values, AND across filters, the boundary rule and the `parent` rule; list the refusals (contract V-3), including `element_kind` on other kinds.
- [ ] T035 [P] Update `docs/cli-reference.md`, `ayida query`: the `vocabulary` subcommand with its text output, and the new flags on `elements` and `relationships`, with the note that `--technology` repeats instead of taking commas.
- [ ] T036 [P] Update `docs/llm/patterns.md`, sections "Checking a design with queries" and "Changing a design through MCP": read `query vocabulary` before adding elements and reuse its values; examples of `crosses_systems` with `parent` for a coupling review.
- [ ] T037 [P] Add to `CHANGELOG.md` under `[Unreleased]`: `### Added` — the `vocabulary` query kind and the filters on `elements` and `relationships` (MCP and CLI), and the handshake sentence (issue #24); `### Changed` — `element_kind` on a query kind other than `elements` is refused as `invalid_query` instead of ignored (research R8).
- [ ] T038 Run the gates from the repository root: `gofmt -l`, `go vet ./...`, `golangci-lint run`, `make audit-constitution` (0 violations; restore the tracked `audit-report.json` afterwards), `go test ./...`, `go test -race ./...`, and coverage of `internal/core/` above 80 % (`go test -coverprofile=coverage.txt ./internal/core/...`).
- [ ] T039 Run `specs/026-query-vocabulary-filters/quickstart.md` steps 1–7 with the branch binary and record the results in the PR description; run T024 a last time.

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: none. T001 must run before any code change, because it records the baseline.
- **Foundational (Phase 2)**: after Setup. Blocks every user story.
- **User Stories (Phases 3–7)**: after Foundational.
- **Polish (Phase 8)**: after the user stories that ship.

### User Story Dependencies

- **US1 (P1)**: after Foundational. Independent of the filter stories.
- **US2 (P1)**: after Foundational. Independent of US1, except that both edit `query.go`, `schemas.go`
  and `query.go` in `mcp/tools`: do them one after the other, not in parallel.
- **US5 (P1)**: T023 after each story; T024 after the last implementation task and before the PR.
- **US3 (P2)**: after US2: `matchRelationship` reuses `inside` (T019) and `checkFilter` (T018).
- **US4 (P2)**: after US1, US2 and US3: the CLI exposes what they built, and T030 compares with MCP.

### Within Each User Story

- Tests first, and they must fail before the implementation starts.
- Use case before MCP before CLI.

### Parallel Opportunities

- US1 tests T007–T010 are in three different files (T007 and T008 share one): all [P].
- US2 tests T015–T017 are in two files: T015 and T016 share `query_filter_test.go`, so write them in
  one sitting; T017 in parallel.
- US3 tests T025 and T026 are in different files: [P].
- US4 tests T030 and T031 share `cmd/query_test.go` but touch different functions: [P] with care.
- T006 is independent of T003–T005.
- Polish T034–T037 are in different files: all [P].

---

## Parallel Example: User Story 1

```bash
# T007/T008 share one file; with T009 and T010 the tests touch three different files:
Task: "vocabulary use-case tests in internal/core/usecases/query_vocabulary_test.go"
Task: "vocabulary on the fixture in internal/mcp/tools/read_tools_test.go"
Task: "handshake check in internal/mcp/server_test.go"
```

---

## Implementation Strategy

### MVP First (User Story 1)

1. Phase 1: record the baseline (T001).
2. Phase 2: the foundation (T002–T006).
3. Phase 3: US1 (T007–T014).
4. **STOP and VALIDATE**: quickstart step 1 through MCP, and US5's T023.

The vocabulary alone prevents drift: an assistant can read the values before it writes.

### Incremental Delivery

1. Foundation → US1: the vocabulary and the handshake.
2. + US2: element filters, the review questions on elements.
3. + US5 verification: byte-identity against the baseline.
4. + US3: relationship filters and the system boundary.
5. + US4: the CLI.
6. Polish: docs, changelog, gates, quickstart.

---

## Notes

- [P] tasks touch different files and depend on no unfinished task.
- Never run a golden test with `-update` in this feature: any golden change breaks FR-021.
- `internal/core/usecases` tests may not import `adapters/hclsource`: build the IR by hand there,
  and check fixture counts in `internal/mcp/tools` and `cmd` (research R12).
- `query.go` is near its 200-line budget: new logic goes in `query_filter.go` and
  `query_vocabulary.go`, and `query.go` gains only the new case and the `checkFilter` call.
- Commit after each phase. Each checkpoint is a point where the branch builds and its tests pass.
