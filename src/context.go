package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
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

func intent(task, path string) (tags, string) {
	task = strings.ToLower(task)
	has := func(re string) bool { return regexp.MustCompile(`\b(` + re + `)\b`).MatchString(task) }
	if has("commit|committing") {
		return tags{"commit": true}, "commits"
	}
	t := tags{}
	for _, word := range strings.FieldsFunc(task, func(r rune) bool { return r < 'a' || r > 'z' }) {
		t[word] = true
	}
	if strings.HasSuffix(path, ".md") || has("docs|readme|documentation") {
		return tags{"docs": true}, "documentation"
	}
	pathTags(t, path)
	t["ci"] = t["ci"] || has("ci|workflow")
	t["tests"] = t["tests"] || has("test|tests|testing|pytest")
	t["retry"] = has("retry|retries")
	t["api"] = has("rest|api|endpoint|pagination|paginated") || t["retry"]
	t["server"] = t["api"] && !has("client|retry|retries")
	t["pagination"] = has("pagination|paginated")
	t["list"] = has("collection|list") || t["pagination"]
	switch {
	case has("discover standards|standards discovery"):
		return t, "discover-standards"
	case has("new product|product discovery|new project"):
		return t, "product-discovery"
	case has("bootstrap"):
		return t, "bootstrap"
	case has("architecture|architectural"):
		return t, "architecture-review"
	case has("review"):
		return t, "code-review"
	case has("refactor|refactoring"):
		return t, "refactoring"
	case has("dependency|dependencies"):
		return t, "dependencies"
	case t["ci"]:
		return t, "ci-setup"
	case has("release"):
		return t, "release-preparation"
	case t["tests"]:
		return t, "writing-tests"
	case has("fix|bug|defect"):
		return t, "bug-fixes"
	}
	return t, ""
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
	task, action, path string
	extra              []string
	budget             int
	explain, excluded  bool
}

func (q contextRequest) resolve() (string, error) {
	path := filepath.Clean(q.path)
	if !filepath.IsLocal(path) || q.budget < 1 {
		return "", fmt.Errorf("require relative path and positive budget")
	}
	var t tags
	var skill string
	if q.action != "" {
		var err error
		t, err = actionTags(q.action, path, q.extra)
		if err != nil {
			return "", err
		}
		skill = actions[q.action]
	} else {
		if strings.TrimSpace(q.task) == "" || len(q.extra) > 0 {
			return "", fmt.Errorf("provide --action NAME [--tag TERM] or --task TEXT")
		}
		t, skill = intent(q.task, path)
	}
	readOnly := q.action == "brainstorm" || q.action == "audit" || q.action == "explain"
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
		match := nearest[r.Topic] == r.Path && t.matches(r.When)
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
	if skill != "" {
		file := "skills/" + skill + "/SKILL.md"
		b, e := assets.Assets.ReadFile(file)
		if e != nil {
			return "", e
		}
		_, body, _ := strings.Cut(string(b), "\n---\n")
		emit(skill+" checklist", "action", file, body)
	}
	if skill == "commits" {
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

	selector := func(dest *string) func(string) error {
		return func(value string) error {
			if q.action != "" || q.task != "" || strings.TrimSpace(value) == "" {
				return fmt.Errorf("provide exactly one --action or --task")
			}
			*dest = value
			return nil
		}
	}
	f.Func("action", "one of "+strings.Join(registry.Keys(actions), ", "), selector(&q.action))
	f.Func("task", "infer action from free text", selector(&q.task))
	f.Func("tag", "additional trigger term for --action (repeatable)", func(value string) error { q.extra = append(q.extra, value); return nil })
	f.StringVar(&q.path, "path", ".", "target")
	f.IntVar(&q.budget, "budget", 1200, "soft token target")
	f.BoolVar(&q.explain, "explain", false, "trace matches")
	f.BoolVar(&q.excluded, "show-excluded", false, "trace exclusions")
	if err := f.Parse(a); err != nil {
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
