# Inspect a Spor skill

For an example of how a skill, a checklist and the project registry work
together, see [Architecture and execution](architecture.md).

From a managed Git root, check which workflows are available, read their
instructions and inspect the checklists they reference. The toolkit keeps
callable workflows in `skills/NAME/SKILL.md` and plain action guidance in
`checklists/NAME.md`. Only the workflows are installed under `.agents/skills/`.
Rebuild the CLI after changing bundled content. Preview `spor update . --dry-run`
and apply `spor update .` to refresh installed workflows.

```sh
spor skills list
spor skills show spor-implement
spor skills explain spor-implement
spor skills diff spor-implement
spor skills validate
```

`show` prints the complete Markdown. `explain` lists the source, digest,
literal action references, checklist paths inside the binary and references
to other Spor skills. These are possible calls. The agent chooses which
steps apply to a request. Run `spor skills show spor-implement --scope builtin`
to inspect the bundled version even outside a project. A plain `diff`
compares the bundle with the selected version.

## Review local commits

The [delivery workflow](../.engineering/workflow.md) asks the agent to
verify each change, review the staged patch and commit that change locally.
This includes documentation and requested setup. Read-only discussions,
audits and previews produce no commits. Say “leave this uncommitted” to
opt out. Failed checks or unrelated staged changes block the commit.

The agent reports the repository, hash and subject for each commit.
To inspect the latest change, run these commands in the relevant checkout.

```sh
git status --short --branch
git log -1 --oneline
git show HEAD
```

Only give consent to push, publish or deploy when ready. Name the action
and destination. For example, permission to push the project branch
leaves the separate wiki unpublished. These are instructions for the
agent. Running `spor context --action commit --path .` prints guidance
and a staged diff summary without staging, committing or pushing.

## Discover a product

Installation waits for your first request. Try the following in a managed
checkout, one prompt at a time.

```text
$spor-brainstorm Help me design an invoice manager for freelancers.
Pause and save our progress as “Invoice Manager MVP”.
$spor-brainstorm Resume “Invoice Manager MVP” in docs/state.md
```

Codex checks existing evidence first. An independent product inside a
monorepo can need full discovery. A feature in an established application
usually needs a focused comparison. Redirect the mode or delegate decisions
at any time. The interview covers users, journeys, exclusions, constraints,
failure cases, architecture and engineering choices. Each open question
comes with a recommendation and trade-offs. Resolve contradictions before
agreeing on a testable slice. A pause without a save request stays in chat.

The existing checkpoint holds the named plan, links to authoritative
specifications, decisions, assumptions, remaining questions, acceptance
examples, verification and the next step. An incomplete checkpoint resumes
at the next question. Agreement permits a plan unless you requested chat
only. Setup and implementation each require a request. In the same checkout,
once discovery is complete, try these prompts at the corresponding stages.

```text
$spor-scaffold Preview the foundation for “Invoice Manager MVP” in docs/state.md.
$spor-scaffold Set up and verify “Invoice Manager MVP” in docs/state.md.
$spor-implement Follow “Invoice Manager MVP” in docs/state.md.
$spor-audit Review the first invoice export locally.
```

The skill coordinates [Go setup](../README.md#scaffold-a-go-foundation-in-a-managed-repository)
or the agreed native tools. The CLI generates the Go foundation only.
A feature such as changing the greeting bypasses setup. To exercise that
path, try `$spor-brainstorm Compare two ways to customize the greeting. Keep this in chat.`
The CLI checks skill references and actions. Interview quality and agreement
depend on the agent and user.

## Improve a workflow with Codex

Use a bare skill name as the argument. This keeps the target separate
from the skill handling your request.

```text
$spor-explain spor-implement How would it handle adding a greeting prefix?
$spor-improve spor-implement What could make its final report more useful?
$spor-improve spor-implement For user-visible CLI changes include one command and its observed output in the final report.
$spor-create spor-trace Trace one greeting from environment input to printed output. Keep the trace read-only.
```

The first two prompts leave the project unchanged. The third revises
the project skill. The fourth adds a new one without rebuilding Spor.
Both edit workflows include testing and affected docs. For an existing
rule or a new engineering requirement, use `$update-standard`. To upgrade
the installed integration, use `spor update .`.

## Preview, exercise and undo an edit

Try this in a disposable managed checkout with the default implementation
skill. Start by drafting a complete replacement outside the checkout.

```sh
draft=$(mktemp)
spor skills show spor-implement > "$draft"
printf '\nFor a CLI change, include a tested example in the report.\n' >> "$draft"
spor skills test spor-implement --file "$draft"
preview=$(spor skills diff spor-implement --file "$draft")
printf '%s\n' "$preview"
```

Review the changed lines and exercise the behavior. Then use the same
shell to apply the preview and inspect the resulting project version.

```sh
revision=$(printf '%s\n' "$preview" | awk '/^revision / {print $2}')
spor skills apply spor-implement --file "$draft" --revision "$revision" --reason "Show CLI examples"
rm "$draft"
spor skills history spor-implement
spor skills diff spor-implement
spor skills validate
```

A changed draft or stale revision requires another preview. Keep one
writer at a time. Review the managed entry in `.agents/skills/`, the
ownership hashes in `.engineering/managed.json` and the complete revision
history in `.engineering/skills.json` together. History retains prior
contents, so keep secrets out of drafts and reasons. Avoid hand edits to
any of these files. Back up any local edits before resolving conflicts.

Use the change ID from apply or the last history entry to undo that
specific change. This example assumes the edit above is still the latest.

```sh
change=$(spor skills history spor-implement | tail -1 | awk '{print $1}')
spor skills revert spor-implement "$change"
spor skills diff spor-implement
```

Reverting records a new change. It refuses to overwrite a later edit to
the same skill. Undoing creation removes the managed entry if no skill
still needs it. To release an override directly, use `--reset` in place
of `--file FILE` for both diff and apply. A released skill follows the
current bundle again. Project history survives uninstall for reinstall.
For a [rollback to v0.1.1](../README.md#use-the-codex-skills), preserve
the project history and use the older updater. Back up the project first.
Review custom references before editing skills with the older parser.

## Which version will run?

The default CLI scope is `project`. Use `--scope effective` to see what the
agent should use. The first matching version wins.

| Priority | Source | Storage |
| --- | --- | --- |
| 1 | Project override or new workflow | Shared history and managed project entry |
| 2 | Personal override or new workflow, when enabled | Private `$SPOR_SKILLS/skills.json` |
| 3 | Default | Bundled Markdown installed by Spor |

Each override is a complete snapshot. Upgrades preserve overrides.
If `list` reports `builtin changed`, compare `diff` with the latest bundle,
review any new steps and apply a revised draft or reset. An older install
may need `spor update . --dry-run` and `spor update .` before inspection.

For personal versions, choose a private directory outside the checkout
and set the variable in the environment used to launch Codex.

```sh
export SPOR_SKILLS="$HOME/.config/spor/skills"
mkdir -p -m 700 "$SPOR_SKILLS"
spor skills list --scope personal
spor skills explain spor-implement --scope effective
```

Add `--scope personal` to each edit, history and undo command for this
store. Only use personal versions in trusted projects. The managed policy
asks the agent to read the effective version when the variable is set.
Personal versions never populate the shared project entries. A new
personal-only skill therefore needs an explicit request to read and
follow `spor skills show NAME --scope effective`. Unset `SPOR_SKILLS` to
disable personal lookup. Project requirements still apply.

## What the tests cover

Managed skills use one UTF-8 file. Use a lowercase hyphenated name up to
63 characters, a plain one-line description and a nonempty body. Follow
the [creation template](../skills/spor-create/SKILL.md) exactly. This
deliberately small format excludes arbitrary YAML and companion scripts.
Validation checks ownership, history, the shared workflow, literal action
names and references such as `$spor-implement` and `$update-standard`.
The same checks apply to custom references such as `$trace-orders`.
For a single word, use `skill:$trace` to detect even a missing dependency.
Bare `$trace` resolves when that skill exists. Use `${trace}` for a shell
variable. Dependencies expressed only in prose cannot be inferred.

```sh
spor skills test spor-implement --keep
```

The CLI installs the selected skill and referenced workflows in a new
temporary Go project, checks the installed text, resolves its literal
actions and checks offline evidence. The report counts distinct actions.
Zero means only installation and offline evidence were checked. Verification
exercises all bundled workflows. The fixture shares the Go bootstrap decisions,
including the CLI guide. It prints a suggested request and
expected observations from [scenarios](../skills/scenarios.md). For new
skills choose a matching request and a nearby exclusion. Omit `--keep`
for automatic cleanup.

For the behavioral check, open the printed fixture in a fresh agent session
using the same Spor binary and unset personal configuration. Give the
agent the request, inspect the actual diff and run `spor verify .` there.
Compare the result with the expected observations and remove the fixture
afterwards. This directory may contain private skill text. It provides
test data, with no restriction on what a process can access. Review drafts
before running them. The CLI itself never launches an AI model.
