package registry

import (
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"os"
	"strings"
	"time"
)

func guide(id string) string { return "guides/" + id + ".md" }
func Check() error {
	inv, e := Scan()
	if e != nil {
		return e
	}
	var saved Inventory
	var idx Index
	var lock Lock
	for name, target := range map[string]any{"stack.yaml": &saved, "index.yaml": &idx, "sources.lock": &lock} {
		if err := Read(Base+name, target); err != nil {
			return err
		}
	}
	if !maps.Equal(inv, saved) || len(idx) != len(inv) {
		return errors.New("unregistered or changed component, run spor standards discover")
	}
	if err := CheckEvidence(inv, idx, lock, nil); err != nil {
		return err
	}
	return CheckPolicies()
}

// CheckEvidence validates both installed guides and in-memory discoveries.
func CheckEvidence(inv Inventory, idx Index, lock Lock, changes Plan) error {
	for _, id := range Keys(inv) {
		r := idx[id]
		l := lock[id]
		if r.Component != inv[id] || id != r.ID {
			return fmt.Errorf("coverage mismatch %s", id)
		}
		if (r.Strength != "prefer" && r.Strength != "require") || ((id == "commits" || r.Topic == "contract") && r.Strength != "require") {
			return fmt.Errorf("invalid strength for %s", id)
		}
		if r.Status == "pending" {
			fmt.Println("pending research", id)
			if r.Strength == "require" {
				return fmt.Errorf("binding rule %s needs evidence", id)
			}
			continue
		}
		if r.File != guide(id) || r.Status != "verified" || r.Source == "" || r.Section == "" || r.Reviewed == "" || l.Source != r.Source || l.Section != r.Section || l.Reviewed != r.Reviewed || l.Version != r.Version || len(l.Digest) != 64 {
			return fmt.Errorf("invalid evidence for %s", id)
		}
		if _, e := time.Parse(time.DateOnly, r.Reviewed); e != nil {
			return fmt.Errorf("invalid review date for %s", id)
		}
		if _, e := hex.DecodeString(l.Digest); e != nil {
			return fmt.Errorf("invalid digest for %s", id)
		}
		body, ok := changes[Base+r.File]
		if !ok {
			b, err := os.ReadFile(Base + r.File)
			if err != nil {
				return fmt.Errorf("missing or changed guide %s", id)
			}
			body = string(b)
		}
		if Hash(body) != l.GuideHash {
			return fmt.Errorf("missing or changed guide %s", id)
		}
		if r.Kind != "reviewed document" && l.Digest != Hash(r.Source+"\n"+r.Section+"\n"+strings.TrimSuffix(body, "\n")) {
			return fmt.Errorf("invalid source digest for %s", id)
		}
	}
	return nil
}
