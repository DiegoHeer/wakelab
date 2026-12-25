package cli

import (
	"fmt"

	"github.com/DiegoHeer/wakelab/internal/host"
	"github.com/spf13/cobra"
)

func newLsCmd(a *App) *cobra.Command {
	return &cobra.Command{
		Use:   "ls",
		Short: "quick list of hosts (name, MAC, where it comes from)",
		Long: `wake ls — quick list of every target

Hosts come from ~/.ssh/config (SOURCE ssh) plus wake-only machines in
~/.wol_hosts (SOURCE wake-only). Ignored hosts are not listed.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			_, hosts, err := a.loadTargets()
			if err != nil {
				return err
			}
			shown := visible(hosts)
			nameW := nameWidth(shown)
			fmt.Fprintf(a.Out, "%s%-*s %-18s %-6s %-17s %-9s %s%s\n",
				a.color(ansiBold), nameW, "HOST", "MAC", "PORT", "BROADCAST", "VIA", "SOURCE", a.color(ansiReset))
			for _, h := range shown {
				fmt.Fprintf(a.Out, "%-*s %-18s %-6s %-17s %-9s %s\n",
					nameW, h.Name, a.macCell(h), a.readyPort(cmd.Context(), h), h.BroadcastAddr(), dashIfEmpty(h.Via), source(h))
			}
			return nil
		},
	}
}

// visible drops ignored hosts.
func visible(hosts []host.Host) []host.Host {
	var out []host.Host
	for _, h := range hosts {
		if !h.Ignored {
			out = append(out, h)
		}
	}
	return out
}

func nameWidth(hosts []host.Host) int {
	w := len("HOST")
	for _, h := range hosts {
		w = max(w, len(h.Name))
	}
	return w
}

// macCell pads before coloring, so ANSI codes don't break the column.
func (a *App) macCell(h host.Host) string {
	if h.Mac != "" {
		return h.Mac
	}
	return a.color(ansiDim) + fmt.Sprintf("%-18s", "no MAC yet") + a.color(ansiReset)
}

func source(h host.Host) string {
	if h.WakeOnly {
		return "wake-only"
	}
	return "ssh"
}

func dashIfEmpty(s string) string {
	if s == "" {
		return "-"
	}
	return s
}
