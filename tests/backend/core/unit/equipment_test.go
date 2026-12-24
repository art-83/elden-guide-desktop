package backend_test

import (
	"bytes"
	"encoding/binary"
	"testing"

	"github.com/art-83/elden-guide-desktop/src/core/savereader"
	"github.com/art-83/elden-guide-desktop/src/models"
	forge "github.com/oisis/EldenRing-SaveForge/backend/core"
)

func TestReadEquipment(t *testing.T) {
	file := new(forge.SaveFile)
	file.ActiveSlots[2] = true
	slot := &file.Slots[2]
	const spells = 32
	const quick = spells + forge.DynEquipedSpells
	const projectiles = quick + forge.DynEquipedItems + forge.DynEquipedGestures
	const arms = projectiles + 4 + 2*8
	const tears = arms + forge.DynEquipedArmaments
	slot.EquippedSpellsOffset = spells
	slot.Data = make([]byte, tears+forge.DynEquipePhysics)
	put := func(offset int, id uint32) { binary.LittleEndian.PutUint32(slot.Data[offset:], id) }
	put(projectiles, 2)
	put(spells, forge.EquippedSpellEmptySentinel)
	put(spells+8, 0x1770)
	put(spells+forge.EquippedSpellActiveIndexOffset, 1)
	put(quick+9*8, 0x400006C2)
	put(quick+80, 9)
	put(quick+1*8, 0xB00000FA)
	put(quick+2*8, 0x400000FB)
	put(quick+84+5*8, 0x400000FA)
	put(tears, 0x40002AF9)
	put(tears+4, 0xffffffff)
	slot.Player.EquippedGreatRune = 0x40001FD4
	slot.Player.GreatRuneOn = 1
	for index, id := range map[int]uint32{
		0: forge.InvUnarmedBaseID, 1: 0x800FDE83, 2: 0x000FDE80, 5: 0xffffffff,
		6: 0x02FAF080, 9: 0x03197500, 10: 999, 11: 999, 12: 0x90009C40,
		13: 0x10002774, 14: 0x100027D8, 15: 0x1000283C, 16: 999, 17: 0x200003E8, 20: 0x2FFFFFFE,
	} {
		put(arms+4*index, id)
	}
	before := bytes.Clone(slot.Data)
	e := savereader.CharactersFromSave(file)[0].Equipment
	if !bytes.Equal(before, slot.Data) {
		t.Fatal("equipment reader modified save data")
	}
	if !e.Available || e.LeftHand[1].Name != "Reduvia" || e.RightHand[0].BaseID != 0x000FDE80 || e.RightHand[0].Upgrade != 3 || e.RightHand[0].ItemID != 0x000FDE83 {
		t.Fatalf("unexpected hands: %+v / %+v", e.LeftHand, e.RightHand)
	}
	if e.Arrows[0].Name != "Arrow" || e.Bolts[1].Name != "Bolt" || e.Armor.Head.Name != "Iron Helmet" || e.Talismans[0].Name != "Crimson Amber Medallion" {
		t.Fatalf("unexpected worn equipment: %+v", e)
	}
	if e.Talismans[3].ItemID != 0x2FFFFFFE || e.Talismans[3].Name != "" {
		t.Fatal("unknown talisman was lost or misidentified")
	}
	if !e.QuickItems[9].Active || e.QuickItems[9].Name != "Kukri" || e.Pouch[5].ItemID != 0x400000FA || e.Physick[0].Name != "Greenspill Crystal Tear" {
		t.Fatalf("unexpected consumables: %+v", e)
	}
	for id, flask := range map[uint32]models.EquippedItem{0xB00000FA: e.QuickItems[1], 0x400000FB: e.QuickItems[2], 0x400000FA: e.Pouch[5]} {
		if flask.ItemID != id || flask.BaseID != 0x400000FB || flask.Name != "Flask of Wondrous Physick" {
			t.Fatalf("full and empty flasks must share a name and keep their IDs: %+v", flask)
		}
	}
	if !e.Spells[1].Active || e.Spells[1].Name != "Catch Flame" || !e.GreatRune.Active || e.GreatRune.Name != "Godrick's Great Rune" {
		t.Fatalf("unexpected spells or rune: %+v", e)
	}
	for _, empty := range []models.EquippedItem{e.LeftHand[0], e.RightHand[2], e.Armor.Chest, e.Armor.Arms, e.Armor.Legs, e.Spells[0], e.Physick[1], e.QuickItems[0]} {
		if empty != (models.EquippedItem{}) {
			t.Fatalf("placeholder reported as item: %+v", empty)
		}
	}
	put(projectiles, 0xffffffff)
	slot.Player.GreatRuneOn = 0
	e = savereader.CharactersFromSave(file)[0].Equipment
	if e.Available || e.GreatRune.Active || e.GreatRune.ItemID == 0 || e.RightHand[0].ItemID != 0 {
		t.Fatal("invalid equipment block did not preserve independent rune state")
	}
}
