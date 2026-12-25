package config

import (
	"testing"

	"github.com/DiegoHeer/wakelab/internal/host"
)

func TestParseHostsReadsIgnore(t *testing.T) {
	hosts := ParseHosts("Host github.com\n    Ignore yes\nHost nas\n    Ignore no\n")
	if !hosts[0].Ignored || hosts[1].Ignored {
		t.Fatalf("Ignored = %v, %v; want true, false", hosts[0].Ignored, hosts[1].Ignored)
	}
}

func TestAppendHostWithoutMacHasNoMacLine(t *testing.T) {
	got := AppendHost("", host.Host{Name: "nas", Via: "pi"})
	want := "Host nas\n    Via        pi\n\n"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestAppendHostIgnoredWritesIgnoreLine(t *testing.T) {
	got := AppendHost("", host.Host{Name: "gh", Ignored: true})
	want := "Host gh\n    Ignore     yes\n\n"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestSetKeyReplacesExistingLine(t *testing.T) {
	text := "Host nas\n    mac        aa:aa:aa:aa:aa:aa\n    Port       80\n"
	got := SetKey(text, "nas", "Mac", "bb:bb:bb:bb:bb:bb")
	want := "Host nas\n    Mac        bb:bb:bb:bb:bb:bb\n    Port       80\n"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestSetKeyAddsLineAfterLastKeyOfBlock(t *testing.T) {
	text := "Host nas\n    Via        pi\n\n# keep me\nHost box\n    Mac        cc:cc:cc:cc:cc:cc\n"
	got := SetKey(text, "nas", "Mac", "aa:bb:cc:dd:ee:ff")
	want := "Host nas\n    Via        pi\n    Mac        aa:bb:cc:dd:ee:ff\n\n# keep me\nHost box\n    Mac        cc:cc:cc:cc:cc:cc\n"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestSetKeyCreatesMissingBlock(t *testing.T) {
	got := SetKey("Host box\n    Mac        cc:cc:cc:cc:cc:cc\n", "nas", "Ignore", "yes")
	want := "Host box\n    Mac        cc:cc:cc:cc:cc:cc\nHost nas\n    Ignore     yes\n\n"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestUnsetKeyRemovesLineAndKeepsBlock(t *testing.T) {
	text := "Host nas\n    Mac        aa:aa:aa:aa:aa:aa\n    Ignore     yes\n"
	got := UnsetKey(text, "nas", "ignore")
	want := "Host nas\n    Mac        aa:aa:aa:aa:aa:aa\n"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestUnsetKeyKeepsBlockLeftEmpty(t *testing.T) {
	text := "Host gh\n    Ignore     yes\n\nHost box\n    Mac        cc:cc:cc:cc:cc:cc\n"
	got := UnsetKey(text, "gh", "Ignore")
	want := "Host gh\n\nHost box\n    Mac        cc:cc:cc:cc:cc:cc\n"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
