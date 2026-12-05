package manifest

import (
	"reflect"
	"testing"
)

func TestParseRequire(t *testing.T) {
	for s, want := range map[string]Require{
		"make":            {Tool: "make"},
		"go >= 1.22":      {Tool: "go", Op: ">=", Version: "1.22"},
		"cmake>=3.20.1":   {Tool: "cmake", Op: ">=", Version: "3.20.1"},
		" node < v23 ":    {Tool: "node", Op: "<", Version: "23"},
		"python3 == 3.12": {Tool: "python3", Op: "=", Version: "3.12"},
	} {
		got, err := ParseRequire(s)
		if err != nil || got != want {
			t.Errorf("%q: %+v %v", s, got, err)
		}
	}
	for _, s := range []string{"", "go >=", "go ~> 1.2", "go >= 1.x", ">= 1.2", "go 1.22"} {
		if _, err := ParseRequire(s); err == nil {
			t.Errorf("%q must not parse", s)
		}
	}
}

func TestFindVersion(t *testing.T) {
	for out, want := range map[string]string{
		"go version go1.22.3 darwin/arm64":    "1.22.3",
		"cmake version 3.29.2\n\nCMake suite": "3.29.2",
		"GNU Make 4.4.1\nBuilt for x":         "4.4.1",
		"v20.11.0":                            "20.11.0",
		"Python 3.12":                         "3.12",
		"usage: tool [flags]":                 "",
	} {
		if got := FindVersion(out); got != want {
			t.Errorf("%q: %q", out, got)
		}
	}
}

func TestAllows(t *testing.T) {
	for _, c := range []struct {
		req, have string
		ok        bool
	}{
		{"go >= 1.22", "1.22.3", true},
		{"go >= 1.22", "1.21.9", false},
		{"go >= 1.22", "1.100", true}, // numbers, not strings
		{"go > 1.22", "1.22.0", false},
		{"go > 1.22", "1.22.1", true},
		{"node < 23", "22.11.0", true},
		{"node < 23", "23.0.0", false},
		{"node <= 22", "22.0.0", true},
		{"python3 = 3.12", "3.12.7", true}, // the parts written are compared
		{"python3 = 3.12", "3.13.0", false},
		{"python3 = 3.12.7", "3.12.6", false},
		{"make", "", true},
	} {
		r, _ := ParseRequire(c.req)
		if got := r.Allows(c.have); got != c.ok {
			t.Errorf("%s with %s: %v", c.req, c.have, got)
		}
	}
}

func TestMissingListsEveryProblem(t *testing.T) {
	versions := map[string]string{"go": "go version go1.21.3 linux/amd64", "make": "GNU Make 4.4", "odd": "no numbers"}
	asked := map[string]bool{}
	p := Probe{
		Has: func(tool string) bool { _, ok := versions[tool]; return ok },
		Version: func(tool string) string {
			asked[tool] = true
			return versions[tool]
		},
	}
	got, err := Missing([]string{"go >= 1.22", "make", "cmake >= 3.20", "odd >= 1", "make >= 4"}, p)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"go >= 1.22 (found 1.21.3)", "cmake >= 3.20 (not found)", "odd >= 1 (version unknown)"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%q", got)
	}
	if !asked["make"] || asked["cmake"] {
		t.Fatal("version is read only for found tools with a version asked", asked)
	}
	if _, err := Missing([]string{"go >="}, p); err == nil {
		t.Fatal("a bad entry is an error")
	}
}
