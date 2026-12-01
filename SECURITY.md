# Security policy

## Report a vulnerability

Do not report a vulnerability in a public issue, discussion or pull request.

Use one of these private channels:

- **GitHub:** open a report at
  [Security → Report a vulnerability](https://github.com/madstone-tech/ayida/security/advisories/new).
- **Email:** write to <security@madstone.io>.

Include the ayida version (`ayida --version`), the steps to reproduce the problem and the effect
that you saw. If you have a fix, describe it in the report. Do not open a public pull request.

## What happens next

- We confirm that we received the report within 5 working days.
- We tell you if we accept the report, and our plan for a fix.
- We publish a GitHub security advisory with the release that contains the fix. With your
  permission, the advisory names you.

## Supported versions

Security fixes go into the latest release. Upgrade to the latest release to get them.

## Scope

ayida reads architecture source files, writes generated files, serves a local preview
(`ayida serve`) and runs an MCP server over stdio (`ayida mcp`). Reports about these surfaces are
in scope, for example:

- a path outside the project or output directory that ayida reads or writes;
- a generated site that runs script that came from the source files;
- an `ayida serve` behavior that exposes files beyond the built site.

`ayida serve` listens on `127.0.0.1` by default. A report that needs `--host 0.0.0.0` is in scope,
but say so in the report.
