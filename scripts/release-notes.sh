#!/usr/bin/env bash
# Prints what CHANGELOG.md says about a version, with how to install it; fails when it says nothing.
#   scripts/release-notes.sh 0.1.0
set -euo pipefail
version=$1
notes=$(awk -v v="$version" '/^## /{on = ($2 == v); next} on' "$(dirname "$0")/../CHANGELOG.md")
[ -n "${notes//[[:space:]]/}" ] || { echo "CHANGELOG.md has nothing about $version" >&2; exit 1; }
# Relative links do not resolve in a release: they point at the tagged tree instead.
sed -E "s#\]\((\./)?([A-Za-z0-9_][^):]*)\)#](https://github.com/OpenTodoApp/OpenTodoPeople/blob/v$version/\2)#g" <<<"$notes"
cat <<NOTES

---

**Install**

- Docker: \`docker run -d -p 8082:8080 -v people:/data ghcr.io/opentodoapp/opentodopeople:$version\`, or the
  \`compose.yaml\` below: \`docker compose up -d\`. To update: \`docker compose pull && docker compose up -d\`.
- Debian, Ubuntu, Fedora: \`opentodopeople_${version}_<arch>.deb\` or \`.rpm\` below, then
  \`sudo systemctl enable --now opentodopeople\`.
- Everything else (Umbrel, Unraid, Kubernetes, Homebrew, Uberspace…):
  [the install guide](https://github.com/OpenTodoApp/OpenTodoPeople/blob/v$version/docs/install.md).
- Binary: \`opentodopeople-<os>-<arch>\` below, then \`OTPE_DATA_DIR=./data ./opentodopeople-<os>-<arch>\`.
- Command line: \`otpe-<os>-<arch>\` below, then \`otpe login https://your-server otpe_…\`.

Verify downloads with \`sha256sum -c SHA256SUMS\`, and where they come from with
\`gh attestation verify <file> -R OpenTodoApp/OpenTodoPeople\`.

OpenTodo People is free and always will be. If it helps you, you can [sponsor it](https://github.com/sponsors/pixari) or
[buy a coffee](https://buymeacoffee.com/pixari).
NOTES
