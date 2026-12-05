package installer

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/s00d/gh-nab/internal/platform"
	"github.com/s00d/gh-nab/internal/ui"
)

// Here is this machine. NAB_APPS_DIR moves where .app bundles go; the
// default is /Applications, or ~/Applications when that isn't writable.
func Here() System {
	has := func(c string) bool { _, err := exec.LookPath(c); return err == nil }
	return System{
		OS:         platform.OS,
		Apps:       appsDir(),
		Sudo:       platform.OS != "windows" && os.Geteuid() != 0 && has("sudo"),
		Run:        execRunner{},
		Has:        has,
		Uninstalls: uninstallEntries,
	}
}

func appsDir() string {
	if d := os.Getenv("NAB_APPS_DIR"); d != "" {
		return d
	}
	if platform.OS != "darwin" {
		return ""
	}
	if f, err := os.CreateTemp("/Applications", ".nab-"); err == nil {
		f.Close()
		os.Remove(f.Name())
		return "/Applications"
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Applications")
}

type execRunner struct{}

func (execRunner) Run(name string, args ...string) error {
	ui.Cmd("install", name+" "+strings.Join(quoteAll(args), " "))
	c := exec.Command(name, args...)
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, ui.Output(), ui.Output()
	return c.Run()
}

func (execRunner) Output(name string, args ...string) (string, error) {
	var out bytes.Buffer
	c := exec.Command(name, args...)
	c.Stdout = &out
	err := c.Run()
	return out.String(), err
}

func (execRunner) Start(exe, args string) error {
	ui.Cmd("install", `"`+exe+`" `+args)
	return start(exe, args)
}

func quoteAll(args []string) []string {
	out := make([]string, len(args))
	for i, a := range args {
		if strings.ContainsAny(a, " \t\"'") {
			a = `"` + a + `"`
		}
		out[i] = a
	}
	return out
}
