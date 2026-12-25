package config

import "github.com/DiegoHeer/wakelab/internal/host"

// Resolve expands a target (host name | group name | "all") to host names.
// "all" leaves out ignored hosts; naming one directly still resolves it.
// It returns ok=false for an unknown target. Order of precedence matches the
// Bash tool: all, then groups, then hosts.
func Resolve(target string, hosts []host.Host, groups []host.Group) ([]string, bool) {
	if target == "all" {
		var names []string
		for _, h := range hosts {
			if !h.Ignored {
				names = append(names, h.Name)
			}
		}
		return names, true
	}
	for _, g := range groups {
		if g.Name == target {
			return g.Members, true
		}
	}
	for _, h := range hosts {
		if h.Name == target {
			return []string{target}, true
		}
	}
	return nil, false
}
