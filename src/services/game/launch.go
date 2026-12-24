package game

import (
	"context"
	"errors"

	"github.com/art-83/elden-guide-desktop/src/contracts"
)

type Launch struct{ Launcher contracts.GameLauncher }
type ChooseDirectory struct{ Launcher contracts.GameLauncher }
type State struct{ Launcher contracts.GameLauncher }

func (s Launch) Execute(args ...any) (any, error) {
	if len(args) != 0 {
		return nil, errors.New("game.launch takes no arguments")
	}
	if err := s.Launcher.Launch(); err != nil {
		return nil, err
	}
	return s.Launcher.State(), nil
}

func (s ChooseDirectory) Execute(args ...any) (any, error) {
	if len(args) != 0 {
		return nil, errors.New("game.choose_directory takes no arguments")
	}
	if err := s.Launcher.ChooseDirectory(); err != nil {
		return nil, err
	}
	return s.Launcher.State(), nil
}

func (s State) Execute(args ...any) (any, error) {
	if len(args) != 0 {
		return nil, errors.New("game.state takes no arguments")
	}
	return s.Launcher.State(), nil
}

type Stop struct {
	Context  context.Context
	Launcher contracts.GameLauncher
}

func (s Stop) Execute(args ...any) (any, error) {
	if len(args) != 0 {
		return nil, errors.New("game.stop takes no arguments")
	}
	if err := s.Launcher.Stop(s.Context); err != nil {
		return nil, err
	}
	return s.Launcher.State(), nil
}
