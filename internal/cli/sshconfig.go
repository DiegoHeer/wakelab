package cli

import (
	"slices"

	"github.com/DiegoHeer/wakelab/internal/sshconfig"
)

// inSSHConfig reports whether name is a concrete host in the SSH config.
func (a *App) inSSHConfig(name string) bool {
	return slices.Contains(a.sshConfigHosts(), name)
}

// sshConfigHosts lists the concrete hosts in the SSH config and its Includes.
func (a *App) sshConfigHosts() []string {
	return sshconfig.Hosts(a.SSHConfigPath)
}
