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
Go requirements include indirect pins and exclude entries in other directive
blocks. When both openapi.json and openapi.yaml exist in one directory,
the contract digest covers both. Dependencies sharing protected names use
qualified topics such as `npm:contract` with trigger `npm-contract`.
Only changes to scanned declarations affect inventory. Use the package
manager and review the lockfile diff to check resolved versions.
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
leave it empty to fetch that URL on a miss. The snapshot must contain the
complete version token. For example, 1.20 cannot establish coverage for 1.2.
Review older locked documents with `spor standards refresh --dry-run` and
investigate pending sources before relying on them. `SPOR_OFFLINE=1` disables requests.
No project strings are interpolated into requests. Never point this variable
at an untrusted repository file. The library is a trust root, not an
independent proof of authorship. Conflicting summaries block adoption.

## Task routing

See [the request trace](architecture.md#trace-one-request) for a worked
example and [command side effects](architecture.md#when-files-change)
before running a lookup in a checkout you want to keep unchanged.

Choose one action per component and step. The agent identifies the intent
and supplies the action directly. Try these from the Spor checkout.

```sh
spor context --action bug-fix --path src/context.go --tag cli --explain
spor context --action test --path src/context_test.go
spor context --action docs --path README.md
spor context --action audit --path src/integration.go
spor context --help
```

`--action` selects exactly one checklist even on a test or Markdown file.
Version 0.2.0 removes free-text classification. Replace
`--task "review CLI command handling"` with `--action review --tag cli`.
For a client retry, use `--action implement --tag retry`. Supply any
custom trigger words explicitly. Legacy callers can use a separate
[0.1.1 installation](../README.md#upgrading-from-01x) during migration.
The command never starts Codex.

The action name is a trigger term. `test` adds `tests`. Paths supply
language, test, workflow and Markdown tags. For `docs` and `commit`,
only the action and explicit tags apply. Directory targets inspect immediate
source extensions. Use a file for mixed directories. Dot-separated trigger
terms must all match. Supply additional terms with repeated `--tag` flags
in action mode. A top-level `tests/` directory and nested `tests/` directories
both select the tests tag. For package guides, pass the full package name
as one tag, for example `--tag @demo/lib` or `--tag example.org/Widget`
on a Go file. Keep the case and punctuation from the manifest.
A project rule for `go.bug-fix.tenant-id` matches
`--action bug-fix --path service.go --tag tenant-id` without changes to Go.

Inspect the scoped index and overrides for relevant terms. Use `--tag cli`
for CLI handling, `--tag server --tag pagination` for a paginated collection
and `--tag retry` for client retries. Both server and retry imply API
contract coverage. Pagination adds the list term. The resolver discovers
missing API, list, pagination and retry topics in topics.json.

For each discovered topic, the closest enclosing scope wins **before**
Spor evaluates its trigger. If the closest rule requires `python.tests`
and only `python` matches, Spor skips the topic even if a parent has a
broader rule. Check the path and trigger in `--show-excluded`.

Each invocation scans once. The `brainstorm`, `product-discovery`, `audit` and
`explain` actions resolve offline in memory, including new topics. Other
actions can persist discovery. The `--explain` flag
traces selection for any action. `--action explain` retrieves the checklist
for explaining a project concept.

Use `--show-excluded` to see skipped metadata and `--budget 300` for a smaller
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
The index references immutable wording in rules/.
If overrides.yaml is missing from an established registry, restore the
reviewed index from version control or backup. Discovery only initializes
an empty index in a new registry. History keeps prior wording.
Only override policies enforce `Check`. Older discovered entries with an unused
`Check` field still load and drop the field on rewrite. Put required file checks
in project overrides and test them with `spor standards check --offline`.

For personal rules, opt in with a trusted private directory outside the
project. Existing directories still work. The first edit creates the index.

```sh
export SPOR_STANDARDS="$HOME/.config/spor/standards"
mkdir -p -m 700 "$SPOR_STANDARDS"
spor standards apply global prefer --when python.tests "Use pytest fixtures."
```

No copies are pinned. All opted-in sessions use the live index on the next context call.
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
