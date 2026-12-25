package config

import (
	"reflect"
	"testing"

	"github.com/DiegoHeer/wakelab/internal/host"
)

func TestMergeSSHFirstThenWakeOnly(t *testing.T) {
	wol := []host.Host{
		{Name: "pc", Mac: "aa:aa:aa:aa:aa:aa"},
		{Name: "nas", Mac: "bb:bb:bb:bb:bb:bb", Via: "pi"},
	}
	got := Merge([]string{"pi", "nas"}, wol)
	want := []host.Host{
		{Name: "pi"},
		{Name: "nas", Mac: "bb:bb:bb:bb:bb:bb", Via: "pi"},
		{Name: "pc", Mac: "aa:aa:aa:aa:aa:aa", WakeOnly: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Merge = %+v\nwant   %+v", got, want)
	}
}

func TestMergeKeepsFirstOfDuplicateBlocks(t *testing.T) {
	wol := []host.Host{{Name: "pc", Mac: "aa:aa:aa:aa:aa:aa"}, {Name: "pc", Mac: "cc:cc:cc:cc:cc:cc"}}
	got := Merge(nil, wol)
	if len(got) != 1 || got[0].Mac != "aa:aa:aa:aa:aa:aa" {
		t.Fatalf("Merge = %+v, want one pc with the first MAC", got)
	}
}

func TestResolveAllSkipsIgnored(t *testing.T) {
	hosts := []host.Host{{Name: "nas"}, {Name: "github.com", Ignored: true}}
	got, ok := Resolve("all", hosts, nil)
	if !ok || !reflect.DeepEqual(got, []string{"nas"}) {
		t.Fatalf("Resolve(all) = %v, %v; want [nas]", got, ok)
	}
	if got, ok := Resolve("github.com", hosts, nil); !ok || got[0] != "github.com" {
		t.Fatalf("Resolve(github.com) = %v, %v; ignored host must resolve by name", got, ok)
	}
}
