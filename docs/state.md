# Project checkpoint

This repository is the first managed project. The implementation starts
at deb41cf on feat/spor. Go 1.26.12, Codex project instructions and a
sequential workflow are the accepted choices. See [ADR 001](adr/001-local-go-cli.md).

## Resume

Compare `git status --short --branch` and `git log -5 --oneline` with the
latest change. Run `spor standards check --offline` and resolve context
for one task and component. Re-run `spor verify .` after changes.
The [workflow](../.engineering/workflow.md) lists the required steps.

The local installation, clean checkout, bootstrap, offline coverage,
action routing, inverse policy changes and negative tests passed. See the
[verification record](verification.md). No open product decisions.
Before any hosted activation, verify the actual check name and obtain
authorization for protection, app installations, releases or deployment.

## Codex workflow handoff

The agent now selects actions and domain tags. See [ADR 002](adr/002-agent-actions.md).
The resolver in `src/` shares one inventory with discovery. The Codex
adapter, workflow template and `skills/` ship together. Update the managed
copies using the rebuilt CLI after editing their sources.

The offline check, Go tests, race detector, install and lifecycle suites,
skill discovery and a two-session plan handoff passed locally. The
[verification record](verification.md) describes the exercise. Existing
projects need the rebuilt binary before updating the managed integration.
Review the feature branch before merging. No hosted changes were made.

## Skill management handoff

Starting at 6040a65 on feat/codex-workflows, `src/skills.go`,
`src/skill_store.go` and `src/skill_testbed.go` add inspection, versioned
edits and disposable checks. The installer preserves project changes.
Codex handles explanation, drafting and behavioral exercises. See the
[guide](skills.md) and [verification record](verification.md#skill-management).

Independent creation and improvement exercises passed and were rolled back.
Personal versions require explicit configuration. Compare a changed bundle
before refreshing a project override. Review the branch before merging
and use the rebuilt CLI for managed upgrades.
