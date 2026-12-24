package game

import (
	"context"
	"errors"

	"github.com/art-83/elden-guide-desktop/src/contracts"
	"github.com/art-83/elden-guide-desktop/src/models"
	service "github.com/art-83/elden-guide-desktop/src/services/game"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func RegisterCloseGame(server *mcp.Server, launcher contracts.GameLauncher) {
	destructive := true
	mcp.AddTool(server, &mcp.Tool{
		Name:        "close_game",
		Description: "Close the current launcher-managed game only at the player's explicit request. Requires an active character. Forces process termination if normal close fails. Unsaved progress can be lost.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, models.GameLaunch, error) {
		if err := ctx.Err(); err != nil {
			return nil, models.GameLaunch{}, err
		}
		result, err := (service.Stop{Launcher: launcher, Context: ctx}).Execute()
		if err != nil {
			return nil, models.GameLaunch{}, errors.New("could not close Elden Ring. Check the launcher and game status")
		}
		return nil, result.(models.GameLaunch), nil
	})
}
