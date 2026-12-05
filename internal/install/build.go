package install

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/s00d/gh-nab/internal/fetch"
	"github.com/s00d/gh-nab/internal/gitx"
	"github.com/s00d/gh-nab/internal/installer"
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
	oldPlaced   []store.Receipt // what the replaced version's installers placed
	sys         installer.System
	hooks       manifest.Hooks // for this platform, set by build
}

func (j *job) vars(src string) manifest.Vars {
	tag := j.target.Label
	return manifest.Vars{
		"name": j.name, "tag": tag, "version": strings.TrimPrefix(tag, "v"), "sha": j.target.SHA,
		"os": platform.OS, "arch": platform.Arch, "exe": platform.Exe,
		"prefix": j.prefix, "src": src, "home": j.paths.Home, "old_version": j.oldVersion,
		"repo": j.repoPath(),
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

// build runs hooks and the install step into prefix and returns the
// binaries to link and what installers placed on the system.
func (j *job) build() ([]string, []store.Receipt, error) {
	keys := platform.Keys()
	step, ok := j.app.StepFor(keys)
	if !ok {
		return nil, nil, fmt.Errorf("%s has no [install.*] section for %s (looked for: %s)", store.Manifest, keys[0], strings.Join(keys, ", "))
	}
	if err := checkRequires(step.Requires); err != nil {
		return nil, nil, err
	}
	hooks := j.app.HooksFor(keys)
	j.hooks = hooks
	src := j.paths.Build(j.name)
	vars := j.vars(src)
	defer platform.RemoveAll(src)

	if hooks.PreInstall != "" {
		if err := j.sh("pre_install", hooks.PreInstall, j.prefix, vars); err != nil {
			return nil, nil, err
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
		if err = j.checkout(src); err == nil {
			err = j.postDownload(src, "", vars)
		}
	}
	if err != nil {
		return nil, nil, err
	}
	for _, c := range step.Run {
		if err := j.sh("run", c, cwd, vars); err != nil {
			return nil, nil, err
		}
	}

	// Nothing in nab.toml says what to do with installers and app bundles:
	// put them where they belong.
	var placed []store.Receipt
	if len(step.Run) == 0 && hooks.PostInstall == "" && step.Source() != manifest.FromSource && installer.Found(j.sys, j.prefix) {
		if j.app.MacOS.Enabled() {
			platform.FixMacOS(j.prefix, nil) // no quarantine on the copies
		}
		if placed, err = installer.Place(j.sys, j.prefix, j.oldPlaced); err != nil {
			return nil, nil, err
		}
		for _, r := range placed {
			ui.OK("installed " + ui.Bold.Render(ui.Tilde(installer.Describe(r))))
		}
	}

	bins, err := findBins(j.prefix, j.app.Bins, j.name)
	if errors.Is(err, errNoBins) && len(placed) > 0 {
		bins, err = nil, nil // an app or installer, no command-line programs
	}
	if err != nil {
		return nil, nil, err
	}
	for _, b := range bins {
		if err := platform.MakeExecutable(b); err != nil {
			return nil, nil, err
		}
	}
	if j.app.MacOS.Enabled() {
		for _, b := range platform.FixMacOS(j.prefix, bins) {
			ui.OK("ad-hoc signed " + ui.Bold.Render(filepath.Base(b)) + ui.Dim.Render(" (macOS would kill it unsigned)"))
		}
	}
	if hooks.PostInstall != "" {
		if err := j.sh("post_install", hooks.PostInstall, j.prefix, vars); err != nil {
			return nil, nil, err
		}
	}
	return bins, placed, nil
}

// System looks at this machine for `requires`.
var System = manifest.Probe{Has: platform.HasTool, Version: platform.ToolVersion}

// checkRequires stops the install before anything runs when tools are
// missing, listing all of them.
func checkRequires(reqs []string) error {
	if len(reqs) == 0 {
		return nil
	}
	missing, err := manifest.Missing(reqs, System)
	if err != nil {
		return err
	}
	if len(missing) == 0 {
		ui.OK("requires " + strings.Join(reqs, ", "))
		return nil
	}
	return fmt.Errorf("install these first, then run it again:\n    %s", strings.Join(missing, "\n    "))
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
	tmp, err := j.downloadPath(name)
	if err != nil {
		return err
	}
	t := ui.Start(name)
	if err := fetch.Download(u, tmp, t.Progress); err != nil {
		t.Fail(name)
		return err
	}
	t.Done("downloaded " + ui.Bold.Render(name))
	return j.unpack(tmp, name)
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
			asset, err = release.Pick(assets, release.Here(), pattern)
		}
		return err
	})
	if err != nil {
		return err
	}
	tmp, err := j.downloadPath(asset.Name)
	if err != nil {
		return err
	}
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
	return j.unpack(tmp, asset.Name)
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

// downloadPath keeps a download under its own name (checksum lists name
// files that way), in a dir of its own inside the prefix.
func (j *job) downloadPath(name string) (string, error) {
	dir := filepath.Join(j.prefix, ".nab-download")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return filepath.Join(dir, name), nil
}

// unpack runs post_download on the file, then unpacks it into the prefix.
func (j *job) unpack(file, name string) error {
	defer os.RemoveAll(filepath.Dir(file))
	if err := j.postDownload(filepath.Dir(file), file, j.vars("")); err != nil {
		return err
	}
	return fetch.Unpack(file, name, j.prefix, j.binFor(name))
}

// postDownload runs the post_download hook; failing, it stops the install.
func (j *job) postDownload(dir, file string, vars manifest.Vars) error {
	if j.hooks.PostDownload == "" {
		return nil
	}
	v := manifest.Vars{"file": file, "asset": filepath.Base(file)}
	if file == "" {
		v["asset"] = ""
	}
	for k, val := range vars {
		v[k] = val
	}
	if err := j.sh("post_download", j.hooks.PostDownload, dir, v); err != nil {
		return fmt.Errorf("post_download stopped the install, nothing changed: %w", err)
	}
	ui.OK("post_download passed")
	return nil
}

// repoPath is owner/name for a GitHub repo, for {repo}.
func (j *job) repoPath() string {
	if r, ok := GitHub(j.url); ok {
		return r.Owner + "/" + r.Name
	}
	return ""
}

// binFor names a download that is the program itself (a bare binary, an
// AppImage, a single .gz): the first of bins, else the package name.
// Archives and installers keep their own names.
func (j *job) binFor(download string) string {
	info, ok := release.Classify(download)
	if ok && (info.Kind.Installer() || info.Kind == release.DMG) {
		return ""
	}
	name := j.name
	if len(j.app.Bins) > 0 {
		name = filepath.Base(j.app.Bins[0])
	}
	if !strings.HasSuffix(strings.ToLower(name), platform.Exe) {
		name += platform.Exe
	}
	return name
}
