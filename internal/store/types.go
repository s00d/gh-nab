package store

import (
	"fmt"
	"strings"
)

// TrackKind says what a package follows when it updates.
type TrackKind string

const (
	Latest TrackKind = "latest" // highest semver tag of the family in Ref ("app-" for app-v*), or the default branch
	Branch TrackKind = "branch"
	Tag    TrackKind = "tag"
	Commit TrackKind = "commit"
)

type Track struct {
	Kind TrackKind
	Ref  string
}

// Fixed tracks (tag, commit) never move: such packages are pinned by nature.
func (t Track) Fixed() bool { return t.Kind == Tag || t.Kind == Commit }

func (t Track) String() string {
	kind := t.Kind
	if kind == "" {
		kind = Latest
	}
	if kind == Latest && t.Ref == "" {
		return string(Latest)
	}
	return string(kind) + ":" + t.Ref
}

func ParseTrack(s string) (Track, error) {
	if s == string(Latest) {
		return Track{Kind: Latest}, nil
	}
	kind, ref, ok := strings.Cut(s, ":")
	switch TrackKind(kind) {
	case Latest, Branch, Tag, Commit:
		if ok && ref != "" {
			return Track{Kind: TrackKind(kind), Ref: ref}, nil
		}
	}
	return Track{}, fmt.Errorf("bad track %q", s)
}

func (t Track) MarshalText() ([]byte, error) { return []byte(t.String()), nil }

func (t *Track) UnmarshalText(b []byte) (err error) {
	*t, err = ParseTrack(string(b))
	return err
}

type Pkg struct {
	URL     string   `toml:"url"`
	App     string   `toml:"app,omitempty"` // key in [apps.*] for multi-app repos
	Track   Track    `toml:"track"`
	Pinned  bool     `toml:"pinned"`
	Version string   `toml:"version"` // tag name or branch@sha7
	SHA     string   `toml:"sha"`
	Bins    []string `toml:"bins"` // file names linked into bin/

	Title       string `toml:"title,omitempty"` // from nab.toml, for info
	Description string `toml:"description,omitempty"`

	Placed []Receipt `toml:"placed,omitempty"` // what installers put on the system
}

// Receipt records what an installer put on the system, so an update can
// replace it and remove can take it away.
type Receipt struct {
	Kind      string   `toml:"kind"`                // app, pkg, msi, setup, deb, rpm
	Paths     []string `toml:"paths,omitempty"`     // app bundles placed; the .msi kept for removal
	IDs       []string `toml:"ids,omitempty"`       // pkg ids, package names, registry keys
	Uninstall string   `toml:"uninstall,omitempty"` // setup: the quiet uninstall command line
}

type State struct {
	Pkgs map[string]Pkg `toml:"pkgs"`
}

type Cache struct {
	CheckedAt int64             `toml:"checked_at"`
	Outdated  map[string]string `toml:"outdated"` // name -> available version
}
