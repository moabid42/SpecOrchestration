# Hello

Use the Go version in `.go-version`. Run `sh scripts/verify.sh` for offline standards, format,
lint, tests, coverage, architecture, example and build checks. The module
uses only the standard library. Add go.sum with the first external module.

```sh
NAME=Ada go run .
```

Expected output

```text
Hello, Ada!
```

NAME is optional. Empty input greets the world. Keep environment and I/O in
main and pure formatting in internal/greeting. Use `spor install --scope project`
to activate local hooks on a fresh checkout. After changing scope, run
`spor standards discover`. Review generated files before committing.
