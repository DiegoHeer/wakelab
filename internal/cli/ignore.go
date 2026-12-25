package cli

import (
	"fmt"

	"github.com/DiegoHeer/wakelab/internal/config"
	"github.com/DiegoHeer/wakelab/internal/host"
	"github.com/spf13/cobra"
)

func newIgnoreCmd(a *App) *cobra.Command {
	var undo bool
	cmd := &cobra.Command{
		Use:   "ignore [host]",
		Short: "hide a host from ls and 'all' (--undo shows it again)",
		Long: `wake ignore — hide a host you never wake (github.com, a cloud server)

  wake ignore <host>          hide it from ls, 'all', status and tab lists
  wake ignore --undo <host>   show it again
  wake ignore                 list the ignored hosts

An ignored host still works when you name it: 'wake status <host>'.`,
		Args:              cobra.MaximumNArgs(1),
		ValidArgsFunction: a.completeHosts,
		RunE: func(_ *cobra.Command, args []string) error {
			text, hosts, err := a.loadTargets()
			if err != nil {
				return err
			}
			if len(args) == 0 {
				a.listIgnored(hosts)
				return nil
			}
			name := args[0]
			if !hostExists(hosts, name) {
				return fmt.Errorf("unknown host '%s' (see: wake ls)", name)
			}
			if undo {
				return a.unignore(text, findHost(hosts, name))
			}
			if err := config.Save(a.HostsPath, config.SetKey(text, name, "Ignore", "yes")); err != nil {
				return err
			}
			fmt.Fprintf(a.Out, "Ignored '%s'\n", name)
			return nil
		},
	}
	cmd.Flags().BoolVar(&undo, "undo", false, "stop ignoring the host")
	return cmd
}

func (a *App) listIgnored(hosts []host.Host) {
	for _, h := range hosts {
		if h.Ignored {
			fmt.Fprintln(a.Out, h.Name)
		}
	}
}

func (a *App) unignore(text string, h host.Host) error {
	if !h.Ignored {
		return fmt.Errorf("'%s' is not ignored", h.Name)
	}
	text = config.UnsetKey(text, h.Name, "Ignore")
	if block, _ := config.FindHost(text, h.Name); !h.WakeOnly && block == (host.Host{Name: h.Name}) {
		text = config.RemoveHost(text, h.Name) // the SSH config still lists it
	}
	if err := config.Save(a.HostsPath, text); err != nil {
		return err
	}
	fmt.Fprintf(a.Out, "'%s' is no longer ignored\n", h.Name)
	return nil
}
