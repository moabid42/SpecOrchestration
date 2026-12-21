# Let the agent choose the action

The request “Users see an empty greeting” describes a symptom. The agent
can inspect the expected behavior and decide whether this needs a fix or
a new feature. A keyword rule needs a particular phrase to make that
distinction. Both approaches can still use the same local CLI from
[ADR 001](001-local-go-cli.md).

## Decision

Codex chooses the action, target and domain terms. A project skill guides
the conversation or change. Spor selects scoped rules and one compact
checklist from `checklists/` for each step. The agent interprets the results, writes tests
and docs, runs verification and reports the outcome.

```mermaid
flowchart TD
    U["User request"] --> A["Codex chooses a skill and component"]
    A --> C["spor context with action, path and tags"]
    C --> I["Scan once and resolve the local registry"]
    I --> G["Select scoped guides and one Markdown checklist"]
    G --> D{"Current goal"}
    D -->|Discuss| B{"New product?"}
    B -->|Yes| N["Interview and agree on a specification"]
    N -->|Setup requested| S["Scaffold and verify the foundation"]
    B -->|No| P["Agree on a focused feature plan"]
    S -->|Implementation requested| A
    P -->|Implementation requested| A
    D -->|Explain or audit| R["Report evidence and limits"]
    D -->|Change code| T["Resolve tests, code and docs for their paths"]
    T --> V["Run spor verify and review the diff"]
    V -->|Verified| K["Commit locally unless the user opts out"]
    K --> L["Report the hash and subject for review"]
```

For a regression in a Go test file, free text can select the test
checklist before checking for a bug. Explicit `bug-fix` retains the Go
test guidance and selects the defect checklist. When writing the
regression itself, the agent requests `test`. The transition release v0.1.1
retains `--task`. Version 0.2.0 removes the classifier so every lookup has
one explicit action. See the [migration guide](../../README.md#upgrading-from-01x).

## Consequences

The agent can omit an important tag. Check applicable trigger metadata
and use `--explain --show-excluded` to investigate. New domain terms
can be used in project rules without changing Go. The CLI still owns
the action vocabulary, built-in topic defaults, integrity checks and
soft budget estimate. It scans once per invocation and keeps no persistent
source index. Read-only actions resolve new evidence in memory offline.
Their results may differ from later online discovery.

The [project skills](../../README.md#use-the-codex-skills) can hand off
a saved plan across chats. The user controls chat history and authorizes
implementation. The agent makes one local commit per verified change
by default. Each push, publication or deployment needs explicit user
consent for the action and target. Spor does not launch a model or change
sessions.
