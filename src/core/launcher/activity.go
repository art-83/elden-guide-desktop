package launcher

import (
	"context"
	"errors"
	"time"

	"github.com/art-83/elden-guide-desktop/src/models"
)

func (b Beacons) Activity(ctx context.Context) models.GameActivity {
	if b.game == nil || !b.game.Running() {
		return models.GameActivity{WorldStatus: "inactive"}
	}
	state := models.GameActivity{Running: true, WorldStatus: "unknown", ModLoaded: activeSession(b.cache, b.game) != ""}
	if !state.ModLoaded || ctx.Err() != nil {
		return state
	}
	probe, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	_, err := b.List(probe)
	switch {
	case err == nil:
		state.WorldStatus = "active"
	case errors.Is(err, errNoCharacter):
		state.WorldStatus = "inactive"
	case !b.game.Running():
		return models.GameActivity{WorldStatus: "inactive"}
	}
	return state
}
