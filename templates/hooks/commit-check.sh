#!/bin/sh
set -eu
validate() {
 LC_ALL=C awk '
 NR != 1 || length > 100 || !/^(feat|fix|refactor|perf|test|docs|build|ci|chore|style|revert)(\([a-z0-9][a-z0-9._\/-]*\))?!?: [a-z][a-z0-9-]*([ ]+[^ ].*)?$/ ||
 /[.!?]([[:space:]]|$)|[[:space:]]$|[[:cntrl:]]/ { bad=1 }
 END { if (bad || NR != 1) exit 1 }' "$1" ||
 { echo "Expected one imperative Conventional Commit line without a final period, body or trailers" >&2; return 1; }
}
case "$1" in
 message) validate "$2" ;;
 range)
  tmp=$(mktemp -d)
  trap 'rm -rf "$tmp"' EXIT
  git rev-list --reverse "$2" > "$tmp/list"
  while read -r sha; do
   git cat-file commit "$sha" > "$tmp/raw"
   sed '1,/^$/d' "$tmp/raw" > "$tmp/message"
   validate "$tmp/message" || { echo "invalid commit $sha" >&2; exit 1; }
   echo "$sha $(cat "$tmp/message")"
  done < "$tmp/list" ;;
 *) exit 2 ;;
esac
