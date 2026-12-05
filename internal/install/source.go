// Package install runs the install / update / uninstall pipeline.
package install

import (
	"net/url"
	"path/filepath"
	"strings"

	"github.com/cli/go-gh/v2/pkg/repository"
)

// ParseSource splits "owner/repo@ref", "host/owner/repo@ref" or "<git url>@ref"
// into a git URL and the ref spec. Short forms resolve through gh (GH_HOST aware).
func ParseSource(s string) (gitURL, spec string) {
	base := s
	if i := strings.LastIndex(s, "@"); i > 0 && i < len(s)-1 && hasPath(s[:i]) {
		base, spec = s[:i], s[i+1:]
	}
	if strings.Contains(base, "://") || strings.HasPrefix(base, "git@") {
		return base, spec
	}
	if filepath.IsAbs(base) || strings.HasPrefix(base, ".") {
		// A local repo: absolute, so the cached clone (elsewhere) still finds it.
		if abs, err := filepath.Abs(base); err == nil {
			return abs, spec
		}
		return base, spec
	}
	if r, err := repository.Parse(base); err == nil {
		return "https://" + r.Host + "/" + r.Owner + "/" + r.Name + ".git", spec
	}
	return base, spec
}

// hasPath: `git@host:o/r` and `https://user@host/o/r` must not split at their `@`.
func hasPath(left string) bool {
	if _, rest, ok := strings.Cut(left, "://"); ok {
		return strings.Contains(rest, "/")
	}
	return strings.Contains(left, "/")
}

// RepoName is the last path element without .git.
func RepoName(gitURL string) string {
	s := strings.TrimRight(gitURL, "/")
	if i := strings.LastIndexAny(s, "/:\\"); i >= 0 {
		s = s[i+1:]
	}
	return strings.TrimSuffix(s, ".git")
}

// GitHub recognizes https://host/owner/repo(.git) and git@host:owner/repo(.git).
func GitHub(gitURL string) (repository.Repository, bool) {
	var host, path string
	if rest, ok := strings.CutPrefix(gitURL, "git@"); ok {
		host, path, _ = strings.Cut(rest, ":")
	} else if u, err := url.Parse(gitURL); err == nil && u.Scheme == "https" {
		host, path = u.Host, strings.TrimPrefix(u.Path, "/")
	}
	parts := strings.Split(strings.TrimSuffix(strings.TrimRight(path, "/"), ".git"), "/")
	if host == "" || len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return repository.Repository{}, false
	}
	return repository.Repository{Host: host, Owner: parts[0], Name: parts[1]}, true
}
