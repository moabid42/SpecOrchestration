package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	assets "specorchestration"
	"specorchestration/src/registry"
	"strings"
)

const manifest = ".engineering/managed.json"
const start = "<!-- spor:begin -->\n"
const end = "<!-- spor:end -->\n"

type ownership struct {
	Version, Instructions, Prefix string
	Created                       bool
	Hashes                        map[string]string
}

func asset(name string) string {
	b, e := assets.Assets.ReadFile(name)
	if e != nil {
		panic(e)
	}
	return string(b)
}
func rootCheck() error {
	prefix, err := exec.Command("git", "rev-parse", "--show-prefix").Output()
	if err != nil || len(strings.TrimSpace(string(prefix))) > 0 {
		return errors.New("run at a Git project root")
	}
	return nil
}
func integrate(op string, dry bool) error {
	return integrateWithOutput(op, dry, os.Stdout)
}
func integrateWithOutput(op string, dry bool, out io.Writer) error {
	if err := rootCheck(); err != nil {
		return err
	}
	var old ownership
	if err := registry.Optional(manifest, &old); err != nil {
		return err
	}
	remove := op == "uninstall"
	if old.Version == "" && op != "install" {
		return fmt.Errorf("no project installation")
	}
	next := ownership{Version: version, Hashes: map[string]string{}, Instructions: "AGENTS.md"}
	if _, e := os.Stat("AGENTS.override.md"); e == nil {
		next.Instructions = "AGENTS.override.md"
	}
	if old.Version != "" {
		if !remove && next.Instructions != old.Instructions {
			return fmt.Errorf("instruction precedence changed")
		}
		if old.Instructions != "AGENTS.md" && old.Instructions != "AGENTS.override.md" {
			return errors.New("invalid instructions path")
		}
		next.Instructions = old.Instructions
		next.Prefix = old.Prefix
		next.Created = old.Created
	}
	plan := registry.Plan{}
	var deleted, hooks []string
	files := map[string]string{
		next.Instructions:              start + asset("adapters/codex/policy.md") + end,
		".engineering/workflow.md":     asset("templates/repo/workflow.md"),
		".engineering/commit-check.sh": asset("templates/hooks/commit-check.sh"),
	}
	skills, history, err := projectCatalog(old)
	if err != nil {
		return err
	}
	if len(history) > 0 {
		next.Hashes[projectSkills] = registry.Hash(registry.JSON(history))
	}
	for name, entry := range skills {
		file := skillPath(name)
		if remove && old.Hashes[file] == "" {
			continue
		}
		files[file] = entry.text
	}
	if _, err := exec.Command("git", "config", "--get", "core.hooksPath").Output(); err == nil {
		return errors.New("custom core.hooksPath detected, preserve it and reconcile hooks first")
	}
	if st, e := os.Lstat(".git"); e != nil || !st.IsDir() {
		return errors.New("shared worktree hooks require manual integration")
	}
	for _, hook := range []string{"commit-msg", "pre-commit"} {
		name := ".git/hooks/" + hook
		hooks = append(hooks, name)
		files[name] = asset("templates/hooks/" + hook)
	}
	for _, name := range registry.Keys(files) {
		data, err := os.ReadFile(name)
		missing := errors.Is(err, os.ErrNotExist)
		if err != nil && !missing {
			return err
		}
		for p := name; p != "."; p = filepath.Dir(p) {
			if st, e := os.Lstat(p); e == nil && st.Mode()&os.ModeSymlink != 0 {
				return fmt.Errorf("symlink %s", p)
			}
		}
		source := string(data)
		wanted := files[name]
		next.Hashes[name] = registry.Hash(wanted)
		known := old.Hashes[name]
		if name == next.Instructions {
			if known == "" {
				if strings.Contains(source, "<!-- spor:") {
					return fmt.Errorf("unowned block %s", name)
				}
				next.Created = missing
				if source != "" && !strings.HasSuffix(source, "\n") {
					next.Prefix = "\n"
				}
				plan[name] = source + next.Prefix + wanted
				continue
			}
			prefix, rest, found := strings.Cut(source, next.Prefix+start)
			block, suffix, closed := strings.Cut(rest, end)
			if !found || !closed || registry.Hash(start+block+end) != known || strings.Contains(suffix, start) {
				return fmt.Errorf("managed block conflict in %s", name)
			}
			if remove {
				if next.Created && prefix+suffix == "" {
					deleted = append(deleted, name)
				} else {
					plan[name] = prefix + suffix
				}
			} else {
				plan[name] = prefix + next.Prefix + wanted + suffix
			}
			continue
		}
		if !missing && (known == "" || registry.Hash(source) != known) {
			return fmt.Errorf("managed file conflict in %s", name)
		}
		if remove {
			if !missing {
				deleted = append(deleted, name)
			}
		} else {
			plan[name] = wanted
		}
	}
	if remove {
		deleted = append(deleted, manifest)
	} else {
		plan[manifest] = registry.JSON(next)
	}
	for _, name := range deleted {
		fmt.Fprintln(out, "remove", name)
	}
	if err := plan.Write(dry, out); err != nil || dry {
		return err
	}
	for _, name := range deleted {
		if err := os.Remove(name); err != nil {
			return err
		}
	}
	if !remove {
		for _, hook := range hooks {
			if err := os.Chmod(hook, 0755); err != nil {
				return err
			}
		}
	}
	return nil
}
func projectCommand(op string, a []string) error {
	if op == "update" && len(a) > 0 && !strings.HasPrefix(a[0], "-") {
		if err := os.Chdir(a[0]); err != nil {
			return err
		}
		a = a[1:]
	}
	flags := flag.NewFlagSet(op, flag.ContinueOnError)
	scope := flags.String("scope", "project", "project only")
	dry := flags.Bool("dry-run", false, "preview")
	if e := flags.Parse(a); e != nil {
		return e
	}
	if *scope != "project" || flags.NArg() != 0 {
		return errors.New("expected project scope")
	}
	return integrate(op, *dry)
}
