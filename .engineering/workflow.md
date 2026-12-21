# Work one verified slice at a time

Compare Git status and history with the latest project checkpoint and any
existing OpenSpec, Spec Kit or GSD state. Use a single state file. Keep the
objective, decisions, changed paths, completed checks, risks and next step.
Never infer permission to commit, push, publish or deploy.

1. For a new product resolve `spor context --task "product discovery"`.
   Ask about missing intent once, then settle the smallest testable slice.
2. Run `spor standards discover` before scaffolding and after stack changes.
   Resolve `spor context --task "discover standards"` for missing evidence.
   Stop for binding conflicts. Use `spor standards check --offline`.
3. Before each action use `spor context --task "intent" --path target`.
   Re-resolve on scope changes. Avoid unrelated modules. For new code
   select "write tests", reproduce red, implement, run green and refactor.
   Compare reversible alternatives against the same examples. Stop after
   repeated identical failures and record the evidence.
4. Update docs, run `spor verify .` and inspect both diffs. Fix issues and
   rerun. Keep a regression or verified solution note for durable lessons.
5. If authorized, resolve "commit", review raw staged changes and commit one
   coherent change. Save the checkpoint. Resume in a fresh session if needed.
