# Project checkpoint

Version 0.2.1 adds structured product discovery and verified scaffolding
on top of v0.2.0 (`0b5116e`). See the [changelog](../CHANGELOG.md) and
[upgrade guide](../README.md#upgrading-from-020).

## Current decisions

- Use explicit actions and scoped tags. Free-text callers can run v0.1.1
  separately. See [ADR 002](adr/002-agent-actions.md).
- Maintain nine callable workflows in `skills/` and 17 action checklists
  in `checklists/`. Rebuild before previewing and syncing the managed copies.
- Use `spor-brainstorm` for iterative product discovery or focused feature
  design. Save incomplete discovery on request. The product-discovery
  action in `src/context.go` is read-only. Plan handoffs live in the
  existing project checkpoint.
- Use `spor-scaffold` only for requested setup. The managed Go foundation
  in `src/scaffold.go` and `profiles/go/` resolves projected standards before
  writing. Preserve existing work and stop on differing target files.
- Bootstrap and skill exercises share Go decisions. New Go apps receive
  verification CI by default. Use `--automation` for optional app configs.
- Keep the Go toolchain pin and the reviewed evidence aligned. See
  [ADR 001](adr/001-local-go-cli.md).

## Verification and resume

The [verification record](verification.md#version-021) covers local tests,
migration and rollback. Review project overrides before an upgrade, especially
custom workflows that reference the new skill. Hosted CI and
publication require separate verification and authorization.

Next, exercise the [interview and resume prompts](skills.md#discover-a-product)
with a user in a fresh Codex session. Compare Git status and history, run
`spor standards check --offline` and follow the
[workflow](../.engineering/workflow.md) for the next change.
