package wiki

import (
	"context"
	"errors"

	"github.com/art-83/elden-guide-desktop/src/contracts"
)

type MapPoint struct {
	Context  context.Context
	Reader   contracts.MapPointReader
	Snapshot contracts.SnapshotProvider
}

func (s MapPoint) Execute(args ...any) (any, error) {
	q, err := decode[struct {
		ID   string `json:"id"`
		Slot *int   `json:"slot"`
	}](args)
	if err != nil || q.ID == "" || q.Slot == nil || *q.Slot < 0 || *q.Slot > 9 {
		return nil, errors.New("expected point id and character slot")
	}
	p, err := s.Reader.MapPoint(s.Context, q.ID)
	if err != nil {
		return nil, err
	}
	state := s.Snapshot.Snapshot()
	if !state.Unavailable {
		for _, character := range state.Characters {
			if character.Slot != *q.Slot {
				continue
			}
			var flag, region uint32
			if p.Flag != nil {
				flag = *p.Flag
			}
			if p.RegionID != nil {
				region = *p.RegionID
			}
			if value, known := progress(&character, flag, region); known {
				p.Completed = &value
			}
			break
		}
	}
	return p, nil
}
