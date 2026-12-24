package backend_test

import (
	"io/fs"
	"os"
	"testing"
	"testing/fstest"

	"github.com/art-83/elden-guide-desktop/src/core/desktop"
)

func TestFrontendAssets(t *testing.T) {
	files := fstest.MapFS{
		"views/dist/index.html":     {},
		"views/dist/assets/app.js":  {},
		"views/dist/assets/app.css": {},
		"main.go":                   {},
	}
	assets, err := desktop.FrontendAssets(files)
	if err != nil {
		t.Fatal(err)
	}
	if err := fstest.TestFS(assets, "index.html", "assets/app.js", "assets/app.css"); err != nil {
		t.Fatal(err)
	}
	if _, err := fs.Stat(assets, "main.go"); !os.IsNotExist(err) {
		t.Fatal("source files must not be served")
	}
}
