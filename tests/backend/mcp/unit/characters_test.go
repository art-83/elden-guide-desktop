package mcp_test

import (
	"context"
	"encoding/json"
	"github.com/art-83/elden-guide-desktop/src/core/ai/mcp"
	charactertools "github.com/art-83/elden-guide-desktop/src/core/ai/mcp/tools/characters"
	gametools "github.com/art-83/elden-guide-desktop/src/core/ai/mcp/tools/game"
	"github.com/art-83/elden-guide-desktop/src/models"
	"github.com/art-83/elden-guide-desktop/src/services/bosses"
	"github.com/art-83/elden-guide-desktop/src/services/inventory"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"strings"
	"testing"
)

type snapshot struct{ state models.SaveSnapshot }

func (s *snapshot) Snapshot() models.SaveSnapshot { return s.state }

type world struct{ atlas }

func (world) WorldPoints(_ context.Context, name, layer string, origin models.MapPosition) ([]models.WorldPoint, error) {
	return []models.WorldPoint{{ID: "item", Title: "Stone", Layer: layer, PixelX: origin.PixelX + 3, PixelY: origin.PixelY - 4, Flag: 1}, {ID: "unknown", Layer: layer}}, nil
}
func (world) Bosses(context.Context) ([]models.Boss, error) {
	return []models.Boss{{Title: "Margit", MapID: "m10_00_00_00", Flag: 1}, {Title: "Messmer", MapID: "m21_01_00_00", Flag: 2}}, nil
}

func TestCharacterTools(t *testing.T) {
	saves := &snapshot{}
	server := mcp.Server(atlas{}, &game{}, saves, world{})
	charactertools.RegisterBosses(server, bosses.Progress{Reader: world{}, Snapshots: saves})
	charactertools.RegisterInventory(server, inventory.Items{Snapshots: saves})
	disabled := false
	gametools.RegisterSilence(server, func() { disabled = true })
	a, b := sdk.NewInMemoryTransports()
	ss, err := server.Connect(t.Context(), a, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ss.Close()
	cs, err := sdk.NewClient(&sdk.Implementation{Name: "test", Version: "1"}, nil).Connect(t.Context(), b, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()
	call := func(name, args string, fail bool, want ...string) {
		t.Helper()
		r, err := cs.CallTool(t.Context(), &sdk.CallToolParams{Name: name, Arguments: json.RawMessage(args)})
		if err != nil || r.IsError != fail {
			t.Fatalf("%v %v", r, err)
		}
		text := r.Content[0].(*sdk.TextContent).Text
		for _, w := range want {
			if !strings.Contains(text, w) {
				t.Fatalf("missing %s in %s", w, text)
			}
		}
		if strings.Contains(text, "private") {
			t.Fatal("leaked save internals")
		}
	}
	call("character_state", "{}", true)
	call("world_points", `{"nearby":false,"name":"Stone"}`, false, "Stone")
	call("silence_exploration", "{}", false, "disabled")
	if !disabled {
		t.Fatal("did not stop hints")
	}
	c := models.Character{Slot: 2, Level: 42, Name: "Hero", Location: models.SavedLocation{MapID: "m60_40_40_00"}, Warnings: []string{"private"}, EventFlags: &models.EventFlags{Check: func(flag uint32) (bool, bool) { return true, flag == 1 }}}
	c.WorldTime = "23:35:01"
	c.World = models.WorldProgress{VisibleMaps: []string{"Limgrave, West"}, UnlockedAreas: []string{"Limgrave / The First Step"}}
	c.Equipment.RightHand[0].Name = "Sword"
	c.Items = []models.InventoryItem{
		{ItemID: 1, Name: "Smithing Stone [1]", Category: "bolstering_materials", Quantity: 7, Place: models.InInventory},
		{ItemID: 2, Quantity: 1, Place: models.InStorage},
	}
	saves.state.Characters = []models.Character{c, {Slot: 1}}
	call("list_characters", "{}", false, "Hero", "42")
	call("character_state", "{}", true, "select")
	call("world_state", "{}", true, "select")
	call("world_state", `{"slot":2}`, false, "Limgrave, West", "The First Step", `"visibleMapCount":1`, "23:35:01", `"estimatedPeriod":"night"`, `"unlockedRegionCount":1`)
	call("world_points", `{"nearby":true}`, true, "select")
	call("boss_progress", "{}", true, "select")
	call("boss_progress", `{"slot":2,"status":"other"}`, true, "status")
	call("boss_progress", `{"slot":2}`, false, `"defeatedCount":1`, `"pendingCount":0`, `"unknownCount":1`)
	call("boss_progress", `{"slot":2,"status":"defeated"}`, false, `"bosses":[{"title":"Margit","dlc":false}]`)
	call("boss_progress", `{"slot":2,"status":"pending"}`, false, `"bosses":[]`)
	call("boss_progress", `{"slot":2,"status":"unknown"}`, false, `"bosses":[{"title":"Messmer","dlc":true}]`)
	call("inventory_items", "{}", true, "select")
	call("inventory_items", `{"slot":2}`, false, `"categories":{"bolstering_materials":1,"unknown":1}`)
	call("inventory_items", `{"slot":2,"name":"smithing stones"}`, false, `"quantity":7`, `"place":"inventory"`)
	call("inventory_items", `{"slot":2,"category":"talismans"}`, false, `"items":[]`)
	call("character_state", `{"slot":2,"equipment":true}`, false, "Sword", "m60_40", "42")
	call("world_points", `{"nearby":true,"slot":2}`, false, "savedPosition", `"distancePixels":5`, `"direction":"NE"`, `"completed":true`, `"completed":null`)
	saves.state.Unavailable = true
	call("world_state", `{"slot":2}`, false, `"stale":true`)
	call("character_state", `{"slot":2}`, false, `"stale":true`)
	call("boss_progress", `{"slot":2}`, false, `"stale":true`)
	call("world_points", `{"nearby":true,"slot":2}`, true)
}
