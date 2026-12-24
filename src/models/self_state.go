package models

import "time"

type CharacterProfile struct {
	Slot          int    `json:"slot"`
	Name          string `json:"name"`
	Level         uint32 `json:"level"`
	Runes         uint32 `json:"runes"`
	StartingClass string `json:"startingClass,omitempty"`
	ClassID       uint8  `json:"classId"`
	Gender        uint8  `json:"gender"`
	NGCycle       uint32 `json:"ngCycle"`
}

type SelfState struct {
	UpdatedAt  time.Time        `json:"updatedAt"`
	Stale      bool             `json:"stale"`
	Profile    CharacterProfile `json:"profile"`
	Attributes Attributes       `json:"attributes"`
	Location   SavedLocation    `json:"location,omitzero"`
	Equipment  Equipment        `json:"equipment"`
	Warnings   []string         `json:"warnings,omitempty"`
}

type CharacterSummary struct {
	Slot  int    `json:"slot"`
	Name  string `json:"name"`
	Level uint32 `json:"level"`
}

type ProfileSnapshot struct {
	Characters  []CharacterSummary `json:"characters"`
	Unavailable bool               `json:"unavailable"`
	Selected    *SelfState         `json:"selected,omitempty"`
}
