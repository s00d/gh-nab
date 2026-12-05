package install

import (
	"os"
	"path/filepath"
	"slices"

	"github.com/s00d/gh-nab/internal/platform"
	"github.com/s00d/gh-nab/internal/resolve"
	"github.com/s00d/gh-nab/internal/store"
)

func targetOf(p store.Pkg) resolve.Target { return resolve.Target{Label: p.Version, SHA: p.SHA} }

// GC deletes old versions, leftovers of removed packages and unused repo caches.
// Returns how many dirs it removed.
func GC(st *store.Store) int {
	paths, removed := st.Paths, 0
	roots, _ := os.ReadDir(paths.Pkgs())
	for _, root := range roots {
		name := root.Name()
		pkg, installed := st.State.Pkgs[name]
		keep := ""
		if installed {
			keep = paths.Prefix(name, pkg.SHA)
		}
		dirs, _ := os.ReadDir(filepath.Join(paths.Pkgs(), name))
		for _, d := range dirs {
			if p := filepath.Join(paths.Pkgs(), name, d.Name()); p != keep && platform.RemoveAll(p) == nil {
				removed++
			}
		}
		if !installed {
			_ = os.Remove(filepath.Join(paths.Pkgs(), name))
		}
	}
	var used []string
	for _, p := range st.State.Pkgs {
		used = append(used, store.RepoDirName(p.URL))
	}
	repos, _ := os.ReadDir(paths.Repos())
	for _, r := range repos {
		if !slices.Contains(used, r.Name()) && platform.RemoveAll(filepath.Join(paths.Repos(), r.Name())) == nil {
			removed++
		}
	}
	_ = platform.RemoveAll(filepath.Join(paths.Home, "build"))
	return removed
}
