package main

import (
	"os"
	"os/exec"
	assets "specorchestration"
	"specorchestration/src/registry"
	"strings"
	"testing"
)

func runContext(t *testing.T, args ...string) string {
	t.Helper()
	result, err := resolveContext(args)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func TestExplicitActions(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("SPOR_STANDARDS", "")
	if err := exec.Command("git", "init", "-q").Run(); err != nil {
		t.Fatal(err)
	}
	if err := (registry.Plan{"go.mod": "module example\n\ngo 1.26.12\n", "service_test.go": "package example\n", "openapi.yaml": "published"}).Commit(); err != nil {
		t.Fatal(err)
	}
	if e := standards([]string{"apply", "project", "require", "--id", "access", "--when", "go.bug-fix.tenant-id", "Check tenant identity"}); e != nil {
		t.Fatal(e)
	}
	got := runContext(t, "--action", "bug-fix", "--path", "service_test.go", "--tag", "tenant-id", "--tag", "api", "--budget", "1", "--explain")
	for _, want := range []string{"[bug-fixes checklist]", "[go-test]", "[contract]", "Check tenant identity", "split task", "~"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}
	for action, check := range map[string]string{
		"implement":          "implementation",
		"bug-fix":            "bug-fixes",
		"test":               "writing-tests",
		"docs":               "documentation",
		"commit":             "commits",
		"review":             "code-review",
		"refactor":           "refactoring",
		"ci":                 "ci-setup",
		"dependencies":       "dependencies",
		"architecture":       "architecture-review",
		"release":            "release-preparation",
		"bootstrap":          "bootstrap",
		"product-discovery":  "product-discovery",
		"discover-standards": "discover-standards",
	} {
		got := runContext(t, "--action", action, "--path", "service.go")
		if strings.Count(got, " checklist]") != 1 || !strings.Contains(got, "["+check+" checklist]") || strings.Contains(got, "[access]") || strings.Contains(got, "[contract]") {
			t.Errorf("%s: %s", action, got)
		}
		if (action == "test") != strings.Contains(got, "[go-test]") || (action == "commit") != strings.Contains(got, "staged ") || (action == "docs") != strings.Contains(got, "[docs]") {
			t.Errorf("%s: %s", action, got)
		}
	}
	if err := registry.Check(); err != nil {
		t.Fatal(err)
	}
}

func TestReadOnlyActions(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("SPOR_STANDARDS", "")
	if err := os.WriteFile("app.py", nil, 0644); err != nil {
		t.Fatal(err)
	}
	for action, check := range map[string]string{
		"brainstorm":        "brainstorming",
		"product-discovery": "product-discovery",
		"audit":             "security-audit",
		"explain":           "explanation",
	} {
		got := runContext(t, "--action", action, "--path", "app.py", "--tag", "server", "--explain")
		if !strings.Contains(got, "in memory") {
			t.Errorf("missing origin of transient guidance: %s", got)
		}
		if !strings.Contains(got, "[python]") || !strings.Contains(got, "[api]") || !strings.Contains(got, "["+check+" checklist]") {
			t.Errorf("%s: %s", action, got)
		}
		if _, err := os.Stat(".engineering"); !os.IsNotExist(err) {
			t.Fatal("read-only context wrote registry")
		}
	}
	if err := registry.Discover(false, false); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(registry.Base+"guides/python.md", []byte("edited"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := contextCommand([]string{"--action", "audit", "--path", "app.py"}); err == nil || !strings.Contains(err.Error(), "changed guide") {
		t.Fatal(err)
	}
}

func TestLocalCommitGuidance(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("SPOR_STANDARDS", "")
	if err := exec.Command("git", "init", "-q").Run(); err != nil {
		t.Fatal(err)
	}
	if err := integrate("install", false); err != nil {
		t.Fatal(err)
	}
	workflow, err := os.ReadFile(".engineering/workflow.md")
	if err != nil {
		t.Fatal(err)
	}
	for source, guidance := range map[string]string{
		"installed workflow": string(workflow),
		"commit context":     runContext(t, "--action", "commit", "--path", "."),
	} {
		for _, want := range []string{"commit locally", "explicit user consent", "push", "publish"} {
			if !strings.Contains(strings.ToLower(guidance), want) {
				t.Errorf("%s missing %q", source, want)
			}
		}
	}
	// Resolving guidance leaves Git operations to the agent.
	if out, err := exec.Command("git", "diff", "--cached", "--name-only").Output(); err != nil || len(out) != 0 {
		t.Fatalf("unexpected staged files %q: %v", out, err)
	}
	if exec.Command("git", "rev-parse", "--verify", "HEAD").Run() == nil {
		t.Fatal("unexpected commit")
	}
}

func TestInvalidActions(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, args := range [][]string{
		{"--action", "../update-standard"},
		{"--action", "unknown"},
		{"--task", "fix", "--action", "commit"},
		{"--task", "review", "--tag", "api"},
		{"--action", "implement", "--tag", "two words"},
		{"--action", "implement", "--path", "../app.go"},
		{"--action", "implement", "--budget", "0"},
		{"--action", "test", "--action", "commit"},
	} {
		if err := contextCommand(args); err == nil {
			t.Errorf("accepted %v", args)
		}
	}
	if _, err := os.Stat(".engineering"); !os.IsNotExist(err) {
		t.Fatal("invalid context changed registry")
	}
}

func TestContextHelp(t *testing.T) {
	if err := run([]string{"context", "--help"}); err != nil {
		t.Fatal(err)
	}
}

func TestChecklistCatalog(t *testing.T) {
	files, err := assets.Assets.ReadDir("checklists")
	if err != nil || len(files) != len(actions) {
		t.Fatalf("checklists %d, actions %d: %v", len(files), len(actions), err)
	}
	seen := map[string]bool{}
	for action, name := range actions {
		path := "checklists/" + name + ".md"
		text := strings.TrimSpace(asset(path))
		if text == "" || strings.HasPrefix(text, "---") || seen[name] {
			t.Fatalf("invalid checklist for %s", action)
		}
		seen[name] = true
	}
	for n, body := range builtinSkills() {
		if !strings.Contains(asset("skills/scenarios.md"), "## "+n+"\n") || len(references(actionRef, body)) == 0 {
			t.Errorf("missing exercise or action for %s", n)
		}
	}
}

func TestRemovedTask(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, args := range [][]string{{"--task", "audit"}, {"--task=review CLI"}, {"-task", "fix"}} {
		_, err := resolveContext(args)
		if err == nil || !strings.Contains(err.Error(), "--action") || !strings.Contains(err.Error(), "v0.1.1") {
			t.Errorf("%v: %v", args, err)
		}
	}
	if _, e := os.Stat(".engineering"); !os.IsNotExist(e) {
		t.Fatal("obsolete selector changed the project")
	}
}

func TestReviewTestPaths(t *testing.T) {
	for path, want := range map[string]bool{"tests/main.py": true, "service/tests/main.py": true, "tests": true, "contests/main.py": false, "src/main.py": false} {
		got, err := actionTags("review", path, nil)
		if err != nil || got["tests"] != want {
			t.Errorf("%s: %v %v", path, got, err)
		}
	}
}

func TestPackageGuidance(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("SPOR_STANDARDS", "")
	const snapshot = "Routing 1.0.0 v1.0.0"
	var docs []registry.Document
	for topic, v := range map[string]string{"@demo/lib": "1.0.0", "example.org/Widget": "v1.0.0"} {
		docs = append(docs, registry.Document{Topic: topic, Version: v, Source: "https://example.invalid/", OfficialHost: "example.invalid", Section: "Routing", Reviewed: "2026-01-01", Snapshot: snapshot, SHA256: registry.Hash(snapshot), Summary: "Guide for " + topic})
	}
	t.Setenv("SPOR_LIBRARY", "library.json")
	if err := (registry.Plan{"library.json": registry.JSON(docs), "package.json": `{"dependencies":{"@demo/lib":"1.0.0"}}`, "go.mod": "module example.org/service\n\ngo 1.26.12\nrequire example.org/Widget v1.0.0\n"}).Commit(); err != nil {
		t.Fatal(err)
	}
	for topic, path := range map[string]string{"@demo/lib": "main.js", "example.org/Widget": "main.go"} {
		result, err := resolve("review", path, 1200, false, false, topic)
		if err != nil || !strings.Contains(result, "Guide for "+topic) || strings.Count(result, "Guide for ") != 1 {
			t.Errorf("%s: %s %v", topic, result, err)
		}
	}
}
