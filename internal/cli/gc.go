package cli

import (
	"github.com/s00d/gh-nab/internal/install"
	"github.com/s00d/gh-nab/internal/ui"
	"github.com/spf13/cobra"
)

func gcCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "gc",
		Aliases: []string{"clean"},
		Short:   "Delete old versions and unused caches",
		Args:    cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			st, err := open()
			if err != nil {
				return err
			}
			defer st.Close()
			n := install.GC(st)
			ui.Done("removed " + plural(n, "item"))
			return nil
		},
	}
}
