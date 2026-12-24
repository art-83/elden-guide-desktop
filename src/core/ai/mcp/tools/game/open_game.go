package game

import (
	"context"
	"errors"

	"github.com/art-83/elden-guide-desktop/src/contracts"
	"github.com/art-83/elden-guide-desktop/src/models"
	service "github.com/art-83/elden-guide-desktop/src/services/game"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func RegisterOpenGame(server *mcp.Server, launcher contracts.GameLauncher) {
	destructive := false
	mcp.AddTool(server, &mcp.Tool{
		Name:        "open_game",
		Description: "Start Elden Ring through the configured launcher only at the player's explicit request. Starting does not mean the game is ready.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, models.GameLaunch, error) {
		if err := ctx.Err(); err != nil {
			return nil, models.GameLaunch{}, err
		}
		result, err := (service.Launch{Launcher: launcher}).Execute()
		if err != nil {
			return nil, models.GameLaunch{}, errors.New("could not open Elden Ring. Check the launcher and game status")
		}
		return nil, result.(models.GameLaunch), nil
	})
}
