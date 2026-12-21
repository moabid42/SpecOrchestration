package registry

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

var extensions = map[string]string{".sh": "shell", ".py": "python", ".ts": "typescript", ".tsx": "typescript", ".go": "go", ".rs": "rust", ".rb": "ruby", ".java": "java", ".zig": "zig", ".ex": "elixir", ".swift": "swift", ".kt": "kotlin", ".js": "javascript", ".lua": "lua"}

func Language(path string) string { return extensions[filepath.Ext(path)] }
func Skip(name string) bool {
	switch name {
	case "vendor", "node_modules", "dist", "build", "target", "generated", "__pycache__", "venv", "testdata":
		return true
	}
	return strings.HasPrefix(name, ".")
}
func ID(topic, dir string) string {
	id := topic
	if !regexp.MustCompile(`^[a-zA-Z0-9._-]+$`).MatchString(topic) {
		id = "topic-" + Hash(topic)[:12]
	}
	if dir != "." {
		id += "-" + Hash(dir)[:10]
	}
	return id
}
func (inv Inventory) add(topic, dir, v, when string) {
	inv[ID(topic, dir)] = Component{topic, dir, v, when}
}

// Built-in topics have their own triggers and evidence. A package named
// "go" or "contract" cannot own that slot, even before a manifest appears.
func (inv Inventory) dependency(ecosystem, name, dir, version, when string) {
	switch name {
	case "go", "go-test", "cli", "docs", "commits", "contract", "api", "list", "pagination", "retry", "github-actions", "shell", "python", "node":
		name = ecosystem + ":" + name
		when = strings.ReplaceAll(name, ":", "-")
	}
	inv.add(name, dir, version, when)
}

// Read only require directives. Indentation also occurs in exclude,
// replace and retract blocks, and comments are common on indirect pins.
func (inv Inventory) goRequirements(dir, data string) error {
	block := ""
	for line := range strings.Lines(data) {
		line, _, _ = strings.Cut(line, "//")
		line = strings.TrimSpace(line)
		if line == ")" {
			block = ""
			continue
		}
		if strings.HasSuffix(line, "(") {
			block = strings.TrimSpace(strings.TrimSuffix(line, "("))
			continue
		}
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		if block == "" && fields[0] == "require" {
			fields = fields[1:]
		} else if block != "require" {
			continue
		}
		if len(fields) != 2 {
			return fmt.Errorf("invalid Go requirement in %s", dir)
		}
		for i, field := range fields {
			if strings.HasPrefix(field, "\"") {
				value, err := strconv.Unquote(field)
				if err != nil {
					return err
				}
				fields[i] = value
			}
		}
		inv.dependency("gomod", fields[0], dir, fields[1], "go."+fields[0])
	}
	return nil
}

func Scan() (Inventory, error) { return ScanWith() }

// NewInventory seeds the same built-in topics for bootstrap and disk scans.
func NewInventory(planned ...Component) Inventory {
	inv := Inventory{}
	for _, c := range planned {
		inv.add(c.Topic, c.Path, c.Version, c.When)
	}
	inv.add("commits", ".", "1.0.0", "commit")
	inv.add("docs", ".", "local", "docs")
	return inv
}

// ScanWith accounts for planned components before assigning source files
// to their nearest module and checking project decisions.
func ScanWith(planned ...Component) (Inventory, error) {
	inv := NewInventory(planned...)
	for _, pattern := range []string{".github/workflows/*.yml", ".github/workflows/*.yaml"} {
		if files, _ := filepath.Glob(pattern); len(files) > 0 {
			inv.add("github-actions", ".", "workflow", "ci")
		}
	}
	sources := Inventory{}
	pins := map[string]string{}
	contracts := map[string]string{}
	err := filepath.WalkDir(".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() {
			if p != "." && Skip(name) {
				return fs.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() || strings.HasSuffix(name, ".generated.go") || strings.HasSuffix(name, ".gen.go") {
			return nil
		}
		dir := filepath.Dir(p)
		if Language(p) == "shell" {
			inv.add("shell", ".", "POSIX.1-2024", "shell")
			return nil
		}
		if lang := Language(p); lang != "" {
			sources.add(lang, dir, "unspecified", lang)
			if strings.HasSuffix(name, "_test.go") {
				sources.add("go-test", dir, "", "go.tests")
			}
		}
		switch name {
		case "go.mod", ".go-version", "package.json", "pyproject.toml", "requirements.txt", "pytest.ini", ".python-version", "tsconfig.json", "openapi.yaml", "openapi.json", "Cargo.toml":
		default:
			return nil
		}
		b, e := os.ReadFile(p)
		if e != nil {
			return e
		}
		s := string(b)
		switch name {
		case ".go-version":
			pins[dir] = strings.TrimSpace(s)
		case "go.mod":
			v := regexp.MustCompile(`(?m)^go\s+(\S+)`).FindStringSubmatch(s)
			if v == nil {
				return fmt.Errorf("missing go version in %s", p)
			}
			inv.add("go", dir, v[1], "go")
			if err := inv.goRequirements(dir, s); err != nil {
				return err
			}
		case "package.json":
			var pkg struct {
				Dependencies, DevDependencies map[string]string
				Engines                       map[string]string
			}
			if e := Read(p, &pkg); e != nil {
				return e
			}
			for _, deps := range []map[string]string{pkg.Dependencies, pkg.DevDependencies} {
				for dep, v := range deps {
					inv.dependency("npm", dep, dir, v, dep)
				}
			}
			if v := pkg.Engines["node"]; v != "" {
				inv.add("node", dir, v, "node")
			}
		case "tsconfig.json":
			if _, ok := inv[ID("typescript", dir)]; !ok {
				inv.add("typescript", dir, "unspecified", "typescript")
			}
		case "Cargo.toml":
			inv.add("rust", dir, "unspecified", "rust")
		case "pytest.ini":
			if _, ok := inv[ID("pytest", dir)]; !ok {
				inv.add("pytest", dir, "unspecified", "python.tests")
			}
		case ".python-version":
			inv.add("python", dir, strings.TrimSpace(s), "python")
		case "pyproject.toml", "requirements.txt":
			if _, ok := inv[ID("python", dir)]; !ok {
				inv.add("python", dir, "unspecified", "python")
			}
			for _, m := range regexp.MustCompile(`(?m)(?:^|["'])([a-zA-Z][\w.-]*)\s*(?:==|~=|>=|= *["']\^?)([0-9][\w.-]*)`).FindAllStringSubmatch(s, -1) {
				dep := strings.ToLower(m[1])
				if dep == "version" || dep == "requires-python" {
					continue
				}
				when := "python." + dep
				if dep == "pytest" {
					when = "python.tests"
				}
				inv.dependency("pypi", dep, dir, m[2], when)
			}
		case "openapi.json", "openapi.yaml":
			// WalkDir visits JSON before YAML. Keep the existing single-file
			// digest and cover both declarations when both are present.
			digest := Hash(s)
			if name == "openapi.json" {
				contracts[dir] = digest
			} else if first, ok := contracts[dir]; ok {
				digest = Hash(first + "\n" + digest)
			}
			inv.add("contract", dir, digest, "api")
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	for dir, v := range pins {
		if mod, ok := inv[ID("go", dir)]; ok && mod.Version != v {
			return nil, fmt.Errorf("incompatible Go pins in %s", dir)
		}
		inv.add("go", dir, v, "go")
	}
	for _, key := range Keys(sources) {
		c := sources[key]
		lang := strings.Split(c.When, ".")[0]
		root := c.Path
		for dir := c.Path; ; dir = filepath.Dir(dir) {
			if base, ok := inv[ID(lang, dir)]; ok {
				root = dir
				c.Version = base.Version
				break
			}
			if dir == "." {
				break
			}
		}
		if _, ok := inv[ID(c.Topic, root)]; !ok {
			inv.add(c.Topic, root, c.Version, c.When)
		}
	}
	var choices []Component
	if err := Optional(".engineering/decisions.json", &choices); err != nil {
		return nil, err
	}
	var topics []Component
	if err := Optional(Base+"topics.json", &topics); err != nil {
		return nil, err
	}
	if err := inv.ApplyDecisions(append(choices, topics...)); err != nil {
		return nil, err
	}
	return inv, nil
}

// ApplyDecisions validates each decision against the observed stack and earlier choices.
func (inv Inventory) ApplyDecisions(choices []Component) error {
	for _, c := range choices {
		if !filepath.IsLocal(c.Path) || filepath.Clean(c.Path) != c.Path || c.Topic == "" || c.When == "" || c.Version == "" {
			return fmt.Errorf("invalid decision: %v", c)
		}
		if prior, ok := inv[ID(c.Topic, c.Path)]; ok && prior.Version != "unspecified" && prior.Version != c.Version {
			return fmt.Errorf("binding version conflict for %s", c.Topic)
		}
		inv.add(c.Topic, c.Path, c.Version, c.When)
	}
	return nil
}
