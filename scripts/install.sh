#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
dir="${PREFIX:-$HOME/.local}/bin"
bin="$dir/spor"
receipt="$dir/.spor.sha256"
digest() {
 if command -v shasum >/dev/null; then shasum -a 256 < "$1" | cut -d' ' -f1
 else sha256sum < "$1" | cut -d' ' -f1
 fi
}
if [ -L "$bin" ] || [ -L "$receipt" ] || [ -e "$bin" ] || [ -e "$receipt" ]; then
 if [ -L "$bin" ] || [ -L "$receipt" ] || [ ! -f "$bin" ] || [ ! -f "$receipt" ] || [ "$(digest "$bin")" != "$(cat "$receipt")" ]; then
  echo "Unowned or modified installation at $bin. Choose another PREFIX." >&2
  exit 1
 fi
fi
case "${1:-install}" in
 uninstall) rm -f "$bin" "$receipt"; exit 0 ;;
 install) ;;
 *) exit 2 ;;
esac
mkdir -p "$dir"
tmp=$(mktemp -d "$dir/.build.XXXXXXXX")
trap 'rm -rf "$tmp"' EXIT
revision=$(git rev-parse --short=12 HEAD 2>/dev/null || echo source)
if [ -n "$(git status --porcelain --untracked-files=no 2>/dev/null)" ]; then revision="$revision-dirty"; fi
GOTOOLCHAIN="go$(cat .go-version)" go build -mod=readonly -trimpath -buildvcs=false -ldflags "-X main.revision=$revision" -o "$tmp/spor" ./src
"$tmp/spor" --version
digest "$tmp/spor" > "$tmp/receipt"
mv "$tmp/spor" "$bin"
mv "$tmp/receipt" "$receipt"
echo "$bin $(cat "$receipt")"
