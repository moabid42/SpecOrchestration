package main

import (
	"os"
	"os/exec"
	"specorchestration/src/registry"
	"strings"
	"testing"
)

func resolve(action, path string, budget int, explain, excluded bool, extra ...string) (string, error) {
	return contextRequest{action: action, extra: extra, path: path, budget: budget, explain: explain, excluded: excluded}.resolve()
}

func TestMixed(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("SPOR_STANDARDS", "")
	if err := exec.Command("git", "init", "-q").Run(); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{"backend", "web"} {
		os.Mkdir(dir, 0755)
	}
	for name, body := range map[string]string{"backend/pricing.py": "", "backend/pytest.ini": "[pytest]", "backend/openapi.yaml": "published", "web/main.ts": "", "README.md": "sample"} {
		if err := os.WriteFile(name, []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	prior := readGuide
	defer func() { readGuide = prior }()
	for _, tc := range []struct{ action, tags, path, want, exclude string }{
		{"bug-fix", "", "backend/pricing.py", "python", "api tests pytest docs commits"},
		{"test", "", "backend/test_pricing.py", "python pytest writing-tests", "api docs commits"},
		{"implement", "server pagination", "backend/orders.py", "python api list pagination contract", "pytest docs commits retry"},
		{"implement", "retry", "backend/client.py", "python retry contract", "api list pagination pytest"},
		{"docs", "", "README.md", "docs documentation", "python pytest api commits"},
		{"commit", "", "backend/pricing.py", "commits", "python api docs pytest"},
	} {
		var read []string
		readGuide = func(p string) ([]byte, error) { read = append(read, p); return os.ReadFile(p) }
		result, err := resolve(tc.action, tc.path, 1200, true, false, strings.Fields(tc.tags)...)
		if err != nil {
			t.Fatal(err)
		}
		for _, id := range strings.Fields(tc.want) {
			if !strings.Contains(result, "["+id) {
				t.Fatalf("missing %s: %s", id, result)
			}
		}
		for _, id := range strings.Fields(tc.exclude) {
			if strings.Contains(result, "["+id) || strings.Contains(strings.Join(read, " "), "/"+id+"-") {
				t.Fatalf("leaked %s: %v %s", id, read, result)
			}
		}
	}
	if e := registry.Check(); e != nil {
		t.Fatal(e)
	}
	result, err := resolve("commit", ".", 1, true, true)
	if err != nil || !strings.Contains(result, "imperative") || !strings.Contains(result, "split") {
		t.Fatal(result, err)
	}
}

func TestOnlyRequestedGuides(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("SPOR_LIBRARY", "")
	if err := (registry.Plan{"web/package.json": `{"dependencies":{"unrelated":"1.0"}}`, "README.md": "sample", "backend/app.py": "pass"}).Commit(); err != nil {
		t.Fatal(err)
	}
	if err := registry.Discover(false, false); err != nil {
		t.Fatal(err)
	}
	file := registry.Base + "guides/" + registry.ID("python", "backend") + ".md"
	if err := os.WriteFile(file, []byte("EXCLUDED_SENTINEL"), 0644); err != nil {
		t.Fatal(err)
	}
	original := readGuide
	t.Cleanup(func() { readGuide = original })
	readGuide = func(p string) ([]byte, error) {
		if p == file {
			t.Fatalf("read excluded %s", p)
		}
		return os.ReadFile(p)
	}
	result, err := resolveContext([]string{"--action", "docs", "--path", "README.md"})
	if err != nil || strings.Contains(result, "unrelated") || strings.Contains(result, "EXCLUDED_SENTINEL") {
		t.Fatalf("unexpected output %v %s", err, result)
	}
}

func TestNearestScopeBeforeTriggers(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("SPOR_STANDARDS", "")
	choices := []registry.Component{
		{Topic: "python", Path: ".", Version: "unspecified", When: "python"},
		{Topic: "python", Path: "a", Version: "unspecified", When: "python"},
		{Topic: "python", Path: "a/sub", Version: "unspecified", When: "python.tests"},
	}
	if err := (registry.Plan{".engineering/decisions.json": registry.JSON(choices)}).Commit(); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ path, action, scope string }{
		{"ab/app.py", "implement", "."},
		{"a/app.py", "implement", "a"},
		{"a/sub/app.py", "test", "a/sub"},
		{"a/sub/app.py", "implement", ""},
	} {
		got := runContext(t, "--action", tc.action, "--path", tc.path)
		if tc.scope == "" {
			if strings.Contains(got, "[python") {
				t.Fatal("outer scope leaked", got)
			}
		} else if strings.Count(got, "[python") != 1 || !strings.Contains(got, "["+registry.ID("python", tc.scope)+"]") {
			t.Fatalf("%v: %s", tc, got)
		}
	}
}
