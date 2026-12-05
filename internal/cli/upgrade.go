package cli

import (
	"fmt"
	"strings"

	"github.com/s00d/gh-nab/internal/check"
	"github.com/s00d/gh-nab/internal/install"
	"github.com/s00d/gh-nab/internal/store"
	"github.com/s00d/gh-nab/internal/ui"
	"github.com/spf13/cobra"
)

func findUpdates(st *store.Store, only []string) []check.Found {
	var found []check.Found
	var failed []check.Failure
	n := len(st.State.Pkgs)
	if len(only) > 0 {
		n = len(only)
	}
	t := ui.Start("checking " + plural(n, "program") + " for updates")
	found, failed = check.Outdated(st.State.Pkgs, only)
	t.Done(fmt.Sprintf("checked %s, %s", plural(n, "program"), plural(len(found), "update")))
	for _, f := range failed {
		ui.Warn(f.Name + ": " + f.Err.Error())
	}
	if len(only) == 0 {
		st.Cache.CheckedAt = store.Now()
		st.Cache.Outdated = check.CacheMap(found)
	}
	return found
}

func upgradeCmd() *cobra.Command {
	return &cobra.Command{
		Use:               "upgrade [name...]",
		Aliases:           []string{"up", "u", "update"},
		Short:             "Update all (or the given) unpinned programs",
		ValidArgsFunction: installedNames,
		RunE: func(_ *cobra.Command, names []string) error {
			st, err := open()
			if err != nil {
				return err
			}
			defer st.Close()
			for _, n := range names {
				p, ok := st.State.Pkgs[n]
				if !ok {
					return fmt.Errorf("%q is not installed", n)
				}
				if p.Pinned {
					ui.Warn(fmt.Sprintf("%s is pinned at %s (gh nab unpin %s)", n, p.Version, n))
				}
			}
			found := findUpdates(st, names)
			if err := st.Save(); err != nil {
				return err
			}
			if len(found) == 0 {
				ui.Done("everything is up to date")
				return nil
			}
			var failed []string
			for _, f := range found {
				p := st.State.Pkgs[f.Name]
				refs := f.Refs
				out, err := install.Install(st, install.Request{URL: p.URL, App: p.App, Track: p.Track}, &refs)
				if err != nil {
					ui.Error(f.Name + ": " + err.Error())
					failed = append(failed, f.Name)
					continue
				}
				ui.Done(out.String())
			}
			fmt.Println()
			ok := len(found) - len(failed)
			if len(failed) > 0 {
				return fmt.Errorf("%s updated, failed: %s", plural(ok, "program"), strings.Join(failed, ", "))
			}
			ui.Done(plural(ok, "program") + " updated")
			return nil
		},
	}
}

func outdatedCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "outdated",
		Aliases: []string{"o", "od"},
		Short:   "Check for updates now",
		Args:    cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			st, err := open()
			if err != nil {
				return err
			}
			defer st.Close()
			found := findUpdates(st, nil)
			if err := st.Save(); err != nil {
				return err
			}
			if len(found) == 0 {
				ui.Done("everything is up to date")
				return nil
			}
			rows := make([][]string, len(found))
			for i, f := range found {
				rows[i] = []string{f.Name, ui.Version.Render(st.State.Pkgs[f.Name].Version), ui.NewVer.Render(f.Target.Label)}
			}
			if ui.Interactive {
				ui.Table([]string{"PROGRAM", "INSTALLED", "AVAILABLE"}, rows)
			} else {
				for _, f := range found {
					fmt.Printf("%s\t%s\t%s\n", f.Name, st.State.Pkgs[f.Name].Version, f.Target.Label)
				}
			}
			ui.Info("run gh nab up")
			return nil
		},
	}
}
