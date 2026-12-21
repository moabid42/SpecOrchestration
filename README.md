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
