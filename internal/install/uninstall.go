package install

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/s00d/gh-nab/internal/installer"
	"github.com/s00d/gh-nab/internal/manifest"
	"github.com/s00d/gh-nab/internal/platform"
	"github.com/s00d/gh-nab/internal/store"
	"github.com/s00d/gh-nab/internal/ui"
)

// Uninstall runs the uninstall hook (failure only warns), removes links and files.
func Uninstall(st *store.Store, name string) error {
	pkg, ok := st.State.Pkgs[name]
	if !ok {
		return fmt.Errorf("%q is not installed", name)
	}
	paths := st.Paths
	prefix := paths.Prefix(name, pkg.SHA)
	ui.Header(name, "", pkg.Version)
	if text, err := os.ReadFile(filepath.Join(prefix, store.ManifestCopy)); err == nil {
		m, err := manifest.Parse(string(text))
		var app *manifest.App
		if err == nil {
			app, _, err = m.Select(pkg.App, name)
		}
		if err == nil {
			if h := app.HooksFor(platform.Keys()).Uninstall; h != "" {
				j := &job{paths: paths, app: app, name: name, target: targetOf(pkg), prefix: prefix}
				if err := j.sh("uninstall", h, prefix, j.vars("")); err != nil {
					ui.Warn("uninstall hook failed, removing anyway")
				}
			}
		}
	}
	if len(pkg.Placed) > 0 {
		if err := installer.Remove(installer.Here(), pkg.Placed); err != nil {
			ui.Warn("not everything was uninstalled: " + err.Error())
		}
		for _, r := range pkg.Placed {
			ui.OK("uninstalled " + ui.Bold.Render(ui.Tilde(installer.Describe(r))))
		}
	}
	for _, b := range pkg.Bins {
		platform.Unlink(filepath.Join(paths.Bin(), b))
	}
	if err := platform.RemoveAll(paths.PkgRoot(name)); err != nil {
		ui.Warn("some files are in use and stay until `gh nab gc`")
	}
	ui.OK("removed " + ui.Bold.Render(name))
	delete(st.State.Pkgs, name)
	delete(st.Cache.Outdated, name)
	return st.Save()
}
