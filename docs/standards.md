# Standards discovery

Run `spor standards discover` after selecting architecture and commit the
registry. The YAML files use JSON syntax. `spor standards check --offline`
compares inventory, pins, metadata and guide digests without network or writes.
`spor standards show --why go` explains evidence. `spor standards refresh
--dry-run` previews revalidation. Changed guidance needs review before
editing the guide and lock together. Obsolete evidence stays archived.

The scanner walks source paths, Go modules, Python pins and simple dependency
declarations, npm manifests, TypeScript settings and OpenAPI contracts. It
skips hidden, generated and vendor trees and never reads lockfile bodies.
Rechecking direct pins on every invocation also covers lockfile-only changes.
Use `.engineering/decisions.json` for new languages, intended versions,
complex dependency syntax and capabilities before scaffolding. For example

```json
[{"Topic":"api","Path":"service","When":"api","Version":"design"},
 {"Topic":"pagination","Path":"service","When":"api.pagination","Version":"design"}]
```

The offline library contains reviewed findings from ADR 001 and selected
design references. Its digest covers URL, section and summary. Project
contracts use a content hash as version. Missing compatible evidence is
pending and retried. Pending preferences are reported, pending requirements
fail. Do not treat pending as approval.

For a new technology the agent researches official docs using public names
only. Set `SPOR_LIBRARY` to an absolute, trusted JSON array outside the
project for new sources. After verifying maintainer ownership, migration
notes and version, record Topic, Version, Source (fixed HTTPS URL), Section,
OfficialHost, Reviewed (YYYY-MM-DD), Summary and SHA256 of the response.
Supply Snapshot with the version and section for offline research or
leave it empty to fetch that URL on a miss. `SPOR_OFFLINE=1` disables requests.
No project strings are interpolated into requests. Never point this variable
at an untrusted repository file. The library is a trust root, not an
independent proof of authorship. Conflicting summaries block adoption.

## Task routing

Run `spor context --task "review CLI command handling" --path src --explain`.
Use a separate call per component and action. The index is re-evaluated
each time. Dot-separated trigger terms must all match, for example
`python.tests`. Directory targets inspect immediate source extensions.
Give a file path for mixed directories. The resolver discovers missing
API, list, pagination and retry topics in topics.json, then selects the
nearest matching guidance and one embedded action checklist. Use
`--show-excluded` to see skipped metadata and `--budget 300` for a smaller
soft target. Estimates use four bytes per token and exclude host text.
When prompted to split, resume with one objective, decisions, changed
paths and pending checks. Commit context summarizes the staged diff.
Review its full content separately with `git diff --cached`.

## Change a rule mid-task

Use `$update-standard` in Codex, or say “Remember this for this repo”.
For a task-only correction, change the solution without writing a rule.

```sh
spor standards diff project require --when tests --id database "Use a real test database."
spor standards apply project require --when tests --id database "Use a real test database."
spor standards show project database
spor standards history project
```

Add `--revision HASH` before the wording to guard against a stale preview.
Repeat an ID to replace a rule. Use `spor standards apply project retire --id database --confirm`
to retire or `spor standards revert project --confirm CHANGE_ID` for a
reviewed inverse. Confirm first with the owner when modifying enforcement.
Use `--reason` for rationale and `--check exists:relative/path` for a required
artifact. Preferences never block verification. Set Conflict in overrides.yaml
to record an unresolved binding decision. Resolve it explicitly before work.
The index references immutable wording in rules/. History keeps prior wording.

For personal rules, explicitly set `export SPOR_STANDARDS="$PWD/standards"`
in this checkout before navigating to another project. Use
`spor standards apply global prefer --when python.tests "Use pytest fixtures."`.
Point this variable only at a trusted personal repository. No copies are
pinned. All opted-in sessions use the live index on the next context call.
Restart Codex after changing its launch environment.

Shell scripts select the reviewed POSIX quoting guide. Workflow paths and
CI tasks select GitHub token permissions. The checker recomputes reviewed
summary digests offline. For a reviewed external document it checks the
locked digest format, version and summary hash. Authenticating the full
document again requires the trusted library and a refresh.

## New technologies

Pass `--decisions accepted.json` to bootstrap to research additional choices
before generating the application. For an unlisted stack, first inspect the
installed tooling, review its official documentation and test the proposed
native command in isolation. Write a small executable check beginning with
`#!/bin/sh` and `set -eu`. Then run

```sh
spor bootstrap ../service --profile custom --decisions accepted.json --check-script check.sh
spor verify ../service
```

This minimal adapter installs the reviewed check after a shell syntax test.
It has no application, dependency installer or CI template. Keep check.sh
free of machine paths, credentials and calls back into spor verify.
The CLI searches reviewed documents and retrieves pinned HTTPS sections.
The discovery skill handles open-ended official-source search, ownership
and interpretation when a trusted reference has yet to be recorded.

Context output omits discovery progress and unrelated pending topics.
Run the offline check for the complete list of unresolved research.

Use `spor standards show --why ID` to see matching discoveries and explicit
rules. Keep rule IDs stable across refinements. A conflicting use of a
binding ID in the other scope stops activation and requests clarification.
Natural-language conflicts across different IDs still need agent review.
