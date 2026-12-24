package game

import (
	"context"

	"github.com/art-83/elden-guide-desktop/src/contracts"
	"github.com/art-83/elden-guide-desktop/src/models"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func Register(server *mcp.Server, reader contracts.GameActivityReader) {
	no := false
	mcp.AddTool(server, &mcp.Tool{
		Name:        "is_game_active",
		Description: "Check whether Elden Ring is running, whether the launcher library is loaded and whether a character is active in the world. Unknown world status cannot be inferred from a save.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &no},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, models.GameActivity, error) {
		return nil, reader.Activity(ctx), nil
	})
}
