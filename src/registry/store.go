package registry

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
)

const Base = ".engineering/standards/"

type Component struct{ Topic, Path, Version, When string }
type Rule struct {
	Component
	ID, Strength, Status, File, Source, Section, Reviewed, Kind string
	Check                                                       string `json:",omitempty"`
}
type Evidence struct{ Source, Section, Version, Reviewed, Digest, GuideHash string }
type Index map[string]Rule
type Inventory map[string]Component
type Lock map[string]Evidence

func Keys[M ~map[string]V, V any](m M) []string { return slices.Sorted(maps.Keys(m)) }
func Hash(s string) string                      { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
func JSON(v any) string {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		panic(err)
	}
	return string(b) + "\n"
}
func Read(name string, v any) error {
	data, err := os.ReadFile(name)
	if err != nil {
		return err
	}
	if err = json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}
func Optional(name string, v any) error {
	err := Read(name, v)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

type Plan map[string]string

func (p Plan) Commit(dry bool) error { return p.Write(dry, os.Stdout) }
func (p Plan) Write(dry bool, out io.Writer) error {
	return p.WriteRemoving(dry, out, nil)
}

// WriteRemoving preflights the full operation before changing ownership.
// Restore both removed and replaced files if a later operation fails.
func (p Plan) WriteRemoving(dry bool, out io.Writer, removed []string) error {
	before := map[string]string{}
	modes := map[string]os.FileMode{}
	var changed []string
	for _, name := range append(slices.Clone(removed), Keys(p)...) {
		if _, ok := modes[name]; ok {
			return fmt.Errorf("duplicate plan path %s", name)
		}
		wanted, write := p[name]
		for part := name; part != "." && part != filepath.Dir(part); part = filepath.Dir(part) {
			st, err := os.Lstat(part)
			if err == nil && st.Mode()&os.ModeSymlink != 0 {
				return fmt.Errorf("refusing symlink %s", part)
			}
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
		}
		data, err := os.ReadFile(name)
		if err == nil {
			if write && string(data) == wanted {
				continue
			}
			before[name] = string(data)
			st, e := os.Stat(name)
			if e != nil {
				return e
			}
			modes[name] = st.Mode().Perm()
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		} else {
			if !write {
				continue
			}
			modes[name] = 0644
		}
		if write {
			fmt.Fprintln(out, "change", name)
		} else {
			fmt.Fprintln(out, "remove", name)
		}
		changed = append(changed, name)
	}
	if dry {
		return nil
	}
	for i, name := range changed {
		var err error
		if data, write := p[name]; write {
			err = replace(name, data, modes[name])
		} else {
			err = os.Remove(name)
		}
		if err != nil {
			for _, prior := range changed[:i] {
				if old, ok := before[prior]; ok {
					err = errors.Join(err, replace(prior, old, modes[prior]))
				} else {
					err = errors.Join(err, os.Remove(prior))
				}
			}
			return err
		}
	}
	return nil
}
func replace(name, data string, mode os.FileMode) error {
	dir := filepath.Dir(name)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".spor-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if err = f.Chmod(mode); err == nil {
		_, err = f.WriteString(data)
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), name)
}
