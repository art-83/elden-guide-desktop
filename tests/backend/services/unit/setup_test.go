package services_test

import (
	"context"
	"testing"

	"github.com/art-83/elden-guide-desktop/src/contracts"
	"github.com/art-83/elden-guide-desktop/src/models"
	"github.com/art-83/elden-guide-desktop/src/services/setup"
)

type setupFake struct{ installs, cancels int }

func (*setupFake) Requirements() (bool, bool)      { return true, false }
func (*setupFake) GameFound() bool                 { return true }
func (f *setupFake) Install(context.Context) error { f.installs++; return nil }
func (f *setupFake) Cancel()                       { f.cancels++ }
func (*setupFake) Progress() models.SetupProgress {
	return models.SetupProgress{Running: true, Done: 1, Total: 2}
}
func (*setupFake) Size() int64 { return 9 }
func (*setupFake) Audio() bool { return true }
func (*setupFake) Check(_ context.Context, name string) (models.AssistantCheck, error) {
	return models.AssistantCheck{Status: models.AssistantReady, Version: name}, nil
}

func TestSetupServices(t *testing.T) {
	f := &setupFake{}
	state, err := setup.State{Launcher: f, Installer: f, Probe: f}.Execute()
	if s, ok := state.(models.SetupState); err != nil || !ok || !s.Beacons || s.Launcher || !s.Game || s.LauncherSize != 9 || !s.Audio || s.Platform == "" {
		t.Fatal(state, err)
	}
	check := setup.CheckAssistant{Context: t.Context(), Probe: f}
	if got, err := check.Execute("codex"); err != nil || got.(models.AssistantCheck).Version != "codex" {
		t.Fatal(got, err)
	}
	for _, args := range [][]any{nil, {"sh"}, {1}, {"codex", "codex"}} {
		if _, err := check.Execute(args...); err == nil {
			t.Fatal("accepted", args)
		}
	}
	if got, err := (setup.Progress{Installer: f}).Execute(); err != nil || got.(models.SetupProgress).Done != 1 {
		t.Fatal(got, err)
	}
	for _, s := range []contracts.Service{
		setup.State{Launcher: f, Installer: f, Probe: f}, setup.Progress{Installer: f},
		setup.InstallLauncher{Context: t.Context(), Installer: f}, setup.Cancel{Installer: f},
	} {
		if _, err := s.Execute("https://example.org"); err == nil {
			t.Fatalf("%T accepted arguments", s)
		}
	}
	_, _ = setup.InstallLauncher{Context: t.Context(), Installer: f}.Execute()
	_, _ = setup.Cancel{Installer: f}.Execute()
	if f.installs != 1 || f.cancels != 1 {
		t.Fatal(f)
	}
}
