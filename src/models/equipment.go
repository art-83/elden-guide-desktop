package models

// An empty item preserves the position of an unused slot.
type EquippedItem struct {
	ItemID   uint32 `json:"itemId,omitempty"`
	BaseID   uint32 `json:"baseId,omitempty"`
	Name     string `json:"name,omitempty"`
	Category string `json:"category,omitempty"`
	Upgrade  int    `json:"upgrade,omitempty"`
	Affinity string `json:"affinity,omitempty"`
	Active   bool   `json:"active,omitempty"`
}

type Armor struct {
	Head  EquippedItem `json:"head"`
	Chest EquippedItem `json:"chest"`
	Arms  EquippedItem `json:"arms"`
	Legs  EquippedItem `json:"legs"`
}

type Equipment struct {
	Available  bool             `json:"available"`
	LeftHand   [3]EquippedItem  `json:"leftHand"`
	RightHand  [3]EquippedItem  `json:"rightHand"`
	Arrows     [2]EquippedItem  `json:"arrows"`
	Bolts      [2]EquippedItem  `json:"bolts"`
	Armor      Armor            `json:"armor"`
	Talismans  [4]EquippedItem  `json:"talismans"`
	QuickItems [10]EquippedItem `json:"quickItems"`
	Pouch      [6]EquippedItem  `json:"pouch"`
	Spells     [14]EquippedItem `json:"spells"`
	Physick    [2]EquippedItem  `json:"physick"`
	GreatRune  EquippedItem     `json:"greatRune"`
}
