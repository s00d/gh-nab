// Package release picks and downloads a GitHub release asset for this
// machine, through gh's own API client (gh auth, GHES hosts, private repos).
package release

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"github.com/cli/go-gh/v2/pkg/api"
	"github.com/cli/go-gh/v2/pkg/auth"
	"github.com/cli/go-gh/v2/pkg/repository"
)

type Asset struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Size        int64  `json:"size"`
	ContentType string `json:"content_type"`
	URL         string `json:"url"` // API URL, needs Accept: application/octet-stream
}

// get requests an API URL with gh's login when there is one; without it,
// anonymously (public repos still work, with GitHub's lower rate limit).
func get(host, u, accept string) (*http.Response, error) {
	c := http.DefaultClient
	if token, _ := auth.TokenForHost(host); token != "" {
		var err error
		if c, err = api.NewHTTPClient(api.ClientOptions{Host: host, AuthToken: token, LogIgnoreEnv: true}); err != nil {
			return nil, err
		}
	}
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", accept)
	req.Header.Set("User-Agent", "gh-nab")
	return c.Do(req)
}

func apiBase(host string) string {
	if host == "github.com" {
		return "https://api.github.com/"
	}
	return "https://" + host + "/api/v3/"
}

// Assets lists the assets of the release tagged tag.
func Assets(repo repository.Repository, tag string) ([]Asset, error) {
	u := fmt.Sprintf("%srepos/%s/%s/releases/tags/%s", apiBase(repo.Host), repo.Owner, repo.Name, url.PathEscape(tag))
	resp, err := get(repo.Host, u, "application/vnd.github+json")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		hint := ""
		if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusForbidden {
			hint = " (private repo or rate limit? run `gh auth login`)"
		}
		return nil, fmt.Errorf("no GitHub release %s in %s/%s: %s%s", tag, repo.Owner, repo.Name, resp.Status, hint)
	}
	var rel struct {
		Assets []Asset `json:"assets"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return nil, fmt.Errorf("bad release data from GitHub: %w", err)
	}
	return rel.Assets, nil
}

// Open starts streaming an asset; the caller closes the body.
func Open(repo repository.Repository, a Asset) (*http.Response, error) {
	u := a.URL
	if u == "" {
		u = fmt.Sprintf("%srepos/%s/%s/releases/assets/%d", apiBase(repo.Host), repo.Owner, repo.Name, a.ID)
	}
	resp, err := get(repo.Host, u, "application/octet-stream")
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("cannot download %s: %s", a.Name, resp.Status)
	}
	return resp, nil
}
