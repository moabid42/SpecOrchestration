package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"specorchestration/src/registry"
	"strings"
)

var goVersion = strings.TrimSpace(asset(".go-version"))
var demoModule = "module example.local/hello\n\ngo " + goVersion + "\n"

func bootstrap(a []string) error {
	if len(a) == 0 || a[0] == "" || strings.HasPrefix(a[0], "-") {
		return fmt.Errorf("provide destination")
	}
	f := flag.NewFlagSet("bootstrap", flag.ContinueOnError)
	dry := f.Bool("dry-run", false, "preview")
	automation := f.Bool("automation", false, "include Renovate and Release Please configuration for a new Go project")
	profile := f.String("profile", "go", "profile")
	decisions := f.String("decisions", "", "extra accepted component decisions")
	check := f.String("check-script", "", "reviewed POSIX verification script for a custom profile")
	if e := f.Parse(a[1:]); e != nil {
		return e
	}
	if f.NArg() != 0 || !regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`).MatchString(*profile) {
		return errors.New("invalid profile or arguments")
	}
	var extra []registry.Component
	if *decisions != "" {
		if e := registry.Read(*decisions, &extra); e != nil {
			return e
		}
	}
	var custom string
	if *profile != "go" {
		if *automation {
			return errors.New("--automation requires the go profile")
		}
		if len(extra) == 0 || *check == "" {
			return errors.New("custom profile requires --decisions and --check-script")
		}
		b, e := os.ReadFile(*check)
		if e != nil {
			return e
		}
		custom = string(b)
		if !strings.HasPrefix(custom, "#!/bin/sh\n") {
			return errors.New("expected a POSIX shell verification script")
		}
		lint := exec.Command("sh", "-n")
		lint.Stdin = strings.NewReader(custom)
		if e := lint.Run(); e != nil {
			return fmt.Errorf("invalid check script: %w", e)
		}
	} else if *check != "" {
		return errors.New("Go already has a native check")
	}
	target, err := filepath.Abs(a[0])
	if err != nil {
		return err
	}
	parent := filepath.Dir(target)
	if err := exec.Command("git", "-C", parent, "rev-parse", "--git-dir").Run(); err == nil {
		return errors.New("refusing nested repository")
	}
	if st, err := os.Lstat(target); err == nil {
		if !st.IsDir() {
			return errors.New("target must be a directory")
		}
		if custom != "" {
			data, e := os.ReadFile(filepath.Join(target, ".engineering/profile"))
			if e != nil || string(data) != *profile+"\n" {
				return errors.New("unrelated destination")
			}
		} else {
			data, e := os.ReadFile(filepath.Join(target, "go.mod"))
			if e != nil || string(data) != demoModule {
				return errors.New("unrelated destination")
			}
		}
		if _, e := os.Stat(filepath.Join(target, manifest)); e != nil {
			return errors.New("unmanaged destination")
		}
		return projectCommandAt("update", target, *dry)
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	plan, err := profileDecisions(custom == "", extra)
	if err != nil {
		return err
	}
	fmt.Println("bootstrap", *profile, "with discovery, verification and Codex in", target)
	if *automation {
		fmt.Println("include Renovate and Release Please configuration")
	}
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
	if err = plan.Commit(); err != nil {
		return err
	}
	if err = registry.Discover(false, false); err != nil {
		return err
	}
	if err = registry.Check(); err != nil {
		return err
	}
	var files registry.Plan
	if custom != "" {
		files = registry.Plan{
			".engineering/profile": *profile + "\n",
			".editorconfig":        asset(".editorconfig"),
			"scripts/verify.sh":    custom,
			"README.md":            "# " + *profile + "\n\nRun `spor verify .` for offline coverage and the project check. No application or CI template is configured.\n",
		}
	} else {
		files = goFiles()
		if *automation {
			files["renovate.json"] = asset("templates/ci/renovate.json")
			files["release-please-config.json"] = asset("templates/ci/release-please-config.json")
			files[".release-please-manifest.json"] = asset("templates/ci/manifest.json")
		}
	}
	if err = files.Commit(); err != nil {
		return err
	}
	return finishBootstrap(stage, cwd, target)
}

func profileDecisions(goProfile bool, extra []registry.Component) (registry.Plan, error) {
	inv := registry.NewInventory()
	plan := registry.Plan{}
	choices := []registry.Component{{Topic: "shell", Path: ".", Version: "POSIX.1-2024", When: "shell"}}
	if goProfile {
		inv["go"] = registry.Component{Topic: "go", Path: ".", Version: goVersion, When: "go"}
		plan["go.mod"] = demoModule
		plan[".go-version"] = goVersion + "\n"
		choices = append(choices,
			registry.Component{Topic: "github-actions", Path: ".", Version: "workflow", When: "ci"},
			registry.Component{Topic: "go-test", Path: ".", Version: goVersion, When: "go.tests"},
			registry.Component{Topic: "cli", Path: ".", Version: goVersion, When: "go.cli"},
		)
	}
	choices = append(choices, extra...)
	if err := inv.ApplyDecisions(choices); err != nil {
		return nil, err
	}
	plan[".engineering/decisions.json"] = registry.JSON(choices)
	return plan, nil
}

func goFiles() registry.Plan {
	files := registry.Plan{
		".github/workflows/verify.yml":       asset("templates/ci/verify.yml"),
		".github/pull_request_template.md":   asset("templates/pull-request/review.md"),
		"CHANGELOG.md":                       "# Changelog\n\n## 0.1.0\n\n- Greet a named user.\n",
		"main.go":                            asset("profiles/go/main.go.tmpl"),
		"internal/greeting/greeting.go":      asset("profiles/go/greeting.go.tmpl"),
		"internal/greeting/greeting_test.go": asset("profiles/go/greeting_test.go.tmpl"),
		"README.md":                          asset("profiles/go/README.md"),
		"scripts/verify.sh":                  asset("scripts/verify.sh"),
		".editorconfig":                      asset(".editorconfig"),
		".gitignore":                         "/hello\n.env\n*.out\n",
		".env.example":                       "NAME=Ada\n",
		"docs/state.md":                      "# Hello\n\nFirst slice greets NAME. Run sh scripts/verify.sh and review before committing.\n",
	}
	addGoChecker(files, "example.local/hello")
	return files
}

func addGoChecker(files registry.Plan, module string) {
	files[".engineering/check/main.go"] = strings.Replace(asset("profiles/go/check.go.tmpl"), "example.local/hello", module, 1)
	for _, name := range []string{"inventory.go", "store.go", "policy.go", "check.go"} {
		files[".engineering/check/registry/"+name] = asset("src/registry/" + name)
	}
}
func finishBootstrap(stage, cwd, target string) error {
	var err error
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
