# Architecture and execution

Spor tells a developer or coding agent which rules apply to a particular
file and task. Each command runs as a local process and exits. There is
no daemon, file watcher or model running inside Spor. Git hooks and hosted
checks have [separate triggers](#what-runs-automatically).

## Trace one request

From the [installed toolkit](../README.md#install-the-cli) at its Git root,
ask which guidance applies when explaining a Go test for the CLI.

```sh
spor context --action explain --path src/context_test.go --tag cli --explain --show-excluded
```

Look for these lines among the results.

```text
  matched prefer src go.cli from .engineering/standards/guides/cli-25a6634263.md (~16 tokens)
excluded docs . docs
[go-test] Put Test functions in _test.go files and run go test ./....
  matched action from checklists/explanation.md (~64 tokens)
```

The test filename brings in Go and testing guidance. The explicit `cli`
tag adds command parsing guidance. The action chooses the explanation
checklist. The caller reads and explains the code. The lookup itself
doesn't run tests.

```mermaid
sequenceDiagram
    participant Caller as Developer or agent
    participant CLI as spor context
    participant Registry as Go registry package
    participant Files as Project files
    Caller->>CLI: explain, src/context_test.go, cli
    CLI->>CLI: Validate flags and derive tags
    CLI->>Registry: Scan the checkout
    Registry->>Files: Inspect paths, declarations and decisions
    Registry-->>CLI: Component inventory
    CLI->>Registry: Resolve inventory offline
    Registry->>Files: Read index and evidence lock
    Registry-->>CLI: Index, lock and proposed changes in memory
    CLI->>CLI: Choose nearest scopes, then match triggers
    CLI->>Files: Read selected guides and project rules
    CLI->>CLI: Check digests and append embedded checklist
    CLI-->>Caller: Guidance and selection trace
```

The diagram follows the read-only example in this checkout. The registry
is a Go package in the same process. Here is where to follow each step.

1. [`run`](../src/main.go) dispatches to
   [`contextCommand` and `resolveContext`](../src/context.go). The parser
   expects exactly one action, a local relative path and a positive budget.
2. [`actionTags`](../src/actions.go) combines `explain`, `go`, `tests` and
   `cli`. Drop `--tag cli` and the [project decision](../.engineering/decisions.json)
   with trigger `go.cli` no longer matches. Dots mean all terms must match.
3. [`cover`](../src/context.go) calls [`Scan`](../src/registry/inventory.go)
   once. The inventory describes detected components, versions and scopes.
   The path narrows **selection** after a repository-wide scan. It does
   not restrict discovery to a single file.
4. [`ResolveInventory`](../src/registry/discovery.go) reuses verified
   entries for unchanged components and looks for evidence for new,
   changed or pending entries. A new guide can be used in memory.
5. [`contextRequest.resolve`](../src/context.go) selects the nearest
   enclosing directory for each topic, then checks the trigger. A narrower
   rule can hide a broader one even when the narrower trigger fails.
   [`TestNearestScopeBeforeTriggers`](../src/context_test.go) reproduces
   this case. A mismatched guide hash stops the request.
6. [`selectRules`](../src/rules.go) adds matching project rules and any
   opted-in personal rules. Different matching rules with the same ID
   stop selection if either is required. The CLI then appends the
   [action checklist](../checklists/explanation.md) from the binary.
   An over-budget result includes a warning and keeps the guidance intact.

## Where the parts live

| Responsibility | Source of truth | What the caller sees |
| --- | --- | --- |
| Decide what work to do | [Codex policy](../adapters/codex/policy.md) and [skills](../skills/) | The agent picks the action, target and tags. A shell user can supply them directly. |
| Supply the shipped defaults | [`Assets`](../assets.go) and [action map](../src/actions.go) | The build embeds skills, checklists, templates and profiles. Rebuild to change bundled content. |
| Install the project integration | [`integrateWithOutput`](../src/integration.go) | A marked instruction block, workflow, skill files and local hooks. `.engineering/managed.json` records ownership and hashes. |
| Select a skill version | [`loadSkills`](../src/skill_store.go) | Project overrides take precedence over opted-in personal versions and defaults. [Inspect or change a skill](skills.md) through the CLI. |
| Record evidence and policy | [Registry package](../src/registry/) | Under `.engineering/standards/`, `stack.yaml` describes components, `index.yaml` routes guides, `sources.lock` records evidence and `overrides.yaml` points to explicit rules. |

The CLI depends on the registry in one direction. The
[toolkit verification script](../scripts/verify.sh) checks this boundary.
Generated Go projects can run their own [offline checker](../src/bootstrap.go)
using embedded registry sources without installing Spor in CI. See
[ADR 001](adr/001-local-go-cli.md) for the packaging decision and
[ADR 002](adr/002-agent-actions.md) for why the caller chooses the action.

## When files change

**`--action explain` is read-only. `--explain` prints a trace.** For
example, a `review` lookup with `--tag server --tag pagination --explain`
can add API, list and pagination guides and record the new topics in
`.engineering/standards/topics.json`.

| Invocation | Effect in this checkout's version |
| --- | --- |
| `context` with `explain`, `audit`, `brainstorm` or `product-discovery` | Resolves offline. Newly discovered topics and guides stay in memory. |
| Other `context` actions, including `review` and `docs` | May persist topics, guides and registry metadata **before** final selection. Inspect the diff even if a later rule conflict stops output. |
| `standards discover` | Reconciles the inventory on disk. Add `--dry-run` to preview. `standards refresh --dry-run` also revisits verified evidence. |
| `standards check --offline` | Compares the saved inventory with a fresh scan, validates evidence and checks project policies without writing. |
| `verify .` | Runs the offline check first, then executes project code. Use only in trusted checkouts. |

[Evidence lookup](../src/registry/research.go) can fetch a fixed HTTPS URL
from a configured `SPOR_LIBRARY` when a matching entry lacks a snapshot.
`SPOR_OFFLINE=1` disables these requests. A discovery preview can still
use the network unless offline. External tools invoked by project scripts
control their own network access. See [standards discovery](standards.md)
for library setup and review.

### How setup protects existing work

- [Install and update](../src/integration.go) compare managed content
  with recorded hashes. A changed block or unowned hook stops the plan.
  Preserve local edits and inspect `spor update . --dry-run` before applying.
- [Bootstrap](../src/bootstrap.go) prepares a new repository in a sibling
  temporary directory, checks discovery before and after generation,
  installs the integration and renames the directory into place. A repeat
  run on a recognized target updates integration only.
- [Scaffold](../src/scaffold.go) works in a managed repository. It checks
  the integration and hooks, rejects differing target files and validates
  the projected stack before writing the foundation and registry together.
  [Setup and rollback](../README.md#scaffold-a-go-foundation-in-a-managed-repository)
  cover the files the project keeps.

[`Plan.WriteRemoving`](../src/registry/store.go) checks paths before
writing, skips identical content and replaces files by rename. If a later
file operation fails, it attempts to restore earlier changes in that plan.
Keep a backup for recovery across commands.

## What runs automatically

| Trigger | Work performed |
| --- | --- |
| A Git commit in an installed clone | [`pre-commit`](../templates/hooks/pre-commit) checks staged whitespace and compares staged Go files with `gofmt`. [`commit-msg`](../templates/hooks/commit-msg) checks the proposed message. Reinstall hooks after cloning. |
| A pull request or push to `main` with Actions enabled | The [toolkit workflow](../.github/workflows/verify.yml) audits commit messages, runs native verification and adds scans and smoke tests. [Automation](automation.md) lists activation requirements. |

Run **`spor verify .`** explicitly for local verification. After
[`Check`](../src/registry/check.go) passes, [`verify`](../src/bootstrap.go)
runs `sh scripts/verify.sh` if present. Otherwise it runs Go vet, test and
build in order for a Go module. Other projects need a verification script.

A successful context lookup covers the selected guidance. Verification
checks the entire registry, including [required project file checks](../src/registry/policy.go).
For example, an unrelated damaged guide can pass unnoticed during selection
and fail the offline check. Compare [`TestOnlyRequestedGuides`](../src/context_test.go)
with [`CheckEvidence`](../src/registry/check.go). To investigate, run
`spor standards check --offline` and inspect the named guide and its
history before accepting any changes.
