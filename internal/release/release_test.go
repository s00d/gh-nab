package release

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/cli/go-gh/v2/pkg/repository"
)

var assets = []Asset{
	{Name: "tool_1.0_checksums.txt"},
	{Name: "tool_1.0_darwin_arm64.tar.gz"},
	{Name: "tool_1.0_darwin_amd64.tar.gz"},
	{Name: "tool_1.0_linux_x86_64.tar.gz"},
	{Name: "tool_1.0_linux_aarch64.tar.gz"},
	{Name: "tool_1.0_linux_amd64.deb"},
	{Name: "tool-1.0-windows-x64.zip"},
	{Name: "tool_1.0_macos_universal"},
	{Name: "Tool-1.0-arm64.dmg"},
}

func TestPick(t *testing.T) {
	cases := map[[2]string]string{
		{"darwin", "arm64"}:  "tool_1.0_darwin_arm64.tar.gz",
		{"darwin", "amd64"}:  "tool_1.0_darwin_amd64.tar.gz",
		{"linux", "amd64"}:   "tool_1.0_linux_x86_64.tar.gz",
		{"linux", "arm64"}:   "tool_1.0_linux_aarch64.tar.gz",
		{"windows", "amd64"}: "tool-1.0-windows-x64.zip",
	}
	for k, want := range cases {
		got, err := Pick(assets, k[0], k[1], "")
		if err != nil || got.Name != want {
			t.Errorf("%v: got %q %v", k, got.Name, err)
		}
	}
	if got, _ := Pick(assets, "darwin", "arm64", "universal"); got.Name != "tool_1.0_macos_universal" {
		t.Error("pattern must win:", got.Name)
	}
	if got, _ := Pick(assets, "darwin", "arm64", `\.dmg$`); got.Name != "Tool-1.0-arm64.dmg" {
		t.Error("an installer is picked when the pattern asks for it:", got.Name)
	}
	if _, err := Pick(assets, "freebsd", "amd64", ""); err == nil {
		t.Error("unknown OS must fail")
	}
}

func TestAssetsWithoutLoginHitsAPIAnonymously(t *testing.T) {
	var gotAuth, gotPath string
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth, gotPath = r.Header.Get("Authorization"), r.URL.Path
		w.Write([]byte(`{"assets":[{"id":7,"name":"tool_linux_amd64.tar.gz","size":3,"url":"x"}]}`))
	}))
	defer srv.Close()
	saved := http.DefaultClient
	http.DefaultClient = srv.Client()
	defer func() { http.DefaultClient = saved }()
	host := strings.TrimPrefix(srv.URL, "https://")
	t.Setenv("GH_CONFIG_DIR", t.TempDir()) // no gh login
	t.Setenv("GH_TOKEN", "")
	t.Setenv("GITHUB_TOKEN", "")
	t.Setenv("GH_ENTERPRISE_TOKEN", "")
	t.Setenv("GITHUB_ENTERPRISE_TOKEN", "")
	assets, err := Assets(repository.Repository{Host: host, Owner: "me", Name: "tool"}, "v1.0.0")
	if err != nil || len(assets) != 1 || assets[0].ID != 7 {
		t.Fatal(assets, err)
	}
	if gotAuth != "" || gotPath != "/api/v3/repos/me/tool/releases/tags/v1.0.0" {
		t.Fatal(gotAuth, gotPath)
	}
}
