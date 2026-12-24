package savewatcher

import (
	"context"
	"errors"
	"io"
	"os"
	"slices"
	"sync"
	"time"

	"github.com/art-83/elden-guide-desktop/src/contracts"
	"github.com/art-83/elden-guide-desktop/src/models"
)

type Snapshot = models.SaveSnapshot

type SaveWatcher struct {
	reader  contracts.SaveReader
	mu      sync.RWMutex
	paths   []string
	state   Snapshot
	updates chan struct{}
	done    chan struct{}
}

func New(ctx context.Context, reader contracts.SaveReader, interval time.Duration) *SaveWatcher {
	if interval <= 0 {
		panic("poll interval must be positive")
	}
	w := &SaveWatcher{reader: reader, updates: make(chan struct{}, 1), done: make(chan struct{})}
	go w.run(ctx, interval)
	return w
}

func (w *SaveWatcher) Watch(path string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	var paths []string
	if path != "" {
		paths = []string{path}
	}
	if !slices.Equal(paths, w.paths) {
		w.paths = paths
		w.state = Snapshot{}
	}
}

// WatchIfIdle follows whichever of the given saves was written last.
func (w *SaveWatcher) WatchIfIdle(paths ...string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if len(w.paths) == 0 {
		w.paths = slices.Clone(paths)
	}
}

func newest(paths []string) string {
	if len(paths) == 0 {
		return ""
	}
	selected := paths[0]
	var latest time.Time
	for _, path := range paths {
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() && info.ModTime().After(latest) {
			selected, latest = path, info.ModTime()
		}
	}
	return selected
}

func (w *SaveWatcher) Done() <-chan struct{} { return w.done }

func (w *SaveWatcher) Updates() <-chan struct{} {
	return w.updates
}

func (w *SaveWatcher) Snapshot() Snapshot {
	w.mu.RLock()
	defer w.mu.RUnlock()
	state := w.state
	state.Characters = slices.Clone(state.Characters)
	for i := range state.Characters {
		c := &state.Characters[i]
		c.UnlockedRegions = slices.Clone(c.UnlockedRegions)
		c.World.VisibleMaps = slices.Clone(c.World.VisibleMaps)
		c.World.HiddenMaps = slices.Clone(c.World.HiddenMaps)
		c.World.UnknownMaps = slices.Clone(c.World.UnknownMaps)
		c.World.UnlockedAreas = slices.Clone(c.World.UnlockedAreas)
		c.Warnings = slices.Clone(c.Warnings)
	}
	return state
}

func sameVersion(a, b os.FileInfo) bool {
	return a != nil && b != nil && os.SameFile(a, b) && a.Size() == b.Size() && a.ModTime().Equal(b.ModTime())
}

func (w *SaveWatcher) run(ctx context.Context, interval time.Duration) {
	defer close(w.done)
	defer close(w.updates)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	var previous, loaded os.FileInfo
	var lastPath string
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		w.mu.RLock()
		paths := w.paths
		ready := !w.state.UpdatedAt.IsZero() && !w.state.Unavailable
		w.mu.RUnlock()
		path := newest(paths)
		if path != lastPath {
			lastPath, previous, loaded = path, nil, nil
		}
		if path == "" {
			continue
		}
		info, err := os.Stat(path)
		if err != nil || !info.Mode().IsRegular() {
			previous = nil
			w.publish(path, nil, false)
			continue
		}
		if !sameVersion(previous, info) {
			previous = info
			continue
		}
		if ready && sameVersion(info, loaded) {
			continue
		}
		chars, err := w.readCopy(ctx, path, info)
		if ctx.Err() != nil {
			return
		}
		if err == nil {
			loaded = info
		}
		w.publish(path, chars, err == nil)
	}
}

func (w *SaveWatcher) publish(path string, chars []models.Character, valid bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !slices.Contains(w.paths, path) || (!valid && w.state.Unavailable) {
		return
	}
	if valid {
		w.state = Snapshot{Characters: chars, UpdatedAt: time.Now()}
	} else {
		w.state.Unavailable = true
	}
	select {
	case w.updates <- struct{}{}:
	default:
	}
}

func (w *SaveWatcher) readCopy(ctx context.Context, path string, version os.FileInfo) ([]models.Character, error) {
	source, err := os.Open(path)
	if err != nil {
		return nil, err
	}

	tmp, err := os.CreateTemp("", "elden-guide-*.sl2")
	if err != nil {
		source.Close()
		return nil, err
	}
	defer os.Remove(tmp.Name())
	n, copyErr := io.Copy(tmp, source)
	closeErr := errors.Join(source.Close(), tmp.Close())
	if err := errors.Join(copyErr, closeErr, ctx.Err()); err != nil {
		return nil, err
	}
	current, err := os.Stat(path)
	if err != nil || n != version.Size() || !sameVersion(current, version) {
		return nil, errors.New("save changed during copy")
	}
	characters, err := w.reader.Characters(tmp.Name())
	if err != nil {
		return nil, err
	}
	current, err = os.Stat(path)
	if err != nil || !sameVersion(current, version) {
		return nil, errors.New("save changed during parsing")
	}
	return characters, nil
}
