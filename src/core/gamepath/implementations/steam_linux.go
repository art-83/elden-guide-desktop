package implementations

import (
	"context"
	"os"
	"path/filepath"
)

type SystemProvider struct{}

func (SystemProvider) SteamRoots(context.Context) []string {
	var roots []string
	if data := os.Getenv("XDG_DATA_HOME"); data != "" {
		roots = append(roots, filepath.Join(data, "Steam"))
	}
	if home, err := os.UserHomeDir(); err == nil {
		for _, path := range []string{
			".local/share/Steam",
			".steam/steam",
			".steam/root",
			".var/app/com.valvesoftware.Steam/.local/share/Steam",
			"snap/steam/common/.local/share/Steam",
		} {
			roots = append(roots, filepath.Join(home, path))
		}
	}
	return roots
}

func (SystemProvider) SaveRoots(libraries []string) []string {
	var roots []string
	for _, apps := range libraries {
		roots = append(roots, filepath.Join(apps, "compatdata", "1245620", "pfx", "drive_c", "users", "steamuser", "AppData", "Roaming", "EldenRing"))
	}
	return roots
}
