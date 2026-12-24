package models

import "time"

type WorldProgress struct {
	VisibleMaps    []string `json:"visibleMaps"`
	HiddenMaps     []string `json:"hiddenMaps"`
	UnknownMaps    []string `json:"unknownMaps"`
	UnlockedAreas  []string `json:"unlockedAreas"`
	UnnamedRegions int      `json:"unnamedRegions"`
}

type WorldState struct {
	SavedWorldTime      string        `json:"savedWorldTime,omitempty"`
	EstimatedPeriod     string        `json:"estimatedPeriod"`
	Slot                int           `json:"slot"`
	Name                string        `json:"name"`
	NGCycle             uint32        `json:"ngCycle"`
	Location            SavedLocation `json:"location"`
	UpdatedAt           time.Time     `json:"updatedAt"`
	Stale               bool          `json:"stale"`
	VisibleMapCount     *int          `json:"visibleMapCount"`
	UnlockedRegionCount *int          `json:"unlockedRegionCount"`
	WorldProgress
}
