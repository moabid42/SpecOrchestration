---
name: refactoring
description: Refactor code for the current project.
---

Use the objective, affected paths and local decisions. Characterize existing behavior first. Change one boundary and compare outputs. Avoid unrelated formatting.
Run `go test -race ./...` for Go. Stop if a public interface changes. Record unchanged contract tests.
