package savereader

import (
	"strings"

	"github.com/art-83/elden-guide-desktop/src/models"
	"github.com/oisis/EldenRing-SaveForge/backend/db"
	"github.com/oisis/EldenRing-SaveForge/backend/db/data"
)

func MapEvents() []models.MapEvent {
	var events []models.MapEvent
	for id, r := range data.Regions {
		if !r.DLC {
			events = append(events, models.MapEvent{Kind: "region", Title: r.Name, RegionID: id})
		}
	}
	for id, g := range data.Graces {
		title, _, _ := strings.Cut(g.Name, " (")
		events = append(events, models.MapEvent{Kind: "activated", Title: title, Flag: id})
	}
	for id, b := range data.Bosses {
		events = append(events, models.MapEvent{Kind: "defeated", Title: b.Name, Flag: id})
	}
	for item, id := range data.WorldPickupFlagID {
		if name := db.GetItemData(item).Name; name != "" {
			events = append(events, models.MapEvent{Kind: "collected", Title: name, Flag: id, ItemID: item})
		}
	}
	return events
}

func readEvents(block []byte) *models.EventFlags {
	data.LoadBST()
	flags := append([]byte(nil), block...)
	return &models.EventFlags{ByteCount: len(flags), Check: func(id uint32) (bool, bool) {
		if id == 0 {
			return false, false
		}
		_, known := data.EventFlags[id]
		_, mapped := data.EventFlagBST[id/data.BSTFlagDivisor]
		if !known && !mapped {
			return false, false
		}
		value, err := db.GetEventFlag(flags, id)
		return value, err == nil
	}}
}
