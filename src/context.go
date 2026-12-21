package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	assets "specorchestration"
	"specorchestration/src/registry"
	"strings"
)

var readGuide = os.ReadFile

type tags map[string]bool

func (t tags) matches(when string) bool {
	for _, part := range strings.Split(when, ".") {
		if part != "always" && !t[part] {
			return false
		}
	}
	return true
}
func inside(path, dir string) bool {
	return dir == "." || path == dir || strings.HasPrefix(path, dir+"/")
}

// Register only requested domains under the closest observed component.
func cover(t tags, path string, readOnly bool) (registry.Discovery, error) {
	inv, e := registry.Scan()
	if e != nil {
		return registry.Discovery{}, e
	}
	root := "."
	for _, c := range inv {
		if inside(path, c.Path) && c.Path != "." && (root == "." || len(c.Path) > len(root)) {
			root = c.Path
		}
	}
	var topics []registry.Component
	name := registry.Base + "topics.json"
	if err := registry.Optional(name, &topics); err != nil {
		return registry.Discovery{}, err
	}
	changed := false
	triggers := map[string]string{
		"api": "server", "list": "server.list", "pagination": "server.pagination", "retry": "retry",
	}
	for _, topic := range registry.Keys(triggers) {
		when := triggers[topic]
		if !t.matches(when) {
			continue
		}
		covered := false
		for _, c := range inv {
			if c.Topic == topic && inside(path, c.Path) {
				covered = true
			}
		}
		if !covered {
			c := registry.Component{Topic: topic, Path: root, Version: "design", When: when}
			topics = append(topics, c)
			inv[registry.ID(topic, root)] = c
			changed = true
		}
	}
	changes := registry.Plan{}
	if changed {
		changes[name] = registry.JSON(topics)
	}
	return registry.ResolveInventory(inv, changes, readOnly)
}

type contextRequest struct {
	action, path      string
	extra             []string
	budget            int
	explain, excluded bool
}

func (q contextRequest) resolve() (string, error) {
	path := filepath.Clean(q.path)
	if !filepath.IsLocal(path) || q.budget < 1 {
		return "", fmt.Errorf("require relative path and positive budget")
	}
	if q.action == "" {
		return "", fmt.Errorf("provide --action NAME, see spor context --help")
	}
	t, err := actionTags(q.action, path, q.extra)
	if err != nil {
		return "", err
	}
	readOnly := q.action == "brainstorm" || q.action == "product-discovery" || q.action == "audit" || q.action == "explain"
	d, err := cover(t, path, readOnly)
	if err != nil {
		return "", err
	}
	idx, lock := d.Index, d.Lock
	var out strings.Builder
	total := 0
	emit := func(id, why, file, body string) {
		tokens := (len(body) + 3) / 4
		total += tokens
		fmt.Fprintf(&out, "[%s] %s\n", id, strings.TrimSpace(body))
		if q.explain {
			fmt.Fprintf(&out, "  matched %s from %s (~%d tokens)\n", why, file, tokens)
		}
	}
	// The nearest scope shadows its parent even when its trigger is inactive.
	// All matching directories are ancestors of the same target.
	nearest := make(map[string]string)
	for _, r := range idx {
		if inside(path, r.Path) {
			if prior, ok := nearest[r.Topic]; !ok || inside(r.Path, prior) {
				nearest[r.Topic] = r.Path
			}
		}
	}
	for _, id := range registry.Keys(idx) {
		r := idx[id]
		// A dotted package name is one tag. Keep conjunction semantics
		// for policy triggers and existing multi-tag callers.
		matched := t.matches(r.When)
		if t[r.Topic] {
			prefix, qualified := strings.CutSuffix(r.When, "."+r.Topic)
			matched = matched || r.When == r.Topic || (qualified && t[prefix])
		}
		match := nearest[r.Topic] == r.Path && matched
		if !match {
			if q.excluded {
				fmt.Fprintln(&out, "excluded", id, r.Path, r.When)
			}
			continue
		}
		if r.Status != "verified" {
			if r.Strength == "require" {
				return "", fmt.Errorf("unresolved requirement %s", id)
			}
			fmt.Fprintln(&out, "pending", id)
			continue
		}
		if !filepath.IsLocal(r.File) {
			return "", fmt.Errorf("invalid guide %s", id)
		}
		file := registry.Base + r.File
		body, pending := d.Changes[file]
		if readOnly && pending {
			file += " (in memory)"
		} else {
			b, e := readGuide(file)
			if e != nil {
				return "", e
			}
			body = string(b)
		}
		if registry.Hash(body) != lock[id].GuideHash {
			return "", fmt.Errorf("changed guide %s", id)
		}
		emit(id, r.Strength+" "+r.Path+" "+r.When, file, body)
	}
	if err := selectRules(t, emit); err != nil {
		return "", err
	}
	checklist := actions[q.action]
	file := checklistPath(checklist)
	body, err := assets.Assets.ReadFile(file)
	if err != nil {
		return "", err
	}
	emit(checklist+" checklist", "action", file, string(body))
	if q.action == "commit" {
		diff, e := exec.Command("git", "diff", "--cached", "--stat").Output()
		if e != nil {
			return "", e
		}
		fmt.Fprintln(&out, "staged", strings.TrimSpace(string(diff)))
	}
	if total > q.budget {
		fmt.Fprintln(&out, "split task: guidance exceeds soft budget, retain all requirements")
	}
	if q.explain {
		fmt.Fprintf(&out, "~%d/%d guidance tokens, host overhead excluded\n", total, q.budget)
	}
	return out.String(), nil
}

func resolveContext(a []string) (string, error) {
	f := flag.NewFlagSet("context", flag.ContinueOnError)
	var q contextRequest

	f.Func("action", "one of "+strings.Join(registry.Keys(actions), ", "), func(value string) error {
		if q.action != "" || strings.TrimSpace(value) == "" {
			return fmt.Errorf("provide exactly one --action")
		}
		q.action = value
		return nil
	})
	f.Func("tag", "additional trigger term for --action (repeatable)", func(value string) error { q.extra = append(q.extra, value); return nil })
	f.StringVar(&q.path, "path", ".", "target")
	f.IntVar(&q.budget, "budget", 1200, "soft token target")
	f.BoolVar(&q.explain, "explain", false, "trace matches")
	f.BoolVar(&q.excluded, "show-excluded", false, "trace exclusions")
	if err := f.Parse(a); err != nil {
		if err != flag.ErrHelp {
			for _, arg := range a {
				if key, _, _ := strings.Cut(arg, "="); key == "--task" || key == "-task" {
					return "", fmt.Errorf("--task was removed in 0.2.0. Use --action NAME with optional --tag terms or use v0.1.1 for free-text routing")
				}
			}
		}
		return "", err
	}
	if f.NArg() != 0 {
		return "", fmt.Errorf("unexpected context arguments")
	}
	return q.resolve()
}

func contextCommand(a []string) error {
	result, err := resolveContext(a)
	if err == flag.ErrHelp {
		return nil
	}
	if err == nil {
		fmt.Print(result)
	}
	return err
}
