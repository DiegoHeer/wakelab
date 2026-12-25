package cli

import (
	"context"
	"fmt"

	"github.com/DiegoHeer/wakelab/internal/config"
	"github.com/DiegoHeer/wakelab/internal/host"
)

// learnMacs fills in the MAC of every online host that has none and saves it
// to ~/.wol_hosts. It runs one host at a time, so writes never overlap.
func (a *App) learnMacs(ctx context.Context, hosts []host.Host, statuses []string) {
	for i := range hosts {
		if statuses[i] == "online" && hosts[i].Mac == "" {
			hosts[i].Mac = a.learnMac(ctx, hosts[i])
		}
	}
}

// learnMac reads one host's MAC (through its relay when set) and saves it.
// Each host gets one try per process, so --watch does not retry hosts that
// never answer with a MAC (off-subnet, cloud, VPN).
func (a *App) learnMac(ctx context.Context, h host.Host) string {
	if a.macTried[h.Name] {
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
	text, err := config.Load(a.HostsPath)
	if err != nil {
		return ""
	}
	if err := config.Save(a.HostsPath, config.SetKey(text, h.Name, "Mac", mac)); err != nil {
		return ""
	}
	fmt.Fprintf(a.Err, "learned MAC for %s: %s\n", h.Name, mac)
	return mac
}
