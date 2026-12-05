package fetch

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// undmg mounts a disk image read-only and copies its visible top-level
// entries (Foo.app, docs) into dir; the image's /Applications shortcut and
// hidden layout files stay behind.
func undmg(file, dir string) error {
	mnt, err := os.MkdirTemp("", "nab-dmg-")
	if err != nil {
		return err
	}
	defer os.Remove(mnt)
	if out, err := exec.Command("hdiutil", "attach", "-nobrowse", "-readonly", "-noautoopen", "-mountpoint", mnt, file).CombinedOutput(); err != nil {
		return fmt.Errorf("hdiutil attach: %v: %s", err, strings.TrimSpace(string(out)))
	}
	defer exec.Command("hdiutil", "detach", "-force", mnt).Run()
	entries, err := os.ReadDir(mnt)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".") || e.Type()&os.ModeSymlink != 0 {
			continue
		}
		// ditto keeps bundles intact: symlinks, xattrs, code signatures.
		if out, err := exec.Command("ditto", filepath.Join(mnt, e.Name()), filepath.Join(dir, e.Name())).CombinedOutput(); err != nil {
			return fmt.Errorf("ditto %s: %v: %s", e.Name(), err, strings.TrimSpace(string(out)))
		}
	}
	return nil
}
