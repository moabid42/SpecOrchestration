package main

import (
	"os"
	"path/filepath"
	"specorchestration/src/registry"
	"strings"
	"testing"
)

func TestBootstrap(t *testing.T) {
	t.Chdir(t.TempDir())
	dir := "sample project"
	for _, dry := range []bool{true, false, false} {
		a := []string{dir, "--profile", "go"}
		if dry {
			a = append(a, "--dry-run")
		}
		if err := bootstrap(a); err != nil {
			t.Fatal(err)
		}
		if dry {
			if _, e := os.Stat(dir); !os.IsNotExist(e) {
				t.Fatal("preview wrote")
			}
		}
	}
	if err := bootstrap([]string{filepath.Join(dir, "child")}); err == nil {
		t.Fatal("nested repo")
	}
	if err := bootstrap([]string{dir + "/internal"}); err == nil {
		t.Fatal("existing directory")
	}
	if _, err := os.Stat(dir + "/.engineering/standards/guides/go.md"); err != nil {
		t.Fatal(err)
	}
}
func TestCustomBootstrap(t *testing.T) {
	t.Chdir(t.TempDir())
	files := registry.Plan{
		"choices.json": registry.JSON([]registry.Component{{Topic: "quill", Path: "service", When: "quill", Version: "2.0"}}),
		"verify.sh":    "#!/bin/sh\nset -eu\ntest -f .engineering/standards/guides/" + registry.ID("quill", "service") + ".md\n",
		"refs.json":    registry.JSON([]registry.Document{{Topic: "quill", Version: "2.0", OfficialHost: "docs.example.invalid", Source: "https://docs.example.invalid", Section: "Routes", Reviewed: "2026-03-04", Snapshot: "2.0 Routes", SHA256: registry.Hash("2.0 Routes"), Summary: "Use named routes."}}),
	}
	if e := files.Commit(); e != nil {
		t.Fatal(e)
	}
	cwd, _ := os.Getwd()
	t.Setenv("SPOR_LIBRARY", filepath.Join(cwd, "refs.json"))
	args := []string{"custom", "--profile", "quill", "--decisions", "choices.json", "--check-script", "verify.sh"}
	if e := bootstrap(args); e != nil {
		t.Fatal(e)
	}
	if e := verify("custom"); e != nil {
		t.Fatal(e)
	}
	if e := bootstrap(args); e != nil {
		t.Fatal(e)
	}
	t.Chdir("custom")
	got, e := resolve("implement", "service/main.quill", 1200, true, false, "quill")
	if e != nil || !strings.Contains(got, "Use named routes") {
		t.Fatal(e, got)
	}
	got, e = resolve("implement", "other/main.quill", 1200, true, false, "quill")
	if e != nil || strings.Contains(got, "Use named routes") {
		t.Fatal(e, got)
	}
}

func TestBootstrapAutomation(t *testing.T) {
	t.Chdir(t.TempDir())
	files := []string{"renovate.json", "release-please-config.json", ".release-please-manifest.json"}
	for _, dir := range []string{"minimal", "automated"} {
		args := []string{dir, "--profile", "go"}
		if dir == "automated" {
			args = append(args, "--automation")
		}
		if err := bootstrap(args); err != nil {
			t.Error(dir, err)
			continue
		}
		if err := bootstrap([]string{dir}); err != nil {
			t.Fatal(err)
		}
		for _, file := range files {
			_, err := os.Stat(filepath.Join(dir, file))
			if dir == "automated" && err != nil || dir == "minimal" && !os.IsNotExist(err) {
				t.Errorf("%s %s: %v", dir, file, err)
			}
		}
		for _, file := range []string{"CHANGELOG.md", ".github/workflows/verify.yml", ".engineering/commit-check.sh"} {
			if _, err := os.Stat(filepath.Join(dir, file)); err != nil {
				t.Error(err)
			}
		}
	}
	if err := bootstrap([]string{"custom", "--profile", "other", "--automation"}); err == nil || !strings.Contains(err.Error(), "--automation") {
		t.Error(err)
	}
}

func TestBootstrapPreflight(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, flag := range []string{"--dry-run", "--help", "--profile"} {
		if err := bootstrap([]string{flag}); err == nil {
			t.Errorf("accepted %q as destination", flag)
		}
		if _, err := os.Stat(flag); !os.IsNotExist(err) {
			t.Errorf("created %s", flag)
		}
	}
	if err := os.WriteFile("choices.json", []byte(`[{"Topic":"go","Path":".","When":"go","Version":"1.20"}]`), 0644); err != nil {
		t.Fatal(err)
	}
	for _, dry := range []bool{true, false} {
		args := []string{"sample", "--decisions", "choices.json"}
		if dry {
			args = append(args, "--dry-run")
		}
		if err := bootstrap(args); err == nil || !strings.Contains(err.Error(), "binding version conflict") {
			t.Errorf("dry=%v: %v", dry, err)
		}
		if _, err := os.Stat("sample"); !os.IsNotExist(err) {
			t.Fatal("wrote conflicting project")
		}
	}
}
