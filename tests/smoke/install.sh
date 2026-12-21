#!/bin/sh
set -eu
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
export GOMODCACHE="$(go env GOMODCACHE)" GOCACHE="$(go env GOCACHE)" HOME="$tmp/home" PREFIX="$tmp/local prefix"
mkdir "$HOME"
./scripts/install.sh
bin="$PREFIX/bin/spor"
(cd "$HOME" && "$bin" --help && "$bin" --version && "$bin" doctor)
./scripts/install.sh
echo modified >> "$bin"
if ./scripts/install.sh uninstall; then exit 1; fi
if ./scripts/install.sh; then exit 1; fi
test -s "$bin"
export PREFIX="$HOME/.local"
./scripts/install.sh
touch "$PREFIX/bin/other"
./scripts/install.sh uninstall
test ! -e "$PREFIX/bin/spor"
test -f "$PREFIX/bin/other"
