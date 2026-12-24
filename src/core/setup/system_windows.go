package setup

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

func installDirectories() []string {
	local := os.Getenv("LOCALAPPDATA")
	if local == "" {
		return nil
	}
	return []string{filepath.Join(local, "Programs", "OpenAI", "Codex", "bin"), filepath.Join(local, "agy", "bin")}
}

func hide(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true} }

// Audio needs no extra tools on Windows.
func (Probe) Audio() bool { return true }
