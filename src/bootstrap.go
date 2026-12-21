package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"specorchestration/src/registry"
)

const demoModule = "module example.local/hello\n\ngo 1.26.12\n"

func bootstrap(a []string) error {
	if len(a) == 0 {
		return fmt.Errorf("provide destination")
	}
	f := flag.NewFlagSet("bootstrap", flag.ContinueOnError)
	dry := f.Bool("dry-run", false, "preview")
	profile := f.String("profile", "go", "profile")
	if e := f.Parse(a[1:]); e != nil {
		return e
	}
	if *profile != "go" || f.NArg() != 0 {
		return errors.New("supported bootstrap profile: go")
	}
	target, err := filepath.Abs(a[0])
	if err != nil {
		return err
	}
	parent := filepath.Dir(target)
	if err := exec.Command("git", "-C", parent, "rev-parse", "--git-dir").Run(); err == nil {
		return errors.New("refusing nested repository")
	}
	if _, err := os.Lstat(target); err == nil {
		data, e := os.ReadFile(filepath.Join(target, "go.mod"))
		if e != nil || string(data) != demoModule {
			return errors.New("unrelated destination")
		}
		if _, e := os.Stat(filepath.Join(target, manifest)); e != nil {
			return errors.New("unmanaged destination")
		}
		return projectCommandAt("update", target, *dry)
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	fmt.Println("bootstrap Go 1.26.12, standards, greeting, tests, verification and Codex in", target)
	if *dry {
		return nil
	}
	stage, err := os.MkdirTemp(parent, ".spor-stage-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	if err = os.Chdir(stage); err != nil {
		return err
	}
	defer os.Chdir(cwd)
	if err = exec.Command("git", "init", "-q", "-b", "main").Run(); err != nil {
		return err
	}
	choices := []registry.Component{
		{Topic: "shell", Path: ".", Version: "POSIX.1-2024", When: "shell"},
		{Topic: "github-actions", Path: ".", Version: "workflow", When: "ci"},
		{Topic: "go-test", Path: ".", Version: "1.26.12", When: "go.tests"},
		{Topic: "cli", Path: ".", Version: "1.26.12", When: "go.cli"},
	}
	plan := registry.Plan{"go.mod": demoModule, ".go-version": "1.26.12\n", ".engineering/decisions.json": registry.JSON(choices)}
	if err = plan.Commit(false); err != nil {
		return err
	}
	if err = registry.Discover(false, false); err != nil {
		return err
	}
	if err = registry.Check(); err != nil {
		return err
	}
	files := registry.Plan{
		".github/workflows/verify.yml":       asset("templates/ci/verify.yml"),
		".github/pull_request_template.md":   asset("templates/pull-request/review.md"),
		"renovate.json":                      asset("templates/ci/renovate.json"),
		"release-please-config.json":         asset("templates/ci/release-please-config.json"),
		".release-please-manifest.json":      asset("templates/ci/manifest.json"),
		"CHANGELOG.md":                       "# Changelog\n\n## 0.1.0\n\n- Greet a named user.\n",
		"main.go":                            asset("profiles/go/main.go.tmpl"),
		"internal/greeting/greeting.go":      asset("profiles/go/greeting.go.tmpl"),
		"internal/greeting/greeting_test.go": asset("profiles/go/greeting_test.go.tmpl"),
		"README.md":                          asset("profiles/go/README.md"),
		"scripts/verify.sh":                  asset("scripts/verify.sh"),
		".editorconfig":                      asset(".editorconfig"),
		".gitignore":                         "/hello\n.env\n*.out\n",
		".env.example":                       "NAME=Ada\n",
		".engineering/check/main.go":         asset("profiles/go/check.go.tmpl"),
		"docs/state.md":                      "# Hello\n\nFirst slice greets NAME. Run sh scripts/verify.sh and review before committing.\n",
	}
	for _, name := range []string{"inventory.go", "store.go", "policy.go", "check.go"} {
		files[".engineering/check/registry/"+name] = asset("src/registry/" + name)
	}
	if err = files.Commit(false); err != nil {
		return err
	}
	if err = registry.Discover(false, false); err != nil {
		return err
	}
	if err = registry.Check(); err != nil {
		return err
	}
	if err = integrate("install", false); err != nil {
		return err
	}
	if err = os.Chdir(cwd); err != nil {
		return err
	}
	if _, err = os.Lstat(target); !os.IsNotExist(err) {
		return errors.New("target changed during bootstrap")
	}
	return os.Rename(stage, target)
}
func projectCommandAt(op, target string, dry bool) error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	if err = os.Chdir(target); err != nil {
		return err
	}
	defer os.Chdir(cwd)
	return integrate(op, dry)
}
func verify(target string) error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	if err = os.Chdir(target); err != nil {
		return err
	}
	defer os.Chdir(cwd)
	if err = registry.Check(); err != nil {
		return err
	}
	cmds := [][]string{{"go", "vet", "./..."}, {"go", "test", "./..."}, {"go", "build", "./..."}}
	if _, err := os.Stat("scripts/verify.sh"); err == nil {
		cmds = [][]string{{"sh", "scripts/verify.sh"}}
	} else if _, err = os.Stat("go.mod"); err != nil {
		return fmt.Errorf("unsupported verification: supply scripts/verify.sh")
	}
	for _, args := range cmds {
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("verification %v: %w", args, err)
		}
	}
	return nil
}
