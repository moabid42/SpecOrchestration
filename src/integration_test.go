package main

import (
	"os"
	"os/exec"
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
