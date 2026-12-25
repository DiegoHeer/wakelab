package cli

import (
	"testing"
)

// sshPortRunner answers `ssh -G <host>` with a hostname and an SSH port.
func sshPortRunner(ip, port string) *fakeRunner {
	f := &fakeRunner{}
	f.respond = func(name string, args []string) (string, string, error) {
		if name == "ssh" && len(args) == 2 && args[0] == "-G" {
			return "hostname " + ip + "\nport " + port + "\n", "", nil
		}
		return "", "", nil
	}
	return f
}

func TestWaitProbesTheSSHPortWhenNoPortIsSet(t *testing.T) {
	env := newTestEnv(t, "Host nas\n    Mac        aa:bb:cc:dd:ee:05\n", "")
	env.writeSSHConfig(t, "Host nas\n")
	env.app.Runner = sshPortRunner("10.0.0.5", "2222")
	env.app.Prober = fakeProber{ports: map[string]bool{"10.0.0.5:2222": true}}
	if err := env.run("nas", "--wait", "--timeout", "1"); err != nil {
		t.Fatalf("wake nas --wait: %v\n%s", err, env.out.String())
	}
	mustContain(t, env.out.String(), "All online.")
}

func TestWaitPrefersThePortInWolHosts(t *testing.T) {
	env := newTestEnv(t, "Host nas\n    Mac        aa:bb:cc:dd:ee:05\n    Port       80\n", "")
	env.app.Runner = sshPortRunner("10.0.0.5", "2222")
	env.app.Prober = fakeProber{ports: map[string]bool{"10.0.0.5:80": true}}
	if err := env.run("nas", "--wait", "--timeout", "1"); err != nil {
		t.Fatalf("wake nas --wait: %v\n%s", err, env.out.String())
	}
}

func TestLsShowsTheSSHPort(t *testing.T) {
	env := newTestEnv(t, "", "")
	env.writeSSHConfig(t, "Host nas\n")
	env.app.Runner = sshPortRunner("10.0.0.5", "2222")
	if err := env.run("ls"); err != nil {
		t.Fatal(err)
	}
	for _, l := range splitLines(env.out.String()) {
		if len(l) > 4 && l[:4] == "nas " {
			mustContain(t, l, "2222")
		}
	}
}

func TestWakeOnlyHostIgnoresSSHWildcardPort(t *testing.T) {
	env := newTestEnv(t, "Host pc\n    Mac        aa:bb:cc:dd:ee:01\n", "")
	env.app.Runner = sshPortRunner("10.0.0.9", "2222")
	if err := env.run("ls"); err != nil {
		t.Fatal(err)
	}
	for _, l := range splitLines(env.out.String()) {
		if len(l) > 3 && l[:3] == "pc " {
			mustContain(t, l, " 22 ")
			mustNotContain(t, l, "2222")
		}
	}
}
