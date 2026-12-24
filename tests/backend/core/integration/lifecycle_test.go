package integration_test

import (
	"sync"
	"testing"

	"github.com/art-83/elden-guide-desktop/src/core"
)

func TestSharedLifecycle(t *testing.T) {
	t.Chdir(t.TempDir())
	var group sync.WaitGroup
	apps := make([]*core.Lifecycle, 16)
	for i := range apps {
		group.Go(func() {
			app, err := core.Start()
			if err != nil {
				t.Error(err)
				return
			}
			apps[i] = app
		})
	}
	group.Wait()
	first := apps[0]
	if first != nil {
		t.Cleanup(first.Shutdown)
	}
	if first == nil || first.EnvManager() == nil || first.GamePath() == nil || first.FunctionInterface() == nil || first.SaveReader() == nil || first.SaveWatcher() == nil {
		t.Fatal("missing application dependencies")
	}
	for _, app := range apps {
		if app != first || app.EnvManager() != first.EnvManager() || app.GamePath() != first.GamePath() || app.FunctionInterface() != first.FunctionInterface() || app.SaveReader() != first.SaveReader() || app.SaveWatcher() != first.SaveWatcher() {
			t.Fatal("expected shared application dependencies")
		}
	}
}
