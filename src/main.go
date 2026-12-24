//go:build desktop || bindings || dev

package main

import (
	"context"
	"embed"
	"log"
	"os"

	"github.com/art-83/elden-guide-desktop/src/core"
	"github.com/art-83/elden-guide-desktop/src/core/ai/assistant"
	"github.com/art-83/elden-guide-desktop/src/core/desktop"
	"github.com/art-83/elden-guide-desktop/src/core/launcher"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

//go:embed views/dist
var assets embed.FS

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	if len(os.Args) == 2 && os.Args[1] == assistant.Flag {
		return desktop.RunAssistant(assets)
	}
	if len(os.Args) > 1 && os.Args[1] == launcher.SessionFlag {
		return launcher.RunSession(launcher.System(), os.Args[2:])
	}
	if len(os.Args) == 2 && os.Args[1] == "--mcp" {
		app, err := core.Start()
		if err != nil {
			return err
		}
		defer app.Shutdown()
		return app.MCP().Run(context.Background(), &sdk.StdioTransport{})
	}
	return desktop.Run(assets)
}
