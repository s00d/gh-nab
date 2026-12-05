package install

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/s00d/gh-nab/internal/gitx"
	"github.com/s00d/gh-nab/internal/installer"
	"github.com/s00d/gh-nab/internal/manifest"
	"github.com/s00d/gh-nab/internal/platform"
	"github.com/s00d/gh-nab/internal/resolve"
	"github.com/s00d/gh-nab/internal/store"
	"github.com/s00d/gh-nab/internal/ui"
)

type Request struct {
	URL    string
	App    string // key in [apps.*]; empty for single-app repos
	Track  store.Track
	Pinned bool
	Force  bool
}

type Outcome struct {
	Name, Version string
	Installed     bool // false: was already up to date
}

func (o Outcome) String() string {
	if o.Installed {
		return o.Name + " " + o.Version + " installed"
	}
	return o.Name + " " + o.Version + " is up to date"
}

// Install brings req to the target version. The new version is built in its
// own dir and goes live only by swapping the bin/ links at the very end: if
// any step or hook fails, the previous version keeps working untouched.
// refs may be nil; then they are fetched.
func Install(st *store.Store, req Request, refs *resolve.Refs) (Outcome, error) {
	if refs == nil {
		var r resolve.Refs
		err := ui.Run("checking "+req.URL, "found "+req.URL, func() (err error) {
			r, err = gitx.LsRemote(req.URL)
			return err
		})
		if err != nil {
			return Outcome{}, err
		}
		refs = &r
	}
	target, ok := resolve.Resolve(*refs, req.Track)
	if !ok {
		return Outcome{}, fmt.Errorf("%s not found in %s", req.Track, req.URL)
	}
	paths := st.Paths
	repo := paths.Repo(req.URL)
	var text string
	var hasManifest bool
	err := ui.Run("fetching "+target.Label, "fetched "+target.Label+" "+ui.Dim.Render(resolve.Short(target.SHA)), func() (err error) {
		if err = gitx.Fetch(repo, req.URL, target, false); err == nil {
			text, hasManifest, err = gitx.ReadFile(repo, req.URL, target.SHA, store.Manifest)
		}
		return err
	})
	if err != nil {
		return Outcome{}, err
	}
	m := &manifest.Manifest{}
	if hasManifest {
		if m, err = manifest.Parse(text); err != nil {
			return Outcome{}, err
		}
	}
	app, name, err := m.Select(req.App, RepoName(req.URL))
	if err != nil {
		return Outcome{}, err
	}

	old, had := st.State.Pkgs[name]
	if had && old.URL != req.URL {
		return Outcome{}, fmt.Errorf("%q is already installed from %s", name, old.URL)
	}
	if had && old.SHA == target.SHA && !req.Force {
		old.Track, old.Pinned = req.Track, req.Pinned
		st.State.Pkgs[name] = old
		delete(st.Cache.Outdated, name)
		return Outcome{Name: name, Version: target.Label}, st.Save()
	}

	ui.Header(name, old.Version, target.Label)
	prefix := paths.Prefix(name, target.SHA)
	if err := platform.RemoveAll(prefix); err != nil {
		return Outcome{}, err
	}
	if err := os.MkdirAll(prefix, 0o755); err != nil {
		return Outcome{}, err
	}
	j := &job{paths: paths, app: app, hasManifest: hasManifest, name: name, url: req.URL, repo: repo, target: target, prefix: prefix, oldVersion: old.Version,
		oldPlaced: old.Placed, sys: installer.Here()}
	bins, placed, err := j.build()
	if err == nil {
		err = checkOwners(st, name, bins)
	}
	if err == nil && hasManifest {
		err = os.WriteFile(filepath.Join(prefix, store.ManifestCopy), []byte(text), 0o644)
	}
	if err != nil {
		_ = platform.RemoveAll(prefix)
		return Outcome{}, err
	}

	names, err := goLive(paths, bins, old.Bins)
	if err != nil {
		return Outcome{}, err
	}
	st.State.Pkgs[name] = store.Pkg{URL: req.URL, App: req.App, Track: req.Track, Pinned: req.Pinned, Version: target.Label, SHA: target.SHA, Bins: names,
		Title: app.Title, Description: app.Description, Placed: placed}
	delete(st.Cache.Outdated, name)
	return Outcome{Name: name, Version: target.Label, Installed: true}, st.Save()
}

// goLive swaps the bin/ links to the new binaries and drops the ones the new version lacks.
func goLive(paths store.Paths, bins, oldNames []string) ([]string, error) {
	if err := os.MkdirAll(paths.Bin(), 0o755); err != nil {
		return nil, err
	}
	names := make([]string, len(bins))
	for i, b := range bins {
		names[i] = filepath.Base(b)
		if err := platform.Link(b, filepath.Join(paths.Bin(), names[i])); err != nil {
			return nil, fmt.Errorf("cannot link %s: %w", names[i], err)
		}
	}
	for _, o := range oldNames {
		if !slices.Contains(names, o) {
			platform.Unlink(filepath.Join(paths.Bin(), o))
		}
	}
	if len(names) > 0 {
		ui.OK("linked " + ui.Bold.Render(strings.Join(names, ", ")) + ui.Dim.Render(" → "+ui.Tilde(paths.Bin())))
	}
	return names, nil
}

func checkOwners(st *store.Store, name string, bins []string) error {
	for _, b := range bins {
		file := filepath.Base(b)
		for other, p := range st.State.Pkgs {
			if other != name && slices.Contains(p.Bins, file) {
				return fmt.Errorf("%q is already provided by %q", file, other)
			}
		}
	}
	return nil
}
