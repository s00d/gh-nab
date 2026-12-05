// Package installer puts on the system what a release ships beyond plain
// programs: macOS app bundles and .pkg installers, Windows .msi and
// setup.exe, Linux .deb and .rpm. Each placement leaves a store.Receipt, so
// an update replaces it and remove takes it away.
//
// Everything that touches the system goes through System.Run, so tests
// replace it with a fake.
package installer

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/s00d/gh-nab/internal/store"
)

// Runner runs system commands.
type Runner interface {
	// Run shows the command and runs it with the terminal's stdin (sudo
	// prompts work), its output under the gutter.
	Run(name string, args ...string) error
	// Output runs a command quietly and returns its stdout.
	Output(name string, args ...string) (string, error)
	// Start runs an installer program and waits; on Windows it may ask for
	// elevation (UAC). args is one command-line string.
	Start(exe, args string) error
}

// Entry is one program in the Windows "Apps & features" list.
type Entry struct {
	Name, Uninstall, QuietUninstall string
}

// System is the machine placements act on.
type System struct {
	OS   string
	Apps string // where .app bundles go
	Sudo bool   // run privileged commands through sudo
	Run  Runner
	Has  func(cmd string) bool
	// Uninstalls lists the Windows uninstall entries by registry key; nil elsewhere.
	Uninstalls func() (map[string]Entry, error)
}

func (s System) priv(name string, args ...string) error {
	if s.Sudo {
		return s.Run.Run("sudo", append([]string{name}, args...)...)
	}
	return s.Run.Run(name, args...)
}

// item is one thing found in a prefix that an installer places.
type item struct {
	kind string
	path string
}

// scan finds what to place: app bundles at the top of prefix or one dir
// down (archives wrap everything in a dir), installer files at the top
// (the downloaded asset itself, never something inside an archive).
func scan(sys System, prefix string) []item {
	var out []item
	top, _ := os.ReadDir(prefix)
	for _, e := range top {
		p := filepath.Join(prefix, e.Name())
		lower := strings.ToLower(e.Name())
		switch {
		case strings.HasPrefix(e.Name(), "."):
		case e.IsDir() && strings.HasSuffix(lower, ".app") && sys.OS == "darwin":
			out = append(out, item{"app", p})
		case e.IsDir() && sys.OS == "darwin":
			inner, _ := os.ReadDir(p)
			for _, i := range inner {
				if i.IsDir() && strings.HasSuffix(strings.ToLower(i.Name()), ".app") {
					out = append(out, item{"app", filepath.Join(p, i.Name())})
				}
			}
		case e.IsDir():
		case strings.HasSuffix(lower, ".pkg") && sys.OS == "darwin":
			out = append(out, item{"pkg", p})
		case strings.HasSuffix(lower, ".msi") && sys.OS == "windows":
			out = append(out, item{"msi", p})
		case strings.HasSuffix(lower, ".exe") && sys.OS == "windows" && flavorOf(p) != "":
			out = append(out, item{"setup", p})
		case strings.HasSuffix(lower, ".deb") && sys.OS == "linux":
			out = append(out, item{"deb", p})
		case strings.HasSuffix(lower, ".rpm") && sys.OS == "linux":
			out = append(out, item{"rpm", p})
		}
	}
	return out
}

// Found tells whether prefix holds anything Place would install.
func Found(sys System, prefix string) bool { return len(scan(sys, prefix)) > 0 }

// Place installs everything found in prefix. old are the receipts of the
// version being replaced: what the new one no longer places is removed.
func Place(sys System, prefix string, old []store.Receipt) ([]store.Receipt, error) {
	var out []store.Receipt
	for _, it := range scan(sys, prefix) {
		var r store.Receipt
		var err error
		switch it.kind {
		case "app":
			r, err = placeApp(sys, it.path)
		case "pkg":
			r, err = placePkg(sys, it.path, old)
		case "msi":
			r, err = placeMSI(sys, it.path)
		case "setup":
			r, err = placeSetup(sys, it.path, old)
		case "deb":
			r, err = placeDeb(sys, it.path)
		case "rpm":
			r, err = placeRPM(sys, it.path)
		}
		if err != nil {
			return out, fmt.Errorf("%s: %w", filepath.Base(it.path), err)
		}
		out = append(out, r)
	}
	// Bundles the new version dropped (renamed app): take the old copies away.
	var keep []string
	for _, r := range out {
		keep = append(keep, r.Paths...)
	}
	for _, r := range old {
		if r.Kind != "app" {
			continue
		}
		for _, p := range r.Paths {
			if !slices.Contains(keep, p) {
				_ = os.RemoveAll(p)
			}
		}
	}
	return out, nil
}

// Remove undoes receipts; it goes on after a failure and returns them all.
func Remove(sys System, rs []store.Receipt) error {
	var errs []error
	for _, r := range rs {
		var err error
		switch r.Kind {
		case "app":
			for _, p := range r.Paths {
				if e := os.RemoveAll(p); e != nil {
					err = e
				}
			}
		case "pkg":
			err = removePkg(sys, r)
		case "msi":
			err = removeMSI(sys, r)
		case "setup":
			err = removeSetup(sys, r)
		case "deb":
			err = removeDeb(sys, r)
		case "rpm":
			err = removeRPM(sys, r)
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("%s %s: %w", r.Kind, describe(r), err))
		}
	}
	return errors.Join(errs...)
}

// Describe says in a few words what a receipt placed, for messages.
func Describe(r store.Receipt) string { return r.Kind + " " + describe(r) }

func describe(r store.Receipt) string {
	switch {
	case r.Kind == "app" || r.Kind == "msi":
		return strings.Join(r.Paths, ", ")
	case len(r.IDs) > 0:
		return strings.Join(r.IDs, ", ")
	}
	return ""
}

// newKeys are the map keys of after missing in before, sorted.
func newKeys[V any](before, after map[string]V) []string {
	var out []string
	for k := range after {
		if _, ok := before[k]; !ok {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

// oldReceipt returns the receipt of kind from the replaced version.
func oldReceipt(old []store.Receipt, kind string) (store.Receipt, bool) {
	for _, r := range old {
		if r.Kind == kind {
			return r, true
		}
	}
	return store.Receipt{}, false
}
