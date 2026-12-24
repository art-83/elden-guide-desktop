package models

type NearbyPoint struct {
	ID          string  `json:"id"`
	Marker      string  `json:"marker,omitempty"`
	Title       string  `json:"title"`
	Description string  `json:"description,omitempty"`
	Layer       string  `json:"layer"`
	PixelX      float64 `json:"pixelX"`
	PixelY      float64 `json:"pixelY"`
	Distance    float64 `json:"distance"`
	Flag        uint32  `json:"-"`
	Event       string  `json:"event"`
	Completed   *bool   `json:"completed"`
	PageID      int     `json:"pageId,omitempty"`
}

type NearbyResult struct {
	Status  string       `json:"status"`
	Message string       `json:"message"`
	Point   *NearbyPoint `json:"point,omitempty"`
}
