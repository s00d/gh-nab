package cli

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/cli/go-gh/v2/pkg/prompter"
	"github.com/s00d/gh-nab/internal/gitx"
	"github.com/s00d/gh-nab/internal/install"
	"github.com/s00d/gh-nab/internal/manifest"
	"github.com/s00d/gh-nab/internal/platform"
	"github.com/s00d/gh-nab/internal/resolve"
	"github.com/s00d/gh-nab/internal/store"
	"github.com/s00d/gh-nab/internal/ui"
	"github.com/spf13/cobra"
)

func addCmd() *cobra.Command {
	var apps []string
	var force bool
	cmd := &cobra.Command{
		Use:     "add <owner/repo | git-url>[@tag|@branch|@sha]",
		Aliases: []string{"a", "i", "install"},
		Short:   "Install a program from a repo",
		Example: "  gh nab add junegunn/fzf\n  gh nab add me/tool@beta\n  gh nab add me/tools -a cli -a server\n  gh nab add https://gitlab.com/me/tool.git@v1.2.0",
		Args:    cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			url, spec := install.ParseSource(args[0])
			st, err := open()
			if err != nil {
				return err
			}
			defer st.Close()
			var refs resolve.Refs
			err = ui.Run("checking "+ui.Tilde(url), "found "+ui.Bold.Render(install.RepoName(url))+" "+ui.Dim.Render(ui.Tilde(url)), func() (err error) {
				refs, err = gitx.LsRemote(url)
				return err
			})
			if err != nil {
				return err
			}
			track, err := resolve.TrackFor(refs, spec)
			if err != nil {
				return err
			}
			if len(apps) == 0 {
				apps = []string{""}
			}
			return addApps(st, install.Request{URL: url, Track: track, Pinned: track.Fixed(), Force: force}, refs, apps)
		},
	}
	cmd.Flags().StringArrayVarP(&apps, "app", "a", nil, "app to install from a multi-app repo (repeatable)")
	cmd.Flags().BoolVarP(&force, "force", "f", false, "reinstall even if this version is installed")
	return cmd
}

func addApps(st *store.Store, req install.Request, refs resolve.Refs, apps []string) error {
	var linked bool // a program landed in bin/: worth a PATH hint
	for _, app := range apps {
		req.App = app
		out, err := install.Install(st, req, &refs)
		var pick manifest.ErrPickApp
		if errors.As(err, &pick) && ui.Interactive {
			chosen, perr := pickApps(pick.Apps)
			if perr != nil {
				return perr
			}
			return addApps(st, req, refs, chosen)
		}
		if err != nil {
			return err
		}
		linked = linked || out.Installed && len(st.State.Pkgs[out.Name].Bins) > 0
		ui.Done(out.String())
	}
	if linked {
		pathHint(st.Paths)
	}
	return nil
}

func pickApps(options []string) ([]string, error) {
	p := prompter.New(os.Stdin, os.Stdout, os.Stderr)
	idx, err := p.MultiSelect("This repo has several apps. Which ones?", nil, options)
	if err != nil {
		return nil, err
	}
	if len(idx) == 0 {
		return nil, errors.New("nothing chosen")
	}
	chosen := make([]string, len(idx))
	for i, k := range idx {
		chosen[i] = options[k]
	}
	return chosen, nil
}

func onPath(p store.Paths) bool {
	return slices.Contains(filepath.SplitList(os.Getenv("PATH")), p.Bin())
}

// pathHint puts bin/ on PATH the first time a program lands there.
func pathHint(p store.Paths) {
	if onPath(p) {
		return
	}
	where, changed, err := addToPath(p.Bin())
	switch {
	case err != nil:
		ui.Warn(ui.Tilde(p.Bin()) + " is not on PATH and adding it failed: " + err.Error())
	case changed:
		ui.OK("added " + ui.Bold.Render(ui.Tilde(p.Bin())) + " to PATH in " + ui.Tilde(where) + ui.Dim.Render(": new terminals have it"))
	default:
		ui.Info(ui.Tilde(p.Bin()) + " is set up in " + ui.Tilde(where) + ", new terminals have it")
	}
	if err == nil {
		// A child process can't change its shell's PATH: hand over the line.
		ui.Info("this terminal: run")
		ui.Command(nowLine(p.Bin()))
	}
}

// nowLine puts bin on PATH in the running shell.
func nowLine(bin string) string {
	switch {
	case platform.OS == "windows":
		return `$env:Path = "` + bin + `;" + $env:Path`
	}
	if home, err := os.UserHomeDir(); err == nil {
		if rest, ok := strings.CutPrefix(bin, home+string(filepath.Separator)); ok {
			bin = "$HOME/" + filepath.ToSlash(rest)
		}
	}
	if filepath.Base(os.Getenv("SHELL")) == "fish" {
		return "fish_add_path " + bin
	}
	return `export PATH="` + bin + `:$PATH"`
}
