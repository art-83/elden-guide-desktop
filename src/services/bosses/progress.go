package bosses

import (
	"context"
	"errors"

	"github.com/art-83/elden-guide-desktop/src/contracts"
	"github.com/art-83/elden-guide-desktop/src/models"
	"github.com/art-83/elden-guide-desktop/src/services/character"
)

type Progress struct {
	Context   context.Context
	Reader    contracts.BossReader
	Snapshots contracts.SnapshotProvider
}

func (s Progress) Execute(args ...any) (any, error) {
	slot, err := character.RequestedSlot(args)
	if err != nil {
		return nil, err
	}
	return s.Get(s.Context, slot)
}

func (s Progress) Get(ctx context.Context, slot *int) (models.BossProgress, error) {
	snapshot := s.Snapshots.Snapshot()
	c, err := character.SelectSaved(snapshot, slot)
	if err != nil {
		return models.BossProgress{}, err
	}
	roster, err := s.Reader.Bosses(ctx)
	if err != nil || len(roster) == 0 {
		return models.BossProgress{}, errors.New("boss list unavailable")
	}
	result := models.BossProgress{
		Slot: c.Slot, Name: c.Name, NGCycle: c.NGCycle, UpdatedAt: snapshot.UpdatedAt, Stale: snapshot.Unavailable,
		Defeated: []models.Boss{}, Pending: []models.Boss{}, Unknown: []models.Boss{},
	}
	for _, boss := range roster {
		boss.DLC = isDLC(boss.MapID)
		var defeated, known bool
		if c.EventFlags != nil && c.EventFlags.Check != nil {
			defeated, known = c.EventFlags.Check(boss.Flag)
		}
		switch {
		case !known:
			result.Unknown = append(result.Unknown, boss)
		case defeated:
			result.Defeated = append(result.Defeated, boss)
		default:
			result.Pending = append(result.Pending, boss)
		}
	}
	return result, nil
}

func isDLC(mapID string) bool {
	if len(mapID) < 3 {
		return false
	}
	area := mapID[:3]
	return area >= "m20" && area <= "m28" || area >= "m40" && area <= "m43" || area == "m61"
}
