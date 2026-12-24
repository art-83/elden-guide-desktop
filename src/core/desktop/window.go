//go:build desktop || bindings || dev

package desktop

import (
	"context"
	"io/fs"
	"net/http"
	"os"

	"github.com/art-83/elden-guide-desktop/src/core"
	"github.com/art-83/elden-guide-desktop/src/core/ai/assistant"
	"github.com/art-83/elden-guide-desktop/src/core/wiki"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

func Run(files fs.FS) error {
	assets, err := FrontendAssets(files)
	if err != nil {
		return err
	}
	app, err := core.Start()
	if err != nil {
		return err
	}
	defer app.Shutdown()

	handler := http.NewServeMux()
	handler.Handle("/wiki-assets/", WikiAssets(wiki.Root(), app.WikiImages()))
	return wails.Run(&options.App{
		OnStartup: func(ctx context.Context) {
			app.GameLauncher().UsePicker(func() (string, error) {
				return runtime.OpenDirectoryDialog(ctx, runtime.OpenDialogOptions{Title: "ELDEN RING"})
			})
			app.WikiInstaller().UsePicker(func(folder bool) (string, error) {
				if folder {
					return runtime.OpenDirectoryDialog(ctx, runtime.OpenDialogOptions{Title: "Elden Guide Wiki"})
				}
				return runtime.OpenFileDialog(ctx, runtime.OpenDialogOptions{
					Title:   "Elden Guide Wiki",
					Filters: []runtime.FileFilter{{DisplayName: "Wiki (*.zip, *.sqlite, *.db)", Pattern: "*.zip;*.sqlite;*.db"}},
				})
			})
			go ForwardSaveUpdates(ctx, app.SaveWatcher().Updates(), func() {
				runtime.EventsEmit(ctx, "save.updated")
			})
		},
		Title:            "Elden Guide",
		Width:            1024,
		Height:           680,
		BackgroundColour: &options.RGBA{R: 12, G: 18, B: 19, A: 255},
		AssetServer:      &assetserver.Options{Assets: assets, Handler: handler},
		Bind:             []interface{}{app.FunctionInterface()},
	})
}

type Melina struct{ client *assistant.Client }

func (m *Melina) Overlay(x, y, width, height int32, pinned bool) bool {
	if updateOverlay == nil {
		return false
	}
	updateOverlay(overlayLayout{max(0, x), max(0, y), max(200, width), max(180, height), pinned})
	return true
}

func (m *Melina) Execute(name string, args []any) (any, error) { return m.client.Execute(name, args) }

func RunAssistant(files fs.FS) error {
	assets, err := FrontendAssets(files)
	if err != nil {
		return err
	}
	prepareOverlay()
	client := assistant.NewClient(os.Stdout)
	return wails.Run(&options.App{
		Title: "Melina", Width: 296, Height: 328, MinWidth: 200, MinHeight: 180, Frameless: true,
		AlwaysOnTop:      true,
		BackgroundColour: &options.RGBA{},
		Linux:            &linux.Options{WindowIsTranslucent: true},
		Windows:          &windows.Options{WebviewIsTransparent: true, WindowIsTranslucent: true, DisableFramelessWindowDecorations: true},
		AssetServer:      &assetserver.Options{Assets: assets},
		Bind:             []interface{}{&Melina{client: client}},
		OnDomReady: func(ctx context.Context) {
			go func() {
				client.Read(os.Stdin, func() { runtime.WindowUnminimise(ctx); runtime.WindowShow(ctx) })
				runtime.Quit(ctx)
			}()
		},
	})
}
