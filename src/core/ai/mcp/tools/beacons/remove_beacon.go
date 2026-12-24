package beacons

import (
	"context"
	"errors"

	"github.com/art-83/elden-guide-desktop/src/contracts"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type RemoveRequest struct {
	ID        uint32 `json:"id" jsonschema:"Internal ID returned by list_beacons"`
	MapClosed bool   `json:"map_closed" jsonschema:"True only after the user confirms that the in-game map is closed"`
}

type RemoveResult struct {
	RemovedID uint32     `json:"removed_id"`
	List      BeaconList `json:"active"`
}

func RegisterRemoveBeacon(server *mcp.Server, maps contracts.BeaconMap, game contracts.GameBeacons) {
	yes, no := true, false
	mcp.AddTool(server, &mcp.Tool{
		Name:        "remove_beacon",
		Description: "Remove one beacon from the running game by internal ID. Call list_beacons first and translate the number the user sees on the map. The in-game map must be closed, because removing a beacon selected there can crash the game.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &yes, OpenWorldHint: &no},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in RemoveRequest) (*mcp.CallToolResult, RemoveResult, error) {
		if !in.MapClosed {
			return nil, RemoveResult{}, errors.New("ask the user to close the in-game map first")
		}
		active, err := game.Remove(ctx, in.ID)
		if err != nil {
			return nil, RemoveResult{}, err
		}
		return nil, RemoveResult{RemovedID: in.ID, List: describe(ctx, maps, active)}, nil
	})
}
