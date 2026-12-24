package backend_test

import (
	"context"
	"slices"
	"testing"

	"github.com/art-83/elden-guide-desktop/src/core/gamepath/implementations"
)

func TestWindowsLocations(t *testing.T) {
	t.Setenv("ProgramFiles(x86)", `C:\Programs x86`)
	t.Setenv("ProgramFiles", `C:\Programs`)
	t.Setenv("LOCALAPPDATA", `D:\Local`)
	t.Setenv("APPDATA", `D:\Roaming`)
	t.Setenv("USERPROFILE", `C:\Users\Test`)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	p := implementations.SystemProvider{}
	want := []string{`C:\Programs x86\Steam`, `C:\Programs\Steam`, `D:\Local\Steam`}
	if got := p.SteamRoots(ctx); !slices.Equal(got, want) {
		t.Fatalf("unexpected Steam roots %v", got)
	}
	if got := p.SaveRoots(nil); !slices.Equal(got, []string{`D:\Roaming\EldenRing`}) {
		t.Fatalf("unexpected save roots %v", got)
	}
	t.Setenv("APPDATA", "")
	if got := p.SaveRoots(nil); !slices.Equal(got, []string{`C:\Users\Test\AppData\Roaming\EldenRing`}) {
		t.Fatalf("unexpected fallback %v", got)
	}
}
