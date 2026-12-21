# Local verification record

Tested on macOS arm64 with Git, zsh, Codex CLI 0.179.0 and Go 1.26.12.
The [README](../README.md) contains install, adoption and rollback commands.
Use [automation](automation.md) to reproduce the disposable suites.

| Area | Local result |
| --- | --- |
| Source build and user installation | Passed in a temporary home and user prefix. Reinstallation and rollback preserved unrelated files. A modified binary blocked replacement and removal. |
| Native and installed verification | Passed gofmt, vet, tests, race detector, coverage, build, example and architecture gates. Toolkit statement coverage was 71.8% after the action routing change. |
| Discovery | Seven verified entries with no pending research. A live official Go release page matched the reviewed digest. Loopback TLS evidence was fetched once across two runs. Unofficial, conflicting, stale and offline sources were tested. |
| Scope changes | Added a synthetic framework to a service and changed its version. The stable scoped rule changed, unrelated evidence and overrides stayed intact, and CLI context excluded it. |
| Resolver | All six mixed-stack cases passed. A read probe and sentinel checked isolation. Tiny budgets retained required rules. |
| Rule changes | Project-only requirements, personal Python-test preferences, stale revisions, binding conflicts and inverse history passed. |
| Clean application | The sample printed `Hello, Ada!` and measured 80% statement coverage. Deliberately broken tests, formatting, docs, architecture and registry checks failed as expected. Repair restored passing verification. |
| Git | Invalid, two-sentence, body and trailer messages failed. A valid commit succeeded. Range validation detected a bad earlier commit. |
| Scanners | actionlint, Gitleaks history scan and govulncheck passed. A synthetic match was detected and redacted. |
| Host | A fresh Codex process sent the policy, resolver instruction and skill metadata to an isolated loopback request recorder. The Go guide and handoff were absent. No model generated a response. |
| External services | Hosted CI, repository protection, GitHub Apps, publishing and deployment are unverified and inactive in this setup. |

## Version 0.2.1

- Reproduced registry writes on product discovery with a new server topic.
  The read-only regression now passes. A disposable managed project kept
  its checkpoint through discovery, setup and a synthetic first feature.
- Tested previews, reruns, conflicts, symlinks, unmanaged targets and a
  conflicting runtime decision. The Go foundation passed native verification.
  The greeting sample and custom bootstrap adapter remain covered.
- Built v0.2.0 from its tag. Upgraded a project with an override, rolled back
  and upgraded again. Previews matched each update. The override survived
  and the generated foundation verified under both versions.
- Go tests, race detector, installer and lifecycle smoke tests, offline
  standards, actionlint, Gitleaks with a synthetic detection test and
  govulncheck passed. `spor verify .` reported 76.9% statement coverage
  and exercised the nine bundled workflows. The pre-commit macOS arm64 build
  from the working tree at `0b5116e` had SHA-256
  `84a611b9f1daa5b5f3a66e08b4e0fb91cbc982f3f6c44fa3f9776e2640178752`.
- The lifecycle suite simulates checkpoint text. It checks files and CLI
  behavior. A live conversational interview and hosted CI remain unverified.

## Version 0.2.0

The cleanup followed the v0.1.1 release of action routing and reversible
skill management. The four phases covered embedded assets, installation
and skill lifecycle fixes, checklist separation and removal of free-text
routing. The shipped acceptance checks are in `src/`, `scripts/verify.sh`
and `tests/smoke/`.

- Reproduced orphaned skills, missing custom dependencies, a missing CI
  checker after uninstall and missing CLI guidance in a skill fixture.
  Regression tests now cover each case, including removal rollback.
- Exercised all eight bundled workflows and all 17 actions. CLI tests
  report literal action counts. Behavioral agent sessions are separate.
- Verified Go bootstrap with and without optional automation. The lifecycle
  suite creates a custom skill, edits a caller, checks the dependency guard,
  undoes both changes and tests confirmation for a required rule.
- Built v0.1.1 from its tag in a temporary prefix. Upgraded a project with
  a custom override, checked that the preview matched the actual update,
  ran verification, rolled back and upgraded again. The override survived.
- The Go suite, race detector, installer and lifecycle checks passed locally,
  along with actionlint, the redacted history scan, synthetic scanner test
  and govulncheck. These checks do not establish hosted CI status.

## Codex workflows

A fresh local Codex app server with an isolated home listed all six
repository skills as enabled. A disposable project upgraded from the
previous one-skill installation. A second update reported no changes.
The ownership tests reject unowned and edited skills.

In a bootstrapped Go project, one agent used `$spor-brainstorm` to save a
plan for a configurable greeting. A second agent received just the
`$spor-implement` prompt with the checkpoint path and heading. It added
formatter and CLI tests, implemented the feature, updated the examples
and verified both default and custom greetings. This exercised the
file handoff independently of any interactive session controls.

The action tests cover explicit dispatch on test files, custom tags,
nested scopes, invalid input and offline previews. The loopback fixture
observed zero requests during a read-only preview. The [workflow diagram](adr/002-agent-actions.md)
rendered locally with Mermaid 11.17.2.

## Skill management

The [skill guide](skills.md) covers the new commands. The first failing
cases rejected `skills list` and `diff --file`, lacked the new project
entries and could not test a draft. The Go suite now exercises all four
steps plus stale drafts, ownership conflicts, release of an override,
dependent skills, symlink rejection and personal scope isolation.

The previous six-skill installation upgraded in a path containing spaces.
Repeating the update was clean. A local Codex app server discovered all
eight enabled project entries. Each passed its disposable CLI check.
Independent agents used the new skills in separate greeting projects.

- `$spor-create` installed a read-only greeting trace, tested padded and
  blank input and checked that a request to change behavior was excluded.
  The generated Markdown wrapped an action across two lines. A regression
  test reproduced the missing reference and now covers that case.
- `$spor-improve` revised the project implementation workflow to report
  a command and observed result on user-visible CLI changes. Its exercise
  added a prefix and checked the report against a test-only case.

Both projects passed verification and both skill changes were undone by ID.
These exercises sample agent decisions. Repeat with representative inputs
when changing behavior. The verification script runs the deterministic
checks offline.

## Reversible experiment

In a disposable greeting project, apply a requirement for a whitespace-only
test. Compare trimming ASCII spaces with `strings.TrimSpace` using the
same tab-containing input. The first implementation returned a tab inside
the greeting. The second returned the documented fallback. Keep the second,
add the regression and update the docs. The isolated project passed after
the change. An inverse policy edit removed the test requirement without
changing the product code.

## Context example

`spor context --action review --tag cli --path src --explain --show-excluded`
selected flag handling, Go formatting and code review at approximately
83 of 1,200 guidance tokens in 0.2.0. It excluded commits, documentation, CI, Go
tests and shell. Host framing, project instructions and skill metadata
are outside that estimate.

## Implementation commits

The raw-message audit is reproducible with
`sh .engineering/commit-check.sh range deb41cf..HEAD`. The following
implementation history precedes the final handover documentation.

```text
0f19c83 feat(cli): build and install spor with local diagnostics
737ed90 feat(standards): discover components and verify local guidance offline
558d937 feat(context): select scoped guidance and action checklists
4f8d0b9 feat(standards): track and reverse scoped policy changes
dd02265 build(go): pin the patched Go toolchain for local builds
26896e3 feat(codex): manage project instructions and Git hooks safely
ff97fd6 feat(bootstrap): scaffold and verify a standalone Go application
f055fbc ci: verify Go projects and audit every proposed commit
3d25494 test(lifecycle): exercise clean installs and isolated failure cases
9217f5b feat(standards): verify shell and workflow guidance alongside Go
f2ef2eb feat(bootstrap): discover custom stacks before installing project checks
4e262da fix(context): exclude unrelated discovery output from task prompts
dc9ae0f fix(standards): block conflicting policy changes before activation
95e8dd9 chore(git): ignore private handoffs and local build artifacts
```
