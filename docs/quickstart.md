# Quickstart Guide

From an empty directory to a rendered, queryable architecture in five minutes.

## Installation

```bash
brew install --cask madstone-tech/tap/ayida          # macOS and Linux
go install github.com/madstone-tech/ayida/v2@latest     # needs Go 1.27 or later
ayida --version
```

Or run the image without installing anything:

```bash
docker run --rm -v "$PWD:/workspace" ghcr.io/madstone-tech/ayida:latest validate
```

Nothing else is needed: diagrams render inside ayida, so there is no `d2` to install.

## Create Your First Project

### 1. Describe the architecture

Create a directory and an `arch.ayida.hcl` file in it:

```hcl
project "payments" {
  description = "Payment processing platform"
}

person "customer" {
  uses "pays" {
    target      = container.api
    description = "Pays for an order"
  }
}

system "payments" {
  description = "Authorization, capture, settlement"
  docs        = "./docs/payments.md"
}

container "api" {
  system     = system.payments
  technology = "Go"

  uses "store" {
    target = container.db
  }
}

container "db" {
  system     = system.payments
  technology = "PostgreSQL"
}

component "handler" {
  container   = container.api
  description = "HTTP entry point"
}
```

Every `*.ayida.hcl` file beneath the directory is part of the architecture. The full grammar is in
[the language reference](language.md).

### 2. Check it

```bash
ayida validate
```

Every problem is reported in one run with file, line and column.

### 3. Format it

```bash
ayida fmt
```

### 4. Ask it questions

```bash
ayida query dependents container.db             # what breaks if the database is down
ayida query path person.customer container.db   # how a request reaches it
ayida query orphans                             # elements with no relationships
```

`ayida export --format json` (or `toon`) writes the whole compiled architecture.

### 5. Build documentation

```bash
# Diagrams (D2 and SVG), markdown and a site, into ./dist — no configuration
ayida build

# Only the site (SVG is added because the site embeds it)
ayida build --format html

# Build into another directory
ayida build --out public
```

No separate `d2` installation is needed: diagrams render inside ayida.

To make diagrams read like hand-drawn ones, give elements a `title`, give data stores and queues a
`shape`, and mark event flows `kind = "async"`:

```hcl
container "db" {
  system     = system.payments
  title      = "Orders database"
  technology = "PostgreSQL"
  shape      = "database"
}
```

See [rendering attributes](language.md#logical-elements) in the language reference, including
`layout = "elk"` for denser views.

### 6. Preview your documentation

```bash
# Build in memory, serve on loopback, reload the browser on every save
ayida serve

# Open http://127.0.0.1:8080 in your browser
```

## Output

`ayida build` writes:

```
dist/
├── index.html              # site entry: the landscape
├── view/<view>.html
├── element/<kind>/<name>.html
├── assets/
├── diagrams/<view>.d2
├── diagrams/<view>.svg
└── md/                     # the same content as markdown
.dist.ayida/
└── manifest                # the files ayida owns; only these are ever pruned
```

`dist/` holds generated files only, so you can publish it as it is. The manifest stays in
`.dist.ayida/` beside it. Add `.dist.ayida/` to `.gitignore` when you do not commit `dist/`.

Every file opens with a notice naming the source it came from. Rebuilding an unchanged
architecture changes nothing, so `dist/` can be committed.

## Watch Mode

`ayida serve` watches for you: it rebuilds whenever an architecture file, a prose file it references,
or a theme override changes, and shows compile errors in the browser until you fix them. There is
no separate `ayida watch`.

## Validation

Check your architecture for issues:

```bash
ayida validate
```

It reports unresolved references, wrong parents, containment cycles and unknown blocks as errors,
missing prose as an information line, and empty systems and elements with no relationships as
warnings. Add `--strict` to make warnings fail, missing prose included.

## Using with Claude (MCP)

ayida includes an MCP server, so an assistant can describe, query and edit the architecture:

```bash
# Register ayida with Claude Code
claude mcp add ayida -- ayida mcp --project /path/to/your/architecture
```

See the [MCP Integration Guide](mcp-integration.md) for setup instructions.

## Next Steps

- Read the [language reference](language.md) for every block and attribute
- Explore [example projects](../examples/) for common architecture patterns
- Learn about [MCP integration](mcp-integration.md) for AI-assisted design

## Common Commands

| Command | Description |
|---------|-------------|
| `ayida validate` | Compile and report diagnostics |
| `ayida fmt` | Canonical formatting (`--check` for CI) |
| `ayida query` | Dependents, dependencies, paths, orphans, coupling |
| `ayida export` | Compiled architecture as JSON or TOON |
| `ayida build` | Render diagrams, markdown and a site into `dist/` |
| `ayida build --format md` | Markdown only (adds the SVG it embeds) |
| `ayida serve` | Preview server with live reload |
| `ayida mcp` | Start MCP server |

## Getting Help

```bash
# General help
ayida --help

# Command-specific help
ayida build --help
ayida serve --help
```

For issues and feature requests, visit: https://github.com/madstone-tech/ayida/issues
