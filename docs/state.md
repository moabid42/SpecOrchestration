# Project checkpoint

The 0.2.0 cleanup follows v0.1.1 at `6236a8a`. The two releases and
migration steps are recorded in the [changelog](../CHANGELOG.md) and
[upgrade guide](../README.md#upgrading-from-01x).

## Current decisions

- Use explicit actions and scoped tags. Free-text callers can run v0.1.1
  separately. See [ADR 002](adr/002-agent-actions.md).
- Maintain eight callable workflows in `skills/` and 17 action checklists
  in `checklists/`. Rebuild before previewing and syncing the managed copies.
- Bootstrap and skill exercises share Go decisions. New Go apps receive
  verification CI by default. Use `--automation` for optional app configs.
- Keep the Go toolchain pin and the reviewed evidence aligned. See
  [ADR 001](adr/001-local-go-cli.md).

## Verification and resume

The [verification record](verification.md#version-020) covers local tests,
migration and rollback. Review project overrides before an upgrade, especially
custom dependencies and instructions that still use free text. Hosted CI and
publication require separate verification and authorization.

Compare Git status and history with this checkpoint, run
`spor standards check --offline` and follow the
[workflow](../.engineering/workflow.md) for the next change.
