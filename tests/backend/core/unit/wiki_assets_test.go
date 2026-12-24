package backend_test

import (
	"context"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/art-83/elden-guide-desktop/src/core/desktop"
)

type fakeImages struct {
	data    map[string]string
	fetch   func(string) error
	fetched []string
}

func (f *fakeImages) ImageIndex(_ context.Context, id int) ([]byte, error) {
	if id != 44 {
		return nil, os.ErrNotExist
	}
	return []byte("{}"), nil
}

func (f *fakeImages) ImageData(_ context.Context, name string) ([]byte, error) {
	if data, ok := f.data[name]; ok {
		return []byte(data), nil
	}
	return nil, os.ErrNotExist
}

func (f *fakeImages) Fetch(_ context.Context, name string) error {
	f.fetched = append(f.fetched, name)
	return f.fetch(name)
}

func TestWikiAssets(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "static", "wiki", "assets")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	image := strings.Repeat("a", 64) + ".png"
	bad := strings.Repeat("b", 64) + ".png"
	for name, content := range map[string]string{image: "\x89PNG\r\n\x1a\n", bad: "<html>", "42.json": "{}", "failures.json": "{}"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	stored, remote := strings.Repeat("c", 64)+".png", strings.Repeat("d", 64)+".png"
	library := &fakeImages{
		data: map[string]string{stored: "\x89PNG\r\n\x1a\n", strings.Repeat("e", 64) + ".png": "<html>"},
		fetch: func(name string) error {
			if name != remote && name != bad {
				return os.ErrNotExist
			}
			return os.WriteFile(filepath.Join(dir, name), []byte("\x89PNG\r\n\x1a\n"), 0600)
		},
	}
	handler := desktop.WikiAssets(root, library)
	for _, tc := range []struct {
		method, path string
		status       int
		media        string
	}{
		{"GET", "/wiki-assets/" + image, 200, "image/png"},
		{"HEAD", "/wiki-assets/42.json", 200, "application/json"},
		{"GET", "/wiki-assets/" + stored, 200, "image/png"},
		{"GET", "/wiki-assets/" + remote, 200, "image/png"},
		{"GET", "/wiki-assets/" + remote, 200, "image/png"},
		{"GET", "/wiki-assets/" + bad, 200, "image/png"},
		{"GET", "/wiki-assets/" + strings.Repeat("e", 64) + ".png", 404, ""},
		{"GET", "/wiki-assets/44.json", 200, "application/json"},
		{"POST", "/wiki-assets/42.json", 404, ""},
		{"GET", "/wiki-assets/../42.json", 404, ""},
		{"GET", "/wiki-assets/failures.json", 404, ""},
		{"GET", "/wiki-assets/43.json", 404, ""},
		{"GET", "/42.json", 404, ""},
	} {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(tc.method, tc.path, nil))
		if response.Code != tc.status || tc.media != "" && response.Header().Get("Content-Type") != tc.media {
			t.Errorf("%s %s: %d %s", tc.method, tc.path, response.Code, response.Header())
		}
	}
	if strings.Join(library.fetched, " ") != remote+" "+bad+" "+strings.Repeat("e", 64)+".png" {
		t.Error("unexpected downloads", library.fetched)
	}
}
