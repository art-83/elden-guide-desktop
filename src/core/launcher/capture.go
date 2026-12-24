package launcher

import (
	"context"
	"errors"
	"path/filepath"
	"strings"

	"github.com/art-83/elden-guide-desktop/src/models"
)

var errCapture = errors.New("game window capture unavailable; keep Elden Ring visible in windowed or borderless mode")

func gameTitle(title string) bool {
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(title)), "elden ring")
}

func (b Beacons) CaptureGame(ctx context.Context) (models.GameFrame, error) {
	var empty models.GameFrame
	if err := ctx.Err(); err != nil {
		return empty, err
	}
	session := activeSession(b.cache, b.game)
	if session == "" || !b.game.Running() {
		return empty, ErrGameClosed
	}
	if _, err := b.List(ctx); err != nil {
		return empty, errors.New("capture requires an active character in the launcher session")
	}
	if err := ctx.Err(); err != nil {
		return empty, err
	}
	libraryPath := filepath.Join(session, library)
	frame, err := captureWindow(libraryPath)
	if err != nil || !b.game.Loaded(libraryPath) {
		return empty, errCapture
	}
	return frame, nil
}
