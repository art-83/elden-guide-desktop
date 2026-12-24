package setup

import (
	"os"
	"os/exec"
	"path/filepath"
)

func installDirectories() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	return []string{filepath.Join(home, ".local", "bin")}
}

func hide(*exec.Cmd) {}

// Audio reports the PulseAudio tools used by voice calls.
func (Probe) Audio() bool {
	for _, name := range []string{"parec", "pacat"} {
		if _, err := exec.LookPath(name); err != nil {
			return false
		}
	}
	return true
}
