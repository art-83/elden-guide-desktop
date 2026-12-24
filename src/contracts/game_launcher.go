package contracts

import (
	"context"

	"github.com/art-83/elden-guide-desktop/src/models"
)

type GameLauncher interface {
	Launch() error
	Stop(context.Context) error
	ChooseDirectory() error
	State() models.GameLaunch
}

type GameActivityReader interface {
	Activity(context.Context) models.GameActivity
}

type GameFrameSource interface {
	CaptureGame(context.Context) (models.GameFrame, error)
}
