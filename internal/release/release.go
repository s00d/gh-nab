// Package release picks and downloads a GitHub release asset for this
// machine, through gh's own API client (gh auth, GHES hosts, private repos).
// Asset scoring follows the same idea as k1LoW/gh-setup: os, arch, then format.
package release

import (
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"

	"github.com/cli/go-gh/v2/pkg/api"
	"github.com/cli/go-gh/v2/pkg/repository"
)

type Asset struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Size        int64  `json:"size"`
	ContentType string `json:"content_type"`
	URL         string `json:"url"` // API URL, needs Accept: application/octet-stream
}

var (
	osWords = map[string][]string{
		"darwin":  {"darwin", "macos", "mac", "apple", "osx"},
		"linux":   {"linux"},
		"windows": {"windows", "win64", "win"},
	}
	archWords = map[string][]string{
		"amd64": {"amd64", "x86_64", "x64", "x86-64"},
		"arm64": {"arm64", "aarch64"},
	}
	// Assets that are never the program itself.
	skip = regexp.MustCompile(`(?i)(\.sha\d*|\.sig|\.asc|\.pem|\.sbom|\.json|\.txt|checksums?|\.deb|\.rpm|\.apk|\.msi|\.pkg|\.dmg|\.appimage)$`)
)

func words(dict map[string][]string, key string) *regexp.Regexp {
	return regexp.MustCompile(`(?i)(^|[^a-z0-9])(` + strings.Join(dict[key], "|") + `)([^a-z0-9]|$)`)
}

// Pick chooses the best asset for goos/goarch; match (a regexp) wins if given.
func Pick(assets []Asset, goos, goarch, match string) (Asset, error) {
	var m *regexp.Regexp
	if match != "" {
		var err error
		if m, err = regexp.Compile(match); err != nil {
			return Asset{}, fmt.Errorf("bad asset pattern %q: %w", match, err)
		}
	}
	osRe, archRe := words(osWords, goos), words(archWords, goarch)
	type scored struct {
		a     Asset
		score int
	}
	var list []scored
	for _, a := range assets {
		if skip.MatchString(a.Name) || (m != nil && !m.MatchString(a.Name)) {
			continue
		}
		s := 0
		if osRe.MatchString(a.Name) {
			s += 8
		}
		if archRe.MatchString(a.Name) {
			s += 4
		}
		if goos == "windows" && strings.HasSuffix(strings.ToLower(a.Name), ".zip") || strings.HasSuffix(a.Name, ".tar.gz") || strings.HasSuffix(a.Name, ".tgz") {
			s++
		}
		list = append(list, scored{a, s})
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].score > list[j].score })
	// Without a pattern the asset must at least name our OS.
	if len(list) == 0 || (m == nil && list[0].score < 8) {
		names := make([]string, len(assets))
		for i, a := range assets {
			names[i] = a.Name
		}
		return Asset{}, fmt.Errorf("no release asset for %s/%s among: %s (set `asset = \"regexp\"` in nab.toml)", goos, goarch, strings.Join(names, ", "))
	}
	return list[0].a, nil
}

func client(host string, headers map[string]string) (*http.Client, error) {
	return api.NewHTTPClient(api.ClientOptions{Host: host, Headers: headers, LogIgnoreEnv: true})
}

func apiBase(host string) string {
	if host == "github.com" {
		return "https://api.github.com/"
	}
	return "https://" + host + "/api/v3/"
}

// Assets lists the assets of the release tagged tag.
func Assets(repo repository.Repository, tag string) ([]Asset, error) {
	rc, err := api.NewRESTClient(api.ClientOptions{Host: repo.Host, LogIgnoreEnv: true})
	if err != nil {
		return nil, err
	}
	var rel struct {
		Assets []Asset `json:"assets"`
	}
	path := fmt.Sprintf("repos/%s/%s/releases/tags/%s", repo.Owner, repo.Name, url.PathEscape(tag))
	if err := rc.Get(path, &rel); err != nil {
		return nil, fmt.Errorf("no GitHub release %s in %s/%s: %w", tag, repo.Owner, repo.Name, err)
	}
	return rel.Assets, nil
}

// Open starts streaming an asset; the caller closes the body.
func Open(repo repository.Repository, a Asset) (*http.Response, error) {
	c, err := client(repo.Host, map[string]string{"Accept": "application/octet-stream"})
	if err != nil {
		return nil, err
	}
	u := a.URL
	if u == "" {
		u = fmt.Sprintf("%srepos/%s/%s/releases/assets/%d", apiBase(repo.Host), repo.Owner, repo.Name, a.ID)
	}
	resp, err := c.Get(u)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("cannot download %s: %s", a.Name, resp.Status)
	}
	return resp, nil
}
