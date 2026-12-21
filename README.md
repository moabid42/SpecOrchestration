# SpecOrchestration

`spor` is a local CLI that gives coding agents the engineering rules
for a specific change. The agent chooses an action and a file. Spor
returns the relevant project guidance and one checklist, then exits.

| I want to… | Start here |
| --- | --- |
| See what runs and which files can change | [Architecture and execution](docs/architecture.md) |
| Set up a checkout | [Install](#install-the-cli) · [Adopt a repository](#adopt-an-existing-repository) · [Start a Go app](#start-a-go-application) |
| Follow a task from idea to verification | [Codex skills](#use-the-codex-skills) · [Project wiki](https://github.com/moabid42/SpecOrchestration/wiki) |
| Diagnose a missing rule | [Trace selection](docs/standards.md#task-routing) · [Check evidence](docs/standards.md) |

## Install the CLI

From this checkout with Go 1.26.12 and Git on macOS or Linux, run

```sh
./scripts/install.sh
export PATH="$HOME/.local/bin:$PATH"
spor --version
spor doctor
```

Set `PREFIX` to choose another installation root. The installer builds this
checkout and checks its SHA-256 receipt before each replacement or removal.
Run `./scripts/install.sh uninstall` with the same prefix to remove the binary.
For rollback, rebuild a previous reviewed checkout using the same installer.
Run `go test ./...` and `tests/smoke/install.sh` to test without a user install.

Try a read-only lookup at the root of this checkout.

```sh
spor context --action explain --path src/context_test.go --tag cli --explain
```

Look for the CLI, Go and Go test guides followed by the explanation
checklist. The file selects testing guidance while the action selects
the checklist. [Follow this request through the code](docs/architecture.md#trace-one-request)
or [review offline coverage](docs/standards.md) with
`spor standards check --offline` before committing.

## Upgrading from 0.2.0

Rebuild with `./scripts/install.sh`, review `spor update . --dry-run` and
run `spor update .` in each managed checkout. Check `spor skills validate`
and review overrides with `spor skills list` and `spor skills diff NAME`.
Overrides remain complete snapshots. A custom skill named `spor-scaffold`
takes precedence. Product discovery now resolves offline without persisting
standards. Run `spor standards discover` explicitly when adopting decisions.

To roll back, first review custom references to the new skill and back
up local changes. Rebuild the v0.2.0 checkout and preview and run its
`spor update .`. This removes the unchanged bundled scaffold skill.
Generated foundation files belong to the project and survive an update.

## Upgrading from 0.1.x

Version 0.2.0 removes `spor context --task`. Migrate scripts, personal
instructions and project overrides to `--action` with explicit domain
tags. For example, run `spor context --action review --tag cli --path src`.
See [task routing](docs/standards.md#task-routing) for other examples.
Rebuild the CLI before previewing and applying `spor update .`.

For callers that still need free text, install the tagged v0.1.1 build
alongside the current CLI. From this toolkit checkout run

```sh
legacy=$(mktemp -d)
git archive v0.1.1 | tar -xf - -C "$legacy"
PREFIX="$HOME/.local/spor-0.1.1" sh "$legacy/scripts/install.sh"
"$HOME/.local/spor-0.1.1/bin/spor" --version
```

Use that separate binary only for legacy queries. Manage project upgrades
with the current build. Remove the older installation with
`PREFIX="$HOME/.local/spor-0.1.1" sh "$legacy/scripts/install.sh" uninstall`
and remove the temporary source directory afterwards.

## Adopt an existing repository

From its Git root after reviewing the target and existing hooks, run

```sh
spor install --scope project --dry-run
spor install --scope project
spor standards discover
spor standards check --offline
spor context --action review --tag cli --path src --explain
```

Codex uses the managed block in AGENTS.md or the existing AGENTS.override.md
and [project skills](https://developers.openai.com/codex/skills/) in
`.agents/skills/`. If they don't appear, restart Codex. Other hosts
can dispatch the same policy from Claude Code's
CLAUDE.md, Cursor project rules, OpenCode AGENTS.md or Copilot repository
instructions. Only Codex integration is implemented.

Re-run project install after cloning to activate local Git hooks. Preview
changes with `spor update . --dry-run` and apply with `spor update .`.
Use `spor uninstall --scope project --dry-run` then remove the flag to
remove integration. Registry decisions, rules, app code and CI stay with
the project. Uninstall retains the commit checker when a GitHub workflow
references its path. Reinstall accepts the matching retained script. Update
previews removal of retired, unchanged managed skills. Edited copies stop
the update and project overrides remain active. An existing hook, custom hook path or edited managed block
stops installation. Keep a clean commit or private backup before adoption.

## Use the Codex skills

After upgrading the binary, run `spor update . --dry-run` and `spor update .`
in an existing managed project. New installs and bootstraps include the
skills automatically. Type these prompts in Codex.

| Skill | Example request |
| --- | --- |
| `$spor-brainstorm` | Help me design an invoice manager for freelancers. |
| `$spor-scaffold` | Follow “Invoice Manager MVP” in docs/state.md and verify the foundation. |
| `$spor-implement` | Add a greeting prefix while preserving the default output. |
| `$spor-fix` | Users with whitespace-only names see an empty greeting. Restore the fallback. |
| `$spor-audit` | Review the local CLI and its installation hooks for security risks. |
| `$spor-explain` | Explain how a greeting is built, then write docs/greeting.md with a Mermaid diagram. |
| `$spor-improve` | spor-implement Include a command and observed result for user-visible CLI changes. |
| `$spor-create` | spor-trace Explain how a greeting input becomes output without editing files. |
| `$update-standard` | Remember a project rule for future tests. |

For each verified change, the agent makes an atomic **local commit**
with its tests and docs and reports the hash and subject for review.
Say “leave this uncommitted” to review a working tree diff instead.
Pushes, wiki publication, releases and deployments each need your explicit
consent for the action and destination. See [local review](docs/skills.md#review-local-commits).

Audits leave the tree unchanged. Explanations start in plain language
and trace the code before optionally saving a guide.

To inspect a workflow, ask `$spor-explain spor-implement` or run
`spor skills show spor-implement`. Ask `$spor-improve spor-implement`
for suggestions. Give a specific change to have Codex draft, test and
apply it. The [skill guide](docs/skills.md) covers inspection, personal
and project versions, disposable exercises and undo.

For a new product, describe your idea in ordinary language. Codex uses
the repository and your request to choose between a discovery interview
and focused feature design. It recommends one decision at a time and
can save a specification and ordered implementation plan on agreement.
Request a partial checkpoint to pause, or say “chat only” to avoid writes.
See the [discovery and setup walkthrough](docs/skills.md#discover-a-product).

To resume a brainstorm, use the generated prompt in the same checkout,
for example `$spor-implement Follow “Greeting fallback” in docs/state.md`.
Continue in place or use the [Codex CLI commands](https://developers.openai.com/codex/cli/slash-commands/)
`/clear` or `/new` before pasting it for a fresh chat. Use `/fork` to
explore a different direction with the conversation intact. An uncommitted
plan stays in the original checkout.

See [action routing](docs/standards.md#task-routing) for CLI examples and
[the design decision](docs/adr/002-agent-actions.md) for the workflow diagram.

## Roll back to v0.1.1

Back up the project and check custom workflows against the older parser.
Preview with `spor update . --dry-run` and apply with `spor update .`
using v0.2.0 first so it retires the bundled scaffold skill. Repeat with
v0.1.1. Run `spor skills validate` and `spor verify .` at each step.
To return, preview and apply with the rebuilt current CLI.

If you already went directly to v0.1.1, its updater may have left an
untracked scaffold entry in the managed skills directory. The current
update preview prints `recover .agents/skills/spor-scaffold/SKILL.md`
when that file matches the original 0.2.1 or current bundle exactly.
Review recovery before applying. Edited files still require reconciliation.

## Scaffold a Go foundation in a managed repository

After agreeing on the stack and requesting setup, run the following at a
trusted, installed Git root. For a new empty directory, initialize Git and
[install Spor](#adopt-an-existing-repository) there first. Choose the Go
module path before generating files. The default is `example.local/app`.
Go reserves device names such as `CON` and `NUL` in module paths on all platforms.

```sh
spor standards discover
spor scaffold . --module example.org/invoices --dry-run
spor scaffold . --module example.org/invoices
spor standards check --offline
spor verify .
```

The Go profile adds a pinned module, formatting defaults, a runtime pin
test, offline checker, native verification script, CI with security scans
and `docs/development.md`. It validates the installed integration and
hooks. It leaves product code, README, checkpoint and existing editor
preferences alone. Review the preview before applying. A differing target
file stops the operation. Identical files are skipped on repeat runs.
Use the same module path for subsequent previews. Review generated scripts
before execution. Hosted checks only run after your own CI activation.

For rollback, keep a backup or clean baseline before setup. Remove only
the new files shown by the preview and restore changed registry files
from that baseline. Run `spor standards check --offline` again.
Other stacks use the agreed native setup via `$spor-scaffold`.

## Start a Go application

Choose an unused path outside any repository with an existing parent.
Put the destination before any flags. Use an explicit path like `./-demo`
for a name starting with a dash. Preview checks profile decisions,
including conflicts with the Go pin, before creating any files.

```sh
spor bootstrap ../demo --profile go --dry-run
spor bootstrap ../demo --profile go
spor verify ../demo
(cd ../demo && NAME=Ada go run .)
```

New Go projects include verification CI and a changelog. Add `--automation`
to the first bootstrap command and its preview to include Renovate and
Release Please configuration. This recreates the 0.1.x template selection.
Rerunning bootstrap preserves existing project files. It does not activate
hosted apps or publish anything.

The example prints `Hello, Ada!`. Discovery precedes source generation.
Re-running bootstrap checks the integration without replacing application
files. The scaffold includes its own Go offline checker, independent of the
installed binary. No external modules require a lockfile.

Only verify trusted checkouts. `spor verify .` validates evidence and runs
`sh scripts/verify.sh` or Go vet, test and build for an adopted Go module.
For another stack supply a reviewed native scripts/verify.sh. Keep this
entry independent from spor verify. The toolkit gate uses a 60% statement
floor from the initial 64% baseline. The sample uses its measured 80%
floor plus a separately executed application example. Run the same script
from a clean checkout before installation.

See [automation and release controls](docs/automation.md) for tool status, upgrades and hosted checks.

See the [local verification record](docs/verification.md) for tested behavior,
scope limitations and the implementation history.
