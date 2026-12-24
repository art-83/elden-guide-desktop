package wiki_test

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"encoding/hex"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/art-83/elden-guide-desktop/src/core/desktop"
	"github.com/art-83/elden-guide-desktop/src/core/wiki/images"
)

func packed(t *testing.T, text string) string {
	t.Helper()
	var out bytes.Buffer
	w := gzip.NewWriter(&out)
	_, _ = w.Write([]byte(text))
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return "x'" + hex.EncodeToString(out.Bytes()) + "'"
}

func TestDatabaseAloneServesImages(t *testing.T) {
	source := seedEdition(t, `
CREATE TABLE wiki_images(name TEXT PRIMARY KEY,url TEXT);
CREATE TABLE wiki_image_data(name TEXT PRIMARY KEY,data BLOB);
INSERT INTO wiki_image_data VALUES('`+mapImage+`',x'89504e470d0a1a0a'),('`+articleImage+`',x'3c68746d6c3e');
CREATE TABLE wiki_image_indexes(page_id INTEGER PRIMARY KEY,data BLOB);
INSERT INTO wiki_image_indexes VALUES(1,`+packed(t, `{"revision":1}`)+`);
CREATE TABLE wiki_snapshots(page_id INTEGER PRIMARY KEY,data BLOB);
INSERT INTO wiki_snapshots VALUES(1,`+packed(t, `{}`)+`);`)
	root, store := installed(t, filepath.Join(source, "data", "sqlite", "wiki.sqlite"))
	handler := desktop.WikiAssets(root, images.NewLibrary(t.Context(), root, store, false))
	for name, want := range map[string]string{
		mapImage: "\x89PNG\r\n\x1a\n", "1.json": `{"revision":1}`,
		articleImage: "", "2.json": "", strings.Repeat("f", 64) + ".png": "",
	} {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest("GET", "/wiki-assets/"+name, nil))
		if want == "" && response.Code != 404 || want != "" && response.Body.String() != want {
			t.Error(name, response.Code, response.Body.String())
		}
	}

	// A package does not repeat what the database carries.
	archive, err := zip.OpenReader(pack(t, source, true))
	if err != nil {
		t.Fatal(err)
	}
	defer archive.Close()
	if len(archive.File) != 2 {
		for _, file := range archive.File {
			t.Error(file.Name)
		}
	}
}
