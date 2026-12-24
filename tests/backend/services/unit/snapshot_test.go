package services_test

import (
	"context"
	"os"
	"path/filepath"

	"testing"
	"time"

	"github.com/art-83/elden-guide-desktop/src/core/savewatcher"
	"github.com/art-83/elden-guide-desktop/src/models"
	"github.com/art-83/elden-guide-desktop/src/services/save"
)

func TestGetSnapshot(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	w := savewatcher.New(ctx, nil, time.Hour)
	service := save.GetSnapshot{Watcher: w}
	got, err := service.Execute()
	state, ok := got.(savewatcher.Snapshot)
	if err != nil || !ok || !state.UpdatedAt.IsZero() || len(state.Characters) != 0 || state.Unavailable {
		t.Fatalf("unexpected initial response: %+v, %v", got, err)
	}
	for _, arg := range []any{nil, "path", 42} {
		if result, err := service.Execute(arg); err == nil || result != nil {
			t.Fatalf("unexpected argument accepted: %v", arg)
		}
	}
}

type locationReader struct{}

func (locationReader) Characters(string) ([]models.Character, error) {
	return []models.Character{
		{Slot: 0, Location: models.SavedLocation{MapID: "m10_00_00_00"}},
		{Slot: 1, Location: models.SavedLocation{MapID: "m60_42_36_00"}},
		{Slot: 2, Location: models.SavedLocation{MapID: "m61_42_36_00"}},
		{Slot: 3, Location: models.SavedLocation{MapID: "m10_99_00_00", X: 12}},
		{Slot: 4},
	}, nil
}

func TestSnapshotIdentifiesSavedPlaces(t *testing.T) {
	path := filepath.Join(t.TempDir(), "synthetic.sl2")
	if err := os.WriteFile(path, []byte("synthetic"), 0600); err != nil {
		t.Fatal(err)
	}
	w := savewatcher.New(t.Context(), locationReader{}, time.Millisecond)
	w.Watch(path)
	select {
	case <-w.Updates():
	case <-time.After(3 * time.Second):
		t.Fatal("missing snapshot")
	}
	result, err := (save.GetSnapshot{Watcher: w}).Execute()
	if err != nil {
		t.Fatal(err)
	}
	chars := result.(savewatcher.Snapshot).Characters
	if len(chars) != 5 || chars[0].Location.Place != (models.PlaceName{EN: "Stormveil Castle", PT: "Castelo Tempesvéu"}) || chars[1].Location.Place.EN != "Lands Between" || chars[2].Location.Place.EN != "Realm of Shadow" {
		t.Fatalf("unexpected places: %+v", chars)
	}
	if chars[3].Location != (models.SavedLocation{MapID: "m10_99_00_00", X: 12}) || chars[4].Location != (models.SavedLocation{}) {
		t.Fatal("unknown or missing location was changed")
	}
}
