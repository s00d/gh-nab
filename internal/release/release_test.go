package release

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/cli/go-gh/v2/pkg/repository"
)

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
