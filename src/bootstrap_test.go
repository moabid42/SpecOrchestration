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
	if e := files.Commit(false); e != nil {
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
	got, e := resolve("quill routes", "service/main.quill", 1200, true, false)
	if e != nil || !strings.Contains(got, "Use named routes") {
		t.Fatal(e, got)
	}
	got, e = resolve("quill routes", "other/main.quill", 1200, true, false)
	if e != nil || strings.Contains(got, "Use named routes") {
		t.Fatal(e, got)
	}
}
