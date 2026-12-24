package characters

import (
	"context"
	"encoding/json"

	"github.com/art-83/elden-guide-desktop/src/contracts"
	"github.com/art-83/elden-guide-desktop/src/services/character"
	"github.com/art-83/elden-guide-desktop/src/services/wiki"
	worldservice "github.com/art-83/elden-guide-desktop/src/services/world"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func readTool(name, description string) *mcp.Tool {
	no := false
	return &mcp.Tool{Name: name, Description: description, Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &no}}
}

func result(value any, err error) (*mcp.CallToolResult, any, error) {
	if err != nil {
		return nil, nil, err
	}
	data, err := json.Marshal(value)
	if err != nil {
		return nil, nil, err
	}
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(data)}}}, nil, nil
}

func Register(server *mcp.Server, saves contracts.SnapshotProvider, world contracts.WorldReader) {
	mcp.AddTool(server, readTool("list_characters", "List saved character names, slots and levels. Ask which slot if ambiguous."), func(_ context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		state := saves.Snapshot()
		type summary struct {
			Slot  int    `json:"slot"`
			Name  string `json:"name"`
			Level uint32 `json:"level"`
		}
		list := []summary{}
		for _, c := range state.Characters {
			list = append(list, summary{c.Slot, c.Name, c.Level})
		}
		return result(map[string]any{"characters": list, "stale": state.Unavailable}, nil)
	})
	mcp.AddTool(server, readTool("character_state", "Last saved level, attributes, runes, NG cycle, equipped items and location. Specify equipment only if requested. Report stale data."), func(_ context.Context, _ *mcp.CallToolRequest, in struct {
		Slot      *int `json:"slot,omitempty"`
		Equipment bool `json:"equipment,omitempty"`
	}) (*mcp.CallToolResult, any, error) {
		state, err := (character.CheckSelfState{Snapshots: saves}).Check(in.Slot)
		if err != nil {
			return nil, nil, err
		}
		data := map[string]any{"profile": state.Profile, "attributes": state.Attributes, "location": state.Location, "updatedAt": state.UpdatedAt, "stale": state.Stale}
		if in.Equipment {
			data["equipment"] = state.Equipment
		}
		return result(data, nil)
	})
	mcp.AddTool(server, readTool("world_state", "Read saved map visibility, unlocked regions, in-game time, last position and NG cycle together. Specify slot if ambiguous. Unknown is not locked."), func(_ context.Context, _ *mcp.CallToolRequest, in struct {
		Slot *int `json:"slot,omitempty"`
	}) (*mcp.CallToolResult, any, error) {
		return result((worldservice.State{Snapshots: saves}).Get(in.Slot))
	})
	if world == nil {
		return
	}
	mcp.AddTool(server, readTool("world_points", "Find items, bosses and landmarks, or inspect surroundings. Nearby includes saved absolute map pixels, direction and straight-line pixel distance. Completed null means unknown. Marker IDs apply only to their own layer."), func(ctx context.Context, _ *mcp.CallToolRequest, in wiki.WorldQuery) (*mcp.CallToolResult, any, error) {
		return result((wiki.World{Context: ctx, Reader: world, Snapshot: saves}).Execute(in))
	})
}
