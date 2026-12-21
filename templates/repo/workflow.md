# Work one verified slice at a time

Compare Git status and history with the latest project checkpoint and any
existing OpenSpec, Spec Kit or GSD state. Use one checkpoint (default
`docs/state.md`). Keep the objective, decisions, changed paths, completed
checks, risks and next step. Commit locally after verifying each requested
change unless the user asks to leave it uncommitted. A push, publication
or deployment requires explicit user consent for that action and target.
This includes pushing a wiki. Never infer consent from a local commit,
successful checks or a request for review.

At the Git root run `spor context --action NAME --path PATH` per component
and action. Choose the most specific relevant file. Add `--tag TERM` for
each relevant project trigger in the scoped index and overrides, including
domain terms such as `cli`, `server` with `pagination`, or `retry`. Use
`spor context --help` for actions. Re-resolve on scope changes. Follow
the checklist. Avoid unrelated modules.

For discussion, security review or a question, use `brainstorm`, `product-discovery`,
`audit` or `explain`. These lookups are offline and read-only. Report coverage
gaps. Keep the tree unchanged for discussion and review. For an agreed
plan, requested checkpoint or guide, use the docs workflow on that artifact
and finish the delivery steps below. Leave previews and chat-only work
uncommitted.

## Deliver a change

1. For a new product resolve `product-discovery`. Reuse agreed decisions.
   Use $spor-brainstorm to resolve consequential gaps progressively with
   recommendations until the first slice has clear acceptance examples.
   Use $spor-scaffold only on a setup request. Existing features skip setup.
   Run `spor standards discover` before scaffolding and after stack changes.
   Resolve `discover-standards` for missing evidence. Stop for binding conflicts. Use
   `spor standards check --offline`.
2. Resolve `implement` or `bug-fix` for the affected code. For other work
   select the matching action, such as `refactor`, `dependencies` or `ci`.
   Compare reversible alternatives against the same examples.
3. Handle tests and docs without waiting for a separate request. Use the
   selected stack's native commands. For Go, inspect dependencies with
   `go list -deps ./...`, verify modules with `go mod verify` and run
   `go test -count=1 ./...`. Include `go test -race ./...` for refactors
   and concurrent code where supported. Resolve
   `test` on the test path, demonstrate the expected failure, implement,
   run green and refactor. Stop repeating identical failures and record
   evidence. Resolve `docs` on affected pages, update behavior, examples
   and setup as needed and verify the examples.
4. Run `spor verify .` in a trusted checkout. Inspect staged and unstaged
   changes and new files. Fix issues and rerun. Keep a regression or
   verified solution note for durable lessons. Save the checkpoint.
5. Resolve `spor context --action commit --path PATH` for each verified
   change. Check the branch and both diffs. Stage only your changes for
   one objective, including related tests and docs. Review the full staged
   patch and make one atomic local commit per objective in each repository.
   Preserve unrelated edits and staging. If checks fail or changes cannot
   be isolated, report the blocker. Never bypass hooks.
6. Report the repository, commit hash and subject, checks, remaining risks
   and any uncommitted work. Leave the commits local for review. Push,
   publish or deploy only with explicit user consent for the specific
   action and destination.

## Change a skill

For a requested skill edit, default to the project. Only use personal scope
on explicit request. Add `--scope personal` to each skill command then.
Keep personal drafts, reports and history outside the project. If maintaining
Spor's shipped defaults by request, edit `skills/NAME/SKILL.md` in the
toolkit, test, rebuild and preview `spor update .` before syncing instead.

1. For project changes resolve `implement` and `test` on the intended
   `.agents/skills/NAME/SKILL.md` path. Never hand-edit the managed copy.
   Run `spor skills diff NAME --file FILE` on the complete Markdown draft.
   Check the patch for conflicts and unintended changes.
2. Run `spor skills test NAME --file FILE --keep`. In the disposable project,
   use the draft on a realistic example and check an adjacent failure or
   exclusion. Adapt the printed exercise to the requested change. Inspect
   outputs, side effects and any regression. Keep tests local, use synthetic
   inputs, and skip external actions. Report what actually ran. Remove
   only the disposable workspace you created after inspection.
3. Apply the reviewed draft with `spor skills apply NAME --file FILE --revision HASH --reason "why"`
   using the preview revision. On stale state, inspect again. Check
   `spor skills validate`, `spor skills show NAME` and the effective source.
   Delete your temporary draft. Report the ID and `spor skills revert NAME ID`.
   For project edits, finish the delivery workflow above including examples,
   verification and checkpoint. Keep personal verification in the fixture.
