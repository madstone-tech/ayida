# Feature Specification: Semantic Diff and Changelog

**Feature Branch**: `024-semantic-diff`

**Created**: 2026-11-29

**Status**: Draft

**Input**: User description: "Stage 4 of the v1 roadmap (specs/012-v1-architecture-dsl/roadmap.md): architecture-over-time diff. A diff engine compiles two revisions, applies the `moved` map, and compares by address. It classifies each change as added, removed, renamed, rewired (edge retargeted), attribute_changed or rebound, and computes a blast radius by reverse reachability from each changed element. Prior revisions load in-process, so no `git` binary is required, and `--from-export` compares against a previously exported architecture. Ship `ayida diff <revA>..<revB>` with human-readable and machine output, `ayida changelog <revA>..<revB>` that renders the same diff as markdown, and a `diff` MCP tool over the same engine. Scenario fixtures: rename declared with `moved`, rename without `moved` (reads as add plus remove), edge retargeted, attribute changed, element moved between systems."

## Clarifications

### Session 2026-11-29

- Q: How should the diff report an element that moves to another parent (for
  example, a container that moves to another system)? → A: As an
  `attribute_changed` change on the parent attribute (`system` or
  `container`), with the old and new parent. The six change classes of the
  roadmap stay.

## User Scenarios & Testing *(mandatory)*

ayida 2.0 compiles one revision of an architecture. Nothing tells a reviewer
what changed between two revisions, except a text diff of the HCL. A text diff
shows reformatting, moved blocks and renamed references as changes, and it
cannot say which elements a change affects. This feature adds a diff that
compares two compiled architectures by address.

All three surfaces (`diff`, `changelog` and the MCP `diff` tool) use one
comparison. They differ only in how they present the result.

### User Story 1 - Review the architecture change in a pull request (Priority: P1)

A reviewer opens a pull request that changes `*.ayida.hcl` files. The reviewer
runs `ayida diff main..HEAD` and gets a short list of what changed in the
architecture: which elements, relationships, deployments and views were added,
removed, renamed or changed, and which elements depend on each change. Changes
to formatting, comments, declaration order and file layout do not appear.

**Why this priority**: This is the reason for the feature. It makes "review
the architecture like code" true, and the other stories present the same
result in other forms.

**Independent Test**: In a repository with two commits of a fixture project,
run `ayida diff <first>..<second>`. Check that each scenario fixture gives the
expected change classes, and that a commit that only reformats the source gives
an empty diff.

**Acceptance Scenarios**:

1. **Given** a commit that renames `container.api` to `container.payments_api`
   and records the rename in a `moved` block, **When** the user runs the diff,
   **Then** the result has one `renamed` change from `container.api` to
   `container.payments_api`. The relationships of the element are reported
   under their new addresses, and none of them is reported as added or removed.
2. **Given** a commit that renames an element without a `moved` block, **When**
   the user runs the diff, **Then** the result has one `removed` change for the
   old address and one `added` change for the new address.
3. **Given** a commit that changes the `target` of `container.api.uses.orders`
   from `container.orders_db` to `container.orders_aurora`, **When** the user
   runs the diff, **Then** the result has one `rewired` change for
   `container.api.uses.orders` that names the old and the new target.
4. **Given** a commit that changes the `technology` of `container.api`, **When**
   the user runs the diff, **Then** the result has one `attribute_changed`
   change for `container.api` that names the attribute and its old and new
   values.
5. **Given** a commit that moves `container.worker` from `system.payments` to
   `system.ledger`, **When** the user runs the diff, **Then** the result
   has one `attribute_changed` change for `container.worker` on its `system`
   attribute, from `system.payments` to `system.ledger`.
6. **Given** a commit that changes a binding of `deployment.prod.instance.api`,
   **When** the user runs the diff, **Then** the result has one `rebound` change
   for that instance that names the old and the new physical selectors.
7. **Given** a commit that only reformats files, reorders declarations, edits
   comments, or moves declarations between files, **When** the user runs the
   diff, **Then** the result is empty.
8. **Given** any change to an element or a relationship, **When** the user runs
   the diff, **Then** the change carries its blast radius: every element that
   depends on the changed element, directly or through other elements.

---

### User Story 2 - Check uncommitted edits before a commit (Priority: P1)

An author or an AI assistant edits the model and wants to see the effect before
committing. The author runs `ayida diff HEAD` and gets the changes between the
last commit and the files on disk.

**Why this priority**: The most frequent question during authoring is "what did
I just change". It needs the same comparison as story 1 with the working files
as one side, so it costs little to include.

**Independent Test**: Commit a fixture project, edit one attribute on disk, run
`ayida diff HEAD`, and check that the result has that one change.

**Acceptance Scenarios**:

1. **Given** a single revision argument, **When** the user runs `ayida diff
   <rev>`, **Then** the diff compares that revision with the files on disk.
2. **Given** no revision argument, **When** the user runs `ayida diff`, **Then**
   the diff compares `HEAD` with the files on disk.
3. **Given** a project in a subdirectory of the repository, **When** the user
   runs the diff with `-p <dir>`, **Then** each revision is read from the same
   subdirectory.

---

### User Story 3 - Compare against an exported architecture (Priority: P2)

A team keeps the output of `ayida export --format json` as a release artifact,
or works where the project history is not available (a shallow CI clone, or a
copy without the repository). The user runs `ayida diff --from-export
release-1.json` and gets the changes from that export to the current files.

**Why this priority**: The export is the documented machine artifact. A diff
against it works without repository history.

**Independent Test**: Export a fixture project, change the source, run the diff
with `--from-export`, and check that the result equals the diff between the two
revisions.

**Acceptance Scenarios**:

1. **Given** an export file and a project on disk, **When** the user runs
   `ayida diff --from-export <file>`, **Then** the result is the same as a diff
   between the revision that produced the export and the files on disk.
2. **Given** an export file with a schema version that this ayida does not
   read, **When** the user runs the diff, **Then** the command fails, names the
   file and the schema version, and prints no diff.

---

### User Story 4 - Publish a changelog of the architecture (Priority: P2)

A team publishes release notes. The user runs `ayida changelog v2.0.0..v2.1.0`
and gets markdown that lists the architecture changes by kind of change, ready
to paste into release notes or to commit.

**Why this priority**: It turns the diff into a document for people who do not
run the tool. It reuses the comparison, so the cost is the markdown layout only.

**Independent Test**: Run `ayida changelog` and `ayida diff --format json` on
the same two revisions. Check that the changelog lists exactly the changes in
the JSON, and that two runs give identical bytes.

**Acceptance Scenarios**:

1. **Given** two revisions, **When** the user runs `ayida changelog
   <revA>..<revB>`, **Then** the output is markdown with one section for each
   change class that has changes, in a fixed order, and one entry for each
   change.
2. **Given** two identical revisions, **When** the user runs the changelog,
   **Then** the output says that the architecture has no changes.
3. **Given** the same inputs, **When** the user runs the changelog twice,
   **Then** the two outputs are byte-identical.

---

### User Story 5 - An assistant asks what changed (Priority: P3)

An AI assistant connected through `ayida mcp` calls the `diff` tool. With no
arguments, the tool compares `HEAD` with the files on disk. The assistant can
also give two revisions or an export file. The result is compact, so a large
change does not fill the assistant's context.

**Why this priority**: The MCP server is a main consumer (constitution
principle VI). The tool exposes the same comparison with the MCP defaults.

**Independent Test**: Call the `diff` tool after an `apply_edit` on a fixture
project. Check that the result has the edit's changes in TOON by default and in
JSON when the call sets `format`.

**Acceptance Scenarios**:

1. **Given** an MCP session, **When** the assistant calls `diff` with no
   arguments, **Then** the result compares `HEAD` with the files on disk.
2. **Given** a diff with many changes, **When** the assistant calls `diff`,
   **Then** the result gives the counts for each change class and a compact row
   for each change, in TOON unless the call asks for JSON.
3. **Given** a revision that cannot be read or does not compile, **When** the
   assistant calls `diff`, **Then** the tool returns an error that names the
   revision and the reason.

---

### Edge Cases

- **A revision that does not compile.** The diff fails, names the revision, and
  prints the first errors. It does not compare a partial architecture.
- **A revision with no `*.ayida.hcl` files** (for example, a commit from before
  the project used ayida, or a commit with `*.loko.hcl` files). The diff fails
  and says that the revision has no architecture source at the project path.
- **An unknown revision name.** The diff fails and names the revision.
- **No repository.** A revision argument fails with a message that suggests
  `--from-export`. `--from-export` works without a repository.
- **A shallow clone that lacks the old revision.** The diff fails and names the
  missing revision.
- **A chain of renames** (`a → b`, then `b → c`, with only `c` declared). The
  diff reports one `renamed` change from `a` to `c`.
- **A rename that also changes attributes.** The diff reports the `renamed`
  change and an `attribute_changed` change at the new address.
- **A rename that changes the kind** (`container.api` to `component.api`). The
  diff reports one `renamed` change that shows both kinds.
- **A removed element.** Its relationships are reported as removed with it. The
  blast radius of the removal uses the old revision, where the dependents
  still exist.
- **An element that changes and its relationship also changes.** Each change is
  reported once, at its own address.
- **Source positions.** A change in line or column only (for example, a blank
  line added above a block) is never a change.
- **Cycles between elements** (`api → queue → worker → api`). The blast radius
  reports each element once and ends.
- **Prose files.** The diff compares the `docs` path of an element, not the
  content of the markdown file.
- **Equal revisions.** The diff is empty, and the command exits with `0`.

## Requirements *(mandatory)*

### Functional Requirements

**Comparison**

- **FR-001**: The diff MUST compare two compiled architectures by address. It
  MUST NOT compare source text.
- **FR-002**: The diff MUST apply the `moved` blocks of the newer side before it
  compares, so that an element declared at a `from` address on the older side
  matches the element at the resolved `to` address on the newer side. Chains of
  moves resolve to their last address.
- **FR-003**: When an element is renamed, its relationships MUST match under
  their new addresses. Every reference to the element (relationship targets,
  instance `of`, view includes and excludes, step endpoints) MUST compare equal
  to the old reference. None of them is reported as changed only because of
  the rename.
- **FR-004**: The diff MUST classify each change as exactly one of these
  classes:
  - `added`: the address exists only on the newer side.
  - `removed`: the address exists only on the older side.
  - `renamed`: an element matched through `moved`.
  - `rewired`: a relationship at the same address has a different target.
  - `attribute_changed`: an attribute value differs at the same address.
  - `rebound`: the bindings of a deployment instance differ.
- **FR-005**: The diff MUST cover elements, relationships, deployment
  environments, placement groups, instances, declared views with their steps,
  and the project block.
- **FR-006**: An `attribute_changed` change MUST name each changed attribute
  with its old and new value. A list value (for example `tags`) MUST show the
  values added and removed.
- **FR-007**: Source positions, formatting, comments, declaration order and the
  file that holds a declaration MUST NOT produce a change.
- **FR-008**: A move of an element to another parent MUST be reported as an
  `attribute_changed` change on the parent attribute (`system` for a container,
  `container` for a component), with the old and new parent.

**Blast radius**

- **FR-009**: Each change to an element or a relationship MUST carry its blast
  radius: the elements that depend on the changed element, transitively, with
  the same containment rule as `ayida query dependents --transitive` (an
  element stands for itself and everything inside it). For a relationship, the
  changed element is its source.
- **FR-010**: The blast radius of a `removed` change MUST use the older side.
  Every other change MUST use the newer side.
- **FR-011**: The diff MUST report each element once in a blast radius, also when
  the relationships form a cycle.

**Inputs**

- **FR-012**: `ayida diff <revA>..<revB>` MUST compare two revisions.
  `ayida diff <rev>` MUST compare a revision with the files on disk.
  `ayida diff` with no revision MUST compare `HEAD` with the files on disk.
  As in `git diff`, `<revA>..` MUST compare `<revA>` with `HEAD`, and
  `..<revB>` MUST compare `HEAD` with `<revB>`. A three-dot range
  (`<revA>...<revB>`) MUST be refused.
- **FR-013**: Revisions MUST accept commit identifiers, branch names and tag
  names.
- **FR-014**: The diff MUST read old revisions without an external `git`
  program, so that it works in the published container image.
- **FR-015**: Each revision MUST be read from the project path relative to the
  repository root, the same path that `-p` selects on disk.
- **FR-016**: `--from-export <file>` MUST use a JSON export as the older side
  and the files on disk as the newer side. With `--from-export`, a revision
  argument MUST be refused.
- **FR-017**: An export with an unsupported schema version, a revision that does
  not resolve, a revision without architecture source, and a revision that does
  not compile MUST each fail with a message that names the input and the
  reason.

**Outputs**

- **FR-018**: `ayida diff` MUST print text for people by default, and MUST
  accept `--format json` and `--format toon` for programs.
- **FR-019**: The text output MUST show one line for each change: a marker for
  the change class, the address, and the details. The blast radius MUST follow
  as a count and the dependent addresses.
- **FR-020**: The machine output MUST hold, for each change, its class, its
  address (and the old address for `renamed`), the details, and the blast
  radius. It MUST also hold the counts for each class and the two inputs that
  were compared.
- **FR-021**: `ayida changelog` MUST accept the same inputs as `ayida diff`, and
  MUST print markdown with one section for each change class that has changes,
  in the class order of FR-004.
- **FR-022**: Changes MUST be sorted by class in the order of FR-004, then by
  address. Every output MUST be byte-identical for the same inputs.
- **FR-023**: `ayida diff` and `ayida changelog` MUST exit with `0` when the
  comparison succeeds, whether or not there are changes, and with `1` when an
  input fails. They MUST NOT add an exit code.

**MCP**

- **FR-024**: The MCP server MUST offer a `diff` tool with optional `from`,
  `to` and `from_export` arguments, with the defaults of FR-012.
- **FR-025**: The `diff` tool MUST return TOON by default and JSON when the call
  sets `format`, and MUST give the class counts before the change rows.

**Shared engine**

- **FR-026**: `diff`, `changelog` and the MCP `diff` tool MUST use one
  comparison. The changelog and the tool MUST only present its result.

### Key Entities

- **Side**: one input of a comparison: a revision, the files on disk, or an
  export file. A side compiles to one architecture. In output, the files on
  disk are named `worktree`, and a revision is a `commit` side.
- **Change**: one difference between the two sides. It has a class, an address,
  an old address (for `renamed` only), details, and a blast radius.
- **Detail**: one changed value: an attribute name with its old and new value,
  the old and new target of a relationship, or the old and new bindings of an
  instance.
- **Blast radius**: the sorted set of elements that depend on a change, with the
  count.
- **Diff result**: the two sides, the counts for each class, and the sorted
  changes.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Each of the five scenario fixtures (rename with `moved`, rename
  without `moved`, edge retargeted, attribute changed, element moved between
  systems) gives exactly its expected changes, and no other change.
- **SC-002**: A revision that only reformats the source, reorders declarations,
  edits comments or moves declarations between files gives an empty diff, in
  100% of the formatting fixtures.
- **SC-003**: Ten runs of `diff` and `changelog` on the same inputs give
  byte-identical output in each format.
- **SC-004**: A diff between two revisions of the 1,000-element benchmark model
  finishes in under 5 seconds on a developer laptop.
- **SC-005**: The diff runs in the published container image, which has no
  `git` program.
- **SC-006**: For the same two sides, the changelog, the JSON output and the MCP
  tool list the same changes.
- **SC-007**: In each scenario fixture, the text output names every changed
  address and, for each element or relationship change, the count and the
  addresses of its dependents, so a reviewer needs no other source. A test
  checks the text output of each fixture against these addresses.

## Assumptions

- The newer side's `moved` blocks are the record of renames. The older side's
  `moved` blocks are history that the newer side already contains.
- `moved` blocks name elements only. A renamed relationship, view, environment
  or instance reads as `removed` plus `added`.
- A change of an instance's `of` element or placement group is an
  `attribute_changed` change on the instance. `rebound` covers bindings only.
- The diff compares the compiled architecture as `ayida export` shows it.
  Anything that the export does not hold (prose file content, theme files,
  rendered output) is out of scope.
- Rename detection without a `moved` block (a guess from similar attributes) is
  out of scope. Such a rename reads as `removed` plus `added`, as the roadmap
  states.
- Policies evaluated on the diff are out of scope. They belong to the policy
  engine stage.
- Revisions come from the repository that holds the project directory.
  Submodules and other repositories are out of scope.
- The text markers and the exact column layout are decided in the plan. The
  information in each line is fixed by FR-019.
