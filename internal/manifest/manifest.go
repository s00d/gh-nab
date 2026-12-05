// Package manifest reads nab.toml: how a repo installs itself.
//
// A repo describes one app with top-level keys, or several with [apps.<name>]
// tables (each a full app); the user installs only the ones they pick.
// Install and hook sections are keyed by platform, the most specific wins:
// <os>-<arch>, <os>, unix|windows, default.
package manifest

import (
	"fmt"
	"sort"
	"strings"

	"github.com/BurntSushi/toml"
)

// App is one installable program.
type App struct {
	Name        string           `toml:"name"`
	Title       string           `toml:"title"`       // display name, e.g. "Tool Desktop"
	Description string           `toml:"description"` // one line: what it is
	Bins        []string         `toml:"bins"`        // files to link into bin/; default: name, else all executables
	Shell       string           `toml:"shell"`       // e.g. "bash -c"; default sh -c / powershell
	Install     map[string]Step  `toml:"install"`
	Hooks       map[string]Hooks `toml:"hooks"`
	MacOS       MacOS            `toml:"macos"`
}

type Manifest struct {
	App
	Apps map[string]App `toml:"apps"`
}

// Step says where the files come from, in this order:
//   - url: download it into {prefix};
//   - run without url/asset: build from source, commands run in a checkout
//     of the ref ({src}) and put results into {prefix};
//   - otherwise: the GitHub release asset of the tag that fits this machine
//     (asset narrows the choice with a regexp).
//
// With url or a release asset, `run` executes afterwards inside {prefix}.
//
// requires lists tools the step needs on PATH ("make", "go >= 1.22"); nab
// checks them before anything else and stops with what to install.
type Step struct {
	URL      string   `toml:"url"`
	Asset    string   `toml:"asset"`
	Run      []string `toml:"run"`
	Requires []string `toml:"requires"`
}

type Source int

const (
	FromRelease Source = iota
	FromURL
	FromSource
)

func (s Step) Source() Source {
	switch {
	case s.URL != "":
		return FromURL
	case len(s.Run) > 0 && s.Asset == "":
		return FromSource
	}
	return FromRelease
}

type Hooks struct {
	PreInstall string `toml:"pre_install"`
	// PostDownload runs on the downloaded file before anything is unpacked
	// or installed ({file}, {asset}; a checkout for source builds): a
	// non-zero exit stops the install, the old version stays. For checksums,
	// signatures, whatever checks someone wants.
	PostDownload string `toml:"post_download"`
	PostInstall  string `toml:"post_install"`
	Uninstall    string `toml:"uninstall"`
}

type MacOS struct {
	FixSign *bool `toml:"fix_sign"` // default true
}

func (m MacOS) Enabled() bool { return m.FixSign == nil || *m.FixSign }

func Parse(text string) (*Manifest, error) {
	var m Manifest
	md, err := toml.Decode(text, &m)
	if err != nil {
		return nil, fmt.Errorf("bad nab.toml: %w", err)
	}
	if extra := md.Undecoded(); len(extra) > 0 {
		keys := make([]string, len(extra))
		for i, k := range extra {
			keys[i] = k.String()
		}
		return nil, fmt.Errorf("bad nab.toml: unknown keys %s", strings.Join(keys, ", "))
	}
	if len(m.Apps) > 0 && (m.Install != nil || m.Hooks != nil || m.Bins != nil) {
		return nil, fmt.Errorf("bad nab.toml: with [apps.*] put install/hooks/bins inside each app")
	}
	return &m, nil
}

// AppNames lists the apps of a multi-app manifest (nil for a single app).
func (m *Manifest) AppNames() []string {
	names := make([]string, 0, len(m.Apps))
	for n := range m.Apps {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// ErrPickApp means the manifest has several apps and none was chosen.
type ErrPickApp struct{ Apps []string }

func (e ErrPickApp) Error() string {
	return "this repo has several apps, pick with -a: " + strings.Join(e.Apps, ", ")
}

// Select returns the app to install and its package name. want is the app
// key in [apps.*]; for a single-app manifest it may be empty.
// fallback names a single app without `name` (the repo name).
func (m *Manifest) Select(want, fallback string) (*App, string, error) {
	if len(m.Apps) == 0 {
		name := m.Name
		if name == "" {
			name = fallback
		}
		if want != "" && want != name {
			return nil, "", fmt.Errorf("no app %q here, the repo provides only %q", want, name)
		}
		return &m.App, name, nil
	}
	if want == "" {
		if len(m.Apps) > 1 {
			return nil, "", ErrPickApp{m.AppNames()}
		}
		want = m.AppNames()[0]
	}
	a, ok := m.Apps[want]
	if !ok {
		return nil, "", fmt.Errorf("no app %q here; apps: %s", want, strings.Join(m.AppNames(), ", "))
	}
	if a.Name == "" {
		a.Name = want
	}
	return &a, a.Name, nil
}

// StepFor returns the install step of the most specific matching section.
// An app without any [install.*] means "use the GitHub release".
func (a *App) StepFor(keys []string) (Step, bool) {
	for _, k := range keys {
		if s, ok := a.Install[k]; ok {
			return s, true
		}
	}
	return Step{}, len(a.Install) == 0
}

// HooksFor merges hooks field by field; more specific sections override.
func (a *App) HooksFor(keys []string) Hooks {
	var out Hooks
	for i := len(keys) - 1; i >= 0; i-- {
		h, ok := a.Hooks[keys[i]]
		if !ok {
			continue
		}
		out.PreInstall = or(h.PreInstall, out.PreInstall)
		out.PostDownload = or(h.PostDownload, out.PostDownload)
		out.PostInstall = or(h.PostInstall, out.PostInstall)
		out.Uninstall = or(h.Uninstall, out.Uninstall)
	}
	return out
}

func or(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// Vars are the {placeholders} available in urls, commands and hooks.
type Vars map[string]string

// Expand replaces {key} placeholders; unknown ones stay as they are.
func (v Vars) Expand(s string) string {
	for k, val := range v {
		s = strings.ReplaceAll(s, "{"+k+"}", val)
	}
	return s
}
