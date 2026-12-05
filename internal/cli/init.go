package cli

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/s00d/gh-nab/internal/manifest"
	"github.com/s00d/gh-nab/internal/store"
	"github.com/s00d/gh-nab/internal/ui"
	"github.com/spf13/cobra"
)

func initCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: "Create a nab.toml template in the current directory",
		Args:  cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			if _, err := os.Stat(store.Manifest); err == nil {
				return errors.New(store.Manifest + " already exists")
			}
			dir, err := os.Getwd()
			if err != nil {
				return err
			}
			name := filepath.Base(dir)
			if err := os.WriteFile(store.Manifest, []byte(manifest.Template(name)), 0o644); err != nil {
				return err
			}
			ui.Done("created " + store.Manifest)
			ui.Info("edit it, commit, push, then: gh nab add OWNER/" + name)
			return nil
		},
	}
}
