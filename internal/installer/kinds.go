package installer

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/s00d/gh-nab/internal/store"
)

// placeApp copies a bundle into the apps dir (ditto keeps symlinks, xattrs
// and signatures) and drops it from the prefix, so it isn't stored twice.
func placeApp(sys System, src string) (store.Receipt, error) {
	dest := filepath.Join(sys.Apps, filepath.Base(src))
	if err := os.MkdirAll(sys.Apps, 0o755); err != nil {
		return store.Receipt{}, err
	}
	if err := os.RemoveAll(dest); err != nil {
		return store.Receipt{}, fmt.Errorf("cannot replace %s: %w", dest, err)
	}
	if err := sys.Run.Run("ditto", src, dest); err != nil {
		return store.Receipt{}, err
	}
	_ = os.RemoveAll(src)
	return store.Receipt{Kind: "app", Paths: []string{dest}}, nil
}

func pkgIDs(sys System) (map[string]bool, error) {
	out, err := sys.Run.Output("pkgutil", "--pkgs")
	ids := map[string]bool{}
	for _, l := range strings.Fields(out) {
		ids[l] = true
	}
	return ids, err
}

// placePkg runs the macOS installer; the receipt holds the package ids it
// registered (on an update they exist already: the old ones are kept).
func placePkg(sys System, file string, old []store.Receipt) (store.Receipt, error) {
	before, err := pkgIDs(sys)
	if err != nil {
		return store.Receipt{}, err
	}
	if err := sys.priv("installer", "-pkg", file, "-target", "/"); err != nil {
		return store.Receipt{}, err
	}
	after, _ := pkgIDs(sys)
	r := store.Receipt{Kind: "pkg", IDs: newKeys(before, after)}
	if len(r.IDs) == 0 {
		if prev, ok := oldReceipt(old, "pkg"); ok {
			r.IDs = prev.IDs
		}
	}
	_ = os.Remove(file)
	return r, nil
}

// removePkg (pkgutil paths are POSIX: path, not filepath) deletes the files a package installed (macOS has no package
// uninstaller), its bundles whole, then forgets the package.
func removePkg(sys System, r store.Receipt) error {
	for _, id := range r.IDs {
		info, err := sys.Run.Output("pkgutil", "--pkg-info", id)
		if err != nil {
			continue // already gone
		}
		root := "/"
		for _, l := range strings.Split(info, "\n") {
			if v, ok := strings.CutPrefix(l, "volume: "); ok {
				root = path.Join(v, root)
			}
		}
		for _, l := range strings.Split(info, "\n") {
			if v, ok := strings.CutPrefix(l, "location: "); ok {
				root = path.Join(root, v)
			}
		}
		var paths []string
		files, _ := sys.Run.Output("pkgutil", "--only-files", "--files", id)
		for _, f := range strings.Split(strings.TrimSpace(files), "\n") {
			if f != "" && !strings.Contains(f, ".app/") {
				paths = append(paths, path.Join(root, f))
			}
		}
		dirs, _ := sys.Run.Output("pkgutil", "--only-dirs", "--files", id)
		for _, d := range strings.Split(strings.TrimSpace(dirs), "\n") {
			if strings.HasSuffix(d, ".app") && !strings.Contains(d, ".app/") {
				paths = append(paths, path.Join(root, d))
			}
		}
		for len(paths) > 0 {
			n := min(len(paths), 200)
			if err := sys.priv("rm", append([]string{"-rf"}, paths[:n]...)...); err != nil {
				return err
			}
			paths = paths[n:]
		}
		if err := sys.priv("pkgutil", "--forget", id); err != nil {
			return err
		}
	}
	return nil
}

// placeMSI installs with basic UI (it may ask for elevation); the .msi stays
// in the prefix, msiexec needs it to uninstall.
func placeMSI(sys System, file string) (store.Receipt, error) {
	if err := sys.Run.Run("msiexec", "/i", file, "/passive", "/norestart"); err != nil {
		return store.Receipt{}, err
	}
	return store.Receipt{Kind: "msi", Paths: []string{file}}, nil
}

func removeMSI(sys System, r store.Receipt) error {
	for _, p := range r.Paths {
		if err := sys.Run.Run("msiexec", "/x", p, "/passive", "/norestart"); err != nil {
			return err
		}
	}
	return nil
}

// Setup flavors and their silent switches: install, then uninstall.
var flavors = map[string][2]string{
	"nsis":     {"/S", "/S"},
	"inno":     {"/VERYSILENT /SUPPRESSMSGBOXES /NORESTART /SP-", "/VERYSILENT /SUPPRESSMSGBOXES /NORESTART"},
	"squirrel": {"--silent", "-s"},
	"burn":     {"/quiet /norestart", "/quiet /norestart"},
}

// flavorOf tells which installer built a setup.exe from marks in its stub;
// "" for a plain program.
func flavorOf(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	head, _ := io.ReadAll(io.LimitReader(f, 8<<20))
	switch {
	case bytes.Contains(head, []byte("Nullsoft Install System")), bytes.Contains(head, []byte("NullsoftInst")):
		return "nsis"
	case bytes.Contains(head, []byte("Inno Setup")):
		return "inno"
	case bytes.Contains(head, []byte(".wixburn")):
		return "burn"
	case bytes.Contains(head, []byte("SquirrelSetup")), bytes.Contains(head, []byte("Squirrel.Windows")):
		return "squirrel"
	}
	return ""
}

// placeSetup runs a setup.exe silently and finds its entry in "Apps &
// features" to uninstall it later.
func placeSetup(sys System, file string, old []store.Receipt) (store.Receipt, error) {
	flavor := flavorOf(file)
	var before map[string]Entry
	if sys.Uninstalls != nil {
		before, _ = sys.Uninstalls()
	}
	if err := sys.Run.Start(file, flavors[flavor][0]); err != nil {
		return store.Receipt{}, err
	}
	r := store.Receipt{Kind: "setup"}
	if sys.Uninstalls != nil {
		after, _ := sys.Uninstalls()
		for _, k := range newKeys(before, after) {
			e := after[k]
			r.IDs = append(r.IDs, k)
			if r.Uninstall == "" {
				r.Uninstall = e.QuietUninstall
				if r.Uninstall == "" && e.Uninstall != "" {
					r.Uninstall = e.Uninstall + " " + flavors[flavor][1]
				}
			}
		}
	}
	if len(r.IDs) == 0 {
		if prev, ok := oldReceipt(old, "setup"); ok {
			r = prev // an update: same entry as before
		}
	}
	_ = os.Remove(file)
	return r, nil
}

func removeSetup(sys System, r store.Receipt) error {
	if r.Uninstall == "" {
		return fmt.Errorf("its installer registered no uninstaller; remove it in Settings > Apps")
	}
	exe, args := splitCommand(r.Uninstall)
	return sys.Run.Start(exe, args)
}

// splitCommand splits a Windows command line into the program and the rest.
func splitCommand(line string) (exe, args string) {
	line = strings.TrimSpace(line)
	if rest, ok := strings.CutPrefix(line, `"`); ok {
		if i := strings.Index(rest, `"`); i >= 0 {
			return rest[:i], strings.TrimSpace(rest[i+1:])
		}
	}
	exe, args, _ = strings.Cut(line, " ")
	return exe, strings.TrimSpace(args)
}

func placeDeb(sys System, file string) (store.Receipt, error) {
	name, err := sys.Run.Output("dpkg-deb", "-f", file, "Package")
	if err != nil {
		return store.Receipt{}, err
	}
	if sys.Has("apt-get") {
		err = sys.priv("apt-get", "install", "-y", file) // resolves dependencies
	} else {
		err = sys.priv("dpkg", "-i", file)
	}
	if err != nil {
		return store.Receipt{}, err
	}
	_ = os.Remove(file)
	return store.Receipt{Kind: "deb", IDs: []string{strings.TrimSpace(name)}}, nil
}

func removeDeb(sys System, r store.Receipt) error {
	for _, n := range r.IDs {
		var err error
		if sys.Has("apt-get") {
			err = sys.priv("apt-get", "remove", "-y", n)
		} else {
			err = sys.priv("dpkg", "-r", n)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func placeRPM(sys System, file string) (store.Receipt, error) {
	name, err := sys.Run.Output("rpm", "-qp", "--qf", "%{NAME}", file)
	if err != nil {
		return store.Receipt{}, err
	}
	switch {
	case sys.Has("dnf"):
		err = sys.priv("dnf", "install", "-y", file)
	case sys.Has("zypper"):
		err = sys.priv("zypper", "--non-interactive", "install", file)
	default:
		err = sys.priv("rpm", "-U", "--replacepkgs", file)
	}
	if err != nil {
		return store.Receipt{}, err
	}
	_ = os.Remove(file)
	return store.Receipt{Kind: "rpm", IDs: []string{strings.TrimSpace(name)}}, nil
}

func removeRPM(sys System, r store.Receipt) error {
	for _, n := range r.IDs {
		var err error
		switch {
		case sys.Has("dnf"):
			err = sys.priv("dnf", "remove", "-y", n)
		case sys.Has("zypper"):
			err = sys.priv("zypper", "--non-interactive", "remove", n)
		default:
			err = sys.priv("rpm", "-e", n)
		}
		if err != nil {
			return err
		}
	}
	return nil
}
