# Changelog

## 0.2.1

### Product discovery and scaffolding

- Use `$spor-brainstorm` for an iterative product interview or a focused feature discussion. Save an agreed specification and plan, or request a partial checkpoint and resume at the next question.
- Resolve `product-discovery` offline and in memory. Run `spor standards discover` explicitly to persist evidence after stack selection.
- Use `$spor-scaffold` to establish and verify an agreed foundation before handing off to `$spor-implement`. Existing features skip setup.
- Preview a Go foundation with `spor scaffold . --module example.org/invoices --dry-run` in an installed Git root. Keep existing plans, stop on file conflicts and rerun safely. The existing `bootstrap` command still creates sample projects and custom adapters.

See the [upgrade and rollback instructions](README.md#upgrading-from-020) to refresh the nine bundled workflows and review overrides.

## 0.2.0

### Breaking changes

- Replace free-text `spor context --task` with `--action` and explicit tags. Use [v0.1.1 alongside the new CLI](README.md#upgrading-from-01x) for old callers.
- Pass `--automation` to include Renovate and Release Please in a new Go project. Verification CI remains enabled. Existing files are preserved.
- Update tooling that reads checklist paths to use `checklists/NAME.md`. The eight callable workflows remain under `skills/`.
- Go callers should use `Plan.Commit()` to write or `Plan.Write(true, out)` to preview. Discovered rules ignore the retired `Check` field. Required policy checks remain enforced.

### Fixes

- Remove retired, unchanged managed skills on update. Preserve overrides, reject edited copies and roll back file changes after write failures.
- Check custom skill dependencies during inspection, exercises and removal. Reject malformed action names.
- Preserve the commit checker when retained GitHub workflows reference it.
- Use the same CLI guidance in skill fixtures and generated Go projects. Verify all bundled workflows and report literal action counts.
- Correct rule rollback instructions and document the limits of lockfile coverage.

### Maintenance

- Expand read-only audits to cover obsolete behavior and dependencies. Consolidate common delivery instructions in the workflow.
- Derive the Go profile version from `.go-version`. Package only registry sources required by the standalone checker.
- Remove the unused decision template and global policy placeholder. Create personal standards in an explicit private directory.

## 0.1.1

- Route work through 17 explicit actions with scoped tags and checklists. Keep free-text routing for existing callers.
- Resolve brainstorm, audit and explanation requests offline without changing the registry.
- Add seven Codex workflows alongside update-standard, including plan handoffs across chats.
- Inspect, compare, validate and test workflows in disposable Go projects.
- Preserve project and personal overrides with revision checks, history and reversible edits.

## 0.1.0

- Build and install spor from source with a local SHA-256 receipt.
- Discover project standards, check evidence offline and select task guidance.
- Review, apply and reverse scoped policy changes with history.
- Install project-local Codex instructions and Git hooks with conflict checks.
- Bootstrap a tested Go application or a custom verification adapter.
- Audit raw commit ranges and run local and CI verification.
