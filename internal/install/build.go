package install

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/s00d/gh-nab/internal/fetch"
	"github.com/s00d/gh-nab/internal/gitx"
	"github.com/s00d/gh-nab/internal/manifest"
	"github.com/s00d/gh-nab/internal/platform"
	"github.com/s00d/gh-nab/internal/release"
	"github.com/s00d/gh-nab/internal/resolve"
	"github.com/s00d/gh-nab/internal/store"
	"github.com/s00d/gh-nab/internal/ui"
)

// job builds one version of one package into its prefix.
type job struct {
	paths       store.Paths
	app         *manifest.App
	hasManifest bool
	name, url   string
	repo        string
	target      resolve.Target
	prefix      string
	oldVersion  string
}

func (j *job) vars(src string) manifest.Vars {
	tag := j.target.Label
	return manifest.Vars{
		"name": j.name, "tag": tag, "version": strings.TrimPrefix(tag, "v"), "sha": j.target.SHA,
		"os": platform.OS, "arch": platform.Arch, "exe": platform.Exe,
		"prefix": j.prefix, "src": src, "home": j.paths.Home, "old_version": j.oldVersion,
	}
}

// sh runs a manifest command, its output indented under a gutter.
func (j *job) sh(stage, script, cwd string, vars manifest.Vars) error {
	script = vars.Expand(script)
	ui.Cmd(stage, script)
	c := platform.Shell(script, j.app.Shell)
	// stdin stays the terminal: sudo, installers and prompts work in hooks.
	c.Dir, c.Stdin, c.Stdout, c.Stderr = cwd, os.Stdin, ui.Output(), ui.Output()
	if err := c.Run(); err != nil {
		return fmt.Errorf("%s failed (%v): %s", stage, err, script)
	}
	return nil
}

// build runs hooks and the install step into prefix and returns the binaries.
func (j *job) build() ([]string, error) {
	keys := platform.Keys()
	step, ok := j.app.StepFor(keys)
	if !ok {
		return nil, fmt.Errorf("%s has no [install.*] section for %s (looked for: %s)", store.Manifest, keys[0], strings.Join(keys, ", "))
	}
	hooks := j.app.HooksFor(keys)
	src := j.paths.Build(j.name)
	vars := j.vars(src)
	defer platform.RemoveAll(src)

	if hooks.PreInstall != "" {
		if err := j.sh("pre_install", hooks.PreInstall, j.prefix, vars); err != nil {
			return nil, err
		}
	}
	cwd := j.prefix
	var err error
	switch step.Source() {
	case manifest.FromURL:
		err = j.download(vars.Expand(step.URL))
	case manifest.FromRelease:
		err = j.fromRelease(step.Asset)
	case manifest.FromSource:
		cwd = src
		err = j.checkout(src)
	}
	if err != nil {
		return nil, err
	}
	for _, c := range step.Run {
		if err := j.sh("run", c, cwd, vars); err != nil {
			return nil, err
		}
	}

	bins, err := findBins(j.prefix, j.app.Bins, j.name)
	if err != nil {
		return nil, err
	}
	for _, b := range bins {
		if err := platform.MakeExecutable(b); err != nil {
			return nil, err
		}
	}
	if j.app.MacOS.Enabled() {
		for _, b := range platform.FixMacOS(j.prefix, bins) {
			ui.OK("ad-hoc signed " + ui.Bold.Render(filepath.Base(b)) + ui.Dim.Render(" (macOS would kill it unsigned)"))
		}
	}
	if hooks.PostInstall != "" {
		if err := j.sh("post_install", hooks.PostInstall, j.prefix, vars); err != nil {
			return nil, err
		}
	}
	return bins, nil
}

func fileName(u string) string {
	u, _, _ = strings.Cut(u, "?")
	u, _, _ = strings.Cut(u, "#")
	if i := strings.LastIndex(u, "/"); i >= 0 {
		u = u[i+1:]
	}
	if u == "" {
		return "download"
	}
	return u
}

func (j *job) download(u string) error {
	name := fileName(u)
	tmp := filepath.Join(j.prefix, ".download")
	t := ui.Start(name)
	if err := fetch.Download(u, tmp, t.Progress); err != nil {
		t.Fail(name)
		return err
	}
	t.Done("downloaded " + ui.Bold.Render(name))
	return fetch.Unpack(tmp, name, j.prefix)
}

func (j *job) fromRelease(pattern string) error {
	repo, ok := GitHub(j.url)
	switch {
	case !ok && !j.hasManifest:
		return fmt.Errorf("no %s in %s, and it is not a GitHub repo with releases", store.Manifest, j.url)
	case !ok:
		return fmt.Errorf("%s: release assets need a GitHub repo; use url or run in [install.*]", store.Manifest)
	case !strings.HasPrefix(j.target.RefName, "refs/tags/"):
		return fmt.Errorf("%s is not a tag, so it has no GitHub release; add a %s with `run` to build from source", j.target.Label, store.Manifest)
	}
	var asset release.Asset
	err := ui.Run("looking up release "+j.target.Label, "release "+j.target.Label, func() error {
		assets, err := release.Assets(repo, j.target.Label)
		if err == nil {
			asset, err = release.Pick(assets, platform.OS, platform.Arch, pattern)
		}
		return err
	})
	if err != nil {
		return err
	}
	tmp := filepath.Join(j.prefix, ".download")
	t := ui.Start(asset.Name)
	resp, err := release.Open(repo, asset)
	if err == nil {
		err = fetch.Save(resp.Body, max(resp.ContentLength, asset.Size), tmp, t.Progress)
		resp.Body.Close()
	}
	if err != nil {
		t.Fail(asset.Name)
		return err
	}
	t.Done("downloaded " + ui.Bold.Render(asset.Name))
	return fetch.Unpack(tmp, asset.Name, j.prefix)
}

func (j *job) checkout(src string) error {
	return ui.Run("fetching source", "source checked out "+ui.Dim.Render(ui.Tilde(src)), func() error {
		if err := gitx.Fetch(j.repo, j.url, j.target, true); err != nil {
			return err
		}
		if err := platform.RemoveAll(src); err != nil {
			return err
		}
		if err := os.MkdirAll(src, 0o755); err != nil {
			return err
		}
		return gitx.Checkout(j.repo, j.target.SHA, src)
	})
}

var errNoBins = errors.New("no executables found")
