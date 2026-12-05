package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/s00d/gh-nab/internal/gitx"
	"github.com/s00d/gh-nab/internal/install"
	"github.com/s00d/gh-nab/internal/manifest"
	"github.com/s00d/gh-nab/internal/platform"
	"github.com/s00d/gh-nab/internal/release"
	"github.com/s00d/gh-nab/internal/resolve"
	"github.com/s00d/gh-nab/internal/store"
	"github.com/s00d/gh-nab/internal/ui"
	"github.com/spf13/cobra"
)

func checkCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "check [dir | owner/repo[@ref]]",
		Aliases: []string{"c", "lint"},
		Short:   "Check a nab.toml and show what it installs on each platform",
		Long: "Check a nab.toml and show what it installs on each platform.\n\n" +
			"A directory (default: the current one) is checked as it is on disk. A repo is\n" +
			"checked at its latest tag (or @ref), and its GitHub release assets are matched\n" +
			"for every platform. Exits with 1 when something is wrong, so CI can run it.",
		Example: "  gh nab check\n  gh nab check s00d/tool\n  gh nab check s00d/tool@v2.0.0",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			src := "."
			if len(args) == 1 {
				src = args[0]
			}
			c, err := loadCheck(src)
			if err != nil {
				return err
			}
			return c.report()
		},
	}
}

// checked is a manifest found for `check`, with what it needs to be reported.
type checked struct {
	m         *manifest.Manifest
	name      string // package name when the manifest doesn't set one
	label     string // version or file shown in the header
	tag       string // the tag checked, if any: fills {tag} in urls
	assets    []release.Asset
	hasAssets bool // assets were looked up: release steps can be matched
	noFile    bool // the repo has no nab.toml: everything comes from its release
	fits      int  // platforms that got something

}

func loadCheck(src string) (*checked, error) {
	if st, err := os.Stat(src); err == nil && st.IsDir() {
		file := filepath.Join(src, store.Manifest)
		text, err := os.ReadFile(file)
		if err != nil {
			return nil, fmt.Errorf("no %s in %s (`gh nab init` writes one)", store.Manifest, ui.Tilde(src))
		}
		m, err := manifest.Parse(string(text))
		if err != nil {
			return nil, err
		}
		abs, _ := filepath.Abs(src)
		return &checked{m: m, name: filepath.Base(abs), label: store.Manifest}, nil
	}
	return loadRemote(src)
}

func loadRemote(src string) (*checked, error) {
	url, spec := install.ParseSource(src)
	st, err := open()
	if err != nil {
		return nil, err
	}
	defer st.Close()
	var refs resolve.Refs
	err = ui.Run("checking "+ui.Tilde(url), "found "+ui.Bold.Render(install.RepoName(url))+" "+ui.Dim.Render(ui.Tilde(url)), func() (err error) {
		refs, err = gitx.LsRemote(url)
		return err
	})
	if err != nil {
		return nil, err
	}
	track, err := resolve.TrackFor(refs, spec)
	if err != nil {
		return nil, err
	}
	target, ok := resolve.Resolve(refs, track)
	if !ok {
		return nil, fmt.Errorf("%s not found in %s", track, url)
	}
	var text string
	var has bool
	repo := st.Paths.Repo(url)
	err = ui.Run("fetching "+target.Label, "fetched "+target.Label+" "+ui.Dim.Render(resolve.Short(target.SHA)), func() (err error) {
		if err = gitx.Fetch(repo, url, target, false); err == nil {
			text, has, err = gitx.ReadFile(repo, url, target.SHA, store.Manifest)
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	c := &checked{m: &manifest.Manifest{}, name: install.RepoName(url), label: target.Label}
	if has {
		if c.m, err = manifest.Parse(text); err != nil {
			return nil, err
		}
	} else {
		c.noFile = true
		ui.Info("no " + store.Manifest + ": nab takes the GitHub release asset for each platform")
	}
	if !strings.HasPrefix(target.RefName, "refs/tags/") {
		return c, nil
	}
	c.tag = target.Label
	if gh, ok := install.GitHub(url); ok {
		err := ui.Run("looking up release "+target.Label, "release "+target.Label, func() (err error) {
			c.assets, err = release.Assets(gh, target.Label)
			return err
		})
		if err == nil {
			c.hasAssets = true
		} else {
			ui.Warn("release assets not checked: " + err.Error())
		}
	}
	return c, nil
}

func (c *checked) report() error {
	m := c.m
	if names := m.AppNames(); len(names) > 0 {
		if m.Title != "" || m.Description != "" {
			ui.Header(c.name, "", c.label)
			ui.KV(about(&m.App))
		}
		for _, n := range names {
			a, name, _ := m.Select(n, "")
			c.app(a, name)
		}
	} else {
		a, name, _ := m.Select("", c.name)
		c.app(a, name)
	}

	problems := m.Lint()
	fmt.Println()
	for _, p := range problems {
		ui.Warn(p)
	}
	if len(problems) > 0 {
		return fmt.Errorf("%s in %s", plural(len(problems), "problem"), store.Manifest)
	}
	if c.noFile {
		total := len(platform.Targets) * max(1, len(m.Apps))
		if c.fits == 0 {
			return fmt.Errorf("no release asset fits any platform: add a %s", store.Manifest)
		}
		ui.Done(fmt.Sprintf("works without %s on %d of %d platforms", store.Manifest, c.fits, total))
		return nil
	}
	ui.Done(store.Manifest + " is valid")
	return nil
}

func about(a *manifest.App) [][2]string {
	var rows [][2]string
	if a.Title != "" {
		rows = append(rows, [2]string{"title", ui.Bold.Render(a.Title)})
	}
	if a.Description != "" {
		rows = append(rows, [2]string{"about", a.Description})
	}
	return rows
}

// app prints one app: what it is, its bins and hooks, and per platform where
// the files come from.
func (c *checked) app(a *manifest.App, name string) {
	ui.Header(name, "", c.label)
	rows := about(a)
	switch {
	case a.Bins == nil:
		rows = append(rows, [2]string{"bins", ui.Dim.Render("auto: " + name + ", else every executable")})
	case len(a.Bins) == 0:
		rows = append(rows, [2]string{"bins", ui.Dim.Render("none: hooks place the app")})
	default:
		rows = append(rows, [2]string{"bins", strings.Join(a.Bins, ", ")})
	}
	if a.Shell != "" {
		rows = append(rows, [2]string{"shell", a.Shell})
	}
	for _, k := range sortedNames(a.Install) {
		if r := a.Install[k].Requires; len(r) > 0 {
			rows = append(rows, [2]string{"requires", strings.Join(r, ", ") + ui.Dim.Render(" ("+k+")")})
		}
	}
	for _, h := range hookSections(a) {
		rows = append(rows, h)
	}
	if !a.MacOS.Enabled() {
		rows = append(rows, [2]string{"macos", "fix_sign off"})
	}
	ui.KV(rows)

	var table [][]string
	for _, t := range platform.Targets {
		label := t[0] + "-" + t[1]
		if t[0] == platform.OS && t[1] == platform.Arch {
			label += " " + ui.Accent.Render("●")
		}
		table = append(table, append([]string{label}, c.source(a, t[0], t[1])...))
	}
	ui.Table([]string{"PLATFORM", "SOURCE", "FROM"}, table)

	// Only this machine can be looked at; a missing tool is the user's to
	// install, not a mistake in the manifest.
	if step, ok := a.StepFor(platform.Keys()); ok && len(step.Requires) > 0 {
		if missing, err := manifest.Missing(step.Requires, install.System); err == nil {
			if len(missing) == 0 {
				ui.OK("this machine has what it requires")
			}
			for _, m := range missing {
				ui.Warn("this machine needs " + m)
			}
		}
	}
}

// source tells where an app's files come from on goos/goarch.
func (c *checked) source(a *manifest.App, goos, goarch string) []string {
	fits := true
	defer func() {
		if fits {
			c.fits++
		}
	}()
	step, ok := a.StepFor(platform.KeysFor(goos, goarch))
	if !ok {
		fits = false
		return []string{ui.Red.Render("✗ none"), ui.Dim.Render("no [install.*] section matches")}
	}
	var src, from string
	switch step.Source() {
	case manifest.FromSource:
		src, from = ui.Cyan.Render("build"), runs(step.Run)
	case manifest.FromURL:
		exe := ""
		if goos == "windows" {
			exe = ".exe"
		}
		vars := manifest.Vars{"os": goos, "arch": goarch, "exe": exe}
		if c.tag != "" {
			vars["tag"], vars["version"] = c.tag, strings.TrimPrefix(c.tag, "v")
		}
		src, from = ui.Yellow.Render("url"), vars.Expand(step.URL)
	default:
		src = ui.Green.Render("release")
		switch {
		case c.hasAssets:
			if asset, err := release.Pick(c.assets, release.Machine{OS: goos, Arch: goarch, Deb: true}, step.Asset); err == nil {
				from = ui.Bold.Render(asset.Name) + kindNote(asset.Name)
			} else {
				fits = false
				src, from = ui.Red.Render("✗ release"), ui.Red.Render("no asset fits")
				if step.Asset != "" {
					from += ui.Dim.Render(" /" + step.Asset + "/")
				}
			}
		case step.Asset != "":
			from = "asset " + ui.Dim.Render("/"+step.Asset+"/")
		default:
			from = ui.Dim.Render("asset for " + goos + "/" + goarch)
		}
	}
	if step.Source() != manifest.FromSource && len(step.Run) > 0 {
		from += ui.Dim.Render(", then ") + runs(step.Run)
	}
	return []string{src, from}
}

func runs(cmds []string) string {
	if len(cmds) == 0 {
		return ""
	}
	s := "$ " + cmds[0]
	if len(s) > 48 {
		s = s[:47] + "…"
	}
	if len(cmds) > 1 {
		s += ui.Dim.Render(fmt.Sprintf(" (+%d)", len(cmds)-1))
	}
	return s
}

// hookSections lists each hook with the sections that set it.
func hookSections(a *manifest.App) [][2]string {
	var out [][2]string
	for _, h := range []struct {
		name string
		get  func(manifest.Hooks) string
	}{
		{"pre_install", func(h manifest.Hooks) string { return h.PreInstall }},
		{"post_download", func(h manifest.Hooks) string { return h.PostDownload }},
		{"post_install", func(h manifest.Hooks) string { return h.PostInstall }},
		{"uninstall", func(h manifest.Hooks) string { return h.Uninstall }},
	} {
		var keys []string
		for _, k := range sortedNames(a.Hooks) {
			if h.get(a.Hooks[k]) != "" {
				keys = append(keys, k)
			}
		}
		if len(keys) > 0 {
			out = append(out, [2]string{h.name, strings.Join(keys, ", ")})
		}
	}
	return out
}

// kindNote says how an installer-like asset ends up on the system.
func kindNote(asset string) string {
	info, _ := release.Classify(asset)
	note := map[release.Kind]string{
		release.DMG: "app → Applications", release.PKG: "macOS installer", release.MSI: "Windows Installer",
		release.Setup: "setup, run silently", release.AppImage: "AppImage", release.Deb: "apt / dpkg", release.RPM: "dnf / rpm",
	}[info.Kind]
	if note == "" {
		return ""
	}
	return ui.Dim.Render(" (" + note + ")")
}
