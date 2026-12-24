package models

type MapPoint struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type MapEvent struct {
	RegionID uint32
	Title    string
	Kind     string
	Flag     uint32
	ItemID   uint32
}

type MapMarker struct {
	RegionID  uint32 `json:"-"`
	EventFlag uint32 `json:"-"`
	EventKind string `json:"eventKind,omitempty"`

	TitlePT       string `json:"titlePT,omitempty"`
	DescriptionPT string `json:"descriptionPT,omitempty"`
	MapPoint
	ID          string `json:"id"`
	Category    string `json:"category"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
	Photo       string `json:"photo,omitempty"`
	PageID      int    `json:"pageId,omitempty"`
}

type MapPosition struct {
	PixelX float64 `json:"pixelX"`
	PixelY float64 `json:"pixelY"`
	MapPoint
	Slot int    `json:"slot"`
	Name string `json:"name"`
}

type MapLevel struct {
	Size  int    `json:"size"`
	Image string `json:"image"`
}
type MapCharacter struct {
	Status map[string]bool `json:"status,omitempty"`
	Slot   int             `json:"slot"`
	Name   string          `json:"name"`
	Level  uint32          `json:"level"`
	Place  PlaceName       `json:"place"`
}
type WikiMap struct {
	Frame      *MapFrame      `json:"-"`
	Characters []MapCharacter `json:"characters,omitempty"`
	Levels     []MapLevel     `json:"levels,omitempty"`
	Layer      string         `json:"layer"`
	Image      string         `json:"image"`
	Markers    []MapMarker    `json:"markers"`
	Positions  []MapPosition  `json:"positions,omitempty"`
}

type MapPointState struct {
	PixelX    *float64 `json:"pixelX"`
	PixelY    *float64 `json:"pixelY"`
	Layer     *string  `json:"layer"`
	RegionID  *uint32  `json:"-"`
	ID        string   `json:"id"`
	Title     string   `json:"title"`
	MapID     *string  `json:"mapId"`
	X         *float64 `json:"x"`
	Y         *float64 `json:"y"`
	Z         *float64 `json:"z"`
	Precision string   `json:"precision"`
	EventKind *string  `json:"eventKind"`
	Flag      *uint32  `json:"-"`
	Completed *bool    `json:"completed"`
}

type MapTile [3]int
type MapTransform struct {
	Target                             MapTile
	SourceX, SourceZ, TargetX, TargetZ float64
}
type MapFrame struct {
	Left, SpanX, Top, SpanZ float64
	Width, Height           int
	Transforms              map[MapTile][]MapTransform
}
