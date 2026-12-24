package launcher

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// SessionFlag makes the desktop executable supervise one game session. A separate
// process removes the staged library even when the desktop app closes first.
const SessionFlag = "--game-session"

// CacheDirectory holds the staged sessions. It is empty when the user has no cache directory.
func CacheDirectory() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "elden-guide", "launcher")
}

func superviseSelf(args ...string) (*exec.Cmd, error) {
	self, err := os.Executable()
	if err != nil {
		return nil, err
	}
	return exec.Command(self, append([]string{SessionFlag}, args...)...), nil
}

// RunSession starts the game, waits for it to close and removes the session.
// The arguments are the app root, the session directory and an optional game executable.
func RunSession(game Game, args []string) error {
	if len(args) < 2 || len(args) > 3 || !strings.HasPrefix(filepath.Base(args[1]), "session-") {
		return errors.New("invalid game session")
	}
	root, session := args[0], args[1]
	if info, err := os.Stat(filepath.Join(session, library)); err != nil || !info.Mode().IsRegular() {
		return errors.New("game session has no library")
	}
	defer finish(session)
	bin := filepath.Join(root, "build", "me3", "bin")
	options := append(me3Arguments(bin), "launch", "-p", filepath.Join(session, profileName))
	if len(args) == 3 {
		options = append(options, "--exe", args[2])
	}
	cmd := exec.Command(filepath.Join(bin, me3Name), options...)
	cmd.Dir = filepath.Dir(bin)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	hide(cmd)
	err := cmd.Run()
	for game.Running() {
		time.Sleep(time.Second)
	}
	return err
}

func finish(session string) {
	if data, err := os.ReadFile(filepath.Join(session, strings.TrimSuffix(library, ".dll")+".log")); err == nil {
		_ = os.WriteFile(filepath.Join(filepath.Dir(session), "beacon.log"), data, 0o600)
	}
	// Windows can hold the library briefly after the game exits.
	for range 10 {
		if os.RemoveAll(session) == nil {
			return
		}
		time.Sleep(500 * time.Millisecond)
	}
}
