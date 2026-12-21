package main

import (
	"fmt"
	"slices"
	"specorchestration/src/registry"
)

func standards(a []string) error {
	switch {
	case slices.Equal(a, []string{"discover"}), slices.Equal(a, []string{"discover", "--dry-run"}):
		return registry.Discover(len(a) > 1, false)
	case slices.Equal(a, []string{"refresh", "--dry-run"}):
		return registry.Discover(true, true)
	case slices.Equal(a, []string{"check", "--offline"}):
		return registry.Check()
	case len(a) == 3 && a[0] == "show" && a[1] == "--why":
		var idx registry.Index
		var lock registry.Lock
		if e := registry.Read(registry.Base+"index.yaml", &idx); e != nil {
			return e
		}
		if e := registry.Read(registry.Base+"sources.lock", &lock); e != nil {
			return e
		}
		id := a[2]
		if r, ok := idx[id]; ok {
			fmt.Print(registry.JSON(r), registry.JSON(lock[id]))
			return nil
		}
	}
	return fmt.Errorf("unknown standards operation or ID")
}
