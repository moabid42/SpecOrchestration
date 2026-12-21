package registry

import (
	"os"
	"testing"
)

func put(t *testing.T, p, s string) {
	t.Helper()
	if err := os.WriteFile(p, []byte(s), 0644); err != nil {
		t.Fatal(err)
	}
}
func TestDiscovery(t *testing.T) {
	t.Chdir(t.TempDir())
	put(t, "go.mod", "module example\n\ngo 1.26.12\n")
	if err := Discover(false, false); err != nil {
		t.Fatal(err)
	}
	if err := Check(); err != nil {
		t.Fatal(err)
	}
	put(t, Base+"index.yaml", "{}")
	if Check() == nil {
		t.Fatal("missing coverage passed")
	}
}

func TestSupportTools(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.MkdirAll(".github/workflows", 0755); err != nil {
		t.Fatal(err)
	}
	put(t, ".github/workflows/check.yml", "name: Test")
	put(t, "build.sh", "#!/bin/sh\n")
	if err := Discover(false, false); err != nil {
		t.Fatal(err)
	}
	var idx Index
	if e := Read(Base+"index.yaml", &idx); e != nil {
		t.Fatal(e)
	}
	if idx["shell"].Status != "verified" || idx["github-actions"].Status != "verified" {
		t.Fatal("missing tools")
	}
	var lock Lock
	if err := Read(Base+"sources.lock", &lock); err != nil {
		t.Fatal(err)
	}
	l := lock["commits"]
	l.Digest = Hash("wrong")
	lock["commits"] = l
	put(t, Base+"sources.lock", JSON(lock))
	if Check() == nil {
		t.Fatal("invalid source digest accepted")
	}
}
