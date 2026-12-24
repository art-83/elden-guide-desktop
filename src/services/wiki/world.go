package wiki

import (
	"context"
	"errors"
	"math"
	"strings"

	"github.com/art-83/elden-guide-desktop/src/contracts"
	"github.com/art-83/elden-guide-desktop/src/models"
)

type World struct {
	Context  context.Context
	Reader   contracts.WorldReader
	Snapshot contracts.SnapshotProvider
}

type WorldQuery struct {
	Slot   *int   `json:"slot,omitempty" jsonschema:"Saved character slot 0 to 9. Required when several exist for nearby or progress."`
	Name   string `json:"name,omitempty" jsonschema:"Short English or Portuguese item or landmark name. Omit for general surroundings."`
	Nearby bool   `json:"nearby" jsonschema:"True for nearest matches on the character's layer. False for named locations across maps."`
}

func (s World) Execute(args ...any) (any, error) {
	q, err := decode[WorldQuery](args)
	q.Name = strings.TrimSpace(q.Name)
	if err != nil || len(q.Name) > 160 || (!q.Nearby && q.Name == "") || q.Slot != nil && (*q.Slot < 0 || *q.Slot > 9) {
		return nil, errors.New("invalid world query")
	}
	state := s.Snapshot.Snapshot()
	var c *models.Character
	if !state.Unavailable {
		for i := range state.Characters {
			if q.Slot != nil && *q.Slot != state.Characters[i].Slot {
				continue
			}
			if c != nil {
				if q.Nearby {
					return nil, errors.New("select a character slot")
				}
				c = nil
				break
			}
			c = &state.Characters[i]
		}
	}
	if c == nil && (q.Nearby || q.Slot != nil) {
		return nil, errors.New("saved character unavailable")
	}
	var result models.WorldResult
	var origin models.MapPosition
	if q.Nearby {
		result.Layer = locationLayer(c.Location.MapID)
		frame, err := s.Reader.MapFrame(s.Context, result.Layer)
		if err != nil {
			return nil, errors.New("map frame unavailable")
		}
		var ok bool
		origin, ok = ProjectPosition(c.Location, result.Layer, frame)
		if !ok {
			return nil, errors.New("saved position unavailable on this map")
		}
		origin.Slot = c.Slot
		result.Position = &origin
	}
	points, err := s.Reader.WorldPoints(s.Context, q.Name, result.Layer, origin)
	if err != nil {
		return nil, errors.New("map lookup unavailable")
	}
	for _, p := range points {
		if c != nil {
			if done, known := progress(c, p.Flag, p.Region); known {
				p.Completed = &done
			}
		}
		if p.Region != 0 {
			p.Event = "region"
		}
		if q.Nearby && p.Layer == result.Layer {
			dx, dy := p.PixelX-origin.PixelX, origin.PixelY-p.PixelY
			distance := math.Hypot(dx, dy)
			p.Distance = &distance
			if distance > 0 {
				p.Direction = [8]string{"N", "NE", "E", "SE", "S", "SW", "W", "NW"}[(int(math.Round(math.Atan2(dx, dy)*4/math.Pi))+8)%8]
			}
		}
		result.Points = append(result.Points, p)
	}
	return result, nil
}
