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
