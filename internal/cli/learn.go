package cli

import (
	"context"
	"fmt"

	"github.com/DiegoHeer/wakelab/internal/config"
	"github.com/DiegoHeer/wakelab/internal/host"
)

// learnMacs fills in the MAC of every host that has none and saves it to
// ~/.wol_hosts: hosts that answered here, and relayed hosts (their relay
// does the lookup, so a failed local ping says nothing). It runs one host at
// a time, so writes never overlap.
func (a *App) learnMacs(ctx context.Context, hosts []host.Host, statuses []string) {
	for i := range hosts {
		if hosts[i].Mac == "" && (statuses[i] == "online" || hosts[i].Via != "") {
			hosts[i].Mac = a.learnMac(ctx, hosts[i])
		}
	}
}

// learnMac reads one host's MAC (through its relay when set) and saves it.
// Each host gets one try per process, so --watch does not retry hosts that
// never answer with a MAC (off-subnet, cloud, VPN).
func (a *App) learnMac(ctx context.Context, h host.Host) string {
	if a.macTried[h.Name] || !a.isTarget(h.Name) {
		return ""
	}
	if a.macTried == nil {
		a.macTried = map[string]bool{}
	}
	a.macTried[h.Name] = true

	ip := a.LookupIP(a.hostIP(ctx, h.Name))
	if ip == "" {
		return ""
	}
	mac := host.NormalizeMac(a.discoverMac(ctx, h.Via, ip))
	if mac == "" {
		return ""
	}
	// Re-read right before writing, so a change made meanwhile is kept.
	text, err := config.Load(a.HostsPath)
	if err != nil {
		return ""
	}
	if owner := macOwner(config.ParseHosts(text), mac); owner != "" {
		fmt.Fprintf(a.Err, "found MAC %s for %s, but %s already has it (shared IP?); not saved\n", mac, h.Name, owner)
		return ""
	}
	if err := config.Save(a.HostsPath, config.SetKey(text, h.Name, "Mac", mac)); err != nil {
		return ""
	}
	fmt.Fprintf(a.Err, "learned MAC for %s: %s\n", h.Name, mac)
	return mac
}

// isTarget reports whether name is an SSH host or has a ~/.wol_hosts block
// (a group can name hosts that are neither).
func (a *App) isTarget(name string) bool {
	_, targets, err := a.loadTargets()
	return err == nil && hostExists(targets, name)
}

func macOwner(blocks []host.Host, mac string) string {
	for _, b := range blocks {
		if host.NormalizeMac(b.Mac) == mac {
			return b.Name
		}
	}
	return ""
}
