package registry

import (
	"errors"
	"fmt"
	"io"
	"os"
)

// Discovery keeps the selected registry and any newly resolved guides together.
// Read-only actions can use the same evidence without installing it.
type Discovery struct {
	Index   Index
	Lock    Lock
	Changes Plan
}

func Discover(dry, refresh bool) error { return discover(dry, refresh, os.Stdout) }
func DiscoverForTask() error           { return discover(false, false, io.Discard) }

func discover(dry, refresh bool, out io.Writer) error {
	inv, err := Scan()
	if err != nil {
		return err
	}
	d := Discovery{Changes: Plan{}}
	if err := d.prepare(inv, dry, refresh, false, out); err != nil {
		return err
	}
	return d.Changes.Write(dry, out)
}

// ResolveInventory reuses a scan and includes newly requested topics in the same write.
func ResolveInventory(inv Inventory, changes Plan, readOnly bool) (Discovery, error) {
	if changes == nil {
		changes = Plan{}
	}
	d := Discovery{Changes: changes}
	err := d.prepare(inv, false, false, readOnly, io.Discard)
	if err == nil && !readOnly {
		err = d.Changes.Write(false, io.Discard)
	}
	return d, err
}

// Only initialize overrides for a new registry. A missing policy file in
// an established project needs recovery, even during a read-only lookup.
func FreshPolicies() (bool, error) {
	const file = Base + "overrides.yaml"
	if _, err := os.Stat(file); !errors.Is(err, os.ErrNotExist) {
		return false, err
	}
	for _, marker := range []string{"history.json", "rules", "stack.yaml", "index.yaml", "sources.lock"} {
		if _, err := os.Lstat(Base + marker); err == nil {
			return false, fmt.Errorf("missing %s, restore the policy index before continuing", file)
		} else if !errors.Is(err, os.ErrNotExist) {
			return false, err
		}
	}
	return true, nil
}

func (d *Discovery) prepare(inv Inventory, dry, refresh, offline bool, out io.Writer) error {
	fresh, err := FreshPolicies()
	if err != nil {
		return err
	}
	idx := Index{}
	lock := Lock{}
	if err := Optional(Base+"index.yaml", &idx); err != nil {
		return err
	}
	if err := Optional(Base+"sources.lock", &lock); err != nil {
		return err
	}
	if idx == nil || lock == nil {
		return errors.New("invalid registry")
	}
	plan := d.Changes
	for _, id := range Keys(inv) {
		c := inv[id]
		old, exists := idx[id]
		if exists && c == old.Component && old.Status == "verified" && !refresh {
			continue
		}
		ref, reviewed, digest, err := research(c, offline)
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
					fmt.Fprintf(out, "review upstream change %s: %s -> %s\n", id, data, content)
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
			fmt.Fprintln(out, "pending research", id, c.Version)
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
	if fresh {
		plan[Base+"overrides.yaml"] = "{}\n"
	}
	d.Index, d.Lock = idx, lock
	return nil
}
