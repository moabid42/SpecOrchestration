package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"regexp"
	"specorchestration/src/registry"
	"strings"
)

// Scaffold only an installed project. Keep bootstrap's destination and
// sample application contracts separate from an in-place foundation.
func scaffold(args []string) error {
	if len(args) == 0 {
		return errors.New("provide a managed Git root")
	}
	f := flag.NewFlagSet("scaffold", flag.ContinueOnError)
	dry := f.Bool("dry-run", false, "preview without writing")
	profile := f.String("profile", "go", "foundation profile")
	module := f.String("module", "example.local/app", "Go module path")
	if err := f.Parse(args[1:]); err != nil {
		return err
	}
	if f.NArg() != 0 || *profile != "go" {
		return errors.New("expected the go profile and no extra arguments")
	}
	modulePart := regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.-]*$`)
	// Go rejects device names on every OS, including before an extension.
	reserved := regexp.MustCompile(`(?i)^(con|prn|aux|nul|com[1-9]|lpt[1-9])([.]|$)`)
	for _, part := range strings.Split(*module, "/") {
		if !modulePart.MatchString(part) || strings.HasSuffix(part, ".") || reserved.MatchString(part) {
			return errors.New("invalid Go module path")
		}
	}
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	if st, err := os.Lstat(args[0]); err != nil || !st.IsDir() {
		return errors.New("expected an existing managed directory")
	}
	if err = os.Chdir(args[0]); err != nil {
		return err
	}
	defer os.Chdir(cwd)

	var pending strings.Builder
	if err := integrateWithOutput("update", true, &pending); err != nil {
		return err
	}
	if pending.Len() != 0 {
		return fmt.Errorf("review spor update . --dry-run before scaffolding:\n%s", pending.String())
	}
	for _, hook := range []string{".git/hooks/pre-commit", ".git/hooks/commit-msg"} {
		if st, err := os.Stat(hook); err != nil || st.Mode().Perm()&0100 == 0 {
			return fmt.Errorf("inactive hook %s, run spor install --scope project", hook)
		}
	}
	plan := registry.Plan{
		"go.mod":                           "module " + *module + "\n\ngo " + goVersion + "\n",
		".go-version":                      goVersion + "\n",
		".github/workflows/verify.yml":     asset("templates/ci/verify.yml"),
		"scripts/verify.sh":                asset("profiles/go/scaffold.sh.tmpl"),
		"internal/foundation/pins_test.go": asset("profiles/go/scaffold_test.go.tmpl"),
		"docs/development.md":              asset("profiles/go/scaffold.md"),
	}
	if _, err := os.Lstat(".editorconfig"); errors.Is(err, os.ErrNotExist) {
		plan[".editorconfig"] = asset(".editorconfig")
	} else if err != nil {
		return err
	}
	addGoChecker(plan, *module)
	for _, path := range registry.Keys(plan) {
		if err := checkSkillPath(path); err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if string(data) != plan[path] {
			return fmt.Errorf("scaffold conflict in %s, preserve existing content and reconcile the plan", path)
		}
	}

	// Resolve the future stack before writing any file. One plan covers
	// both standards and the foundation, including rollback on write errors.
	inv, err := registry.ScanWith(
		registry.Component{Topic: "go", Path: ".", Version: goVersion, When: "go"},
		registry.Component{Topic: "go-test", Path: ".", Version: goVersion, When: "go.tests"},
		registry.Component{Topic: "shell", Path: ".", Version: "POSIX.1-2024", When: "shell"},
		registry.Component{Topic: "github-actions", Path: ".", Version: "workflow", When: "ci"},
	)
	if err != nil {
		return err
	}
	d, err := registry.ResolveInventory(inv, plan, true)
	if err != nil {
		return err
	}
	if err = registry.CheckEvidence(inv, d.Index, d.Lock, d.Changes); err != nil {
		return err
	}
	if _, fresh := d.Changes[registry.Base+"overrides.yaml"]; !fresh {
		if err = registry.CheckPolicies(); err != nil {
			return err
		}
	}
	return d.Changes.Write(*dry, os.Stdout)
}
