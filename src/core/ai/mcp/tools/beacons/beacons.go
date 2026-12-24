package beacons

import (
	"context"
	"math"

	"github.com/art-83/elden-guide-desktop/src/contracts"
	"github.com/art-83/elden-guide-desktop/src/models"
	"github.com/art-83/elden-guide-desktop/src/services/wiki"
)

const (
	overland      = "overland"
	overlandLayer = 0
)

type Beacon struct {
	ID     uint32   `json:"id" jsonschema:"Internal ID. It only grows and is not the number shown on the map"`
	Slot   int      `json:"slot" jsonschema:"Storage position from 1. Reused after a removal"`
	Order  int      `json:"order" jsonschema:"Creation order from 1. Changes when an older beacon is removed"`
	PixelX *float64 `json:"pixel_x,omitempty" jsonschema:"Approximate horizontal pixel on the overland map image"`
	PixelY *float64 `json:"pixel_y,omitempty" jsonschema:"Approximate vertical pixel on the overland map image"`
}

type BeaconList struct {
	Used    int      `json:"used"`
	Limit   int      `json:"limit"`
	Beacons []Beacon `json:"beacons"`
}

func describe(ctx context.Context, maps contracts.BeaconMap, active models.GameBeacons) BeaconList {
	list := BeaconList{Used: active.Used, Limit: active.Limit, Beacons: []Beacon{}}
	frame, err := maps.MapFrame(ctx, overland)
	for _, item := range active.Items {
		beacon := Beacon{ID: item.ID, Slot: item.Slot, Order: item.Order}
		if err == nil && item.Layer == overlandLayer {
			if x, y, ok := wiki.PixelFromBeacon(models.MapPoint{X: item.X, Y: item.Y}, frame); ok {
				x, y = math.Round(x), math.Round(y)
				beacon.PixelX, beacon.PixelY = &x, &y
			}
		}
		list.Beacons = append(list.Beacons, beacon)
	}
	return list
}
