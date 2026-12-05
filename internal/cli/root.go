// Package cli wires the commands. Each command lives in its own file and
// only parses flags, calls the install/check packages and prints.
package cli

import (
	"runtime/debug"

	"github.com/s00d/gh-nab/internal/check"
	"github.com/s00d/gh-nab/internal/store"
	"github.com/s00d/gh-nab/internal/ui"
	"github.com/spf13/cobra"
)

// version comes from the module version Go stamps from the git tag at build time.
func version() string {
	if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
		return bi.Main.Version
	}
	return "dev"
}

// quiet commands skip the update banner.
var quiet = map[string]bool{"upgrade": true, "outdated": true, "shell-init": true, "__check": true}

func newRoot() *cobra.Command {
	root := &cobra.Command{
		Use:           "nab",
		Annotations:   map[string]string{cobra.CommandDisplayNameAnnotation: "gh nab"},
		Short:         "Install anything straight from git repos",
		Long:          "gh nab installs programs from git repos: GitHub releases, any URL, or a build from source,\ndescribed by an optional nab.toml in the repo. Updates follow tags or branches.",
		Version:       version(),
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			paths, err := store.PathsFromEnv()
			if err == nil {
				check.OnStartup(paths, !quiet[cmd.Name()])
			}
			return err
		},
	}
	root.AddCommand(addCmd(), removeCmd(), listCmd(), upgradeCmd(), outdatedCmd(), pinCmd(), unpinCmd(),
		infoCmd(), initCmd(), gcCmd(), shellInitCmd(), checkCmd())
	return root
}

// Execute runs the CLI and returns the exit code.
func Execute() int {
	if err := newRoot().Execute(); err != nil {
		ui.Error(err.Error())
		return 1
	}
	return 0
}

func paths() store.Paths {
	p, _ := store.PathsFromEnv() // already validated in PersistentPreRunE
	return p
}

// open takes the state lock, telling the user if they have to wait.
func open() (*store.Store, error) {
	return store.Open(paths(), func() { ui.Info("waiting for another gh nab to finish…") })
}

func checkCmd() *cobra.Command {
	return &cobra.Command{
		Use:    "__check",
		Hidden: true,
		Args:   cobra.NoArgs,
		RunE:   func(*cobra.Command, []string) error { return check.Background(paths()) },
	}
}
