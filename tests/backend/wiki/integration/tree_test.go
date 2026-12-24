package wiki_test

import (
	"archive/zip"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/art-83/elden-guide-desktop/src/core/wiki"
	"github.com/art-83/elden-guide-desktop/src/core/wiki/bundle"
	"github.com/art-83/elden-guide-desktop/src/models"
)

const png = "\x89PNG\r\n\x1a\n0000"

func folderOf(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, content := range files {
		writeFile(t, root, name, content)
	}
	return root
}

func installed(t *testing.T, source string) (string, *wiki.Store) {
	t.Helper()
	root := t.TempDir()
	store := newStore(t, root)
	if _, err := bundle.NewInstaller(root, store).Install(t.Context(), source); err != nil {
		t.Fatal(err)
	}
	return root, store
}

func catalog(t *testing.T, store *wiki.Store, language string) models.WikiCatalog {
	t.Helper()
	c, err := store.Catalog(t.Context(), language)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func document(t *testing.T, store *wiki.Store, language, title string) models.WikiArticle {
	t.Helper()
	c := catalog(t, store, language)
	for _, p := range c.Pages {
		if p.Title == title {
			a, err := store.Document(t.Context(), models.WikiSection{Build: c.Build, Language: language, PageID: p.ID, Section: p.Section})
			if err != nil {
				t.Fatal(err)
			}
			return a
		}
	}
	t.Fatalf("missing page %q in %+v", title, c.Pages)
	return models.WikiArticle{}
}

func outlineOf(c models.WikiCatalog) []string {
	var lines []string
	for _, item := range c.Categories {
		lines = append(lines, item.Parent+" > "+item.Path+" = "+item.Title)
	}
	for _, p := range c.Pages {
		lines = append(lines, p.Category+" : "+p.Title)
	}
	slices.Sort(lines)
	return lines
}

func TestAnyFolderBecomesTheTree(t *testing.T) {
	files := map[string]string{
		"welcome.md":                 "Plain introduction.",
		"2 - Weapons/Swords/moon.md": "---\ntags: x\n---\n# Moonveil\n\nA katana.\n\n## Where to find\n\nSee [the cave](../../Lugares/Gael%20Tunnel.html#boss-fight), [home](/welcome) and [site](https://example.org).\n\n![Moon](../../img/moon.PNG)\n\n| Stat | Value |\n| --- | --- |\n| Int | 23 |\n",
		"Lugares/Gael Tunnel.html":   "<!doctype html><html><head><title>Ignored</title><style>p{}</style></head><body><nav>Menu</nav><main><h1>Gael Tunnel</h1><p onclick='x()'>Dark.</p><script>x()</script><h2 id='boss-fight'>Boss</h2><p>Magma <a href='javascript:x()'>Wyrm</a></p></main></body></html>",
		"Lugares/notes.txt":          "First <line>\nsecond\n\nThird",
		"Lugares/index.txt":          "Places",
		"img/moon.PNG":               png,
		"img/unused.png":             png + "1",
		"日本/page.md":                 "# Kanji",
		".git/hidden.md":             "# Hidden",
		"empty/readme.pdf":           "x",
	}
	source := folderOf(t, files)
	root, store := installed(t, source)
	want := []string{
		". : Welcome", ". > 02-weapons = Weapons", ". > lugares = Places",
		"02-weapons > 02-weapons/swords = Swords", "02-weapons/swords : Moonveil",
		"lugares : Gael Tunnel", "lugares : Notes",
	}
	for _, language := range []string{"en", "pt"} {
		got := outlineOf(catalog(t, store, language))
		got = slices.DeleteFunc(got, func(line string) bool { return strings.Contains(line, "folder-") })
		if !slices.Equal(got, want) {
			t.Fatalf("%s\n%s", language, strings.Join(got, "\n"))
		}
	}
	if document(t, store, "pt", "Kanji").Title == "" {
		t.Fatal("folder without latin letters lost")
	}

	moon := document(t, store, "en", "Moonveil")
	cave := document(t, store, "en", "Gael Tunnel")
	if len(moon.Sections) != 2 || moon.Sections[1].Title != "Where to find" || strings.Contains(moon.HTML, "tags") {
		t.Fatalf("%+v", moon)
	}
	for _, part := range []string{`href="` + "#" + cave.Sections[1].Section + `"`, "<table>", "<a>site</a>", `alt="Moon"`} {
		if !strings.Contains(moon.HTML, part) {
			t.Error("missing", part, moon.HTML)
		}
	}
	if regexp.MustCompile(`script|onclick|Menu|Ignored|p\{\}`).MatchString(cave.HTML) || !strings.Contains(cave.HTML, "<a>Wyrm</a>") {
		t.Error("unsafe or navigation content", cave.HTML)
	}
	if notes := document(t, store, "en", "Notes"); !strings.Contains(notes.HTML, "First &lt;line&gt;<br/>second</p><p>Third") {
		t.Error(notes.HTML)
	}

	var index struct {
		Revision int
		Images   map[string]struct{ Src, Alt string }
		Sections map[string][]string
	}
	raw, err := store.ImageIndex(t.Context(), moon.PageID)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &index); err != nil || index.Revision != moon.Revision {
		t.Fatal(raw, err)
	}
	images := index.Sections[moon.Sections[1].Section]
	if len(images) != 1 || index.Images[images[0]].Alt != "Moon" || !strings.Contains(moon.HTML, `data-image="`+images[0]+`"`) ||
		storedImages(t, root)[images[0]] != png || len(storedImages(t, root)) != 1 {
		t.Fatal(string(raw), len(storedImages(t, root)))
	}
	if copied, _ := filepath.Glob(filepath.Join(root, "static", "wiki", "assets", "*")); len(copied) != 0 {
		t.Fatal("images left outside the database", copied)
	}

	result, err := store.Search(t.Context(), models.WikiQuery{Query: "katana", Language: "pt", Mode: "lexical", Category: "02-weapons", Expand: true})
	if err != nil || len(result.Hits) == 0 || result.Hits[0].Title != "Moonveil" {
		t.Fatal(result, err)
	}
	if strings.Contains(result.Hits[0].Source, source) {
		t.Fatal("local path exposed", result.Hits[0].Source)
	}
}

func TestBilingualFolderSharesPages(t *testing.T) {
	_, store := installed(t, folderOf(t, map[string]string{
		"en/items/index.txt": "Items", "pt-BR/items/index.txt": "Itens",
		"en/items/rune.html": "<h1>Rune</h1><h2>Use</h2><a href='only.md#more'>x</a>", "pt-BR/items/rune.md": "# Runa",
		"en/items/only.md": "# Only English\n\n## More",
	}))
	en, pt := catalog(t, store, "en"), catalog(t, store, "pt")
	if len(en.Pages) != 2 || len(pt.Pages) != 2 || en.Categories[0].Title != "Items" || pt.Categories[0].Title != "Itens" {
		t.Fatal(en, pt)
	}
	if a, b := document(t, store, "en", "Rune"), document(t, store, "pt", "Runa"); a.PageID != b.PageID || !strings.Contains(a.HTML, `-s2">x</a>`) {
		t.Fatal(a, b)
	}
	document(t, store, "pt", "Only English")
}

func TestPublishedPagesKeepTheirIDs(t *testing.T) {
	_, store := installed(t, folderOf(t, map[string]string{
		"a/20804.html": `<section id="p20804-s1"><h1>Abductor Virgin</h1><p><a href="#p20900-s1">x</a></p></section>`,
		"b/20900.html": `<section id="p20900-s1"><h1>Two</h1></section>`,
		"b/7.html":     `<h1>Seven</h1>`,
	}))
	first := document(t, store, "pt", "Abductor Virgin")
	if first.PageID != 20804 || !strings.Contains(first.HTML, `href="#p20900-s1"`) {
		t.Fatal(first)
	}
	if document(t, store, "pt", "Seven").PageID == 7 {
		t.Fatal("trusted a number that is not a page ID")
	}
}

func TestZippedFolderMatchesTheFolder(t *testing.T) {
	files := map[string]string{"Items/a.md": "# A", "Items/b.md": "# B"}
	source := folderOf(t, files)
	_, direct := installed(t, source)
	file := filepath.Join(t.TempDir(), "wiki.zip")
	out, err := os.Create(file)
	if err != nil {
		t.Fatal(err)
	}
	w := zip.NewWriter(out)
	for name, content := range files {
		entry, err := w.Create("My wiki/" + name)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = entry.Write([]byte(content))
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	out.Close()
	_, zipped := installed(t, file)
	if a, b := catalog(t, direct, "en"), catalog(t, zipped, "en"); !slices.Equal(outlineOf(a), outlineOf(b)) {
		t.Fatal(a, b)
	}
}

func TestFoldersNeverDiscardAnEarlierEdition(t *testing.T) {
	target := seedEdition(t, "")
	original := readFile(t, target, "data/sqlite/wiki.sqlite")
	store := newStore(t, target)
	first := currentEdition(t, target, store)
	installer := bundle.NewInstaller(target, store)
	for _, text := range []string{"# One", "# Two", "# Three"} {
		if _, err := installer.Install(t.Context(), folderOf(t, map[string]string{"x/page.md": text})); err != nil {
			t.Fatal(err)
		}
	}
	if document(t, store, "en", "Three").Title != "Three" {
		t.Fatal("latest folder not active")
	}
	if readFile(t, target, bundle.Previous+"/"+first+"/data/sqlite/wiki.sqlite") != original {
		t.Fatal("original edition lost")
	}
	if kept, _ := filepath.Glob(filepath.Join(target, bundle.Previous, "*")); len(kept) != 3 {
		t.Fatal(kept)
	}
	noStaging(t, target)
}

func TestFolderDoesNotFollowLinksOutside(t *testing.T) {
	outside := folderOf(t, map[string]string{"secret.md": "# Secret", "photo.png": png})
	source := folderOf(t, map[string]string{"page.md": "# Page\n\n![x](photo.png) ![y](../photo.png)"})
	for _, name := range []string{"secret.md", "photo.png"} {
		if err := os.Symlink(filepath.Join(outside, name), filepath.Join(source, name)); err != nil {
			t.Skip("symbolic links unavailable:", err)
		}
	}
	root, store := installed(t, source)
	if c := catalog(t, store, "en"); len(c.Pages) != 1 {
		t.Fatal(c.Pages)
	}
	if copied := storedImages(t, root); len(copied) != 0 {
		t.Fatal(copied)
	}
}

type countingVectors struct{ calls int }

func (c *countingVectors) Nearest(context.Context, models.WikiQuery, string) ([]models.VectorHit, error) {
	c.calls++
	return nil, nil
}

func TestFolderSearchSkipsTheEncoder(t *testing.T) {
	root, _ := installed(t, folderOf(t, map[string]string{"page.md": "# Moonveil"}))
	vectors := &countingVectors{}
	store := wiki.New(filepath.Join(root, "data", "sqlite", "wiki.sqlite"), vectors)
	defer store.Close()
	result, err := store.Search(t.Context(), models.WikiQuery{Query: "moonveil", Language: "en"})
	if err != nil || len(result.Hits) != 1 || result.Warning == "" || vectors.calls != 0 {
		t.Fatal(result, err, vectors.calls)
	}
}

func storedImages(t *testing.T, root string) map[string]string {
	t.Helper()
	db, err := wiki.OpenReadOnly(filepath.Join(root, "data", "sqlite", "wiki.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	rows, err := db.Query("SELECT name,data FROM wiki_image_data")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	images := map[string]string{}
	for rows.Next() {
		var name, data string
		if err := rows.Scan(&name, &data); err != nil {
			t.Fatal(err)
		}
		images[name] = data
	}
	return images
}
