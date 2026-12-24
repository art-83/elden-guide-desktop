package wiki_test

import (
	"math"
	"testing"

	"github.com/art-83/elden-guide-desktop/src/models"
	"github.com/art-83/elden-guide-desktop/src/services/wiki"
)

func TestBeaconProjection(t *testing.T) {
	frame := &models.MapFrame{Left: 7040, SpanX: 8192, Top: 16512, SpanZ: -8192, Width: 4096, Height: 4096}
	point, ok := wiki.BeaconFromPixel(100, 300, frame)
	if !ok || point.X != 200 || point.Y != 600 {
		t.Fatal(point, ok)
	}
	x, y, ok := wiki.PixelFromBeacon(point, frame)
	if !ok || math.Abs(x-100) > 1e-9 || math.Abs(y-300) > 1e-9 {
		t.Fatal(x, y, ok)
	}
	for _, pixel := range [][2]float64{{-1, 1}, {1, 4097}, {math.NaN(), 1}, {0, 0}} {
		if _, ok := wiki.BeaconFromPixel(pixel[0], pixel[1], frame); ok {
			t.Fatal("accepted", pixel)
		}
	}
	if _, ok := wiki.BeaconFromPixel(1, 1, nil); ok {
		t.Fatal("missing frame accepted")
	}
	if _, _, ok := wiki.PixelFromBeacon(models.MapPoint{X: 9000, Y: 1}, frame); ok {
		t.Fatal("position outside the image accepted")
	}
}

func TestCatacombsMapUnits(t *testing.T) {
	frame := &models.MapFrame{Left: 6596.66175, SpanX: 10535.41607, Top: 17213.77987, SpanZ: -10543.78491, Width: 8192, Height: 8192}
	// Overland location 835, distinct from grace 836 and weapon 846.
	point, ok := wiki.BeaconFromPixel(3363.65436928, 5596.056567808, frame)
	if !ok || math.Abs(point.X-3882.52824) > 0.0001 || math.Abs(point.Y-6500.81007) > 0.0001 {
		t.Fatal(point)
	}
}
