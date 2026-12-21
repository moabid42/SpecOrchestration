---
name: update-standard
description: Remember, relax, retire or undo a project requirement or personal preference.
---

Checkpoint the objective, paths and checks. A correction applies once unless
persistence is clear. Ask once about ambiguous scope. Infer the narrowest
trigger. Inspect `spor standards show project` and the applicable source.
Preview `spor standards diff project require --when tests --id database "Use a real test database."`
and show the old and new wording, checks, conflicts and one example.
Use global only on explicit request. Stop for weakening or shared enforcement
until confirmed. Replace diff with apply and include --revision from preview.
Test a valid and invalid case for each check and a valid alternative for a
preference. Re-run `spor context` and `spor verify .`. Update affected docs,
checks and pending solution. Commit policy separately only with permission.
Report change ID and `spor standards revert project ID`. On failure revert
this change only, preserving later work. Resume the checkpoint.
