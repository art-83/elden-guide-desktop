package character

import (
	"bytes"
	"encoding/json"
	"errors"

	"github.com/art-83/elden-guide-desktop/src/contracts"
	"github.com/art-83/elden-guide-desktop/src/models"
)

type CheckSelfState struct {
	Snapshots contracts.SnapshotProvider
}

func (s CheckSelfState) Execute(args ...any) (any, error) {
	slot, err := RequestedSlot(args)
	if err != nil {
		return nil, err
	}
	state, err := s.Check(slot)
	if err != nil {
		return nil, err
	}
	return state, nil
}

func RequestedSlot(args []any) (*int, error) {
	var request struct {
		Slot *int `json:"slot"`
	}
	if len(args) > 0 {
		if len(args) != 1 {
			return nil, errors.New("expected at most one character request")
		}
		raw, err := json.Marshal(args[0])
		if err != nil {
			return nil, err
		}
		decoder := json.NewDecoder(bytes.NewReader(raw))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&request) != nil || request.Slot == nil {
			return nil, errors.New("expected a character slot from 0 to 9")
		}
	}
	return request.Slot, nil
}

func (s CheckSelfState) Check(slot *int) (models.SelfState, error) {
	state := s.Snapshots.Snapshot()
	c, err := SelectSaved(state, slot)
	if err != nil {
		return models.SelfState{}, err
	}
	return selfState(state, c), nil
}

func SelectSaved(state models.SaveSnapshot, slot *int) (*models.Character, error) {
	if slot != nil && (*slot < 0 || *slot > 9) {
		return nil, errors.New("expected a character slot from 0 to 9")
	}

	if len(state.Characters) == 0 {
		return nil, errors.New("no saved character available")
	}
	if slot == nil && len(state.Characters) > 1 {
		return nil, errors.New("select a character slot")
	}
	for i := range state.Characters {
		c := &state.Characters[i]
		if slot == nil || c.Slot == *slot {
			return c, nil
		}
	}
	return nil, errors.New("character slot is empty")
}

func selfState(state models.SaveSnapshot, c *models.Character) models.SelfState {
	return models.SelfState{
		UpdatedAt: state.UpdatedAt,
		Stale:     state.Unavailable,
		Profile: models.CharacterProfile{
			Slot: c.Slot, Name: c.Name, Level: c.Level, Runes: c.Runes,
			ClassID: c.ClassID, StartingClass: startingClass(c.ClassID), Gender: c.Gender, NGCycle: c.NGCycle,
		},
		Attributes: c.Attributes,
		Location:   c.Location,
		Equipment:  c.Equipment,
		Warnings:   c.Warnings,
	}
}

func startingClass(id uint8) string {
	names := [...]string{0: "Vagabond", 1: "Warrior", 2: "Hero", 3: "Bandit", 4: "Astrologer", 5: "Prophet", 6: "Confessor", 7: "Samurai", 8: "Prisoner", 9: "Wretch"}
	if int(id) >= len(names) {
		return ""
	}
	return names[id]
}
