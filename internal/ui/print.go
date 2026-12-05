package ui

import (
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"sync"

	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
)

var out sync.Mutex

func errln(s string) {
	out.Lock()
	defer out.Unlock()
	lipgloss.Fprintln(os.Stderr, s)
}

// Header opens a package section: " hello  v0.1.0 → v0.2.0".
func Header(name, from, to string) {
	line := badge.Render(name) + " "
	if from != "" && from != to {
		line += Version.Render(from) + Dim.Render(" → ") + NewVer.Render(to)
	} else {
		line += NewVer.Render(to)
	}
	errln("\n" + line)
}

func OK(msg string)   { errln("  " + iconOK + " " + msg) }
func Warn(msg string) { errln("  " + iconWarn + " " + Yellow.Render(msg)) }
func Info(msg string) { errln("  " + Dim.Render("•") + " " + Dim.Render(msg)) }

func Done(msg string) { errln(iconDone + " " + Bold.Render(msg)) }

func Error(msg string) {
	errln(iconFail + " " + Red.Bold(true).Render("error") + Dim.Render(": ") + msg)
}

// Cmd shows a command that is about to run.
func Cmd(stage, cmd string) {
	errln("  " + Accent.Render("$") + " " + Dim.Render(stage+":") + " " + cmd)
}

// Output prefixes every line a command prints with a dim gutter.
func Output() io.Writer { return &gutter{start: true} }

type gutter struct{ start bool }

func (g *gutter) Write(p []byte) (int, error) {
	out.Lock()
	defer out.Unlock()
	var b strings.Builder
	for _, c := range string(p) {
		if g.start {
			b.WriteString("    " + bar + " ")
			g.start = false
		}
		b.WriteRune(c)
		if c == '\n' {
			g.start = true
		}
	}
	lipgloss.Fprint(os.Stderr, b.String())
	return len(p), nil
}

// Banner announces available updates in a box.
func Banner(outdated map[string]string, hint string) {
	names := make([]string, 0, len(outdated))
	for n := range outdated {
		names = append(names, n)
	}
	sort.Strings(names)
	items := make([]string, len(names))
	for i, n := range names {
		items[i] = Bold.Render(n) + " " + NewVer.Render(outdated[n])
	}
	title := fmt.Sprintf("%s %s", iconUp, Yellow.Bold(true).Render(fmt.Sprintf("%d update(s) available", len(names))))
	body := title + "\n" + strings.Join(items, Dim.Render(" · ")) + "\n" + Dim.Render("run ") + Accent.Render(hint)
	box := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(yellow).Padding(0, 1)
	errln(box.Render(body))
}

// Table prints rows to stdout with a rounded border; first column bold.
func Table(headers []string, rows [][]string) {
	t := table.New().
		Border(lipgloss.RoundedBorder()).
		BorderStyle(lipgloss.NewStyle().Foreground(dark)).
		Headers(headers...).
		Rows(rows...).
		StyleFunc(func(row, col int) lipgloss.Style {
			s := lipgloss.NewStyle().Padding(0, 1)
			switch {
			case row == table.HeaderRow:
				return s.Foreground(accent).Bold(true)
			case col == 0:
				return s.Bold(true)
			}
			return s
		})
	lipgloss.Println(t.Render())
}

// KV prints aligned key/value lines to stdout.
func KV(pairs [][2]string) {
	for _, p := range pairs {
		lipgloss.Println(Dim.Render(fmt.Sprintf("%10s", p[0])) + "  " + p[1])
	}
}
