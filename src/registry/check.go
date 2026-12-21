package registry

import (
	"errors"
	"fmt"
	"maps"
	"os"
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
	for _, id := range Keys(inv) {
		r := idx[id]
		l := lock[id]
		if r.Component != inv[id] || id != r.ID {
			return fmt.Errorf("coverage mismatch %s", id)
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
		b, err := os.ReadFile(Base + r.File)
		if err != nil || Hash(string(b)) != l.GuideHash {
			return fmt.Errorf("missing or changed guide %s", id)
		}
	}
	return CheckPolicies()
}
