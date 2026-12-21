package registry

import (
	"encoding/json"
	"io"
	"os"
	"strings"
	"testing"
)

func TestRemovalRollback(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.WriteFile("original", []byte("owned"), 0755); err != nil {
		t.Fatal(err)
	}
	// Both paths pass preflight. Creating a file first prevents the nested write.
	plan := Plan{"manifest": "new", "manifest/file": "impossible"}
	if err := plan.WriteRemoving(false, io.Discard, []string{"original"}); err == nil {
		t.Fatal("expected write failure")
	}
	if data, err := os.ReadFile("original"); err != nil || string(data) != "owned" {
		t.Fatal(err, string(data))
	}
	if _, err := os.Stat("manifest"); !os.IsNotExist(err) {
		t.Fatal("partial write")
	}
}

func TestLegacyRuleCheck(t *testing.T) {
	var r Rule
	if e := json.Unmarshal([]byte(`{"ID":"go","Check":"exists:unused"}`), &r); e != nil || r.ID != "go" {
		t.Fatal(e, r)
	}
	if strings.Contains(JSON(r), `"Check"`) {
		t.Fatal("obsolete field written")
	}
}
