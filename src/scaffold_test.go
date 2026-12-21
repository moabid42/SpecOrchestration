package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"specorchestration/src/registry"
	"strings"
	"testing"
)

func TestScaffoldManaged(t *testing.T) {
	skillProject(t)
	const state = "## Invoice Manager MVP\nAgreed. Export one invoice.\n"
	if err := (registry.Plan{"docs/state.md": state, "README.md": "Existing readme\n"}).Commit(); err != nil {
		t.Fatal(err)
	}
	if err := registry.DiscoverForTask(); err != nil {
		t.Fatal(err)
	}
	args := []string{"scaffold", ".", "--module", "example.org/invoices"}
	if err := run(append(args, "--dry-run")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat("go.mod"); !os.IsNotExist(err) {
		t.Fatal("preview wrote the module")
	}
	if err := registry.Check(); err != nil {
		t.Fatal("preview changed standards", err)
	}
	for range 2 {
		if err := run(args); err != nil {
			t.Fatal(err)
		}
		if err := registry.Check(); err != nil {
			t.Fatal(err)
		}
	}
	for path, want := range map[string]string{
		"docs/state.md":                state,
		"README.md":                    "Existing readme\n",
		"go.mod":                       "module example.org/invoices\n\ngo " + goVersion + "\n",
		".github/workflows/verify.yml": asset("templates/ci/verify.yml"),
	} {
		if b, err := os.ReadFile(path); err != nil || string(b) != want {
			t.Errorf("%s: %v %s", path, err, b)
		}
	}
	if err := verify("."); err != nil {
		t.Fatal(err)
	}
}

func TestScaffoldConflicts(t *testing.T) {
	for _, name := range []string{"go.mod", "scripts/verify.sh", ".github/workflows/verify.yml", ".git/hooks/pre-commit"} {
		t.Run(name, func(t *testing.T) {
			skillProject(t)
			if err := (registry.Plan{name: "keep"}).Commit(); err != nil {
				t.Fatal(err)
			}
			for _, args := range [][]string{{"scaffold", "."}, {"scaffold", ".", "--dry-run"}} {
				if err := run(args); err == nil || !strings.Contains(err.Error(), name) {
					t.Fatalf("expected conflict at %s: %v", name, err)
				}
			}
			if b, err := os.ReadFile(name); err != nil || string(b) != "keep" {
				t.Fatal("overwritten", err)
			}
			for _, path := range []string{".go-version", registry.Base + "index.yaml"} {
				if _, err := os.Stat(path); !os.IsNotExist(err) {
					t.Fatal("partial scaffold", path)
				}
			}
		})
	}
}

func TestScaffoldBoundaries(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := exec.Command("git", "init", "-q").Run(); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"scaffold", "."}); err == nil {
		t.Fatal("unmanaged repository")
	}
	if err := integrate("install", false); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"scaffold"}, {"scaffold", ".", "extra"}, {"scaffold", ".", "--module", "../other"}, {"scaffold", ".", "--module", "bad\nrequire foo"}, {"scaffold", ".", "--profile", "unknown"}} {
		if err := run(args); err == nil {
			t.Error("accepted", args)
		}
	}
	outside := t.TempDir()
	if err := os.Symlink(outside, "scripts"); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"scaffold", "."}); err == nil {
		t.Fatal("followed symlink")
	}
	if _, err := os.Stat(filepath.Join(outside, "verify.sh")); !os.IsNotExist(err) {
		t.Fatal("escaped")
	}
}

func TestScaffoldRespectsDecisions(t *testing.T) {
	skillProject(t)
	incompatible := registry.Component{Topic: "go", Path: ".", Version: "1.20", When: "go"}
	if err := (registry.Plan{".engineering/decisions.json": registry.JSON([]registry.Component{incompatible})}).Commit(); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"scaffold", "."}); err == nil || !strings.Contains(err.Error(), "binding version conflict") {
		t.Fatal(err)
	}
	if _, err := os.Stat("go.mod"); !os.IsNotExist(err) {
		t.Fatal("wrote conflicting module")
	}
}

func TestScaffoldReservedNames(t *testing.T) {
	skillProject(t)
	for _, module := range []string{"example.com/CON", "example.org/prn.txt", "example.org/aux/sub", "nul", "example.org/cOm1", "example.org/lpt9.go"} {
		for _, dry := range []bool{true, false} {
			args := []string{".", "--module", module}
			if dry {
				args = append(args, "--dry-run")
			}
			if err := scaffold(args); err == nil || !strings.Contains(err.Error(), "invalid Go module path") {
				t.Errorf("%v: %v", args, err)
			}
			if _, err := os.Stat("go.mod"); !os.IsNotExist(err) {
				t.Fatal("wrote invalid module")
			}
		}
	}
	if err := scaffold([]string{".", "--module", "example.org/console/com10", "--dry-run"}); err != nil {
		t.Fatal(err)
	}
}
