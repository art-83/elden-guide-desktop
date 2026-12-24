package contracts

import (
	"context"

	"github.com/art-83/elden-guide-desktop/src/models"
)

type LauncherFiles interface {
	// Requirements reports the embedded beacon library and the me3 executable.
	Requirements() (library, me3 bool)
	// GameFound reports a game folder known to Steam or chosen by the user.
	GameFound() bool
}

// ToolInstaller downloads the pinned me3 release.
type ToolInstaller interface {
	Install(context.Context) error
	Cancel()
	Progress() models.SetupProgress
	Size() int64
}

type AssistantProbe interface {
	Check(ctx context.Context, name string) (models.AssistantCheck, error)
	Audio() bool
}
