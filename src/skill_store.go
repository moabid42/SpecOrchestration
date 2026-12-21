package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"specorchestration/src/registry"
	"strings"
	"time"
)

const outdatedSkill = "installed (update available)"
const projectSkills = ".engineering/skills.json"

// Empty Text releases the override, allowing future upgrades to flow through.
type skillChange struct {
	ID, Date, Reason, Base, Text string
}
type skillHistory map[string][]skillChange

func (h skillHistory) last(name string) skillChange {
	if changes := h[name]; len(changes) > 0 {
		return changes[len(changes)-1]
	}
	return skillChange{}
}

func (r skillChange) id(name, prev string) string {
	r.ID = ""
	return registry.Hash(name + "\n" + prev + "\n" + registry.JSON(r))[:16]
}

func personalFile() (string, error) {
	dir := os.Getenv("SPOR_SKILLS")
	if !filepath.IsAbs(dir) {
		return "", errors.New("set SPOR_SKILLS to an existing absolute private directory outside the project")
	}
	real, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return "", err
	}
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	cwd, err = filepath.EvalSymlinks(cwd)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(cwd, real)
	if err != nil || filepath.IsLocal(rel) {
		return "", errors.New("SPOR_SKILLS must be outside the project")
	}
	return filepath.Join(real, "skills.json"), nil
}

func checkSkillPath(file string) error {
	for p := file; p != "." && p != filepath.Dir(p); p = filepath.Dir(p) {
		st, err := os.Lstat(p)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if st.Mode()&os.ModeSymlink != 0 || p == file && !st.Mode().IsRegular() {
			return fmt.Errorf("unsafe skill path %s", p)
		}
	}
	return nil
}

func readHistory(file string) (skillHistory, error) {
	if err := checkSkillPath(file); err != nil {
		return nil, err
	}
	h := skillHistory{}
	if err := registry.Read(file, &h); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return h, nil
		}
		return nil, err
	}
	if len(h) == 0 {
		return nil, errors.New("invalid skill history")
	}
	for name, changes := range h {
		if !validSkillName(name) || len(changes) == 0 {
			return nil, fmt.Errorf("invalid history for %s", name)
		}
		prev := ""
		for _, r := range changes {
			if r.ID != r.id(name, prev) {
				return nil, fmt.Errorf("changed skill history for %s", name)
			}
			prev = r.ID
		}
	}
	return h, nil
}

func (h skillHistory) overlay(c catalog, scope string) {
	for name := range h {
		r := h.last(name)
		if r.Text == "" {
			continue
		}
		source := scope
		if r.Base != registry.Hash(c[name].text) {
			source += " (builtin changed)"
		}
		c[name] = skill{r.Text, source}
	}
}

func projectCatalog(owner ownership) (catalog, skillHistory, error) {
	h, err := readHistory(projectSkills)
	if err != nil {
		return nil, nil, err
	}
	if owner.Version != "" && (len(h) > 0 || owner.Hashes[projectSkills] != "") {
		if registry.Hash(registry.JSON(h)) != owner.Hashes[projectSkills] {
			return nil, nil, errors.New("project skill history conflict")
		}
	}
	c := bundledCatalog()
	h.overlay(c, "project")
	for name := range c {
		if _, e := c.validate(name); e != nil {
			return nil, nil, e
		}
	}
	return c, h, nil
}

type skillStore struct {
	scope, file string
	owner       ownership
	history     skillHistory
	catalog     catalog
}

func (s skillStore) managedText(file string) (string, error) {
	if e := checkSkillPath(file); e != nil {
		return "", e
	}
	b, e := os.ReadFile(file)
	if e != nil {
		return "", e
	}
	if registry.Hash(string(b)) != s.owner.Hashes[file] {
		return "", fmt.Errorf("managed file conflict in %s", file)
	}
	return string(b), nil
}

func loadSkills(scope string) (skillStore, error) {
	s := skillStore{scope: scope, file: projectSkills, catalog: bundledCatalog()}
	if scope == "builtin" {
		return s, nil
	}
	if scope != "project" && scope != "personal" && scope != "effective" {
		return s, errors.New("invalid scope")
	}
	if err := rootCheck(); err != nil {
		return s, err
	}
	if scope == "personal" || scope == "effective" && os.Getenv("SPOR_SKILLS") != "" {
		file, e := personalFile()
		if e != nil {
			return s, e
		}
		h, e := readHistory(file)
		if e != nil {
			return s, e
		}
		h.overlay(s.catalog, "personal")
		if scope == "personal" {
			s.file, s.history = file, h
			return s, nil
		}
	}
	if e := checkSkillPath(manifest); e != nil {
		return s, e
	}
	if e := registry.Read(manifest, &s.owner); e != nil {
		return s, e
	}
	if s.owner.Version == "" || s.owner.Hashes == nil {
		return s, errors.New("no project installation")
	}
	c, h, e := projectCatalog(s.owner)
	if e != nil {
		return s, e
	}
	s.history = h
	if _, e := s.managedText(".engineering/workflow.md"); e != nil {
		return s, e
	}
	for name, want := range c {
		file := skillPath(name)
		text, e := s.managedText(file)
		if e != nil {
			return s, e
		}
		if text != want.text {
			if h.last(name).Text != "" {
				return s, fmt.Errorf("override conflict in %s", file)
			}
			want = skill{text, outdatedSkill}
		}
		if h.last(name).Text != "" || s.catalog[name].source == "builtin" {
			s.catalog[name] = want
		}
	}
	return s, nil
}

func (s skillStore) revision(name, text string) string {
	return registry.Hash(s.scope + "\n" + name + "\n" + registry.JSON(s.history) + registry.JSON(s.owner) + registry.Hash(builtinSkills()[name]) + text)
}

func (s skillStore) edit(q skillRequest) error {
	name := q.name
	if s.scope != "personal" && s.scope != "project" {
		return errors.New("choose project or personal scope to edit")
	}
	old := s.catalog[name]
	if old.source == outdatedSkill {
		return errors.New("run spor update . before editing this skill")
	}
	base := builtinSkills()[name]
	r := skillChange{Base: registry.Hash(base), Reason: q.reason}
	if q.op == "revert" {
		changes := s.history[name]
		if len(changes) == 0 || s.history.last(name).ID != q.undo {
			return fmt.Errorf("only the latest change to %s can be reverted", name)
		}
		if len(changes) > 1 {
			prev := changes[len(changes)-2]
			r.Text, r.Base = prev.Text, prev.Base
		}
		r.Reason = "undo " + q.undo
	} else if q.reset {
		if q.file != "" || s.history.last(name).Text == "" {
			return errors.New("--reset requires an existing override and no --file")
		}
	} else {
		if q.file == "" {
			return errors.New("supply --file or --reset")
		}
		b, e := os.ReadFile(q.file)
		if e != nil {
			return e
		}
		if len(b) == 0 {
			return errors.New("empty skill")
		}
		r.Text = string(b)
		if r.Text == base {
			r.Text = ""
		}
	}
	next := r.Text
	if next == "" {
		next = base
	}
	last := s.history.last(name)
	if old.text == next && (last.Base == r.Base || last.Text == "") {
		return errors.New("no changes")
	}
	path := skillPath(name)
	if old.text == "" && s.scope == "project" {
		if err := checkSkillPath(path); err != nil {
			return err
		}
		if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("unowned skill %s", path)
		}
	}
	if next == "" {
		// Resolve before deletion so even a single-word dependency stays visible.
		for other, entry := range s.catalog {
			if other != name && slices.Contains(s.catalog.dependencies(entry.text), name) {
				return fmt.Errorf("%s still references %s", other, name)
			}
		}
		delete(s.catalog, name)
	} else {
		s.catalog[name] = skill{next, s.scope}
	}
	for n := range s.catalog {
		if _, err := s.catalog.validate(n); err != nil {
			return err
		}
	}
	rev := s.revision(name, r.Text)
	if q.op == "diff" {
		printSkillDiff(s.scope, old.text, "candidate", next)
		fmt.Println("revision", rev)
		return nil
	}
	if q.op == "apply" && q.rev != rev {
		return errors.New("missing or stale --revision, run spor skills diff again")
	}
	if strings.TrimSpace(r.Reason) == "" || strings.ContainsAny(r.Reason, "\r\n") {
		return errors.New("supply a one-line --reason")
	}
	// Recheck ownership after reading and validating the draft.
	fresh, err := loadSkills(s.scope)
	if err != nil {
		return err
	}
	if fresh.revision(name, r.Text) != rev {
		return errors.New("skill state changed during edit")
	}
	return fresh.save(name, r, next)
}

func (s skillStore) save(name string, r skillChange, next string) error {
	path := skillPath(name)
	r.Date = time.Now().UTC().Format(time.RFC3339Nano)
	r.ID = r.id(name, s.history.last(name).ID)
	s.history[name] = append(s.history[name], r)
	plan := registry.Plan{s.file: registry.JSON(s.history)}
	if s.scope == "project" {
		s.owner.Hashes[projectSkills] = registry.Hash(plan[s.file])
		if next == "" {
			delete(s.owner.Hashes, path)
		} else {
			s.owner.Hashes[path] = registry.Hash(next)
			plan[path] = next
		}
		plan[manifest] = registry.JSON(s.owner)
	}
	var removed []string
	if s.scope == "project" && next == "" {
		removed = []string{path}
	}
	if err := plan.WriteRemoving(false, os.Stdout, removed); err != nil {
		return err
	}
	fmt.Println("change ID", r.ID)
	return nil
}
