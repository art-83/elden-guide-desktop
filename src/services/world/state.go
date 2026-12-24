package world

import (
	"time"

	"github.com/art-83/elden-guide-desktop/src/contracts"
	"github.com/art-83/elden-guide-desktop/src/models"
	"github.com/art-83/elden-guide-desktop/src/services/character"
)

type State struct{ Snapshots contracts.SnapshotProvider }

func (s State) Execute(args ...any) (any, error) {
	slot, err := character.RequestedSlot(args)
	if err != nil {
		return nil, err
	}
	return s.Get(slot)
}

func (s State) Get(slot *int) (models.WorldState, error) {
	snapshot := s.Snapshots.Snapshot()
	c, err := character.SelectSaved(snapshot, slot)
	if err != nil {
		return models.WorldState{}, err
	}
	result := models.WorldState{Slot: c.Slot, Name: c.Name, NGCycle: c.NGCycle, Location: c.Location, UpdatedAt: snapshot.UpdatedAt, Stale: snapshot.Unavailable, WorldProgress: c.World}
	result.EstimatedPeriod = "unknown"
	if clock, err := time.Parse("15:04:05", c.WorldTime); err == nil {
		result.SavedWorldTime = c.WorldTime
		// Broad estimates only. Encounter-specific spawn windows are separate.
		hour := clock.Hour()
		switch {
		case hour >= 22 || hour < 4:
			result.EstimatedPeriod = "night"
		case hour >= 8 && hour < 17:
			result.EstimatedPeriod = "day"
		default:
			result.EstimatedPeriod = "transition"
		}
	}
	if len(c.World.VisibleMaps)+len(c.World.HiddenMaps) > 0 {
		count := len(c.World.VisibleMaps)
		result.VisibleMapCount = &count
	}
	if c.World.UnlockedAreas != nil {
		count := len(c.World.UnlockedAreas) + c.World.UnnamedRegions
		result.UnlockedRegionCount = &count
	}
	return result, nil
}
