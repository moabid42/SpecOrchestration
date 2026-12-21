---
name: architecture-review
description: Review architecture for the current project.
---

Use the objective, affected paths and local decisions. Trace dependencies from the entry point. Compare two reversible designs on the same acceptance case. Record trade-offs in an ADR.
Run `go list -deps ./...` for Go. Stop if a migration or new permission is needed. Record a tested choice and dependencies.
