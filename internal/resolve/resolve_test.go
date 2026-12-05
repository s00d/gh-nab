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
	if got := LatestTag(r); got != "v2.0.0-rc.1" {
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
