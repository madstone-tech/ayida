#!/usr/bin/env bash
# Print the CHANGELOG.md section of a release tag. release.yml passes the
# result to GoReleaser as the release notes, so the GitHub release says what
# CHANGELOG.md says.
#
# Usage: tools/release-notes.sh <tag> [changelog]
#   tools/release-notes.sh v2.1.1
#
# Relative links become absolute links at the tag, because a release page is
# not read inside the repository. The script fails when the changelog has no
# section for the tag, or an empty one, so a release cannot publish without
# its changelog entry.
set -euo pipefail

tag=${1:?usage: tools/release-notes.sh <tag> [changelog]}
changelog=${2:-CHANGELOG.md}
version=${tag#v}
repo=https://github.com/madstone-tech/ayida

# The lines after "## [<version>]" up to the next "## [" heading, without the
# blank lines at either end ($(...) drops the trailing ones).
notes=$(awk -v heading="## [${version}]" '
  index($0, heading) == 1 { found = 1; next }
  found && /^## \[/ { exit }
  found { print }
' "$changelog" | sed -e '/./,$!d')

if [[ -z "${notes//[[:space:]]/}" ]]; then
  echo "release-notes: ${changelog} has no section for ${version} (## [${version}])" >&2
  exit 1
fi

# ](path) becomes ](<repo>/blob/<tag>/path) unless the target is a URL (it has a
# colon) or an anchor on the same page (it starts with #).
printf '%s\n' "$notes" | sed -E "s#\]\(([^)#:][^):]*)\)#](${repo}/blob/${tag}/\1)#g"
