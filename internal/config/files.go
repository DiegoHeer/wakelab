package config

import (
	"os"
	"path/filepath"
)

// HostsPath returns the hosts config path (~/.wol_hosts).
func HostsPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".wol_hosts")
}

// GroupsPath returns the groups config path (~/.wol_groups).
func GroupsPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".wol_groups")
}

// Load reads a config file, creating it empty when missing (touch semantics,
// parity with the Bash tool).
func Load(path string) (string, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		if werr := os.WriteFile(path, nil, 0o644); werr != nil {
			return "", werr
		}
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// Save writes a config file atomically (a unique temp file + rename), so a
// crash never leaves the user's config truncated and two writers never share
// a temp file.
func Save(path, text string) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }() // no-op after a successful rename
	if _, err := tmp.WriteString(text); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
