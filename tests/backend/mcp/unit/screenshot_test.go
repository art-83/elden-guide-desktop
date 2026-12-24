package mcp_test

import (
	"bytes"
	"context"
	"errors"
	"image/jpeg"
	"testing"

	"github.com/art-83/elden-guide-desktop/src/core/ai/mcp"
	"github.com/art-83/elden-guide-desktop/src/models"
	service "github.com/art-83/elden-guide-desktop/src/services/game"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

type camera struct {
	game
	frame models.GameFrame
	err   error
}

func (c *camera) CaptureGame(context.Context) (models.GameFrame, error) { return c.frame, c.err }

func TestScreenshotTool(t *testing.T) {
	source := &camera{}
	server := mcp.Server(atlas{}, source, nil, nil)
	a, b := sdk.NewInMemoryTransports()
	ss, err := server.Connect(t.Context(), a, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ss.Close()
	cs, err := sdk.NewClient(&sdk.Implementation{Name: "test", Version: "1"}, nil).Connect(t.Context(), b, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()
	call := func(wantError bool) sdk.Content {
		t.Helper()
		r, err := cs.CallTool(t.Context(), &sdk.CallToolParams{Name: "game_screenshot", Arguments: map[string]any{}})
		if err != nil || r.IsError != wantError || len(r.Content) != 1 {
			t.Fatal(r, err)
		}
		return r.Content[0]
	}
	source.err = errors.New("inactive")
	call(true)
	source.err = nil
	source.frame = models.GameFrame{Width: 2, Height: 1, Pixels: []byte{1}}
	call(true)
	source.frame = models.GameFrame{Width: 3200, Height: 32, Pixels: make([]byte, 3200*32*4)}
	call(true)
	for i := 2; i < len(source.frame.Pixels); i += 4 {
		source.frame.Pixels[i] = 245
	}
	result, ok := call(false).(*sdk.ImageContent)
	if !ok || result.MIMEType != "image/jpeg" {
		t.Fatal("expected JPEG image content")
	}
	img, err := jpeg.Decode(bytes.NewReader(result.Data))
	if err != nil || img.Bounds().Dx() != 1600 || img.Bounds().Dy() != 16 {
		t.Fatal("wrong image dimensions", err)
	}
	red, _, blue, _ := img.At(0, 0).RGBA()
	if red <= blue {
		t.Fatal("wrong channel order")
	}
}

type blockedCamera struct{ started, release chan struct{} }

func (c blockedCamera) CaptureGame(context.Context) (models.GameFrame, error) {
	close(c.started)
	<-c.release
	return models.GameFrame{}, errors.New("stopped")
}
func TestScreenshotNeverQueues(t *testing.T) {
	c := blockedCamera{make(chan struct{}), make(chan struct{})}
	capture := &service.Screenshot{Source: c}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	defer close(c.release)
	done := make(chan error, 1)
	go func() { _, err := capture.Capture(ctx); done <- err }()
	<-c.started
	if _, err := capture.Capture(t.Context()); err == nil {
		t.Fatal("accepted concurrent request")
	}
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
