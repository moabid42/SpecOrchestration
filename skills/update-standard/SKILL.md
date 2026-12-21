---
name: update-standard
description: Remember, relax, retire or undo a project requirement or personal preference.
---

Checkpoint the objective, paths and checks. Apply a correction once unless
persistence is clear. Clarify ambiguous scope. Default to project and use
global only on explicit request. Use the chosen scope in every command.
Inspect `spor standards show project`, history and the applicable source.

Choose a stable ID and narrow trigger. For example, preview a requirement
with `spor standards diff project require --when tests --id database "Use a real test database."`.
Review the old and new wording, checks, conflicts and an example. Obtain
confirmation before weakening or changing shared enforcement. Replace diff
with apply and pass `--revision HASH` before the wording. Only pass
`--confirm` for an explicitly confirmed enforcement change.

Resolve a matching and unrelated context with their actual actions, paths
and tags. For the example use `spor context --action test --path PATH` and
`spor context --action docs --path README.md`. Test valid and invalid cases
for checks and a valid alternative for preferences. Update affected docs,
checks and pending work. Run `spor verify .`. For project changes follow
the workflow's local `--action commit` step separately from feature work.
Keep personal changes outside project commits.

Report the change ID and scoped undo command. For a required rule or changed
check, use `spor standards revert project --confirm ID` after confirmation.
For a simple preference use `spor standards revert project ID`. On failure
undo only this change, respecting confirmation and preserving later work.
Resume the checkpoint.
