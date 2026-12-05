package store

import (
	"path/filepath"
	"testing"
)

func TestTrackRoundtrip(t *testing.T) {
	for _, tr := range []Track{{Kind: Latest}, {Branch, "feature/x"}, {Tag, "v1.0.0"}, {Commit, "abc"}} {
		got, err := ParseTrack(tr.String())
		if err != nil || got != tr {
			t.Fatalf("%v -> %v, %v", tr, got, err)
		}
	}
	if _, err := ParseTrack("nope"); err == nil {
		t.Fatal("want error")
	}
}

func TestStateSaveLoad(t *testing.T) {
	p := Paths{Home: t.TempDir()}
	s := State{Pkgs: map[string]Pkg{"a": {URL: "u", Track: Track{Branch, "main"}, Pinned: true, Version: "main@1234567", SHA: "1234567890", Bins: []string{"a"}}}}
	if err := Save(p.StateFile(), s); err != nil {
		t.Fatal(err)
	}
	back, err := LoadState(p)
	if err != nil || back.Pkgs["a"].Track != s.Pkgs["a"].Track || !back.Pkgs["a"].Pinned {
		t.Fatalf("%+v %v", back, err)
	}
}

func TestLockIsExclusive(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.lock")
	f, ok := TryLockFile(path)
	if !ok {
		t.Fatal("first lock must succeed")
	}
	if _, ok := TryLockFile(path); ok {
		t.Fatal("second lock must fail while the first is held")
	}
	f.Close()
	if g, ok := TryLockFile(path); !ok {
		t.Fatal("lock must be free after close")
	} else {
		g.Close()
	}
}
