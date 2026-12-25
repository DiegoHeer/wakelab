package cli

import (
	"strings"
	"testing"
)

func TestLs(t *testing.T) {
	env := newTestEnv(t, envHosts, envGroups)
	env.writeSSHConfig(t, "Host server proxmox\n    User root\n")

	if err := env.run("ls"); err != nil {
		t.Fatalf("ls: %v", err)
	}
	out := env.out.String()
	mustContain(t, out,
		"HOST", "MAC", "PORT", "BROADCAST", "VIA", "SOURCE",
		"server", "44:87:63:80:5e:f6", "ssh",
		"desktop", "proxmox",
		"pi", "192.168.1.255", "80",
	)
	// desktop is not in the ssh config.
	lines := splitLines(out)
	for _, l := range lines {
		if len(l) > 7 && l[:7] == "desktop" && !contains(l, "wake-only") {
			t.Errorf("desktop should show wake-only: %q", l)
		}
	}
	// Defaults are rendered: server has port 22, broadcast 255.255.255.255, via "-".
	for _, l := range lines {
		if len(l) > 6 && l[:6] == "server" {
			mustContain(t, l, "22", "255.255.255.255", "-")
		}
	}
}

func splitLines(s string) []string {
	var out []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	return out
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

func TestLsShowsSSHHostsWakeOnlyAndHidesIgnored(t *testing.T) {
	env := newTestEnv(t, "Host github.com\n    Ignore yes\n\nHost pc\n    Mac aa:bb:cc:dd:ee:01\n", "")
	env.writeSSHConfig(t, "Host nas github.com\n")
	if err := env.run("ls"); err != nil {
		t.Fatalf("ls: %v", err)
	}
	out := env.out.String()
	mustContain(t, out, "SOURCE")
	mustNotContain(t, out, "github.com")
	for _, l := range splitLines(out) {
		switch {
		case strings.HasPrefix(l, "nas "):
			mustContain(t, l, "no MAC yet", "ssh")
		case strings.HasPrefix(l, "pc "):
			mustContain(t, l, "aa:bb:cc:dd:ee:01", "wake-only")
		}
	}
}
