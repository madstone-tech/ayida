#!/usr/bin/env bash
#
# audit-constitution.sh - Deprecated shim for the constitution audit.
#
# The authoritative audit is `tools/archcheck` (make audit-constitution), per
# ADR-0009. This shim exists only to catch muscle memory from before that
# cutover: it prints a deprecation notice and forwards. The KNOWN_VIOLATIONS
# allowlist it once carried is removed; per-file allowlist entries are not
# permitted (ADR-0009, decision 3).
#
# Exit code: the forwarded audit's exit code.

set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

echo "audit-constitution.sh: deprecated — running the archcheck audit instead." >&2
echo "  Use: make audit-constitution (tools/archcheck, per ADR-0009)." >&2

cd "$REPO_ROOT"
make audit-constitution
