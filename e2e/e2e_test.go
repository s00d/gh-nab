//go:build !windows

// End-to-end: the real gh-nab binary against local git repos (file://), no network.
package e2e

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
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
	bin = filepath.Join(dir, "gh-nab")
	if out, err := exec.Command("go", "build", "-o", bin, "..").CombinedOutput(); err != nil {
		panic(string(out))
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

type env struct {
	t    *testing.T
	root string // contains a space on purpose: paths with spaces must work
	home string
}

func setup(t *testing.T) *env {
	root := filepath.Join(t.TempDir(), "with space")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	return &env{t: t, root: root, home: filepath.Join(root, "nab")}
}

func (e *env) sh(dir, script string) string {
	e.t.Helper()
	c := exec.Command("sh", "-c", script)
	c.Dir = dir
	out, err := c.CombinedOutput()
	if err != nil {
		e.t.Fatalf("%s: %v\n%s", script, err, out)
	}
	return strings.TrimSpace(string(out))
}

// repo creates a git repo with nab.toml (skipped when manifest is empty).
func (e *env) repo(name, manifest string) (dir, url string) {
	dir = filepath.Join(e.root, name)
	os.MkdirAll(dir, 0o755)
	e.sh(dir, "git init -q -b main && git config user.email t@t && git config user.name t")
	e.commit(dir, manifest)
	return dir, "file://" + dir
}

func (e *env) commit(dir, manifest string) string {
	if manifest != "" {
		os.WriteFile(filepath.Join(dir, "nab.toml"), []byte(manifest), 0o644)
	}
	return e.sh(dir, "git add -A && git commit -q --allow-empty -m c && git rev-parse HEAD")
}

func (e *env) nab(args ...string) (string, error) {
	c := exec.Command(bin, args...)
	c.Env = append(os.Environ(), "NAB_HOME="+e.home, "HOME="+e.root, "NO_COLOR=1", "SHELL=/bin/zsh")
	out, err := c.CombinedOutput()
	return string(out), err
}

func (e *env) ok(args ...string) string {
	e.t.Helper()
	out, err := e.nab(args...)
	if err != nil {
		e.t.Fatalf("gh nab %v failed: %v\n%s", args, err, out)
	}
	return out
}

func (e *env) fail(args ...string) string {
	e.t.Helper()
	out, err := e.nab(args...)
	if err == nil {
		e.t.Fatalf("gh nab %v should fail:\n%s", args, out)
	}
	return out
}

func (e *env) run(prog string) string {
	e.t.Helper()
	out, err := exec.Command(filepath.Join(e.home, "bin", prog)).CombinedOutput()
	if err != nil {
		e.t.Fatalf("%s: %v %s", prog, err, out)
	}
	return strings.TrimSpace(string(out))
}

func contains(t *testing.T, s, sub string) {
	t.Helper()
	if !strings.Contains(s, sub) {
		t.Fatalf("want %q in:\n%s", sub, s)
	}
}

func exists(p string) bool { _, err := os.Stat(p); return err == nil }

const hello = `
bins = ["hello"]
[install.unix]
run = [
  "test -f nab.toml",
  "mkdir -p \"{prefix}/bin\"",
  "printf '#!/bin/sh\\necho hello {tag}\\n' > \"{prefix}/bin/hello\"",
]
[hooks.default]
pre_install = "touch \"{prefix}/pre\""
post_install = "touch \"{prefix}/post\""
uninstall = "touch \"{home}/uninstalled\""
`

func TestSourceBuildTagsPinUnpinGCRemove(t *testing.T) {
	e := setup(t)
	repo, url := e.repo("hello", hello)
	e.sh(repo, "git tag v0.1.0")

	contains(t, e.ok("add", url), "hello v0.1.0 installed")
	if got := e.run("hello"); got != "hello v0.1.0" {
		t.Fatal(got)
	}
	sha := e.sh(repo, "git rev-parse HEAD")
	prefix := filepath.Join(e.home, "pkgs", "hello", sha[:12])
	if !exists(filepath.Join(prefix, "pre")) || !exists(filepath.Join(prefix, "post")) {
		t.Fatal("hooks did not run")
	}
	contains(t, e.ok("i", url), "is up to date")

	e.commit(repo, hello+"\n# 2")
	e.sh(repo, "git tag v0.2.0 && git tag v0.3.0-rc.1")
	contains(t, e.ok("ls"), "hello\tv0.1.0\tlatest\tfalse\t\n") // nothing known until checked by hand
	contains(t, e.ok("o"), "hello\tv0.1.0\tv0.2.0")
	cache, _ := os.ReadFile(filepath.Join(e.home, "cache.toml"))
	contains(t, string(cache), `hello = "v0.2.0"`)
	contains(t, e.ok("ls"), "v0.2.0")

	e.ok("up")
	if got := e.run("hello"); got != "hello v0.2.0" {
		t.Fatal(got)
	}

	e.ok("p", "hello", "v0.1.0")
	if got := e.run("hello"); got != "hello v0.1.0" {
		t.Fatal(got)
	}
	e.commit(repo, hello+"\n# 4")
	e.sh(repo, "git tag v0.4.0")
	contains(t, e.ok("u"), "everything is up to date")
	if got := e.run("hello"); got != "hello v0.1.0" {
		t.Fatal("pinned must stay:", got)
	}
	contains(t, e.ok("ls"), "true")

	contains(t, e.ok("unpin", "hello"), "follows latest")
	e.ok("up", "hello")
	if got := e.run("hello"); got != "hello v0.4.0" {
		t.Fatal(got)
	}

	if out := e.ok("gc"); strings.Contains(out, "removed 0") {
		t.Fatal(out)
	}
	if dirs, _ := os.ReadDir(filepath.Join(e.home, "pkgs", "hello")); len(dirs) != 1 {
		t.Fatal("gc must keep only the current version", dirs)
	}

	e.ok("rm", "hello")
	if exists(filepath.Join(e.home, "bin", "hello")) || !exists(filepath.Join(e.home, "uninstalled")) || exists(filepath.Join(e.home, "pkgs", "hello")) {
		t.Fatal("remove incomplete")
	}
	contains(t, e.ok("ls"), "nothing installed")
}

func tarball(t *testing.T, path, prog, text string) {
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	gz := gzip.NewWriter(f)
	tw := tar.NewWriter(gz)
	script := fmt.Sprintf("#!/bin/sh\necho %s\n", text)
	tw.WriteHeader(&tar.Header{Name: prog + "-dir/" + prog, Mode: 0o644, Size: int64(len(script))}) // nab must chmod
	tw.Write([]byte(script))
	tw.Close()
	gz.Close()
	f.Close()
}

func TestBranchURLAssetFailedUpdateKeepsOld(t *testing.T) {
	e := setup(t)
	assets := filepath.Join(e.root, "assets")
	os.MkdirAll(assets, 0o755)
	tarball(t, filepath.Join(assets, "tool-1.tar.gz"), "tool", "tool one")
	tarball(t, filepath.Join(assets, "tool-2.tar.gz"), "tool", "tool two")
	manifest := func(n int, post string) string {
		return fmt.Sprintf("bins = [\"tool\"]\n[install.default]\nurl = \"file://%s/tool-%d.tar.gz\"\n[hooks.default]\npost_install = %q\n", assets, n, post)
	}
	repo, url := e.repo("tool", manifest(1, "true"))
	e.sh(repo, "git tag v9.9.9 && git checkout -q -b dev")
	sha := e.commit(repo, manifest(1, "true"))

	contains(t, e.ok("add", url+"@dev"), "tool dev@"+sha[:7]+" installed")
	if got := e.run("tool"); got != "tool one" {
		t.Fatal(got)
	}
	contains(t, e.ok("info", "tool"), "branch:dev")

	e.commit(repo, manifest(2, "true"))
	e.ok("up")
	if got := e.run("tool"); got != "tool two" {
		t.Fatal(got)
	}

	bad := e.commit(repo, manifest(1, "exit 3"))
	contains(t, e.fail("up"), "post_install failed")
	if got := e.run("tool"); got != "tool two" {
		t.Fatal("old version must stay live:", got)
	}
	if exists(filepath.Join(e.home, "pkgs", "tool", bad[:12])) {
		t.Fatal("failed build dir must be removed")
	}
}

const twoApps = `
[apps.alpha.install.unix]
run = ["printf '#!/bin/sh\\necho alpha\\n' > \"{prefix}/alpha\""]
[apps.beta]
name = "beta-tool"
bins = ["beta"]
[apps.beta.install.unix]
run = ["printf '#!/bin/sh\\necho beta\\n' > \"{prefix}/beta\""]
`

func TestMultiAppRepoInstallsOnlyChosen(t *testing.T) {
	e := setup(t)
	repo, url := e.repo("suite", twoApps)
	e.sh(repo, "git tag v1.0.0")

	contains(t, e.fail("add", url), "pick with -a: alpha, beta")
	contains(t, e.ok("add", url, "-a", "beta"), "beta-tool v1.0.0 installed")
	if got := e.run("beta"); got != "beta" {
		t.Fatal(got)
	}
	if exists(filepath.Join(e.home, "bin", "alpha")) {
		t.Fatal("alpha was not chosen")
	}
	e.ok("add", url, "-a", "alpha")
	if got := e.run("alpha"); got != "alpha" {
		t.Fatal(got)
	}
	contains(t, e.ok("info", "beta-tool"), "beta")

	e.commit(repo, twoApps+"\n# 2")
	e.sh(repo, "git tag v1.1.0")
	out := e.ok("up")
	contains(t, out, "alpha v1.1.0 installed")
	contains(t, out, "beta-tool v1.1.0 installed")
	contains(t, e.fail("add", url, "-a", "gamma"), `no app "gamma"`)
}

// A desktop app: nothing linked into bin/, hooks place it and take it away.
const desktop = `
bins = []
[install.unix]
run = ["mkdir -p \"{prefix}/Tool.app\"", "echo {tag} > \"{prefix}/Tool.app/version\""]
[hooks.default]
post_install = "rm -rf \"{home}/../Applications/Tool.app\" && mkdir -p \"{home}/../Applications\" && cp -R \"{prefix}/Tool.app\" \"{home}/../Applications/\""
uninstall = "rm -rf \"{home}/../Applications/Tool.app\""
`

func TestDesktopAppWithoutBins(t *testing.T) {
	e := setup(t)
	repo, url := e.repo("tool", desktop)
	e.sh(repo, "git tag v1.0.0")
	app := filepath.Join(e.root, "Applications", "Tool.app", "version")

	out := e.ok("add", url)
	contains(t, out, "tool v1.0.0 installed")
	if strings.Contains(out, "linked") || strings.Contains(out, "PATH") {
		t.Fatal("nothing must be linked:\n" + out)
	}
	if got := e.sh(e.root, "cat \""+app+"\""); got != "v1.0.0" {
		t.Fatal(got)
	}
	e.commit(repo, desktop+"\n# 2")
	e.sh(repo, "git tag v1.1.0")
	e.ok("up")
	if got := e.sh(e.root, "cat \""+app+"\""); got != "v1.1.0" {
		t.Fatal(got)
	}
	e.ok("rm", "tool")
	if exists(app) {
		t.Fatal("uninstall hook must remove the app")
	}
}

func TestCheckManifest(t *testing.T) {
	e := setup(t)
	dir, url := e.repo("tool", "title = \"Tool\"\ndescription = \"Does things\"\n"+desktop)
	e.sh(dir, "git tag v1.0.0")

	out := e.ok("check", dir)
	contains(t, out, "Tool")
	contains(t, out, "Does things")
	contains(t, out, "none: hooks place the app")
	contains(t, out, "nab.toml is valid")
	contains(t, e.ok("c", url+"@v1.0.0"), "v1.0.0")

	e.ok("add", url)
	contains(t, e.ok("info", "tool"), "Does things")

	os.WriteFile(filepath.Join(dir, "nab.toml"), []byte("[install.macos]\nrun = [\"make\"]\n"), 0o644)
	out = e.fail("check", dir)
	contains(t, out, `did you mean "darwin"?`)
	contains(t, out, "1 problem in nab.toml")
	contains(t, e.fail("check", e.root), "no nab.toml in")
}

// post_download sees the file under its own name before anything is
// installed; a failing check stops the update and keeps the old version.
func TestPostDownloadCanStopTheInstall(t *testing.T) {
	e := setup(t)
	manifest := func(v, text string) string {
		file := filepath.Join(e.root, "tool-"+v)
		os.WriteFile(file, []byte("#!/bin/sh\necho "+text+"\n"), 0o644)
		return "[install.unix]\nurl = \"file://" + file + "\"\n" +
			"[hooks.default]\npost_download = \"test -f '{asset}' && test '{asset}' = tool-" + v + " && grep -q good \\\"{file}\\\"\"\n"
	}
	repo, url := e.repo("tool", manifest("1", "good"))
	e.sh(repo, "git tag v1.0.0")
	out := e.ok("add", url)
	contains(t, out, "post_download passed")
	if got := e.run("tool"); got != "good" {
		t.Fatal(got)
	}

	e.commit(repo, manifest("2", "tampered"))
	e.sh(repo, "git tag v2.0.0")
	contains(t, e.fail("up"), "post_download stopped the install, nothing changed")
	if got := e.run("tool"); got != "good" {
		t.Fatal("the old version must stay:", got)
	}
}

func TestCommitPinAndBinConflict(t *testing.T) {
	e := setup(t)
	repo, url := e.repo("hello", hello)
	first := e.sh(repo, "git rev-parse HEAD")
	e.commit(repo, hello+"\n# newer")

	// Not the tip of any ref: fetched by sha.
	contains(t, e.ok("add", url+"@"+first), "hello "+first[:7]+" installed")
	contains(t, e.ok("info", "hello"), "pinned")

	_, other := e.repo("other", "name = \"other\"\nbins = [\"hello\"]\n[install.unix]\nrun = [\"echo x > \\\"{prefix}/hello\\\"\"]\n")
	contains(t, e.fail("add", other), `"hello" is already provided by "hello"`)
}

func TestNoManifestNeedsGitHubRelease(t *testing.T) {
	e := setup(t)
	dir := filepath.Join(e.root, "plain")
	os.MkdirAll(dir, 0o755)
	e.sh(dir, "git init -q -b main && git config user.email t@t && git config user.name t && echo x > README && git add -A && git commit -qm c")
	contains(t, e.fail("add", "file://"+dir), "no nab.toml")
	_, url := e.repo("winonly", "[install.windows]\nrun = [\"x\"]\n")
	contains(t, e.fail("add", url), "no [install.*] section")
	_, url = e.repo("refs", hello)
	contains(t, e.fail("add", url+"@nope"), "not a tag, branch, commit")
	contains(t, e.fail("rm", "ghost"), "not installed")
}

func TestFirstAddPutsBinOnPath(t *testing.T) {
	e := setup(t)
	repo, url := e.repo("hello", hello)
	e.sh(repo, "git tag v0.1.0")
	out := e.ok("add", url)
	contains(t, out, "to PATH in ~/.zshrc")
	contains(t, out, `export PATH="$HOME/nab/bin:$PATH"`)
	_, url2 := e.repo("hello2", strings.ReplaceAll(hello, "hello", "hello2"))
	out = e.ok("add", url2)
	contains(t, out, "new terminals have it")
	contains(t, out, "this terminal: run")
	rc, _ := os.ReadFile(filepath.Join(e.root, ".zshrc"))
	if n := strings.Count(string(rc), "nab/bin"); n != 1 {
		t.Fatalf("%d lines:\n%s", n, rc)
	}
}

func TestShellInitWritesOnce(t *testing.T) {
	e := setup(t)
	for range 2 {
		c := exec.Command(bin, "shell-init", "-w")
		c.Env = append(os.Environ(), "NAB_HOME="+e.home, "HOME="+e.root, "SHELL=/bin/zsh")
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatal(err, string(out))
		}
	}
	rc, _ := os.ReadFile(filepath.Join(e.root, ".zshrc"))
	if n := strings.Count(string(rc), "nab/bin"); n != 1 {
		t.Fatalf("%d lines:\n%s", n, rc)
	}
}

// requires is checked before anything runs; every missing tool is listed.
func TestRequiresStopsBeforeBuilding(t *testing.T) {
	e := setup(t)
	needs := func(reqs string) string {
		return strings.Replace(hello, "[install.unix]\n", "[install.unix]\nrequires = ["+reqs+"]\n", 1)
	}
	dir, url := e.repo("hello", needs(`"git >= 1", "nab-no-such-tool", "git >= 999"`))
	e.sh(dir, "git tag v0.1.0")
	out := e.fail("add", url)
	contains(t, out, "install these first")
	contains(t, out, "nab-no-such-tool (not found)")
	contains(t, out, "git >= 999 (found ")
	if strings.Contains(out, "git >= 1 ") || strings.Contains(out, "test -f nab.toml") {
		t.Fatalf("only what's missing, and nothing ran:\n%s", out)
	}
	contains(t, e.ok("check", dir), "this machine needs nab-no-such-tool (not found)")

	e.commit(dir, needs(`"git >= 1", "sh"`))
	e.sh(dir, "git tag v0.2.0")
	contains(t, e.ok("add", url), "requires git >= 1, sh")
	if got := e.run("hello"); got != "hello v0.2.0" {
		t.Fatal(got)
	}
}

// `up <name>` updates that one; the others keep waiting.
func TestUpgradeOnlyNamed(t *testing.T) {
	e := setup(t)
	a, urlA := e.repo("hello", hello)
	b, urlB := e.repo("hello2", strings.ReplaceAll(hello, "hello", "hello2"))
	for _, r := range []string{a, b} {
		e.sh(r, "git tag v0.1.0")
	}
	e.ok("add", urlA)
	e.ok("add", urlB)
	for _, r := range []string{a, b} {
		e.commit(r, "")
		e.sh(r, "git tag v0.2.0")
	}
	contains(t, e.ok("up", "hello2"), "checked 1 program, 1 update")
	if got := e.run("hello2"); got != "hello2 v0.2.0" {
		t.Fatal(got)
	}
	if got := e.run("hello"); got != "hello v0.1.0" {
		t.Fatal("not named, not updated:", got)
	}
	contains(t, e.ok("o"), "v0.2.0")
}
