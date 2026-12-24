package backend_test

import (
	"fmt"
	"testing"

	"github.com/art-83/elden-guide-desktop/src/core"
	"github.com/art-83/elden-guide-desktop/src/core/savewatcher"
	"github.com/art-83/elden-guide-desktop/src/models"
)

func TestLifecycleBindings(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	t.Setenv("ELDEN_GUIDE_ROOT", dir)
	for _, key := range []string{"HOME", "XDG_CACHE_HOME", "XDG_CONFIG_HOME", "XDG_DATA_HOME", "APPDATA", "LOCALAPPDATA", "ProgramFiles", "ProgramFiles(x86)", "PATH"} {
		t.Setenv(key, dir)
	}
	app, err := core.Start()
	if err != nil {
		t.Fatal(err)
	}
	defer app.Shutdown()
	gateway := app.FunctionInterface()
	for _, name := range []string{"wiki.online", "wiki.translate"} {
		if _, err := gateway.Execute(name, nil); err == nil || err.Error() != fmt.Sprintf("unknown function %q", name) {
			t.Fatalf("unexpected online binding %s: %v", name, err)
		}
	}
	for _, name := range []string{"wiki.catalog", "wiki.search", "wiki.ask", "wiki.section", "wiki.article", "wiki.requirements"} {
		if _, err := gateway.Execute(name, nil); err == nil || err.Error() != "expected one request object" {
			t.Fatalf("%s missing or invalid validation: %v", name, err)
		}
	}
	if _, err := gateway.Execute("wiki.search", []any{map[string]any{"query": "Reduvia", "language": "pt"}}); err == nil {
		t.Fatal("missing database accepted")
	}
	if _, err := gateway.Execute("character.check_self_state", nil); err == nil || err.Error() != "no saved character available" {
		t.Fatalf("character service missing or invalid initial state: %v", err)
	}
	state, err := gateway.Execute("game.state", nil)
	if launch, ok := state.(models.GameLaunch); err != nil || !ok || launch.Status != models.LaunchUnavailable {
		t.Fatalf("launcher missing or available without files: %v %v", state, err)
	}
	if _, err := gateway.Execute("game.launch", nil); err == nil {
		t.Fatal("launch accepted without files")
	}
	found, err := gateway.Execute("setup.state", nil)
	if setup, ok := found.(models.SetupState); err != nil || !ok || setup.Launcher {
		t.Fatalf("unexpected setup state: %v %v", found, err)
	}
	check, err := gateway.Execute("setup.check_assistant", []any{"codex"})
	if result, ok := check.(models.AssistantCheck); err != nil || !ok || result.Status != models.AssistantMissing {
		t.Fatalf("unexpected assistant check: %v %v", check, err)
	}
	got, err := gateway.Execute("save.snapshot", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := got.(savewatcher.Snapshot); !ok {
		t.Fatalf("unexpected response type %T", got)
	}
	if _, err := gateway.Execute("save.snapshot", []any{"unexpected"}); err == nil {
		t.Fatal("invalid arguments accepted")
	}
	app.Shutdown()
	select {
	case <-app.SaveWatcher().Done():
	default:
		t.Fatal("watcher did not stop")
	}
}
