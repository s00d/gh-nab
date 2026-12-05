package installer

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"golang.org/x/sys/windows/registry"

	"github.com/s00d/gh-nab/internal/ui"
)

// start runs an installer through Start-Process: unlike CreateProcess it
// shows the UAC prompt for installers that need admin rights.
func start(exe, args string) error {
	q := func(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }
	script := "$p = Start-Process -Wait -PassThru -FilePath " + q(exe)
	if args != "" {
		script += " -ArgumentList " + q(args)
	}
	script += "; exit $p.ExitCode"
	c := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", script)
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, ui.Output(), ui.Output()
	if err := c.Run(); err != nil {
		return fmt.Errorf("%s: %w", exe, err)
	}
	return nil
}

const uninstallKey = `Software\Microsoft\Windows\CurrentVersion\Uninstall`

// uninstallEntries reads "Apps & features": per-user, per-machine, 32-bit.
func uninstallEntries() (map[string]Entry, error) {
	out := map[string]Entry{}
	for _, root := range []struct {
		name string
		key  registry.Key
		path string
	}{
		{`HKCU`, registry.CURRENT_USER, uninstallKey},
		{`HKLM`, registry.LOCAL_MACHINE, uninstallKey},
		{`HKLM32`, registry.LOCAL_MACHINE, `Software\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall`},
	} {
		k, err := registry.OpenKey(root.key, root.path, registry.ENUMERATE_SUB_KEYS)
		if err != nil {
			continue
		}
		subs, _ := k.ReadSubKeyNames(-1)
		k.Close()
		for _, s := range subs {
			sk, err := registry.OpenKey(root.key, root.path+`\`+s, registry.QUERY_VALUE)
			if err != nil {
				continue
			}
			var e Entry
			e.Name, _, _ = sk.GetStringValue("DisplayName")
			e.Uninstall, _, _ = sk.GetStringValue("UninstallString")
			e.QuietUninstall, _, _ = sk.GetStringValue("QuietUninstallString")
			sk.Close()
			out[root.name+`\`+s] = e
		}
	}
	return out, nil
}
