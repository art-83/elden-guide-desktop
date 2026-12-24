package backend_test

import (
	"encoding/binary"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/art-83/elden-guide-desktop/src/core/launcher"
	"github.com/art-83/elden-guide-desktop/src/models"
	"github.com/art-83/elden-guide-desktop/src/services/game"
)

func launcherFiles(t *testing.T, script string) (root, cache string) {
	t.Helper()
	root, cache = t.TempDir(), filepath.Join(t.TempDir(), "cache")
	for path, content := range map[string]string{
		"build/me3/bin/me3": "#!/bin/sh\n" + script,
	} {
		path = filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	return root, cache
}

// TestMain lets the test binary act as the supervising process.
func TestMain(m *testing.M) {
	if dir := os.Getenv("ELDEN_GUIDE_FAKE_GAME"); dir != "" {
		if launcher.RunSession(fakeGame(dir), os.Args[1:]) != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func supervise(game fakeGame) func(...string) (*exec.Cmd, error) {
	return func(args ...string) (*exec.Cmd, error) {
		cmd := exec.Command(os.Args[0], args...)
		cmd.Env = append(os.Environ(), "ELDEN_GUIDE_FAKE_GAME="+string(game))
		return cmd, nil
	}
}

func newLauncher(t *testing.T, root, cache string, game fakeGame) *launcher.Launcher {
	t.Helper()
	return launcher.New(launcher.Options{Root: root, Cache: cache, Settings: filepath.Join(t.TempDir(), "launcher.json"),
		Game: game, Library: []byte("synthetic library"), Supervise: supervise(game), Find: func() []string { return []string{"/steam/game"} }})
}

func waitStatus(t *testing.T, l *launcher.Launcher, want string) models.GameLaunch {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if state := l.State(); state.Status == want {
			return state
		}
	}
	t.Fatalf("status %q, want %q", l.State().Status, want)
	return models.GameLaunch{}
}

func sessions(t *testing.T, cache string) []string {
	t.Helper()
	found, err := filepath.Glob(filepath.Join(cache, "session-*"))
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func TestLauncherStagesAndRemovesLibrary(t *testing.T) {
	root, cache := launcherFiles(t, `echo "$@" >"$PWD/args"; cp "$5" "$PWD/profile"; while [ ! -e "$PWD/stop" ]; do sleep 0.02; done`)
	game := newFakeGame(t)
	l := newLauncher(t, root, cache, game)
	if l.State().Status != models.LaunchIdle {
		t.Fatal(l.State())
	}
	if err := l.Launch(); err != nil {
		t.Fatal(err)
	}
	if l.State().Status != models.LaunchStarting || l.Launch() == nil {
		t.Fatal("second launch accepted")
	}
	game.set(t, "running", true)
	if waitStatus(t, l, models.LaunchRunning).ModLoaded {
		t.Fatal("library reported before loading")
	}
	game.set(t, "loaded", true)
	if !l.State().ModLoaded {
		t.Fatal("loaded library not reported")
	}
	staged := sessions(t, cache)
	if len(staged) != 1 {
		t.Fatal(staged)
	}
	data, err := os.ReadFile(filepath.Join(staged[0], "elden_guide_beacon.dll"))
	if err != nil || string(data) != "synthetic library" {
		t.Fatal(string(data), err)
	}
	profile := filepath.Join(root, "build/me3/profile")
	var text []byte
	for range 200 {
		if text, _ = os.ReadFile(profile); len(text) > 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !strings.Contains(string(text), "start_online = false") || !strings.Contains(string(text), staged[0]) || !strings.Contains(string(text), "BeaconTest.sl2") {
		t.Fatal(string(text))
	}
	if err := os.WriteFile(filepath.Join(staged[0], "elden_guide_beacon.log"), []byte("result"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "build/me3/stop"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	time.Sleep(100 * time.Millisecond)
	if len(sessions(t, cache)) != 1 {
		t.Fatal("library removed while the game was open")
	}
	game.set(t, "running", false)
	waitStatus(t, l, models.LaunchIdle)
	if left := sessions(t, cache); len(left) != 0 {
		t.Fatal(left)
	}
	if data, err := os.ReadFile(filepath.Join(cache, "beacon.log")); err != nil || string(data) != "result" {
		t.Fatal(string(data), err)
	}
}

func TestLauncherFailureAndExternalGame(t *testing.T) {
	root, cache := launcherFiles(t, "exit 3")
	game := newFakeGame(t)
	l := newLauncher(t, root, cache, game)
	if err := l.Launch(); err != nil {
		t.Fatal(err)
	}
	waitStatus(t, l, models.LaunchFailed)
	if len(sessions(t, cache)) != 0 {
		t.Fatal("failed session kept")
	}
	game.set(t, "running", true)
	if l.State().Status != models.LaunchExternal || l.Launch() == nil {
		t.Fatal("launch accepted while another game was open")
	}
}

func TestLauncherRemovesStaleSessions(t *testing.T) {
	root, cache := launcherFiles(t, "exit 0")
	old, recent := filepath.Join(cache, "session-old"), filepath.Join(cache, "session-new")
	for _, dir := range []string{old, recent} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	past := time.Now().Add(-time.Hour)
	if err := os.Chtimes(old, past, past); err != nil {
		t.Fatal(err)
	}
	game := newFakeGame(t)
	game.set(t, "running", true)
	newLauncher(t, root, cache, game)
	if len(sessions(t, cache)) != 2 {
		t.Fatal("session removed while the game was open")
	}
	game.set(t, "running", false)
	newLauncher(t, root, cache, game)
	if left := sessions(t, cache); len(left) != 1 || left[0] != recent {
		t.Fatal(left)
	}
}

func TestLauncherAsksForGameDirectory(t *testing.T) {
	root, cache := launcherFiles(t, `echo "$@" >"$PWD/args"`)
	install := filepath.Join(t.TempDir(), "ELDEN RING")
	dir := filepath.Join(install, "Game")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "eldenring.exe"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	// The launcher must work without write access to the game directory.
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
	game := newFakeGame(t)
	options := launcher.Options{Root: root, Cache: cache, Settings: filepath.Join(t.TempDir(), "config", "launcher.json"),
		Game: game, Library: []byte("synthetic library"), Supervise: supervise(game), Find: func() []string { return nil }}
	l := launcher.New(options)
	if l.State().Status != models.LaunchDirectory || l.Launch() == nil || l.ChooseDirectory() == nil {
		t.Fatal("missing game directory ignored")
	}
	for _, selected := range []string{"", t.TempDir()} {
		l.UsePicker(func() (string, error) { return selected, nil })
		if err := l.ChooseDirectory(); (err == nil) != (selected == "") {
			t.Fatal(selected, err)
		}
		if l.State().Status != models.LaunchDirectory {
			t.Fatal("invalid directory accepted")
		}
	}
	l.UsePicker(func() (string, error) { return install, nil })
	if err := l.ChooseDirectory(); err != nil || l.State().Status != models.LaunchIdle {
		t.Fatal(err, l.State())
	}
	saved := launcher.New(options)
	if err := saved.Launch(); err != nil {
		t.Fatal("saved directory not reused:", err)
	}
	waitStatus(t, saved, models.LaunchIdle)
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 1 || files[0].Name() != "eldenring.exe" {
		t.Fatal("game directory changed:", files, err)
	}
	args, err := os.ReadFile(filepath.Join(root, "build/me3/args"))
	if err != nil || !strings.Contains(string(args), "--exe "+filepath.Join(dir, "eldenring.exe")) {
		t.Fatal(string(args), err)
	}
}

func TestSessionCleanupOutlivesTheApp(t *testing.T) {
	root, cache := launcherFiles(t, "sleep 0.2")
	game := newFakeGame(t)
	first := newLauncher(t, root, cache, game)
	if err := first.Launch(); err != nil {
		t.Fatal(err)
	}
	game.set(t, "running", true)
	game.set(t, "loaded", true)
	// A reopened app recognizes the session started by the previous one.
	second := newLauncher(t, root, cache, game)
	if state := waitStatus(t, second, models.LaunchRunning); !state.ModLoaded || second.Launch() == nil {
		t.Fatal(state)
	}
	game.set(t, "running", false)
	for deadline := time.Now().Add(5 * time.Second); len(sessions(t, cache)) > 0; time.Sleep(20 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("library kept after the game closed")
		}
	}
}

func TestRunSessionRejectsOtherDirectories(t *testing.T) {
	dir := t.TempDir()
	for _, args := range [][]string{nil, {dir}, {dir, dir}, {dir, filepath.Join(dir, "session-missing")}} {
		if launcher.RunSession(newFakeGame(t), args) == nil {
			t.Fatal("accepted", args)
		}
	}
	if _, err := os.Stat(dir); err != nil {
		t.Fatal("unrelated directory removed")
	}
}

func TestStopGameSession(t *testing.T) {
	root, cache := launcherFiles(t, "exit 0")
	process := newFakeGame(t)
	l := newLauncher(t, root, cache, process)
	stop := game.Stop{Context: t.Context(), Launcher: l}
	if _, err := stop.Execute(); err == nil {
		t.Fatal("stopped while idle")
	}
	process.set(t, "running", true)
	if _, err := stop.Execute(); err == nil {
		t.Fatal("external game accepted")
	}
	session := filepath.Join(cache, "session-test")
	if err := os.MkdirAll(session, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(session, "elden_guide_beacon.dll"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	process.set(t, "loaded", true)
	if _, err := stop.Execute("unexpected"); err == nil {
		t.Fatal("stop must reject arguments")
	}
	refused := answer(t, session, 2)
	if _, err := stop.Execute(); err == nil || !strings.Contains(err.Error(), "no character") {
		t.Fatal(err)
	}
	<-refused
	if l.State().Status != models.LaunchRunning {
		t.Fatal("rejected request changed status")
	}
	accepted := answer(t, session, 0)
	done := make(chan error, 1)
	go func() { _, err := stop.Execute(); done <- err }()
	req := <-accepted
	if binary.LittleEndian.Uint32(req[16:]) != 4 {
		t.Fatal("wrong operation")
	}
	if l.State().Status != models.LaunchStopping || l.Launch() == nil || l.Stop(t.Context()) == nil {
		t.Fatal("duplicate operation during shutdown")
	}
	if err := <-done; err != nil || process.Running() {
		t.Fatal("failed to terminate process", err)
	}
	process.set(t, "loaded", false)
	process.set(t, "running", false)
	if l.State().Status != models.LaunchIdle {
		t.Fatal(l.State())
	}
}

func TestStopGameGracefulExit(t *testing.T) {
	root, cache := launcherFiles(t, "exit 0")
	process := newFakeGame(t)
	l := newLauncher(t, root, cache, process)
	session := filepath.Join(cache, "session-graceful")
	if err := os.MkdirAll(session, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(session, "elden_guide_beacon.dll"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	process.set(t, "running", true)
	process.set(t, "loaded", true)
	accepted := answer(t, session, 0)
	done := make(chan error, 1)
	go func() { done <- l.Stop(t.Context()) }()
	<-accepted
	process.set(t, "running", false)
	select {
	case err := <-done:
		if err != nil || l.State().Status != models.LaunchIdle {
			t.Fatal(err, l.State())
		}
	case <-time.After(time.Second):
		t.Fatal("normal shutdown waited for force timeout")
	}
}

func TestLauncherFindsGameInstalledLater(t *testing.T) {
	root, cache := launcherFiles(t, "exit 0")
	var steam []string
	searches := 0
	l := launcher.New(launcher.Options{Root: root, Cache: cache, Game: newFakeGame(t), Library: []byte("synthetic library"),
		Find: func() []string { searches++; return steam }})
	if l.GameFound() || l.State().Status != models.LaunchDirectory {
		t.Fatal("found a missing game")
	}
	steam = []string{"/steam/game"}
	for range 2 {
		if !l.GameFound() {
			t.Fatal("missed the installed game")
		}
	}
	if searches != 2 {
		t.Fatal("unexpected searches:", searches)
	}
	if l.State().Status != models.LaunchIdle {
		t.Fatal(l.State())
	}
}
