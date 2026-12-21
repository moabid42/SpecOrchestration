---
name: spor-implement
description: Build a requested feature or implement an agreed Spor plan, including tests, documentation and verification.
---

Follow “Deliver a change” in `.engineering/workflow.md`. For a handoff, find
the named plan and reconcile its revision, assumptions and remaining examples
with current changes. Resolve material scope differences. Prior authorization
does not transfer between sessions. For incomplete discovery resume
$spor-brainstorm. If a new product still needs a foundation, use
$spor-scaffold only when setup is requested. Reuse verified foundations
and go directly to implementation for existing features.

Use `spor context --action implement --path PATH` per component with relevant
tags. Identify the observable change and its compatibility boundary. Work
through the agreed slices, including migration and rollback where needed.

Use `--action test` and `--action docs` on their own paths. Complete verification,
diff review and checkpoint. Follow the workflow's local `--action commit`
step for each verified change.
Report evidence against each acceptance case, skipped checks and remaining risks.
