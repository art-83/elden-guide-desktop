package savereader

import (
	"github.com/art-83/elden-guide-desktop/src/models"
	forge "github.com/oisis/EldenRing-SaveForge/backend/core"
	"github.com/oisis/EldenRing-SaveForge/backend/db"
)

func inventory(slot *forge.SaveSlot) []models.InventoryItem {
	var result []models.InventoryItem
	seen := map[models.InventoryItem]int{}
	for _, section := range []struct {
		place   string
		records []forge.InventoryItem
	}{
		{models.InInventory, slot.Inventory.CommonItems},
		{models.InKeyItems, slot.Inventory.KeyItems},
		{models.InStorage, slot.Storage.CommonItems},
		{models.InStorage, slot.Storage.KeyItems},
	} {
		for _, record := range section.records {
			// The high bit is a flag, not part of the amount.
			quantity := record.Quantity & 0x7FFFFFFF
			if quantity == 0 || record.GaItemHandle == 0 || record.GaItemHandle == forge.GaHandleInvalid {
				continue
			}
			held := ownedItem(slot, record.GaItemHandle)
			if held.ItemID == 0 {
				continue
			}
			entry := models.InventoryItem{
				ItemID: held.ItemID, Name: held.Name, Category: held.Category,
				Upgrade: held.Upgrade, Affinity: held.Affinity, Place: section.place,
			}
			index, ok := seen[entry]
			if !ok {
				index = len(result)
				seen[entry] = index
				result = append(result, entry)
			}
			result[index].Quantity += quantity
		}
	}
	return result
}

func ownedItem(slot *forge.SaveSlot, handle uint32) models.EquippedItem {
	id, ok := slot.GaMap[handle]
	if !ok {
		id = db.HandleToItemID(handle)
	}
	switch handle & forge.GaHandleTypeMask {
	case forge.ItemTypeWeapon:
		return armament(id)
	case forge.ItemTypeArmor:
		// Records for empty armor slots are not items.
		switch id {
		case bareHead, bareChest, bareArms, bareLegs:
			return models.EquippedItem{}
		}
	}
	return item(id)
}
