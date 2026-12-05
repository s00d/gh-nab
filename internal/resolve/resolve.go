// Package resolve picks the commit to install from a repo's refs.
// Pure functions, no IO.
package resolve

import (
	"fmt"
	"sort"
	"strings"

	"github.com/s00d/gh-nab/internal/store"
	"golang.org/x/mod/semver"
)

type Refs struct {
	Head       string
	HeadBranch string
	Branches   map[string]string // name -> sha
	Tags       map[string]string // name -> commit sha (annotated tags peeled)
}

type Target struct {
	Label   string // tag name or branch@sha7
	SHA     string
	RefName string // full ref to fetch; empty for a bare commit
}

// ParseLsRemote parses `git ls-remote --symref <url>`.
func ParseLsRemote(out string) Refs {
	r := Refs{Branches: map[string]string{}, Tags: map[string]string{}}
	peeled := map[string]string{}
	for _, line := range strings.Split(out, "\n") {
		if rest, ok := strings.CutPrefix(line, "ref: "); ok {
			if target, name, _ := strings.Cut(rest, "\t"); name == "HEAD" {
				r.HeadBranch = strings.TrimPrefix(target, "refs/heads/")
			}
			continue
		}
		sha, name, ok := strings.Cut(line, "\t")
		if !ok {
			continue
		}
		switch {
		case name == "HEAD":
			r.Head = sha
		case strings.HasPrefix(name, "refs/heads/"):
			r.Branches[strings.TrimPrefix(name, "refs/heads/")] = sha
		case strings.HasPrefix(name, "refs/tags/"):
			tag := strings.TrimPrefix(name, "refs/tags/")
			if t, ok := strings.CutSuffix(tag, "^{}"); ok {
				peeled[t] = sha
			} else {
				r.Tags[tag] = sha
			}
		}
	}
	for t, sha := range peeled {
		r.Tags[t] = sha
	}
	return r
}

func Short(sha string) string { return sha[:min(7, len(sha))] }

func canonical(tag string) string {
	v := tag
	if !strings.HasPrefix(v, "v") {
		v = "v" + v
	}
	if semver.IsValid(v) {
		return v
	}
	return ""
}

// LatestTag is the highest stable semver tag; prereleases only if nothing is stable.
func LatestTag(r Refs) string {
	var stable, all []string
	for t := range r.Tags {
		if v := canonical(t); v != "" {
			all = append(all, t)
			if semver.Prerelease(v) == "" {
				stable = append(stable, t)
			}
		}
	}
	pick := stable
	if len(pick) == 0 {
		pick = all
	}
	if len(pick) == 0 {
		return ""
	}
	sort.Slice(pick, func(i, j int) bool {
		if c := semver.Compare(canonical(pick[i]), canonical(pick[j])); c != 0 {
			return c < 0
		}
		return pick[i] < pick[j]
	})
	return pick[len(pick)-1]
}

func tagTarget(r Refs, tag string) (Target, bool) {
	sha, ok := r.Tags[tag]
	return Target{Label: tag, SHA: sha, RefName: "refs/tags/" + tag}, ok
}

func branchTarget(r Refs, b string) (Target, bool) {
	sha, ok := r.Branches[b]
	return Target{Label: b + "@" + Short(sha), SHA: sha, RefName: "refs/heads/" + b}, ok
}

// Resolve finds the commit a track points to right now.
func Resolve(r Refs, t store.Track) (Target, bool) {
	switch t.Kind {
	case store.Branch:
		return branchTarget(r, t.Ref)
	case store.Tag:
		return tagTarget(r, t.Ref)
	case store.Commit:
		return Target{Label: Short(t.Ref), SHA: t.Ref}, true
	}
	if tag := LatestTag(r); tag != "" {
		return tagTarget(r, tag)
	}
	if r.HeadBranch != "" {
		return branchTarget(r, r.HeadBranch)
	}
	return Target{Label: "HEAD@" + Short(r.Head), SHA: r.Head, RefName: "HEAD"}, r.Head != ""
}

func isHex(s string) bool {
	for _, c := range s {
		if !strings.ContainsRune("0123456789abcdefABCDEF", c) {
			return false
		}
	}
	return true
}

// TrackFor turns the `@spec` of `owner/repo@spec` into a track.
func TrackFor(r Refs, spec string) (store.Track, error) {
	switch {
	case spec == "":
		return store.Track{Kind: store.Latest}, nil
	case r.Tags[spec] != "":
		return store.Track{Kind: store.Tag, Ref: spec}, nil
	case r.Branches[spec] != "":
		return store.Track{Kind: store.Branch, Ref: spec}, nil
	case len(spec) >= 7 && len(spec) <= 40 && isHex(spec):
		spec = strings.ToLower(spec)
		for _, m := range []map[string]string{r.Tags, r.Branches} {
			for _, sha := range m {
				if strings.HasPrefix(sha, spec) {
					return store.Track{Kind: store.Commit, Ref: sha}, nil
				}
			}
		}
		if len(spec) == 40 {
			return store.Track{Kind: store.Commit, Ref: spec}, nil
		}
		return store.Track{}, fmt.Errorf("short sha %q is not the tip of a branch or tag: give the full 40-char sha", spec)
	}
	return store.Track{}, fmt.Errorf("%q is not a tag, branch or commit of this repo", spec)
}
