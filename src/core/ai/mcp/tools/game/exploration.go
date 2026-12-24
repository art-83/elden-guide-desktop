package game

import (
	"context"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func RegisterSilence(server *mcp.Server, silence func()) {
	mcp.AddTool(server, &mcp.Tool{Name: "silence_exploration", Description: "Turn off exploration hints only when the player asks to disable them."}, func(_ context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		silence()
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "Exploration hints disabled."}}}, nil, nil
	})
}
