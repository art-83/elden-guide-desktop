package savereader

import (
	"github.com/art-83/elden-guide-desktop/src/models"
	forge "github.com/oisis/EldenRing-SaveForge/backend/core"
	"github.com/oisis/EldenRing-SaveForge/backend/db"
)

const (
	bareHead  = 0x10002710
	bareChest = 0x10002774
	bareArms  = 0x100027D8
	bareLegs  = 0x1000283C
)

func equipment(slot *forge.SaveSlot) models.Equipment {
	var result models.Equipment
	result.GreatRune = goods(slot.Player.EquippedGreatRune)
	result.GreatRune.Active = result.GreatRune.ItemID != 0 && slot.Player.GreatRuneOn == 1
	raw, err := slot.ReadEquippedState()
	if err != nil {
		return result
	}
	result.Available = true
	slots := raw.Equipped
	// ChrAsm interleaves left/right weapons and arrows/bolts. 10, 11 and 16 are reserved.
	for i := range result.LeftHand {
		result.LeftHand[i] = armament(slots[2*i])
		result.RightHand[i] = armament(slots[2*i+1])
	}
	for i := range result.Arrows {
		result.Arrows[i] = item(slots[6+2*i])
		result.Bolts[i] = item(slots[7+2*i])
	}
	result.Armor = models.Armor{
		Head:  armor(slots[12], bareHead),
		Chest: armor(slots[13], bareChest),
		Arms:  armor(slots[14], bareArms),
		Legs:  armor(slots[15], bareLegs),
	}
	for i := range result.Talismans {
		result.Talismans[i] = item(slots[17+i])
	}
	for i, q := range raw.QuickItems {
		entry := goods(q.ItemID)
		entry.Active = entry.ItemID != 0 && int32(i) == raw.ActiveQuick
		result.QuickItems[i] = entry
	}
	for i, q := range raw.Pouch {
		result.Pouch[i] = goods(q.ItemID)
	}
	for i, id := range raw.Spells {
		entry := goods(id)
		entry.Active = entry.ItemID != 0 && uint32(i) == raw.ActiveSpellIndex
		result.Spells[i] = entry
	}
	for i, id := range raw.Physick {
		result.Physick[i] = goods(id)
	}
	return result
}

func armament(id uint32) models.EquippedItem {
	if id == forge.GaHandleInvalid {
		return models.EquippedItem{}
	}
	id &^= 0x80000000
	if id == db.ItemUnarmed {
		return models.EquippedItem{}
	}
	entry := item(id)
	if weapon, ok := db.ResolveWeaponIdentity(id); ok {
		entry.Upgrade = weapon.Level
		entry.Affinity = weapon.AffinityName
	}
	return entry
}

func armor(id, bare uint32) models.EquippedItem {
	if id == forge.GaHandleInvalid {
		return models.EquippedItem{}
	}
	id &^= 0x80000000
	if id == bare {
		return models.EquippedItem{}
	}
	return item(id)
}

func goods(id uint32) models.EquippedItem {
	// Spell slots store a MagicParam ID without the goods category prefix.
	if id != 0 && id < 0x10000000 {
		id |= 0x40000000
	}
	return item(id)
}

func item(id uint32) models.EquippedItem {
	if id == 0 || id == forge.GaHandleInvalid {
		return models.EquippedItem{}
	}
	// The database names only the empty Flask of Wondrous Physick.
	data, base := db.GetItemDataFuzzy(db.WondrousPhysickDisplayID(id))
	entry := models.EquippedItem{ItemID: id}
	if data.Name != "" {
		entry.Name = data.Name
		entry.BaseID = base
		entry.Category = data.Category
	}
	return entry
}
