package config

import "github.com/DiegoHeer/wakelab/internal/host"

// Merge joins the SSH config's host names with ~/.wol_hosts blocks: SSH hosts
// first (in SSH order, with their wake data when a block exists), then the
// blocks that name no SSH host, marked WakeOnly. The first block of a name wins.
func Merge(sshNames []string, wol []host.Host) []host.Host {
	blocks := map[string]host.Host{}
	for _, h := range wol {
		if _, dup := blocks[h.Name]; !dup {
			blocks[h.Name] = h
		}
	}
	var targets []host.Host
	inSSH := map[string]bool{}
	for _, name := range sshNames {
		inSSH[name] = true
		h, ok := blocks[name]
		if !ok {
			h = host.Host{Name: name}
		}
		targets = append(targets, h)
	}
	for _, h := range wol {
		if inSSH[h.Name] || blocks[h.Name] != h {
			continue
		}
		h.WakeOnly = true
		targets = append(targets, h)
		delete(blocks, h.Name)
	}
	return targets
}
