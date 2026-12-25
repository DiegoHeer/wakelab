package cli

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/DiegoHeer/wakelab/internal/host"
)

func neighCalls(r *fakeRunner) int {
	n := 0
	for _, c := range r.calls {
		if c[0] == "ip" && len(c) > 1 && c[1] == "neigh" {
			n++
		}
	}
	return n
}

func TestStatusLearnsMacOfOnlineHost(t *testing.T) {
	env := newTestEnv(t, "", "")
	env.writeSSHConfig(t, "Host nas\n")
	env.app.Runner = neighRunner(map[string]string{"nas": "10.0.0.5"}, map[string]string{"10.0.0.5": "AA:BB:CC:DD:EE:05"})
	env.app.Prober = fakeProber{pings: map[string]bool{"10.0.0.5": true}}
	if err := env.run("status"); err != nil {
		t.Fatalf("status: %v", err)
	}
	mustContain(t, env.hostsText(t), "Host nas\n    Mac        aa:bb:cc:dd:ee:05\n")
	mustContain(t, env.errb.String(), "learned MAC for nas: aa:bb:cc:dd:ee:05")
}

func TestStatusAddsLearnedMacToExistingBlock(t *testing.T) {
	env := newTestEnv(t, "Host nas\n    Port       80\n", "")
	env.writeSSHConfig(t, "Host nas\n")
	env.app.Runner = neighRunner(map[string]string{"nas": "10.0.0.5"}, map[string]string{"10.0.0.5": "aa:bb:cc:dd:ee:05"})
	env.app.Prober = fakeProber{pings: map[string]bool{"10.0.0.5": true}}
	if err := env.run("status", "nas"); err != nil {
		t.Fatalf("status nas: %v", err)
	}
	if got := env.hostsText(t); got != "Host nas\n    Port       80\n    Mac        aa:bb:cc:dd:ee:05\n" {
		t.Fatalf("hosts file = %q", got)
	}
}

func TestStatusDoesNotLookUpOfflineHost(t *testing.T) {
	env := newTestEnv(t, "", "")
	env.writeSSHConfig(t, "Host nas\n")
	runner := neighRunner(map[string]string{"nas": "10.0.0.5"}, map[string]string{"10.0.0.5": "aa:bb:cc:dd:ee:05"})
	env.app.Runner = runner
	_ = env.run("status")
	if n := neighCalls(runner); n != 0 {
		t.Fatalf("ip neigh calls = %d, want 0 for an offline host", n)
	}
	if env.hostsText(t) != "" {
		t.Fatalf("hosts file changed: %q", env.hostsText(t))
	}
}

func TestStatusResolvesDNSNameBeforeLookup(t *testing.T) {
	env := newTestEnv(t, "", "")
	env.writeSSHConfig(t, "Host nas\n")
	env.app.Runner = neighRunner(map[string]string{"nas": "nas.lan"}, map[string]string{"10.0.0.5": "aa:bb:cc:dd:ee:05"})
	env.app.Prober = fakeProber{pings: map[string]bool{"nas.lan": true}}
	env.app.LookupIP = func(name string) string {
		if name == "nas.lan" {
			return "10.0.0.5"
		}
		return name
	}
	if err := env.run("status"); err != nil {
		t.Fatalf("status: %v", err)
	}
	mustContain(t, env.hostsText(t), "aa:bb:cc:dd:ee:05")
}

func TestStatusLearnsThroughRelay(t *testing.T) {
	env := newTestEnv(t, "Host nas\n    Via        pi\n", "")
	env.writeSSHConfig(t, "Host nas pi\n")
	env.app.Runner = relayNeighRunner(map[string]string{"nas": "192.168.1.50", "pi": "192.168.1.2"}, map[string]string{"192.168.1.50": "aa:bb:cc:dd:ee:50"})
	env.app.Prober = fakeProber{pings: map[string]bool{"192.168.1.50": true}}
	if err := env.run("status", "nas"); err != nil {
		t.Fatalf("status nas: %v", err)
	}
	mustContain(t, env.hostsText(t), "Via        pi\n    Mac        aa:bb:cc:dd:ee:50\n")
}

func TestStatusJSONStaysCleanWhileLearning(t *testing.T) {
	env := newTestEnv(t, "", "")
	env.writeSSHConfig(t, "Host nas\n")
	env.app.Runner = neighRunner(map[string]string{"nas": "10.0.0.5"}, map[string]string{"10.0.0.5": "aa:bb:cc:dd:ee:05"})
	env.app.Prober = fakeProber{pings: map[string]bool{"10.0.0.5": true}}
	if err := env.run("status", "--json"); err != nil {
		t.Fatalf("status --json: %v", err)
	}
	var rows []map[string]any
	if err := json.Unmarshal(env.out.Bytes(), &rows); err != nil {
		t.Fatalf("stdout is not JSON: %v\n%s", err, env.out.String())
	}
	if rows[0]["mac"] != "aa:bb:cc:dd:ee:05" {
		t.Fatalf("mac = %v, want the learned MAC", rows[0]["mac"])
	}
}

func TestLearnMacsTriesAFailedHostOnlyOnce(t *testing.T) {
	env := newTestEnv(t, "", "")
	env.writeSSHConfig(t, "Host nas\n")
	runner := neighRunner(map[string]string{"nas": "10.0.0.5"}, nil)
	env.app.Runner = runner
	hosts := []host.Host{{Name: "nas"}}
	online := []string{"online"}
	env.app.learnMacs(context.Background(), hosts, online)
	env.app.learnMacs(context.Background(), hosts, online)
	if n := neighCalls(runner); n != 1 {
		t.Fatalf("ip neigh calls = %d, want 1", n)
	}
}

func TestStatusJSONMarksWakeOnlyHosts(t *testing.T) {
	env := newTestEnv(t, "Host pc\n    Mac        aa:bb:cc:dd:ee:01\n", "")
	env.writeSSHConfig(t, "Host nas\n")
	if err := env.run("status", "--json"); err != nil {
		t.Fatal(err)
	}
	var rows []map[string]any
	if err := json.Unmarshal(env.out.Bytes(), &rows); err != nil {
		t.Fatal(err)
	}
	got := map[string]any{}
	for _, r := range rows {
		got[r["host"].(string)] = r["wake_only"]
	}
	if got["nas"] != false || got["pc"] != true {
		t.Fatalf("wake_only = %v, want nas=false pc=true", got)
	}
}

func TestNoMacHintOffersStatusAndEdit(t *testing.T) {
	env := newTestEnv(t, "", "")
	env.writeSSHConfig(t, "Host nas\n")
	_ = env.run("nas")
	mustContain(t, env.errb.String(), "wake status nas", "wake edit nas --mac")
}

func TestStatusDoesNotLearnForUnknownGroupMember(t *testing.T) {
	env := newTestEnv(t, "", "g ghost\n")
	env.app.Runner = neighRunner(map[string]string{"ghost": "10.0.0.7"}, map[string]string{"10.0.0.7": "aa:bb:cc:dd:ee:07"})
	env.app.Prober = fakeProber{pings: map[string]bool{"10.0.0.7": true}}
	_ = env.run("status", "g")
	mustNotContain(t, env.hostsText(t), "ghost")
}

func TestStatusLearnsRelayHostEvenWhenLocalPingFails(t *testing.T) {
	env := newTestEnv(t, "Host nas\n    Via        pi\n", "")
	env.writeSSHConfig(t, "Host nas pi\n")
	env.app.Runner = relayNeighRunner(map[string]string{"nas": "192.168.1.50", "pi": "192.168.1.2"}, map[string]string{"192.168.1.50": "aa:bb:cc:dd:ee:50"})
	_ = env.run("status")
	mustContain(t, env.hostsText(t), "aa:bb:cc:dd:ee:50")
}

func TestStatusDoesNotSaveAMacOwnedByAnotherHost(t *testing.T) {
	env := newTestEnv(t, "Host gw\n    Mac        aa:bb:cc:dd:ee:01\n", "")
	env.writeSSHConfig(t, "Host gw vm\n")
	env.app.Runner = neighRunner(map[string]string{"gw": "10.0.0.1", "vm": "10.0.0.1"}, map[string]string{"10.0.0.1": "aa:bb:cc:dd:ee:01"})
	env.app.Prober = fakeProber{pings: map[string]bool{"10.0.0.1": true}}
	_ = env.run("status")
	mustNotContain(t, env.hostsText(t), "Host vm")
	mustContain(t, env.errb.String(), "vm", "already", "gw")
}
