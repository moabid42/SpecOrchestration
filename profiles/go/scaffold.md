# Development

Use Git and the Go version in `.go-version`. Run these checks from the Git root.

```sh
go test ./...
sh scripts/verify.sh
```

The native script checks dependencies, offline standards, formatting, vet,
tests, build and whitespace. CI also audits commits, workflows, secrets and
vulnerabilities. Reinstall hooks with `spor install --scope project` after
cloning. Run `spor standards discover` after changing dependencies or the
stack, review the evidence and run `spor verify .`. Keep the module path
and the import in `.engineering/check/main.go` aligned.
