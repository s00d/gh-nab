//go:build !windows

package platform

import (
	"os"
	"path/filepath"
)

// Link points dst at src atomically: symlink to a temp name, then rename over.
func Link(src, dst string) error {
	tmp := filepath.Join(filepath.Dir(dst), "."+filepath.Base(dst)+".nab-tmp")
	_ = os.Remove(tmp)
	if err := os.Symlink(src, tmp); err != nil {
		return err
	}
	return os.Rename(tmp, dst)
}
