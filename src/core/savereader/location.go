package savereader

import (
	"fmt"
	"math"

	"github.com/art-83/elden-guide-desktop/src/models"
	forge "github.com/oisis/EldenRing-SaveForge/backend/core"
)

func savedWorld(slot *forge.SaveSlot) (models.SavedLocation, *models.EventFlags, string) {
	for _, section := range slot.SectionMap {
		if section.Name == forge.SectionPostUnlockedRegs && section.Start >= 0 && section.Start < section.End && section.End <= len(slot.Data) {
			return readWorld(forge.NewReader(slot.Data[section.Start:section.End]), slot.Version)
		}
	}
	return models.SavedLocation{}, nil, ""
}

func readWorld(r *forge.Reader, version uint32) (models.SavedLocation, *models.EventFlags, string) {
	// Follow SaveForge's post-region layout. Menu and tutorial payloads vary in length.
	var menu forge.MenuSaveLoad
	var tutorial forge.TutorialData
	var world forge.WorldGeomBlock
	if _, err := r.ReadBytes(forge.WorldHeadSize); err != nil || menu.Read(r) != nil {
		return models.SavedLocation{}, nil, ""
	}
	if _, err := r.ReadBytes(forge.TrophyEquipDataSize + forge.GaitemGameDataSize); err != nil || tutorial.Read(r) != nil {
		return models.SavedLocation{}, nil, ""
	}
	if _, err := r.ReadBytes(forge.PreEventFlagsScalarsSize); err != nil {
		return models.SavedLocation{}, nil, ""
	}
	block, err := r.ReadBytes(forge.EventFlagsBlockSize)
	if err != nil || world.Read(r) != nil {
		return models.SavedLocation{}, nil, ""
	}
	for _, blob := range []forge.SizePrefixedBlob{world.FieldArea, world.WorldArea, world.WorldGeomMan, world.WorldGeomMan2, world.RendMan} {
		if int(blob.Size) != len(blob.Data) {
			return models.SavedLocation{}, nil, ""
		}
	}
	events := readEvents(block[:forge.EventFlagsByteCount])
	var player forge.PlayerCoordinates
	if player.Read(r) != nil {
		return models.SavedLocation{}, events, ""
	}
	return playerLocation(player), events, savedClock(r, version)
}

func savedClock(r *forge.Reader, version uint32) string {
	var spawn forge.SpawnPointBlock
	if spawn.Read(r, version) != nil {
		return ""
	}
	if _, err := r.ReadBytes(forge.NetManSize + forge.WorldAreaWeatherSize); err != nil {
		return ""
	}
	var clock forge.WorldAreaTime
	if clock.Read(r) != nil || clock.Hour >= 24 || clock.Minute >= 60 || clock.Second >= 60 {
		return ""
	}
	return fmt.Sprintf("%02d:%02d:%02d", clock.Hour, clock.Minute, clock.Second)
}

func playerLocation(player forge.PlayerCoordinates) models.SavedLocation {
	id, p, a := player.MapID, player.Coordinates, player.Angle
	if id[3] == 0 || id[3] == 255 {
		return models.SavedLocation{}
	}
	for _, v := range [...]float32{p.X, p.Y, p.Z, a.X, a.Y, a.Z, a.W} {
		if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
			return models.SavedLocation{}
		}
	}
	return models.SavedLocation{
		MapID: fmt.Sprintf("m%02d_%02d_%02d_%02d", id[3], id[2], id[1], id[0]),
		X:     p.X, Y: p.Y, Z: p.Z, Rotation: [4]float32{a.X, a.Y, a.Z, a.W},
	}
}
