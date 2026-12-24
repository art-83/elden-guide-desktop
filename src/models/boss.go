package models

import "time"

type Boss struct {
	Title       string `json:"title"`
	Translation string `json:"translation,omitempty"`
	DLC         bool   `json:"dlc"`
	MapID       string `json:"-"`
	Flag        uint32 `json:"-"`
}

type BossProgress struct {
	Slot      int       `json:"slot"`
	Name      string    `json:"name"`
	NGCycle   uint32    `json:"ngCycle"`
	UpdatedAt time.Time `json:"updatedAt"`
	Stale     bool      `json:"stale"`
	Defeated  []Boss    `json:"defeated"`
	Pending   []Boss    `json:"pending"`
	Unknown   []Boss    `json:"unknown"`
}
