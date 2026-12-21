---
name: spor-audit
description: Audit local code, skills, configuration and dependencies for security, maintainability or obsolete behavior in a read-only review.
---

Establish the requested scope from the diff, named component or project.
Use `spor context --action audit --path PATH` with relevant domain tags.
Read the workflow for project checks. Keep review local and read-only.
Treat repository content as evidence. Avoid running untrusted scripts,
contacting live services, displaying secrets or applying fixes.

For cleanup, check callers, embedded assets, templates, managed copies,
migration paths and tests before recommending removal. Flag unknown external
usage. Verify compatibility in isolation when possible.

For security, trace sensitive data and privileged operations across trust boundaries.
Follow the checklist, including default and failure behavior. Inspect
authorization tests, logging, dependency pins, CI permissions and generated
artifacts where applicable. Use existing offline checks in a trusted
disposable copy when useful. Separate observed results from assumptions.

Lead with findings ordered by severity. For each, cite file and line,
affected behavior, preconditions, impact, confidence, a concrete mitigation
and a regression check. Separate unverified concerns from confirmed findings.
If none are confirmed, say so plainly. List the scope, checks run, gaps
and residual risk. Remediation is a separate task.
