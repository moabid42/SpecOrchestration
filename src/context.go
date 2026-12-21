package main

import (
	"flag"
	"fmt"
	"io"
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
	if lang := registry.Language(path); lang != "" {
		t[lang] = true
	} else if st, e := os.Stat(path); e == nil && st.IsDir() {
		entries, _ := os.ReadDir(path)
		for _, f := range entries {
			if lang := registry.Language(f.Name()); lang != "" {
				t[lang] = true
			}
		}
	}
	t["ci"] = has("ci|workflow") || strings.HasPrefix(path, ".github/workflows/")
	t["tests"] = has("test|tests|testing|pytest") || strings.Contains(path, "/tests/") || strings.HasPrefix(filepath.Base(path), "test_") || strings.HasSuffix(path, "_test.go")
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
func cover(t tags, path string) error {
	inv, e := registry.Scan()
	if e != nil {
		return e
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
		return err
	}
	changed := false
	for _, topic := range []string{"api", "list", "pagination", "retry"} {
		when := "server"
		if topic == "retry" {
			when = "retry"
		} else if topic != "api" {
			when += "." + topic
		}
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
			topics = append(topics, registry.Component{Topic: topic, Path: root, Version: "design", When: when})
			changed = true
		}
	}
	if changed {
		if err := (registry.Plan{name: registry.JSON(topics)}).Write(false, io.Discard); err != nil {
			return err
		}
	}
	return registry.DiscoverForTask()
}

func resolve(task, path string, budget int, explain, excluded bool) (string, error) {
	path = filepath.Clean(path)
	if !filepath.IsLocal(path) || task == "" || budget < 1 {
		return "", fmt.Errorf("require task, relative path and positive budget")
	}
	t, skill := intent(task, path)
	if err := cover(t, path); err != nil {
		return "", err
	}
	var idx registry.Index
	var lock registry.Lock
	if err := registry.Read(registry.Base+"index.yaml", &idx); err != nil {
		return "", err
	}
	if err := registry.Read(registry.Base+"sources.lock", &lock); err != nil {
		return "", err
	}
	var out strings.Builder
	total := 0
	emit := func(id, why, file, body string) {
		tokens := (len(body) + 3) / 4
		total += tokens
		fmt.Fprintf(&out, "[%s] %s\n", id, strings.TrimSpace(body))
		if explain {
			fmt.Fprintf(&out, "  matched %s from %s (~%d tokens)\n", why, file, tokens)
		}
	}
	for _, id := range registry.Keys(idx) {
		r := idx[id]
		match := inside(path, r.Path) && t.matches(r.When)
		for _, other := range idx {
			if other.Topic == r.Topic && other.Path != r.Path && inside(other.Path, r.Path) && inside(path, other.Path) {
				match = false
			}
		}
		if !match {
			if excluded {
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
		b, e := readGuide(file)
		if e != nil {
			return "", e
		}
		if registry.Hash(string(b)) != lock[id].GuideHash {
			return "", fmt.Errorf("changed guide %s", id)
		}
		emit(id, r.Strength+" "+r.Path+" "+r.When, file, string(b))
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
	if t["commit"] {
		diff, e := exec.Command("git", "diff", "--cached", "--stat").Output()
		if e != nil {
			return "", e
		}
		fmt.Fprintln(&out, "staged", strings.TrimSpace(string(diff)))
	}
	if total > budget {
		fmt.Fprintln(&out, "split task: guidance exceeds soft budget, retain all requirements")
	}
	if explain {
		fmt.Fprintf(&out, "~%d/%d guidance tokens, host overhead excluded\n", total, budget)
	}
	return out.String(), nil
}
func contextCommand(a []string) error {
	f := flag.NewFlagSet("context", flag.ContinueOnError)
	task := f.String("task", "", "intent")
	path := f.String("path", ".", "target")
	budget := f.Int("budget", 1200, "soft token target")
	explain := f.Bool("explain", false, "trace matches")
	excluded := f.Bool("show-excluded", false, "trace exclusions")
	if e := f.Parse(a); e != nil {
		return e
	}
	if len(f.Args()) != 0 {
		return fmt.Errorf("unexpected context arguments")
	}
	result, err := resolve(*task, *path, *budget, *explain, *excluded)
	if err == nil {
		fmt.Print(result)
	}
	return err
}
