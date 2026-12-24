package save

import (
	"math"
	"strconv"
	"strings"

	"github.com/art-83/elden-guide-desktop/src/models"
)

// maxGraceDistance exceeds the distance from nearly all known open-world points
// to their nearest grace. Farther positions keep the region name.
const maxGraceDistance = 500

type position struct {
	space   string
	x, y, z float64
}

// placeFor names large areas from the fixed table and other maps by their graces.
func placeFor(location models.SavedLocation, graces []models.Grace) models.PlaceName {
	if place, ok := places[location.MapID]; ok {
		return place
	}
	fallback := placeName(location.MapID)
	from, ok := resolve(location.MapID, float64(location.X), float64(location.Y), float64(location.Z))
	if !ok {
		return fallback
	}
	var nearest *models.Grace
	matches, distance := 0, math.Inf(1)
	for i := range graces {
		g := &graces[i]
		to, ok := resolve(g.MapID, g.X, g.Y, g.Z)
		if !ok || to.space != from.space {
			continue
		}
		matches++
		if d := math.Hypot(math.Hypot(to.x-from.x, to.z-from.z), to.y-from.y); d < distance {
			nearest, distance = g, d
		}
	}
	if nearest == nil {
		return fallback
	}
	name := models.PlaceName{EN: nearest.Title, PT: nearest.Translation}
	if name.PT == "" {
		name.PT = name.EN
	}
	if matches == 1 && minorDungeon(location.MapID) {
		return name
	}
	if openWorld(location.MapID) && distance > maxGraceDistance {
		return fallback
	}
	return models.PlaceName{EN: "Near " + name.EN, PT: "Perto de " + name.PT}
}

// resolve joins open-world tiles into one coordinate space. Other maps keep
// local coordinates, which are only comparable within the same map.
func resolve(mapID string, x, y, z float64) (position, bool) {
	if !openWorld(mapID) {
		return position{mapID, x, y, z}, mapID != ""
	}
	parts := strings.Split(mapID, "_")
	if len(parts) != 4 {
		return position{}, false
	}
	var tile [3]int
	for i := range tile {
		value, err := strconv.Atoi(parts[i+1])
		if err != nil {
			return position{}, false
		}
		tile[i] = value
	}
	if tile[2] < 0 || tile[2] > 2 {
		return position{}, false
	}
	size := float64(int(256) << tile[2])
	return position{parts[0], (float64(tile[0])+.5)*size + x, y, (float64(tile[1])+.5)*size + z}, true
}

func openWorld(mapID string) bool {
	return strings.HasPrefix(mapID, "m60_") || strings.HasPrefix(mapID, "m61_")
}

// minorDungeon covers catacombs, caves, tunnels, gaols and forges. Their only
// grace carries the dungeon name.
func minorDungeon(mapID string) bool {
	area, _, _ := strings.Cut(mapID, "_")
	switch area {
	case "m30", "m31", "m32", "m40", "m41", "m42", "m43":
		return true
	}
	return false
}
