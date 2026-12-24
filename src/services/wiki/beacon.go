package wiki

import "github.com/art-83/elden-guide-desktop/src/models"

// ProjectPosition and the wiki importer use tile * 256 + local. The game
// measures from the tile corner, adding 128 before applying the map origin.
const (
	beaconOriginX = 7168 - 128
	beaconOriginZ = 16640 - 128
)

// BeaconFromPixel converts a map image pixel to the coordinates stored by the game.
func BeaconFromPixel(x, y float64, frame *models.MapFrame) (models.MapPoint, bool) {
	if !validFrame(frame) || !(x >= 0 && x <= float64(frame.Width) && y >= 0 && y <= float64(frame.Height)) {
		return models.MapPoint{}, false
	}
	p := models.MapPoint{
		X: frame.Left + x/float64(frame.Width)*frame.SpanX - beaconOriginX,
		Y: beaconOriginZ - frame.Top - y/float64(frame.Height)*frame.SpanZ,
	}
	return p, p.X > 0 && p.Y > 0
}

// PixelFromBeacon converts coordinates stored by the game to a map image pixel.
func PixelFromBeacon(p models.MapPoint, frame *models.MapFrame) (x, y float64, ok bool) {
	if !validFrame(frame) {
		return 0, 0, false
	}
	x = (p.X + beaconOriginX - frame.Left) / frame.SpanX * float64(frame.Width)
	y = (beaconOriginZ - p.Y - frame.Top) / frame.SpanZ * float64(frame.Height)
	return x, y, x >= 0 && x <= float64(frame.Width) && y >= 0 && y <= float64(frame.Height)
}

func validFrame(frame *models.MapFrame) bool {
	return frame != nil && frame.SpanX != 0 && frame.SpanZ != 0 && frame.Width > 0 && frame.Height > 0
}
