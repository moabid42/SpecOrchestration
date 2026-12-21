---
name: spor-fix
description: Diagnose and repair a reported defect or regression in a Spor project, even when described only by symptoms.
---

Read `.engineering/workflow.md` and compare the report with the current
contract. Trace the relevant entry point, callers and recent changes.
Run `spor context --action bug-fix --path PATH` per affected component,
adding domain tags where relevant. Follow that checklist even if the
report contains no bug keywords.

1. Reproduce with minimal synthetic input. Distinguish expected and observed
   results. Resolve `--action test` on the test path and capture a regression
   that fails for the same reason. If reproduction fails, narrow the cause
   with evidence and report uncertainty before claiming a repair.
2. Fix the cause at its owner. Re-run the regression, neighboring cases and
   the original reproduction. Check that the public contract still holds.
3. Resolve `--action docs` for affected examples or troubleshooting notes
   and update them autonomously. Finish the workflow including `spor verify .`,
   diff review and checkpoint. Use `--action commit` only with authorization.
   Report the cause, red and green evidence and remaining limits.
