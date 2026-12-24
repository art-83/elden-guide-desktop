package services_test

import (
	"context"
	"errors"
	"testing"

	"github.com/art-83/elden-guide-desktop/src/models"
	"github.com/art-83/elden-guide-desktop/src/services/save"
)

type graceList struct {
	list []models.Grace
	err  error
}

func (g graceList) Graces(context.Context) ([]models.Grace, error) { return g.list, g.err }

func TestSnapshotNamesPlacesFromGraces(t *testing.T) {
	graces := graceList{list: []models.Grace{
		{Title: "Godrick the Grafted", MapID: "m10_00_00_00"},
		{Title: "Stormfoot Catacombs", Translation: "Catacumbas", MapID: "m30_02_00_00"},
		{Title: "Groveside Cave", MapID: "m31_03_00_00"},
		{Title: "Gael Tunnel", MapID: "m32_07_00_00"},
		{Title: "Rear Entrance", MapID: "m32_07_00_00", X: 100},
		{Title: "Astel", MapID: "m12_04_00_00"},
		{Title: "The First Step", Translation: "O Primeiro Passo", MapID: "m60_42_36_00", X: -100},
		{Title: "Next Tile", MapID: "m60_43_36_00", X: -120},
		{Title: "Gravesite Plain", MapID: "m61_42_36_00"},
	}}
	name := func(en, pt string) models.PlaceName { return models.PlaceName{EN: en, PT: pt} }
	lands, castle := name("Lands Between", "Terras Intermédias"), name("Stormveil Castle", "Castelo Tempesvéu")
	for _, test := range []struct {
		at   models.SavedLocation
		want models.PlaceName
	}{
		{models.SavedLocation{MapID: "m10_00_00_00"}, castle},
		{models.SavedLocation{MapID: "m30_02_00_00", X: 900}, name("Stormfoot Catacombs", "Catacumbas")},
		{models.SavedLocation{MapID: "m31_03_00_00"}, name("Groveside Cave", "Groveside Cave")},
		{models.SavedLocation{MapID: "m32_07_00_00", X: 80}, name("Near Rear Entrance", "Perto de Rear Entrance")},
		{models.SavedLocation{MapID: "m12_04_00_00"}, name("Near Astel", "Perto de Astel")},
		{models.SavedLocation{MapID: "m60_42_36_00", X: -90}, name("Near The First Step", "Perto de O Primeiro Passo")},
		{models.SavedLocation{MapID: "m60_42_36_00", X: 120}, name("Near Next Tile", "Perto de Next Tile")},
		{models.SavedLocation{MapID: "m61_42_36_00"}, name("Near Gravesite Plain", "Perto de Gravesite Plain")},
		{models.SavedLocation{MapID: "m60_10_10_00"}, lands},
		{models.SavedLocation{MapID: "m60_42_36_00", Y: 900}, lands},
		{models.SavedLocation{MapID: "m60_42_36_10"}, lands},
		{models.SavedLocation{MapID: "m60_42"}, lands},
		{models.SavedLocation{MapID: "m99_00_00_00"}, models.PlaceName{}},
		{models.SavedLocation{}, models.PlaceName{}},
	} {
		source := &snapshots{state: models.SaveSnapshot{Characters: []models.Character{{Location: test.at}}}}
		got := (save.GetSnapshot{Context: t.Context(), Watcher: source, Graces: graces}).Snapshot().Characters[0].Location
		if got.Place != test.want || got.MapID != test.at.MapID || got.X != test.at.X {
			t.Errorf("%+v: got %+v, want %+v", test.at, got.Place, test.want)
		}
	}
	source := &snapshots{state: models.SaveSnapshot{Characters: []models.Character{{Location: models.SavedLocation{MapID: "m60_42_36_00"}}, {Location: models.SavedLocation{MapID: "m10_00_00_00"}}}}}
	chars := (save.GetSnapshot{Context: t.Context(), Watcher: source, Graces: graceList{err: errors.New("no wiki")}}).Snapshot().Characters
	if chars[0].Location.Place != lands || chars[1].Location.Place != castle {
		t.Fatal("missing database must keep fixed names", chars)
	}
}
