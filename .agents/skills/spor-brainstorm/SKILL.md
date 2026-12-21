---
name: spor-brainstorm
description: Explore a new product idea through a structured interview or design an existing feature and save a resumable plan when agreed.
---

Read the workflow, checkpoint, specifications, Git status and relevant code
before asking questions. Resolve `spor context --action brainstorm --path PATH`
per affected component with applicable tags. Keep exploration read-only.
Infer the mode from intent and evidence, briefly explain it and let the
user redirect. An installed toolkit alone says little about product scope.

## Product discovery

For a new product, even within a monorepo, also run
`spor context --action product-discovery --path PATH` with relevant tags.
Use the checklist as a conversation guide. Start from known requirements.
Ask one consequential question at a time and wait for the answer. Resolve
dependencies first. Give a recommended answer, rationale and trade-offs
for each decision. Investigate facts, challenge assumptions and reconcile
contradictions with a concrete example. Revisit affected choices when an
answer changes. Skip settled issues and honor requests to delegate, shorten
or pause the interview.

Summarize the product specification, proposed foundation and first testable
journey for agreement. Flag remaining blockers. Keep assumptions distinct
from decisions. A plan with unresolved success criteria is incomplete.

## Feature brainstorming

For a change to an existing product, respect its requirements, contracts
and architecture. Compare viable options on the same example, recommend
one and ask only questions that materially change the outcome.

## Save and resume

For chat only, keep everything inline. Otherwise save a named plan on
agreement or request. Resolve `--action docs` on the existing checkpoint
(default `docs/state.md`). Preserve unrelated work and link authoritative
specifications. Save partial discovery only when requested. Mark it
incomplete, include the next unanswered question and offer
`$spor-brainstorm Resume “Invoice Manager MVP” in docs/state.md`.
On resume, reconcile the named section with current changes and continue
at the first unresolved decision.

- Record goal, exclusions, revision (or unborn branch), paths and local changes.
- Separate decisions and rationale from assumptions and open questions.
  For products include the specification and engineering choices from discovery.
- Order slices with acceptance examples, failure cases, test commands,
  affected docs, risks, rollback and the first outstanding step.

Read back the saved section. Give a copyable prompt using its real heading
and path in the same checkout. For an agreed product use
`$spor-scaffold Follow “Invoice Manager MVP” in docs/state.md`.
For an agreed feature or a verified foundation use
`$spor-implement Follow “Greeting fallback” in docs/state.md`.
Leave session controls to the user. Wait for an explicit request before
scaffolding or implementing.
