# Automation and activation

| Tool | State and rationale |
| --- | --- |
| Go 1.26.12, gofmt, vet, test, cover, build | Active local gates for the single Go profile. No external runtime modules. |
| Git hooks and raw message checker | Active per clone after install. Validate staged Go and whitespace, then one lowercase Conventional Commit line up to 100 bytes. Review the imperative meaning manually. |
| Codex | Project policy and eight [project skills](../README.md#use-the-codex-skills) are installed together. The CLI embeds the action checklists. |
| GitHub Actions | Configured for pull requests and main pushes. Requires remote execution to activate. Read-only checkout, no deployment credentials. |
| actionlint, Gitleaks and govulncheck | Pinned in the workflow. Use the same go install commands with a temporary GOBIN for local checks. Redact findings. |
| Renovate | Configuration only. Monday grouped updates, manual major review, no automerge. No GitHub App installed. |
| Release Please | Manifest only. No write workflow. Review release PR, version and changelog together before enabling any release. |
| Containers, deployment, other language suites | Unnecessary for a local Go CLI. No production service or migrations. |

The toolkit keeps these configurations for maintenance. New Go applications
only receive Renovate and Release Please files with
`spor bootstrap ../demo --profile go --automation`. Existing projects keep
their choices on update. The verification workflow is included either way.

The intended GitHub ruleset requires pull requests, the **Verify** status
from GitHub Actions and an up-to-date branch. Check actual run names and
permissions on a hosted PR before enabling protection. Audit full history
locally with `sh .engineering/commit-check.sh range BASE..HEAD`. For an
unborn baseline use HEAD only. The merge strategy must preserve compliant
subjects. The workflow checks the PR head, excluding the synthetic merge.

Verify action release tags against the upstream repositories before
changing SHA pins. Review tool release notes, update templates and regenerate
copies with `sh scripts/sync-ci.sh`. Run actionlint, the offline gate and
a disposable app before adoption. Keep unrelated repositories untouched.
Require explicit environment approval before publication or deployment.
Keep the toolkit manifest and CLI version in sync with the changelog.
The bootstrap template version belongs to the sample application.
Smoke test the version, doctor and a fresh bootstrap. Restore the last
reviewed build and revert the associated configuration commit on failure.

## Reproduce lifecycle evidence

From the checkout run `sh tests/smoke/install.sh` and
`sh tests/smoke/lifecycle.sh`. With the pinned Gitleaks binary on PATH
also run `sh tests/failure-cases/scanner.sh`. These tests use private
temporary paths and synthetic identities. They assert failure reasons,
restore the fixtures and delete their temporary homes on exit.
