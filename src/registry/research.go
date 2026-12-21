package registry

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"
)

// These are version-reviewed summaries. A new runtime pin requires review.
type reference struct{ source, section, kind, text string }

var references = map[string]reference{
	"shell":          {"https://pubs.opengroup.org/onlinepubs/9799919799/utilities/V3_chap02.html", "2.2.3 Double-Quotes", "specification", "Quote path and argument expansions to preserve spaces. Test with a path containing spaces."},
	"github-actions": {"https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax", "permissions", "maintainer", "Limit workflow token permissions to the minimum job needs. Keep verification read-only."},
	"go":             {"https://pkg.go.dev/cmd/gofmt@go1.26.12", "Usage", "maintainer", "Format Go files with gofmt. Keep unrelated code intact."},
	"go-test":        {"https://pkg.go.dev/testing@go1.26.12", "Overview", "maintainer", "Put Test functions in _test.go files and run go test ./...."},
	"cli":            {"https://pkg.go.dev/flag@go1.26.12#FlagSet.Parse", "Parsing", "maintainer", "Isolate command flags and report invalid input to the caller."},
	"commits":        {"https://www.conventionalcommits.org/en/v1.0.0/#specification", "Specification", "specification + project", "Use type, optional scope and breaking marker, then a short description. Our project additionally requires one imperative line without a final period, body or trailers."},
	"docs":           {"project", "Documentation", "convention", "Keep examples executable and update setup, configuration and rollback instructions with behavior."},
	"python":         {"https://peps.python.org/pep-0008/", "Consistency", "maintainer", "Follow PEP 8 and compatible local formatter settings. Preserve public behavior."},
	"pytest":         {"https://docs.pytest.org/en/stable/how-to/assert.html", "Asserting", "maintainer", "Use plain assert for observable results and pytest.raises for expected exceptions."},
	"api":            {"https://google.aip.dev/121", "Resources", "design preference", "Model named resources and preserve published contracts."},
	"list":           {"https://google.aip.dev/132", "Guidance", "design preference", "Prefer GET on the parent collection with query parameters."},
	"pagination":     {"https://google.aip.dev/158", "Guidance", "design preference", "Prefer opaque next-page tokens. Preserve published pagination formats."},
	"contract":       {"project", "OpenAPI", "contract", "Read the scoped OpenAPI contract and preserve existing operations and response shapes."},
	"retry":          {"project", "Client reliability", "convention", "Respect idempotency and bound retries by the caller deadline."},
}

type Document struct{ Topic, Version, Source, Section, Reviewed, OfficialHost, Snapshot, SHA256, Summary string }

var client = &http.Client{Timeout: 6 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

// Only a machine-selected library can supply URLs. No project data enters a request.
func research(c Component, offline bool) (reference, string, string, error) {
	if lib := os.Getenv("SPOR_LIBRARY"); lib != "" {
		var docs []Document
		if err := Read(lib, &docs); err != nil {
			return reference{}, "", "", err
		}
		var result reference
		var reviewed, digest string
		for _, d := range docs {
			if d.Topic != c.Topic || d.Version != c.Version {
				continue
			}
			u, err := url.Parse(d.Source)
			if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.Hostname() != d.OfficialHost || u.User != nil || d.Summary == "" || d.Section == "" {
				continue
			}
			if _, err := time.Parse(time.DateOnly, d.Reviewed); err != nil {
				continue
			}
			data := d.Snapshot
			if data == "" && !offline && os.Getenv("SPOR_OFFLINE") != "1" {
				resp, err := client.Get(d.Source)
				if err != nil {
					continue
				}
				b, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
				resp.Body.Close()
				if err != nil || resp.StatusCode != 200 {
					continue
				}
				data = string(b)
			}
			if Hash(data) != d.SHA256 || !strings.Contains(data, d.Section) || !mentionsVersion(data, c.Version) {
				continue
			}
			if result.text != "" && result.text != d.Summary {
				return reference{}, "", "", fmt.Errorf("conflicting sources for %s, resolve before adoption", c.Topic)
			}
			result = reference{d.Source, d.Section, "reviewed document", d.Summary}
			reviewed, digest = d.Reviewed, d.SHA256
		}
		if result.text != "" {
			return result, reviewed, digest, nil
		}
	}
	ref := references[c.Topic]
	switch c.Topic {
	case "go", "go-test", "cli":
		if c.Version != "1.26.12" {
			ref = reference{}
		}
	case "pytest":
		if c.Version != "unspecified" {
			ref = reference{}
		}
	}
	if ref.text == "" {
		return ref, "", "", nil
	}
	return ref, "2026-12-21", Hash(ref.source + "\n" + ref.section + "\n" + ref.text), nil
}

// Allow a conventional v prefix and sentence punctuation. A longer
// dotted version, pre-release or build identifier is a different version.
func mentionsVersion(text, version string) bool {
	pattern := `(^|[^[:alnum:]_.+-])`
	if !strings.HasPrefix(version, "v") {
		pattern += "v?"
	}
	re, err := regexp.Compile(pattern + regexp.QuoteMeta(version) + `($|[^[:alnum:]_.+-]|[.]($|[^[:alnum:]]))`)
	return err == nil && re.MatchString(text)
}
