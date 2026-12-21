package main

import (
	"os"
	"path/filepath"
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
