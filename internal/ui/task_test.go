package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
)

func TestBarLine(t *testing.T) {
	task := &Task{msg: "tool.tar.gz", started: time.Now().Add(-time.Second), stop: make(chan struct{})}
	task.Progress(5<<20, 10<<20)
	line := ansi.Strip(task.barLine())
	for _, want := range []string{"tool.tar.gz", "50%", "5.0 MB/10.0 MB", "MB/s", "━"} {
		if !strings.Contains(line, want) {
			t.Errorf("want %q in %q", want, line)
		}
	}
	task.Progress(3<<10, -1)
	if line := ansi.Strip(task.barLine()); !strings.Contains(line, "3.0 KB") || strings.Contains(line, "%") {
		t.Errorf("unknown size: %q", line)
	}
	task.Done("ok")    // no loop running: must not block
	task.Fail("again") // second finish is a no-op
}

// A line wider than the terminal wraps and \r can't redraw it: the bar
// must leave room for the rest of the line.
func TestBarLineFitsTerminal(t *testing.T) {
	t.Setenv("GH_FORCE_TTY", "80")
	task := &Task{msg: "logutil-aarch64-apple-darwin", started: time.Now().Add(-time.Second), stop: make(chan struct{})}
	task.Progress(1400<<10, 1500<<10)
	if w := ansi.StringWidth(task.barLine()); w >= 80 {
		t.Fatalf("line is %d wide on an 80-column terminal", w)
	}
}
