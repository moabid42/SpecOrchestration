# Changelog

## Unreleased

- Package only registry sources required by the standalone Go checker.
- Retire unchanged managed skills safely, protect custom dependencies and preserve the checker needed by CI after uninstall.
- Share bootstrap decisions with skill tests, report action counts and exercise all bundled workflows.
- Expand audit coverage and correct rule rollback instructions.

- Separate action checklists from installed skills and use the toolkit Go pin in generated profiles.
- Ignore the obsolete discovered Check field. Project policy checks remain enforced.

- Remove free-text `context --task`. Use `--action` and explicit tags, or keep v0.1.1 for legacy callers.
- Make Renovate and Release Please configuration opt-in with `bootstrap --automation` for new Go projects.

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
