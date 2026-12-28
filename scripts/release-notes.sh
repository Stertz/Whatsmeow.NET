#!/usr/bin/env bash
# Writes the notes of a release from its commits. Usage: release-notes.sh <version>
set -euo pipefail
cd "$(dirname "$0")/.."
last="$(git tag --list 'v[0-9]*' --sort=-v:refname | grep -E '^v[0-9]+\.[0-9]+\.[0-9]+$' | head -1 || true)"
range="${last:+$last..}HEAD"
section() {
  local lines
  lines="$(git log --no-merges --reverse --format='%s (%h)' "$range" | grep -E "$2" | sed -E 's/^[a-z]+(\([^)]*\))?!?: /- /' || true)"
  [[ -z "$lines" ]] || printf '## %s\n\n%s\n\n' "$1" "$lines"
}
section 'Breaking changes' '^[a-z]+(\([^)]*\))?!: '
section 'New' '^feat(\([^)]*\))?: '
section 'Fixed' '^(fix|perf)(\([^)]*\))?: '
pinned="$(awk '$1 == "go.mau.fi/whatsmeow" { print $2; exit }' sidecar/go.mod)"
cat <<TEXT
## Downloads

- \`Whatsmeow.NET.$1.nupkg\`: the managed client, also published to NuGet.org.
- \`whatsmeow-bridge-$1-<os>-<arch>\`: the Go bridge for Linux, macOS, and Windows on x64 and Arm64.
- \`whatsmeow-net-$1-source.tar.gz\`: the corresponding source with every Go module vendored.
- \`SHA256SUMS.txt\`: checksums for every file. Verify downloads with \`sha256sum -c SHA256SUMS.txt --ignore-missing\`.

Built with Whatsmeow \`$pinned\`. The bridge executable links GPL-3.0 and MPL-2.0 code. Each archive contains \`NOTICE.md\` and the licenses of the linked modules.
TEXT
