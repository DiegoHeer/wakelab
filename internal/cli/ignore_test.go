package cli

import (
	"strings"
	"testing"

	"github.com/DiegoHeer/wakelab/internal/host"
)

func TestIgnoreWritesIgnoreLine(t *testing.T) {
	env := newTestEnv(t, "", "")
	env.writeSSHConfig(t, "Host nas github.com\n")
	if err := env.run("ignore", "github.com"); err != nil {
		t.Fatalf("ignore: %v", err)
	}
	mustContain(t, env.hostsText(t), "Host github.com\n    Ignore     yes\n")
	mustContain(t, env.out.String(), "Ignored 'github.com'")
}

func TestIgnoreUndoRemovesIgnoreAndKeepsWakeData(t *testing.T) {
	env := newTestEnv(t, "Host nas\n    Mac        aa:bb:cc:dd:ee:01\n    Ignore     yes\n", "")
	env.writeSSHConfig(t, "Host nas\n")
	if err := env.run("ignore", "--undo", "nas"); err != nil {
		t.Fatalf("ignore --undo: %v", err)
	}
	got := env.hostsText(t)
	mustContain(t, got, "aa:bb:cc:dd:ee:01")
	mustNotContain(t, got, "Ignore")
}

func TestIgnoreUndoOnHostThatIsNotIgnoredFails(t *testing.T) {
	env := newTestEnv(t, "", "")
	env.writeSSHConfig(t, "Host nas\n")
	if err := env.run("ignore", "--undo", "nas"); err == nil || !strings.Contains(err.Error(), "not ignored") {
		t.Fatalf("err = %v, want 'not ignored'", err)
	}
}

func TestIgnoreWithoutArgListsIgnoredHosts(t *testing.T) {
	env := newTestEnv(t, "Host github.com\n    Ignore yes\n\nHost pc\n    Mac aa:bb:cc:dd:ee:01\n", "")
	env.writeSSHConfig(t, "Host nas github.com\n")
	if err := env.run("ignore"); err != nil {
		t.Fatalf("ignore: %v", err)
	}
	if got := strings.TrimSpace(env.out.String()); got != "github.com" {
		t.Fatalf("out = %q, want github.com", got)
	}
}

func TestIgnoreUnknownHostFails(t *testing.T) {
	env := newTestEnv(t, "", "")
	if err := env.run("ignore", "ghost"); err == nil || !strings.Contains(err.Error(), "unknown host") {
		t.Fatalf("err = %v, want unknown host", err)
	}
}

func TestIgnoreIsReserved(t *testing.T) {
	if !host.Reserved("ignore") {
		t.Fatal("'ignore' must be a reserved word")
	}
}
