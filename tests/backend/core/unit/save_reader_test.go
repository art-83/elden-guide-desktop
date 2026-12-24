package backend_test

import (
	"encoding/binary"
	"math"
	"reflect"
	"testing"
	"unicode/utf16"

	"github.com/art-83/elden-guide-desktop/src/core/savereader"
	"github.com/art-83/elden-guide-desktop/src/models"
	forge "github.com/oisis/EldenRing-SaveForge/backend/core"
)

func TestCharactersFromSave(t *testing.T) {
	file := new(forge.SaveFile)
	if chars := savereader.CharactersFromSave(file); chars == nil || len(chars) != 0 {
		t.Fatal("expected an empty character list")
	}
	file.ActiveSlots[2], file.ActiveSlots[9] = true, true
	file.Slots[0].Player.Level = 999
	file.Slots[2].Warnings = []string{"warning"}
	p := &file.Slots[2].Player
	copy(p.CharacterName[:], utf16.Encode([]rune("Á🌙\x00ignored")))
	p.Level, p.Souls, p.Class, p.Gender, p.ClearCount = 28, 1290, 3, 1, 2
	p.Vigor, p.Mind, p.Endurance, p.Strength = 11, 12, 13, 14
	p.Dexterity, p.Intelligence, p.Faith, p.Arcane = 15, 16, 17, 18
	copy(file.Slots[9].Player.CharacterName[:], utf16.Encode([]rune("abcdefghijklmnop")))
	want := []models.Character{
		{Slot: 2, Name: "Á🌙", Level: 28, Runes: 1290, ClassID: 3, Gender: 1, NGCycle: 2, Warnings: []string{"warning"},
			Attributes: models.Attributes{Vigor: 11, Mind: 12, Endurance: 13, Strength: 14, Dexterity: 15, Intelligence: 16, Faith: 17, Arcane: 18}},
		{Slot: 9, Name: "abcdefghijklmnop"},
	}
	for i := range want {
		want[i].World = savereader.WorldProgress(nil, nil)
	}
	if got := savereader.CharactersFromSave(file); !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected characters: %+v", got)
	}
}

func TestSavedLocation(t *testing.T) {
	file := new(forge.SaveFile)
	file.ActiveSlots[3] = true
	slot := &file.Slots[3]
	slot.Player.Level = 45
	const start = 123
	const menu = start + forge.WorldHeadSize
	const tutorial = menu + 8 + 3 + forge.TrophyEquipDataSize + forge.GaitemGameDataSize
	const world = tutorial + 8 + 7 + forge.PreEventFlagsScalarsSize + forge.EventFlagsBlockSize
	const player = world + 5*4 + 9
	data := make([]byte, player+forge.PlayerCoordinatesSize)
	put := func(offset int, value uint32) { binary.LittleEndian.PutUint32(data[offset:], value) }
	put(menu+4, 3)
	put(tutorial+4, 7)
	put(world, 9)
	flags := world - forge.EventFlagsBlockSize
	data[flags+0xcbe] = 1 << 3
	data[flags+9100/8] = 1 << (7 - 9100%8)
	copy(data[player+12:], []byte{0, 36, 42, 60})
	put(player, math.Float32bits(-2.5))
	put(player+4, math.Float32bits(8))
	put(player+8, math.Float32bits(11))
	put(player+28, math.Float32bits(1))
	slot.Data = data
	slot.SectionMap = []forge.SectionRange{{Name: forge.SectionPostUnlockedRegs, Start: start, End: len(data)}}
	events := savereader.CharactersFromSave(file)[0].EventFlags
	if events == nil {
		t.Fatal("missing event flags")
	}
	for _, id := range []uint32{76100, 9100} {
		if done, known := events.Check(id); !known || !done {
			t.Fatalf("missing flag %d", id)
		}
	}
	if done, known := events.Check(76101); !known || done {
		t.Fatal("unexpected grace")
	}
	if _, known := events.Check(0xffffffff); known {
		t.Fatal("unsupported flag")
	}
	want := models.SavedLocation{MapID: "m60_42_36_00", X: -2.5, Y: 8, Z: 11, Rotation: [4]float32{0, 0, 0, 1}}
	if got := savereader.CharactersFromSave(file)[0].Location; got != want {
		t.Fatalf("location = %+v", got)
	}
	for name, offset := range map[string]int{"menu": menu + 4, "tutorial": tutorial + 4, "geometry": world, "map": player + 12, "position": player, "rotation": player + 28} {
		t.Run(name, func(t *testing.T) {
			old := binary.LittleEndian.Uint32(data[offset:])
			defer put(offset, old)
			put(offset, 0xffffffff)
			got := savereader.CharactersFromSave(file)[0]
			if got.Level != 45 || got.Location != (models.SavedLocation{}) {
				t.Fatalf("invalid location affected snapshot: %+v", got)
			}
		})
	}
	for _, end := range []int{start - 1, menu, tutorial, world, player, len(data) - 1, len(data) + 1} {
		slot.SectionMap[0].End = end
		if got := savereader.CharactersFromSave(file)[0].Location; got != (models.SavedLocation{}) {
			t.Fatalf("unexpected location at end %d: %+v", end, got)
		}
	}
}

func TestWorldClock(t *testing.T) {
	for version, size := range map[uint32]int{64: 10, 65: 14, 230: 15} {
		file := new(forge.SaveFile)
		file.ActiveSlots[0] = true
		slot := &file.Slots[0]
		slot.Version = version
		const player = forge.WorldHeadSize + 8 + forge.TrophyEquipDataSize + forge.GaitemGameDataSize + 8 + forge.PreEventFlagsScalarsSize + forge.EventFlagsBlockSize + 20
		offset := player + forge.PlayerCoordinatesSize + size + forge.NetManSize + forge.WorldAreaWeatherSize
		slot.Data = make([]byte, offset+forge.WorldAreaTimeSize)
		slot.SectionMap = []forge.SectionRange{{Name: forge.SectionPostUnlockedRegs, End: len(slot.Data)}}
		for _, tc := range []struct {
			hour, minute, second uint32
			want                 string
		}{{0, 0, 0, "00:00:00"}, {23, 15, 9, "23:15:09"}, {24, 0, 0, ""}, {1, 60, 0, ""}, {1, 2, 60, ""}} {
			for i, n := range []uint32{tc.hour, tc.minute, tc.second} {
				binary.LittleEndian.PutUint32(slot.Data[offset+i*4:], n)
			}
			if got := savereader.CharactersFromSave(file)[0].WorldTime; got != tc.want {
				t.Fatalf("version %d clock %q expected %q", version, got, tc.want)
			}
		}
		slot.SectionMap[0].End--
		if c := savereader.CharactersFromSave(file)[0]; c.WorldTime != "" || c.EventFlags == nil {
			t.Fatal("truncated clock lost flags or returned time")
		}
	}
}
