// Package ui draws everything the user sees. Progress goes to stderr, data
// (ls, info) to stdout. Without a terminal there is no animation and no color.
package ui

import (
	"os"

	"charm.land/lipgloss/v2"
	"github.com/cli/go-gh/v2/pkg/term"
)

var (
	accent  = lipgloss.Color("#B48EFF")
	accent2 = lipgloss.Color("#FF7AC6")
	green   = lipgloss.Color("#5AF78E")
	red     = lipgloss.Color("#FF5C57")
	yellow  = lipgloss.Color("#F3F99D")
	cyan    = lipgloss.Color("#57C7FF")
	gray    = lipgloss.Color("#7A7A8C")
	dark    = lipgloss.Color("#3A3A4A")

	Bold    = lipgloss.NewStyle().Bold(true)
	Dim     = lipgloss.NewStyle().Foreground(gray)
	Accent  = lipgloss.NewStyle().Foreground(accent).Bold(true)
	Green   = lipgloss.NewStyle().Foreground(green)
	Red     = lipgloss.NewStyle().Foreground(red)
	Yellow  = lipgloss.NewStyle().Foreground(yellow)
	Cyan    = lipgloss.NewStyle().Foreground(cyan)
	Version = lipgloss.NewStyle().Foreground(cyan)
	NewVer  = lipgloss.NewStyle().Foreground(green).Bold(true)

	badge = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#1E1E2E")).Background(accent).Padding(0, 1)

	iconOK   = Green.Render("✓")
	iconFail = Red.Bold(true).Render("✗")
	iconWarn = Yellow.Bold(true).Render("!")
	iconDone = Green.Bold(true).Render("✔")
	iconUp   = Yellow.Bold(true).Render("⬆")
	bar      = lipgloss.NewStyle().Foreground(dark).Render("│")
)

// Interactive is true when stderr is a terminal (or GH_FORCE_TTY is set, as in gh):
// spinners and bars animate.
var Interactive = term.IsTerminal(os.Stderr) || os.Getenv("GH_FORCE_TTY") != ""

// Width of the terminal, 80 when unknown.
func Width() int {
	if w, _, err := term.FromEnv().Size(); err == nil && w > 20 {
		return w
	}
	return 80
}
