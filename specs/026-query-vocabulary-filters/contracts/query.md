# Contract: Vocabulary and Filters on `query`

**Feature**: `026-query-vocabulary-filters` | **Status**: normative.

Extends feature 023's contract Q-1 (`specs/023-v160-theming-mcp/contracts/query-and-diagnostics.md`).
The top-level command set is unchanged (`TestCommandSurface`). `ayida query` and the MCP `query`
tool give the same JSON for the same request.

## V-1 The vocabulary kind

| CLI | MCP `query` |
|---|---|
| `ayida query vocabulary` | `kind: "vocabulary"` |

It takes no address and no filter.

Encoded result (`--format json|toon`, MCP `format`):

```json
{
  "ok": true,
  "kind": "vocabulary",
  "vocabulary": {
    "elements": {
      "technology": [{"value": "Go package", "count": 7, "addresses": ["component.api_main", "…"]}, "…"],
      "owner":      [{"value": "platform", "count": 1, "addresses": ["…"]}],
      "shape":      ["…"],
      "tags":       ["…"]
    },
    "relationships": {
      "technology": ["…"],
      "tags":       ["…"]
    }
  },
  "revision": "r1-…"
}
```

- Each entry: `value`, `count`, `addresses` (the first 20 by address), and `more` (the number left
  out) when `count` is over 20.
- Entries within an attribute: by `count` descending, then by `value`.
- An attribute with no values is left out. `relationships` is left out when it has no attribute.
  `elements` is always present, and is `{}` for a project with no values.
- Element values come from people, systems, containers, components and externals. Relationship
  values come from `uses` blocks. Deployment nodes and instances are not covered.
- A tag counts once per element or relationship.

Text output (default on the CLI): one table, in the JSON order, without addresses.

```text
OF            ATTRIBUTE   VALUE                    COUNT
element       technology  Go package               7
relationship  tags        write                    2
```

## V-2 Filters on `elements` and `relationships`

| Filter | MCP argument | CLI flag | `elements` | `relationships` |
|---|---|---|---|---|
| Element kind (existing) | `element_kind` | `--kind` on `elements` | yes | no |
| Tag | `tag`: string or array | `--tag`, repeatable | yes | yes |
| Technology | `technology`: string or array | `--technology`, repeatable | yes | yes |
| Owner | `owner`: string or array | `--owner`, repeatable | yes | no |
| Inside a system or container | `parent`: address | `--parent <address>` | yes | yes |
| Relationship kind | `relationship_kind`: `sync`, `async`, `trigger` | `--kind` on `relationships` | no | yes |
| Crosses a system boundary | `crosses_systems`: boolean | `--crosses-systems` | no | yes |

Semantics:

- Matching is exact and case-sensitive.
- Several values in one filter match any of them. Different filters must all match.
- `tag` matches a row that has the tag among its tags.
- `parent` on `elements`: every element declared inside the parent at any depth, not the parent.
- `parent` on `relationships`: every relationship whose source or target is the parent or inside it.
- `relationship_kind: "sync"` matches relationships that declare no kind.
- `crosses_systems: true`: both ends belong to a system, and the systems differ. A relationship to or
  from a person or an external never matches. `crosses_systems: false` is the same as leaving it out.
- Rows, columns, encoded fields and sort order are those of Q-1. A filter that matches nothing gives
  `ok: true` and an empty list.

## V-3 Refusals

Every refusal is `ok: false` with `error` (`reason`, `detail`, and `suggestions` where noted). On the
CLI it is exit code 1 with the detail on stderr, as for other query refusals.

| Request | `reason` | `detail` names |
|---|---|---|
| A filter on a kind it does not apply to (`owner` on `relationships`, `tag` on `dependents`, `element_kind` on `relationships`) | `invalid_query` | the filter and the kinds it applies to |
| An empty string, an empty array, or an empty item in `tag`, `technology` or `owner` | `invalid_query` | the filter |
| `relationship_kind` other than `sync`, `async`, `trigger` | `invalid_query` | the three values |
| `parent` not declared | `not_found` | the address; `suggestions` holds up to three near addresses |
| `parent` that is a person, an external or a component | `invalid_query` | that a parent must be a system or a container |
| An argument the tool does not declare (issue #22) | JSON-RPC `-32602` | the argument and the accepted arguments |

`element_kind` on a kind other than `elements` was ignored before this feature and is refused now.

## V-4 MCP handshake

The server's `instructions` add one sentence, and stay under 80 words:

> Before adding elements, call `query` with kind `vocabulary` and reuse the technology, tag and
> owner values it lists.

## V-5 Stability

Every request that uses neither `kind: "vocabulary"` nor a new filter gives byte-identical output,
text and encoded, on the CLI and through MCP.
