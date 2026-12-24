package desktop

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Only geometry is accepted from the webview. Coordinates are in logical pixels.
type DragSample struct {
	At       int64   `json:"at"`
	Kind     string  `json:"kind"`
	X        int32   `json:"x"`
	Y        int32   `json:"y"`
	ClientDX float64 `json:"clientDX"`
	ClientDY float64 `json:"clientDY"`
	ScreenDX float64 `json:"screenDX"`
	ScreenDY float64 `json:"screenDY"`
}

type DragTrace struct {
	mu      sync.Mutex
	saveMu  sync.Mutex
	margins [512]DragSample
	count   int
	last    int64
}

func (d *DragTrace) Margin(x, y int32) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.margins[d.count%len(d.margins)] = DragSample{At: time.Now().UnixMilli(), Kind: "gtk", X: x, Y: y}
	d.count++
}

// Save replaces the previous gesture only after the pointer has been released.
func (d *DragTrace) Save(samples []DragSample) error {
	if len(samples) < 2 || len(samples) > 2048 || samples[0].Kind != "begin" {
		return errors.New("invalid drag trace")
	}
	for _, s := range samples {
		switch s.Kind {
		case "begin", "move", "send", "ack", "end", "cancel":
		default:
			return errors.New("invalid drag event")
		}
	}
	root, err := os.UserCacheDir()
	if err != nil {
		return err
	}
	d.saveMu.Lock()
	defer d.saveMu.Unlock()
	start := samples[0].At
	if start < d.last {
		return nil
	}
	var gtk []DragSample
	d.mu.Lock()
	for i := max(0, d.count-len(d.margins)); i < d.count; i++ {
		s := d.margins[i%len(d.margins)]
		if s.At >= start {
			gtk = append(gtk, s)
		}
	}
	d.mu.Unlock()
	data, err := json.MarshalIndent(struct {
		Webview []DragSample `json:"webview"`
		GTK     []DragSample `json:"gtk"`
	}{samples, gtk}, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Join(root, "elden-guide")
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".drag-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err = os.Rename(f.Name(), filepath.Join(dir, "melina-drag.json")); err == nil {
		d.last = start
	}
	return err
}
