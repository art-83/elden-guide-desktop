package integration_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/art-83/elden-guide-desktop/src/core/savewatcher"
	"github.com/art-83/elden-guide-desktop/src/models"
)

type watchReader struct {
	calls    atomic.Int32
	copyPath atomic.Value
}

func (r *watchReader) Characters(path string) ([]models.Character, error) {
	r.calls.Add(1)
	r.copyPath.Store(path)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if string(data) == "partial" {
		return nil, errors.New("incomplete save")
	}
	return []models.Character{{Name: string(data)}}, nil
}

func TestWatchSave(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	reader := &watchReader{}
	const interval = 10 * time.Millisecond
	w := savewatcher.New(ctx, reader, interval)
	path := filepath.Join(t.TempDir(), "ER0000.sl2")
	write := func(name string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(name), 0600); err != nil {
			t.Fatal(err)
		}
	}
	expect := func(name string, unavailable bool) {
		t.Helper()
		select {
		case <-w.Updates():
		case <-time.After(3 * time.Second):
			t.Fatal("timed out waiting for an update")
		}
		state := w.Snapshot()
		if state.Unavailable != unavailable || len(state.Characters) != 1 || state.Characters[0].Name != name || state.UpdatedAt.IsZero() {
			t.Fatalf("unexpected snapshot: %+v", state)
		}
		if tmp := reader.copyPath.Load().(string); tmp == path {
			t.Fatal("reader received the original file")
		} else if _, err := os.Stat(tmp); !os.IsNotExist(err) {
			t.Fatal("temporary save still exists")
		}
	}
	write("first")
	w.Watch(path)
	w.WatchIfIdle("another-file")
	expect("first", false)
	w.Snapshot().Characters[0].Name = "changed"
	time.Sleep(4 * interval)
	if reader.calls.Load() != 1 {
		t.Fatal("unchanged save was parsed again")
	}
	write("partial")
	expect("first", true)
	write("second")
	expect("second", false)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	expect("second", true)
	write("restored")
	expect("restored", false)
	cancel()
	select {
	case <-w.Done():
	case <-time.After(time.Second):
		t.Fatal("watcher did not stop")
	}
}

func TestWatchFollowsTheLastWrittenSave(t *testing.T) {
	dir := t.TempDir()
	regular, session := filepath.Join(dir, "ER0000.sl2"), filepath.Join(dir, "BeaconTest.sl2")
	clock := time.Now().Add(-time.Hour)
	write := func(path, name string) {
		t.Helper()
		clock = clock.Add(time.Minute)
		if err := errors.Join(os.WriteFile(path, []byte(name), 0600), os.Chtimes(path, clock, clock)); err != nil {
			t.Fatal(err)
		}
	}
	write(session, "older session")
	write(regular, "regular")
	w := savewatcher.New(t.Context(), &watchReader{}, 10*time.Millisecond)
	w.WatchIfIdle(regular, session)
	expect := func(name string, unavailable bool) {
		t.Helper()
		for end := time.Now().Add(3 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
			s := w.Snapshot()
			if len(s.Characters) == 1 && s.Characters[0].Name == name && s.Unavailable == unavailable {
				return
			}
		}
		t.Fatalf("expected %q: %+v", name, w.Snapshot())
	}
	expect("regular", false)
	write(session, "session")
	expect("session", false)
	write(session, "partial")
	expect("session", true)
	write(regular, "regular again")
	expect("regular again", false)
	if err := os.Remove(regular); err != nil {
		t.Fatal(err)
	}
	write(session, "only session")
	expect("only session", false)
}
