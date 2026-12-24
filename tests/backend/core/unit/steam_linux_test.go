package backend_test

import (
	"slices"
	"testing"

	"github.com/art-83/elden-guide-desktop/src/core/gamepath/implementations"
)

func TestLinuxLocations(t *testing.T) {
	t.Setenv("HOME", "/users/test")
	t.Setenv("XDG_DATA_HOME", "/data")
	p := implementations.SystemProvider{}
	want := []string{"/data/Steam", "/users/test/.local/share/Steam", "/users/test/.steam/steam", "/users/test/.steam/root", "/users/test/.var/app/com.valvesoftware.Steam/.local/share/Steam", "/users/test/snap/steam/common/.local/share/Steam"}
	if got := p.SteamRoots(t.Context()); !slices.Equal(got, want) {
		t.Fatalf("unexpected roots %v", got)
	}
	t.Setenv("XDG_DATA_HOME", "")
	if got := p.SteamRoots(t.Context()); !slices.Equal(got, want[1:]) {
		t.Fatalf("unexpected defaults %v", got)
	}
	suffix := "/compatdata/1245620/pfx/drive_c/users/steamuser/AppData/Roaming/EldenRing"
	if got := p.SaveRoots([]string{"/a", "/b"}); !slices.Equal(got, []string{"/a" + suffix, "/b" + suffix}) {
		t.Fatalf("unexpected Proton directories %v", got)
	}
}
