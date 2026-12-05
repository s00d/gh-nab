//go:build !windows

package installer

import (
	"os"
	"os/exec"

	"github.com/s00d/gh-nab/internal/ui"
)

func start(exe, args string) error {
	c := exec.Command("sh", "-c", `"$0" `+args, exe)
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, ui.Output(), ui.Output()
	return c.Run()
}

var uninstallEntries func() (map[string]Entry, error)
