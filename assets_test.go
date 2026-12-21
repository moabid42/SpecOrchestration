package specorchestration

import (
	"io/fs"
	"slices"
	"testing"
)

func TestEmbeddedCheckerSources(t *testing.T) {
	got, err := fs.Glob(Assets, "src/registry/*.go")
	want := []string{"src/registry/check.go", "src/registry/inventory.go", "src/registry/policy.go", "src/registry/store.go"}
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("checker sources %v: %v", got, err)
	}
}
