// A stand-in for a Windows installer (NSIS style): `tool-setup.exe /S`
// installs into %LOCALAPPDATA%\Programs\Tool, `uninstall.exe /S` removes it.
package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

var version = "dev"

func main() {
	if !slices.Contains(os.Args[1:], "/S") {
		fmt.Fprintln(os.Stderr, "interactive mode is not supported; pass /S")
		os.Exit(2)
	}
	dir := filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "Tool")
	self, err := os.Executable()
	check(err)
	if strings.HasPrefix(strings.ToLower(filepath.Base(self)), "uninstall") {
		// A running exe can't delete itself on Windows: leave uninstall.exe.
		check(os.Remove(filepath.Join(dir, "version.txt")))
		return
	}
	check(os.MkdirAll(dir, 0o755))
	check(os.WriteFile(filepath.Join(dir, "version.txt"), []byte(version), 0o644))
	check(copyFile(self, filepath.Join(dir, "uninstall.exe")))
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
