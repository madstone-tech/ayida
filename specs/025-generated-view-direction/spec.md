# Feature Specification: Direction of Generated Views

**Feature Branch**: `025-generated-view-direction`

**Created**: 2026-12-01

**Status**: Draft

**Input**: User description: "Start from issue #12 (Let a project set the layout direction of generated views, landscape and deployment). Use a single direction attribute."

## Clarifications

### Session 2026-12-01

- Q: One `direction` attribute for all generated views, or separate attributes for the landscape and
  the deployment views (`landscape_direction`, `deployment_direction`)? → A: One attribute,
  `direction`, on the `project` block and on the `deployment` block, in the same way as `layout` and
  `outside`. The trade-off: `direction = "right"` on the project also turns the generated system and
  container views, which are `down` by default.

### Amendment 2026-12-01 (plan, research R3)

- FR-014 and one assumption said that the export carries no rendering attributes. That is wrong:
  the export carries `layout` and `outside` on the project and on environments when they are set,
  at `schemaVersion` 1. `ayida diff --from-export` also needs the value in the export (FR-013).
  FR-014 now requires `direction` in the export when it is set, and its absence when it is not.

## Context

ayida generates a landscape view, one view per system, one view per container and one view per
deployment environment. The landscape and deployment views are always laid out `right`. On a model
with a chain of systems they become long, thin strips. The `microservices` example in 2.1.1 renders
the landscape at 5,129 × 584 px (ratio 8.8) and `deployment-prod` at 5,182 × 1,264 px (ratio 4.1).
At page width the labels cannot be read, and `ayida build` reports `wide_view` for both.

No current setting fixes these two views without loss (verified on 2.1.1 for issue #12):

- `layout = "dagre"` on the project makes them wider: 6,837 × 677 and 9,153 × 1,774.
- A declared view of the systems that excludes their containers loses every system-to-system edge,
  because the model declares its relationships on containers and components.
- A declared view of the systems without excludes draws every container: a container diagram, not a
  landscape.
- A declared view cannot show a deployment: the `view` block selects logical elements only.
- A declared view that takes a generated name replaces that view and raises `view_shadowed`, so
  `ayida validate --strict` fails.

The same two views drawn `down` measure 1,587 × 2,314 (landscape) and 2,490 × 2,962
(`deployment-prod`), and neither gets a `wide_view` hint.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Make the landscape and deployment diagrams readable (Priority: P1)

An architect has a model with a chain of systems. The generated landscape and deployment diagrams
are too wide to read. The architect sets `direction = "down"` on the `project` block and builds
again. Both diagrams are now laid out top to bottom, keep everything they showed, and fit the page.

**Why this priority**: This is the problem in issue #12. Today no setting fixes these views without
losing content.

**Independent Test**: Build the `microservices` example with `direction = "down"` on its project.
Compare the landscape and `deployment-prod` diagrams with the 2.1.1 output.

**Acceptance Scenarios**:

1. **Given** the `microservices` example with `direction = "down"` on the project, **When** the user
   runs `ayida build`, **Then** the landscape and `deployment-prod` diagrams are laid out top to
   bottom, and neither diagram gets a `wide_view` hint.
2. **Given** the same build, **When** the user compares the landscape and deployment diagrams with
   the 2.1.1 output, **Then** they show the same elements, instances, relationships and labels. Only
   the layout changes.
3. **Given** the same build, **When** the user opens a generated system or container view, **Then**
   it is unchanged, because those views are already laid out `down`.

---

### User Story 2 - Set the direction of one environment (Priority: P1)

An architect has several environments. One of them has a wide deployment diagram. The architect
sets `direction` on that `deployment` block. Only that environment's diagram changes.

**Why this priority**: Deployment views differ in shape from environment to environment. The
`outside` attribute already works this way, and users expect the same precedence.

**Independent Test**: Set `direction = "down"` on one `deployment` block of a project with two
environments. Build, and compare both deployment diagrams with the build before the change.

**Acceptance Scenarios**:

1. **Given** a project without `direction` and a `deployment "prod"` block with
   `direction = "down"`, **When** the user builds, **Then** `deployment-prod` is laid out down, and
   every other generated view keeps its default direction.
2. **Given** a project with `direction = "down"` and a `deployment "dev"` block with
   `direction = "right"`, **When** the user builds, **Then** `deployment-dev` is laid out right, and
   every other generated view is laid out down.

---

### User Story 3 - Existing projects do not change (Priority: P1)

A team upgrades ayida and does not use the new attribute. Their generated output must not change,
so that committed diagrams and sites do not show a diff.

**Why this priority**: Byte-identical output is a promise of ayida (generated files can be
committed). A new attribute must not break it for the projects that do not use it.

**Independent Test**: Build every example and test project with and without this feature, and
compare the output byte for byte.

**Acceptance Scenarios**:

1. **Given** any project without `direction` on `project` or `deployment`, **When** the user builds
   with this feature, **Then** every generated file is byte-identical to the output without it.
2. **Given** the same project, **When** the user runs `ayida validate` or `ayida export`, **Then**
   the result is identical to the result without this feature.

---

### User Story 4 - The hint names the fix (Priority: P2)

An architect sees a `wide_view` hint for a generated landscape or deployment view. The hint tells
them the setting that fixes it, so they do not need the documentation.

**Why this priority**: Today the hint suggests a declared view of the same elements, which loses
content for these two views (see Context). A hint that points to a fix that does not work wastes
the user's time.

**Independent Test**: Build the `microservices` example without `direction` and read the two
`wide_view` hints.

**Acceptance Scenarios**:

1. **Given** a generated landscape view that is too wide, **When** the user builds, **Then** the
   hint names `direction = "down"` on the project as the fix.
2. **Given** a generated deployment view that is too wide, **When** the user builds, **Then** the
   hint names `direction = "down"` on its `deployment` block, or on the project, as the fix.
3. **Given** a project or deployment that sets `direction`, **When** a generated view that it
   applies to is still too wide, **Then** there is no `wide_view` hint for that view, because the
   author chose the direction.

---

### User Story 5 - Assistants and reviews see the attribute (Priority: P3)

An assistant edits the architecture through MCP, and a reviewer reads `ayida diff`. Both must handle
the new attribute like the other rendering attributes.

**Why this priority**: The MCP tools and the semantic diff already cover `layout` and `outside`.
An attribute they cannot set or show would be a gap.

**Independent Test**: Set `direction` with MCP `apply_edit` on a `project` and on an
`environment`. Commit, change the value, and run `ayida diff`.

**Acceptance Scenarios**:

1. **Given** an MCP client, **When** it calls `apply_edit` to set `direction` on the `project`
   target or on an `environment` target, **Then** the source file gets the attribute and the next
   build uses it.
2. **Given** an MCP client, **When** it calls the `schema` tool, **Then** the `project` and
   `deployment` blocks list `direction`, with its values and with the precedence of the deployment
   value.
3. **Given** a commit that changes `direction` on the project or on a deployment, **When** the user
   runs `ayida diff`, **Then** the result lists an attribute change of `direction` on the project or
   on that environment.

### Edge Cases

- A value other than `down` or `right` gives the `invalid_attribute_value` error, as for `layout`
  and `outside`. The message names the two values.
- A declared view without its own `direction` stays `down`. The project's `direction` applies to
  generated views only.
- A declared view's own `direction` always wins.
- Views with steps (dynamic views) do not use `direction`, so the attribute does not change them.
- A declared view that takes a generated name replaces that view, as today. The replaced view's
  `direction` comes from the declared view.
- `direction = "right"` on the project also lays out the generated system and container views
  `right`. They can then become wide. The `wide_view` hint does not appear for them, because the
  author set the direction (User Story 4, scenario 3).
- A `deployment` block whose environment has no instances produces no deployment view. Its
  `direction` then has no effect and no diagnostic.
- `direction` on a `deployment` block equal to the project value changes nothing and is valid.
- `ayida serve` picks up a change of `direction` on the next rebuild, like any other source change.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The `project` block MUST accept an optional `direction` attribute with the value
  `"down"` or `"right"`.
- **FR-002**: The `deployment` block MUST accept an optional `direction` attribute with the value
  `"down"` or `"right"`.
- **FR-003**: When the project sets `direction`, every generated view (the landscape, each system
  view, each container view and each deployment view) MUST use that direction.
- **FR-004**: When a `deployment` block sets `direction`, the generated view of that environment
  MUST use it, whatever the project sets.
- **FR-005**: When neither the project nor the deployment sets `direction`, every generated view
  MUST keep its current default: `right` for the landscape and deployment views, `down` for system
  and container views.
- **FR-006**: Declared views MUST NOT take the project's or a deployment's `direction`. A declared
  view uses its own `direction`, or `down` when it sets none.
- **FR-007**: A project that sets `direction` on neither `project` nor `deployment` MUST produce
  output byte-identical to the output without this feature, for every format that `ayida build`
  writes.
- **FR-008**: A value other than `"down"` or `"right"` MUST give the `invalid_attribute_value`
  error, with the attribute, its location and the two accepted values.
- **FR-009**: A generated view whose direction comes from the project or from its deployment MUST
  NOT get a `wide_view` hint, as a declared view that sets its own direction does not.
- **FR-010**: The `wide_view` hint for a generated landscape view with the default direction MUST
  name `direction = "down"` on the project as the fix. For a generated deployment view with the
  default direction, it MUST name `direction = "down"` on its `deployment` block or on the project.
- **FR-011**: MCP `apply_edit` MUST accept `direction` on the `project` target and on the
  `environment` target, and MUST refuse a value other than `"down"` or `"right"`.
- **FR-012**: The MCP `schema` tool output MUST list `direction` on the `project` and `deployment`
  blocks, with the accepted values and the precedence of the deployment value.
- **FR-013**: `ayida diff` and the MCP `diff` tool MUST report a change of `direction` on the
  project or on a deployment as an attribute change, as they do for `layout` and `outside`.
- **FR-014**: `ayida export` MUST include `direction` on the project and on each environment when it
  is set, and leave it out when it is not, as it does for `layout` and `outside`. The export schema
  version does not change.
- **FR-015**: `ayida fmt` MUST keep `direction` on `project` and `deployment` blocks and format it
  as it formats the other attributes.
- **FR-016**: The language reference MUST document `direction` on `project` and `deployment`: the
  values, the views it applies to, the precedence, and the trade-off of `"right"` for system and
  container views. The description of the `wide_view` hint MUST name the new fix.

### Key Entities

- **Project direction**: an optional layout direction (`down` or `right`) on the `project` block.
  It applies to every generated view.
- **Deployment direction**: an optional layout direction (`down` or `right`) on a `deployment`
  block. It applies to the generated view of that environment, and wins over the project direction.
- **Generated view**: a view that ayida produces without a `view` block: the landscape,
  `system-<name>`, `container-<name>` and `deployment-<environment>`. Its direction comes from the
  deployment (deployment views only), then the project, then the default of its kind.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: With `direction = "down"` on the project, the `microservices` example's landscape and
  `deployment-prod` diagrams each have a width-to-height ratio below 1.5. Neither gets a `wide_view`
  hint. In 2.1.1 (D2 0.7.1) the ratios are 8.8 and 4.1. On D2 0.10.1 they are 8.8 and 4.2
  (research R9).
- **SC-002**: In the same build, the landscape and deployment diagrams show the same elements,
  instances, relationships and labels as in 2.1.1.
- **SC-003**: Every example and test project that does not use the attribute builds output
  byte-identical to the output without this feature: 0 changed files.
- **SC-004**: A user fixes a wide generated landscape or deployment view with one line of source,
  and without a declared view.
- **SC-005**: Each `wide_view` hint for a generated landscape or deployment view names a fix that
  removes the hint when the user applies it.
- **SC-006**: An assistant sets, reads and reviews the attribute through MCP (`apply_edit`,
  `schema`, `diff`) with no other tool.

## Assumptions

- The attribute takes the same two values as the `view` block's `direction`. No other direction
  (`up`, `left`) is in scope.
- Views with steps keep their own layout rules. The attribute does not apply to them, as the view
  block's `direction` does not.
- The precedence matches `outside` (ADR-0022): the deployment value wins over the project value.
- The export carries `direction` in the same way as `layout` and `outside`: only when it is set.
  So the export of a project without it does not change, and the schema version stays 1.
- The change is additive and goes into a minor release (2.2.0). Projects that use it set
  `ayida_version = "~> 2.2"`.
- The `layout` attribute keeps its rules. In particular, the project's `layout` still does not
  suppress the `wide_view` hint.
