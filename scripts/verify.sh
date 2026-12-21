#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
export GOTOOLCHAIN="go$(cat .go-version)"
export PATH="$(go env GOROOT)/bin:$PATH"
export SPOR_OFFLINE=1
go mod verify
if [ -f .engineering/check/main.go ]; then
 go run ./.engineering/check
 threshold=80
 imports=$(go list -f '{{join .Imports " "}}' ./internal/greeting)
 [ "$imports" = strings ] || { echo "architecture: greeting must only import strings" >&2; exit 1; }
else
 go run ./src standards check --offline
 threshold=60
 if go list -f '{{join .Imports " "}}' ./src/registry | grep -q 'specorchestration'; then
  echo "architecture: registry must stay independent of the CLI" >&2
  exit 1
 fi
fi
unformatted=$(gofmt -l .)
[ -z "$unformatted" ] || { echo "format: $unformatted" >&2; exit 1; }
go vet ./...
go test -count=1 -coverprofile="$tmp/coverage" ./...
go tool cover -func="$tmp/coverage" > "$tmp/report"
awk -v min="$threshold" '/^total:/ {print; pass=($3+0>=min)} END {exit !pass}' "$tmp/report" || { echo "coverage below $threshold%" >&2; exit 1; }
go build -mod=readonly ./...
if [ -f .engineering/check/main.go ]; then
 go build -o "$tmp/hello" .
 result=$(NAME=Ada "$tmp/hello")
 grep -Fxq "$result" README.md || { echo "documented example drift" >&2; exit 1; }
else
 go build -o "$tmp/spor" ./src
 "$tmp/spor" --help | grep -q 'spor context'
 "$tmp/spor" context --task "review CLI command handling" --path src --explain | grep -q 'matched prefer src go.cli'
 "$tmp/spor" skills validate
 "$tmp/spor" skills explain spor-implement --scope builtin | grep -q 'action implement -> skills/implementation/SKILL.md'
 "$tmp/spor" skills list --scope builtin > "$tmp/skills"
 test -s "$tmp/skills"
 while read -r name rest; do
  "$tmp/spor" skills test "$name" --scope builtin
 done < "$tmp/skills"
 test -f docs/skills.md
 grep -Fq 'spor doctor' README.md
 test -f docs/standards.md
 cmp templates/ci/verify.yml .github/workflows/verify.yml
 cmp templates/ci/renovate.json renovate.json
 cmp templates/ci/release-please-config.json release-please-config.json
 version=$("$tmp/spor" --version | awk '{print $2}')
 grep -Fxq "{\".\": \"$version\"}" .release-please-manifest.json
 grep -Fxq "## $version" CHANGELOG.md
 cmp templates/pull-request/review.md .github/pull_request_template.md
fi
git diff --check
