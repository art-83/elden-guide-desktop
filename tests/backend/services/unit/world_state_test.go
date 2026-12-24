package services_test

import (
	"slices"
	"testing"

	"github.com/art-83/elden-guide-desktop/src/core/savereader"
	"github.com/art-83/elden-guide-desktop/src/models"
	"github.com/art-83/elden-guide-desktop/src/services/world"
)

func TestSavedWorld(t *testing.T) {
	source := &snapshots{}
	s := world.State{Snapshots: source}
	if _, err := s.Execute(); err == nil {
		t.Fatal("missing character")
	}
	c := models.Character{Slot: 3, World: savereader.WorldProgress(nil, nil)}
	source.state.Characters = []models.Character{c}
	unknown, err := s.Get(nil)
	if err != nil || unknown.VisibleMapCount != nil || unknown.UnlockedRegionCount != nil || len(unknown.UnknownMaps) != 24 {
		t.Fatal(unknown, err)
	}
	events := &models.EventFlags{Check: func(id uint32) (bool, bool) { return id == 62010 || id == 62080, id != 62011 }}
	c.World = savereader.WorldProgress([]uint32{6100000, 6100000, 99999999}, events)
	source.state.Characters = []models.Character{c}
	raw, err := s.Execute(map[string]int{"slot": 3})
	if err != nil {
		t.Fatal(err)
	}
	got := raw.(models.WorldState)
	if *got.VisibleMapCount != 2 || *got.UnlockedRegionCount != 2 || got.UnnamedRegions != 1 || !slices.Equal(got.UnknownMaps, []string{"Weeping Peninsula"}) || !slices.Contains(got.VisibleMaps, "DLC / Gravesite Plain") || len(got.HiddenMaps) != 21 {
		t.Fatal(got)
	}
	for _, arg := range []any{map[string]int{"slot": 2}, map[string]int{"slot": 10}, "invalid"} {
		if _, err := s.Execute(arg); err == nil {
			t.Fatal(arg)
		}
	}
}

func TestSavedPeriod(t *testing.T) {
	for clock, want := range map[string]string{"": "unknown", "24:00:00": "unknown", "00:00:00": "night", "03:59:59": "night", "04:00:00": "transition", "08:00:00": "day", "17:00:00": "transition", "22:00:00": "night"} {
		source := &snapshots{state: models.SaveSnapshot{Characters: []models.Character{{WorldTime: clock}}}}
		got, err := (world.State{Snapshots: source}).Get(nil)
		if err != nil || got.EstimatedPeriod != want {
			t.Fatal(clock, got, err)
		}
	}
}
