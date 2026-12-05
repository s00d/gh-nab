//go:build windows

package platform

import (
	"io"
	"os"
	"path/filepath"
)

// Link puts src at dst: a hard link (no admin rights needed), a copy as
// fallback. A running exe can't be replaced but can be renamed, so the old
// one moves aside first and CleanupOld deletes it later.
func Link(src, dst string) error {
	tmp := filepath.Join(filepath.Dir(dst), "."+filepath.Base(dst)+".nab-tmp")
	_ = os.Remove(tmp)
	if os.Link(src, tmp) != nil {
		if err := copyFile(src, tmp); err != nil {
			return err
		}
	}
	if _, err := os.Lstat(dst); err == nil {
		if err := os.Rename(dst, oldName(dst)); err != nil {
			return err
		}
	}
	return os.Rename(tmp, dst)
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
