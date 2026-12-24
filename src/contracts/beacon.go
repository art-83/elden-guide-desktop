package contracts

import (
	"context"

	"github.com/art-83/elden-guide-desktop/src/models"
)

// GameBeacons changes the running game. Implementations refuse every request
// when the game is closed or no character is active.
type GameBeacons interface {
	List(context.Context) (models.GameBeacons, error)
	Add(ctx context.Context, layer uint32, point models.MapPoint) (uint32, models.GameBeacons, error)
	Remove(ctx context.Context, id uint32) (models.GameBeacons, error)
}

type BeaconMap interface {
	MapPointReader
	OverlandLocation(context.Context, string) (string, error)
	MapFrame(context.Context, string) (*models.MapFrame, error)
}
