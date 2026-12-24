package models

type Character struct {
	WorldTime       string          `json:"-"`
	World           WorldProgress   `json:"-"`
	UnlockedRegions []uint32        `json:"-"`
	Items           []InventoryItem `json:"-"`
	Slot            int             `json:"slot"`
	Name            string          `json:"name"`
	Level           uint32          `json:"level"`
	Runes           uint32          `json:"runes"`
	ClassID         uint8           `json:"classId"`
	Gender          uint8           `json:"gender"`
	NGCycle         uint32          `json:"ngCycle"`
	Location        SavedLocation   `json:"location,omitzero"`
	Attributes      Attributes      `json:"attributes"`
	Equipment       Equipment       `json:"equipment,omitzero"`
	EventFlags      *EventFlags     `json:"eventFlags,omitempty"`
	Warnings        []string        `json:"warnings,omitempty"`
}

type PlaceName struct {
	EN string `json:"en"`
	PT string `json:"pt"`
}

type SavedLocation struct {
	Place    PlaceName  `json:"place,omitzero"`
	MapID    string     `json:"mapId"`
	X        float32    `json:"x"`
	Y        float32    `json:"y"`
	Z        float32    `json:"z"`
	Rotation [4]float32 `json:"rotation"`
}
