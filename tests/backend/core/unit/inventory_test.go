package backend_test

import (
	"slices"
	"testing"

	"github.com/art-83/elden-guide-desktop/src/core/savereader"
	"github.com/art-83/elden-guide-desktop/src/models"
	forge "github.com/oisis/EldenRing-SaveForge/backend/core"
)

func TestReadInventory(t *testing.T) {
	file := new(forge.SaveFile)
	file.ActiveSlots[2] = true
	slot := &file.Slots[2]
	slot.GaMap = map[uint32]uint32{
		0x80800001: 0x000FDE83, 0x80800002: 0x000FDE83, 0x80800003: 0x000FDE80,
		0x80800004: forge.InvUnarmedBaseID, 0x90800005: 0x10002710, 0x90800006: 0x10009C40,
	}
	slot.Inventory.CommonItems = []forge.InventoryItem{
		{GaItemHandle: 0x80800001, Quantity: 1}, {GaItemHandle: 0x80800002, Quantity: 1},
		{GaItemHandle: 0x80800003, Quantity: 1}, {GaItemHandle: 0x80800004, Quantity: 1},
		{GaItemHandle: 0x90800005, Quantity: 1}, {GaItemHandle: 0x90800006, Quantity: 1},
		{GaItemHandle: 0xB00006C2, Quantity: 0x80000000 | 5},
		{GaItemHandle: 0xB00006C2, Quantity: 0}, {}, {GaItemHandle: 0xFFFFFFFF, Quantity: 1},
		{GaItemHandle: 0xAFFFFFFE, Quantity: 1},
	}
	slot.Inventory.KeyItems = []forge.InventoryItem{{GaItemHandle: 0xB0002AF9, Quantity: 1}}
	slot.Storage.CommonItems = []forge.InventoryItem{{GaItemHandle: 0xB00006C2, Quantity: 40}}
	type row struct {
		name     string
		upgrade  int
		quantity uint32
		place    string
	}
	var got []row
	for _, i := range savereader.CharactersFromSave(file)[0].Items {
		got = append(got, row{i.Name, i.Upgrade, i.Quantity, i.Place})
	}
	want := []row{
		{"Reduvia", 3, 2, models.InInventory}, {"Reduvia", 0, 1, models.InInventory},
		{"Iron Helmet", 0, 1, models.InInventory}, {"Kukri", 0, 5, models.InInventory},
		{"", 0, 1, models.InInventory}, {"Greenspill Crystal Tear", 0, 1, models.InKeyItems},
		{"Kukri", 0, 40, models.InStorage},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("got %+v", got)
	}
}
