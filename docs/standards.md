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
