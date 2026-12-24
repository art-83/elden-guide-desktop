package wiki_test

import (
	"database/sql"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/art-83/elden-guide-desktop/src/core/desktop"
	"github.com/art-83/elden-guide-desktop/src/core/wiki/bundle"
	"github.com/art-83/elden-guide-desktop/src/core/wiki/edition"
	"github.com/art-83/elden-guide-desktop/src/core/wiki/images"
	"github.com/art-83/elden-guide-desktop/src/models"
)

// documented builds the example that the README gives to authors, followed by changes.
func documented(t *testing.T, changes string) string {
	t.Helper()
	readme, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, example, ok := strings.Cut(string(readme), "<!-- contract-example -->\n```sql\n")
	example, _, closed := strings.Cut(example, "\n```\n")
	if !ok || !closed {
		t.Fatal("README has no contract example")
	}
	file := filepath.Join(t.TempDir(), "documented.sqlite")
	db, err := sql.Open("sqlite", file)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	for _, script := range []string{edition.Schema, example, "PRAGMA foreign_keys=OFF;" + changes} {
		if _, err := db.Exec(script); err != nil {
			t.Fatal(err)
		}
	}
	return file
}

func TestReadmeExampleFollowsTheContract(t *testing.T) {
	file := documented(t, "")
	info, problems, err := bundle.Check(t.Context(), file)
	if err != nil || len(problems) != 0 || info.Pages != 2 {
		t.Fatal(info, problems, err)
	}
	root, store := installed(t, file)
	sword := document(t, store, "pt", "Véu da Lua")
	if len(sword.Sections) != 2 || !strings.Contains(sword.HTML, `href="#p2-s1"`) {
		t.Fatalf("%+v", sword)
	}
	name := regexp.MustCompile(`data-image="([^"]+)"`).FindStringSubmatch(sword.HTML)
	if name == nil {
		t.Fatal(sword.HTML)
	}
	response := httptest.NewRecorder()
	handler := desktop.WikiAssets(root, images.NewLibrary(t.Context(), root, store, false))
	handler.ServeHTTP(response, httptest.NewRequest("GET", "/wiki-assets/"+name[1], nil))
	if response.Code != 200 || response.Header().Get("Content-Type") != "image/png" {
		t.Fatal(response.Code, response.Header())
	}
	for query, section := range map[string]string{"tunnels": "p2-s1", "moonveil katana": "p1-s1"} {
		found, err := store.Search(t.Context(), models.WikiQuery{Query: query, Language: "en", Mode: "lexical"})
		if err != nil || len(found.Hits) == 0 || found.Hits[0].Section != section {
			t.Fatalf("%s: %+v %v", query, found, err)
		}
	}
}

func TestCheckExplainsContractProblems(t *testing.T) {
	for change, want := range map[string]string{
		"UPDATE section_html SET html=replace(html,'#p2-s1','#p9-s1')":                                                    "link points to a missing section (2, for example p1-s2",
		"DELETE FROM wiki_image_data":                                                                                     "image is not stored",
		"UPDATE wiki_image_data SET data='text'":                                                                          "image is not PNG",
		"UPDATE wiki_image_data SET name='sword.png'":                                                                     "image name is not",
		"DELETE FROM page_categories WHERE page_id=2":                                                                     "no category",
		"DELETE FROM page_translations WHERE page_id=2 AND language='pt'":                                                 "lacks the en or pt",
		"DELETE FROM chunks WHERE section_id='p1-s2'":                                                                     "no search passage",
		"INSERT INTO chunks VALUES(99,1,'en','p1-s1',2,'late')":                                                           "rebuild chunks_fts",
		"UPDATE section_html SET html=replace(html,' id=\"p1-s2\"','')":                                                   "lacks its own id",
		"DELETE FROM section_html WHERE section_id='p1-s2'":                                                               "section has no HTML",
		"UPDATE categories SET path='Weapons' WHERE path='items'":                                                         "characters other than",
		"UPDATE categories SET parent_path='items' WHERE path='weapons/katanas'":                                          "parent does not match",
		"UPDATE page_translations SET path='elsewhere/2.html' WHERE page_id=2":                                            "outside its categories",
		"UPDATE sections SET section_id='p2-s01' WHERE page_id=2 AND language='en'":                                       "missing parent",
		"DELETE FROM categories WHERE path='.'":                                                                           "no root",
		"UPDATE wiki_metadata SET embedding_status='ready',vector_count=5,protocol='p',model_hash='m',tokenizer_hash='t'": "vector count",
	} {
		if _, problems, err := bundle.Check(t.Context(), documented(t, change)); err != nil || !strings.Contains(strings.Join(problems, "\n"), want) {
			t.Errorf("%s: %q %v", change, problems, err)
		}
	}
	for _, change := range []string{
		"PRAGMA user_version=2",
		"UPDATE wiki_metadata SET build_id='short'",
		"UPDATE section_html SET html='<a href=\"https://example.org\">x</a>'",
		"DELETE FROM sections WHERE page_id=2",
		"CREATE TRIGGER t AFTER INSERT ON pages BEGIN SELECT 1; END",
	} {
		if _, _, err := bundle.Check(t.Context(), documented(t, change)); err == nil {
			t.Error("accepted", change)
		}
	}
}

func TestFolderBuildsDatabaseThatFollowsTheContract(t *testing.T) {
	folder := folderOf(t, map[string]string{
		"Weapons/Katanas/Moonveil.md": "---\ntitle: Moonveil\naliases:\n  - MV\n  - \"Lunar Blade\"\n---\n# Overview\n\n![Moon](../../images/moon.png) [stone](../../Items/Stone#where-to-find)",
		"Items/Stone.html":            `<html><head><meta name="aliases" content="Pebble, Rock"></head><body><h1>Stone</h1><h2>Where to find</h2><p>Caves</p></body></html>`,
		"images/moon.png":             png,
	})
	out := filepath.Join(t.TempDir(), "new", "wiki.sqlite")
	if _, err := bundle.Build(t.Context(), folder, out); err != nil {
		t.Fatal(err)
	}
	if _, problems, err := bundle.Check(t.Context(), out); err != nil || len(problems) != 0 {
		t.Fatal(problems, err)
	}
	if _, err := bundle.Build(t.Context(), folder, out); err == nil {
		t.Fatal("replaced an existing file")
	}
	if left, _ := os.ReadDir(filepath.Dir(out)); len(left) != 1 {
		t.Fatal(left)
	}
	_, store := installed(t, out)
	if page := document(t, store, "en", "Moonveil"); !strings.Contains(page.HTML, `-s2"`) || !strings.Contains(page.HTML, "data-image") {
		t.Fatal(page.HTML)
	}
	for alias, title := range map[string]string{"mv": "Moonveil", "lunar blade": "Moonveil", "rock": "Stone"} {
		found, err := store.Search(t.Context(), models.WikiQuery{Query: alias, Language: "en", Mode: "lexical"})
		if err != nil || len(found.Hits) == 0 || found.Hits[0].Title != title {
			t.Errorf("%s: %+v %v", alias, found.Hits, err)
		}
	}
}
