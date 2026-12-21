#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
mkdir -p .github/workflows
cp templates/ci/verify.yml .github/workflows/verify.yml
cp templates/ci/renovate.json renovate.json
cp templates/ci/release-please-config.json release-please-config.json
cp templates/ci/manifest.json .release-please-manifest.json
cp templates/pull-request/review.md .github/pull_request_template.md
