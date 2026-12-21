---
name: dependencies
description: Update dependencies for the current project.
---

Use the objective, affected paths and local decisions. Review the official migration notes and direct dependency delta. Update pins and lockfiles. Inspect vulnerability reports and rollback options.
Run `go mod verify && spor standards discover && spor verify .` for Go. Stop if a major upgrade changes a contract. Record reviewed locks and check results.
