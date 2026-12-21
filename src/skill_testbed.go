package main

import (
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"specorchestration/src/registry"
	"strings"
)

// Copy only the selected entry and its referenced workflows. Never import
// project scripts, Git configuration, history or personal libraries.
func (c catalog) fixtureHistory(name string) (skillHistory, error) {
	h := skillHistory{}
	seen := map[string]bool{}
	built := builtinSkills()
	var visit func(string) error
	visit = func(n string) error {
		if seen[n] {
			return nil
		}
		seen[n] = true
		if _, e := c.validate(n); e != nil {
			return e
		}
		text := c[n].text
		if text != built[n] {
			r := skillChange{Text: text, Reason: "test fixture", Base: registry.Hash(built[n])}
			r.ID = r.id(n, "")
			h[n] = []skillChange{r}
		}
		for _, ref := range c.dependencies(text) {
			if e := visit(ref); e != nil {
				return e
			}
		}
		return nil
	}
	return h, visit(name)
}

func exerciseSkill(c catalog, name, file string, keep bool) error {
	if file != "" {
		data, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		c[name] = skill{string(data), "candidate"}
	}
	h, err := c.fixtureHistory(name)
	if err != nil {
		return err
	}
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "spor-skill-*")
	if err != nil {
		return err
	}
	saved := false
	defer func() {
		if !saved {
			os.RemoveAll(dir)
		}
	}()
	if err = os.Chdir(dir); err != nil {
		return err
	}
	defer os.Chdir(cwd)
	for _, key := range []string{
		"SPOR_STANDARDS", "SPOR_LIBRARY", "SPOR_SKILLS",
		"GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_COMMON_DIR",
		"GIT_CONFIG_COUNT", "GIT_CONFIG_PARAMETERS", "GIT_OBJECT_DIRECTORY", "GIT_ALTERNATE_OBJECT_DIRECTORIES",
	} {
		if v, ok := os.LookupEnv(key); ok {
			defer os.Setenv(key, v)
			os.Unsetenv(key)
		}
	}
	for _, key := range []string{"GIT_CONFIG_GLOBAL", "GIT_CONFIG_SYSTEM"} {
		if v, ok := os.LookupEnv(key); ok {
			defer os.Setenv(key, v)
		} else {
			defer os.Unsetenv(key)
		}
		os.Setenv(key, os.DevNull)
	}
	if err = installFixture(h); err != nil {
		return err
	}
	installed, err := loadSkills("project")
	if err != nil {
		return err
	}
	if installed.catalog[name].text != c[name].text {
		return fmt.Errorf("fixture mismatch for %s", name)
	}
	if err = checkSkillActions(c[name].text); err != nil {
		return err
	}
	fmt.Println("passed installation and offline checks for", name)
	if keep {
		saved = true
		fmt.Println("fixture", dir)
	} else {
		fmt.Println("Use --keep to retain the fixture.")
	}
	fmt.Println("Agent exercise pending.")
	_, rest, ok := strings.Cut(asset("skills/scenarios.md"), "## "+name+"\n")
	if ok {
		exercise, _, _ := strings.Cut(rest, "\n## ")
		fmt.Println(strings.TrimSpace(exercise))
	} else {
		fmt.Println("Try a matching request and a nearby exclusion. Check outputs, side effects and permissions.")
	}
	return nil
}

func installFixture(h skillHistory) error {
	if err := exec.Command("git", "init", "-q", "--template=", "-b", "main").Run(); err != nil {
		return err
	}
	plan := goFiles()
	decisions, err := profileDecisions(true, nil)
	if err != nil {
		return err
	}
	maps.Copy(plan, decisions)
	if len(h) > 0 {
		plan[projectSkills] = registry.JSON(h)
	}
	if err := plan.Write(false, io.Discard); err != nil {
		return err
	}
	if err := registry.DiscoverForTask(); err != nil {
		return err
	}
	return integrateWithOutput("install", false, io.Discard)
}

func checkSkillActions(text string) error {
	refs := references(actionRef, text)
	for _, a := range refs {
		guidance, e := resolveContext([]string{"--action", a, "--path", "internal/greeting/greeting.go"})
		if e != nil {
			return e
		}
		if !strings.Contains(guidance, "["+actions[a]+" checklist]") {
			return fmt.Errorf("missing checklist for %s", a)
		}
		fmt.Println("resolved", a)
	}
	fmt.Printf("resolved %d distinct literal actions\n", len(refs))
	return registry.Check()
}
