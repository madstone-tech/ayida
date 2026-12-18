# Data Model: Query the Vocabulary, and Filter by It

**Feature**: `026-query-vocabulary-filters` | **Date**: 2026-12-02

All types are in `internal/core/usecases`. No entity changes: the feature reads `arch.Element`
(`Kind`, `Parent`, `Technology`, `Owner`, `Shape`, `Tags`) and `arch.Relationship` (`Source`,
`Target`, `Kind`, `Technology`, `Tags`) as they are.

## QueryRequest (changed)

One field added:

| Field | Type | Notes |
|---|---|---|
| `Filter` | `QueryFilter` | Zero value: no filter. Every existing request is unchanged. |

`Kind` gains the value `vocabulary`.

## QueryFilter (new, `query_filter.go`)

| Field | Type | Applies to | Rule |
|---|---|---|---|
| `Tags` | `[]string` | elements, relationships | matches when the row has any of the tags |
| `Technologies` | `[]string` | elements, relationships | matches when `Technology` equals any value |
| `Owners` | `[]string` | elements | matches when `Owner` equals any value |
| `Parent` | `string` | elements, relationships | an address of a system or a container; see R5 |
| `RelationshipKind` | `string` | relationships | `sync`, `async` or `trigger`; `sync` matches an empty `Kind` |
| `CrossesSystems` | `bool` | relationships | see R4 |

`QueryRequest.ElementKind` stays where it is, for compatibility; `checkFilter` applies the R8 table
to it as well.

**Validation** (`checkFilter`, returns a `*ReadError`):

1. Each set field must apply to `Kind` (R8) → else `invalid_query`, naming the kinds it applies to.
2. No empty value in `Tags`, `Technologies` or `Owners` → else `invalid_query`.
3. `RelationshipKind` in `sync`, `async`, `trigger` → else `invalid_query`, listing the three.
4. `Parent` declared → else `not_found` with `suggestAddresses`.
5. `Parent` of kind system or container → else `invalid_query`.

Matching is exact and case-sensitive. All set fields apply together (AND). Several values in one
field match any of them (OR).

## Vocabulary (new, `query_vocabulary.go`)

```go
type Vocabulary struct {
	Elements      ElementVocabulary       // json/toon: elements
	Relationships *RelationshipVocabulary // json/toon: relationships,omitempty
}
type ElementVocabulary struct {
	Technology, Owner, Shape, Tags []VocabularyEntry // each omitempty
}
type RelationshipVocabulary struct {
	Technology, Tags []VocabularyEntry // each omitempty
}
type VocabularyEntry struct {
	Value     string   // value
	Count     int      // count
	Addresses []string // addresses: first 20, sorted
	More      int      // more,omitempty
}
```

**Rules**:

- An entry exists for each distinct non-empty value. A tag counts once per element or relationship.
- `Count` is the number of elements or relationships with the value. `Addresses` holds the first 20
  of them by address; `More` is `Count - 20` when positive.
- Entries are sorted by `Count` descending, then `Value` ascending.
- The elements covered are the logical ones: person, system, container, component, external. The
  IR holds no deployment nodes or instances in `Elements`, so no extra filtering is needed.

## QueryResult (changed)

| Field | Type | Notes |
|---|---|---|
| `Vocabulary` | `*Vocabulary` | `json:"vocabulary,omitempty"`; set only for `kind: "vocabulary"` |

## Helpers

| Function | File | Purpose |
|---|---|---|
| `systemOf(ir, a) (arch.Address, bool)` | `query_filter.go` | the system an element belongs to (R4) |
| `inside(ir, a, parent) bool` | `query_filter.go` | whether `a` is declared inside `parent` at any depth (R5) |
| `matchElement(ir, e, f) bool` | `query_filter.go` | every element filter |
| `matchRelationship(ir, r, f) bool` | `query_filter.go` | every relationship filter |
| `RelationshipKindFilters() []string` | `completion_values.go` | `sync`, `async`, `trigger`, for CLI completion and refusal text, next to `ElementKindFilters` |
| `strOrList(args, key) ([]string, error)` | `internal/mcp/tools/helpers.go` | decodes a string or an array of strings (R6) |
