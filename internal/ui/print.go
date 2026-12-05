package ui

import (
	"fmt"
	"io"
	"os"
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

// Command shows a command for the user to copy, alone on its line.
func Command(cmd string) { errln("    " + Bold.Render(cmd)) }

// Cmd shows a command that is about to run.
func Cmd(stage, cmd string) {
	errln("  " + Accent.Render("$") + " " + Dim.Render(stage+":") + " " + tildeAll(cmd))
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
	w := 0
	for _, p := range pairs {
		w = max(w, len(p[0]))
	}
	for _, p := range pairs {
		lipgloss.Println(Dim.Render(fmt.Sprintf("%*s", w, p[0])) + "  " + p[1])
	}
}

// Tilde shortens paths under the home directory to ~/…
func Tilde(path string) string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return path
	}
	if path == home {
		return "~"
	}
	if rest, ok := strings.CutPrefix(path, home+string(os.PathSeparator)); ok {
		return "~" + string(os.PathSeparator) + rest
	}
	return path
}

// tildeAll shortens every home path inside a command line (display only).
func tildeAll(s string) string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return s
	}
	return strings.ReplaceAll(s, home+string(os.PathSeparator), "~"+string(os.PathSeparator))
}
