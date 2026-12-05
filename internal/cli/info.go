package cli

import (
	"fmt"
	"strings"

	"github.com/s00d/gh-nab/internal/installer"
	"github.com/s00d/gh-nab/internal/store"
	"github.com/s00d/gh-nab/internal/ui"
	"github.com/spf13/cobra"
)

func infoCmd() *cobra.Command {
	return &cobra.Command{
		Use:               "info <name>",
		Aliases:           []string{"show", "s"},
		Short:             "Show details of an installed program",
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: installedNames,
		RunE: func(_ *cobra.Command, args []string) error {
			name := args[0]
			state, err := store.LoadState(paths())
			if err != nil {
				return err
			}
			cache, _ := store.LoadCache(paths())
			p, ok := state.Pkgs[name]
			if !ok {
				return fmt.Errorf("%q is not installed", name)
			}
			pinned := "no"
			if p.Pinned {
				pinned = ui.Cyan.Render("yes")
			}
			rows := [][2]string{
				{"name", ui.Bold.Render(name)},
				{"version", ui.Version.Render(p.Version)},
				{"commit", ui.Dim.Render(p.SHA)},
				{"source", p.URL},
				{"track", p.Track.String()},
				{"pinned", pinned},
				{"bins", strings.Join(p.Bins, ", ")},
				{"installed", strings.Join(placed(p.Placed), ", ")},
				{"prefix", ui.Dim.Render(ui.Tilde(paths().Prefix(name, p.SHA)))},
			}
			var about [][2]string
			if p.Title != "" {
				about = append(about, [2]string{"title", ui.Bold.Render(p.Title)})
			}
			if p.Description != "" {
				about = append(about, [2]string{"about", p.Description})
			}
			rows = append(rows[:1], append(about, rows[1:]...)...)
			if p.App != "" {
				rows = append(rows[:1], append([][2]string{{"app", p.App}}, rows[1:]...)...)
			}
			if v := cache.Outdated[name]; v != "" {
				rows = append(rows, [2]string{"update", ui.NewVer.Render("⬆ " + v)})
			}
			var shown [][2]string
			for _, r := range rows {
				if r[1] != "" {
					shown = append(shown, r)
				}
			}
			ui.KV(shown)
			return nil
		},
	}
}

// installedNames completes program names for shell completion.
func installedNames(*cobra.Command, []string, string) ([]string, cobra.ShellCompDirective) {
	state, _ := store.LoadState(paths())
	return sortedNames(state.Pkgs), cobra.ShellCompDirectiveNoFileComp
}

func placed(rs []store.Receipt) []string {
	out := make([]string, len(rs))
	for i, r := range rs {
		out[i] = ui.Tilde(installer.Describe(r))
	}
	return out
}
