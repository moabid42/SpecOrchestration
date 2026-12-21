---
name: writing-tests
description: Write a test for the current project.
---

Use the objective, affected paths and local decisions. Choose an observable boundary. Arrange a controlled input and assert the behavior. Run red for the expected reason, then green. Keep integration coverage for persistence.
Run `go test -count=1 ./...` for Go. Stop if the failure is unrelated. Record red and green output.
