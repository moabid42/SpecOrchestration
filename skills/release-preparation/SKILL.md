---
name: release-preparation
description: Prepare a release for the current project.
---

Use the objective, affected paths and local decisions. Audit changes, version, changelog, migrations and rollback. Rebuild and smoke test locally. Keep credentials and publication inactive.
Run `spor verify .` for Go. Stop if publication or deployment is requested without permission. Record artifact digest and rollback test.
