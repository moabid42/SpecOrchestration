package registry

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type Policy struct{ When, Strength, File, Digest, Check, Conflict string }
type Policies map[string]Policy

func Validate(p Policies) error {
	if p == nil {
		return fmt.Errorf("invalid policy index")
	}
	for id, r := range p {
		if !regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`).MatchString(id) || !regexp.MustCompile(`^[a-z0-9_-]+(\.[a-z0-9_-]+)*$`).MatchString(r.When) || !filepath.IsLocal(r.File) || len(r.Digest) != 64 || (r.Strength != "prefer" && r.Strength != "require") {
			return fmt.Errorf("invalid rule %s", id)
		}
		if r.Conflict != "" {
			return fmt.Errorf("clarify conflict for %s: %s", id, r.Conflict)
		}
		if r.Check != "" && (!strings.HasPrefix(r.Check, "exists:") || !filepath.IsLocal(strings.TrimPrefix(r.Check, "exists:"))) {
			return fmt.Errorf("invalid check for %s", id)
		}
	}
	return nil
}
func CheckPolicies() error {
	var policies Policies
	if err := Read(Base+"overrides.yaml", &policies); err != nil {
		return err
	}
	if err := Validate(policies); err != nil {
		return err
	}
	for id, r := range policies {
		b, e := os.ReadFile(Base + r.File)
		if e != nil || Hash(string(b)) != r.Digest {
			return fmt.Errorf("invalid override body %s", id)
		}
		if r.Strength == "require" && r.Check != "" {
			if _, err := os.Stat(strings.TrimPrefix(r.Check, "exists:")); err != nil {
				return fmt.Errorf("%s: %w", id, err)
			}
		}
	}
	return nil
}
