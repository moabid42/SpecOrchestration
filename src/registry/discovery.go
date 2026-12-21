package registry

import (
	"errors"
	"fmt"
	"io"
	"os"
)

func Discover(dry, refresh bool) error { return discover(dry, refresh, os.Stdout) }
func DiscoverForTask() error           { return discover(false, false, io.Discard) }
func discover(dry, refresh bool, out io.Writer) error {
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
	if _, err := os.Stat(Base + "overrides.yaml"); errors.Is(err, os.ErrNotExist) {
		plan[Base+"overrides.yaml"] = "{}\n"
	}
	return plan.Write(dry, out)
}
