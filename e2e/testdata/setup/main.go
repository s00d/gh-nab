//go:build windows

// A stand-in for a Windows installer built with NSIS: `tool-setup.exe /S`
// installs into %LOCALAPPDATA%\Programs\Tool and registers an uninstaller
// in "Apps & features" (HKCU); `uninstall.exe /S` takes both away.
package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/sys/windows/registry"
)

// The mark nab looks for to tell an NSIS installer from a plain program.
const mark = "Nullsoft Install System (nab test stub)"

// Set with -ldflags -X: tests that run at the same time need their own
// registry entries, or one sees the other's install as already there.
var (
	version = "dev"
	entry   = "NabFixtureTool"
	key     = `Software\Microsoft\Windows\CurrentVersion\Uninstall\` + entry
)

func main() {
	if !slices.Contains(os.Args[1:], "/S") {
		fmt.Fprintln(os.Stderr, mark+": interactive mode is not supported; pass /S")
		os.Exit(2)
	}
	dir := filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "Tool")
	self, err := os.Executable()
	check(err)
	if strings.HasPrefix(strings.ToLower(filepath.Base(self)), "uninstall") {
		// A running exe can't delete itself on Windows: leave uninstall.exe.
		check(os.Remove(filepath.Join(dir, "version.txt")))
		check(registry.DeleteKey(registry.CURRENT_USER, key))
		return
	}
	check(os.MkdirAll(dir, 0o755))
	check(os.WriteFile(filepath.Join(dir, "version.txt"), []byte(version), 0o644))
	uninstaller := filepath.Join(dir, "uninstall.exe")
	check(copyFile(self, uninstaller))
	k, _, err := registry.CreateKey(registry.CURRENT_USER, key, registry.SET_VALUE)
	check(err)
	defer k.Close()
	check(k.SetStringValue("DisplayName", "Nab Fixture Tool"))
	check(k.SetStringValue("DisplayVersion", version))
	check(k.SetStringValue("UninstallString", `"`+uninstaller+`"`))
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

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
