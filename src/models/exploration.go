package models

type Opportunity struct {
	Title       string `json:"title"`
	Translation string `json:"translation"`
	Category    string `json:"category"`
	Direction   string `json:"direction"`
}
type Exploration struct {
	Characters []CharacterSummary `json:"characters,omitempty"`
	Mode       string             `json:"mode"`
	Slot       *int               `json:"slot"`
	Suggestion *Opportunity       `json:"suggestion,omitempty"`
}
