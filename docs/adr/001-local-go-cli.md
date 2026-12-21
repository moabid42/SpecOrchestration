# Use one local Go executable

The first consumer is a Codex CLI project on macOS with Git, zsh and Go
1.25.2. A Go binary can carry portable templates without a Node installation,
dependency scripts or shell startup edits. Use POSIX scripts for installation
and Git integration. Support macOS and Linux first. Windows shells are untested.
The standard library keeps the dependency graph empty. go.mod and .go-version
pin the toolchain. Introduce go.sum with the first external module.

## Initial discovery before implementation

Reviewed on 2026-12-21 against the installed 1.25.2 GOROOT, the
[release notes](https://go.dev/doc/go1.25) and the
[commit specification](https://www.conventionalcommits.org/en/v1.0.0/#specification).
Reproduce the following findings during project discovery.

- go doc cmd/gofmt, Usage. Format Go files with gofmt. Keep unrelated code intact.
- go doc flag.FlagSet, Parsing. Isolate command flags and report invalid input to the caller.
- go doc testing, Overview. Put Test functions in _test.go files and run go test ./....
- Conventional Commits 1.0.0, Specification. Use type, optional scope and breaking marker, then a short description. Our project additionally requires one imperative line without a final period, body or trailers.

Keep Codex integration project-local. No global instruction file or active
custom hook was detected. Use a sequential file-based workflow because GSD
is absent and installing its agent runtime would add an external integration.
Use public official references only and keep code local. Hosted CI and
publishing require separate activation.

## Toolchain revision

A govulncheck scan reported reachable standard-library advisories with
1.25.2. Move to Go 1.26.12 through the official toolchain cache. Reviewed
[compatibility](https://go.dev/doc/go1.26) and repeated all three go doc
queries at that pin. Guidance is unchanged. For upgrades change both pins,
review discovery evidence and run the installer smoke test and scanner.
