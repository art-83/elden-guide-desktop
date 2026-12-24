package savereader

import (
	"maps"
	"slices"

	"github.com/art-83/elden-guide-desktop/src/models"
	"github.com/oisis/EldenRing-SaveForge/backend/db/data"
)

var fragmentFlags = slices.Sorted(maps.Keys(data.MapFragmentItems))

// WorldProgress resolves stable visibility flags once per save update.
// Acquisition notifications are transient and cannot establish visibility.
func WorldProgress(regions []uint32, events *models.EventFlags) models.WorldProgress {
	p := models.WorldProgress{}
	for _, flag := range fragmentFlags {
		name := data.MapVisible[flag].Name
		if data.IsDLCMapFlag(flag) {
			name = "DLC / " + name
		}
		var visible, known bool
		if events != nil && events.Check != nil {
			visible, known = events.Check(flag)
		}
		switch {
		case !known:
			p.UnknownMaps = append(p.UnknownMaps, name)
		case visible:
			p.VisibleMaps = append(p.VisibleMaps, name)
		default:
			p.HiddenMaps = append(p.HiddenMaps, name)
		}
	}
	if regions != nil {
		p.UnlockedAreas = []string{}
		seen := map[uint32]bool{}
		for _, id := range regions {
			if seen[id] {
				continue
			}
			seen[id] = true
			r, ok := data.Regions[id]
			if !ok {
				p.UnnamedRegions++
				continue
			}
			p.UnlockedAreas = append(p.UnlockedAreas, r.Area+" / "+r.Name)
		}
		slices.Sort(p.UnlockedAreas)
	}
	return p
}
