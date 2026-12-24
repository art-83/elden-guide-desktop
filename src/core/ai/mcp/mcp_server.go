package mcp

import (
	"context"
	"errors"

	"github.com/art-83/elden-guide-desktop/src/contracts"
	"github.com/art-83/elden-guide-desktop/src/core/ai/mcp/tools/beacons"
	"github.com/art-83/elden-guide-desktop/src/core/ai/mcp/tools/characters"
	gametools "github.com/art-83/elden-guide-desktop/src/core/ai/mcp/tools/game"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

func Run(ctx context.Context, maps contracts.BeaconMap, game contracts.GameBeacons, transport sdk.Transport) error {
	if maps == nil || game == nil {
		return errors.New("MCP requires a map and a game")
	}
	if transport == nil {
		return errors.New("MCP requires a transport")
	}
	return Server(maps, game, nil, nil).Run(ctx, transport)
}
func Server(maps contracts.BeaconMap, game contracts.GameBeacons, saves contracts.SnapshotProvider, world contracts.WorldReader) *sdk.Server {
	server := sdk.NewServer(&sdk.Implementation{Name: "elden-guide", Version: "0.1.0"}, nil)
	beacons.RegisterListBeacons(server, maps, game)
	beacons.RegisterWriteBeacon(server, maps, game)
	beacons.RegisterRemoveBeacon(server, maps, game)
	if source, ok := game.(contracts.GameFrameSource); ok {
		gametools.RegisterScreenshot(server, source)
	}
	if reader, ok := game.(contracts.GameActivityReader); ok {
		gametools.Register(server, reader)
	}
	if saves != nil {
		characters.Register(server, saves, world)
	}
	return server
}
