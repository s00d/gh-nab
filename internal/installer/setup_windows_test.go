package installer

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows/registry"
)

// The real thing on Windows: a stub NSIS installer run through
// Start-Process, its uninstaller found in the registry and run on Remove.
func TestSetupExeForReal(t *testing.T) {
	dir := t.TempDir()
	local, prefix := filepath.Join(dir, "local"), filepath.Join(dir, "with space", "prefix")
	os.MkdirAll(prefix, 0o755)
	t.Setenv("LOCALAPPDATA", local)
	exe := filepath.Join(prefix, "Tool-1.0-setup.exe")
	if out, err := exec.Command("go", "build", "-ldflags", "-X main.version=v1.0 -X main.entry=NabInstallerTest", "-o", exe, "../../e2e/testdata/setup").CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
	t.Cleanup(func() {
		registry.DeleteKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Uninstall\NabInstallerTest`)
	})

	sys := Here()
	got, err := Place(sys, prefix, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Kind != "setup" || len(got[0].IDs) != 1 || got[0].IDs[0] != `HKCU\NabInstallerTest` {
		t.Fatalf("%+v", got)
	}
	version := filepath.Join(local, "Programs", "Tool", "version.txt")
	if b, _ := os.ReadFile(version); string(b) != "v1.0" {
		t.Fatalf("setup did not install: %q", b)
	}
	if _, err := os.Stat(exe); err == nil {
		t.Fatal("the setup.exe is not kept once it ran")
	}
	if err := Remove(sys, got); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(version); err == nil {
		t.Fatal("the uninstaller did not run")
	}
	entries, _ := uninstallEntries()
	if _, ok := entries[`HKCU\NabInstallerTest`]; ok {
		t.Fatal("the uninstaller must remove its registry entry")
	}
}
