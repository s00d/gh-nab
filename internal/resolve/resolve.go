// Package resolve picks the commit to install from a repo's refs.
// Pure functions, no IO.
package resolve

import (
	"fmt"
	"regexp"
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

// versionRe is a tag's version part: 1, 1.2, 1.2.3, with -prerelease / +build.
var versionRe = regexp.MustCompile(`^v?(\d+(?:\.\d+){0,2})((?:-[0-9A-Za-z.-]+)?(?:\+[0-9A-Za-z.-]+)?)$`)

// splitTag returns a tag's family (anything before the version, any form:
// app-v2.3.1, server-v0.3.5, cli/1.2.0, release-1.0) and its version as
// canonical semver ("v1.2.0"); ok is false for a tag without a version.
// The shortest family wins.
func splitTag(tag string) (family, v string, ok bool) {
	for i := range len(tag) {
		m := versionRe.FindStringSubmatch(tag[i:])
		// With a prefix a bare number is part of a name (python3, gtk4), not a version.
		if m == nil || i > 0 && !strings.Contains(m[1], ".") {
			continue
		}
		if v = "v" + m[1] + m[2]; semver.IsValid(v) {
			return tag[:i], v, true
		}
	}
	return "", "", false
}

// Family is what a tag has before its version: "app-" for app-v2.3.1, ""
// for v1.2.0 and 1.2.0. Updates stay in the family they started in, so a
// repo tagging several programs (server-v*, client-v*) doesn't mix them.
func Family(tag string) string {
	f, _, _ := splitTag(tag)
	return f
}

func canonical(tag string) string {
	_, v, _ := splitTag(tag)
	return v
}

// LatestTag is the highest stable semver tag of a family; prereleases only
// if it has nothing stable.
func LatestTag(r Refs, family string) string {
	return latest(r, func(f string) bool { return f == family })
}

// latest picks among the tags whose family keep allows; on a tie the plain
// family wins, then the name.
func latest(r Refs, keep func(family string) bool) string {
	var stable, all []string
	for t := range r.Tags {
		if f, v, ok := splitTag(t); ok && keep(f) {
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
		if fi, fj := Family(pick[i]) == "", Family(pick[j]) == ""; fi != fj {
			return fj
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
	if tag := LatestTag(r, t.Ref); tag != "" {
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
		// The family of the highest version of all: a repo tagging app-v2.3.1
		// after older v2.3.0 tags follows app-v*.
		return store.Track{Kind: store.Latest, Ref: Family(latest(r, func(string) bool { return true }))}, nil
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
	// A tag family: @server-v follows the latest server-v* tag.
	for _, f := range []string{spec, strings.TrimSuffix(spec, "v")} {
		if LatestTag(r, f) != "" {
			return store.Track{Kind: store.Latest, Ref: f}, nil
		}
	}
	return store.Track{}, fmt.Errorf("%q is not a tag, branch, commit or tag prefix of this repo", spec)
}
