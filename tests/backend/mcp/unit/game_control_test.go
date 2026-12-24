package mcp_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	tools "github.com/art-83/elden-guide-desktop/src/core/ai/mcp/tools/game"
	"github.com/art-83/elden-guide-desktop/src/models"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

type gameControl struct{ status string }

func (g *gameControl) Launch() error {
	if g.status != models.LaunchIdle {
		return errors.New("private launch path")
	}
	g.status = models.LaunchStarting
	return nil
}
func (g *gameControl) Stop(ctx context.Context) error {
	if g.status != models.LaunchRunning {
		return errors.New("private session path")
	}
	g.status = models.LaunchIdle
	return ctx.Err()
}
func (g *gameControl) State() models.GameLaunch { return models.GameLaunch{Status: g.status} }
func (g *gameControl) ChooseDirectory() error   { panic("unexpected picker") }

func TestGameControls(t *testing.T) {
	g := &gameControl{models.LaunchIdle}
	server := sdk.NewServer(&sdk.Implementation{Name: "test", Version: "1"}, nil)
	tools.RegisterOpenGame(server, g)
	tools.RegisterCloseGame(server, g)
	a, b := sdk.NewInMemoryTransports()
	ss, err := server.Connect(t.Context(), a, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ss.Close()
	client, err := sdk.NewClient(&sdk.Implementation{Name: "guide", Version: "1"}, nil).Connect(t.Context(), b, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	check := func(name string, fail bool, want string) {
		t.Helper()
		r, err := client.CallTool(t.Context(), &sdk.CallToolParams{Name: name, Arguments: map[string]any{}})
		if err != nil || r.IsError != fail || g.status != want {
			t.Fatal(name, r, err, g.status)
		}
		text := r.Content[0].(*sdk.TextContent).Text
		if strings.Contains(text, "private") || (!fail && !strings.Contains(text, want)) {
			t.Fatal(text)
		}
	}
	check("close_game", true, models.LaunchIdle)
	check("open_game", false, models.LaunchStarting)
	check("open_game", true, models.LaunchStarting)
	g.status = models.LaunchRunning
	check("close_game", false, models.LaunchIdle)
}
