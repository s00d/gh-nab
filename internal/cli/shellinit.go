package cli

import (
	"errors"
	"fmt"
	"os"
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
		Short:   "Print (or --write) the PATH setup for your shell",
		Args:    cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			bin := paths().Bin()
			if platform.OS == "windows" {
				return windowsPath(bin, write)
			}
			home, err := os.UserHomeDir()
			if err != nil {
				return err
			}
			line, rc := "export PATH=\""+bin+":$PATH\"", filepath.Join(home, ".bashrc")
			switch filepath.Base(os.Getenv("SHELL")) {
			case "zsh":
				rc = filepath.Join(home, ".zshrc")
			case "fish":
				line, rc = "fish_add_path "+bin, filepath.Join(home, ".config", "fish", "config.fish")
			}
			if !write {
				fmt.Println(line)
				return nil
			}
			current, _ := os.ReadFile(rc)
			for _, l := range strings.Split(string(current), "\n") {
				if strings.TrimSpace(l) == line {
					ui.Done(rc + " already has it")
					return nil
				}
			}
			sep := ""
			if len(current) > 0 && !strings.HasSuffix(string(current), "\n") {
				sep = "\n"
			}
			if err := os.MkdirAll(filepath.Dir(rc), 0o755); err != nil {
				return err
			}
			if err := os.WriteFile(rc, []byte(string(current)+sep+"\n# gh nab\n"+line+"\n"), 0o644); err != nil {
				return err
			}
			ui.Done("added " + ui.Bold.Render(bin) + " to " + rc)
			ui.Info("open a new shell")
			return nil
		},
	}
	cmd.Flags().BoolVarP(&write, "write", "w", false, "add it to your shell profile")
	return cmd
}

func windowsPath(bin string, write bool) error {
	script := fmt.Sprintf(`$p=[Environment]::GetEnvironmentVariable('Path','User'); if (($p -split ';') -notcontains '%[1]s') { [Environment]::SetEnvironmentVariable('Path', ($p.TrimEnd(';') + ';%[1]s'), 'User') }`, bin)
	if !write {
		fmt.Println(script)
		return nil
	}
	if err := platform.Shell(script, "").Run(); err != nil {
		return errors.New("cannot update the user PATH: " + err.Error())
	}
	ui.Done("added " + bin + " to the user PATH")
	ui.Info("open a new terminal")
	return nil
}
