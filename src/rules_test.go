package main

import (
	"os"
	"specorchestration/src/registry"
	"strings"
	"testing"
)

func TestRules(t *testing.T) {
	a, b, shared := t.TempDir(), t.TempDir(), t.TempDir()
	t.Setenv("SPOR_STANDARDS", shared)
	t.Chdir(a)
	change := func(args ...string) {
		t.Helper()
		if err := standards(args); err != nil {
			t.Fatal(err)
		}
	}
	change("apply", "project", "require", "--id", "database", "--when", "tests", "Real database")
	change("apply", "global", "prefer", "--when", "python.tests", "--id", "fixtures", "Use fixtures")
	check := func(action, path string, local, global bool) {
		t.Helper()
		s, e := resolve(action, path, 1, true, false)
		if e != nil || strings.Contains(s, "Real database") != local || strings.Contains(s, "Use fixtures") != global {
			t.Fatal(e, s)
		}
	}
	check("test", "x.py", true, true)
	check("bug-fix", "x.py", false, false)
	if standards([]string{"apply", "project", "prefer", "--id", "database", "Relax"}) == nil {
		t.Fatal("silent weakening")
	}
	t.Chdir(b)
	check("test", "x.py", false, true)
	check("test", "x.go", false, false)
	var h []changeRecord
	if e := registry.Read(shared+"/history.json", &h); e != nil {
		t.Fatal(e)
	}
	change("apply", "global", "prefer", "--id", "later", "Keep later")
	change("revert", "global", h[0].Change)
	check("test", "x.py", false, false)
	data, _ := os.ReadFile(shared + "/index.yaml")
	if !strings.Contains(string(data), "later") {
		t.Fatal("lost subsequent change")
	}
}
func TestBindingCheck(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := registry.Discover(false, false); err != nil {
		t.Fatal(err)
	}
	a := []string{"apply", "project", "require", "--confirm", "--check", "exists:ADR.md", "--id", "adr", "Record decisions"}
	if e := standards(a); e != nil {
		t.Fatal(e)
	}
	if registry.Check() == nil {
		t.Fatal("missing ADR passed")
	}
	os.WriteFile("ADR.md", nil, 0644)
	if e := registry.Check(); e != nil {
		t.Fatal(e)
	}
	if e := standards([]string{"apply", "project", "prefer", "--confirm", "--check", "exists:optional.md", "--id", "opt", "Optional"}); e != nil {
		t.Fatal(e)
	}
	if e := registry.Check(); e != nil {
		t.Fatal(e)
	}
}

func TestConflictingRulesAndResume(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("SPOR_STANDARDS", t.TempDir())
	if err := registry.Discover(false, false); err != nil {
		t.Fatal(err)
	}
	if err := standards([]string{"apply", "global", "require", "--when", "tests", "--id", "storage", "Use real storage"}); err != nil {
		t.Fatal(err)
	}
	next := []string{"apply", "project", "prefer", "--when", "tests", "--id", "storage", "Simulate storage"}
	if err := standards(next); err == nil || !strings.Contains(err.Error(), "clarify") {
		t.Fatalf("expected clarification, got %v", err)
	}
	if err := standards([]string{"show", "--why", "storage"}); err != nil {
		t.Fatal(err)
	}
	got, e := resolve("test", "main.go", 1200, false, false)
	if e != nil || !strings.Contains(got, "Use real storage") || strings.Contains(got, "Simulate") {
		t.Fatal(e, got)
	}
	if err := standards([]string{"apply", "project", "prefer", "--id", "fixture", "--revision", "stale", "Use fixtures"}); err == nil {
		t.Fatal("stale revision succeeded")
	}
}

func TestMissingPolicyIndex(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("SPOR_STANDARDS", "")
	if err := registry.DiscoverForTask(); err != nil {
		t.Fatal(err)
	}
	if err := standards([]string{"apply", "project", "require", "--id", "plan", "--when", "tests", "--check", "exists:TestPlan.md", "--confirm", "Keep a plan"}); err != nil {
		t.Fatal(err)
	}
	const index = registry.Base + "overrides.yaml"
	if err := os.Rename(index, "saved"); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"context", "--action", "audit"}, {"context", "--action", "test"},
		{"standards", "discover"}, {"standards", "apply", "project", "prefer", "Other"},
	} {
		if err := run(args); err == nil || !strings.Contains(err.Error(), "overrides.yaml") {
			t.Errorf("%v: %v", args, err)
		}
	}
	if _, err := os.Stat(index); !os.IsNotExist(err) {
		t.Fatal("missing policy index was recreated")
	}
	if err := os.Rename("saved", index); err != nil {
		t.Fatal(err)
	}
	if err := registry.Check(); err == nil || !strings.Contains(err.Error(), "TestPlan.md") {
		t.Fatal("lost requirement", err)
	}
}
