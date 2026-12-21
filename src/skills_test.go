package main

import (
	"os"
	"os/exec"
	"specorchestration/src/registry"
	"strings"
	"testing"
)

func skillProject(t *testing.T) {
	t.Helper()
	t.Setenv("SPOR_SKILLS", "")
	t.Chdir(t.TempDir())
	if err := exec.Command("git", "init", "-q").Run(); err != nil {
		t.Fatal(err)
	}
	if err := integrate("install", false); err != nil {
		t.Fatal(err)
	}
}

func TestInspectSkills(t *testing.T) {
	skillProject(t)
	for _, cmd := range []string{"list", "validate", "show spor-implement", "explain spor-implement", "diff spor-implement", "--help"} {
		if e := run(append([]string{"skills"}, strings.Fields(cmd)...)); e != nil {
			t.Fatal(cmd, e)
		}
	}
	for _, cmd := range []string{"show ../spor-implement", "explain absent", "list extra", "validate --wrong", "show", "show implementation", "show spor-implement extra"} {
		if run(append([]string{"skills"}, strings.Fields(cmd)...)) == nil {
			t.Error(cmd)
		}
	}
	file := ".agents/skills/spor-implement/SKILL.md"
	if err := os.WriteFile(file, []byte("edited"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"skills", "validate"}); err == nil || !strings.Contains(err.Error(), "spor-implement") {
		t.Fatal(err)
	}
	if err := registry.Check(); err == nil {
		t.Error("read-only commands registered standards")
	}
}

func readStore(t *testing.T, scope string) skillStore {
	t.Helper()
	s, err := loadSkills(scope)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func applySkill(t *testing.T, scope, name, text string) string {
	t.Helper()
	if err := os.WriteFile("candidate", []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
	s := readStore(t, scope)
	rev := s.revision(name, text)
	if err := skillsCommand([]string{"diff", name, "--scope", scope, "--file", "candidate"}); err != nil {
		t.Fatal(err)
	}
	if err := skillsCommand([]string{"apply", name, "--scope", scope, "--file", "candidate", "--reason", "exercise", "--revision", rev}); err != nil {
		t.Fatal(err)
	}
	after := readStore(t, scope)
	if after.catalog[name].text != text {
		t.Fatal("wrong content")
	}
	return after.history.last(name).ID
}

func TestSkillEdits(t *testing.T) {
	skillProject(t)
	name := "spor-implement"
	before := readStore(t, "project")
	original := before.catalog[name].text
	candidate := original + "\nInclude a usage example.\n"
	rev := before.revision(name, candidate)
	if err := os.WriteFile("candidate", []byte(candidate+"extra"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := skillsCommand([]string{"apply", name, "--revision", rev, "--file", "candidate", "--reason", "example"}); err == nil {
		t.Fatal("accepted changed candidate")
	}
	if _, err := os.Stat(projectSkills); !os.IsNotExist(err) {
		t.Fatal("stale edit persisted")
	}
	id := applySkill(t, "project", name, candidate)
	for _, op := range []string{"update", "uninstall", "install"} {
		if err := integrate(op, false); err != nil {
			t.Fatal(err)
		}
	}
	if got := readStore(t, "project").catalog[name].text; got != candidate {
		t.Fatal("lost override")
	}
	if err := skillsCommand([]string{"history", name}); err != nil {
		t.Fatal(err)
	}
	if err := skillsCommand([]string{"revert", name, id}); err != nil {
		t.Fatal(err)
	}
	if readStore(t, "project").catalog[name].text != original {
		t.Fatal("failed to restore builtin")
	}
	if skillsCommand([]string{"revert", name, id}) == nil {
		t.Fatal("accepted stale undo")
	}
	if skillsCommand([]string{"apply", name, "--revision", rev, "--file", "candidate", "--reason", "example"}) == nil {
		t.Fatal("accepted stale preview")
	}
	if err := os.WriteFile(projectSkills, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	if integrate("update", false) == nil {
		t.Fatal("accepted tampered history")
	}
}

const migration = "---\nname: spor-migrate\ndescription: Plan a migration.\n---\nUse --action review first.\n"

func TestCustomSkill(t *testing.T) {
	skillProject(t)
	name := "spor-migrate"
	for _, bad := range []string{"", migration[:20], strings.Replace(migration, name, "other", 1), migration + "--action unknown", migration + "$spor-missing"} {
		if err := os.WriteFile("candidate", []byte(bad), 0600); err != nil {
			t.Fatal(err)
		}
		if skillsCommand([]string{"diff", name, "--file", "candidate"}) == nil {
			t.Fatalf("accepted %q", bad)
		}
	}
	id := applySkill(t, "project", name, migration)
	if err := integrate("update", false); err != nil {
		t.Fatal(err)
	}
	id2 := applySkill(t, "project", "spor-explain", builtinSkills()["spor-explain"]+"\nUse $spor-migrate.\n")
	if skillsCommand([]string{"revert", name, id}) == nil {
		t.Fatal("orphaned dependent")
	}
	if err := skillsCommand([]string{"revert", "spor-explain", id2}); err != nil {
		t.Fatal(err)
	}
	if err := skillsCommand([]string{"revert", name, id}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(skillPath(name)); !os.IsNotExist(err) {
		t.Fatal("left custom file")
	}
	if err := os.WriteFile(skillPath(name), []byte("unowned"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("candidate", []byte(migration), 0600); err != nil {
		t.Fatal(err)
	}
	if skillsCommand([]string{"diff", name, "--file", "candidate"}) == nil {
		t.Fatal("claimed unowned file")
	}
}

func TestPersonalSkill(t *testing.T) {
	skillProject(t)
	name := "spor-fix"
	t.Setenv("SPOR_SKILLS", "relative")
	if _, err := loadSkills("personal"); err == nil {
		t.Fatal("accepted relative directory")
	}
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("SPOR_SKILLS", cwd)
	if _, err := loadSkills("personal"); err == nil {
		t.Fatal("accepted project directory")
	}
	t.Setenv("SPOR_SKILLS", t.TempDir())
	base := builtinSkills()[name]
	personal := base + "\nPersonal example.\n"
	applySkill(t, "personal", name, personal)
	if err := integrate("update", false); err != nil {
		t.Fatal(err)
	}
	if readStore(t, "effective").catalog[name].text != personal || readStore(t, "project").catalog[name].text != base {
		t.Fatal("personal scope leaked or was ignored")
	}
	team := base + "\nShared example.\n"
	applySkill(t, "project", name, team)
	if readStore(t, "effective").catalog[name].text != team {
		t.Fatal("project must win")
	}
	s := readStore(t, "project")
	if err := skillsCommand([]string{"apply", name, "--reset", "--revision", s.revision(name, ""), "--reason", "reset"}); err != nil {
		t.Fatal(err)
	}
	if readStore(t, "effective").catalog[name].text != personal {
		t.Fatal("did not release override")
	}
}

func TestSkillSymlink(t *testing.T) {
	skillProject(t)
	if err := os.Symlink("managed.json", projectSkills); err != nil {
		t.Fatal(err)
	}
	if integrate("update", false) == nil || skillsCommand([]string{"validate"}) == nil {
		t.Fatal("accepted symlink")
	}
}

func TestSkillTestbed(t *testing.T) {
	skillProject(t)
	t.Setenv("SPOR_LIBRARY", "absent")
	t.Setenv("SPOR_STANDARDS", "absent")
	if err := os.WriteFile("candidate", []byte(migration), 0600); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"skills", "test", "spor-migrate", "--file", "candidate"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(skillPath("spor-migrate")); !os.IsNotExist(err) {
		t.Fatal("candidate leaked")
	}
	if _, err := os.Stat("go.mod"); !os.IsNotExist(err) {
		t.Fatal("fixture leaked")
	}
	if os.Getenv("SPOR_LIBRARY") != "absent" {
		t.Fatal("environment changed")
	}
	if err := run([]string{"skills", "test", "spor-implement"}); err != nil {
		t.Fatal(err)
	}
}

func TestSkillWorkflowConflict(t *testing.T) {
	skillProject(t)
	if err := os.WriteFile(".engineering/workflow.md", []byte("edited"), 0644); err != nil {
		t.Fatal(err)
	}
	if skillsCommand([]string{"validate"}) == nil {
		t.Fatal("accepted changed shared workflow")
	}
}

func TestSkillFixtureClosure(t *testing.T) {
	c := bundledCatalog()
	c["spor-migrate"] = skill{migration + "Use $spor-explain.\n", "project"}
	c["spor-explain"] = skill{c["spor-explain"].text + "Use $spor-migrate.\n", "project"}
	c["spor-fix"] = skill{c["spor-fix"].text + "Private instruction.\n", "personal"}
	h, err := c.fixtureHistory("spor-migrate")
	if err != nil || len(h) != 2 || h.last("spor-fix").Text != "" {
		t.Fatalf("fixture closure: %v %v", registry.Keys(h), err)
	}
}

func TestWrappedSkillAction(t *testing.T) {
	text := "Run `spor context --action\nexplain --path PATH` and `--action=docs`."
	if got := strings.Join(references(actionRef, text), ","); got != "docs,explain" {
		t.Fatal(got)
	}
}

func TestUnownedSkillHistory(t *testing.T) {
	skillProject(t)
	if err := os.WriteFile(projectSkills, []byte("{}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if integrate("update", false) == nil {
		t.Fatal("accepted unowned history file")
	}
}

func TestCustomSkillReferences(t *testing.T) {
	for _, name := range []string{"trace-orders", "trace"} {
		t.Run(name, func(t *testing.T) {
			skillProject(t)
			id := applySkill(t, "project", name, strings.Replace(migration, "spor-migrate", name, 1))
			caller := "spor-guide"
			body := strings.Replace(migration, "spor-migrate", caller, 1) + "Run $" + name + ". Shell example: echo $HOME ${name} $1.\n"
			applySkill(t, "project", caller, body)
			h, e := readStore(t, "project").catalog.fixtureHistory(caller)
			if e != nil || h.last(name).Text == "" {
				t.Error("fixture omitted dependency", e)
			}
			if e := skillsCommand([]string{"revert", name, id}); e == nil {
				t.Error("orphaned dependent")
			}
		})
	}
}

func TestFixtureMatchesGoProfile(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("SPOR_LIBRARY", "")
	t.Setenv("SPOR_STANDARDS", "")
	if err := installFixture(nil); err != nil {
		t.Fatal(err)
	}
	got := runContext(t, "--action", "audit", "--tag", "cli", "--path", "main.go")
	if !strings.Contains(got, "[cli]") {
		t.Fatal(got)
	}
}

func TestMalformedActionReferences(t *testing.T) {
	for _, a := range []string{"Foo", "docs.unlisted", "fix/bug"} {
		c := catalog{"spor-migrate": {text: migration + "Run --action " + a + " now."}}
		if _, e := c.validate("spor-migrate"); e == nil {
			t.Errorf("accepted %q", a)
		}
	}
}
