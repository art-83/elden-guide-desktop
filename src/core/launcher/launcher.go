package launcher

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/art-83/elden-guide-desktop/src/core/gamepath"
	"github.com/art-83/elden-guide-desktop/src/models"
)

const (
	library     = "elden_guide_beacon.dll"
	executable  = "eldenring.exe"
	profileName = "session.me3"
	// Another app instance may have staged files that the game has not opened yet.
	staleAfter = 5 * time.Minute
)

type Game interface {
	Running() bool
	Loaded(library string) bool
	Terminate(context.Context, string) error
}

// Options holds the paths and system access used by a Launcher.
type Options struct {
	Root     string
	Cache    string
	Settings string
	Game     Game
	// Library is the beacon library to stage. It defaults to the embedded one.
	Library []byte
	// Find returns the Elden Ring directories known to Steam.
	Find func() []string
	// Supervise builds the process that runs RunSession. It defaults to this executable.
	Supervise func(args ...string) (*exec.Cmd, error)
}

type Launcher struct {
	mu        sync.Mutex
	root      string
	cache     string
	settings  string
	game      Game
	dll       []byte
	find      func() []string
	supervise func(args ...string) (*exec.Cmd, error)
	pick      func() (string, error)
	searched  bool
	standard  bool
	custom    string
	session   string
	seen      bool
	failed    bool
	stopping  bool
}

func New(o Options) *Launcher {
	l := &Launcher{root: o.Root, cache: o.Cache, settings: o.Settings, game: o.Game, find: o.Find, supervise: o.Supervise, dll: o.Library}
	if l.dll == nil {
		l.dll = embeddedLibrary()
	}
	if l.supervise == nil {
		l.supervise = superviseSelf
	}
	l.removeStale()
	return l
}

func (l *Launcher) me3() string { return filepath.Join(l.root, "build", "me3", "bin", me3Name) }

func (l *Launcher) available() bool {
	library, me3 := l.Requirements()
	return l.game != nil && l.cache != "" && library && me3
}

func (l *Launcher) Requirements() (library, me3 bool) {
	info, err := os.Stat(l.me3())
	return len(l.dll) > 0, err == nil && info.Mode().IsRegular()
}

// UsePicker sets the directory dialog once the desktop window is ready.
func (l *Launcher) UsePicker(pick func() (string, error)) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.pick = pick
}

func gameDirectory(selected string) (string, bool) {
	if !filepath.IsAbs(selected) {
		return "", false
	}
	for _, dir := range []string{selected, filepath.Join(selected, "Game"), filepath.Join(selected, "ELDEN RING", "Game")} {
		if info, err := os.Stat(filepath.Join(dir, executable)); err == nil && info.Mode().IsRegular() {
			return dir, true
		}
	}
	return "", false
}

// locate prefers the directory chosen by the user and falls back to Steam.
func (l *Launcher) locate() bool {
	if l.searched {
		return l.standard || l.custom != ""
	}
	l.searched = true
	if data, err := os.ReadFile(l.settings); err == nil {
		var saved struct{ GameDirectory string }
		if json.Unmarshal(data, &saved) == nil {
			l.custom, _ = gameDirectory(saved.GameDirectory)
		}
	}
	l.standard = l.find != nil && len(l.find()) > 0
	return l.standard || l.custom != ""
}

// GameFound searches again after a miss, because the game may have been installed since.
func (l *Launcher) GameFound() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.standard && l.custom == "" {
		l.searched = false
	}
	return l.locate()
}

func (l *Launcher) ChooseDirectory() error {
	l.mu.Lock()
	pick := l.pick
	l.mu.Unlock()
	if pick == nil {
		return errors.New("directory selection is unavailable")
	}
	selected, err := pick()
	if err != nil {
		return fmt.Errorf("select game directory: %w", err)
	}
	if selected == "" {
		return nil
	}
	dir, ok := gameDirectory(selected)
	if !ok {
		return errors.New("eldenring.exe not found in the selected directory")
	}
	data, err := json.Marshal(struct{ GameDirectory string }{dir})
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(l.settings), 0o700); err != nil {
		return fmt.Errorf("save game directory: %w", err)
	}
	if err := os.WriteFile(l.settings, data, 0o600); err != nil {
		return fmt.Errorf("save game directory: %w", err)
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.locate()
	l.custom = dir
	return nil
}

func (l *Launcher) State() models.GameLaunch {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.state()
}

func (l *Launcher) state() models.GameLaunch {
	if !l.available() {
		return models.GameLaunch{Status: models.LaunchUnavailable}
	}
	if l.stopping {
		return models.GameLaunch{Status: models.LaunchStopping}
	}
	running := l.game.Running()
	switch {
	case l.session != "" && running:
		l.seen = true
		return models.GameLaunch{Status: models.LaunchRunning, ModLoaded: l.game.Loaded(filepath.Join(l.session, library))}
	case l.session != "" && !l.seen:
		return models.GameLaunch{Status: models.LaunchStarting}
	case running && activeSession(l.cache, l.game) != "":
		return models.GameLaunch{Status: models.LaunchRunning, ModLoaded: true}
	case l.session != "":
		return models.GameLaunch{Status: models.LaunchStopping}
	case running:
		return models.GameLaunch{Status: models.LaunchExternal}
	case !l.locate():
		return models.GameLaunch{Status: models.LaunchDirectory}
	case l.failed:
		return models.GameLaunch{Status: models.LaunchFailed}
	}
	return models.GameLaunch{Status: models.LaunchIdle}
}

func (l *Launcher) Launch() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	switch l.state().Status {
	case models.LaunchUnavailable:
		return errors.New("game launcher is unavailable")
	case models.LaunchDirectory:
		return errors.New("game directory not found")
	case models.LaunchIdle, models.LaunchFailed:
	default:
		return errors.New("game is already open")
	}
	l.removeStale()
	if err := os.MkdirAll(l.cache, 0o700); err != nil {
		return fmt.Errorf("prepare launcher: %w", err)
	}
	session, err := os.MkdirTemp(l.cache, "session-")
	if err != nil {
		return fmt.Errorf("prepare launcher: %w", err)
	}
	cmd, output, err := l.command(session)
	if err != nil {
		_ = os.RemoveAll(session)
		return fmt.Errorf("start game: %w", err)
	}
	l.session, l.seen, l.failed = session, false, false
	go l.wait(cmd, output, session)
	return nil
}

func (l *Launcher) command(session string) (*exec.Cmd, *os.File, error) {
	target := filepath.Join(session, library)
	if strings.ContainsAny(target, "'\n") {
		return nil, nil, errors.New("unsupported cache path")
	}
	if err := os.WriteFile(target, l.dll, 0o600); err != nil {
		return nil, nil, err
	}
	profile := filepath.Join(session, profileName)
	text := fmt.Sprintf("profileVersion = \"v1\"\nsavefile = %q\nstart_online = false\n\n[[supports]]\ngame = \"eldenring\"\n\n[[natives]]\npath = '%s'\n", gamepath.LauncherSaveFilename, target)
	if err := os.WriteFile(profile, []byte(text), 0o600); err != nil {
		return nil, nil, err
	}
	output, err := os.OpenFile(filepath.Join(l.cache, "launch.log"), os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, nil, err
	}
	args := []string{l.root, session}
	if l.custom != "" {
		args = append(args, filepath.Join(l.custom, executable))
	}
	cmd, err := l.supervise(args...)
	if err != nil {
		_ = output.Close()
		return nil, nil, err
	}
	cmd.Stdout, cmd.Stderr = output, output
	detach(cmd)
	if err := cmd.Start(); err != nil {
		_ = output.Close()
		return nil, nil, err
	}
	return cmd, output, nil
}

func (l *Launcher) wait(cmd *exec.Cmd, output *os.File, session string) {
	err := cmd.Wait()
	_ = output.Close()
	l.mu.Lock()
	defer l.mu.Unlock()
	l.failed = err != nil && !l.seen
	l.session = ""
}

func (l *Launcher) removeStale() {
	if l.game == nil || l.cache == "" || l.game.Running() {
		return
	}
	sessions, _ := filepath.Glob(filepath.Join(l.cache, "session-*"))
	for _, session := range sessions {
		if info, err := os.Lstat(session); err == nil && info.IsDir() && time.Since(info.ModTime()) > staleAfter {
			_ = os.RemoveAll(session)
		}
	}
}

// Stop first requests a normal close from the active character's session.
func (l *Launcher) Stop(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	l.mu.Lock()
	state := l.state()
	session := activeSession(l.cache, l.game)
	if state.Status != models.LaunchRunning || !state.ModLoaded || session == "" || (l.session != "" && l.session != session) {
		l.mu.Unlock()
		return ErrGameClosed
	}
	l.stopping = true
	l.mu.Unlock()
	defer func() { l.mu.Lock(); l.stopping = false; l.mu.Unlock() }()
	_, err := sendSession(ctx, session, request{Operation: operationStop})
	if err != nil {
		return err
	}
	if waitForExit(ctx, l.game, 2*time.Second) {
		return nil
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := l.game.Terminate(ctx, filepath.Join(session, library)); err != nil && l.game.Running() {
		return err
	}
	if !waitForExit(ctx, l.game, 1500*time.Millisecond) {
		return errors.New("game process did not exit")
	}
	return nil
}

func waitForExit(ctx context.Context, game Game, limit time.Duration) bool {
	deadline := time.NewTimer(limit)
	defer deadline.Stop()
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for game.Running() {
		select {
		case <-ctx.Done():
			return false
		case <-deadline.C:
			return !game.Running()
		case <-ticker.C:
		}
	}
	return true
}
