package bundle

import (
	"sync"

	"github.com/art-83/elden-guide-desktop/src/models"
)

// Installation stages, in order. Folders build their pages instead of copying a file.
const (
	stageCopying    = "copying"
	stageBuilding   = "building"
	stageChecking   = "checking"
	stageInstalling = "installing"
)

// tracker reports how far an installation is. A nil tracker ignores updates.
type tracker struct {
	mu    sync.Mutex
	state models.WikiProgress
}

// start begins a stage. A zero total means that its length is unknown.
func (t *tracker) start(stage string, total int64) {
	if t == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.state = models.WikiProgress{Stage: stage, Total: total}
}

func (t *tracker) add(n int64) {
	if t == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.state.Done = min(t.state.Done+n, t.state.Total)
}

// reading counts the bytes that pass through read.
func (t *tracker) reading(read func([]byte) (int, error)) func([]byte) (int, error) {
	return func(p []byte) (int, error) {
		n, err := read(p)
		t.add(int64(n))
		return n, err
	}
}

// Progress describes the running installation. An empty stage means there is none.
func (i *Installer) Progress() models.WikiProgress {
	i.progress.mu.Lock()
	defer i.progress.mu.Unlock()
	return i.progress.state
}

// share returns a function that advances one third of the stage in equal steps.
func (t *tracker) share(steps int64) func() {
	if t == nil {
		return func() {}
	}
	t.mu.Lock()
	part := t.state.Total / 3
	t.mu.Unlock()
	var step int64
	return func() {
		step++
		t.add(part*step/steps - part*(step-1)/steps)
	}
}
