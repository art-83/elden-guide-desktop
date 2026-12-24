package backend_test

import (
	"context"
	"testing"

	"github.com/art-83/elden-guide-desktop/src/core/desktop"
)

func TestForwardSaveUpdates(t *testing.T) {
	updates := make(chan struct{}, 2)
	updates <- struct{}{}
	updates <- struct{}{}
	close(updates)
	count := 0
	desktop.ForwardSaveUpdates(context.Background(), updates, func() { count++ })
	if count != 2 {
		t.Fatalf("got %d events", count)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	pending := make(chan struct{}, 1)
	pending <- struct{}{}
	desktop.ForwardSaveUpdates(ctx, pending, func() { t.Fatal("emitted after cancellation") })
}
