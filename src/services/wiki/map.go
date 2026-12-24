package wiki

import (
	"context"
	"errors"
	"regexp"
	"strconv"

	"github.com/art-83/elden-guide-desktop/src/contracts"
	"github.com/art-83/elden-guide-desktop/src/models"
)

type Map struct {
	Context  context.Context
	Reader   contracts.MapReader
	Snapshot contracts.SnapshotProvider
}

var fieldTile = regexp.MustCompile(`^m60_([0-9]{2})_([0-9]{2})_00$`)

func ProjectOverland(location models.SavedLocation) (models.MapPoint, bool) {
	parts := fieldTile.FindStringSubmatch(location.MapID)
	if parts == nil {
		return models.MapPoint{}, false
	}
	x, _ := strconv.Atoi(parts[1])
	z, _ := strconv.Atoi(parts[2])
	point := models.MapPoint{
		X: (float64(x*256) + float64(location.X) - 6596.66175) / 10535.41607,
		Y: (17213.77987 - float64(z*256) - float64(location.Z)) / 10543.78491,
	}
	return point, point.X >= 0 && point.X <= 1 && point.Y >= 0 && point.Y <= 1
}

func (s Map) Execute(args ...any) (any, error) {
	q, err := decode[struct {
		Layer        string `json:"layer"`
		ProgressOnly bool   `json:"progressOnly"`
	}](args)
	if err != nil {
		return nil, err
	}
	switch q.Layer {
	case "overland", "underground", "ashen":
	default:
		return nil, errors.New("unknown map layer")
	}
	result, err := s.Reader.Map(s.Context, q.Layer)
	if err != nil {
		return nil, err
	}
	if s.Snapshot != nil {
		state := s.Snapshot.Snapshot()
		if !state.Unavailable {
			for _, character := range state.Characters {
				entry := models.MapCharacter{Slot: character.Slot, Name: character.Name, Level: character.Level, Place: character.Location.Place}
				entry.Status = make(map[string]bool, len(result.Markers)/2)
				for i := range result.Markers {
					marker := &result.Markers[i]
					if value, known := progress(&character, marker.EventFlag, marker.RegionID); known {
						entry.Status[marker.ID] = value
					}
				}
				result.Characters = append(result.Characters, entry)
				if point, ok := ProjectPosition(character.Location, q.Layer, result.Frame); ok {
					point.Slot, point.Name = character.Slot, character.Name
					result.Positions = append(result.Positions, point)
				}
			}
		}
	}
	if q.ProgressOnly {
		result.Markers = nil
		result.Levels = nil
		result.Frame = nil
		result.Image = ""
	}
	return result, nil
}
