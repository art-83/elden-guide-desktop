package services_test

import (
	"context"
	"testing"
	"time"

	"github.com/art-83/elden-guide-desktop/src/models"
	"github.com/art-83/elden-guide-desktop/src/services/world"
)

type radarMap struct {
	calls  int
	boss   float64
	active bool
}

func (m *radarMap) Activity(context.Context) models.GameActivity {
	return models.GameActivity{Running: m.active, ModLoaded: true, WorldStatus: "active"}
}
func (*radarMap) MapFrame(context.Context, string) (*models.MapFrame, error) {
	return &models.MapFrame{Left: 7040, SpanX: 8192, Top: 16512, SpanZ: -8192, Width: 4096, Height: 4096}, nil
}
func (m *radarMap) WorldPoints(_ context.Context, _ string, layer string, o models.MapPosition) ([]models.WorldPoint, error) {
	m.calls++
	var list []models.WorldPoint
	for i, p := range []struct {
		title, category string
		dx              float64
	}{
		{"done", "Sites of Grace", 1}, {"unknown", "Flask Upgrades", 2}, {"Sword", "Weapons", 3}, {"Deathbird", "Bosses", m.boss}, {"Stone", "Upgrade Materials", 85}, {"Far", "Maps", 201},
	} {
		list = append(list, models.WorldPoint{Title: p.title, Category: p.category, Layer: layer, PixelX: o.PixelX + p.dx, PixelY: o.PixelY, Flag: uint32(i + 1)})
	}
	return list, nil
}
func TestExplorationRadar(t *testing.T) {
	now := time.Now()
	c := models.Character{Slot: 1, Location: models.SavedLocation{MapID: "m60_40_40_00"}, WorldTime: "12:00:00", EventFlags: &models.EventFlags{Check: func(flag uint32) (bool, bool) { return flag == 1, flag != 2 }}}
	c.Equipment.RightHand[0].Name = "Sword"
	saves := &snapshots{state: models.SaveSnapshot{Characters: []models.Character{c}, UpdatedAt: now}}
	atlas := &radarMap{active: true, boss: 90}
	radar := world.Radar{Reader: atlas, Game: atlas, Snapshots: saves}
	poll := func(quiet bool) string {
		raw, err := radar.Execute(quiet)
		if err != nil {
			t.Fatal(err)
		}
		if hint := raw.(models.Exploration).Suggestion; hint != nil {
			return hint.Title
		}
		return ""
	}
	radar.Scan(t.Context(), now)
	if atlas.calls != 0 {
		t.Fatal("silent mode scanned")
	}
	if _, err := radar.Execute("invalid"); err == nil {
		t.Fatal("unknown mode")
	}
	saves.state.Characters = append(saves.state.Characters, models.Character{Slot: 2})
	if _, err := radar.Execute("assisted"); err == nil {
		t.Fatal("ambiguous slot")
	}
	if _, err := radar.Execute("discreet", map[string]int{"slot": 1}); err != nil {
		t.Fatal(err)
	}
	saves.state.Unavailable = true
	radar.Scan(t.Context(), now)
	saves.state.Unavailable = false
	atlas.active = false
	radar.Scan(t.Context(), now)
	atlas.active = true
	radar.Scan(t.Context(), now)
	radar.Scan(t.Context(), now)
	if atlas.calls != 1 || poll(false) != "" || poll(true) != "Stone" || poll(true) != "" {
		t.Fatal("unexpected first hint", atlas.calls)
	}
	advance := func(d time.Duration) { now = now.Add(d); saves.state.UpdatedAt = now; radar.Scan(t.Context(), now) }
	advance(time.Minute)
	if atlas.calls != 1 {
		t.Fatal("ignored cooldown")
	}
	advance(10 * time.Minute)
	if poll(true) != "" {
		t.Fatal("repeated hint")
	}
	saves.state.Characters[0].WorldTime = "23:00:00"
	atlas.boss = 15
	advance(time.Minute)
	if poll(true) != "" {
		t.Fatal("boss too close")
	}
	atlas.boss = 90
	advance(time.Minute)
	if got := poll(true); got != "Deathbird" {
		t.Fatal(got)
	}
	radar.Silence()
	advance(20 * time.Minute)
	if atlas.calls != 4 || poll(true) != "" {
		t.Fatal("still scanning", atlas.calls)
	}
}
