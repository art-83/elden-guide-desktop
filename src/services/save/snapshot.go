package save

import (
	"context"
	"errors"

	"github.com/art-83/elden-guide-desktop/src/contracts"
	"github.com/art-83/elden-guide-desktop/src/models"
)

type GetSnapshot struct {
	Context context.Context
	Watcher contracts.SnapshotProvider
	Graces  contracts.GraceReader
}

func (s GetSnapshot) Execute(args ...any) (any, error) {
	if len(args) != 0 {
		return nil, errors.New("save.snapshot takes no arguments")
	}
	return s.Snapshot(), nil
}

func (s GetSnapshot) Snapshot() models.SaveSnapshot {
	state := s.Watcher.Snapshot()
	var graces []models.Grace
	if s.Graces != nil && len(state.Characters) > 0 {
		// Fixed names still apply when the wiki is unavailable.
		graces, _ = s.Graces.Graces(s.Context)
	}
	for i := range state.Characters {
		location := &state.Characters[i].Location
		location.Place = placeFor(*location, graces)
	}
	return state
}
