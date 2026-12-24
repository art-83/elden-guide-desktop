package wiki

import (
	"math"
	"regexp"
	"strconv"

	"github.com/art-83/elden-guide-desktop/src/models"
)

var gameTile = regexp.MustCompile(`^m(\d\d)_(\d\d)_(\d\d)_(\d\d)$`)

func ProjectPosition(location models.SavedLocation, layer string, frame *models.MapFrame) (models.MapPosition, bool) {
	var p models.MapPosition
	if frame == nil {
		if layer != "overland" {
			return p, false
		}
		point, ok := ProjectOverland(location)
		p.MapPoint = point
		p.PixelX, p.PixelY = 8192*point.X, 8192*point.Y
		return p, ok
	}
	parts := gameTile.FindStringSubmatch(location.MapID)
	if parts == nil {
		return p, false
	}
	var tile models.MapTile
	for i := range tile {
		tile[i], _ = strconv.Atoi(parts[i+1])
	}
	lod, _ := strconv.Atoi(parts[4])
	expected := "overland"
	if tile[0] == 12 {
		expected = "underground"
	} else if tile[0] == 11 && tile[1] == 5 || tile[0] == 19 && tile[1] == 0 {
		expected = "ashen"
	}
	if expected != layer {
		return p, false
	}
	x, z := float64(location.X), float64(location.Z)
	visited := map[models.MapTile]bool{}
	for tile[0] != 60 {
		if tile[0] == 61 {
			return p, false
		}
		visited[tile] = true
		var best models.MapTransform
		priority, distance := 4, math.Inf(1)
		for _, r := range frame.Transforms[tile] {
			if visited[r.Target] {
				continue
			}
			rank := 0
			if r.Target[0] != 60 && r.Target[0] != 61 {
				rank += 2
			}
			if r.SourceX == 0 && r.SourceZ == 0 {
				rank++
			}
			d := math.Hypot(x-r.SourceX, z-r.SourceZ)
			if rank < priority || rank == priority && d < distance {
				best, priority, distance = r, rank, d
			}
		}
		if priority == 4 {
			return p, false
		}
		x += best.TargetX - best.SourceX
		z += best.TargetZ - best.SourceZ
		tile, lod = best.Target, 0
	}
	if lod > 2 || frame.SpanX == 0 || frame.SpanZ == 0 {
		return p, false
	}
	size := float64(int(256) << lod)
	p.X = ((float64(tile[1])+.5)*size - 128 + x - frame.Left) / frame.SpanX
	p.Y = ((float64(tile[2])+.5)*size - 128 + z - frame.Top) / frame.SpanZ
	p.PixelX, p.PixelY = p.X*float64(frame.Width), p.Y*float64(frame.Height)
	return p, p.X >= 0 && p.X <= 1 && p.Y >= 0 && p.Y <= 1
}
