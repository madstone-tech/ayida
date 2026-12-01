# ADR-0026: Direction of generated views

**Status:** Accepted
**Date:** 2026-12-01
**Feature:** [025-generated-view-direction](../../specs/025-generated-view-direction/spec.md)
**Contracts:** [contracts/language.md](../../specs/025-generated-view-direction/contracts/language.md),
[contracts/diagnostics.md](../../specs/025-generated-view-direction/contracts/diagnostics.md)
**Research:** [research.md](../../specs/025-generated-view-direction/research.md) (R1, R2, R6, R9)
**Related:** [ADR-0022](0022-readable-defaults.md) (readable defaults, the `outside` precedence,
the wide-view hint)

## Context

Issue #12: ayida lays out the generated landscape and deployment views from left to right. On a
model with many systems, or with several nodes in a deployment, these views become long ribbons
that are too small to read at page width. In the `microservices` example, the landscape renders at
5,129 × 584 px (ratio 8.8) and `deployment-prod` at 5,222 × 1,249 px (ratio 4.2).

The `wide_view` hint told the author to declare a view of the same elements and give it a
direction. For these two views, that advice loses content. A declared view does not draw the
relationships between systems that the landscape draws, and it does not draw the nodes and the
placement of a deployment view. The author had no setting that changes a generated view.

## Decision

1. **One attribute, `direction` (`"down"` or `"right"`), on the `project` and `deployment`
   blocks** (R1). The project value applies to every generated view: the landscape, the system and
   container views, and the deployment views. A `deployment` block's value applies to the view of
   that environment and wins over the project value. This is the precedence that `layout` and
   `outside` already use (ADR-0022).
2. **Declared views never take the value.** A declared view has its own `direction`, `down` by
   default. If it took the project value, a project that sets `"right"` would turn its declared
   views sideways, without any change in their blocks.
3. **The defaults do not change** (R2). `derivedViews` resolves each generated view's direction
   with `cmp.Or`: the deployment value, then the project value, then today's default (`right` for
   the landscape and deployment views, `down` for system and container views). Without the
   attribute, each chain returns today's value, so every diagram, page and export stays
   byte-identical.
4. **The IR and the export carry the authored value** (`direction`, omitted when not set), so
   `ayida diff --from-export` sees a change of it. The export schema version stays 1.
5. **The `wide_view` hint follows the attribute** (R6). A generated view whose direction the author
   set gets no hint, as a declared view that sets its own direction gets none. For a wide landscape,
   the hint says to set `direction = "down"` on the project. For a wide deployment view, it says to
   set it on the `deployment` block or on the project, and it points at the deployment block. The
   advice for system and container views does not change, because `down` is already their default.

With `direction = "down"`, the `microservices` landscape renders at 1,585 × 2,314 px (ratio 0.68)
and `deployment-prod` at 2,588 × 2,752 px (ratio 0.94). Neither gets a hint (R9).

## Constitution principle VI

Principle VI says that a new default that removes information from an existing output is a
behavior change. The change must be recorded in an ADR and the changelog, and the previous shape
must stay available on request.

The new hint text removes the advice to declare a view, for the landscape and deployment views
only (contract H-4). This ADR and the changelog record that change. The clause about the previous
shape does not apply, for these reasons:

- The removed text is advice, not data about the model.
- The advice is wrong for these two views: the declared view it suggests loses the system edges or
  the deployment structure.
- The new advice gives a fix that keeps all the content.

## Consequences

**Positive:**
- One line of source makes the landscape and the deployment views readable, with all their content.
- An assistant can set and clear the attribute with MCP `apply_edit`, and the `schema` tool lists
  its values and its scope.
- Projects that do not set the attribute build the same output as before.

**Negative:**
- `direction = "right"` on the project also turns the system and container views sideways, and
  they can then render wide. The attribute has one value for all generated views (R1), so an
  author who wants only the landscape from left to right keeps the default instead.
- The text of the `wide_view` hint changes for wide landscape and deployment views. A script that
  matches the old text must change.

**Mitigations:**
- The language reference and the `schema` tool note state which views the value changes, and the
  `"right"` trade-off.
- The hint is information severity, and `ignore_warnings` or `--ignore wide_view` removes it.
