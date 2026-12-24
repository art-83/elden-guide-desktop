package savereader

import (
	"slices"
	"unicode/utf16"

	"github.com/art-83/elden-guide-desktop/src/models"
	forge "github.com/oisis/EldenRing-SaveForge/backend/core"
)

type SaveForge struct{}

func (*SaveForge) Characters(path string) ([]models.Character, error) {
	save, err := forge.LoadSave(path)
	if err != nil {
		return nil, err
	}
	return CharactersFromSave(save), nil
}

func CharactersFromSave(save *forge.SaveFile) []models.Character {
	characters := make([]models.Character, 0, len(save.Slots))
	for slot, active := range save.ActiveSlots {
		if !active {
			continue
		}
		player := &save.Slots[slot].Player
		name := player.CharacterName[:]
		for i, unit := range name {
			if unit == 0 {
				name = name[:i]
				break
			}
		}
		location, events, clock := savedWorld(&save.Slots[slot])
		characters = append(characters, models.Character{
			EventFlags:      events,
			WorldTime:       clock,
			World:           WorldProgress(save.Slots[slot].UnlockedRegions, events),
			UnlockedRegions: slices.Clone(save.Slots[slot].UnlockedRegions),
			Slot:            slot,
			Location:        location,
			Equipment:       equipment(&save.Slots[slot]),
			Items:           inventory(&save.Slots[slot]),
			Name:            string(utf16.Decode(name)),
			Level:           player.Level,
			Runes:           player.Souls,
			ClassID:         player.Class,
			Gender:          player.Gender,
			NGCycle:         player.ClearCount,
			Warnings:        save.Slots[slot].Warnings,
			Attributes: models.Attributes{
				Vigor:        player.Vigor,
				Mind:         player.Mind,
				Endurance:    player.Endurance,
				Strength:     player.Strength,
				Dexterity:    player.Dexterity,
				Intelligence: player.Intelligence,
				Faith:        player.Faith,
				Arcane:       player.Arcane,
			},
		})
	}
	return characters
}
