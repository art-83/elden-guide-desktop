package beacons

import (
	"context"

	"github.com/art-83/elden-guide-desktop/src/contracts"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func RegisterListBeacons(server *mcp.Server, maps contracts.BeaconMap, game contracts.GameBeacons) {
	no := false
	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_beacons",
		Description: "Read the beacons active in the running game, in creation order. The internal ID is not the number shown on the map. Whether that number follows slot or order is not confirmed yet, so check with the user when they differ.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &no},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, BeaconList, error) {
		active, err := game.List(ctx)
		if err != nil {
			return nil, BeaconList{}, err
		}
		return nil, describe(ctx, maps, active), nil
	})
}
