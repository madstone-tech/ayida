# Quickstart: validate the direction of generated views

Run from the repository root, with a binary built from this branch:

```bash
go build -o /tmp/ayida .
```

Each scenario names the requirement it proves. The expected texts are in
[contracts/](contracts/).

## Q-1. The landscape and deployment views become readable (US1, SC-001, SC-002)

```bash
P=$(mktemp -d) && cp -R examples/microservices/. $P/
/tmp/ayida -p $P build | grep -c "View renders wide"          # before: 2
```

Add `direction = "down"` to the `project` block in `$P/main.ayida.hcl`, then:

```bash
/tmp/ayida -p $P build | grep -c "View renders wide"          # expect 0
grep -m1 "^direction:" $P/dist/diagrams/landscape.d2 $P/dist/diagrams/deployment-prod.d2
                                                              # expect: direction: down (both)
```

Expected: the landscape is about 1,585 × 2,314 and `deployment-prod` about 2,588 × 2,752 (research
R9), both with a ratio below 1.5. Every node and edge of the `right` build is still in the `.d2`
files: only the `direction:` line differs (`diff` the two builds' `.d2` files).

## Q-2. One environment wins over the project (US2)

Set `direction = "down"` on the project and `direction = "right"` on `deployment "prod"`. Build.

Expected: `deployment-prod.d2` has `direction: right`. `landscape.d2` and every `system-*.d2` have
`direction: down`.

## Q-3. Existing projects do not change (US3, FR-007, SC-003)

```bash
for p in examples/*/ testdata/projects/*/; do
  /tmp/ayida-main -p $p export --format json > /tmp/a.json   # binary built from main
  /tmp/ayida      -p $p export --format json > /tmp/b.json
  cmp -s /tmp/a.json /tmp/b.json || echo "export changed: $p"
done
```

Then build each project with both binaries into separate directories and `diff -r` them. Expected:
no output. The golden tests (`go test ./cmd/ ./internal/adapters/...`) pass without `-update`.

## Q-4. An invalid value is an error (FR-008)

Set `direction = "up"` on the project. Expected: `ayida validate` exits 1 with
`Invalid direction` / `"up" is not a valid direction. Allowed values: down, right.`
(contract [L-5](contracts/language.md)). On a `deployment` block the diagnostic names
`deployment.<name>`.

## Q-5. The hint names the fix, and goes away when the author chooses (US4)

Without the attribute, `ayida build` on `examples/microservices` gives the landscape and deployment
hints of contract [H-2](contracts/diagnostics.md). With `direction = "right"` on the project (the
same drawing as today), it gives no `wide_view` hint at all (H-1).

## Q-6. Declared views keep their own direction (FR-006)

On a project with a declared view and no `direction` in it, set `direction = "right"` on the
project. Expected: the declared view's `.d2` still has `direction: down`.

## Q-7. Assistants and reviews (US5)

- MCP `apply_edit` with `{"op": "update", "target": "project", "set": {"direction": "down"}}`
  writes `direction = "down"` into the project block. The value `"up"` is refused
  (contract [M-1](contracts/interfaces.md)).
- MCP `schema` with `block: "project"` lists `direction` with `down`, `right` and its note (M-2).
- In a git repository: commit, change `direction` on `deployment "prod"`, then run `ayida diff`.
  Expected: one attribute change on `deployment.prod`, attribute `direction` (D-1).
- `ayida export` of the project with the attribute has `"direction": "down"` in `project` (E-1).
  `ayida diff --from-export <that file>` after you change the value reports the same change.
