---
name: spor-scaffold
description: Establish and verify the agreed engineering foundation in a new or existing repository when the user requests scaffolding.
---

Read the workflow, named checkpoint and specifications.
Check Git status, history, target, existing stack, hooks, CI and local edits.
Reconcile the agreed journey, acceptance criteria, stack, module path and
deployment constraints. For incomplete discovery use $spor-brainstorm to
settle blockers before writing. A feature in an established foundation goes
to $spor-implement on request.

For a preview resolve `spor context --action product-discovery --path PATH`.
Use only read-only inspection and applicable dry runs. Report the proposed
files, checks and conflicts, then stop. Wait for an explicit setup request
before taking the following steps.

1. Review the target. Preserve existing decisions, history, overrides,
   hooks, credentials and product specs. For an unused destination outside
   other repos, initialize Git. At a Git root without Spor, preview
   `spor install --scope project --dry-run` and install after review.
   For a Go sample or agreed custom adapter, use `spor bootstrap DIR --profile NAME`
   instead with the required inputs and a dry run first. Bootstrap discovers
   standards in its staged project.
2. In a managed root, resolve `spor context --action bootstrap --path PATH`
   per component with relevant tags. Record agreed stack decisions and run
   `spor standards discover` before generation. Resolve
   `--action discover-standards` for gaps. Stop on conflicts.
3. Resolve `--action dependencies`, `--action ci`, `--action test` and
   `--action docs` on affected paths. Establish layout, runtime pin,
   dependency management, formatting, baseline test, hooks, least-privilege
   CI, security checks and setup instructions appropriate to the plan.
   - For the Go foundation review `spor scaffold . --module MODULE --dry-run`.
     On a setup request repeat without `--dry-run`. Never use bootstrap
     to replace an existing checkout.
   - For other stacks or layouts, use agreed native tooling, preview the
     file list and implement only missing foundation pieces. Supply a
     reviewed `scripts/verify.sh` independent of `spor verify`.
4. Inspect generated files before execution. Repeat discovery after stack
   changes. Run the native checks, `spor standards check --offline` and
   `spor verify .` in the trusted
   checkout. Review the diff, new files and a repeat preview. Report gaps,
   rollback and hosted checks separately. Record results in the existing
   checkpoint and preserve its product decisions. Follow the workflow's
   local `--action commit` step for the verified foundation.

Hand off only a verified foundation. Give a copyable prompt with the real
heading and path, such as `$spor-implement Follow “Invoice Manager MVP” in docs/state.md`.
Wait for the implementation request. Keep product functionality,
remote activation, publishing and deployment outside this setup.
