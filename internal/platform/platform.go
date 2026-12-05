// Package platform holds everything that differs between macOS, Linux and Windows.
package platform

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const (
	OS   = runtime.GOOS   // darwin, linux, windows
	Arch = runtime.GOARCH // amd64, arm64
	old  = ".nab-old"
)

// Exe is ".exe" on Windows.
var Exe = map[bool]string{true: ".exe", false: ""}[OS == "windows"]

// Keys are the manifest section keys, most specific first.
func Keys() []string { return KeysFor(OS, Arch) }

// KeysFor lists the manifest sections for goos/goarch, most specific first.
func KeysFor(goos, goarch string) []string {
	family := "unix"
	if goos == "windows" {
		family = "windows"
	}
	return []string{goos + "-" + goarch, goos, family, "default"}
}

// Targets are the platforms nab ships for and `check` reports on.
var Targets = [][2]string{
	{"darwin", "arm64"}, {"darwin", "amd64"},
	{"linux", "amd64"}, {"linux", "arm64"},
	{"windows", "amd64"}, {"windows", "arm64"},
}

// Shell runs script through the manifest's shell or the platform default.
func Shell(script, custom string) *exec.Cmd {
	if parts := strings.Fields(custom); len(parts) > 0 {
		return exec.Command(parts[0], append(parts[1:], script)...)
	}
	if OS == "windows" {
		return exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", script)
	}
	return exec.Command("sh", "-c", script)
}

func oldName(dst string) string {
	return filepath.Join(filepath.Dir(dst), "."+filepath.Base(dst)+"."+strconv.FormatInt(time.Now().UnixNano(), 10)+old)
}

// Unlink removes a bin entry; a running Windows exe is moved aside instead.
func Unlink(dst string) {
	if _, err := os.Lstat(dst); err != nil {
		return
	}
	if os.Remove(dst) != nil {
		_ = os.Rename(dst, oldName(dst))
	}
}

// CleanupOld deletes exes moved aside by Link/Unlink once they're not running.
func CleanupOld(bin string) {
	if OS != "windows" {
		return
	}
	entries, _ := os.ReadDir(bin)
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), old) {
			_ = os.Remove(filepath.Join(bin, e.Name()))
		}
	}
}

func MakeExecutable(path string) error {
	if OS == "windows" {
		return nil
	}
	st, err := os.Stat(path)
	if err != nil {
		return err
	}
	return os.Chmod(path, st.Mode()|0o755)
}

// RemoveAll is os.RemoveAll that also clears read-only bits (Go module caches, Windows).
func RemoveAll(path string) error {
	if err := os.RemoveAll(path); err == nil {
		return nil
	}
	_ = filepath.Walk(path, func(p string, info os.FileInfo, err error) error {
		if err == nil {
			_ = os.Chmod(p, info.Mode()|0o700)
		}
		return nil
	})
	return os.RemoveAll(path)
}
