package fetch

import (
	"archive/tar"
	"archive/zip"
	"compress/bzip2"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Unpack extracts file (downloaded as name) into dir by its extension:
// .tar.gz .tgz .tar.bz2 .tbz .tbz2 .tar .zip natively, .tar.xz .txz .tar.zst
// .tzst through the system tar, .dmg on macOS. A single .gz or .bz2 file and
// anything else is one program: it lands in dir as bin (or its own name
// when bin is empty), executable.
func Unpack(file, name, dir, bin string) error {
	lower := strings.ToLower(name)
	has := func(exts ...string) bool {
		for _, e := range exts {
			if strings.HasSuffix(lower, e) {
				return true
			}
		}
		return false
	}
	var err error
	switch {
	case has(".tar.gz", ".tgz"):
		err = withFile(file, func(f *os.File) error {
			gz, err := gzip.NewReader(f)
			if err != nil {
				return err
			}
			return untar(gz, dir)
		})
	case has(".tar.bz2", ".tbz", ".tbz2"):
		err = withFile(file, func(f *os.File) error { return untar(bzip2.NewReader(f), dir) })
	case has(".tar.xz", ".txz", ".tar.zst", ".tzst"):
		if out, terr := exec.Command("tar", "-xf", file, "-C", dir).CombinedOutput(); terr != nil {
			err = fmt.Errorf("tar: %v: %s", terr, strings.TrimSpace(string(out)))
		}
	case has(".tar"):
		err = withFile(file, func(f *os.File) error { return untar(f, dir) })
	case has(".zip"):
		err = unzip(file, dir)
	case has(".dmg"):
		err = undmg(file, dir)
	case has(".gz"):
		err = withFile(file, func(f *os.File) error {
			gz, err := gzip.NewReader(f)
			if err != nil {
				return err
			}
			return writeFile(filepath.Join(dir, single(name, ".gz", bin)), 0o755, gz)
		})
	case has(".bz2"):
		err = withFile(file, func(f *os.File) error {
			return writeFile(filepath.Join(dir, single(name, ".bz2", bin)), 0o755, bzip2.NewReader(f))
		})
	default:
		dest := filepath.Join(dir, single(name, "", bin))
		if err := os.Rename(file, dest); err != nil {
			return err
		}
		return os.Chmod(dest, 0o755)
	}
	if err != nil {
		return fmt.Errorf("cannot unpack %s: %w", name, err)
	}
	return os.Remove(file)
}

// single names a one-file download: bin if given, else its own name without ext.
func single(name, ext, bin string) string {
	if bin != "" {
		return bin
	}
	return name[:len(name)-len(ext)]
}

func withFile(path string, fn func(*os.File) error) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return fn(f)
}

func target(dir, name string) (string, error) {
	if !filepath.IsLocal(name) {
		return "", fmt.Errorf("unsafe path in archive: %s", name)
	}
	return filepath.Join(dir, name), nil
}

func writeFile(path string, mode os.FileMode, r io.Reader) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode&0o777|0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, r); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func untar(r io.Reader, dir string) error {
	tr := tar.NewReader(r)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		path, err := target(dir, h.Name)
		if err != nil {
			return err
		}
		switch h.Typeflag {
		case tar.TypeDir:
			err = os.MkdirAll(path, 0o755)
		case tar.TypeReg:
			err = writeFile(path, os.FileMode(h.Mode), tr)
		case tar.TypeSymlink:
			if err = os.MkdirAll(filepath.Dir(path), 0o755); err == nil {
				err = os.Symlink(h.Linkname, path)
			}
		}
		if err != nil {
			return err
		}
	}
}

func unzip(file, dir string) error {
	zr, err := zip.OpenReader(file)
	if err != nil {
		return err
	}
	defer zr.Close()
	for _, f := range zr.File {
		path, err := target(dir, f.Name)
		if err != nil {
			return err
		}
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(path, 0o755); err != nil {
				return err
			}
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		if f.Mode()&os.ModeSymlink != 0 {
			// macOS .app bundles keep framework symlinks inside zips.
			var link []byte
			if link, err = io.ReadAll(rc); err == nil {
				if err = os.MkdirAll(filepath.Dir(path), 0o755); err == nil {
					err = os.Symlink(string(link), path)
				}
			}
			rc.Close()
			if err != nil {
				return err
			}
			continue
		}
		err = writeFile(path, f.Mode(), rc)
		rc.Close()
		if err != nil {
			return err
		}
	}
	return nil
}
