package cli

import (
	"fmt"
	"sort"

	"charm.land/lipgloss/v2"
	"github.com/s00d/gh-nab/internal/store"
	"github.com/s00d/gh-nab/internal/ui"
	"github.com/spf13/cobra"
)

func listCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls", "l"},
		Short:   "List installed programs",
		Args:    cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			state, err := store.LoadState(paths())
			if err != nil {
				return err
			}
			cache, _ := store.LoadCache(paths())
			if len(state.Pkgs) == 0 {
				ui.Info("nothing installed yet: gh nab add owner/repo")
				return nil
			}
			names := sortedNames(state.Pkgs)
			if !ui.Interactive {
				// Plain, tab-separated output for scripts.
				for _, n := range names {
					p := state.Pkgs[n]
					fmt.Printf("%s\t%s\t%s\t%v\t%s\n", n, p.Version, p.Track, p.Pinned, cache.Outdated[n])
				}
				return nil
			}
			rows := make([][]string, len(names))
			for i, n := range names {
				p := state.Pkgs[n]
				status := ui.Green.Render("✓ up to date")
				switch {
				case p.Pinned:
					status = ui.Cyan.Render("📌 pinned")
				case cache.Outdated[n] != "":
					status = ui.Yellow.Render("⬆ " + cache.Outdated[n])
				}
				rows[i] = []string{n, ui.Version.Render(p.Version), ui.Dim.Render(p.Track.String()), status}
			}
			ui.Table([]string{"PROGRAM", "VERSION", "TRACK", "STATUS"}, rows)
			lipgloss.Println(ui.Dim.Render(fmt.Sprintf(" %s · checked %s", plural(len(names), "program"), ago(cache.CheckedAt))))
			return nil
		},
	}
}

func sortedNames(m map[string]store.Pkg) []string {
	names := make([]string, 0, len(m))
	for n := range m {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

func plural(n int, thing string) string {
	if n == 1 {
		return fmt.Sprintf("1 %s", thing)
	}
	return fmt.Sprintf("%d %ss", n, thing)
}

func ago(ts int64) string {
	if ts == 0 {
		return "never"
	}
	d := store.Now() - ts
	switch {
	case d < 60:
		return "just now"
	case d < 3600:
		return fmt.Sprintf("%dm ago", d/60)
	case d < 86400:
		return fmt.Sprintf("%dh ago", d/3600)
	}
	return fmt.Sprintf("%dd ago", d/86400)
}
