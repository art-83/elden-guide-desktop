package services_test

import (
	"testing"
	"time"

	"github.com/art-83/elden-guide-desktop/src/models"
	"github.com/art-83/elden-guide-desktop/src/services/character"
)

type snapshots struct{ state models.SaveSnapshot }

func (s *snapshots) Snapshot() models.SaveSnapshot { return s.state }

func TestCheckSelfState(t *testing.T) {
	source := &snapshots{}
	service := character.CheckSelfState{Snapshots: source}
	if result, err := service.Execute(); err == nil || result != nil {
		t.Fatal("accepted empty snapshot")
	}
	c := models.Character{Slot: 7, Name: "Example", Level: 40, Runes: 500, ClassID: 3, Gender: 1, NGCycle: 2, Warnings: []string{"partial"}}
	c.Location.MapID = "m10_00_00_00"
	c.Location.Place.EN = "Stormveil Castle"
	c.Attributes.Mind = 15
	c.Equipment.Available = true
	c.Equipment.LeftHand[2].Name = "Reduvia"
	source.state = models.SaveSnapshot{UpdatedAt: time.Unix(500, 0), Characters: []models.Character{c}}
	result, err := service.Execute()
	if err != nil {
		t.Fatal(err)
	}
	got := result.(models.SelfState)
	if got.Profile != (models.CharacterProfile{StartingClass: "Bandit", Slot: 7, Name: "Example", Level: 40, Runes: 500, ClassID: 3, Gender: 1, NGCycle: 2}) || got.Location != c.Location || got.Attributes != c.Attributes || got.Equipment != c.Equipment || got.Stale || got.UpdatedAt != source.state.UpdatedAt || len(got.Warnings) != 1 {
		t.Fatalf("incomplete state: %+v", got)
	}
	source.state.Characters = append(source.state.Characters, models.Character{Slot: 0, Name: "Example"})
	source.state.Unavailable = true
	for _, args := range [][]any{nil, {nil}, {0}, {map[string]any{}}, {map[string]any{"slot": nil}}, {map[string]any{"slot": 1}}, {map[string]any{"slot": -1}}, {map[string]any{"slot": 10}}, {map[string]any{"slot": 0.5}}, {map[string]any{"slot": 0, "path": "local"}}, {nil, nil}} {
		if v, err := service.Execute(args...); err == nil || v != nil {
			t.Fatalf("accepted invalid or ambiguous selection: %v", args)
		}
	}
	result, err = service.Execute(map[string]any{"slot": float64(0)})
	if err != nil {
		t.Fatal(err)
	}
	got = result.(models.SelfState)
	if got.Profile.Slot != 0 || got.Equipment.Available || !got.Stale || got.UpdatedAt != source.state.UpdatedAt {
		t.Fatalf("incorrect cached character: %+v", got)
	}
}

func TestCharacterArchetypesFromSave(t *testing.T) {
	for id, want := range map[uint8]string{0: "Vagabond", 1: "Warrior", 2: "Hero", 3: "Bandit", 4: "Astrologer", 5: "Prophet", 6: "Confessor", 7: "Samurai", 8: "Prisoner", 9: "Wretch", 10: "", 255: ""} {
		service := character.CheckSelfState{Snapshots: &snapshots{state: models.SaveSnapshot{Characters: []models.Character{{ClassID: id}}}}}
		got, err := service.Check(nil)
		if err != nil || got.Profile.ClassID != id || got.Profile.StartingClass != want {
			t.Fatalf("class %d: got %q, want %q, error %v", id, got.Profile.StartingClass, want, err)
		}
	}
}

type profileSource struct {
	snapshots
	reads int
}

func (s *profileSource) Snapshot() models.SaveSnapshot {
	s.reads++
	return s.state
}

func TestProfileReadsOneConsistentSnapshot(t *testing.T) {
	source := &profileSource{}
	service := character.Profile{Snapshots: source}
	read := func(want int, args ...any) {
		t.Helper()
		before := source.reads
		raw, err := service.Execute(args...)
		if err != nil || source.reads != before+1 {
			t.Fatal(err, source.reads)
		}
		result := raw.(models.ProfileSnapshot)
		if len(result.Characters) != len(source.state.Characters) || result.Unavailable != source.state.Unavailable {
			t.Fatal(result)
		}
		if want < 0 {
			if result.Selected != nil {
				t.Fatal("unexpected selection")
			}
			return
		}
		if result.Selected == nil || result.Selected.Profile.Slot != want || result.Selected.Stale != source.state.Unavailable {
			t.Fatal(result)
		}
	}
	read(-1)
	source.state.Characters = []models.Character{{Slot: 7, Name: "Example", Level: 12}}
	read(7)
	read(7, map[string]int{"slot": 0})
	source.state.Characters = append(source.state.Characters, models.Character{Slot: 0})
	source.state.Unavailable = true
	read(-1)
	read(-1, map[string]int{"slot": 1})
	read(0, map[string]int{"slot": 0})
	for _, arg := range []any{nil, map[string]int{"slot": 10}, map[string]int{"slot": -1}, map[string]int{"other": 4}} {
		if _, err := service.Execute(arg); err == nil {
			t.Fatal("invalid request accepted")
		}
	}
}
