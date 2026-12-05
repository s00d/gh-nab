package cli

import (
	"github.com/s00d/gh-nab/internal/install"
	"github.com/s00d/gh-nab/internal/ui"
	"github.com/spf13/cobra"
)

func removeCmd() *cobra.Command {
	return &cobra.Command{
		Use:               "remove <name>...",
		Aliases:           []string{"rm", "r", "uninstall"},
		Short:             "Uninstall programs",
		Args:              cobra.MinimumNArgs(1),
		ValidArgsFunction: installedNames,
		RunE: func(_ *cobra.Command, names []string) error {
			st, err := open()
			if err != nil {
				return err
			}
			defer st.Close()
			for _, n := range names {
				if err := install.Uninstall(st, n); err != nil {
					return err
				}
			}
			ui.Done(plural(len(names), "program") + " removed")
			return nil
		},
	}
}
