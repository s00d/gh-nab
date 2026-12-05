// Package cli wires the commands. Each command lives in its own file and
// only parses flags, calls the install/check packages and prints.
package cli

import (
	"runtime/debug"
	"strings"

	"github.com/s00d/gh-nab/internal/platform"
	"github.com/s00d/gh-nab/internal/store"
	"github.com/s00d/gh-nab/internal/ui"
	"github.com/spf13/cobra"
)

// version comes from the module version Go stamps from the git tag at build
// time. The release action writes its dist/ into the checkout before
// building, so Go marks the tree "+dirty": that mark says nothing here.
func version() string {
	if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
		return strings.TrimSuffix(bi.Main.Version, "+dirty")
	}
	return "dev"
}

func newRoot() *cobra.Command {
	root := &cobra.Command{
		Use:           "nab",
		Annotations:   map[string]string{cobra.CommandDisplayNameAnnotation: "gh nab"},
		Short:         "Install anything straight from git repos",
		Long:          "gh nab installs programs from git repos: GitHub releases, any URL, or a build from source,\ndescribed by an optional nab.toml in the repo. Updates follow tags or branches.",
		Version:       version(),
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(*cobra.Command, []string) error {
			paths, err := store.PathsFromEnv()
			if err == nil {
				platform.CleanupOld(paths.Bin()) // Windows: exes moved aside by an earlier update
			}
			return err
		},
	}
	root.AddCommand(addCmd(), removeCmd(), listCmd(), upgradeCmd(), outdatedCmd(), pinCmd(), unpinCmd(),
		infoCmd(), checkCmd(), initCmd(), gcCmd(), shellInitCmd())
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
