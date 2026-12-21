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
