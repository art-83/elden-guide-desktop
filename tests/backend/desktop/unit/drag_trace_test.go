package unit

import (
	"encoding/json"
	"github.com/art-83/elden-guide-desktop/src/core/desktop"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDragTrace(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", root)
	t.Setenv("LOCALAPPDATA", root)
	var d desktop.DragTrace
	start := time.Now().UnixMilli()
	samples := []desktop.DragSample{{At: start, Kind: "begin"}, {At: start, Kind: "end"}}
	if err := d.Save(samples); err != nil {
		t.Fatal(err)
	}
	for i := range 520 {
		d.Margin(int32(i), 12)
	}
	if err := d.Save(samples); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, "elden-guide", "melina-drag.json"))
	if err != nil {
		t.Fatal(err)
	}
	var report struct{ GTK, Webview []desktop.DragSample }
	if err = json.Unmarshal(data, &report); err != nil || len(report.Webview) != 2 || len(report.GTK) != 512 || report.GTK[0].X != 8 || report.GTK[511].X != 519 {
		t.Fatal("invalid trace", err)
	}
	samples[1].Kind = "other"
	if d.Save(samples) == nil || d.Save(nil) == nil || d.Save(make([]desktop.DragSample, 2049)) == nil {
		t.Fatal("accepted invalid trace")
	}
}
