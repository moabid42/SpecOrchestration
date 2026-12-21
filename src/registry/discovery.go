package registry

import (
	"errors"
	"fmt"
	"maps"
	"os"
)

func guide(id string) string { return "guides/" + id + ".md" }
func Discover(dry, refresh bool) error {
	inv, err := Scan()
	if err != nil {
		return err
	}
	idx := Index{}
	lock := Lock{}
	if err = Optional(Base+"index.yaml", &idx); err != nil {
		return err
	}
	if err = Optional(Base+"sources.lock", &lock); err != nil {
		return err
	}
	if idx == nil || lock == nil {
		return errors.New("invalid registry")
	}
	plan := Plan{}
	for _, id := range Keys(inv) {
		c := inv[id]
		old, exists := idx[id]
		if exists && c == old.Component && old.Status == "verified" && !refresh {
			continue
		}
		ref, reviewed, digest, err := research(c)
		if err != nil {
			return err
		}
		r := Rule{ID: id, Component: c, Strength: "prefer", Status: "pending", Kind: "no compatible reviewed source"}
		if id == "commits" || c.Topic == "contract" {
			r.Strength = "require"
		}
		if ref.text != "" {
			r.Source, r.Section, r.Kind, r.Reviewed = ref.source, ref.section, ref.kind, reviewed
			r.Status = "verified"
			r.File = guide(id)
			content := ref.text + "\n"
			if data, e := os.ReadFile(Base + r.File); e == nil {
				if Hash(string(data)) != lock[id].GuideHash {
					return fmt.Errorf("edited guide %s, reconcile with overrides", id)
				}
				if old.Version == r.Version && string(data) != content {
					fmt.Printf("review upstream change %s: %s -> %s\n", id, data, content)
					if !dry {
						return fmt.Errorf("source change requires review for %s", id)
					}
				}
			} else if !errors.Is(e, os.ErrNotExist) {
				return e
			}
			plan[Base+r.File] = content
			lock[id] = Evidence{r.Source, r.Section, c.Version, reviewed, digest, Hash(content)}
		} else {
			fmt.Println("pending research", id, c.Version)
			if exists && old.Component == c && old.Status == "verified" {
				continue
			}
		}
		idx[id] = r
	}
	// Keep archived guides and evidence for review when their last consumer disappears.
	for id := range idx {
		if _, ok := inv[id]; !ok {
			delete(idx, id)
		}
	}
	plan[Base+"stack.yaml"] = JSON(inv)
	plan[Base+"index.yaml"] = JSON(idx)
	plan[Base+"sources.lock"] = JSON(lock)
	if _, err := os.Stat(Base + "overrides.yaml"); errors.Is(err, os.ErrNotExist) {
		plan[Base+"overrides.yaml"] = "{}\n"
	}
	return plan.Commit(dry)
}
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
