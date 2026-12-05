package cli

import (
	"fmt"

	"github.com/s00d/gh-nab/internal/gitx"
	"github.com/s00d/gh-nab/internal/install"
	"github.com/s00d/gh-nab/internal/resolve"
	"github.com/s00d/gh-nab/internal/store"
	"github.com/s00d/gh-nab/internal/ui"
	"github.com/spf13/cobra"
)

func pinCmd() *cobra.Command {
	return &cobra.Command{
		Use:               "pin <name> [tag|branch|sha]",
		Aliases:           []string{"p"},
		Short:             "Freeze a program, optionally switching to another version",
		Args:              cobra.RangeArgs(1, 2),
		ValidArgsFunction: installedNames,
		RunE: func(_ *cobra.Command, args []string) error {
			st, err := open()
			if err != nil {
				return err
			}
			defer st.Close()
			name := args[0]
			p, ok := st.State.Pkgs[name]
			if !ok {
				return fmt.Errorf("%q is not installed", name)
			}
			if len(args) == 2 {
				var refs resolve.Refs
				if err := ui.Run("checking "+p.URL, "found "+args[1], func() (err error) {
					refs, err = gitx.LsRemote(p.URL)
					return err
				}); err != nil {
					return err
				}
				track, err := resolve.TrackFor(refs, args[1])
				if err != nil {
					return err
				}
				if _, err := install.Install(st, install.Request{URL: p.URL, App: p.App, Track: track, Pinned: true}, &refs); err != nil {
					return err
				}
			} else {
				p.Pinned = true
				st.State.Pkgs[name] = p
				delete(st.Cache.Outdated, name)
				if err := st.Save(); err != nil {
					return err
				}
			}
			ui.Done(fmt.Sprintf("%s pinned at %s", name, ui.Version.Render(st.State.Pkgs[name].Version)))
			return nil
		},
	}
}

func unpinCmd() *cobra.Command {
	return &cobra.Command{
		Use:               "unpin <name>",
		Aliases:           []string{"un", "pu"},
		Short:             "Let a pinned program update again",
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: installedNames,
		RunE: func(_ *cobra.Command, args []string) error {
			st, err := open()
			if err != nil {
				return err
			}
			defer st.Close()
			name := args[0]
			p, ok := st.State.Pkgs[name]
			if !ok {
				return fmt.Errorf("%q is not installed", name)
			}
			p.Pinned = false
			if p.Track.Fixed() {
				p.Track = store.Track{Kind: store.Latest, Ref: resolve.Family(p.Version)}
			}
			st.State.Pkgs[name] = p
			if err := st.Save(); err != nil {
				return err
			}
			ui.Done(fmt.Sprintf("%s unpinned, follows %s", name, p.Track))
			ui.Info("run gh nab up " + name)
			return nil
		},
	}
}
