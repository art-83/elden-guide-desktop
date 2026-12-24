package backend_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/art-83/elden-guide-desktop/src/core/savewatcher"
	"github.com/art-83/elden-guide-desktop/src/models"
)

type scriptedReader struct {
	calls  atomic.Int32
	fail   atomic.Bool
	onRead func()
}

func (r *scriptedReader) Characters(string) ([]models.Character, error) {
	count := r.calls.Add(1)
	if r.onRead != nil {
		r.onRead()
	}
	if r.fail.Load() {
		return nil, errors.New("unavailable")
	}
	return []models.Character{{Level: uint32(count), Warnings: []string{"warning"}}}, nil
}

func TestWatcherPolling(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "save")
	write := func(data string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("first")
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		reader := &scriptedReader{}
		w := savewatcher.New(ctx, reader, time.Second)
		tick := func() { time.Sleep(time.Second); synctest.Wait() }
		synctest.Wait()
		tick()
		w.WatchIfIdle(path)
		tick()
		write("second")
		tick()
		if reader.calls.Load() != 0 {
			t.Fatal("read an unstable save")
		}
		tick()
		state := w.Snapshot()
		if reader.calls.Load() != 1 || len(state.Characters) != 1 {
			t.Fatal("stable save was not read")
		}
		state.Characters[0].Warnings[0] = "modified"
		if w.Snapshot().Characters[0].Warnings[0] != "warning" {
			t.Fatal("snapshot exposed shared warnings")
		}
		tick()
		if reader.calls.Load() != 1 {
			t.Fatal("unchanged file was read twice")
		}
		write("new")
		reader.fail.Store(true)
		tick()
		tick()
		failed := w.Snapshot()
		if !failed.Unavailable || !failed.UpdatedAt.Equal(state.UpdatedAt) {
			t.Fatal("failed read lost previous snapshot")
		}
		reader.fail.Store(false)
		tick()
		if w.Snapshot().Unavailable || reader.calls.Load() != 3 {
			t.Fatal("unchanged failed version was not retried")
		}
		if len(w.Updates()) != 1 {
			t.Fatal("notifications were not coalesced")
		}
		w.Watch("")
		if !w.Snapshot().UpdatedAt.IsZero() {
			t.Fatal("switching files retained old state")
		}
	})
}

func TestWatcherDiscardsStaleResults(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "save")
	if err := os.WriteFile(path, []byte("first"), 0600); err != nil {
		t.Fatal(err)
	}
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		reader := &scriptedReader{}
		w := savewatcher.New(ctx, reader, time.Second)
		reader.onRead = func() { w.Watch("") }
		w.Watch(path)
		synctest.Wait()
		time.Sleep(2500 * time.Millisecond)
		synctest.Wait()
		if reader.calls.Load() != 1 || len(w.Updates()) != 0 || !w.Snapshot().UpdatedAt.IsZero() {
			t.Fatal("stale read published after switching paths")
		}
	})
}

func TestInvalidPollInterval(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("expected invalid interval to panic")
		}
	}()
	savewatcher.New(t.Context(), &scriptedReader{}, 0)
}
