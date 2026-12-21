---
name: bug-fixes
description: Fix a defect for the current project.
---

Use the objective, affected paths and local decisions. Reproduce on synthetic input. Add a regression test, fix the cause and check adjacent cases. Keep user data out of logs.
Run `go test -count=1 ./...` for Go. Stop if a fix changes published behavior. Record a passing regression and updated docs.
