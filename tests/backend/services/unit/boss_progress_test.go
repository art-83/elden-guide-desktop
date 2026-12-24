package services_test

import (
	"context"
	"errors"
	"testing"

	"github.com/art-83/elden-guide-desktop/src/models"
	"github.com/art-83/elden-guide-desktop/src/services/bosses"
)

type bossRoster struct {
	list []models.Boss
	err  error
}

func (r *bossRoster) Bosses(context.Context) ([]models.Boss, error) { return r.list, r.err }

func TestBossProgress(t *testing.T) {
	source := &snapshots{}
	roster := &bossRoster{list: []models.Boss{
		{Title: "Margit", MapID: "m10_00_00_00", Flag: 1},
		{Title: "Messmer", MapID: "m21_01_00_00", Flag: 2},
		{Title: "Unmapped", Flag: 3},
	}}
	s := bosses.Progress{Context: t.Context(), Reader: roster, Snapshots: source}
	if _, err := s.Execute(); err == nil {
		t.Fatal("missing character")
	}
	events := &models.EventFlags{Check: func(id uint32) (bool, bool) { return id == 1, id != 3 }}
	source.state = models.SaveSnapshot{Unavailable: true, Characters: []models.Character{{Slot: 3, Name: "Hero", NGCycle: 1, EventFlags: events}, {Slot: 4}}}
	if _, err := s.Execute(); err == nil {
		t.Fatal("ambiguous slot")
	}
	raw, err := s.Execute(map[string]int{"slot": 3})
	if err != nil {
		t.Fatal(err)
	}
	got := raw.(models.BossProgress)
	if got.Slot != 3 || got.Name != "Hero" || got.NGCycle != 1 || !got.Stale {
		t.Fatal(got)
	}
	if len(got.Defeated) != 1 || got.Defeated[0].Title != "Margit" || got.Defeated[0].DLC ||
		len(got.Pending) != 1 || got.Pending[0].Title != "Messmer" || !got.Pending[0].DLC ||
		len(got.Unknown) != 1 || got.Unknown[0].Title != "Unmapped" || got.Unknown[0].DLC {
		t.Fatal(got)
	}
	raw, err = s.Execute(map[string]int{"slot": 4})
	if err != nil {
		t.Fatal(err)
	}
	got = raw.(models.BossProgress)
	if len(got.Unknown) != 3 || got.Defeated == nil || got.Pending == nil || len(got.Defeated)+len(got.Pending) != 0 {
		t.Fatal("missing flags must stay unknown", got)
	}
	for _, arg := range []any{map[string]int{"slot": 2}, map[string]int{"slot": 10}, "invalid"} {
		if _, err := s.Execute(arg); err == nil {
			t.Fatal(arg)
		}
	}
	for _, r := range []bossRoster{{}, {err: errors.New("private path")}} {
		*roster = r
		if _, err := s.Execute(map[string]int{"slot": 3}); err == nil || err.Error() != "boss list unavailable" {
			t.Fatal(err)
		}
	}
}
