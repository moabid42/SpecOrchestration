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
