package cli

import (
	"os"
	"strings"
	"testing"
)

func TestSSHOnlyHostIsATarget(t *testing.T) {
	env := newTestEnv(t, "", "")
	env.writeSSHConfig(t, "Host nas\n    HostName 10.0.0.5\n")
	env.app.Runner = sshGRunner(map[string]string{"nas": "10.0.0.5"}, nil)
	env.app.Prober = fakeProber{pings: map[string]bool{"10.0.0.5": true}}
	if err := env.run("status", "nas"); err != nil {
		t.Fatalf("status nas: %v (stderr %q)", err, env.errb.String())
	}
	if !strings.Contains(env.out.String(), "nas is online") {
		t.Fatalf("out = %q, want 'nas is online'", env.out.String())
	}
}

func TestIncludedSSHHostIsATarget(t *testing.T) {
	env := newTestEnv(t, "", "")
	env.writeSSHConfig(t, "Include extra\n")
	writeFile(t, env.dir+"/extra", "Host box\n")
	env.app.Runner = sshGRunner(map[string]string{"box": "10.0.0.9"}, nil)
	if err := env.run("status", "box"); err == nil || strings.Contains(env.errb.String()+err.Error(), "unknown") {
		t.Fatalf("status box: err=%v; want offline (exit 1), not unknown", err)
	}
}

func writeFile(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestAddRefusesSSHHostAndPointsToEdit(t *testing.T) {
	env := newTestEnv(t, "", "")
	env.writeSSHConfig(t, "Host nas\n")
	err := env.run("add", "nas", "--mac", "aa:bb:cc:dd:ee:01")
	if err == nil || !strings.Contains(err.Error(), "wake edit nas --mac") {
		t.Fatalf("err = %v, want a hint to 'wake edit nas --mac'", err)
	}
}

func TestEditSetsMacOnSSHHostWithoutBlock(t *testing.T) {
	env := newTestEnv(t, "", "")
	env.writeSSHConfig(t, "Host nas\n")
	if err := env.run("edit", "nas", "--mac", "aa:bb:cc:dd:ee:01"); err != nil {
		t.Fatalf("edit: %v", err)
	}
	mustContain(t, env.hostsText(t), "Host nas\n    Mac        aa:bb:cc:dd:ee:01\n")
}

func TestEditRefusesRenameOfSSHHost(t *testing.T) {
	env := newTestEnv(t, "Host nas\n    Mac        aa:bb:cc:dd:ee:01\n", "")
	env.writeSSHConfig(t, "Host nas\n")
	err := env.run("edit", "nas", "--name", "box")
	if err == nil || !strings.Contains(err.Error(), "~/.ssh/config") {
		t.Fatalf("err = %v, want a hint to rename in ~/.ssh/config", err)
	}
	mustNotContain(t, env.hostsText(t), "box")
}

func TestRmOnSSHHostClearsWakeDataAndSaysSo(t *testing.T) {
	env := newTestEnv(t, "Host nas\n    Mac        aa:bb:cc:dd:ee:01\n", "")
	env.writeSSHConfig(t, "Host nas\n")
	if err := env.run("rm", "nas"); err != nil {
		t.Fatalf("rm: %v", err)
	}
	mustNotContain(t, env.hostsText(t), "aa:bb:cc:dd:ee:01")
	mustContain(t, env.out.String(), "wake data", "wake ignore nas")
}

func TestRmOnSSHHostWithoutBlockFails(t *testing.T) {
	env := newTestEnv(t, "", "")
	env.writeSSHConfig(t, "Host nas\n")
	err := env.run("rm", "nas")
	if err == nil || !strings.Contains(err.Error(), "wake ignore nas") {
		t.Fatalf("err = %v, want a hint to 'wake ignore nas'", err)
	}
}

func TestIgnoreUndoKeepsWakeOnlyHost(t *testing.T) {
	env := newTestEnv(t, "Host printer\n    Ignore     yes\n", "")
	if err := env.run("ignore", "--undo", "printer"); err != nil {
		t.Fatalf("ignore --undo: %v", err)
	}
	mustContain(t, env.hostsText(t), "Host printer")
}

func TestIgnoreUndoDropsEmptyBlockOfSSHHost(t *testing.T) {
	env := newTestEnv(t, "Host gh\n    Ignore     yes\n", "")
	env.writeSSHConfig(t, "Host gh\n")
	if err := env.run("ignore", "--undo", "gh"); err != nil {
		t.Fatalf("ignore --undo: %v", err)
	}
	mustNotContain(t, env.hostsText(t), "gh")
}

func TestPoweroffAllOnlyTouchesHostsWithMac(t *testing.T) {
	env := newTestEnv(t, "Host desktop\n    Mac        aa:bb:cc:dd:ee:01\n", "")
	env.writeSSHConfig(t, "Host desktop vps\n")
	runner := sshGRunner(map[string]string{"desktop": "10.0.0.2", "vps": "1.2.3.4"}, map[string]string{"desktop": "root", "vps": "root"})
	env.app.Runner = runner
	if err := env.run("poweroff", "all", "-y"); err != nil {
		t.Fatalf("poweroff all: %v", err)
	}
	for _, c := range runner.calls {
		if c[0] == "ssh" && c[1] == "-t" && c[2] == "vps" {
			t.Fatalf("poweroff all must not touch vps (no MAC): %v", c)
		}
	}
	mustContain(t, env.out.String(), "'desktop'")
}

func TestWakeNamedHostWithoutMacExitsNonZero(t *testing.T) {
	env := newTestEnv(t, "Host pc\n    Mac        aa:bb:cc:dd:ee:01\n", "g nas pc\n")
	env.writeSSHConfig(t, "Host nas\n")
	if err := env.run("g"); err == nil {
		t.Fatal("wake g: want a non-zero exit when a member has no MAC")
	}
	if len(env.sent) != 1 {
		t.Fatalf("sent = %v, want pc still woken", env.sent)
	}
	mustContain(t, env.errb.String(), "nas: no MAC yet")
}

func TestWakeAllSkipsNoMacHostsQuietly(t *testing.T) {
	env := newTestEnv(t, "Host pc\n    Mac        aa:bb:cc:dd:ee:01\n", "")
	env.writeSSHConfig(t, "Host nas vps\n")
	if err := env.run("all"); err != nil {
		t.Fatalf("wake all: %v", err)
	}
	if len(env.sent) != 1 {
		t.Fatalf("sent = %v, want only pc", env.sent)
	}
	if got := strings.TrimSpace(env.errb.String()); got != "2 hosts skipped (no MAC yet)" {
		t.Fatalf("stderr = %q, want one summary line", got)
	}
	mustNotContain(t, env.out.String(), "skip")
}

func TestWakeGroupWithWaitStillFailsWhenAMemberHasNoMac(t *testing.T) {
	env := newTestEnv(t, "Host pc\n    Mac        aa:bb:cc:dd:ee:01\n", "g nas pc\n")
	env.writeSSHConfig(t, "Host nas pc\n")
	env.app.Runner = sshGRunner(map[string]string{"pc": "10.0.0.2", "nas": "10.0.0.3"}, nil)
	env.app.Prober = fakeProber{ports: map[string]bool{"10.0.0.2:22": true}}
	if err := env.run("g", "--wait", "--timeout", "1"); err == nil {
		t.Fatal("wake g --wait: want exit 1, a member was skipped")
	}
	mustContain(t, env.out.String(), "All online.")
}

func TestPoweroffAllSkipsWakeOnlyHosts(t *testing.T) {
	env := newTestEnv(t, "Host desktop\n    Mac        aa:bb:cc:dd:ee:01\n\nHost pc\n    Mac        aa:bb:cc:dd:ee:02\n", "")
	env.writeSSHConfig(t, "Host desktop\n")
	env.app.Runner = sshGRunner(map[string]string{"desktop": "10.0.0.2"}, map[string]string{"desktop": "root"})
	if err := env.run("poweroff", "all", "-y"); err != nil {
		t.Fatalf("poweroff all: %v", err)
	}
	mustContain(t, env.out.String(), "'desktop'")
	mustNotContain(t, env.out.String(), "'pc'")
}
