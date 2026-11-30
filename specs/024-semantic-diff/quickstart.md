# Quickstart: Validate the Semantic Diff

**Feature**: [spec.md](spec.md) | **Contracts**: [contracts/](contracts/)

These steps prove the feature end to end on a development machine. Each step
names the requirement or success criterion that it checks.

## Prerequisites

- A build of this branch: `task build` (writes `./ayida`).
- A `git` program for the manual steps only. The automated tests create their
  repositories with go-git (research R12).

## 1. Automated checks

```bash
go test ./internal/core/usecases/ -run 'Compare|Change|Rename|Diff|Changelog|Query'
go test ./internal/adapters/gitrepo/... ./internal/adapters/hclsource/...
go test ./cmd/ -run 'Diff|Changelog|CommandSurface|MCPToolSet'
task lint && task audit-constitution
```

Expected: all pass. `cmd/diff_scenarios_test.go` covers the five roadmap
scenarios (SC-001) and the formatting-only fixtures (SC-002). The determinism
test runs each format ten times and compares bytes (SC-003).

## 2. Scenario walk-through (manual)

```bash
WORK=$(mktemp -d) && cp -R examples/microservices "$WORK/m" && cd "$WORK/m"
git init -q && git add . && git commit -qm base
```

| Step | Edit, then run `ayida diff` | Expected (contract) |
|---|---|---|
| Format only | `ayida fmt` after you add blank lines and move a block to another file | `No architecture changes.` (FR-007, SC-002) |
| Attribute | Change one container's `technology` | One `~` line with `technology: "<old>" -> "<new>"` and a `!` blast radius line (FR-006, FR-009) |
| Rename with `moved` | Run the MCP `move` tool, or rename by hand and add a `moved` block | One `=` line `<old> -> <new>`. No `+` or `-` line for its relationships (FR-002, FR-003) |
| Rename without `moved` | Rename by hand, no `moved` block | One `+` and one `-` line (spec scenario 1.2), plus one change for each reference to the element: `>` for a relationship target, `~` with `of:` for an instance |
| Rewire | Change one `uses` block's `target` | One `>` line with `target:` (FR-004) |
| Parent move | Change a container's `system` | One `~` line with `system:` (FR-008) |
| Binding | Change one instance's binding address | One `@` line with `binding:` (FR-004) |

Commit the edits and run `ayida diff HEAD~1..HEAD`. Expected: the same lines,
with both short hashes in the header (FR-012).

## 3. Other inputs

```bash
ayida export --format json --out /tmp/base.json      # before an edit
ayida diff --from-export /tmp/base.json             # same changes as the diff against HEAD (US3)
ayida diff --from-export /tmp/base.json HEAD        # exit 1: range with --from-export (FR-016)
ayida diff v9.9                                     # exit 1: revision "v9.9" not found (FR-017)
ayida -p "$WORK/m" diff                             # from another directory: same result (FR-015)
ayida changelog HEAD~1..HEAD > /tmp/changes.md      # markdown per contracts/changelog.md (US4)
ayida diff --format json HEAD~1..HEAD | jq .counts  # all six keys (D-2 rule 2)
```

## 4. Container image without `git` (SC-005)

```bash
docker build -t ayida:dev .
docker run --rm -v "$WORK/m:/workspace" ayida:dev diff HEAD~1..HEAD
```

Expected: the same output as step 2. The image is distroless and has no `git`.

## 5. MCP

Start `ayida mcp` in `$WORK/m` from an MCP client, edit one attribute with
`apply_edit`, then call `diff` with no arguments. Expected: a TOON result with
`counts` before `changes`, and one `attribute_changed` row (contracts/mcp.md
M-2). Call it again with `format: "json"` and `detail: "full"`. Expected: the
shape of contracts/diff-result.md.

## 6. Performance (SC-004)

```bash
go test ./cmd/ -run TestPerformanceDiff -v
```

Expected: a diff between two commits of the 1,000-element `genfixture` model,
with every tenth element changed, logs under 5 s. A second case changes every
element, to exercise the blast radius worst case (research R8).
