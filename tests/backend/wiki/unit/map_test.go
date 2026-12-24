package wiki_test

import (
	"context"
	"errors"
	"math"
	"strconv"
	"testing"

	"github.com/art-83/elden-guide-desktop/src/models"
	service "github.com/art-83/elden-guide-desktop/src/services/wiki"
)

type atlasSource struct {
	state models.SaveSnapshot
	err   error
}

func (s atlasSource) Snapshot() models.SaveSnapshot { return s.state }
func (s atlasSource) Map(_ context.Context, layer string) (models.WikiMap, error) {
	return models.WikiMap{Layer: layer}, s.err
}

func TestMapProjectsOnlySupportedFreshPositions(t *testing.T) {
	source := atlasSource{state: models.SaveSnapshot{Characters: []models.Character{
		{Slot: 2, Name: "Test", Location: models.SavedLocation{MapID: "m60_42_36_00", X: -11.53, Z: -56.72}},
		{Location: models.SavedLocation{MapID: "m60_42_36_01"}},
		{Location: models.SavedLocation{MapID: "m60_99_99_00"}},
	}}}
	s := service.Map{Context: context.Background(), Reader: source, Snapshot: &source}
	for _, layer := range []string{"overland", "underground", "ashen", "overland"} {
		v, err := s.Execute(map[string]string{"layer": layer})
		if err != nil {
			t.Fatal(err)
		}
		m := v.(models.WikiMap)
		if source.state.Unavailable {
			if len(m.Characters) != 0 {
				t.Fatal("Stale characters exposed")
			}
		} else if len(m.Characters) != 3 || m.Characters[0].Slot != 2 || m.Characters[0].Name != "Test" {
			t.Fatal("Incomplete save roster")
		}
		if layer == "overland" && !source.state.Unavailable {
			if len(m.Positions) != 1 {
				t.Fatal(m)
			}
			p := m.Positions[0]
			if p.Slot != 2 || math.Abs(p.X-.391654) > .003 || math.Abs(p.Y-.763808) > .003 {
				t.Fatal(p)
			}
		} else if len(m.Positions) != 0 {
			t.Fatal(m)
		}
		source.state.Unavailable = layer == "ashen"
	}
}
func TestMapRejectsInvalidRequestAndPropagatesFailure(t *testing.T) {
	failure := errors.New("missing database")
	s := service.Map{Reader: atlasSource{err: failure}}
	for _, q := range []any{nil, 42, map[string]string{"layer": "unknown"}} {
		if _, err := s.Execute(q); err == nil || errors.Is(err, failure) {
			t.Fatal(err)
		}
	}
	if _, err := s.Execute(map[string]string{"layer": "ashen"}); !errors.Is(err, failure) {
		t.Fatal(err)
	}
}

type eventMap struct{ atlasSource }

func (s eventMap) Map(context.Context, string) (models.WikiMap, error) {
	return models.WikiMap{Markers: []models.MapMarker{{ID: "a", EventFlag: 1}, {ID: "b", EventFlag: 2}, {ID: "c"}, {ID: "region", RegionID: 6100000}}}, nil
}

func TestMapProgressPerCharacter(t *testing.T) {
	s := eventMap{}
	for i := 0; i < 2; i++ {
		s.state.Characters = append(s.state.Characters, models.Character{Slot: i, UnlockedRegions: []uint32{6100000}, EventFlags: &models.EventFlags{Check: func(id uint32) (bool, bool) { return i == 1, id == 1 }}})
	}
	svc := service.Map{Reader: s, Snapshot: s}
	out, err := svc.Execute(map[string]any{"layer": "underground", "progressOnly": true})
	if err != nil {
		t.Fatal(err)
	}
	m := out.(models.WikiMap)
	if len(m.Markers) != 0 || len(m.Characters) != 2 {
		t.Fatal(m)
	}
	for i, c := range m.Characters {
		if done, known := c.Status["a"]; !known || done != (i == 1) || len(c.Status) != 2 || !c.Status["region"] {
			t.Fatal(c)
		}
	}
}

func (s atlasSource) MapPoint(_ context.Context, id string) (models.MapPointState, error) {
	flag := uint32(76100)
	return models.MapPointState{ID: id, Flag: &flag}, s.err
}

func TestPointStatusRequiresMatchingFreshSlot(t *testing.T) {
	s := atlasSource{state: models.SaveSnapshot{Characters: []models.Character{{Slot: 0, EventFlags: &models.EventFlags{Check: func(id uint32) (bool, bool) { return false, id == 76100 }}}}}}
	svc := service.MapPoint{Reader: s, Snapshot: &s}
	if _, err := svc.Execute(map[string]any{"id": "p"}); err == nil {
		t.Fatal("missing slot accepted")
	}
	for _, slot := range []int{0, 1, 0} {
		out, err := svc.Execute(map[string]any{"id": "p", "slot": slot})
		if err != nil {
			t.Fatal(err)
		}
		done := out.(models.MapPointState).Completed
		if (done != nil) != (slot == 0 && !s.state.Unavailable) || done != nil && *done {
			t.Fatal("unexpected state")
		}
		s.state.Unavailable = slot == 1
	}
}

func TestMapFrameProjectsSaveToImagePixels(t *testing.T) {
	a, b := models.MapTile{12, 1, 0}, models.MapTile{35, 1, 0}
	f := &models.MapFrame{SpanX: 512, Top: 512, SpanZ: -512, Width: 8192, Height: 8192, Transforms: map[models.MapTile][]models.MapTransform{
		a: {{Target: b}}, b: {{Target: a}, {Target: models.MapTile{60, 1, 1}, SourceX: 30, SourceZ: 10}},
	}}
	p := models.SavedLocation{MapID: "m12_01_00_00", X: 30, Y: 94, Z: 10}
	got, ok := service.ProjectPosition(p, "underground", f)
	if !ok || got.PixelX != 4096 || got.PixelY != 4096 {
		t.Fatal(got)
	}
	if _, ok := service.ProjectPosition(p, "overland", f); ok {
		t.Fatal("cross-layer projection")
	}
	f.Transforms[b] = f.Transforms[b][:1]
	if _, ok := service.ProjectPosition(p, "underground", f); ok {
		t.Fatal("cyclic conversion")
	}
	for _, tile := range []string{"m61_01_01_00", "m60_01_01_10", "m60_99_99_00", "unknown"} {
		if _, ok := service.ProjectPosition(models.SavedLocation{MapID: tile}, "overland", f); ok {
			t.Fatal(tile)
		}
	}
}

type cachedLayer struct{ layer models.WikiMap }

func (s cachedLayer) Map(context.Context, string) (models.WikiMap, error) { return s.layer, nil }

func BenchmarkMapProgress(b *testing.B) {
	markers := make([]models.MapMarker, 3600)
	for i := range markers {
		markers[i].ID = strconv.Itoa(i)
		if i%3 == 0 {
			markers[i].EventFlag = uint32(i + 1)
		}
	}
	source := atlasSource{state: models.SaveSnapshot{Characters: []models.Character{{EventFlags: &models.EventFlags{Check: func(id uint32) (bool, bool) { return id%2 == 0, true }}}}}}
	svc := service.Map{Reader: cachedLayer{models.WikiMap{Layer: "overland", Markers: markers}}, Snapshot: source}
	request := map[string]any{"layer": "overland", "progressOnly": true}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := svc.Execute(request); err != nil {
			b.Fatal(err)
		}
	}
}

func TestMapProgressKeepsUnknownRegionsDistinctFromPending(t *testing.T) {
	source := atlasSource{state: models.SaveSnapshot{Characters: []models.Character{{Slot: 0}, {Slot: 1, UnlockedRegions: []uint32{}}}}}
	svc := service.Map{Reader: eventMap{}, Snapshot: source}
	raw, err := svc.Execute(map[string]any{"layer": "overland", "progressOnly": true})
	if err != nil {
		t.Fatal(err)
	}
	result := raw.(models.WikiMap)
	if _, known := result.Characters[0].Status["region"]; known {
		t.Fatal("missing region data treated as known")
	}
	if done, known := result.Characters[1].Status["region"]; !known || done {
		t.Fatal("expected locked region")
	}
}
