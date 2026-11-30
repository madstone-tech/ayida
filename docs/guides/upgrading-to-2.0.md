# Upgrading from loko 1.6 to ayida 2.0

loko is now **ayida**. Version 2.0.0 is the first ayida release. The language, the diagnostics
and the rendered output stay the same, but every name that contained `loko` now contains
`ayida`. Projects, scripts, themes and assistant configurations refer to these names, so you must
change them by hand. This guide gives the steps.

Version 2.0.0 also adds `ayida diff`, `ayida changelog` and the MCP `diff` tool. They need no
migration. See the [CHANGELOG](../../CHANGELOG.md).

## What changes

| In loko 1.6 | In ayida 2.0 |
|---|---|
| `loko` binary and CLI | `ayida` |
| `*.loko.hcl` source files | `*.ayida.hcl` |
| `loko_version` in the `project` block | `ayida_version` |
| `loko_version` constraint such as `"~> 1.6"` | `"~> 2.0"` |
| `lokoVersion` in `export` output | `ayidaVersion` |
| `.dist.loko/` build state (`.release.loko/` for `--out release`) | `.dist.ayida/` (`.release.ayida/`) |
| `loko-` site class names, `loko-theme` storage key | `ayida-` names, `ayida-theme` |
| `data-loko-address` on SVG cards | `data-ayida-address` |
| `window.LOKO_SEARCH` search index | `window.AYIDA_SEARCH` |
| `/_loko/events` live-reload endpoint of `serve` | `/_ayida/events` |
| MCP `serverInfo.name` `loko` | `ayida` |
| Go module `github.com/madstone-tech/loko` | `github.com/madstone-tech/ayida/v2` |
| Homebrew cask `madstone-tech/tap/loko` | `madstone-tech/tap/ayida` |
| Image `ghcr.io/madstone-tech/loko` | `ghcr.io/madstone-tech/ayida` |
| `--verbose` / `-v` flag (it had no effect) | removed |

## Before you start

- Commit or stash your work, so that you can see each change in `git diff`.
- Keep loko installed until the project validates with ayida. The two binaries do not conflict.

## 1. Install ayida

Use the same channel that you used for loko:

```bash
brew uninstall --cask loko && brew install --cask madstone-tech/tap/ayida   # Homebrew
go install github.com/madstone-tech/ayida/v2@v2.0.0                       # Go
docker pull ghcr.io/madstone-tech/ayida:v2.0.0                            # Docker
```

Make sure that the right version runs:

```bash
ayida --version
```

## 2. Rename the source files

ayida reads only `*.ayida.hcl` files. A project that still has `*.loko.hcl` files gives this
error:

```text
No *.ayida.hcl files were found under /path/to/project. An architecture is
described in *.ayida.hcl files; create one, for example arch.ayida.hcl, with a
project block.
```

Rename every source file in the project directory:

```bash
for f in $(find . -name '*.loko.hcl' -not -path './dist/*'); do
  git mv "$f" "${f%.loko.hcl}.ayida.hcl"
done
```

If the project is not in git, use `mv` instead of `git mv`.

## 3. Change the project block

After step 2, ayida stops at the old attribute:

```text
Error: Unsupported attribute
  on main.ayida.hcl:3:3:
  3 |   loko_version  = "~> 1.6"
        ^^^^^^^^^^^^
  "loko_version" is not an attribute of a project block. Supported attributes
  are: ayida_version, description, footer, ignore_warnings, layout, outside.
```

1. Change `loko_version` to `ayida_version`.
2. Change the constraint to `"~> 2.0"`. ayida 2.0 does not satisfy `"~> 1.6"`, so the old value
   gives an "Unsupported ayida version" error.
3. Format the source again, because the attribute name has a different length:

   ```bash
   ayida fmt
   ```

The `project` block now reads:

```hcl
project "order-management" {
  ayida_version = "~> 2.0"
}
```

## 4. Validate

```bash
ayida validate
ayida fmt --check
```

`validate` reports the same diagnostics that loko 1.6 reported. The diagnostic codes did not
change.

## 5. Remove the old build output

ayida keeps its build state in `.dist.ayida/`. It does not read `.dist.loko/`, and it removes only
the files that it wrote itself. Thus files from a loko build stay in the output directory until
you remove them.

1. Remove `.dist.loko/` (or `.release.loko/` for `--out release`).
2. Remove the output directory, for example `dist/`.
3. Build again:

   ```bash
   ayida build
   ```

## 6. Update a site theme

Do this step only if the project has a `templates/` directory. Find every old name in it:

```bash
grep -rn -i 'loko' templates/
```

Change each name as the table above shows. This command changes the class names, the storage key
and `data-loko-address` in one pass:

```bash
grep -rl -i 'loko' templates/ | while read -r f; do
  perl -pi -e 's/\bloko-/ayida-/g; s/\bLOKO_SEARCH\b/AYIDA_SEARCH/g; s{/_loko/}{/_ayida/}g' "$f"
done
```

Look at the result with `git diff templates/`. Then build the site and open it.

## 7. Update the tools around the project

**Assistants (MCP).** Change the command in each MCP client configuration from `loko` to
`ayida`:

```json
{
  "mcpServers": {
    "ayida": {
      "command": "ayida",
      "args": ["mcp", "--project", "/path/to/your/architecture"]
    }
  }
}
```

For Claude Code, remove the old server and add the new one:

```bash
claude mcp remove loko
claude mcp add ayida -- ayida mcp --project /path/to/your/architecture
```

**CI.** Change `loko` to `ayida` in each pipeline command. Change the image to
`ghcr.io/madstone-tech/ayida` and the install path to `github.com/madstone-tech/ayida/v2`.
Remove `-v` and `--verbose`: ayida stops with "unknown flag" when it gets them. The templates in
[`examples/ci/`](../../examples/ci/) use the new names.

**Scripts that read `export` output.** Read `ayidaVersion` instead of `lokoVersion`. The
`schemaVersion` of the export did not change.

**Shell completion.** Generate it again under the new name, and delete the old `loko` file:

```bash
ayida completion bash > /etc/bash_completion.d/ayida
ayida completion zsh > "${fpath[1]}/_ayida"
```

## When you are done

- `ayida validate` and `ayida fmt --check` pass.
- `grep -rn -i 'loko' .` finds nothing in the project, apart from history such as a changelog.
- You can now uninstall loko.
