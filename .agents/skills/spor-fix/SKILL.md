---
name: spor-fix
description: Diagnose and repair a reported defect or regression in a Spor project, even when described only by symptoms.
---

Follow “Deliver a change” in `.engineering/workflow.md`. Compare the symptom
with the contract, callers and recent changes. Resolve
`spor context --action bug-fix --path PATH` with relevant tags even if the
report contains no bug keywords.

Use `--action test` to capture a minimal synthetic regression that fails for
the reported reason. If reproduction fails, narrow the cause and explain
uncertainty before claiming a repair. Fix the cause at its owner and rerun
the reproduction and neighboring cases.

Use `--action docs` for affected examples or troubleshooting notes. Complete
verification, diff review and checkpoint. Follow the workflow's local
`--action commit` step. Report the cause, failing and passing evidence and remaining limits.
