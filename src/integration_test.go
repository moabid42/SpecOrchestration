package main

import (
	"os"
	"os/exec"
	"specorchestration/src/registry"
	"strings"
	"testing"
)

func TestOwnership(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := exec.Command("git", "init", "-q").Run(); err != nil {
		t.Fatal(err)
	}
	name := "AGENTS.md"
	os.WriteFile(name, []byte("original"), 0644)
	must := func(op string, dry bool) {
		t.Helper()
		if e := integrate(op, dry); e != nil {
			t.Fatal(e)
		}
	}
	must("install", true)
	if _, err := os.Stat(".engineering"); !os.IsNotExist(err) {
		t.Fatal("dry run wrote")
	}
	must("install", false)
	must("install", false)
	original, _ := os.ReadFile(name)
	os.WriteFile(name, []byte(strings.Replace(string(original), "Identify", "Break", 1)), 0644)
	if integrate("update", false) == nil || integrate("uninstall", false) == nil {
		t.Fatal("missed conflict")
	}
	os.WriteFile(name, append(original, []byte("extra\n")...), 0644)
	must("update", false)
	must("uninstall", false)
	result, _ := os.ReadFile(name)
	if string(result) != "originalextra\n" {
		t.Fatalf("restored %q", result)
	}
}

func TestManagedSkills(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := exec.Command("git", "init", "-q").Run(); err != nil {
		t.Fatal(err)
	}
	skills := []string{"spor-implement", "spor-fix", "spor-brainstorm", "spor-scaffold", "spor-audit", "spor-explain", "update-standard", "spor-improve", "spor-create"}
	first := ".agents/skills/spor-fix/SKILL.md"
	if err := os.MkdirAll(".agents/skills/spor-fix", 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(first, []byte("local"), 0644); err != nil {
		t.Fatal(err)
	}
	if integrate("install", false) == nil {
		t.Fatal("overwrote local skill")
	}
	if _, err := os.Stat(manifest); !os.IsNotExist(err) {
		t.Fatal("partial installation")
	}
	if err := os.Remove(first); err != nil {
		t.Fatal(err)
	}
	if err := integrate("install", false); err != nil {
		t.Fatal(err)
	}
	for _, name := range skills {
		file := "skills/" + name + "/SKILL.md"
		got, err := os.ReadFile(".agents/" + file)
		if err != nil || string(got) != asset(file) {
			t.Fatalf("%s: %v", name, err)
		}
	}
	if err := os.WriteFile(first, []byte("edited"), 0644); err != nil {
		t.Fatal(err)
	}
	for _, op := range []string{"update", "uninstall"} {
		if integrate(op, false) == nil {
			t.Errorf("%s accepted changed skill", op)
		}
	}
	if err := os.Remove(first); err != nil {
		t.Fatal(err)
	}
	if err := integrate("update", false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(first); err != nil {
		t.Fatal(err)
	}
	if err := integrate("uninstall", false); err != nil {
		t.Fatal(err)
	}
	for _, name := range skills {
		if _, err := os.Stat(".agents/skills/" + name + "/SKILL.md"); !os.IsNotExist(err) {
			t.Errorf("left skill %s", name)
		}
	}
}

func TestRetireManagedSkill(t *testing.T) {
	for _, op := range []string{"update", "uninstall"} {
		t.Run(op, func(t *testing.T) {
			skillProject(t)
			s := readStore(t, "project")
			path := skillPath("spor-retired")
			s.owner.Hashes[path] = registry.Hash("original")
			if err := (registry.Plan{manifest: registry.JSON(s.owner), path: "edited"}).Commit(); err != nil {
				t.Fatal(err)
			}
			if err := integrate(op, false); err == nil {
				t.Fatal("dropped ownership of edited skill")
			}
			if err := os.WriteFile(path, []byte("original"), 0644); err != nil {
				t.Fatal(err)
			}
			var out strings.Builder
			if err := integrateWithOutput(op, true, &out); err != nil || !strings.Contains(out.String(), "remove "+path) {
				t.Fatal(err, out.String())
			}
			if _, err := os.Stat(path); err != nil {
				t.Fatal(err)
			}
			if err := integrate(op, false); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(path); !os.IsNotExist(err) {
				t.Fatal("retired skill left behind")
			}
			if err := integrate("install", false); err != nil {
				t.Fatal(err)
			}
			if _, ok := readStore(t, "project").owner.Hashes[path]; ok {
				t.Fatal("retained ownership")
			}
		})
	}
}

func TestSharedCommitCheck(t *testing.T) {
	skillProject(t)
	const file = ".engineering/commit-check.sh"
	if err := (registry.Plan{".github/workflows/other.yaml": "run: sh " + file + " range HEAD\n"}).Commit(); err != nil {
		t.Fatal(err)
	}
	for _, op := range []string{"uninstall", "install", "update", "uninstall"} {
		if err := integrate(op, false); err != nil {
			t.Fatal(err)
		}
		if b, e := os.ReadFile(file); e != nil || string(b) != asset("templates/hooks/commit-check.sh") {
			t.Fatal(op, e)
		}
	}
	if err := os.WriteFile(file, []byte("local"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := integrate("install", false); err == nil {
		t.Fatal("claimed local script")
	}
}

func TestScaffoldRollbackRecovery(t *testing.T) {
	skillProject(t)
	owner := readStore(t, "project").owner
	const file = ".agents/skills/spor-scaffold/SKILL.md"
	delete(owner.Hashes, file)
	writeOwner := func(version string) {
		owner.Version = version
		if err := os.WriteFile(manifest, []byte(registry.JSON(owner)), 0644); err != nil {
			t.Fatal(err)
		}
	}
	writeOwner("0.2.0")
	if integrate("update", true) == nil {
		t.Fatal("claimed unrelated file")
	}
	writeOwner("0.1.1")
	original := asset("skills/spor-scaffold/SKILL.md")
	if err := os.WriteFile(file, []byte(original+"local"), 0644); err != nil {
		t.Fatal(err)
	}
	if integrate("update", true) == nil {
		t.Fatal("accepted edited skill")
	}
	if err := os.WriteFile(file, []byte(original), 0644); err != nil {
		t.Fatal(err)
	}
	for _, dry := range []bool{true, false} {
		var out strings.Builder
		if err := integrateWithOutput("update", dry, &out); err != nil || !strings.Contains(out.String(), file) {
			t.Fatalf("dry=%t: %v %s", dry, err, out.String())
		}
	}
	if readStore(t, "project").owner.Hashes[file] != registry.Hash(original) {
		t.Fatal("failed to restore ownership")
	}
}
