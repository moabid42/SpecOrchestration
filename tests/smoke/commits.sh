#!/bin/sh
set -eu
root=$(pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
export GIT_AUTHOR_NAME=Fixture GIT_AUTHOR_EMAIL=fixture@example.invalid
export GIT_COMMITTER_NAME="$GIT_AUTHOR_NAME" GIT_COMMITTER_EMAIL="$GIT_AUTHOR_EMAIL"

# Exercise the exact range selection shipped in the workflow.
sed -n '/^          range="\$BASE/,/^          sh .engineering\/commit-check.sh range/p' \
 .github/workflows/verify.yml > "$tmp/audit"
test -s "$tmp/audit"
zero=0000000000000000000000000000000000000000
TIP=$(git rev-parse HEAD)
export TIP
BASE="$zero" bash -e "$tmp/audit" > "$tmp/all"
grep -q "^$TIP " "$tmp/all"
count=$(git rev-list --count "$TIP")
test "$(wc -l < "$tmp/all")" -eq "$((count - 1))"
BASE=$(git rev-parse HEAD^) bash -e "$tmp/audit" > "$tmp/one"
test "$(wc -l < "$tmp/one")" -eq 1

git init -q "$tmp/example project"
cd "$tmp/example project"
mkdir .engineering
cp "$root/templates/hooks/commit-check.sh" .engineering/
git commit --allow-empty -qm 'Initial commit'
git commit --allow-empty -qm 'fix: handle empty input'
TIP=$(git rev-parse HEAD)
if BASE="$zero" bash -e "$tmp/audit" > "$tmp/rejected" 2>&1; then exit 1; fi
grep -q 'invalid commit' "$tmp/rejected"

file='café.go'
echo 'package   demo' > "$file"
git add "$file"
if sh "$root/templates/hooks/pre-commit" > "$tmp/rejected" 2>&1; then exit 1; fi
grep -q 'Run gofmt' "$tmp/rejected"
gofmt -w "$file"
git add "$file"
echo 'package   demo' > "$file"
sh "$root/templates/hooks/pre-commit"
echo 'commit checks passed'
