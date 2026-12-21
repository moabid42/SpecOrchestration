package main

import (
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
		return explainRule(a[2])
	}
	return editRule(a)
}
