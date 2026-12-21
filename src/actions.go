package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"specorchestration/src/registry"
	"strings"
)

// Only allow named actions to select embedded files. Project-specific domains
// belong in trigger tags, independent of the action vocabulary.
var actions = map[string]string{
	"implement":          "implementation",
	"bug-fix":            "bug-fixes",
	"brainstorm":         "brainstorming",
	"audit":              "security-audit",
	"explain":            "explanation",
	"test":               "writing-tests",
	"docs":               "documentation",
	"commit":             "commits",
	"review":             "code-review",
	"architecture":       "architecture-review",
	"bootstrap":          "bootstrap",
	"product-discovery":  "product-discovery",
	"discover-standards": "discover-standards",
	"refactor":           "refactoring",
	"dependencies":       "dependencies",
	"ci":                 "ci-setup",
	"release":            "release-preparation",
}

func checklistPath(name string) string { return "checklists/" + name + ".md" }

func pathTags(t tags, path string) {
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
	if strings.HasPrefix(path, ".github/workflows/") {
		t["ci"] = true
	}
	if slices.Contains(strings.Split(path, "/"), "tests") || strings.HasPrefix(filepath.Base(path), "test_") || strings.HasSuffix(path, "_test.go") {
		t["tests"] = true
	}
}

// Include qualified package names, keeping each flag a single term.
var tagName = regexp.MustCompile(`^@?[A-Za-z0-9_][A-Za-z0-9_.~-]*(/[A-Za-z0-9_][A-Za-z0-9_.~-]*)*$`)

func actionTags(action, path string, extra []string) (tags, error) {
	if actions[action] == "" {
		return nil, fmt.Errorf("unknown action %q, choose %s", action, strings.Join(registry.Keys(actions), ", "))
	}
	t := tags{action: true}
	if action != "commit" && action != "docs" {
		pathTags(t, path)
		if strings.HasSuffix(path, ".md") {
			t["docs"] = true
		}
	}
	if action == "test" {
		t["tests"] = true
	}
	for _, tag := range extra {
		if !tagName.MatchString(tag) {
			return nil, fmt.Errorf("invalid --tag %q, supply one trigger term per flag", tag)
		}
		t[tag] = true
	}
	// Preserve contract coverage for the built-in server and client topics.
	if t["server"] || t["retry"] {
		t["api"] = true
	}
	if t["pagination"] {
		t["list"] = true
	}
	return t, nil
}
