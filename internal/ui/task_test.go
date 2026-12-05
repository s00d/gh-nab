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
