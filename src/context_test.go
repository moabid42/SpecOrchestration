package main

import (
	"os"
	"os/exec"
	"specorchestration/src/registry"
	"strings"
	"testing"
)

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
	for _, tc := range []struct{ task, path, want, exclude string }{
		{"fix rounding", "backend/pricing.py", "python", "api tests pytest docs commits"},
		{"write regression test", "backend/test_pricing.py", "python pytest writing-tests", "api docs commits"},
		{"design paginated REST collection", "backend/orders.py", "python api list pagination contract", "pytest docs commits retry"},
		{"change client retry", "backend/client.py", "python retry contract", "api list pagination pytest"},
		{"edit README wording", "README.md", "docs documentation", "python pytest api commits"},
		{"commit staged work", "backend/pricing.py", "commits", "python api docs pytest"},
	} {
		var read []string
		readGuide = func(p string) ([]byte, error) { read = append(read, p); return os.ReadFile(p) }
		result, err := resolve(tc.task, tc.path, 1200, true, false)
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
	if err := (registry.Plan{"web/package.json": `{"dependencies":{"unrelated":"1.0"}}`, "README.md": "sample", "backend/app.py": "pass"}).Commit(false); err != nil {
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
	old := os.Stdout
	output, err := os.CreateTemp(t.TempDir(), "trace")
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = output
	err = contextCommand([]string{"--task", "edit wording", "--path", "README.md"})
	os.Stdout = old
	output.Close()
	b, _ := os.ReadFile(output.Name())
	if err != nil || strings.Contains(string(b), "unrelated") || strings.Contains(string(b), "EXCLUDED_SENTINEL") {
		t.Fatalf("unexpected output %v %s", err, b)
	}
}
