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
