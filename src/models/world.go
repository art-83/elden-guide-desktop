package models

type WorldPoint struct {
	Category    string   `json:"category,omitempty"`
	ID          string   `json:"id"`
	Marker      string   `json:"marker,omitempty"`
	Title       string   `json:"title"`
	Translation string   `json:"translation,omitempty"`
	Layer       string   `json:"layer"`
	PixelX      float64  `json:"pixelX"`
	PixelY      float64  `json:"pixelY"`
	Event       string   `json:"event,omitempty"`
	Completed   *bool    `json:"completed"`
	Distance    *float64 `json:"distancePixels,omitempty"`
	Direction   string   `json:"direction,omitempty"`
	Flag        uint32   `json:"-"`
	Region      uint32   `json:"-"`
}

type WorldResult struct {
	Layer    string       `json:"layer,omitempty"`
	Position *MapPosition `json:"savedPosition,omitempty"`
	Points   []WorldPoint `json:"points"`
}
