# Project checkpoint

Version 0.2.1 adds structured product discovery and verified scaffolding
on top of v0.2.0 (`0b5116e`). See the [changelog](../CHANGELOG.md) and
[upgrade guide](../README.md#upgrading-from-020).

## Current decisions

- Use explicit actions and scoped tags. Free-text callers can run v0.1.1
  separately. See [ADR 002](adr/002-agent-actions.md).
- Maintain nine callable workflows in `skills/` and 17 action checklists
  in `checklists/`. Rebuild before previewing and syncing the managed copies.
- Use `spor-brainstorm` for iterative product discovery or focused feature
  design. Save incomplete discovery on request. The product-discovery
  action in `src/context.go` is read-only. Plan handoffs live in the
  existing project checkpoint.
- Use `spor-scaffold` only for requested setup. The managed Go foundation
  in `src/scaffold.go` and `profiles/go/` resolves projected standards before
  writing. Preserve existing work and stop on differing target files.
- Bootstrap and skill exercises share Go decisions. New Go apps receive
  verification CI by default. Use `--automation` for optional app configs.
- Keep the Go toolchain pin and the reviewed evidence aligned. See
  [ADR 001](adr/001-local-go-cli.md).

## Architecture documentation

The [architecture guide](architecture.md) traces a CLI test lookup through
the registry, explains write behavior and distinguishes local Git hooks
from verification and CI. The README, skills and standards guides link
to it. The separate GitHub wiki has a companion walkthrough and updated
0.2.x setup, context, standards and recovery pages.

Clean builds of 0.2.0 (`0b5116e`) and 0.2.1 (`d9cadea`) returned the
documented CLI, Go and Go test guidance plus the explanation checklist.
Removing the CLI tag excluded the parsing guide. Reviewed the examples
against the code, rendered both Mermaid diagrams and checked links.
Go tests, the offline check and `spor verify .` passed locally.
When updating the wiki, check the version on the default branch before
removing the 0.2.1 labels for scaffold and read-only product discovery.

## Local review workflow

The [workflow](../.engineering/workflow.md), Codex policy, commit and
release checklists and delivery skills now separate atomic local commits
from consent to push, publish or deploy. See [local review](skills.md#review-local-commits).
The template and managed copies must stay in sync after a rebuild.

`TestLocalCommitGuidance` in `src/actions_test.go` failed against the old
instructions and passed after the update. Go tests, `spor verify .`,
the lifecycle smoke test and a repeat update preview passed. The agent
follows this policy. Git itself does not enforce remote consent.
Keep the project and wiki commits local pending review.

## Registry audit fixes

The registry and context resolver now protect a missing policy index,
track both OpenAPI files, separate reserved package names, parse Go
requirements, check snapshot version boundaries and match package and
test paths. Regression cases in src and src/registry reproduced the failures
before repair. All Go tests and `spor verify .` passed after repair.
See [standards](standards.md) for recovery and routing.
Re-run discovery when adopting these inventory changes. Existing generated
Go checkers embed a copy of the scanner and need the same inventory.go
when updating projects that use the changed declarations.

## Setup and rollback audit fixes

Bootstrap validates the destination and checks new profile decisions in
memory. Scaffold rejects reserved module names before writing. The updater
can recover a recognized scaffold bundle left by v0.1.1. The setup and
integration regression tests failed before repair and passed afterwards.
Run `sh tests/smoke/migration.sh` with local release history to exercise
both [rollback routes](../README.md#roll-back-to-v011) and compare skill
overrides and history. Inspect the recovery preview before applying.

## Git verification audit fixes

The workflow checks every proposed commit after the toolkit's original
root on an initial push. The pre-commit hook uses Git's Go path filter
so quoted file names reach the staged formatting check. Both failures
were reproduced. The [commit smoke test](../tests/smoke/commits.sh)
passed locally in SHA-256 and SHA-1 checkouts. Rebuild the CLI before
updating managed hooks. See [automation](automation.md) for reproduction.
Hosted Actions execution remains unverified.

## Verification and resume

The [verification record](verification.md#version-021) covers local tests,
migration and rollback. Review project overrides before an upgrade, especially
custom workflows that reference the new skill. Hosted CI and
publication require separate verification and authorization.

Next, exercise the [interview and resume prompts](skills.md#discover-a-product)
with a user in a fresh Codex session. Compare Git status and history, run
`spor standards check --offline` and follow the
[workflow](../.engineering/workflow.md) for the next change.
