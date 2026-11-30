# ayida Roadmap

## Vision

One authored source for a software architecture, compiled like code: reviewed in pull requests,
diffed between revisions, checked against what is actually deployed, and readable by people and
assistants alike.

The detailed plan, with the specification seed for each stage, is
[specs/012-v1-architecture-dsl/roadmap.md](../specs/012-v1-architecture-dsl/roadmap.md).

---

## Shipped

| Stage | Feature | Delivers |
|---|---|---|
| Compiler core | [013](../specs/013-hcl-compiler-core/) | The HCL language, `validate`, `fmt`, `export` (JSON and TOON), byte-stable output |
| Renderers | [014](../specs/014-viewmodel-renderers/) | `build` and `serve`: D2, SVG, markdown and a site; automatic and declared views; theme overrides |
| Assistants | [015](../specs/015-mcp-hcl-authoring/) | MCP tools (`describe`, `query`, `validate`, `apply_edit`, `move`), `ayida query`, the `moved` block |
| Rendering fidelity | [016](../specs/016-rendering-fidelity/) | `title`, `shape`, relationship `kind` and `tags`, view `direction`, and the opt-in ELK `layout` |
| MCP and validation ergonomics | [017](../specs/017-mcp-validation-ergonomics/) | The `schema`, `build` and `fmt` MCP tools; starting a project from an empty directory; `planned` instances, `ignore_warnings`, `validate --summary`; compact MCP diagnostics |
| Language polish | [018](../specs/018-language-polish/) | `title`, `technology`, `description` and `tags` on deployment nodes; `instance.technology`; view `title` and `description`; `docs` paths from the declaring file; information diagnostics and the `wide_view` hint |
| Dynamic views | [019](../specs/019-dynamic-views/) | `step` blocks in a `view`, checked against the declared relationships, drawn as numbered edges or a sequence diagram; `apply_edit` steps and `query flows` |
| Diagram look | [020](../specs/020-diagram-look/) | Rounded element cards with Lucide icons, a bold name over a `KIND · Technology` line and the description, and the Signal Blue palette with neutral edges |

---

## Planned

### Semantic diff

`ayida diff <revA>..<revB>` compiles two revisions and compares them by address, so a change reads as
*added*, *removed*, *renamed* (through `moved`), *rewired*, *attribute changed* or *rebound*, with a
blast radius for each. `ayida changelog` renders the same diff as markdown, and a `diff` MCP tool
exposes it to assistants.

### Observation adapters

One adapter interface over Terraform state and plan JSON and CloudFormation (which covers CDK):

- `ayida import` proposes HCL, with bindings filled in, from what is deployed. It always writes a
  new file and never merges over existing source.
- `ayida reconcile --deployment <name>` compares the bindings against what is observed and reports
  undocumented, phantom, drifted and ambiguous resources, with a coverage percentage that CI can
  gate on. The `reconcile` block's `ignore` patterns keep the noise down.

### Policy engine

`policy` blocks with element rules (`require`, `deny`) and path rules (`deny_path`,
`require_path`), evaluated inside `ayida validate` under the same severities and exit codes, with
SARIF output for code scanning. Resource-level configuration checks stay with tools such as
Checkov; `ayida export --format json | conftest test -` already covers custom Rego.

---

## Under consideration

These are not scheduled yet:

- **Reusable instance sets**, so that environments sharing the same instances are not typed twice.
- **A vendor-neutral element role**, such as object storage, queue, cache or relational database,
  kept apart from the free-text `technology`. A fixed list of roles gives the observation adapters
  a table from resource types to roles, lets policy rules match a role instead of a string, maps to
  CALM node types, and selects icons without a hand-picked `shape`. The attribute needs a name
  other than `kind`, which elements and relationships already use.
- **Step-by-step playback of dynamic views in the site**: one highlighted edge and its step text at
  a time, drawn over the existing SVG, so the exported diagrams stay byte-stable.

Ideas and votes are welcome in
[GitHub Discussions](https://github.com/madstone-tech/ayida/discussions).
