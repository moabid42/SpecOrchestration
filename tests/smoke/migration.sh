#!/bin/sh
# Run from the toolkit root with the reviewed release history available.
set -eu
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
export GOCACHE="$(go env GOCACHE)" GOMODCACHE="$(go env GOMODCACHE)"
export HOME="$tmp/home" GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null
export SPOR_OFFLINE=1 GOPROXY=off
unset SPOR_STANDARDS SPOR_LIBRARY SPOR_SKILLS
mkdir "$HOME"
go build -o "$tmp/current" ./src
# v0.1.1, v0.2.0 and the original v0.2.1 scaffold.
for rev in 6236a8a 0b5116e d9cadea; do
 mkdir "$tmp/source-$rev"
 git archive "$rev" | tar -xf - -C "$tmp/source-$rev"
 (cd "$tmp/source-$rev" && go build -o "$tmp/$rev" ./src)
done
update() {
 "$tmp/$1" update . --dry-run > "$tmp/preview"
 "$tmp/$1" update . > "$tmp/actual"
 cmp "$tmp/preview" "$tmp/actual"
 "$tmp/$1" skills validate
 cmp "$tmp/draft" .agents/skills/spor-fix/SKILL.md
 cmp "$tmp/history" .engineering/skills.json
}
for route in direct bridge; do
 "$tmp/d9cadea" bootstrap "$HOME/$route"
 cd "$HOME/$route"
 "$tmp/d9cadea" skills show spor-fix > "$tmp/draft"
 printf '\nKeep this project instruction.\n' >> "$tmp/draft"
 revision=$("$tmp/d9cadea" skills diff spor-fix --file "$tmp/draft" | awk '/^revision / {print $2}')
 "$tmp/d9cadea" skills apply spor-fix --file "$tmp/draft" --revision "$revision" --reason 'Test rollback'
 cp .engineering/skills.json "$tmp/history"
 if [ "$route" = bridge ]; then update 0b5116e; fi
 update 6236a8a
 update current
 if [ "$route" = direct ]; then grep -q '^recover .agents/skills/spor-scaffold/' "$tmp/preview"; fi
 "$tmp/current" verify .
 "$tmp/current" update . --dry-run > "$tmp/repeat"
 test ! -s "$tmp/repeat"
done
echo 'migration passed'
