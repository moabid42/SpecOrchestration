#!/bin/sh
set -eu
root=$(pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
export GOCACHE="$(go env GOCACHE)" GOMODCACHE="$(go env GOMODCACHE)"
export HOME="$tmp/home" GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null
export GIT_AUTHOR_NAME=Fixture GIT_AUTHOR_EMAIL=fixture@example.invalid
export GIT_COMMITTER_NAME="$GIT_AUTHOR_NAME" GIT_COMMITTER_EMAIL="$GIT_AUTHOR_EMAIL"
unset SPOR_STANDARDS SPOR_LIBRARY
mkdir "$HOME"
export PREFIX="$HOME/isolated tools"
./scripts/install.sh
export PATH="$PREFIX/bin:$PATH"
cd "$HOME"
spor doctor
reject() {
 reason=$1
 shift
 if "$@" > "$tmp/failure" 2>&1; then echo "unexpected success: $*"; exit 1; else result=$?; fi
 grep -qi "$reason" "$tmp/failure" || { cat "$tmp/failure"; exit 1; }
 echo "expected rejection ($result): $reason"
}
# Discovery in a managed root, interrupted planning and a separate setup request.
(
 git init -q "$HOME/invoice manager"
 cd "$HOME/invoice manager"
 spor install --scope project
 spor standards discover
 spor skills explain spor-brainstorm | grep -q 'references spor-scaffold'
 spor skills explain spor-scaffold | grep -q 'references spor-implement'
 spor context --action brainstorm --path . --tag server
 spor context --action product-discovery --path . --tag server
 test ! -e .engineering/standards/topics.json
 mkdir docs
 printf '## Invoice Manager MVP\nIncomplete. Next decision is the module path.\n' > docs/state.md
 spor context --action product-discovery --path . --tag server
 grep -q 'Incomplete' docs/state.md
 printf '## Invoice Manager MVP\nAgreed. Export one invoice. Go module example.org/invoices.\n' > docs/state.md
 cp docs/state.md "$tmp/plan"
 spor scaffold . --module example.org/invoices --dry-run > "$tmp/preview"
 test ! -e go.mod
 spor scaffold . --module example.org/invoices > "$tmp/applied"
 cmp "$tmp/preview" "$tmp/applied"
 cmp docs/state.md "$tmp/plan"
 spor scaffold . --module example.org/invoices --dry-run > "$tmp/repeat"
 test ! -s "$tmp/repeat"
 reject conflict spor scaffold . --module example.org/other
 spor verify .
 spor context --action implement --path invoice.go
 spor context --action test --path invoice_test.go
 printf 'package invoice\n\nfunc Export() string { return "invoice" }\n' > invoice.go
 cat > invoice_test.go <<'EOF'
package invoice

import "testing"

func TestExport(t *testing.T) {
	if Export() != "invoice" {
		t.Fatal("missing invoice")
	}
}
EOF
 spor verify .
 cmp docs/state.md "$tmp/plan"
)
app="$HOME/first app"
spor bootstrap "$app" --profile go --dry-run
test ! -e "$app"
spor bootstrap "$app" --profile go
test ! -e "$app/renovate.json"
spor bootstrap "$HOME/automation" --profile go --automation
test -s "$HOME/automation/renovate.json"
test -s "$HOME/automation/release-please-config.json"
test -s "$HOME/automation/.release-please-manifest.json"
spor verify "$HOME/automation"
cd "$app"
test -z "$(git remote)"
git switch -c feat/demo
git add .
reject imperative git commit -m bad
reject imperative git commit -m 'feat: greet users. Add tests'
reject imperative git commit -m 'feat: greet users' -m 'a body'
reject imperative git commit -m 'feat: greet users' -m 'Signed-off-by: Fixture'
git commit -qm 'feat: greet users by name'
sh .engineering/commit-check.sh range HEAD
spor bootstrap "$app" --profile go
spor install --scope project --dry-run
spor install --scope project
spor install --scope project
spor update . --dry-run
spor update .
spor uninstall --scope project --dry-run
test -z "$(git status --porcelain)"
spor verify .
git checkout-index --all --prefix="$tmp/clean/"
(cd "$tmp/clean" && git init -q && sh scripts/verify.sh && test "$(NAME=Ada go run .)" = "Hello, Ada!")
sourcefile=internal/greeting/greeting.go
testfile=internal/greeting/greeting_test.go
sed 's/Hello, Ada!/Wrong!/' "$testfile" > "$tmp/test"
cp "$tmp/test" "$testfile"
reject TestFor spor verify .
git restore "$testfile"
sed 's/func For/func  For/' "$sourcefile" > "$tmp/source"
cp "$tmp/source" "$sourcefile"
reject format spor verify .
git add "$sourcefile"
reject gofmt git commit -m 'style: format greetings'
git restore --source=HEAD --staged --worktree "$sourcefile"
sed 's/Hello, Ada!/Drift!/' README.md > "$tmp/docs"
cp "$tmp/docs" README.md
reject 'example drift' spor verify .
git restore README.md
printf '\n' >> "$sourcefile"
sed 's/import "strings"/import ("strings"; _ "os")/' "$sourcefile" | gofmt > "$tmp/source"
cp "$tmp/source" "$sourcefile"
reject architecture spor verify .
git restore "$sourcefile"
echo '{}' > .engineering/standards/index.yaml
reject unregistered spor standards check --offline
git restore .engineering/standards/index.yaml
spor verify .
# Exercise the published creation, improvement and policy undo commands.
cat > "$tmp/trace" <<'EOF'
---
name: trace-orders
description: Explain a synthetic order.
---
Use --action explain on the order.
EOF
apply_skill() {
 spor skills diff "$1" --file "$2" > "$tmp/preview"
 revision=$(awk '/^revision / {print $2}' "$tmp/preview")
 spor skills test "$1" --file "$2" > "$tmp/exercise"
 grep -q 'Agent exercise pending' "$tmp/exercise"
 spor skills apply "$1" --file "$2" --revision "$revision" --reason 'Test workflow' > "$tmp/applied"
 awk '/^change ID / {print $3}' "$tmp/applied"
}
created=$(apply_skill trace-orders "$tmp/trace")
spor skills show spor-explain > "$tmp/explain"
printf '\nInvoke $trace-orders.\n' >> "$tmp/explain"
edited=$(apply_skill spor-explain "$tmp/explain")
spor skills explain spor-explain | grep -q 'references trace-orders'
reject references spor skills revert trace-orders "$created"
spor skills revert spor-explain "$edited"
spor skills revert trace-orders "$created"
spor skills validate
test ! -e .agents/skills/trace-orders/SKILL.md
spor standards diff project require --when tests --id sample 'Check the greeting' > "$tmp/rule"
revision=$(awk '/^revision / {print $2}' "$tmp/rule")
spor standards apply project require --when tests --id sample --revision "$revision" 'Check the greeting' > "$tmp/applied"
change=$(awk -F'"' '/"Change":/ {print $4}' "$tmp/applied")
spor context --action test --path "$testfile" | grep -Fq '[sample]'
if spor context --action docs --path README.md | grep -Fq '[sample]'; then exit 1; fi
reject confirm spor standards revert project "$change"
spor standards revert project --confirm "$change"
test -z "$(spor standards show project sample)"
spor standards check --offline
echo 'preserved' >> AGENTS.md
spor update .
cp AGENTS.md "$tmp/safe"
sed 's/Identify/Edited/' AGENTS.md > "$tmp/edited"
cp "$tmp/edited" AGENTS.md
reject conflict spor update .
reject conflict spor uninstall --scope project
cmp AGENTS.md "$tmp/edited"
cp "$tmp/safe" AGENTS.md
spor uninstall --scope project
test "$(cat AGENTS.md)" = preserved
test ! -e .git/hooks/commit-msg
test -e main.go
sh .engineering/commit-check.sh range HEAD
spor install --scope project
spor uninstall --scope project
sh .engineering/commit-check.sh range HEAD
git init -q "$tmp/history"
cd "$tmp/history"
git commit --allow-empty -qm 'bad earlier commit'
git commit --allow-empty -qm 'fix: handle empty input'
reject 'invalid commit' sh "$root/.engineering/commit-check.sh" range HEAD
echo 'original' >AGENTS.md
spor install --scope project
spor uninstall --scope project
test "$(cat AGENTS.md)" = original
printf 'lifecycle passed\n'
