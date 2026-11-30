# CLI Reference

Complete reference for all `ayida` commands and flags.

The commands are `validate`, `fmt`, `query`, `export`, `diff`, `changelog`, `build`, `serve`, `mcp`,
`version` and `completion`. Live rebuilding is part of `serve`; there is no separate watch command.

**Exit codes**, for every command: `0` success; `1` errors; `2` warnings when `--strict` is
given.

## Global Flags

| Flag | Description |
|------|-------------|
| `--project, -p` | Project root to discover `*.ayida.hcl` files beneath (default `.`) |
| `--help, -h` | Show help for any command |
| `--version` | Show the ayida version |

---

## ayida validate

Compile the architecture and report every problem found in one run, each with file, line and
column.

```bash
ayida validate [--strict] [--format text|json] [--summary] [--severity error|warning] [--ignore CODE]
```

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--strict` | bool | `false` | Exit `2` when warnings are present |
| `--format` | string | `text` | `text` renders source snippets; `json` emits the diagnostics contract |
| `--summary` | bool | `false` | One line per diagnostic code: severity, count and up to 20 addresses. With `--format json`, the groups as JSON on stdout |
| `--severity` | string | | `error` shows errors only; `warning` shows errors and warnings, not information. The exit code is unchanged |
| `--ignore` | list | | Warning and information codes to leave out, comma-separated or repeated, on top of the project's `ignore_warnings`. Ignored warnings do not count for `--strict`. An error code or an unknown code exits `1` and lists the codes that can be ignored |

Diagnostics come in three severities: errors (exit `1`), warnings (exit `2` under `--strict`) and
information (`Info:`), which is advice and never changes an exit code. The summary line adds
`, N info` when there is any, for example `0 errors, 0 warnings, 7 info`.

```bash
ayida validate
ayida validate --strict
ayida validate --format json | jq .
ayida validate --summary
ayida validate --strict --ignore missing_docs
```

### In CI

```yaml
# .github/workflows/architecture.yml
name: Architecture
on: [push, pull_request]
jobs:
  check:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
      - uses: actions/setup-go@v7
        with:
          go-version: '1.27'
      - run: go install github.com/madstone-tech/ayida/v2@v2.1.0
      - run: ayida fmt --check
      - run: ayida validate --strict
```

The [CI/CD guide](guides/ci-cd-integration.md) adds building and publishing the site, the
container image, and GitLab.

---

## ayida fmt

Rewrite every `*.ayida.hcl` file in canonical form, preserving comments and declaration order.

```bash
ayida fmt [--check]
```

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--check` | bool | `false` | Write nothing; list non-canonical files and exit `1` (for CI) |

---

## ayida build

Render diagrams, markdown and a browsable site from the architecture.

```bash
ayida build [--format d2,svg,md,html] [--out DIR] [--strict] [--ignore CODE]
```

**Flags**:

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--format` | list | `d2,svg,md,html` | Formats to produce, comma-separated or repeated. `html` and `md` embed diagrams, so they add `svg`, and the summary says so |
| `--out` | string | `<project>/dist` | Output directory. A relative path resolves against the working directory, as `ayida export --out` does |
| `--strict` | bool | `false` | Exit `2` when warnings are present |
| `--ignore` | list | | Warning and information codes to leave out, as `ayida validate --ignore`, so a strict build and a strict validate agree |

A build that lays out diagrams (SVG, so also `html` and `md`) reports a `wide_view` information line
for a view at least 3,000 px wide and 2.5 times wider than tall, unless a `direction` or `layout`
was chosen. It never changes the exit code; `--ignore wide_view` leaves it out.

Views need no configuration: a landscape, one per system that has containers, one per container
that has components, and one per environment. Declared `view` blocks are rendered alongside them;
see [the language reference](language.md#view).

**Guarantees**:
- **Byte-identical output** across runs, machines and file-discovery orders, so the output can be
  committed and reviewed.
- **A generated-file notice on every file**, naming the `*.ayida.hcl` files it came from.
- **Only files the tool wrote are ever removed.** They are listed in `.dist.ayida/manifest`, beside
  the output directory. Anything else in the directory is left alone, and unchanged files are not
  rewritten.
- **Nothing is written when compilation fails.** The previous output stays exactly as it was.
- **No external program is run.** Diagrams render in-process.

**Exit codes**: `0` success; `1` errors (compile errors, unknown format, colliding output names,
invalid theme); `2` warnings with `--strict`.

**Output layout**: `index.html`, `view/<id>.html`, `element/<kind>/<name>.html`, `assets/`,
`diagrams/<id>.{d2,svg}`, `md/…`.

**Themes**: files in `<project>/templates/` override the site's look. See
[contracts/theme.md](../specs/014-viewmodel-renderers/contracts/theme.md).

**Examples**:
```bash
ayida build
ayida build --format svg,html --out public
ayida build --strict
```

---
## ayida serve

Preview the site locally, rebuilding and reloading the browser as the architecture changes.

```bash
ayida serve [--host 127.0.0.1] [--port 8080]
```

**Flags**:

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--host` | string | `127.0.0.1` | Interface to listen on. Use `0.0.0.0` inside a container; ayida warns whenever the address is not loopback |
| `--port` | int | `8080` | Port to listen on |

In Docker, publish the port on the host's loopback so the site stays private:

```bash
docker run --rm -v "$PWD:/workspace" -p 127.0.0.1:8080:8080 \
  ghcr.io/madstone-tech/ayida:latest serve --host 0.0.0.0
```

It watches the `*.ayida.hcl` files, the prose files they reference, and `templates/`. A burst of
saves causes one rebuild. When a save does not compile, every page shows the diagnostics, with
file, line and column, instead of stale output; saving a fix recovers without a restart. `serve`
builds in memory and never writes the output directory.

---
## ayida mcp

Start the MCP (Model Context Protocol) server for AI assistant integration.

```bash
ayida mcp [flags]
```

**Flags**:

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--env` | string | `""` | Set an environment variable (`KEY=VALUE`) for the server |
| `--project, -p` | string | `.` | The global flag: the architecture the tools read and edit. MCP clients usually start ayida from another directory, so set it |

```bash
claude mcp add ayida -- ayida mcp --project /path/to/your/architecture
```

The server registers nine tools. `schema` describes the language. `describe`, `query` and
`validate` read the compiled architecture, and `diff` compares two revisions of it. `apply_edit`,
`move` and `fmt` edit the HCL source, and compile every change before they write anything. `build`
renders into a directory inside the project. Writes touch `*.ayida.hcl` files only, and `build` its
output directory. See [MCP Integration](./mcp-integration.md) for setup and every tool's arguments.

---

## ayida query

Ask the compiled architecture a question. These are the answers the MCP `query` tool gives:
`--format json` prints exactly what the tool returns.

```bash
ayida query dependents   <address> [--transitive]
ayida query dependencies <address> [--transitive]
ayida query path         <from> <to>
ayida query orphans
ayida query coupling     [--limit 20]
ayida query flows        <address>
ayida query views
ayida query elements     [--kind <kind>]
ayida query relationships
```

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--format` | string | `text` | `text` prints a table; `json` and `toon` are for tools and pipes |
| `--transitive` | bool | `false` | `dependents` and `dependencies`: follow relationships to any depth, reporting each element once with its distance |
| `--limit` | int | `20` | `coupling`: rows to show |
| `--kind` | string | | `elements`: list only this kind: `person`, `system`, `container`, `component` or `external`. Another value is refused |

An element stands for itself and everything inside it. The dependents of `container.orders_db`
include a component in another container that calls it, reported at that component's address.

| Query | Answers |
|---|---|
| `dependents` | Who has a relationship into this element (or into anything inside it)? |
| `dependencies` | What does this element (or anything inside it) have a relationship to? |
| `path` | The shortest chain of dependencies from one element to another, or `no path` (exit `0`: the question was answered) |
| `orphans` | Elements with no relationship touching them or anything inside them |
| `coupling` | Elements ranked by distinct fan-in plus fan-out |
| `flows` | The dynamic-view steps the element (or anything inside it) takes part in, by view and step number, with its role (`from` or `to`) |
| `views` | Every view the build produces, generated and declared, by name. Columns `NAME KIND TITLE`. The kind is `landscape`, `system`, `container`, `deployment` or `declared`. A declared view that has the name of a generated view replaces it, as in the build |
| `elements` | Every element, by address. Columns `ADDRESS KIND TITLE` |
| `relationships` | Every relationship, by address. Columns `ADDRESS SOURCE TARGET KIND DESCRIPTION`. A relationship with no `kind` shows `sync` |

```bash
ayida query dependents container.orders_db
ayida query dependencies container.web --transitive
ayida query path person.customer external.bank
ayida query coupling --limit 10 --format json | jq .
ayida query elements --kind container
ayida query relationships --format json
```

`views`, `elements` and `relationships` take no address.

Queries follow **dependencies**: the direction from the element that declares a `uses` to its
target. `kind` never changes that. A `trigger` arrow is *drawn* from the queue to the function it
invokes, but the function still depends on the queue, so a path never runs through a queue into
its consumer. For an asynchronous flow such as customer → API → queue → worker → payment
provider, ask in two parts, or ask for the queue's dependents to find its consumers:

```console
$ ayida query path person.customer external.payment_provider
no path
$ ayida query path person.customer container.queue       # up to the queue
$ ayida query dependents container.queue                 # who consumes it
$ ayida query path container.worker external.payment_provider
```

An unknown address prints `unknown address "container.ap": did you mean container.api?` and exits
`1`. A project that does not compile prints its diagnostics, as `validate` does, and exits `1`.

---

## ayida export

Write the compiled architecture as a byte-stable, machine-readable artifact.

```bash
ayida export [flags]
```

**Flags**:

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--format` | string | `json` | Export format: `json`, `toon` |
| `--out` | string | stdout | Output file. Nothing is written when compilation reports errors |

---

## ayida diff

Compare two revisions of the architecture by address. The result lists each change and the
elements that depend on it.

```bash
ayida diff [<range>] [--from-export <file>] [--format text|json|toon]
```

**Flags**:

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--format` | string | `text` | `text` prints one line for each change. `json` and `toon` print the full result, with the details and the addresses of the blast radius |
| `--from-export` | string | | A JSON export to use as the older side. The files on disk are the newer side. See [Compare with an export](#compare-with-an-export) |

**Ranges**:

| `<range>` | Older side | Newer side |
|---|---|---|
| (none) | `HEAD` | files on disk |
| `<rev>` | `<rev>` | files on disk |
| `<a>..<b>` | `<a>` | `<b>` |
| `<a>..` | `<a>` | `HEAD` |
| `..<b>` | `HEAD` | `<b>` |

A revision is a commit hash (full or short), a branch name, a tag name or a remote branch. Each
can have a `~` or `^` suffix, for example `main~1` or `HEAD^`. A three-dot range such as
`main...HEAD` fails with `merge-base ranges (a...b) are not supported`.

With no range, `ayida diff` compares the last commit with the files on disk. The result shows the
architecture changes that you did not commit yet. With one revision, the command compares that
revision with the files on disk. For example, `ayida diff main` shows all changes since `main`,
committed or not.

ayida reads the repository history in process. It does not need a `git` program, so `ayida diff`
also works in the container image.

**A project in a subdirectory**: ayida finds the repository from the project directory. It reads
each revision at the same path, relative to the repository root. Thus
`ayida diff -p examples/microservices main` compares `examples/microservices` in `main` with
`examples/microservices` on disk. Linked worktrees also work.

**Old commits**: a commit side compiles without the `ayida_version` check, so an old commit still
compiles. The files on disk keep the check, as in `ayida validate`.

```bash
ayida diff
ayida diff main
ayida diff v2.0.0..v2.1.0
ayida diff --format json HEAD~1..HEAD
ayida diff --from-export release-1.json
```

### What is a change

| Marker | Class | Meaning |
|---|---|---|
| `+` | added | The declaration is on the newer side only |
| `-` | removed | The declaration is on the older side only. The relationships of a removed element show as removed, each at its own address |
| `=` | renamed | A `moved` block renamed the element. A chain `a` to `b` to `c` gives one rename, from `a` to `c` |
| `>` | rewired | A relationship at the same address has a new `target` |
| `~` | attribute changed | An attribute has a new value. A move to a different parent is a change to `system` (container) or `container` (component). A new `of` or `node` on an instance is also an attribute change |
| `@` | rebound | The bindings of an instance changed |

The comparison covers the project block, elements, relationships, deployment environments,
placement groups, instances, declared views and their steps. Formatting, comments, declaration
order, the file that holds a declaration, and source positions are never changes. A rename
without a `moved` block shows as one removed element and one added element.

**Blast radius**: for each element change and relationship change, the result lists every element
that depends on it, at any depth. A relationship change uses its source element. The containment
rule is the same as in `ayida query dependents --transitive`. A removed change uses the older side.
All other changes use the newer side. Changes to other declarations have no blast radius.

### Text output

```text
diff main..HEAD (d33935a..e1c87e7)
+ container.dlq_worker
- container.legacy_cron
= container.api -> container.payments_api
  ! 2 dependents: container.web, person.customer
> container.payments_api.uses.orders  target: container.orders_db -> container.orders_aurora
  ! 2 dependents: container.web, person.customer
~ container.payments_api  technology: "Lambda (Node)" -> "Lambda (Go)"
  ! 2 dependents: container.web, person.customer
~ container.worker  system: system.payments -> system.ledger
@ deployment.prod.instance.api  binding: +terraform module.payments.*, -terraform module.api.*
7 changes: 1 added, 1 removed, 1 renamed, 1 rewired, 2 attribute changed, 1 rebound
```

- The header names the two sides. A commit side also shows its short hash in parentheses. The
  files on disk are named `worktree`, and an export side uses its path.
- Each change is one line: the marker, the address, and then the details. The changes are in class
  order, then in address order.
- A `!` line under a change lists its dependents.
- The last line counts the changes for each class. When there are no changes, the only line after
  the header is `No architecture changes.`
- The output is the same, byte for byte, for the same inputs. It has no colour.

### Compare with an export

`--from-export <file>` uses a JSON export (`ayida export --format json`) as the older side. The
files on disk are the newer side. This form does not need a repository, so you can compare with an
export that you kept from a release.

```bash
ayida export --format json --out release-1.json
ayida diff --from-export release-1.json
```

A range together with `--from-export` is an error:
`--from-export compares against the files on disk; remove "<range>"`. An export with a
`schemaVersion` that this version of ayida does not support is an error that names the version.

### Errors

**Exit codes**: `0` when the comparison succeeds, with or without changes. `1` when a range,
revision, export or side fails. There is no other exit code, and there is no `--strict` flag.

With `--format text`, an error writes nothing to standard output. Standard error gets
`Error: <message>`. When a side does not compile, one line follows for each of its first five
errors: `<file>:<line>: <severity> <code>: <summary>`.

With `--format json` or `toon`, standard output gets a result that holds only `error`, with
`side`, `input`, `reason` and `message`. For a side that does not compile, `diagnostics` lists its
first five errors with full ranges. Standard error stays empty.

| Reason | Message |
|---|---|
| `bad_range` | `"<range>" is not a range: use <rev>, <a>..<b>, <a>.. or ..<b>` |
| `no_repository` | `<dir> is not inside a git repository; use --from-export to compare against an export` |
| `unknown_revision` | `revision "<rev>" not found in <repo>` |
| `missing_object` | `revision "<rev>" is not complete in <repo> (shallow clone?)` |
| `no_source` | `revision "<rev>" has no *.ayida.hcl files at <path>` |
| `does_not_compile` | `<side name> does not compile (<n> errors)` |
| `bad_export` | `<file>: <decode error>` |

A shallow clone in CI can miss the older commit. Fetch the history that the range needs, for
example with `fetch-depth: 0` in `actions/checkout`.

---

## ayida changelog

Print the changes of `ayida diff` as markdown, for release notes.

```bash
ayida changelog [<range>] [--from-export <file>]
```

**Flags**:

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--from-export` | string | | A JSON export to use as the older side, as in `ayida diff --from-export` |

The command takes the same ranges as [`ayida diff`](#ayida-diff). It lists exactly the changes of
`ayida diff --format json`. Each class that has changes gets one section, in class order: Added,
Removed, Renamed, Rewired, Changed attributes and Rebound. The title names the two sides without
commit hashes. When there are no changes, the document is the title and `No architecture changes.`
The output is the same, byte for byte, for the same inputs.

```bash
ayida changelog v2.0.0..v2.1.0
ayida changelog main > CHANGES.md
ayida changelog --from-export release-1.json
```

```markdown
# Architecture changes: main..worktree

7 changes: 1 added, 1 removed, 1 renamed, 1 rewired, 2 attribute changed, 1 rebound.

## Added

- `container.dlq_worker` (container). Affects 1 element: `container.web`.

## Removed

- `container.legacy_cron` (container).

## Renamed

- `container.api` to `container.payments_api` (container). Affects 2 elements: `container.web`, `person.customer`.

## Rewired

- `container.payments_api.uses.orders`: target `container.orders_db` to `container.orders_aurora`. Affects 2 elements: `container.web`, `person.customer`.

## Changed attributes

- `container.payments_api`: technology "Lambda (Node)" to "Lambda (Go)". Affects 2 elements: `container.web`, `person.customer`.
- `container.worker`: system `system.payments` to `system.ledger`.

## Rebound

- `deployment.prod.instance.api`: binding added `terraform module.payments.*`, removed `terraform module.api.*`.
```

**Exit codes**: `0` when the comparison succeeds, with or without changes. `1` when a range,
revision, export or side fails. The command reports errors as `ayida diff --format text` does.

---

## ayida completion

Generate shell completion scripts. The scripts complete commands, flags and the values that each
argument and flag accepts.

```bash
ayida completion [bash|zsh|fish|powershell]
```

**Examples**:
```bash
# Bash (macOS with Homebrew bash-completion: $(brew --prefix)/etc/bash_completion.d/ayida)
ayida completion bash > /etc/bash_completion.d/ayida

# Zsh
ayida completion zsh > "${fpath[1]}/_ayida"

# Fish
ayida completion fish > ~/.config/fish/completions/ayida.fish
```

**What completes**:

| Argument or flag | Values |
|---|---|
| `query dependents`, `dependencies`, `flows` and `path` addresses | The element addresses of the project, with each element title as the description |
| `diff` and `changelog` range | `HEAD`, the branches, the tags and the remote branches. After `<a>..`, the second revision |
| `--format` | The formats of the command, for example `text json toon` for `query` and `diff` |
| `build --format`, `--ignore` | A comma-separated list. The values already typed are not offered again |
| `validate --severity` | `error warning` |
| `query elements --kind` | `person system container component external` |
| `serve --host` | `127.0.0.1 0.0.0.0` |
| `--project`, `build --out` | Directories |
| `--from-export` | `*.json` files |

A command that takes no argument completes nothing, so the shell does not list file names. The
addresses come from a compile of the project for each completion. A project that does not compile
gives no addresses. The script asks `ayida` for the values at each completion, so a new release
needs no new script.

---

## ayida version

Print the current version.

```bash
ayida version
```

---

## Environment Variables

| Variable | Description |
|----------|-------------|
| `NO_COLOR` | Disable coloured diagnostics |

There is no configuration file. Project settings live in the `project` block of the HCL (see
[the language reference](language.md#project)).
