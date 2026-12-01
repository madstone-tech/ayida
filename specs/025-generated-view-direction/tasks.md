---

description: "Task list for feature 025: direction of generated views"
---

# Tasks: Direction of Generated Views

**Input**: Design documents from `specs/025-generated-view-direction/`

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md),
[data-model.md](data-model.md), [contracts/](contracts/), [quickstart.md](quickstart.md)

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
as `*_test.go`. End-to-end tests are in `cmd/`.

---

## Phase 1: Setup

**Purpose**: Record the output of the current `main` so that US3 can prove byte-identity.

- [X] T001 Build the baseline binary from the branch's merge base (`git merge-base HEAD origin/main`) into `/tmp/ayida-base`, then for every project in `examples/*/` and `testdata/projects/*/` save the output of `build` (whole `dist/` tree), `export --format json` and `validate --format json` under `/tmp/ayida-025-baseline/<project>/` (quickstart Q-3). This is a local working copy, not a committed file.

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: The attribute exists end to end: accepted by HCL, stored in the source model and the
IR, validated. Every user story needs this.

**⚠️ CRITICAL**: No user story work starts before this phase is complete.

### Tests for the foundation (write first, must fail)

- [X] T002 [P] In `internal/core/entities/arch/schemas_test.go`, add the enum rows `{"project", "direction", Directions}` and `{"deployment", "direction", Directions}` to the value-set table (next to the `outside` rows at lines 66–67), and change the pinned `project` attribute list (line 173) to `[]string{"ayida_version", "description", "direction", "footer", "ignore_warnings", "layout", "outside"}`.
- [X] T003 [P] In `internal/adapters/hclsource/decode_test.go`, add `TestLoadDirection` next to `TestLoadOutside` (line 375): `direction = "down"` on `project` and `direction = "right"` on `deployment "prod"` decode into `ProjectDecl.Direction` / `EnvironmentDecl.Direction`, with `DirectionRange` pointing at the value; a project without the attribute decodes to `""` with a zero range.
- [X] T004 [P] In `internal/core/usecases/validate_render_attrs_test.go`, add cases: `direction = "up"` on the project gives one `invalid_attribute_value` error with summary `Invalid direction`, detail `"up" is not a valid direction. Allowed values: down, right.`, the attribute's range and no address; the same on `deployment "prod"` carries address `deployment.prod`; `"down"` and `"right"` give no diagnostic (contract L-5); and `direction = "down"` on a `deployment` block whose environment has no instances gives no diagnostic (spec, Edge Cases: no effect, no diagnostic).
- [X] T005 [P] In `internal/core/usecases/build_ir_deployment_test.go` (environment) and a new `internal/core/usecases/build_ir_test.go` (project), test that `Direction` is copied from the source model into `arch.Environment.Direction` and `arch.Project.Direction`, and that `""` stays `""`.
- [X] T006 [P] In `internal/adapters/hclsource/format_test.go`, add a case for FR-015 (contract L-6): formatting a file whose `project` block has `direction="down"` and whose `deployment "prod"` block has `direction="right"` keeps both attributes in the position the author wrote them and aligns their `=` with the other attributes of the block; formatting the result again changes nothing. No code change is expected (research R8): the test pins that behaviour.

### Implementation for the foundation

- [X] T007 [P] Add `Direction string` and `DirectionRange SourceRange` to `ProjectDecl` in `internal/core/entities/arch/source_model.go` (after `Outside`/`OutsideRange`) and to `EnvironmentDecl` in `internal/core/entities/arch/source_model_deployment.go` (after `Outside`/`OutsideRange`), with doc comments: the authored value, `""` when not set.
- [X] T008 [P] Add `Direction string` with tag `json:"direction,omitempty" toon:"direction,omitempty"` to `Project` in `internal/core/entities/arch/ir_element.go` (after `Outside`) and to `Environment` in `internal/core/entities/arch/ir_deployment.go` (after `Outside`). The IR stores the authored value, not the resolved one (data-model.md, IR).
- [X] T009 Add `{Name: "direction", Type: AttrString, Values: Directions, Note: "generated views: right by default for the landscape and deployment views, down for system and container views. Declared views keep their own"}` to the `project` entry and `{Name: "direction", Type: AttrString, Values: Directions, Note: "this environment's deployment view. Wins over the project value"}` to the `deployment` entry of `Language` in `internal/core/entities/arch/schemas.go`, keeping each block's attributes in alphabetical order (contract L-4).
- [X] T010 Decode the attribute: in `internal/adapters/hclsource/decode_project.go`, read `content.Attributes["direction"]` into `decl.Direction` and `decl.DirectionRange` as `outside` is read (line 63); in `internal/adapters/hclsource/decode_deployment.go`, add `case "direction":` to the attribute switch (line 40) setting `decl.Direction` and `decl.DirectionRange` (depends on T007, T009).
- [X] T011 [P] Copy the value into the IR: `Direction: model.Project.Direction` in `internal/core/usecases/build_ir.go` (next to `Outside`, line 33) and `Direction: d.Direction` in `internal/core/usecases/build_ir_deployment.go` (next to `Outside`, line 33) (depends on T007, T008).
- [X] T012 [P] In `internal/core/usecases/validate_render_attrs.go`, refuse a set value that fails `arch.ValidDirection` on the project (`invalidValue(model.Project.DirectionRange, "", "direction", v, arch.Directions)`) and on each environment (address `arch.NewEnvironmentAddress(env.Name)`), next to the `outside` checks in `invalidOutside` (depends on T007).

**Checkpoint**: `go test ./internal/core/entities/arch/ ./internal/adapters/hclsource/ ./internal/core/usecases/` passes; T002–T006 now pass.

---

## Phase 3: User Story 1 - Make the landscape and deployment diagrams readable (Priority: P1) 🎯 MVP

**Goal**: `direction = "down"` on the project lays out every generated view top to bottom.

**Independent Test**: Build `examples/microservices` with `direction = "down"` on the project: no
`wide_view` hint, and `direction: down` in `landscape.d2` and `deployment-prod.d2` (quickstart Q-1).

### Tests for User Story 1 (write first, must fail)

- [X] T013 [P] [US1] In `internal/core/usecases/resolve_views_test.go`, test that with `ir.Project.Direction = "down"` the landscape, every `system-<name>`, every `container-<name>` and every `deployment-<env>` view get `Direction == "down"`; that with `"right"` system and container views get `"right"`; that a declared view without its own `direction` stays `"down"` and one with `direction = "right"` stays `"right"` whatever the project sets; that a declared view named `landscape` (which replaces the generated landscape) keeps its own direction, `"down"` by default, even with project `"right"`; and that a view with steps is unchanged (contract L-2).
- [X] T014 [P] [US1] In `cmd/build_views_test.go`, add an end-to-end test on a temporary copy of `examples/microservices` with `direction = "down"` added to its project block (keep the example's `ayida_version = "~> 2.0"`, see Notes): `ayida build` reports no `wide_view`; `dist/diagrams/landscape.d2` and `dist/diagrams/deployment-prod.d2` contain `direction: down`; the `viewBox` width-to-height ratio of `dist/diagrams/landscape.svg` and `dist/diagrams/deployment-prod.svg` is below 1.5 (SC-001); and apart from the `direction:` line, the set of node and edge lines in both `.d2` files equals the set from the same copy built without the attribute (SC-002).

### Implementation for User Story 1

- [X] T015 [US1] In `derivedViews` in `internal/core/usecases/resolve_views.go`, set the landscape's direction to `cmp.Or(ir.Project.Direction, arch.DirRight)` (line 32), the system and container views' to `cmp.Or(ir.Project.Direction, arch.DirDown)` (line 43), and the deployment views' to `cmp.Or(ir.Project.Direction, arch.DirRight)` (line 59). Leave `addDeclaredViews` unchanged (research R2, FR-006).

**Checkpoint**: T013 and T014 pass. US1 is usable on its own.

---

## Phase 4: User Story 2 - Set the direction of one environment (Priority: P1)

**Goal**: `direction` on a `deployment` block wins for that environment's view only.

**Independent Test**: quickstart Q-2.

### Tests for User Story 2 (write first, must fail)

- [X] T016 [P] [US2] In `internal/core/usecases/resolve_views_test.go`, test that with no project value and `direction = "down"` on environment `prod`, only `deployment-prod` is `"down"` and every other generated view keeps its default; and that with project `"down"` and environment `dev` `"right"`, `deployment-dev` is `"right"` and every other generated view is `"down"` (FR-004).

### Implementation for User Story 2

- [X] T017 [US2] In `internal/core/usecases/resolve_views.go`, change the deployment views' direction to `cmp.Or(env.Direction, ir.Project.Direction, arch.DirRight)` (data-model.md, resolution rule) (depends on T015).

**Checkpoint**: T016 passes, and T013/T014 still pass.

---

## Phase 5: User Story 3 - Existing projects do not change (Priority: P1)

**Goal**: Without the attribute, every output is byte-identical (FR-007, SC-003).

**Independent Test**: quickstart Q-3 against the T001 baseline.

### Tests for User Story 3 (write first)

- [X] T018 [P] [US3] In `cmd/export_test.go`, test that the JSON and TOON export of a project without `direction` contains no `direction` key on the project or on any environment (contract E-1).

### Verification for User Story 3

- [X] T019 [US3] Run every golden test without `-update` (`go test ./cmd/ ./internal/adapters/...`) and confirm none fails and no file under `cmd/testdata/` or `internal/adapters/{d2,encoding,hclsource,html,markdown}/testdata/` changes (`git status --short`).
- [X] T020 [US3] Build the branch binary, repeat T001's runs for every project into `/tmp/ayida-025-after/`, and `diff -r` against `/tmp/ayida-025-baseline/`: expect no difference in `dist/`, export or validate output (depends on T001 and all implementation tasks merged so far).

**Checkpoint**: zero differences. A difference blocks the feature.

---

## Phase 6: User Story 4 - The hint names the fix (Priority: P2)

**Goal**: `wide_view` stops for author-set directions and names `direction = "down"` for generated
landscape and deployment views (contract [diagnostics.md](contracts/diagnostics.md)).

**Independent Test**: quickstart Q-5.

### Tests for User Story 4 (write first, must fail)

- [X] T021 [P] [US4] In `internal/core/usecases/wide_view_test.go`, add cases for H-1 and H-2: (a) a wide landscape with `model.Project.Direction` set gives no hint; (b) a wide `deployment-prod` gives no hint when the project or `deployment "prod"` sets `direction`; (c) a wide landscape without a direction gives the detail `View landscape <size>, too wide to read at page width. Set direction = "down" on the project to lay out the generated views from top to bottom.`; (d) a wide `deployment-prod` without a direction gives `View deployment-prod <size>, too wide to read at page width. Set direction = "down" on deployment "prod", or on the project for every generated view.` with `Address` `deployment.prod` and `Range` equal to the deployment block's `EnvironmentDecl.Range`; (e) a wide system or container view keeps today's text; (f) the declared-view cases are unchanged.
- [X] T022 [P] [US4] Update the expected hint texts in `internal/core/usecases/build_artifacts_test.go` (`TestBuildArtifactsWideViewHint`) and `cmd/mcp_build_test.go` (`TestMCPBuildWideViewHint`) where they pin the landscape or deployment advice, to the H-2 texts.

### Implementation for User Story 4

- [X] T023 [US4] In `internal/core/usecases/wide_view.go`, for a generated view: find the direction's source (deployment view: its `EnvironmentDecl.Direction`, found by `arch.NewEnvironmentAddress(name) == v.Subject`, then `model.Project.Direction`; other generated views: `model.Project.Direction`); return no hint when one is set; otherwise word the advice per contract H-2 (landscape, deployment with address and range, system/container unchanged). Put the advice in a helper so each function stays within the 60-line budget. Leave the declared-view branch unchanged.

**Checkpoint**: T021 and T022 pass. US1–US3 tests still pass.

---

## Phase 7: User Story 5 - Assistants and reviews see the attribute (Priority: P3)

**Goal**: MCP `apply_edit` and `schema`, `ayida diff` and the export handle the attribute
(contract [interfaces.md](contracts/interfaces.md)).

**Independent Test**: quickstart Q-7.

### Tests for User Story 5 (write first, must fail)

- [X] T024 [P] [US5] In `internal/core/entities/authoring/render_attrs_test.go`, test that `AllowedValues(TargetProject, "direction")` and `AllowedValues(TargetEnvironment, "direction")` return `["down", "right"]`, and that `checkEnum` refuses `"up"` on both targets.
- [X] T025 [P] [US5] In `internal/mcp/tools/apply_edit_test.go`, test `{"op": "update", "target": "project", "set": {"direction": "down"}}` writes `direction = "down"` into the project block; `{"op": "update", "target": "environment", "address": "deployment.prod", "set": {"direction": "right"}}` writes it into `deployment "prod"`; the value `"up"` is refused with the allowed values; `"clear": ["direction"]` removes it (contract M-1); and after the project edit, the MCP `build` tool writes `direction: down` into the landscape's `.d2` file (spec, US5 scenario 1: the next build uses it).
- [X] T026 [P] [US5] In `internal/mcp/tools/schema_test.go`, test that the `schema` tool's `project` and `deployment` blocks list `direction` with values `down`, `right` and the L-4 notes (contract M-2).
- [X] T027 [P] [US5] In `internal/core/usecases/diff_compare_logical_test.go` and `internal/core/usecases/diff_compare_deployment_test.go`, test that adding, changing and removing `direction` gives one `ClassAttributeChanged` change: family `project` for the project, family `environment` with address `deployment.prod` for a deployment, attribute `direction`, with the old and new values (contract D-1).
- [X] T028 [P] [US5] In `cmd/export_test.go`, test that a project with `direction = "down"` and `deployment "prod"` with `direction = "right"` exports `"direction": "down"` on `project` and `"direction": "right"` on that environment, and in `cmd/diff_export_test.go` that `ayida diff --from-export` against that export, after the project value changes to `"right"`, reports the attribute change (contract E-1, D-1).

### Implementation for User Story 5

- [X] T029 [US5] In `internal/core/entities/authoring/edit_schema.go`, add `"direction": ValueString` to `legalAttrs[TargetProject]` and `legalAttrs[TargetEnvironment]`; in `internal/core/entities/authoring/render_attrs.go`, add `"direction": Directions` to `enumAttrs[TargetProject]` and `enumAttrs[TargetEnvironment]`.
- [X] T030 [US5] Add `d.str("direction", o.Direction, n.Direction)` to the project comparison in `internal/core/usecases/diff_compare_logical.go` (next to `layout` and `outside`, line 34) and to the environment comparison in `internal/core/usecases/diff_compare_deployment.go` (next to `outside`, line 36).

**Checkpoint**: T024–T028 pass. The `schema` tool and the export need no further code: T009 and T008 cover them.

---

## Phase 8: Polish & Cross-Cutting Concerns

**Purpose**: Documentation, the decision record, and the full gates.

- [X] T031 [P] Update `docs/language.md`: add a `direction` row to the `project` attribute table (lines 52–59) and a prose paragraph after `outside` (scope, defaults, the `right` trade-off for system and container views); add a `deployment | direction` row next to `outside` (line 291), "wins over the project's `direction`"; rewrite the generated-direction sentences of the view section (lines 342–350) to name the project and deployment attribute; update the `wide_view` row of the diagnostics table (line 749) to the H-1/H-2 behaviour. Examples that are compiled or copied into tests keep `ayida_version = "~> 2.0"` (see Notes).
- [X] T032 [P] Update `docs/mcp-integration.md`: the `project` row of the `apply_edit` table (line 244) lists `direction` (`down`, `right`), and the `environment` row lists `direction` next to `outside`.
- [X] T033 [P] Write `docs/adr/0026-generated-view-direction.md`: context (issue #12, the losses of a declared view), decision (research R1, R2, R6), the trade-off of `"right"`, and its link to ADR-0022. Add a section "Constitution principle VI" that records why the clause "the previous shape MUST stay available on request" does not apply to contract H-4: the removed text is advice that is wrong for the landscape and deployment views (a declared view loses their system edges or deployment structure, spec Context), it carries no information about the model, and it is replaced by advice that works; the change is recorded here and in the changelog, as VI requires.
- [X] T034 [P] Add to `CHANGELOG.md` under `[Unreleased]` → `### Added`: the `direction` attribute on `project` and `deployment` for generated views, its precedence, and that the `wide_view` hint now names it and stops when the author sets it. Under `### Changed`: the `wide_view` hint for a generated landscape or deployment view no longer suggests a declared view of the same elements, because such a view loses the system edges or the deployment structure (ADR-0026).
- [X] T035 Run the gates from the repository root: `gofmt -l`, `go vet ./...`, `golangci-lint run ./...` (config `.golangci.yml`), `go run ./tools/archcheck` and `--rules=specs/009-constitution-compliance/contracts/structural-rules.yaml` (0 violations), `go test ./...`, `go test -race ./...`, and coverage of `internal/core/` above 80 % (`go test -coverprofile=coverage.txt ./internal/core/...`).
- [X] T036 Run `specs/025-generated-view-direction/quickstart.md` Q-1 to Q-7 with the branch binary and record the results in the PR description.

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: none. T001 must run before any code change, because it records the baseline.
- **Foundational (Phase 2)**: after Setup. Blocks every user story.
- **User Stories (Phases 3–7)**: after Foundational.
- **Polish (Phase 8)**: after the user stories that ship.

### User Story Dependencies

- **US1 (P1)**: after Foundational. No other story needed.
- **US2 (P1)**: after US1: T017 changes the deployment line that T015 writes.
- **US3 (P1)**: T018 any time after Foundational. T019/T020 verify the code of every story, so run
  them after the last implementation task, and again before the PR.
- **US4 (P2)**: after Foundational. Independent of US1/US2: the hint reads the source model.
- **US5 (P3)**: after Foundational. Independent of the other stories.

### Within Each User Story

- Tests first, and they must fail before the implementation starts.
- Entities before use cases before adapters and end-to-end tests.

### Parallel Opportunities

- Phase 2 tests T002–T006 are in five different files: all [P].
- Phase 2 implementation: T007 and T008 in parallel; T009 alone (shared `schemas.go`); then T010,
  T011, T012 (T011 and T012 in parallel, T010 after T009).
- After Phase 2, US4 (Phase 6) and US5 (Phase 7) can run in parallel with US1/US2: they touch
  different files.
- Within US5, the tests T024–T028 are in different files: all [P].
- Polish T031–T034 are in different files: all [P].

---

## Parallel Example: User Story 5

```bash
# The five test tasks touch five different files:
Task: "authoring enum tests in internal/core/entities/authoring/render_attrs_test.go"
Task: "apply_edit tests in internal/mcp/tools/apply_edit_test.go"
Task: "schema tool tests in internal/mcp/tools/schema_test.go"
Task: "diff tests in internal/core/usecases/diff_compare_logical_test.go and diff_compare_deployment_test.go"
Task: "export tests in cmd/export_test.go and cmd/diff_export_test.go"
```

---

## Implementation Strategy

### MVP First (User Story 1)

1. Phase 1: record the baseline (T001).
2. Phase 2: the foundation (T002–T012).
3. Phase 3: US1 (T013–T015).
4. **STOP and VALIDATE**: quickstart Q-1, and US3's T019 (golden tests unchanged).

### Incremental Delivery

1. Foundation → US1: projects can fix their landscape and deployment views.
2. + US2: per-environment control.
3. + US3 verification: byte-identity proven against the baseline.
4. + US4: the hint names the fix.
5. + US5: MCP, diff and export complete.
6. Polish: docs, ADR-0026, changelog, gates, quickstart.

---

## Notes

- [P] tasks touch different files and depend on no unfinished task.
- Never run a golden test with `-update` in this feature: any golden change breaks FR-007.
- Test fixtures and every example that a test copies or the `Validate Examples` CI job compiles keep `ayida_version = "~> 2.0"`. Until the 2.2.0 release prep raises `devBuildVersion` (`cmd/validate.go`), test and dev builds check constraints as 2.1.1 and would refuse `"~> 2.2"`. The `"~> 2.2"` in the contracts shows what users write after 2.2.0.
- Commit after each phase. Each checkpoint is a point where the branch builds and its tests pass.

## Implementation notes

- T024 and T029 ran in Phase 2, not in Phase 7. `TestLanguageParity`
  (`internal/core/usecases/naming_parity_test.go`) requires the edit schema to accept every
  attribute of the language table, so T009 fails without the `legalAttrs` change.
- T014 is in a new file, `cmd/build_direction_test.go`, not in `cmd/build_views_test.go`. The
  new file holds the example copy and the SVG ratio helpers that only this feature uses.
- T022 needed no change. `TestBuildArtifactsWideViewHint` and `TestMCPBuildWideViewHint` use a
  system view, whose advice does not change (H-2).
- The "next build uses it" part of T025 is `TestMCPBuildAfterDirectionEdit` in
  `cmd/mcp_build_test.go`. The MCP `build` tool needs the renderers that only `cmd` wires.
- T020: `dist/`, export and validate output are byte-identical for all 18 projects. The `build`
  console output differs only in the `wide_view` lines of the four projects with a wide landscape
  or deployment view: the new H-2 advice, and the deployment block's location, which also moves
  those lines to their place in source order.
