package manifest

import (
	"fmt"
	"regexp"
	"strings"

	"golang.org/x/mod/semver"
)

// Require is a tool an install step needs on PATH: `make`, or with a
// version: `go >= 1.22`, `cmake>=3.20`, `node < 23`.
type Require struct {
	Tool    string
	Op      string // "", ">=", ">", "<=", "<", "="
	Version string // as written: 1.22
}

var requireRe = regexp.MustCompile(`^\s*([^\s<>=]+)\s*(?:(>=|<=|==|=|>|<)\s*v?(\d+(?:\.\d+){0,2})\s*)?$`)

func ParseRequire(s string) (Require, error) {
	m := requireRe.FindStringSubmatch(s)
	if m == nil {
		return Require{}, fmt.Errorf("requires %q: want a tool name, optionally with a version: \"go >= 1.22\"", s)
	}
	op := m[2]
	if op == "==" {
		op = "="
	}
	return Require{Tool: m[1], Op: op, Version: m[3]}, nil
}

func (r Require) String() string {
	if r.Op == "" {
		return r.Tool
	}
	return r.Tool + " " + r.Op + " " + r.Version
}

// versionRe finds the first version number in a tool's --version output:
// "go version go1.22.3", "cmake version 3.29.2", "GNU Make 4.4", "v20.11.0".
var versionRe = regexp.MustCompile(`\d+\.\d+(?:\.\d+)?`)

// FindVersion pulls the version number out of a tool's output, "" if none.
func FindVersion(out string) string { return versionRe.FindString(out) }

// Allows tells whether version (as FindVersion returns it) fits. "= 1.22"
// takes any 1.22.x: the parts written are the parts compared.
func (r Require) Allows(version string) bool {
	if r.Op == "" {
		return true
	}
	have, want := "v"+version, "v"+r.Version
	if !semver.IsValid(have) {
		return false
	}
	if r.Op == "=" {
		parts := len(strings.Split(r.Version, "."))
		return semver.Compare(cut(have, parts), want) == 0
	}
	c := semver.Compare(have, want)
	switch r.Op {
	case ">=":
		return c >= 0
	case ">":
		return c > 0
	case "<=":
		return c <= 0
	}
	return c < 0
}

// cut keeps the first n dot-separated parts of a "v1.2.3".
func cut(v string, n int) string {
	parts := strings.Split(v, ".")
	return strings.Join(parts[:min(n, len(parts))], ".")
}

// Probe looks at the system: Has finds a tool on PATH, Version reads its version
// output (only called for requirements with a version).
type Probe struct {
	Has     func(tool string) bool
	Version func(tool string) string
}

// Missing returns, one line each, the requirements this system doesn't meet:
// "cmake >= 3.20 (not found)", "go >= 1.22 (found 1.21.3)".
func Missing(reqs []string, p Probe) ([]string, error) {
	var out []string
	for _, s := range reqs {
		r, err := ParseRequire(s)
		if err != nil {
			return nil, err
		}
		switch {
		case !p.Has(r.Tool):
			out = append(out, r.String()+" (not found)")
		case r.Op != "":
			v := FindVersion(p.Version(r.Tool))
			if v == "" {
				out = append(out, r.String()+" (version unknown)")
			} else if !r.Allows(v) {
				out = append(out, r.String()+" (found "+v+")")
			}
		}
	}
	return out, nil
}
