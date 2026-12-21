# SpecOrchestration

Use `spor` to manage scoped engineering guidance for coding agents.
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

Read [standards discovery](docs/standards.md) to add a component or
review offline coverage. Run `spor standards check --offline` before committing.

## Adopt an existing repository

From its Git root after reviewing the target and existing hooks, run

```sh
spor install --scope project --dry-run
spor install --scope project
spor standards discover
spor standards check --offline
spor context --task "review CLI command handling" --path src --explain
```

Codex uses the managed block in AGENTS.md or the existing AGENTS.override.md
and the project skill in .agents/skills/update-standard. Restart the host after
installation. Other hosts can dispatch the same policy from Claude Code's
CLAUDE.md, Cursor project rules, OpenCode AGENTS.md or Copilot repository
instructions. Only Codex integration is implemented.

Re-run project install after cloning to activate local Git hooks. Preview
changes with `spor update . --dry-run` and apply with `spor update .`.
Use `spor uninstall --scope project --dry-run` then remove the flag to
remove integration. Registry decisions, rules, app code and CI stay with
the project. An existing hook, custom hook path or edited managed block
stops installation. Keep a clean commit or private backup before adoption.

## Start a Go application

Choose an unused path outside any repository with an existing parent.

```sh
spor bootstrap ../demo --profile go --dry-run
spor bootstrap ../demo --profile go
spor verify ../demo
(cd ../demo && NAME=Ada go run .)
```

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
