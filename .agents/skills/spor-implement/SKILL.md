---
name: spor-implement
description: Build a requested feature or implement an agreed Spor plan, including tests, documentation and verification.
---

Read `.engineering/workflow.md` at the Git root. If given a handoff, find the
named plan in the specified checkpoint. Reconcile its revision, assumptions,
remaining work and acceptance examples with current code and local changes.
Carry forward decisions, never stale permissions. Resolve material changes
in scope before relying on the plan.

1. For each affected component, run `spor context --action implement --path PATH`
   with relevant `--tag` terms. Follow the checklist. Trace callers, contracts
   and existing patterns before choosing a design.
2. Work through the requested behavior in testable slices. Resolve `--action test`
   for the actual test path. Demonstrate the missing behavior, implement the
   smallest coherent change and refactor once green. Exercise failure paths,
   compatibility and any migration or rollback. Continue through the agreed scope.
3. Own the documentation and checks. Resolve `--action docs` for affected
   examples and guides, update them and run the examples. Follow the workflow
   through `spor verify .`, diff review and checkpoint. Commit only when
   authorized, using `--action commit`. Report results against acceptance cases,
   remaining risks and any checks that could not run.
