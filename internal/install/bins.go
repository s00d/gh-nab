package install

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/s00d/gh-nab/internal/platform"
)

// findBins locates the binaries to link. Each wanted entry is a path inside
// prefix, or a file name searched below it (archives often wrap everything
// into a top-level dir). With no wanted list: a file named like the package,
// else every executable in the tree. An empty list (bins = []) links nothing:
// desktop apps and installers place themselves in hooks.
func findBins(prefix string, wanted []string, name string) ([]string, error) {
	if wanted == nil {
		if p, ok := find(prefix, name); ok {
			return []string{p}, nil
		}
		all := executables(prefix)
		if len(all) == 0 {
			return nil, fmt.Errorf("%w in %s: set bins = [...] in nab.toml", errNoBins, prefix)
		}
		return all, nil
	}
	var out []string
	for _, w := range wanted {
		p, ok := find(prefix, w)
		if !ok {
			return nil, fmt.Errorf("binary %q not found in %s after install", w, prefix)
		}
		out = append(out, p)
	}
	return out, nil
}

func find(prefix, bin string) (string, bool) {
	for _, c := range []string{bin, bin + platform.Exe} {
		if st, err := os.Stat(filepath.Join(prefix, c)); err == nil && st.Mode().IsRegular() {
			return filepath.Join(prefix, c), true
		}
	}
	base := filepath.Base(bin)
	var found string
	_ = filepath.WalkDir(prefix, func(p string, d fs.DirEntry, err error) error {
		if err != nil || found != "" {
			return fs.SkipAll
		}
		if !d.IsDir() && (d.Name() == base || d.Name() == base+platform.Exe) {
			found = p
		}
		return nil
	})
	return found, found != ""
}

var libExt = []string{".so", ".dylib", ".a", ".dll", ".lib", ".sh", ".bat", ".ps1"}

func executables(prefix string) []string {
	var out []string
	_ = filepath.WalkDir(prefix, func(p string, d fs.DirEntry, err error) error {
		if err != nil || strings.HasPrefix(d.Name(), ".") {
			return nil
		}
		if d.IsDir() {
			if strings.HasSuffix(strings.ToLower(d.Name()), ".app") {
				return filepath.SkipDir // a macOS bundle runs as a whole, not via bin/
			}
			return nil
		}
		lower := strings.ToLower(d.Name())
		for _, e := range libExt {
			if strings.HasSuffix(lower, e) || strings.Contains(lower, ".so.") {
				return nil
			}
		}
		if platform.OS == "windows" {
			if strings.HasSuffix(lower, ".exe") {
				out = append(out, p)
			}
			return nil
		}
		if info, err := d.Info(); err == nil && info.Mode().IsRegular() && info.Mode()&0o111 != 0 {
			out = append(out, p)
		}
		return nil
	})
	return out
}
