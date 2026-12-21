#!/bin/sh
set -eu
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
mkdir "$tmp/input"
cat > "$tmp/test.toml" <<'EOF'
[[rules]]
id = "synthetic"
description = "Synthetic scanner fixture"
regex = '''demo_[A-Z]{10}'''
EOF
printf 'demo_%s\n' ABCDEFGHIJ > "$tmp/input/synthetic.txt"
result=0
gitleaks dir --redact --config "$tmp/test.toml" "$tmp/input" > "$tmp/log" 2>&1 || result=$?
test "$result" = 1
grep -q 'leaks found' "$tmp/log"
if grep -q ABCDEFGHIJ "$tmp/log"; then exit 1; fi
echo 'synthetic detection passed'
