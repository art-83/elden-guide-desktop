package setup

import (
	"context"
	"errors"
	"runtime"

	"github.com/art-83/elden-guide-desktop/src/contracts"
	"github.com/art-83/elden-guide-desktop/src/models"
)

type State struct {
	Launcher  contracts.LauncherFiles
	Installer contracts.ToolInstaller
	Probe     contracts.AssistantProbe
}

func (s State) Execute(args ...any) (any, error) {
	if len(args) != 0 {
		return nil, errors.New("setup.state takes no arguments")
	}
	library, me3 := s.Launcher.Requirements()
	return models.SetupState{
		Platform: runtime.GOOS, Beacons: library, Launcher: me3, Game: s.Launcher.GameFound(),
		LauncherSize: s.Installer.Size(), Audio: s.Probe.Audio(),
	}, nil
}

type CheckAssistant struct {
	Context context.Context
	Probe   contracts.AssistantProbe
}

func (s CheckAssistant) Execute(args ...any) (any, error) {
	if len(args) != 1 || args[0] != "codex" && args[0] != "antigravity" {
		return nil, errors.New("setup.check_assistant needs codex or antigravity")
	}
	return s.Probe.Check(s.Context, args[0].(string))
}

type InstallLauncher struct {
	Context   context.Context
	Installer contracts.ToolInstaller
}

func (s InstallLauncher) Execute(args ...any) (any, error) {
	if len(args) != 0 {
		return nil, errors.New("setup.install_launcher takes no arguments")
	}
	return nil, s.Installer.Install(s.Context)
}

type Progress struct{ Installer contracts.ToolInstaller }

func (s Progress) Execute(args ...any) (any, error) {
	if len(args) != 0 {
		return nil, errors.New("setup.progress takes no arguments")
	}
	return s.Installer.Progress(), nil
}

type Cancel struct{ Installer contracts.ToolInstaller }

func (s Cancel) Execute(args ...any) (any, error) {
	if len(args) != 0 {
		return nil, errors.New("setup.cancel takes no arguments")
	}
	s.Installer.Cancel()
	return nil, nil
}
