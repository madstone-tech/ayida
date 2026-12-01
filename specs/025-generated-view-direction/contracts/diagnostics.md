# Contract: the `wide_view` hint (amends contract R-2 of feature 018)

Covers FR-009 and FR-010. The thresholds do not change: at least 3,000 px wide and 2.5 times wider
than tall, information severity, `ayida build` and MCP `build` only.

## H-1. When a generated view gets no hint

A generated view gets no hint when its direction was set by the author:

| View | Suppressed when |
|---|---|
| `landscape`, `system-<name>`, `container-<name>` | the project sets `direction` |
| `deployment-<env>` | the project or `deployment "<env>"` sets `direction` |

This matches a declared view that sets its own `direction` or `layout`. The project's `layout` still
does not suppress the hint (unchanged).

## H-2. Advice for a generated view that gets the hint

`<size>` is today's text, for example `renders 5129 × 584 px (ratio 8.8)`.

**Landscape** (default `right`):

```text
View landscape <size>, too wide to read at page width. Set direction = "down" on the project to
lay out the generated views from top to bottom.
```

**Deployment view** (default `right`), with `Address` = `deployment.<env>` and `Range` = the
`deployment` block:

```text
View deployment-<env> <size>, too wide to read at page width. Set direction = "down" on
deployment "<env>", or on the project for every generated view.
```

**System and container views** (default `down`): today's text does not change. `direction` cannot
be the advice, because `down` is already their default:

```text
View <id> <size>, too wide to read at page width. The project uses the default layout, elk. Set
layout = "dagre" on the project to try the other engine, or declare a view of these elements and
give it a direction.
```

(With a project `layout`, the existing "The project already sets layout = …" variant stays.)

## H-3. Declared views

No change: `Try direction = "right" or layout = "dagre" on the view.`, and no hint when the view
sets its own `direction` or `layout`.

## H-4. Removed advice

The landscape and deployment hints no longer suggest a declared view of the same elements. For
these two views it loses content (spec, Context): system edges, or the deployment structure.

This change does not remove information from an output, so constitution principle VI does not
require the old text on request. The removed text was advice, not data about the model, and the
new advice works where the old advice loses content. ADR-0026 and the changelog record the change,
as principle VI requires for a behaviour change.
