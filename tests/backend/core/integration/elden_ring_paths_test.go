package integration_test

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"

	"github.com/art-83/elden-guide-desktop/src/core/gamepath"
)

type testLocations struct {
	steam   string
	roaming string
}

func (p testLocations) SteamRoots(context.Context) []string {
	return []string{p.steam, p.steam}
}

func (p testLocations) SaveRoots(libraries []string) []string {
	roots := []string{filepath.Join(p.roaming, "EldenRing")}
	for _, apps := range libraries {
		roots = append(roots, filepath.Join(apps, "compatdata/1245620/pfx/drive_c/users/steamuser/AppData/Roaming/EldenRing"))
	}
	return roots
}

func TestFindEldenRing(t *testing.T) {
	// Windows runners return a short path that the scanner resolves.
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	steam := filepath.Join(root, "Steam")
	library := filepath.Join(root, "Steam Library")
	apps := filepath.Join(library, "steamapps")
	roaming := filepath.Join(root, "AppData", "Roaming")
	proton := filepath.Join(apps, "compatdata/1245620/pfx/drive_c/users/steamuser/AppData/Roaming")
	write := func(path, content string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	scanner := gamepath.NewScanner(testLocations{steam: steam, roaming: roaming})
	empty := <-scanner.Scan(t.Context())
	if len(empty.SaveDirectories) != 0 || len(empty.GameDirectories) != 0 {
		t.Fatal("expected no matches before installation")
	}
	write(filepath.Join(steam, "steamapps/libraryfolders.vdf"), `"path" `+strconv.Quote(library))
	game := filepath.Join(apps, "common/ELDEN RING/Game")
	write(filepath.Join(game, "eldenring.exe"), "")
	saves := []string{
		filepath.Join(roaming, "EldenRing/100"),
		filepath.Join(roaming, "EldenRing/200"),
		filepath.Join(proton, "EldenRing/300"),
	}
	for _, dir := range saves {
		write(filepath.Join(dir, "ER0000.sl2"), "")
	}
	write(filepath.Join(saves[0], "BeaconTest.sl2"), "")
	launched := filepath.Join(proton, "EldenRing/350")
	saves = append(saves, launched)
	write(filepath.Join(launched, "BeaconTest.sl2"), "")
	write(filepath.Join(roaming, "EldenRing/400/ER0000.sl2.bak"), "")
	got := <-scanner.Scan(t.Context())
	if !slices.Equal(got.GameDirectories, []string{game}) || !slices.Equal(got.SaveDirectories, saves) {
		t.Fatalf("unexpected matches: %+v", got)
	}
}

func TestCanceledScan(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	results := gamepath.NewSystemScanner().Scan(ctx)
	got := <-results
	if len(got.GameDirectories)+len(got.SaveDirectories) != 0 {
		t.Fatal("canceled scan returned matches")
	}
	if _, ok := <-results; ok {
		t.Fatal("expected a closed channel")
	}
}
