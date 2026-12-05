package store

import (
	"strings"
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

func TestOpenWaitsForTheLock(t *testing.T) {
	p := Paths{Home: t.TempDir()}
	first, err := Open(p, nil)
	if err != nil {
		t.Fatal(err)
	}
	waited := make(chan struct{})
	opened := make(chan *Store)
	go func() {
		s, err := Open(p, func() { close(waited) })
		if err != nil {
			t.Error(err)
		}
		opened <- s
	}()
	<-waited // the second Open saw the lock taken
	select {
	case <-opened:
		t.Fatal("second Open must wait while the first holds the lock")
	default:
	}
	first.Close()
	(<-opened).Close()
}

func TestRepoDirNameStaysShort(t *testing.T) {
	short := RepoDirName("https://github.com/s00d/gh-nab.git")
	if short != "https___github.com_s00d_gh-nab.git.git" {
		t.Fatal(short)
	}
	a := RepoDirName("C:\\Users\\runner\\AppData\\Local\\Temp\\Test123\\001\\with space\\tool")
	b := RepoDirName("C:\\Users\\runner\\AppData\\Local\\Temp\\Test456\\001\\with space\\tool")
	if len(a) > 53 || a == b || !strings.HasSuffix(a, ".git") {
		t.Fatalf("%q %q", a, b)
	}
}
