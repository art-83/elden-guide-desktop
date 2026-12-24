package backend_test

import (
	"context"
	"testing"

	"github.com/art-83/elden-guide-desktop/src/core/gamepath"
)

type relativeLocations struct {
	libraries []string
}

func (*relativeLocations) SteamRoots(context.Context) []string {
	return []string{"", "relative/steam"}
}

func (p *relativeLocations) SaveRoots(libraries []string) []string {
	p.libraries = libraries
	return []string{"", "relative/save"}
}

func TestScannerRejectsRelativeLocations(t *testing.T) {
	provider := &relativeLocations{}
	results := gamepath.NewScanner(provider).Scan(t.Context())
	paths, ok := <-results
	if !ok || len(provider.libraries) != 0 || len(paths.GameDirectories) != 0 || len(paths.SaveDirectories) != 0 {
		t.Fatalf("unexpected locations: %+v", paths)
	}
	if _, ok := <-results; ok {
		t.Fatal("expected a single scan result")
	}
}
