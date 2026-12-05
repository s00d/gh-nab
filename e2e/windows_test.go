//go:build windows

// The README's Windows example, end to end: a release-style setup.exe is run
// silently on install and update, its uninstaller on remove.
package e2e

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

var bin string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "gh-nab-e2e")
	if err != nil {
		panic(err)
	}
	bin = filepath.Join(dir, "gh-nab.exe")
	if out, err := exec.Command("go", "build", "-o", bin, "..").CombinedOutput(); err != nil {
		panic(string(out))
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

const setupManifest = `
bins = []

[install.windows]
url = "SETUP_URL"
run = ["Get-ChildItem \"{prefix}\\*setup.exe\" | % { Start-Process -Wait $_ -ArgumentList '/S' }"]

[hooks.windows]
uninstall = "Start-Process -Wait \"$env:LOCALAPPDATA\\Programs\\Tool\\uninstall.exe\" -ArgumentList '/S'"
`

func TestSetupExeInstallUpdateRemove(t *testing.T) {
	root := filepath.Join(t.TempDir(), "with space")
	repo, local := filepath.Join(root, "tool"), filepath.Join(root, "local")
	for _, d := range []string{repo, local} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	run := func(dir, name string, args ...string) {
		t.Helper()
		c := exec.Command(name, args...)
		c.Dir = dir
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("%s %v: %v\n%s", name, args, err, out)
		}
	}
	nab := func(args ...string) string {
		t.Helper()
		c := exec.Command(bin, args...)
		c.Env = append(os.Environ(), "NAB_HOME="+filepath.Join(root, "nab"), "LOCALAPPDATA="+local, "NO_COLOR=1")
		out, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("gh nab %v: %v\n%s", args, err, out)
		}
		return string(out)
	}
	release := func(version string) {
		t.Helper()
		exe := filepath.Join(root, "tool-"+version+"-setup.exe")
		run(".", "go", "build", "-ldflags", "-X main.version="+version, "-o", exe, "./testdata/setup")
		url := "file:///" + filepath.ToSlash(exe)
		os.WriteFile(filepath.Join(repo, "nab.toml"), []byte(strings.Replace(setupManifest, "SETUP_URL", url, 1)), 0o644)
		run(repo, "git", "add", "-A")
		run(repo, "git", "commit", "-qm", version)
		run(repo, "git", "tag", version)
	}
	installed := func() string {
		b, err := os.ReadFile(filepath.Join(local, "Programs", "Tool", "version.txt"))
		if err != nil {
			return ""
		}
		return string(b)
	}

	run(repo, "git", "init", "-q", "-b", "main")
	run(repo, "git", "config", "user.email", "t@t")
	run(repo, "git", "config", "user.name", "t")
	release("v1.0.0")

	out := nab("add", repo)
	if !strings.Contains(out, "tool v1.0.0 installed") || strings.Contains(out, "not on PATH") {
		t.Fatal(out)
	}
	if got := installed(); got != "v1.0.0" {
		t.Fatalf("setup.exe did not install v1.0.0: %q", got)
	}

	release("v1.1.0")
	nab("up")
	if got := installed(); got != "v1.1.0" {
		t.Fatalf("update did not run the new setup.exe: %q", got)
	}

	nab("rm", "tool")
	if got := installed(); got != "" {
		t.Fatalf("uninstall.exe did not run: %q", got)
	}
}
