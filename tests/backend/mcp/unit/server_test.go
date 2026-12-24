package mcp_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/art-83/elden-guide-desktop/src/core/ai/mcp"
	"github.com/art-83/elden-guide-desktop/src/models"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

type atlas struct{}

func (atlas) OverlandLocation(_ context.Context, name string) (string, error) {
	if name == "Mistwood Ruins" {
		return "762", nil
	}
	return "", errors.New("unavailable")
}

func (atlas) MapPoint(_ context.Context, id string) (models.MapPointState, error) {
	if id != "wiki:overland:762" {
		return models.MapPointState{}, errors.New("private database error")
	}
	x, y := 100.0, 300.0
	return models.MapPointState{Title: "Mistwood Ruins", PixelX: &x, PixelY: &y}, nil
}

func (atlas) MapFrame(context.Context, string) (*models.MapFrame, error) {
	return &models.MapFrame{Left: 7040, SpanX: 8192, Top: 16512, SpanZ: -8192, Width: 4096, Height: 4096}, nil
}

type game struct {
	active models.GameBeacons
	err    error
	calls  int
}

func (g *game) List(context.Context) (models.GameBeacons, error) { return g.active, g.err }

func (g *game) Add(_ context.Context, layer uint32, p models.MapPoint) (uint32, models.GameBeacons, error) {
	g.calls++
	if g.err != nil {
		return 0, models.GameBeacons{}, g.err
	}
	g.active.Used++
	g.active.Items = append(g.active.Items, models.GameBeacon{ID: 9, Slot: 1, Order: g.active.Used, Layer: uint8(layer), X: p.X, Y: p.Y})
	return 9, g.active, nil
}

func (g *game) Remove(_ context.Context, id uint32) (models.GameBeacons, error) {
	g.calls++
	if g.err != nil || id != 9 {
		return models.GameBeacons{}, errors.New("no active beacon has this ID")
	}
	return models.GameBeacons{Limit: 5}, nil
}

func connect(t *testing.T, g *game) func(name string, args any) (string, bool) {
	t.Helper()
	a, b := sdk.NewInMemoryTransports()
	done := make(chan error, 1)
	go func() { done <- mcp.Run(context.Background(), atlas{}, g, a) }()
	client := sdk.NewClient(&sdk.Implementation{Name: "test", Version: "1"}, nil)
	session, err := client.Connect(t.Context(), b, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := session.Close(); err != nil {
			t.Error(err)
		}
		if err := <-done; err != nil {
			t.Error(err)
		}
	})
	list, err := session.ListTools(t.Context(), nil)
	if err != nil || len(list.Tools) != 4 {
		t.Fatal(list, err)
	}
	for i, name := range []string{"is_game_active", "list_beacons", "remove_beacon", "write_beacon"} {
		if list.Tools[i].Name != name {
			t.Fatal(list.Tools[i].Name)
		}
	}
	return func(name string, args any) (string, bool) {
		t.Helper()
		result, err := session.CallTool(t.Context(), &sdk.CallToolParams{Name: name, Arguments: args})
		if err != nil {
			t.Fatal(err)
		}
		data, err := json.Marshal(result)
		if err != nil || strings.Contains(string(data), "private database error") {
			t.Fatal(string(data), err)
		}
		return string(data), !result.IsError
	}
}

func TestDependencies(t *testing.T) {
	a, _ := sdk.NewInMemoryTransports()
	if mcp.Run(t.Context(), nil, &game{}, a) == nil || mcp.Run(t.Context(), atlas{}, nil, a) == nil || mcp.Run(t.Context(), atlas{}, &game{}, nil) == nil {
		t.Fatal("missing dependency accepted")
	}
}

func TestBeaconTools(t *testing.T) {
	g := &game{active: models.GameBeacons{Used: 1, Limit: 5, Items: []models.GameBeacon{{ID: 6, Slot: 3, Order: 1, X: 200, Y: 600}}}}
	call := connect(t, g)
	text, ok := call("list_beacons", map[string]any{})
	for _, part := range []string{`"id":6`, `"slot":3`, `"order":1`, `"pixel_x":100`, `"pixel_y":300`, `"limit":5`} {
		if !ok || !strings.Contains(text, part) {
			t.Fatal(text)
		}
	}
	for _, args := range []map[string]any{{"location": "Mistwood Ruins"}, {"marker_id": 762}, {"pixel_x": 100, "pixel_y": 300}} {
		text, ok = call("write_beacon", args)
		if last := g.active.Items[len(g.active.Items)-1]; !ok || !strings.Contains(text, `"id":9`) || last.X != 200 || last.Y != 600 {
			t.Fatal(text, last)
		}
	}
	calls := g.calls
	for _, args := range []map[string]any{{}, {"location": "Uchigatana"}, {"location": "Mistwood Ruins", "marker_id": 762}, {"location": "Mistwood Ruins", "pixel_x": 1, "pixel_y": 2}, {"marker_id": 999}, {"marker_id": -1}, {"pixel_x": 1}, {"marker_id": 762, "pixel_x": 1, "pixel_y": 1}, {"pixel_x": 5000, "pixel_y": 1}} {
		if text, ok := call("write_beacon", args); ok || g.calls != calls {
			t.Fatal("invalid destination accepted", text)
		}
	}
	if text, ok := call("remove_beacon", map[string]any{"id": 9, "map_closed": false}); ok || g.calls != calls || !strings.Contains(text, "close the in-game map") {
		t.Fatal(text)
	}
	if text, ok := call("remove_beacon", map[string]any{"id": 9, "map_closed": true}); !ok || !strings.Contains(text, `"removed_id":9`) {
		t.Fatal(text)
	}
}

func TestToolsReportGameErrors(t *testing.T) {
	call := connect(t, &game{err: errors.New("Elden Ring is not open through the launcher")})
	for name, args := range map[string]any{"list_beacons": map[string]any{}, "write_beacon": map[string]any{"marker_id": 762}, "remove_beacon": map[string]any{"id": 1, "map_closed": true}} {
		if text, ok := call(name, args); ok {
			t.Fatal(name, text)
		}
	}
}

func (g *game) Activity(context.Context) models.GameActivity {
	return models.GameActivity{Running: true, ModLoaded: true, WorldStatus: "active"}
}
func TestGameActivityTool(t *testing.T) {
	call := connect(t, &game{})
	text, ok := call("is_game_active", map[string]any{})
	if !ok || !strings.Contains(text, `"worldStatus":"active"`) {
		t.Fatal(text, ok)
	}
}
