package cli

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/s00d/gh-nab/internal/platform"
	"github.com/s00d/gh-nab/internal/ui"
	"github.com/spf13/cobra"
)

func shellInitCmd() *cobra.Command {
	var write bool
	cmd := &cobra.Command{
		Use:     "shell-init",
		Aliases: []string{"sh", "path"},
		Short:   "Print (or --write) the PATH setup; add does it on its own",
		Args:    cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			bin := paths().Bin()
			if !write {
				line, _, err := pathSetup(bin)
				if err == nil {
					fmt.Println(line)
				}
				return err
			}
			where, changed, err := addToPath(bin)
			if err != nil {
				return err
			}
			if !changed {
				ui.Done(where + " already has it")
				return nil
			}
			ui.Done("added " + ui.Bold.Render(ui.Tilde(bin)) + " to " + ui.Tilde(where))
			ui.Info("open a new terminal")
			return nil
		},
	}
	cmd.Flags().BoolVarP(&write, "write", "w", false, "add it to your shell profile")
	return cmd
}

// pathSetup is the line that puts bin on PATH and where it goes: a shell
// rc file, or on Windows a PowerShell script for the user PATH.
func pathSetup(bin string) (line, rc string, err error) {
	if platform.OS == "windows" {
		return fmt.Sprintf(`$p=[Environment]::GetEnvironmentVariable('Path','User'); if (($p -split ';') -notcontains '%[1]s') { [Environment]::SetEnvironmentVariable('Path', ($p.TrimEnd(';') + ';%[1]s'), 'User') }`, bin), "the user PATH", nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", "", err
	}
	line, rc = "export PATH=\""+bin+":$PATH\"", filepath.Join(home, ".bashrc")
	switch filepath.Base(os.Getenv("SHELL")) {
	case "zsh":
		rc = filepath.Join(home, ".zshrc")
	case "fish":
		line, rc = "fish_add_path "+bin, filepath.Join(home, ".config", "fish", "config.fish")
	}
	return line, rc, nil
}

// addToPath puts bin on PATH for new terminals, once. changed is false when
// it was set up already.
func addToPath(bin string) (where string, changed bool, err error) {
	line, rc, err := pathSetup(bin)
	if err != nil {
		return "", false, err
	}
	if platform.OS == "windows" {
		out, _ := exec.Command("powershell", "-NoProfile", "-Command", "[Environment]::GetEnvironmentVariable('Path','User')").Output()
		for _, p := range strings.Split(strings.TrimSpace(string(out)), ";") {
			if strings.EqualFold(p, bin) {
				return rc, false, nil
			}
		}
		if err := platform.Shell(line, "").Run(); err != nil {
			return "", false, errors.New("cannot update the user PATH: " + err.Error())
		}
		return rc, true, nil
	}
	current, _ := os.ReadFile(rc)
	for _, l := range strings.Split(string(current), "\n") {
		if strings.TrimSpace(l) == line {
			return rc, false, nil
		}
	}
	sep := ""
	if len(current) > 0 && !strings.HasSuffix(string(current), "\n") {
		sep = "\n"
	}
	if err := os.MkdirAll(filepath.Dir(rc), 0o755); err != nil {
		return "", false, err
	}
	if err := os.WriteFile(rc, []byte(string(current)+sep+"\n# gh nab\n"+line+"\n"), 0o644); err != nil {
		return "", false, err
	}
	return rc, true, nil
}
