#!/usr/bin/env bash
# This branch keeps main's database migrations as they are and only adds after them. Compared with the main this branch
# has: main may have gone on since, and the two then meet in a merge conflict. CI gives the commit to compare with.
set -euo pipefail
cd "$(dirname "$0")/.."
base=${1:-$(git merge-base HEAD origin/main)}
if [ -z "$(git ls-tree "$base" internal/store/)" ]; then
  echo "migrations: main has none yet"
  exit 0
fi
work=$(mktemp -d)
git worktree add -q --detach "$work/main" "$base"
trap 'git worktree remove --force "$work/main"; rm -rf "$work"' EXIT
cp internal/store/migrations_test.go "$work/main/internal/store/"
export OTPE_MAIN_MIGRATIONS=$work/migrations.json
check() { go test ./internal/store -run '^TestMigrationsAreOnlyAddedAtTheEnd$' -count=1; }
(cd "$work/main" && OTPE_WRITE_MIGRATIONS=1 check >/dev/null)
check
