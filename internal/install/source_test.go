package install

import (
	"path/filepath"
	"testing"

	"github.com/cli/go-gh/v2/pkg/repository"
)

func TestParseSource(t *testing.T) {
	t.Setenv("GH_HOST", "github.com")
	gh := func(s string) string { return "https://github.com/" + s + ".git" }
	cases := []struct{ in, url, spec string }{
		{"me/tool", gh("me/tool"), ""},
		{"me/tool@v1.2", gh("me/tool"), "v1.2"},
		{"me/tool@feature/x", gh("me/tool"), "feature/x"},
		{"ghe.corp/me/tool@beta", "https://ghe.corp/me/tool.git", "beta"},
		{"git@github.com:me/tool.git", "git@github.com:me/tool.git", ""},
		{"git@github.com:me/tool.git@beta", "git@github.com:me/tool.git", "beta"},
		{"https://u@host.xyz/me/t", "https://u@host.xyz/me/t", ""},
		{"file:///tmp/r@dev", "file:///tmp/r", "dev"},
		{"/abs/repo", "/abs/repo", ""},
		{"/abs/repo@dev", "/abs/repo", "dev"},
	}
	for _, c := range cases {
		if u, s := ParseSource(c.in); u != c.url || s != c.spec {
			t.Errorf("%s: got %s %q", c.in, u, s)
		}
	}
}

func TestRelativeLocalRepoBecomesAbsolute(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	if u, spec := ParseSource("./tool@v1"); u != filepath.Join(dir, "tool") || spec != "v1" {
		t.Fatal(u, spec)
	}
}

func TestNames(t *testing.T) {
	for in, want := range map[string]string{
		"https://github.com/me/tool.git": "tool",
		"git@github.com:me/tool":         "tool",
		"file:///tmp/x/repo/":            "repo",
	} {
		if got := RepoName(in); got != want {
			t.Errorf("%s: %s", in, got)
		}
	}
	want := repository.Repository{Host: "github.com", Owner: "me", Name: "tool"}
	for _, in := range []string{"https://github.com/me/tool.git", "git@github.com:me/tool"} {
		if got, ok := GitHub(in); !ok || got != want {
			t.Errorf("%s: %+v", in, got)
		}
	}
	if _, ok := GitHub("file:///tmp/x/repo"); ok {
		t.Error("file:// is not GitHub")
	}
}
