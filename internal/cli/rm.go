package cli

import (
	"fmt"

	"github.com/DiegoHeer/wakelab/internal/config"
	"github.com/spf13/cobra"
)

func newRmCmd(a *App) *cobra.Command {
	return &cobra.Command{
		Use:               "rm <name>",
		Short:             "remove a host's wake data (a wake-only host is removed)",
		Long:              "wake rm — remove a host's block from ~/.wol_hosts\n\nA wake-only host is gone after this. An SSH host stays listed from\n~/.ssh/config; use 'wake ignore <host>' to hide it.",
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: a.completeHosts,
		RunE: func(_ *cobra.Command, args []string) error {
			name := args[0]
			hostsText, _, err := a.loadTargets()
			if err != nil {
				return err
			}
			inSSH := a.inSSHConfig(name)
			if !hostExists(config.ParseHosts(hostsText), name) {
				if inSSH {
					return fmt.Errorf("'%s' comes from ~/.ssh/config and has no wake data; hide it with 'wake ignore %s'", name, name)
				}
				return fmt.Errorf("host '%s' not found in %s", name, a.HostsPath)
			}
			if err := config.Save(a.HostsPath, config.RemoveHost(hostsText, name)); err != nil {
				return err
			}
			if inSSH {
				fmt.Fprintf(a.Out, "Removed the wake data of '%s'; it stays listed from ~/.ssh/config ('wake ignore %s' hides it)\n", name, name)
				return nil
			}
			fmt.Fprintf(a.Out, "Removed '%s'\n", name)
			return nil
		},
	}
}
