# Feature Specification: Query the Vocabulary, and Filter by It

**Feature Branch**: `026-query-vocabulary-filters`

**Created**: 2026-12-02

**Status**: Draft

**Input**: User description: "Issue #24: Query the model's vocabulary, and filter elements and
relationships by it. A vocabulary query (distinct technology, tags, owner and shape values with
counts and addresses), filters on the elements and relationships listings (tag, technology, owner,
parent, and for relationships kind and crossing a system boundary), exact matching, a line in the
MCP handshake instructions, and the same on the command line."

## Clarifications

### Session 2026-12-02

- Q: When filtering for relationships that cross a system boundary, does a relationship to or from
  a person or an external count as crossing? → A: No. A relationship crosses only when both ends
  belong to systems, and to different ones. Relationships with people and externals are found with
  `parent`.
- Q: When relationships are filtered to one system or container (`parent`), which ones match? →
  A: Every relationship with either end inside the parent, or at the parent itself. With the
  boundary filter, this gives every link between that system and the others, in both directions.

## Context

ayida checks that an architecture is valid. It cannot help keep it consistent. `technology`, `tags`
and `owner` are free text, and nothing shows which values a project already uses. Each author,
person or assistant, writes what seems reasonable.

The `serverless-reference` fixture shows the result on a small model. Its 27 elements use 12
distinct `technology` values, and one runtime is spelled two ways:

| `technology` | Elements |
|---|---|
| `AWS Lambda (Go)` | 3 |
| `AWS Lambda (Go, arm64)` | 2 |

Adding a container with `technology = "Lambda"` compiles without a word. Over months and several
authors, one runtime gets many names, and the views, the site and any search by technology stop
agreeing.

The questions an architect asks when reviewing consistency cannot be put to `query` today.
`query elements` filters by element kind only, and `query relationships` not at all:

- every Lambda, or everything on a given runtime
- everything a given team owns
- every element or relationship with a given tag, such as `pii` or `write`
- every relationship that crosses a system boundary

`ayida export` piped through `jq` can answer them. An assistant that has only the MCP server cannot.

Issue #22 (merged) made the MCP tools refuse arguments they do not define. A client that sends a
filter to a server older than this feature is told so, instead of getting every row back.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - See the vocabulary before adding to the model (Priority: P1)

An assistant is asked to add a Lambda function to an architecture. Before it writes the element, it
asks for the project's vocabulary. The answer lists the `technology` values in use, with how many
elements use each. The assistant sees `AWS Lambda (Go)` and `AWS Lambda (Go, arm64)`, picks the one
that fits, and reuses its exact spelling and the matching tags.

**Why this priority**: This prevents drift instead of finding it later. It is the cheapest point to
keep a model consistent, and it is the one thing no current command can do.

**Independent Test**: Ask for the vocabulary of `serverless-reference`. Check that it lists both
Lambda spellings with counts 3 and 2, and every other value in use.

**Acceptance Scenarios**:

1. **Given** `serverless-reference`, **When** a user or assistant asks for the vocabulary, **Then**
   the answer lists each distinct `technology`, `owner`, `shape` and tag value of the elements,
   with the number of elements that use it and their addresses.
2. **Given** the same project, **When** the vocabulary is asked for, **Then** it also lists the
   distinct `technology` and tag values of the relationships, apart from those of the elements.
3. **Given** a value used by more than 20 elements, **When** the vocabulary is asked for, **Then**
   the entry gives the full count, the first 20 addresses in order, and how many more there are.
4. **Given** a project where no element sets `owner`, **When** the vocabulary is asked for, **Then**
   the answer has no `owner` entries, and no error.
5. **Given** an MCP client that has just connected, **When** it reads the server's handshake
   instructions, **Then** they tell it to ask for the vocabulary before adding elements and to
   reuse its values.

---

### User Story 2 - Find elements by technology, tag, owner or place (Priority: P1)

An architect reviews a model for consistency. They ask for every element with the tag `lambda`,
then for every element whose technology is either Lambda spelling, then for everything the
`platform` team owns, then for everything inside one system. Each is one question with one answer.

**Why this priority**: These are the review questions from the issue. Without them, the vocabulary
shows that drift exists but not where to fix it.

**Independent Test**: On `serverless-reference`, list the elements tagged `lambda`, the elements
with technology `AWS Lambda (Go)` or `AWS Lambda (Go, arm64)`, the elements owned by `platform`,
and the elements inside `container.read_api`. Compare each with the export.

**Acceptance Scenarios**:

1. **Given** `serverless-reference`, **When** the user lists elements with the tag `lambda`,
   **Then** the answer holds exactly the 5 elements that carry that tag.
2. **Given** the same project, **When** the user lists elements whose technology is
   `AWS Lambda (Go)` or `AWS Lambda (Go, arm64)` in one request, **Then** the answer holds exactly
   the 5 elements with either value.
3. **Given** the same project, **When** the user lists elements with technology `Lambda`, **Then**
   the answer is empty, because matching is exact.
4. **Given** the same project, **When** the user lists elements inside `container.read_api`,
   **Then** the answer holds its 7 components and not the container itself.
5. **Given** two filters in one request, such as an element kind and a tag, **When** the user lists
   elements, **Then** the answer holds only the elements that meet both.

---

### User Story 3 - Find relationships by tag, technology, kind or boundary (Priority: P2)

An architect wants every relationship that writes data (tag `write`), every asynchronous
relationship, and every relationship from one system into another. Each is one question.

**Why this priority**: Relationships carry many of the design decisions, such as sync or async and
which systems are coupled. Finding every relationship across a system boundary is the start of a
coupling review.

**Independent Test**: On `serverless-reference`, list relationships tagged `write`, relationships of
kind `async`, and relationships that cross a system boundary. Compare each with the export.

**Acceptance Scenarios**:

1. **Given** `serverless-reference`, **When** the user lists relationships tagged `write`,
   **Then** the answer holds exactly the 2 relationships with that tag.
2. **Given** the same project, **When** the user lists relationships of kind `sync`, **Then** the
   answer includes the relationships that set no kind, because `sync` is the default.
3. **Given** a model with two systems, **When** the user lists relationships that cross a system
   boundary, **Then** the answer holds every relationship whose two ends belong to different
   systems, and no relationship inside one system or to or from a person or an external.
4. **Given** a system address as the place, **When** the user lists relationships, **Then** the
   answer holds every relationship with at least one end inside that system, incoming and
   outgoing.
5. **Given** a system address as the place and the boundary filter, **When** the user lists
   relationships, **Then** the answer holds every relationship between that system and another
   system, in both directions, and nothing else.

---

### User Story 4 - The same on the command line (Priority: P2)

A developer runs the vocabulary query and the filtered listings from a terminal, and in CI scripts,
with the same answers the MCP tool gives.

**Why this priority**: ayida's rule is that `ayida query` and the MCP tool give the same answers.
A team that reviews a model in a pull request needs the questions in CI, not only in an assistant.

**Independent Test**: Run each query from User Stories 1 to 3 on the command line with JSON output
and through the MCP tool with JSON output, and compare.

**Acceptance Scenarios**:

1. **Given** any query from User Stories 1 to 3, **When** it is run on the command line with JSON
   output, **Then** the output is the same as the MCP tool's JSON answer.
2. **Given** the command line with text output, **When** the user asks for the vocabulary, **Then**
   each attribute's values are listed with their counts, most used first.

---

### User Story 5 - Existing queries do not change (Priority: P1)

Scripts and assistants already call `query`. Without the new filters, they get the same answers as
before, byte for byte.

**Why this priority**: Output stability is a promise of ayida, and CI scripts parse these answers.

**Independent Test**: Run every existing query kind on every test project without filters, before
and after this feature, and compare the output.

**Acceptance Scenarios**:

1. **Given** any project and any existing query without the new filters, **When** it runs with this
   feature, **Then** the answer is identical to the answer without it.

### Edge Cases

- A filter on a query kind it does not apply to, such as `owner` on `relationships` or `tag` on
  `dependents`, is refused as `invalid_query`, with a message that names the kinds the filter
  applies to.
- An `owner` filter on relationships is refused: relationships have no owner.
- A `parent` address that does not exist is refused as `not_found`, with up to three suggestions,
  as for other unknown addresses.
- A `parent` that is a person, an external or a component is refused as `invalid_query`: nothing is
  declared inside one.
- A relationship `kind` other than `sync`, `async` or `trigger` is refused as `invalid_query`, with
  the three values.
- A filter that matches nothing gives an empty list and `ok: true`, not an error.
- An empty filter value (an empty string or an empty list) is refused as `invalid_query`.
- Matching is case-sensitive: `lambda` and `Lambda` are different tags. The vocabulary shows the
  exact spelling.
- A value that differs only in surrounding spaces is a different value. The vocabulary shows it as
  a separate entry, which is how the user finds it.
- A project that does not compile gives its diagnostics instead of an answer, as every query does
  today.
- The vocabulary of an empty project, with only a `project` block, has no entries and `ok: true`.
- Deployment nodes and instances also have `technology` and `tags`. The vocabulary and the filters
  cover the logical model only (see Assumptions).

## Requirements *(mandatory)*

### Functional Requirements

**Vocabulary**

- **FR-001**: `query` MUST offer a `vocabulary` kind that lists, for the elements, every distinct
  value of `technology`, `owner`, `shape` and tags.
- **FR-002**: The vocabulary MUST also list every distinct value of `technology` and tags for the
  relationships, apart from the element values.
- **FR-003**: Each vocabulary entry MUST give the value, the number of elements or relationships
  that use it, and their addresses.
- **FR-004**: An entry MUST list at most 20 addresses, sorted, and say how many more there are, as
  `validate --summary` does.
- **FR-005**: Within each attribute, entries MUST be ordered by count, highest first, and then by
  value, so the answer is the same on every run.
- **FR-006**: An attribute that no element or relationship sets MUST be left out of the answer.

**Filters**

- **FR-007**: The `elements` listing MUST accept filters on `tag`, `technology`, `owner` and
  `parent`, alongside the existing element kind.
- **FR-008**: The `relationships` listing MUST accept filters on `tag`, `technology`, `kind`,
  `parent`, and whether the relationship crosses a system boundary.
- **FR-009**: Matching MUST be exact and case-sensitive. A tag filter matches an element or
  relationship that has that tag among its tags.
- **FR-010**: Each of `tag`, `technology` and `owner` MUST accept one value or several. With
  several values, an element or relationship matches when it matches any of them.
- **FR-011**: Different filters in one request MUST all apply: a result meets every filter given.
- **FR-012**: `parent` on `elements` MUST select every element declared inside that system or
  container, at any depth, and not the parent itself.
- **FR-013**: `parent` on `relationships` MUST select every relationship with at least one end
  inside that system or container, or at the parent itself.
- **FR-014**: A relationship crosses a system boundary when both ends belong to systems, and to
  different ones. A relationship inside one system does not cross, and neither does a relationship
  to or from a person or an external.
- **FR-015**: A relationship `kind` filter of `sync` MUST match relationships that set no kind.
- **FR-016**: A filter on a query kind it does not apply to MUST be refused as `invalid_query`,
  naming the kinds it applies to.
- **FR-017**: An invalid filter value (an unknown relationship kind, an empty value, a `parent`
  that cannot contain elements) MUST be refused as `invalid_query`. An unknown `parent` address
  MUST be refused as `not_found` with suggestions.
- **FR-018**: The rows of a filtered listing MUST have the same shape and order as the rows of the
  unfiltered listing.

**Interfaces and stability**

- **FR-019**: The MCP `query` tool and `ayida query` MUST offer the vocabulary kind and every
  filter, and MUST give the same answer for the same request in JSON.
- **FR-020**: The MCP handshake instructions MUST tell clients to ask for the vocabulary before
  adding elements and to reuse its values, and MUST stay under their current length limit.
- **FR-021**: Every existing query without the new filters MUST give byte-identical output.
- **FR-022**: The MCP `query` tool's input schema MUST declare every new argument, so that the
  unknown-argument check from issue #22 keeps refusing arguments it does not define.

### Key Entities

- **Vocabulary**: The values in use for one attribute across the logical model. One list per
  attribute: element `technology`, `owner`, `shape` and tags; relationship `technology` and tags.
- **Vocabulary entry**: One value of one attribute, with its count and up to 20 addresses plus a
  count of the rest.
- **Filter**: A condition on a listing: tag, technology, owner, parent, relationship kind, or
  crossing a system boundary. One or several values for tag, technology and owner.
- **System boundary**: The edge of a system. An element belongs to the system that contains it,
  directly or through its container. People and externals belong to no system, so a relationship
  with one never crosses a system boundary.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Each of the four review questions in the Context is answered by one request, through
  the MCP tool and on the command line.
- **SC-002**: On `serverless-reference`, the vocabulary shows both Lambda spellings with their
  counts (3 and 2), in one request.
- **SC-003**: On `serverless-reference`, the vocabulary answer in the MCP default encoding is under
  1,000 tokens.
- **SC-004**: Every filter result in the acceptance scenarios equals the result computed from
  `ayida export` for the same question.
- **SC-005**: Every existing query on every test project gives byte-identical output with this
  feature.
- **SC-006**: Every refused filter (Edge Cases) returns a message that names the cause and the
  valid alternatives, so the next request can succeed without reading documentation.

## Assumptions

- The vocabulary and the filters cover the logical model: people, systems, containers, components,
  externals and their relationships. Deployment nodes and instances are out of scope for this
  feature. Their `technology` describes infrastructure, which the planned observation adapters
  address.
- Exact matching is the right default. The vocabulary is how a user finds the exact value, and
  several values in one filter (FR-010) answer "every Lambda" when spellings differ. Substring or
  case-insensitive matching can be added later without breaking exact matching.
- Filters apply to the `elements` and `relationships` listings only. Filtering `dependents`,
  `dependencies`, `orphans` or `coupling` is out of scope.
- The vocabulary reports values. It does not judge them: near-duplicate detection (a
  `technology_variant` diagnostic) is out of scope and may build on this later.
- The rows of filtered listings stay as they are (FR-018). A user who wants a value next to each
  row asks for the vocabulary, which lists the addresses for each value.
- The 20-address cap per entry follows `validate --summary`, so both answers read alike.
- `title` and `description` are prose, not vocabulary, and are not listed or filtered.
