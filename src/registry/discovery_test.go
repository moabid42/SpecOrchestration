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
	if err := DiscoverForTask(); err != nil {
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

func TestInventoryCollisions(t *testing.T) {
	t.Chdir(t.TempDir())
	put(t, "go.mod", "module example.org/service\n\ngo 1.26.12\n")
	put(t, "openapi.json", "json")
	put(t, "openapi.yaml", "yaml")
	put(t, "package.json", `{"dependencies":{"contract":"1","go":"2"}}`)
	if err := DiscoverForTask(); err != nil {
		t.Fatal(err)
	}
	var idx Index
	if err := Read(Base+"index.yaml", &idx); err != nil {
		t.Fatal(err)
	}
	if idx["contract"].When != "api" || idx["contract"].Strength != "require" || idx["go"].Version != "1.26.12" {
		t.Error("package displaced a built-in component")
	}
	for _, path := range []string{"go.mod", "openapi.json", "openapi.yaml", "package.json"} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		changed := string(data) + " updated"
		switch path {
		case "go.mod":
			changed = "module example.org/service\n\ngo 1.26.11\n"
		case "package.json":
			changed = `{"dependencies":{"contract":"2","go":"2"}}`
		}
		put(t, path, changed)
		if Check() == nil {
			t.Errorf("missed change to %s", path)
		}
		put(t, path, string(data))
		if err := Check(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestGoRequirements(t *testing.T) {
	t.Chdir(t.TempDir())
	put(t, "go.mod", `module example.org/service

go 1.26.12
require example.org/helper v1.2.3 // indirect
require(
	"example.org/app" v1.2.4 // indirect
	example.org/lib v1.0.0
)
exclude (
	example.org/removed v1.2.5
)
`)
	inv, err := Scan()
	if err != nil {
		t.Fatal(err)
	}
	for topic, v := range map[string]string{"example.org/helper": "v1.2.3", "example.org/app": "v1.2.4", "example.org/lib": "v1.0.0", "example.org/removed": ""} {
		if got := inv[ID(topic, ".")].Version; got != v {
			t.Errorf("%s: got %q want %q", topic, got, v)
		}
	}
}
