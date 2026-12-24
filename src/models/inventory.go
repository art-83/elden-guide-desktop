package models

import "time"

const (
	InInventory = "inventory"
	InKeyItems  = "key"
	InStorage   = "storage"
)

// InventoryItem adds up identical records kept in the same place.
type InventoryItem struct {
	ItemID      uint32 `json:"itemId"`
	Name        string `json:"name,omitempty"`
	Translation string `json:"translation,omitempty"`
	Category    string `json:"category,omitempty"`
	Upgrade     int    `json:"upgrade,omitempty"`
	Affinity    string `json:"affinity,omitempty"`
	Quantity    uint32 `json:"quantity"`
	Place       string `json:"place"`
}

type Inventory struct {
	Slot      int             `json:"slot"`
	Name      string          `json:"name"`
	UpdatedAt time.Time       `json:"updatedAt"`
	Stale     bool            `json:"stale"`
	Items     []InventoryItem `json:"items"`
}
