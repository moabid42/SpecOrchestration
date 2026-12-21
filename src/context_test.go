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
