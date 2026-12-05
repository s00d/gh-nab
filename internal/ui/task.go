package ui

import (
	"fmt"
	"image/color"
	"os"
	"strings"
	"sync"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

var frames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

// Task is one line of work: an animated spinner (or a progress bar once
// Progress is called) that ends as ✓ or ✗ with the time it took.
type Task struct {
	mu      sync.Mutex
	msg     string
	started time.Time
	frame   int
	done    int64
	total   int64
	bar     bool
	stop    chan struct{}
	stopped sync.WaitGroup
}

func Start(msg string) *Task {
	t := &Task{msg: msg, started: time.Now(), stop: make(chan struct{})}
	if Interactive {
		t.stopped.Add(1)
		go t.loop()
	}
	return t
}

// Run wraps fn in a task: ✓ doneMsg on success, ✗ on error.
func Run(msg, doneMsg string, fn func() error) error {
	t := Start(msg)
	if err := fn(); err != nil {
		t.Fail(msg)
		return err
	}
	t.Done(doneMsg)
	return nil
}

func (t *Task) loop() {
	defer t.stopped.Done()
	tick := time.NewTicker(80 * time.Millisecond)
	defer tick.Stop()
	for {
		t.draw()
		select {
		case <-t.stop:
			return
		case <-tick.C:
		}
	}
}

// Progress switches the line to a download bar. total < 0 means unknown.
func (t *Task) Progress(done, total int64) {
	t.mu.Lock()
	t.bar, t.done, t.total = true, done, total
	t.mu.Unlock()
}

func (t *Task) draw() {
	t.mu.Lock()
	t.frame++
	var line string
	if t.bar {
		line = t.barLine()
	} else {
		spin := Accent.Render(frames[t.frame%len(frames)])
		line = "  " + spin + " " + t.msg + " " + Dim.Render(elapsed(t.started))
	}
	t.mu.Unlock()
	out.Lock()
	// A line wider than the terminal wraps, and \r then redraws only its
	// last row: every frame would leave a row behind.
	lipgloss.Fprint(os.Stderr, "\r\033[2K"+ansi.Truncate(line, Width()-1, "…"))
	out.Unlock()
}

var gradient = lipgloss.Blend1D(40, accent, accent2)

func (t *Task) barLine() string {
	secs := time.Since(t.started).Seconds()
	speed := ""
	if secs > 0.2 {
		speed = Dim.Render(humanBytes(int64(float64(t.done)/secs)) + "/s")
	}
	if t.total <= 0 {
		return fmt.Sprintf("  %s %s %s %s", Cyan.Render("↓"), t.msg, Bold.Render(humanBytes(t.done)), speed)
	}
	f := float64(t.done) / float64(t.total)
	head := fmt.Sprintf("  %s %s ", Cyan.Render("↓"), t.msg)
	tail := fmt.Sprintf(" %s %s %s", Bold.Render(fmt.Sprintf("%3.0f%%", f*100)),
		Dim.Render(humanBytes(t.done)+"/"+humanBytes(t.total)), speed)
	// The bar takes what's left of the line.
	width := min(40, max(10, Width()-1-ansi.StringWidth(head)-ansi.StringWidth(tail)))
	filled := int(f * float64(width))
	var b strings.Builder
	for i := range width {
		if i < filled {
			b.WriteString(lipgloss.NewStyle().Foreground(at(gradient, i, width)).Render("━"))
		} else {
			b.WriteString(lipgloss.NewStyle().Foreground(dark).Render("━"))
		}
	}
	return head + b.String() + tail
}

func at(colors []color.Color, i, width int) color.Color {
	return colors[i*len(colors)/max(1, width)]
}

func (t *Task) finish(icon, msg string) {
	select {
	case <-t.stop:
		return // already finished
	default:
		close(t.stop)
	}
	t.stopped.Wait()
	line := "  " + icon + " " + msg + " " + Dim.Render(elapsed(t.started))
	out.Lock()
	defer out.Unlock()
	if Interactive {
		lipgloss.Fprint(os.Stderr, "\r\033[2K")
	}
	lipgloss.Fprintln(os.Stderr, line)
}

func (t *Task) Done(msg string) { t.finish(iconOK, msg) }
func (t *Task) Fail(msg string) { t.finish(iconFail, Red.Render(msg)) }

func elapsed(since time.Time) string {
	d := time.Since(since)
	if d < time.Second {
		return fmt.Sprintf("%dms", d.Milliseconds())
	}
	return fmt.Sprintf("%.1fs", d.Seconds())
}

func humanBytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for m := n / unit; m >= unit; m /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGTPE"[exp])
}
