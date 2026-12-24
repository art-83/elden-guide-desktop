package character

import (
	"errors"

	"github.com/art-83/elden-guide-desktop/src/contracts"
	"github.com/art-83/elden-guide-desktop/src/models"
)

type Profile struct{ Snapshots contracts.SnapshotProvider }

func (s Profile) Execute(args ...any) (any, error) {
	slot, err := RequestedSlot(args)
	if err != nil {
		return nil, err
	}
	if slot != nil && (*slot < 0 || *slot > 9) {
		return nil, errors.New("expected a character slot from 0 to 9")
	}
	snapshot := s.Snapshots.Snapshot()
	result := models.ProfileSnapshot{Unavailable: snapshot.Unavailable}
	for i := range snapshot.Characters {
		c := &snapshot.Characters[i]
		result.Characters = append(result.Characters, models.CharacterSummary{Slot: c.Slot, Name: c.Name, Level: c.Level})
		if len(snapshot.Characters) == 1 || slot != nil && *slot == c.Slot {
			selected := selfState(snapshot, c)
			result.Selected = &selected
		}
	}
	return result, nil
}
