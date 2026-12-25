package sshconfig

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestHostsListsConcreteNamesInOrder(t *testing.T) {
	cfg := filepath.Join(t.TempDir(), "config")
	write(t, cfg, `Host nas
    HostName 192.168.1.50
Host desktop laptop
host *.lan
    User x
Host !bad gpu?
HOST nas
`)
	want := []string{"nas", "desktop", "laptop"}
	if got := Hosts(cfg); !reflect.DeepEqual(got, want) {
		t.Fatalf("Hosts = %v, want %v", got, want)
	}
}

func TestHostsAcceptsEqualsTabsCRLFAndTrailingComments(t *testing.T) {
	cfg := filepath.Join(t.TempDir(), "config")
	write(t, cfg, "Host=nas\r\nHost\tpi # my pi\r\nHost = box\r\n# Host commented\r\n")
	want := []string{"nas", "pi", "box"}
	if got := Hosts(cfg); !reflect.DeepEqual(got, want) {
		t.Fatalf("Hosts = %v, want %v", got, want)
	}
}

func TestHostsSkipsMatchBlocks(t *testing.T) {
	cfg := filepath.Join(t.TempDir(), "config")
	write(t, cfg, "Match host nas exec true\n    User x\nHost pi\n")
	if got := Hosts(cfg); !reflect.DeepEqual(got, []string{"pi"}) {
		t.Fatalf("Hosts = %v, want [pi]", got)
	}
}

func TestHostsFollowsIncludeRelativeAndGlobSorted(t *testing.T) {
	dir := t.TempDir()
	cfg := filepath.Join(dir, "config")
	write(t, cfg, "Include config.d/*\nHost main\n")
	write(t, filepath.Join(dir, "config.d", "b"), "Host bee\n")
	write(t, filepath.Join(dir, "config.d", "a"), "Host ant\nInclude nested\n")
	write(t, filepath.Join(dir, "nested"), "Host deep\n")
	want := []string{"ant", "deep", "bee", "main"}
	if got := Hosts(cfg); !reflect.DeepEqual(got, want) {
		t.Fatalf("Hosts = %v, want %v", got, want)
	}
}

func TestHostsExpandsTildeInInclude(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	cfg := filepath.Join(t.TempDir(), "config")
	write(t, cfg, "Include ~/extra.conf\n")
	write(t, filepath.Join(home, "extra.conf"), "Host far\n")
	if got := Hosts(cfg); !reflect.DeepEqual(got, []string{"far"}) {
		t.Fatalf("Hosts = %v, want [far]", got)
	}
}

func TestHostsSurvivesSelfIncludeAndMissingFiles(t *testing.T) {
	dir := t.TempDir()
	cfg := filepath.Join(dir, "config")
	write(t, cfg, "Host one\nInclude config\nInclude nope/*\nInclude missing.conf\n")
	if got := Hosts(cfg); !reflect.DeepEqual(got, []string{"one"}) {
		t.Fatalf("Hosts = %v, want [one]", got)
	}
}

func TestHostsMissingFileIsNil(t *testing.T) {
	if got := Hosts(filepath.Join(t.TempDir(), "none")); got != nil {
		t.Fatalf("Hosts = %v, want nil", got)
	}
}

func TestHostsReadsEachFileOnceEvenWithRepeatedSelfIncludes(t *testing.T) {
	dir := t.TempDir()
	cfg := filepath.Join(dir, "config")
	write(t, cfg, "Host top\nInclude config\nInclude config\nInclude "+cfg+"\n")
	done := make(chan []string, 1)
	go func() { done <- Hosts(cfg) }()
	select {
	case got := <-done:
		if !reflect.DeepEqual(got, []string{"top"}) {
			t.Fatalf("Hosts = %v, want [top]", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Hosts hangs on repeated self-includes")
	}
}
