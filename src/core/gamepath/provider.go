package gamepath

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/art-83/elden-guide-desktop/src/contracts"
	"github.com/art-83/elden-guide-desktop/src/core/gamepath/implementations"
)

type Scanner struct {
	provider contracts.LocationProvider
}

func NewScanner(provider contracts.LocationProvider) *Scanner {
	return &Scanner{provider: provider}
}

func NewSystemScanner() *Scanner {
	return NewScanner(implementations.SystemProvider{})
}

const SaveFilename = "ER0000.sl2"

// LauncherSaveFilename keeps sessions opened by the app apart from the regular save.
const LauncherSaveFilename = "BeaconTest.sl2"

type EldenRingPaths struct {
	GameDirectories []string `json:"gameDirectories"`
	SaveDirectories []string `json:"saveDirectories"`
}

var libraryPath = regexp.MustCompile(`(?im)^\s*"path"\s*"([^"]+)"`)

func (s *Scanner) Scan(ctx context.Context) <-chan EldenRingPaths {
	results := make(chan EldenRingPaths, 1)
	go func() {
		defer close(results)
		results <- s.find(ctx)
	}()
	return results
}

func (s *Scanner) find(ctx context.Context) EldenRingPaths {
	paths := EldenRingPaths{GameDirectories: []string{}, SaveDirectories: []string{}}
	seen := make(map[string]bool)
	var libraries []string
	addLibrary := func(root string) {
		if !filepath.IsAbs(root) || ctx.Err() != nil {
			return
		}
		if resolved, err := filepath.EvalSymlinks(root); err == nil && !seen[resolved] {
			seen[resolved] = true
			libraries = append(libraries, filepath.Join(resolved, "steamapps"))
		}
	}
	for _, root := range s.provider.SteamRoots(ctx) {
		addLibrary(root)
	}
	for _, apps := range libraries {
		if ctx.Err() != nil {
			return paths
		}
		data, err := os.ReadFile(filepath.Join(apps, "libraryfolders.vdf"))
		if err != nil {
			continue
		}
		for _, match := range libraryPath.FindAllSubmatch(data, -1) {
			addLibrary(strings.ReplaceAll(string(match[1]), `\\`, `\`))
		}
	}

	addMatch := func(dirs *[]string, directory, name string) {
		if ctx.Err() != nil {
			return
		}
		info, err := os.Stat(filepath.Join(directory, name))
		if err == nil && info.Mode().IsRegular() && !slices.Contains(*dirs, directory) {
			*dirs = append(*dirs, directory)
		}
	}
	for _, apps := range libraries {
		if ctx.Err() != nil {
			return paths
		}
		addMatch(&paths.GameDirectories, filepath.Join(apps, "common", "ELDEN RING", "Game"), "eldenring.exe")
	}
	for _, dir := range s.provider.SaveRoots(libraries) {
		if ctx.Err() != nil {
			break
		}
		if !filepath.IsAbs(dir) {
			continue
		}
		accounts, _ := os.ReadDir(dir)
		for _, account := range accounts {
			if account.IsDir() {
				for _, name := range []string{SaveFilename, LauncherSaveFilename} {
					addMatch(&paths.SaveDirectories, filepath.Join(dir, account.Name()), name)
				}
			}
		}
	}
	return paths
}
