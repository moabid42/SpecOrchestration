# Work one verified slice at a time

Compare Git status and history with the latest project checkpoint and any
existing OpenSpec, Spec Kit or GSD state. Use one checkpoint (default
`docs/state.md`). Keep the objective, decisions, changed paths, completed
checks, risks and next step. Never infer permission to commit, push,
publish or deploy.

At the Git root run `spor context --action NAME --path PATH` per component
and action. Choose the most specific relevant file. Add `--tag TERM` for
each relevant project trigger in the scoped index and overrides, including
domain terms such as `cli`, `server` with `pagination`, or `retry`. Use
`spor context --help` for actions. Re-resolve on scope changes. Follow
the checklist. Avoid unrelated modules.

For discussion, security review or a question, use `brainstorm`, `audit`
or `explain`. These lookups are offline and read-only. Report coverage
gaps. Keep the tree unchanged for discussion and review. For an agreed
plan or requested guide, use the docs workflow on that artifact.

## Deliver a change

1. For a new product resolve `product-discovery`. Ask about missing intent
   once, then settle the smallest testable slice. Run `spor standards discover`
   before scaffolding and after stack changes. Resolve `discover-standards`
   for missing evidence. Stop for binding conflicts. Use
   `spor standards check --offline`.
2. Resolve `implement` or `bug-fix` for the affected code. For other work
   select the matching action, such as `refactor`, `dependencies` or `ci`.
   Compare reversible alternatives against the same examples.
3. Handle tests and docs without waiting for a separate request. Resolve
   `test` on the test path, demonstrate the expected failure, implement,
   run green and refactor. Stop repeating identical failures and record
   evidence. Resolve `docs` on affected pages, update behavior, examples
   and setup as needed and verify the examples.
4. Run `spor verify .` in a trusted checkout. Inspect staged and unstaged
   changes and new files. Fix issues and rerun. Keep a regression or
   verified solution note for durable lessons. Save the checkpoint.
5. Only when authorized, resolve `commit`. Stage just the tested change
   and its docs. Review the full staged patch and commit one coherent
   change following the checklist. Report checks and remaining risks.
