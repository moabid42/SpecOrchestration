package main

import (
	"errors"
	"flag"
	"fmt"
	"regexp"
	"slices"
	assets "specorchestration"
	"specorchestration/src/registry"
	"strings"
	"unicode/utf8"
)

const skillsUsage = `spor skills list | validate [NAME]
spor skills show|explain|history NAME
spor skills diff NAME [--file FILE | --reset]
spor skills apply NAME (--file FILE | --reset) --revision HASH --reason TEXT
spor skills revert NAME ID
spor skills test NAME [--file FILE] [--keep]
Use --scope project (default) or personal. Read with --scope builtin or effective.`

var skillName = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
var descriptionStart = regexp.MustCompile(`^[a-zA-Z]`)
var actionRef = regexp.MustCompile(`--action(?:\s+|=)([a-zA-Z0-9_/-]+(?:\.[a-zA-Z0-9_-]+)*)`)
var skillRef = regexp.MustCompile(`(skill:)?\$([a-z0-9]+(?:-[a-z0-9]+)*)\b`)

// A hyphenated name is unambiguous. Single words can also be shell
// variables. Accept explicit skill:$name and existing catalog entries.
func (c catalog) dependencies(text string) []string {
	found := map[string]bool{}
	for _, m := range skillRef.FindAllStringSubmatch(text, -1) {
		name := m[2]
		_, known := c[name]
		if m[1] != "" || strings.Contains(name, "-") || known {
			found[name] = true
		}
	}
	return registry.Keys(found)
}

func skillPath(name string) string { return ".agents/skills/" + name + "/SKILL.md" }

func builtinSkills() map[string]string {
	result := map[string]string{}
	dirs, err := assets.Assets.ReadDir("skills")
	if err != nil {
		panic(err)
	}
	for _, d := range dirs {
		name := d.Name()
		if d.IsDir() && (strings.HasPrefix(name, "spor-") || name == "update-standard") {
			result[name] = asset("skills/" + name + "/SKILL.md")
		}
	}
	return result
}

type skill struct {
	text, source string
}

type catalog map[string]skill

func references(re *regexp.Regexp, text string) []string {
	found := map[string]bool{}
	for _, m := range re.FindAllStringSubmatch(text, -1) {
		found[m[1]] = true
	}
	return registry.Keys(found)
}

// Managed skills use a small, single-line subset of YAML frontmatter.
func (c catalog) validate(name string) (string, error) {
	s := c[name]
	lines := strings.SplitN(strings.ReplaceAll(s.text, "\r\n", "\n"), "\n", 5)
	if len(lines) != 5 || lines[0] != "---" || lines[1] != "name: "+name || lines[3] != "---" ||
		strings.TrimSpace(lines[4]) == "" || !utf8.ValidString(s.text) || strings.ContainsRune(s.text, 0) {
		return "", fmt.Errorf("%s: expected --- delimiters, matching name, description and nonempty body", name)
	}
	desc, ok := strings.CutPrefix(lines[2], "description: ")
	if !ok || len(desc) > 1024 || !descriptionStart.MatchString(desc) || strings.ContainsAny(desc, "<>#\t") || strings.Contains(desc, ": ") || strings.HasSuffix(desc, ":") {
		return "", fmt.Errorf("%s: expected a plain one-line description", name)
	}
	for _, a := range references(actionRef, lines[4]) {
		if actions[a] == "" {
			return "", fmt.Errorf("%s: unknown action %s", name, a)
		}
	}
	for _, dep := range c.dependencies(lines[4]) {
		if _, ok := c[dep]; !ok {
			return "", fmt.Errorf("%s: missing skill %s", name, dep)
		}
	}
	return desc, nil
}

func bundledCatalog() catalog {
	c := catalog{}
	for name, text := range builtinSkills() {
		c[name] = skill{text, "builtin"}
	}
	return c
}

func validSkillName(name string) bool { return len(name) <= 63 && skillName.MatchString(name) }

type skillRequest struct {
	op, name, scope, file, rev, reason, undo string
	reset, keep                              bool
}

func skillsCommand(args []string) error {
	if len(args) == 0 || args[0] == "--help" {
		fmt.Println(skillsUsage)
		return nil
	}
	op, args := args[0], args[1:]
	var name string
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		name, args = args[0], args[1:]
		if !validSkillName(name) {
			return errors.New("invalid skill name")
		}
	}
	if op == "list" && name != "" || op != "list" && op != "validate" && name == "" {
		return errors.New(skillsUsage)
	}
	q := skillRequest{op: op, name: name}
	f := flag.NewFlagSet("skills "+op, flag.ContinueOnError)
	f.StringVar(&q.scope, "scope", "project", "skill source")
	if op == "test" || op == "diff" || op == "apply" {
		f.StringVar(&q.file, "file", "", "candidate SKILL.md")
	}
	if op == "test" {
		f.BoolVar(&q.keep, "keep", false, "keep disposable project for an agent exercise")
	}
	if op == "diff" || op == "apply" {
		f.BoolVar(&q.reset, "reset", false, "release override")
	}
	if op == "apply" {
		f.StringVar(&q.rev, "revision", "", "preview revision")
		f.StringVar(&q.reason, "reason", "", "why change this skill")
	}
	if op == "revert" {
		if len(args) == 0 {
			return errors.New(skillsUsage)
		}
		q.undo, args = args[0], args[1:]
	}
	if e := f.Parse(args); e != nil {
		return e
	}
	if f.NArg() != 0 {
		return errors.New(skillsUsage)
	}
	store, err := loadSkills(q.scope)
	if err != nil {
		return err
	}
	if op == "apply" || op == "revert" || op == "diff" && (q.file != "" || q.reset) {
		return store.edit(q)
	}
	if op == "test" {
		return exerciseSkill(store.catalog, name, q.file, q.keep)
	}
	return store.inspect(op, name)
}

func (store skillStore) inspect(op, name string) error {
	if op == "history" {
		if store.scope != "project" && store.scope != "personal" {
			return errors.New("choose project or personal history")
		}
		if _, ok := store.catalog[name]; !ok && len(store.history[name]) == 0 {
			return fmt.Errorf("unknown skill %s", name)
		}
		for _, r := range store.history[name] {
			fmt.Println(r.ID, r.Date, r.Reason)
		}
		if len(store.history[name]) == 0 {
			fmt.Println("no changes")
		}
		return nil
	}
	c := store.catalog
	names := registry.Keys(c)
	if name != "" {
		if _, ok := c[name]; !ok {
			return fmt.Errorf("unknown skill %s", name)
		}
		names = []string{name}
	}
	for _, n := range names {
		s := c[n]
		desc, e := c.validate(n)
		if e != nil {
			return e
		}
		switch op {
		case "list":
			fmt.Printf("%s\t%s\t%s\n", n, s.source, desc)
		case "validate":
			fmt.Println("valid", n, s.source)
		case "show":
			fmt.Print(s.text)
		case "explain":
			fmt.Printf("%s (%s)\n%s\nsha256 %s\n", n, s.source, desc, registry.Hash(s.text))
			if store.scope == "project" || store.scope == "effective" && !strings.HasPrefix(s.source, "personal") {
				fmt.Println("entry", skillPath(n), "workflow .engineering/workflow.md")
			}
			for _, a := range references(actionRef, s.text) {
				fmt.Printf("action %s -> skills/%s/SKILL.md\n", a, actions[a])
			}
			for _, dep := range c.dependencies(s.text) {
				if dep != n {
					fmt.Println("references", dep)
				}
			}
		case "diff":
			printSkillDiff("builtin", builtinSkills()[n], s.source, s.text)
		default:
			return errors.New(skillsUsage)
		}
	}
	return nil
}

// Display just the changed span, keeping the output independent of Git settings.
func printSkillDiff(from, a, to, b string) {
	if a == b {
		fmt.Println("no changes")
		return
	}
	left, right := slices.Collect(strings.Lines(a)), slices.Collect(strings.Lines(b))
	line := 1
	for len(left) > 0 && len(right) > 0 && left[0] == right[0] {
		line++
		left, right = left[1:], right[1:]
	}
	for len(left) > 0 && len(right) > 0 && left[len(left)-1] == right[len(right)-1] {
		left, right = left[:len(left)-1], right[:len(right)-1]
	}
	fmt.Printf("--- %s\n+++ %s\nfrom line %d\n", from, to, line)
	for _, s := range left {
		fmt.Println("-" + strings.TrimSuffix(s, "\n"))
	}
	for _, s := range right {
		fmt.Println("+" + strings.TrimSuffix(s, "\n"))
	}
	if a != "" && b != "" && strings.HasSuffix(a, "\n") != strings.HasSuffix(b, "\n") {
		fmt.Println("candidate ends in newline", strings.HasSuffix(b, "\n"))
	}
}
