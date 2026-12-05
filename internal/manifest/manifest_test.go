package manifest

import (
	"strings"
	"testing"
)

var keys = []string{"darwin-arm64", "darwin", "unix", "default"}

func TestMostSpecificStepAndMergedHooks(t *testing.T) {
	m, err := Parse(`
[install.default]
run = ["make"]
[install.darwin]
url = "https://x/{tag}.tar.gz"
[hooks.default]
pre_install = "a"
post_install = "b"
[hooks.darwin-arm64]
post_install = "c"
`)
	if err != nil {
		t.Fatal(err)
	}
	if s, _ := m.StepFor(keys); s.URL != "https://x/{tag}.tar.gz" {
		t.Fatal(s)
	}
	if h := m.HooksFor(keys); h.PreInstall != "a" || h.PostInstall != "c" {
		t.Fatal(h)
	}
	if !m.MacOS.Enabled() {
		t.Fatal("fix_sign defaults to true")
	}
	if s, _ := m.StepFor([]string{"linux-amd64", "linux", "unix", "default"}); len(s.Run) != 1 {
		t.Fatal(s)
	}
}

func TestSources(t *testing.T) {
	cases := map[Source]Step{
		FromURL:     {URL: "x", Run: []string{"a"}},
		FromSource:  {Run: []string{"make"}},
		FromRelease: {Asset: "musl", Run: []string{"a"}},
	}
	for want, s := range cases {
		if s.Source() != want {
			t.Error(s, want)
		}
	}
	if s, ok := (&App{}).StepFor(keys); !ok || s.Source() != FromRelease {
		t.Error("empty manifest = release")
	}
	m, _ := Parse("[install.windows]\nrun=[\"x\"]")
	if _, ok := m.StepFor(keys); ok {
		t.Error("only windows section must not match darwin")
	}
}

func TestTemplateParsesAndTyposFail(t *testing.T) {
	if _, err := Parse(Template("tool")); err != nil {
		t.Fatal(err)
	}
	if _, err := Parse("[install.default]\nrn = []"); err == nil {
		t.Fatal("unknown key must fail")
	}
}

func TestExpand(t *testing.T) {
	v := Vars{"tag": "v1", "os": "linux"}
	if got := v.Expand("{tag}-{os}-{nope}"); got != "v1-linux-{nope}" {
		t.Fatal(got)
	}
}

func TestApps(t *testing.T) {
	m, err := Parse(`
[apps.cli]
bins = ["tool"]
[apps.cli.install.default]
asset = "tool-cli"
[apps.server]
name = "tool-server"
[apps.server.install.unix]
run = ["make server"]
`)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := m.Select("", "repo"); err == nil {
		t.Fatal("several apps need a choice")
	} else if e, ok := err.(ErrPickApp); !ok || len(e.Apps) != 2 {
		t.Fatal(err)
	}
	a, name, err := m.Select("server", "repo")
	if err != nil || name != "tool-server" {
		t.Fatal(name, err)
	}
	if s, _ := a.StepFor(keys); s.Source() != FromSource {
		t.Fatal(s)
	}
	if _, name, _ := m.Select("cli", "repo"); name != "cli" {
		t.Fatal(name)
	}
	if _, _, err := m.Select("nope", "repo"); err == nil {
		t.Fatal("unknown app")
	}
	single, _ := Parse("bins = [\"x\"]")
	if _, name, err := single.Select("", "repo"); err != nil || name != "repo" {
		t.Fatal(name, err)
	}
	if _, err := Parse("bins = [\"x\"]\n[apps.a]\n"); err == nil {
		t.Fatal("mixing top-level bins with apps must fail")
	}
}

func TestLint(t *testing.T) {
	good, err := Parse("title = \"T\"\ndescription = \"d\"\n[install.darwin-arm64]\nasset = 'x\\.dmg$'\n[install.unix]\nrun = [\"make\"]\n[hooks.windows]\nuninstall = \"x\"\n")
	if err != nil {
		t.Fatal(err)
	}
	if p := good.Lint(); len(p) != 0 || good.Title != "T" || good.Description != "d" {
		t.Fatal(p, good.Title, good.Description)
	}
	bad, err := Parse("[apps.cli.install.macos-x86_64]\nasset = \"(\"\nurl = \"u\"\n[apps.cli.hooks.mac]\nuninstall = \"x\"\n[apps.gui.install.default]\nrun = [\" \"]\nrequires = [\"go >=\"]\n")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		`[apps.cli.install.macos-x86_64]: unknown platform, did you mean "darwin-amd64"?`,
		"[apps.cli.install.macos-x86_64] asset is not a regexp",
		"[apps.cli.install.macos-x86_64]: url is set, so asset is ignored",
		`[apps.cli.hooks.mac]: unknown platform, did you mean "darwin"?`,
		`[apps.gui.install.default] requires "go >=": want a tool name`,
		"[apps.gui.install.default] run[0] is empty",
	}
	got := bad.Lint()
	if len(got) != len(want) {
		t.Fatalf("got %q", got)
	}
	for i, w := range want {
		if !strings.HasPrefix(got[i], w) {
			t.Errorf("%d: got %q, want %q", i, got[i], w)
		}
	}
}
