package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"specorchestration/src/registry"
	"strings"
	"time"
)

type changeRecord struct {
	Change, Date, Scope, ID, Reason, Verification string
	Before, After                                 registry.Policy
	OldText, NewText                              string
}

func policyPath(scope string) (string, error) {
	if scope == "project" {
		return registry.Base + "overrides.yaml", nil
	}
	if dir := os.Getenv("SPOR_STANDARDS"); scope == "global" && filepath.IsAbs(dir) {
		real, e := filepath.EvalSymlinks(dir)
		if e != nil {
			return "", e
		}
		return filepath.Join(real, "index.yaml"), nil
	}
	return "", fmt.Errorf("choose project or global with absolute SPOR_STANDARDS")
}
func policies(scope string) (registry.Policies, string, error) {
	file, e := policyPath(scope)
	if e != nil {
		return nil, "", e
	}
	p := registry.Policies{}
	if scope == "project" {
		fresh, err := registry.FreshPolicies()
		if err != nil || fresh {
			return p, file, err
		}
		e = registry.Read(file, &p)
	} else {
		e = registry.Optional(file, &p)
	}
	if e != nil {
		return nil, "", e
	}
	if p == nil {
		return nil, "", fmt.Errorf("invalid index")
	}
	return p, file, registry.Validate(p)
}
func selectRules(t tags, emit func(string, string, string, string)) error {
	seen := registry.Policies{}
	for _, scope := range []string{"project", "global"} {
		if scope == "global" && os.Getenv("SPOR_STANDARDS") == "" {
			continue
		}
		p, file, e := policies(scope)
		if e != nil {
			return e
		}
		for _, id := range registry.Keys(p) {
			r := p[id]
			if !t.matches(r.When) {
				continue
			}
			if other, ok := seen[id]; ok {
				if r.Digest == other.Digest && other.Strength == r.Strength {
					continue
				}
				if r.Strength == "require" || other.Strength == "require" {
					return fmt.Errorf("clarify binding conflict on %s", id)
				}
				continue
			}
			seen[id] = r
			path := filepath.Join(filepath.Dir(file), r.File)
			b, e := readGuide(path)
			if e != nil || registry.Hash(string(b)) != r.Digest {
				return fmt.Errorf("invalid rule body %s", id)
			}
			emit(id, scope+" "+r.Strength+" "+r.When, path, string(b))
		}
	}
	return nil
}
func editRule(a []string) error {
	if len(a) < 2 {
		return fmt.Errorf("expected operation and scope")
	}
	op, scope := a[0], a[1]
	p, file, e := policies(scope)
	if e != nil {
		return e
	}
	dir := filepath.Dir(file)
	history := filepath.Join(dir, "history.json")
	var h []changeRecord
	if e := registry.Optional(history, &h); e != nil {
		return e
	}
	revision := registry.Hash(registry.JSON(p) + registry.JSON(h))
	if op == "history" {
		fmt.Print(registry.JSON(h))
		return nil
	}
	if op == "show" {
		for _, id := range registry.Keys(p) {
			r := p[id]
			if len(a) > 2 && a[2] != id && a[2] != r.When {
				continue
			}
			b, e := os.ReadFile(filepath.Join(dir, r.File))
			if e != nil {
				return e
			}
			fmt.Println(id, r.When, r.Strength, string(b))
		}
		return nil
	}
	f := flag.NewFlagSet(op, flag.ContinueOnError)
	id := f.String("id", "", "stable rule ID")
	when := f.String("when", "", "trigger conjunction")
	reason := f.String("reason", "explicit instruction", "rationale")
	check := f.String("check", "", "exists:relative-path")
	confirmed := f.Bool("confirm", false, "confirmed change to enforcement")
	expected := f.String("revision", "", "preview revision")
	var after registry.Policy
	var body string
	if op == "revert" {
		found := false
		if err := f.Parse(a[2:]); err != nil {
			return err
		}
		if f.NArg() != 1 {
			return fmt.Errorf("expected change ID")
		}
		for _, record := range h {
			if record.Change == f.Arg(0) {
				found = true
				*id = record.ID
				if p[*id] != record.After {
					return fmt.Errorf("later edit to %s, review before reverting", *id)
				}
				after, body = record.Before, record.OldText
				*reason = "undo " + record.Change
				break
			}
		}
		if !found {
			return fmt.Errorf("unknown change")
		}
	} else {
		if (op != "apply" && op != "diff") || len(a) < 3 {
			return fmt.Errorf("expected diff or apply and strength")
		}
		if err := f.Parse(a[3:]); err != nil {
			return err
		}
		if a[2] == "retire" {
			if p[*id].File == "" || f.NArg() != 0 {
				return fmt.Errorf("retire requires an existing --id")
			}
		} else {
			if f.NArg() != 1 || strings.TrimSpace(f.Arg(0)) == "" {
				return fmt.Errorf("supply one quoted rule")
			}
			body = f.Arg(0)
			if *id == "" {
				*id = "rule-" + registry.Hash(body)[:10]
			}
			old := p[*id]
			if *when == "" {
				*when = old.When
				if *when == "" {
					*when = "always"
				}
			}
			if *check == "" {
				*check = old.Check
			}
			hash := registry.Hash(body)
			after = registry.Policy{When: *when, Strength: a[2], File: "rules/" + hash + ".md", Digest: hash, Check: *check}
		}
	}
	before := p[*id]
	var oldText string
	if before.File != "" {
		b, err := os.ReadFile(filepath.Join(dir, before.File))
		if err != nil || registry.Hash(string(b)) != before.Digest {
			return fmt.Errorf("source changed for %s", *id)
		}
		oldText = string(b)
	}
	if before == after {
		return nil
	}
	delete(p, *id)
	plan := registry.Plan{}
	if after.File != "" {
		p[*id] = after
		if err := registry.Validate(p); err != nil {
			return err
		}
		if registry.Hash(body) != after.Digest {
			return fmt.Errorf("invalid new body")
		}
		plan[filepath.Join(dir, after.File)] = body
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	record := changeRecord{registry.Hash(now + revision)[:12], now, scope, *id, *reason, "validated trigger, strength and body digest", before, after, oldText, body}
	fmt.Printf("revision %s\n%sExample: resolve a matching task (%s) before implementation.\n", revision, registry.JSON(record), after.When)
	if e := checkOverlap(scope, *id, after); e != nil {
		return e
	}
	if op == "diff" {
		return nil
	}
	if (before.Strength == "require" || before.Check != after.Check) && !*confirmed {
		return fmt.Errorf("confirm enforcement change with --confirm")
	}
	next, _, e := policies(scope)
	if e != nil {
		return e
	}
	var latest []changeRecord
	if e := registry.Optional(history, &latest); e != nil {
		return e
	}
	if registry.Hash(registry.JSON(next)+registry.JSON(latest)) != revision || (*expected != "" && *expected != revision) {
		return fmt.Errorf("stale revision")
	}
	plan[file] = registry.JSON(p)
	plan[history] = registry.JSON(append(h, record))
	return plan.Commit()
}

// A preference may refine another preference, but can never relax a requirement.
func checkOverlap(scope, id string, r registry.Policy) error {
	if r.File == "" || os.Getenv("SPOR_STANDARDS") == "" {
		return nil
	}
	other := "project"
	if scope == "project" {
		other = "global"
	}
	rules, _, e := policies(other)
	if e != nil {
		return e
	}
	existing, ok := rules[id]
	if !ok {
		return nil
	}
	if (existing.Strength == "require" || r.Strength == "require") && existing != r {
		return fmt.Errorf("clarify binding conflict on %s with %s policy before activation", id, other)
	}
	return nil
}
func explainRule(id string) error {
	var idx registry.Index
	var lock registry.Lock
	if e := registry.Optional(registry.Base+"index.yaml", &idx); e != nil {
		return e
	}
	if e := registry.Optional(registry.Base+"sources.lock", &lock); e != nil {
		return e
	}
	discovered, found := idx[id]
	if found {
		fmt.Print(registry.JSON(discovered))
		if discovered.Status == "verified" {
			fmt.Print(registry.JSON(lock[id]))
		}
	}
	for _, scope := range []string{"project", "global"} {
		if scope == "global" && os.Getenv("SPOR_STANDARDS") == "" {
			continue
		}
		rules, file, e := policies(scope)
		if e != nil {
			return e
		}
		r, ok := rules[id]
		if !ok {
			continue
		}
		body, e := os.ReadFile(filepath.Join(filepath.Dir(file), r.File))
		if e != nil {
			return e
		}
		if registry.Hash(string(body)) != r.Digest {
			return fmt.Errorf("changed %s rule %s", scope, id)
		}
		fmt.Printf("%s %s from %s\n%s%s\n", scope, id, file, registry.JSON(r), body)
		found = true
	}
	if !found {
		return fmt.Errorf("unknown rule %s", id)
	}
	return nil
}
