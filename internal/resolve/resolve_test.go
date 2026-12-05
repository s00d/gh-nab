package resolve

import (
	"strings"
	"testing"

	"github.com/s00d/gh-nab/internal/store"
)

var ls = strings.Join([]string{
	"ref: refs/heads/main\tHEAD",
	strings.Repeat("a", 40) + "\tHEAD",
	strings.Repeat("a", 40) + "\trefs/heads/main",
	strings.Repeat("b", 40) + "\trefs/heads/beta",
	strings.Repeat("1", 40) + "\trefs/tags/v1.2.0",
	strings.Repeat("2", 40) + "\trefs/tags/v1.10.0",
	strings.Repeat("3", 40) + "\trefs/tags/v1.10.0^{}",
	strings.Repeat("4", 40) + "\trefs/tags/v2.0.0-rc.1",
	strings.Repeat("5", 40) + "\trefs/tags/nightly",
}, "\n")

func TestParseAndPeel(t *testing.T) {
	r := ParseLsRemote(ls)
	if r.HeadBranch != "main" || len(r.Branches) != 2 || r.Tags["v1.10.0"] != strings.Repeat("3", 40) {
		t.Fatalf("%+v", r)
	}
}

func TestLatestIsHighestStable(t *testing.T) {
	got, ok := Resolve(ParseLsRemote(ls), store.Track{Kind: store.Latest})
	want := Target{Label: "v1.10.0", SHA: strings.Repeat("3", 40), RefName: "refs/tags/v1.10.0"}
	if !ok || got != want {
		t.Fatalf("got %+v", got)
	}
}

func TestPrereleaseOnlyWithoutStable(t *testing.T) {
	r := ParseLsRemote("4444\trefs/tags/v2.0.0-rc.1\n1111\trefs/tags/1.0.0-rc.1\n")
	if got := LatestTag(r, ""); got != "v2.0.0-rc.1" {
		t.Fatal(got)
	}
}

func TestLatestWithoutTagsFollowsDefaultBranch(t *testing.T) {
	r := ParseLsRemote("ref: refs/heads/main\tHEAD\nabcdef0123\tHEAD\nabcdef0123\trefs/heads/main\n")
	if got, _ := Resolve(r, store.Track{Kind: store.Latest}); got.Label != "main@abcdef0" {
		t.Fatal(got)
	}
}

func TestTrackFor(t *testing.T) {
	r := ParseLsRemote(ls)
	cases := map[string]store.Track{
		"":        {Kind: store.Latest},
		"v1.2.0":  {Kind: store.Tag, Ref: "v1.2.0"},
		"beta":    {Kind: store.Branch, Ref: "beta"},
		"bbbbbbb": {Kind: store.Commit, Ref: strings.Repeat("b", 40)},
	}
	for spec, want := range cases {
		if got, err := TrackFor(r, spec); err != nil || got != want {
			t.Errorf("%q: %v %v", spec, got, err)
		}
	}
	for _, bad := range []string{"ccccccc", "nope"} {
		if _, err := TrackFor(r, bad); err == nil {
			t.Errorf("%q must fail", bad)
		}
	}
	if got, _ := Resolve(r, store.Track{Kind: store.Branch, Ref: "beta"}); got.Label != "beta@bbbbbbb" {
		t.Fatal(got)
	}
}

func TestTagFamilies(t *testing.T) {
	for tag, want := range map[string][2]string{
		"v1.2.0":             {"", "v1.2.0"},
		"1.2":                {"", "v1.2"},
		"app-v2.3.1":         {"app-", "v2.3.1"},
		"server-v0.3.5":      {"server-", "v0.3.5"},
		"cli/1.2.0":          {"cli/", "v1.2.0"},
		"release-1.0.0-rc.1": {"release-", "v1.0.0-rc.1"},
		"python3-1.2.0":      {"python3-", "v1.2.0"},
		"1.0.5-1.21.1-ru.1":  {"", "v1.0.5-1.21.1-ru.1"},
		"python3":            {"", ""}, // a name, not version 3
		"nightly":            {"", ""},
	} {
		f, v, _ := splitTag(tag)
		if got := [2]string{f, canonical(tag)}; got != want || f != Family(tag) {
			t.Errorf("%s: %q, %q", tag, got, v)
		}
	}
}

func TestLatestFollowsAFamily(t *testing.T) {
	// Old plain tags, then app-v*; a second program tagged server-v*.
	r := ParseLsRemote("1\trefs/tags/v2.3.0\n2\trefs/tags/app-v2.3.1\n3\trefs/tags/app-v2.10.0\n" +
		"4\trefs/tags/server-v0.9.0\n5\trefs/tags/server-v3.0.0-rc.1\n6\trefs/tags/v2.10.0\n")
	track, _ := TrackFor(r, "")
	if track != (store.Track{Kind: store.Latest}) {
		t.Fatalf("a tie goes to the plain tags: %+v", track)
	}
	delete(r.Tags, "v2.10.0")
	if track, _ = TrackFor(r, ""); track.Ref != "app-" {
		t.Fatalf("the highest version picks the family: %+v", track)
	}
	if got, _ := Resolve(r, track); got.Label != "app-v2.10.0" {
		t.Fatal(got)
	}
	if got, _ := Resolve(r, store.Track{Kind: store.Latest, Ref: "server-"}); got.Label != "server-v0.9.0" {
		t.Fatal("stable first, inside its family:", got)
	}
	if got, _ := Resolve(r, store.Track{Kind: store.Latest}); got.Label != "v2.3.0" {
		t.Fatal("installs from before families stay on plain tags:", got)
	}
	for _, spec := range []string{"server-v", "server-"} {
		if tr, err := TrackFor(r, spec); err != nil || tr != (store.Track{Kind: store.Latest, Ref: "server-"}) {
			t.Fatalf("@%s: %+v %v", spec, tr, err)
		}
	}
	if _, err := TrackFor(r, "client-v"); err == nil {
		t.Fatal("no such family")
	}
	for _, tr := range []store.Track{{Kind: store.Latest}, {Kind: store.Latest, Ref: "app-"}} {
		if back, err := store.ParseTrack(tr.String()); err != nil || back != tr {
			t.Fatalf("%q: %+v %v", tr.String(), back, err)
		}
	}
}
