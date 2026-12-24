package implementations

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

type SystemProvider struct{}

func (SystemProvider) SteamRoots(ctx context.Context) []string {
	var roots []string
	for _, key := range []string{"ProgramFiles(x86)", "ProgramFiles", "LOCALAPPDATA"} {
		if base := os.Getenv(key); base != "" {
			roots = append(roots, filepath.Join(base, "Steam"))
		}
	}
	cmd := exec.CommandContext(ctx, "reg.exe", "query", `HKCU\Software\Valve\Steam`, "/v", "SteamPath")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if output, err := cmd.Output(); err == nil {
		if _, path, ok := strings.Cut(string(output), "REG_SZ"); ok {
			roots = append(roots, filepath.FromSlash(strings.TrimSpace(path)))
		}
	}
	return roots
}

func (SystemProvider) SaveRoots([]string) []string {
	roaming := os.Getenv("APPDATA")
	if roaming == "" {
		if home, err := os.UserHomeDir(); err == nil {
			roaming = filepath.Join(home, "AppData", "Roaming")
		}
	}
	if roaming == "" {
		return nil
	}
	return []string{filepath.Join(roaming, "EldenRing")}
}
