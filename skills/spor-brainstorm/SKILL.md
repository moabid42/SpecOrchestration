---
name: spor-brainstorm
description: Discuss a proposed feature, compare approaches and turn an agreed direction into a resumable Spor implementation plan.
---

Read the project workflow and existing checkpoint. Inspect relevant code
and run `spor context --action brainstorm --path PATH` per component with
applicable tags. Keep exploration read-only. Use the checklist to compare
options. Offer a recommendation with trade-offs and ask only questions
that materially change the outcome. Let the user steer the discussion.

When the user requests a plan or settles the direction, save a named
Markdown plan in the project's existing checkpoint (default `docs/state.md`).
Resolve `--action docs` first. Preserve unrelated work. If the user wants
chat only, give the plan inline. Include enough to resume without the chat.

- Record the goal, exclusions, revision, relevant paths and local changes.
- Separate decisions and rationale from assumptions and open questions.
- Order the implementation slices. Give each an observable acceptance
  example, failure case, test command and affected docs. Include risks,
  verification, rollback where needed and the first outstanding step.

Read back the saved section. Supply a copyable prompt with the real path
and heading, such as `$spor-implement Follow “Greeting fallback” in docs/state.md`.
Offer to continue here. For Codex CLI, the user can run `/clear` or `/new`
for fresh context, or `/fork` to keep the discussion in a separate chat.
Use the same checkout so uncommitted plans are visible. Never claim to
reset a session or start coding without an implementation request.
