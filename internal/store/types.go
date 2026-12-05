package store

import (
	"fmt"
	"strings"
)

// TrackKind says what a package follows when it updates.
type TrackKind string

const (
	Latest TrackKind = "latest" // highest semver tag, or the default branch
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
	if t.Kind == Latest || t.Kind == "" {
		return string(Latest)
	}
	return string(t.Kind) + ":" + t.Ref
}

func ParseTrack(s string) (Track, error) {
	if s == string(Latest) {
		return Track{Kind: Latest}, nil
	}
	kind, ref, ok := strings.Cut(s, ":")
	switch TrackKind(kind) {
	case Branch, Tag, Commit:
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
}

type State struct {
	Pkgs map[string]Pkg `toml:"pkgs"`
}

type Cache struct {
	CheckedAt int64             `toml:"checked_at"`
	Outdated  map[string]string `toml:"outdated"` // name -> available version
}

type AutoUpdate string

const (
	AutoOff    AutoUpdate = "off"
	AutoNotify AutoUpdate = "notify"
	AutoApply  AutoUpdate = "apply"
)

type Config struct {
	AutoUpdate    AutoUpdate `toml:"auto_update"`
	CheckInterval int64      `toml:"check_interval"` // seconds
}

func DefaultConfig() Config { return Config{AutoUpdate: AutoNotify, CheckInterval: 3600} }
