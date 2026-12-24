package wiki_test

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/art-83/elden-guide-desktop/src/core/wiki"
	"github.com/art-83/elden-guide-desktop/src/core/wiki/bundle"
	"github.com/art-83/elden-guide-desktop/src/models"
)

var (
	mapImage     = strings.Repeat("a", 64) + ".png"
	articleImage = strings.Repeat("b", 64) + ".png"
)

func writeFile(t *testing.T, root, name, content string) {
	t.Helper()
	file := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, root, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name)))
	if errors.Is(err, os.ErrNotExist) {
		return ""
	}
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func seedEdition(t *testing.T, changes string) string {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, "data", "sqlite")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	seedSearchIndex(t, dir)
	db, err := sql.Open("sqlite", filepath.Join(dir, "wiki.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`ALTER TABLE wiki_metadata ADD COLUMN embedding_status DEFAULT 'ready';
CREATE TABLE categories(path,parent_path,title_pt,title_en);
INSERT INTO categories VALUES('.',NULL,'Raiz','Root'),('items','.','Itens','Items');
CREATE TABLE page_categories(page_id,category_path);
INSERT INTO page_categories VALUES(1,'items'),(2,'items');
CREATE TABLE map_layers(layer,image);
INSERT INTO map_layers VALUES('overland','` + mapImage + `');` + changes); err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, "static/wiki/html/1.json", "snapshot")
	writeFile(t, root, "static/wiki/html/notes.txt", "private")
	writeFile(t, root, "static/wiki/assets/1.json", "index")
	writeFile(t, root, "static/wiki/assets/"+mapImage, "map")
	writeFile(t, root, "static/wiki/assets/"+articleImage, "article")
	return root
}

func pack(t *testing.T, root string, images bool) string {
	t.Helper()
	file := filepath.Join(t.TempDir(), "wiki.zip")
	if _, err := bundle.Export(t.Context(), root, file, images); err != nil {
		t.Fatal(err)
	}
	return file
}

func newStore(t *testing.T, root string) *wiki.Store {
	t.Helper()
	store := wiki.New(filepath.Join(root, "data", "sqlite", "wiki.sqlite"), nil)
	t.Cleanup(func() { _ = store.Close() })
	return store
}

func build(t *testing.T, store *wiki.Store) string {
	t.Helper()
	catalog, err := store.Catalog(t.Context(), "pt")
	if err != nil {
		t.Fatal(err)
	}
	return catalog.Build
}

func currentEdition(t *testing.T, root string, store *wiki.Store) string {
	t.Helper()
	list, err := bundle.NewInstaller(root, store).Editions(t.Context())
	if err != nil || len(list) == 0 || !list[0].Current {
		t.Fatal(list, err)
	}
	return list[0].ID
}

func noStaging(t *testing.T, root string) {
	t.Helper()
	if left, _ := filepath.Glob(filepath.Join(root, "data", "sqlite", ".wiki-install-*")); len(left) != 0 {
		t.Fatal("staging directory left behind", left)
	}
}

func TestPackageReplacesOpenWiki(t *testing.T) {
	source := seedEdition(t, "")
	target := seedEdition(t, "UPDATE page_translations SET title='Antiga' WHERE page_id=1")
	writeFile(t, target, "static/wiki/html/1.json", "older snapshot")
	old := readFile(t, target, "data/sqlite/wiki.sqlite")
	store := newStore(t, target)
	before := build(t, store)
	previous := bundle.Previous + "/" + currentEdition(t, target, store)
	want := build(t, newStore(t, source))
	file := pack(t, source, false)
	installer := bundle.NewInstaller(target, store)

	stop := make(chan struct{})
	var readers sync.WaitGroup
	for range 4 {
		readers.Go(func() {
			for {
				select {
				case <-stop:
					return
				default:
					if _, err := store.Catalog(t.Context(), "en"); err != nil {
						t.Error(err)
						return
					}
				}
			}
		})
	}
	info, err := installer.Install(t.Context(), file)
	close(stop)
	readers.Wait()
	if err != nil || info.Build != want || info.Pages != 2 || !info.Vectors {
		t.Fatal(info, err)
	}
	if got := build(t, store); got != want || got == before {
		t.Fatal("store kept the old edition", got)
	}
	article, err := store.Document(t.Context(), models.WikiSection{Build: want, PageID: 1, Section: "p1-s1", Language: "pt"})
	if err != nil || article.Title != "Lâmina" {
		t.Fatal(article, err)
	}
	if readFile(t, target, "static/wiki/html/1.json") != "snapshot" {
		t.Fatal("snapshot not installed")
	}
	if readFile(t, target, previous+"/data/sqlite/wiki.sqlite") != old ||
		readFile(t, target, previous+"/static/wiki/html/1.json") != "older snapshot" {
		t.Fatal("previous edition not retained")
	}
	noStaging(t, target)
	if _, err := installer.Install(t.Context(), file); err != nil {
		t.Fatal(err)
	}
	if readFile(t, target, previous+"/data/sqlite/wiki.sqlite") != old {
		t.Fatal("repeating an installation discarded the previous edition")
	}
}

func TestPackageInstallsIntoEmptyRoot(t *testing.T) {
	source := seedEdition(t, "")
	for _, all := range []bool{false, true} {
		root := t.TempDir()
		store := newStore(t, root)
		if _, err := store.Catalog(t.Context(), "pt"); err == nil {
			t.Fatal("opened a missing wiki")
		}
		if _, err := bundle.NewInstaller(root, store).Install(t.Context(), pack(t, source, all)); err != nil {
			t.Fatal(err)
		}
		build(t, store)
		if readFile(t, root, "static/wiki/assets/"+mapImage) != "map" {
			t.Fatal("map image missing")
		}
		if got := readFile(t, root, "static/wiki/assets/"+articleImage) != ""; got != all {
			t.Fatal("article image", got, all)
		}
		if got := readFile(t, root, "static/wiki/assets/1.json") != ""; got != all {
			t.Fatal("image index", got, all)
		}
		if readFile(t, root, "static/wiki/html/notes.txt") != "" {
			t.Fatal("unrelated file packed")
		}
		if _, err := os.Stat(filepath.Join(root, bundle.Previous)); !errors.Is(err, os.ErrNotExist) {
			t.Fatal("nothing was replaced", err)
		}
		noStaging(t, root)
	}
}

func digest(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
}

type entry struct{ name, content string }

// rewrite copies a package, replacing or dropping entries and appending others.
func rewrite(t *testing.T, file string, change func(name, content string) (string, bool), extra ...entry) string {
	t.Helper()
	in, err := zip.OpenReader(file)
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	out, err := os.Create(filepath.Join(t.TempDir(), "changed.zip"))
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	w := zip.NewWriter(out)
	write := func(name, content string) {
		item, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = io.WriteString(item, content); err != nil {
			t.Fatal(err)
		}
	}
	for _, item := range in.File {
		r, err := item.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(r)
		r.Close()
		if err != nil {
			t.Fatal(err)
		}
		if content, keep := change(item.Name, string(data)); keep {
			write(item.Name, content)
		}
	}
	for _, item := range extra {
		write(item.name, item.content)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Name()
}

func TestInvalidPackagesLeaveWikiUntouched(t *testing.T) {
	good := pack(t, seedEdition(t, ""), false)
	same := func(_, content string) (string, bool) { return content, true }
	describe := func(edit func(*models.WikiPackage)) func(string, string) (string, bool) {
		return func(name, content string) (string, bool) {
			if name != "wiki.json" {
				return content, true
			}
			var info models.WikiPackage
			if err := json.Unmarshal([]byte(content), &info); err != nil {
				t.Fatal(err)
			}
			edit(&info)
			data, _ := json.Marshal(info)
			return string(data), true
		}
	}
	text := filepath.Join(t.TempDir(), "text.zip")
	if err := os.WriteFile(text, []byte("not a zip"), 0o600); err != nil {
		t.Fatal(err)
	}
	cases := map[string]string{
		"not a zip":      text,
		"traversal":      rewrite(t, good, same, entry{"static/wiki/html/../../../evil.json", "x"}),
		"absolute":       rewrite(t, good, same, entry{"/tmp/evil.json", "x"}),
		"backslash":      rewrite(t, good, same, entry{`static\wiki\html\1.json`, "x"}),
		"program":        rewrite(t, good, same, entry{"src/core/ai/embeddings/server.py", "x"}),
		"duplicate":      rewrite(t, good, same, entry{"static/wiki/html/1.json", "x"}),
		"no description": rewrite(t, good, func(n, c string) (string, bool) { return c, n != "wiki.json" }),
		"empty folder":   t.TempDir(),
		"missing file":   filepath.Join(t.TempDir(), "missing.zip"),
		"no database":    rewrite(t, good, func(n, c string) (string, bool) { return c, !strings.HasSuffix(n, ".sqlite") }),
		"other database": rewrite(t, good, func(n, c string) (string, bool) {
			if strings.HasSuffix(n, ".sqlite") {
				c += "x"
			}
			return c, true
		}),
		"future format": rewrite(t, good, describe(func(i *models.WikiPackage) { i.Format = 2 })),
		"wrong pages":   rewrite(t, good, describe(func(i *models.WikiPackage) { i.Pages++ })),
	}
	target := seedEdition(t, "")
	old := readFile(t, target, "data/sqlite/wiki.sqlite")
	store := newStore(t, target)
	want := build(t, store)
	installer := bundle.NewInstaller(target, store)
	for name, file := range cases {
		if _, err := installer.Install(t.Context(), file); err == nil {
			t.Error(name, "accepted")
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := installer.Install(ctx, good); !errors.Is(err, context.Canceled) {
		t.Error("cancelled installation", err)
	}
	if readFile(t, target, "data/sqlite/wiki.sqlite") != old || build(t, store) != want {
		t.Fatal("wiki changed")
	}
	noStaging(t, target)
}

func TestExportRejectsUnsafeWiki(t *testing.T) {
	for name, change := range map[string]string{
		"script":   `UPDATE section_html SET html='<script>x</script>' WHERE page_id=2`,
		"handler":  `UPDATE section_html SET html='<img alt="" onerror="x">' WHERE page_id=2`,
		"link":     `UPDATE section_html SET html='<a href="javascript:x">x</a>' WHERE page_id=2`,
		"trigger":  `CREATE TRIGGER evil AFTER INSERT ON pages BEGIN DELETE FROM pages; END`,
		"no pages": `UPDATE page_translations SET language='en' WHERE language='pt'`,
	} {
		file := filepath.Join(t.TempDir(), "wiki.zip")
		if _, err := bundle.Export(t.Context(), seedEdition(t, change), file, false); err == nil {
			t.Error(name, "exported")
		}
		if _, err := os.Stat(file); !errors.Is(err, os.ErrNotExist) {
			t.Error(name, "left a file", err)
		}
	}
	root := seedEdition(t, "")
	file := pack(t, root, false)
	if _, err := bundle.Export(t.Context(), root, file, false); err == nil {
		t.Fatal("overwrote a package")
	}
}

func TestInstallerRejectsUnsafeHTML(t *testing.T) {
	root := seedEdition(t, "")
	good := pack(t, root, false)
	db, err := sql.Open("sqlite", filepath.Join(root, "data", "sqlite", "wiki.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE section_html SET html='<iframe src="x"></iframe>'`); err != nil {
		t.Fatal(err)
	}
	db.Close()
	unsafe := readFile(t, root, "data/sqlite/wiki.sqlite")
	file := rewrite(t, good, func(name, content string) (string, bool) {
		if name == "wiki.json" {
			var info models.WikiPackage
			_ = json.Unmarshal([]byte(content), &info)
			info.SHA256 = digest(unsafe)
			data, _ := json.Marshal(info)
			return string(data), true
		}
		if strings.HasSuffix(name, ".sqlite") {
			return unsafe, true
		}
		return content, true
	})
	target := t.TempDir()
	_, err = bundle.NewInstaller(target, newStore(t, target)).Install(t.Context(), file)
	if err == nil || !strings.Contains(err.Error(), "unsafe wiki section") {
		t.Fatal(err)
	}
}

func TestFailedReplacementRestoresOriginals(t *testing.T) {
	file := pack(t, seedEdition(t, ""), false)
	for name, block := range map[string]func(root string){
		"active writer": func(root string) { writeFile(t, root, "data/sqlite/wiki.sqlite-wal", "x") },
		// A file where a directory is needed makes a later move fail.
		"blocked move": func(root string) {
			if err := os.RemoveAll(filepath.Join(root, "static", "wiki", "assets")); err != nil {
				t.Fatal(err)
			}
			writeFile(t, root, "static/wiki/assets", "x")
		},
	} {
		target := seedEdition(t, "UPDATE page_translations SET title='Antiga' WHERE page_id=1")
		writeFile(t, target, "static/wiki/html/1.json", "older snapshot")
		old := readFile(t, target, "data/sqlite/wiki.sqlite")
		block(target)
		store := newStore(t, target)
		if _, err := bundle.NewInstaller(target, store).Install(t.Context(), file); err == nil {
			t.Fatal(name, "succeeded")
		}
		if readFile(t, target, "data/sqlite/wiki.sqlite") != old || readFile(t, target, "static/wiki/html/1.json") != "older snapshot" {
			t.Fatal(name, "originals lost")
		}
		noStaging(t, target)
	}
}

func TestChooseHandlesTheDialog(t *testing.T) {
	root := t.TempDir()
	installer := bundle.NewInstaller(root, newStore(t, root))
	if _, err := installer.Choose(t.Context(), false); err == nil {
		t.Fatal("chose without a dialog")
	}
	installer.UsePicker(func(bool) (string, error) { return "", nil })
	if info, err := installer.Choose(t.Context(), false); err != nil || info.Build != "" {
		t.Fatal(info, err)
	}
	file := pack(t, seedEdition(t, ""), false)
	installer.UsePicker(func(bool) (string, error) { return file, nil })
	if info, err := installer.Choose(t.Context(), false); err != nil || info.Build == "" {
		t.Fatal(info, err)
	}
}

func TestRootAcceptsAnEmptyCheckout(t *testing.T) {
	checkout := t.TempDir()
	bin := filepath.Join(checkout, "bin")
	if got := wiki.RootFrom(bin); got != bin {
		t.Fatal(got)
	}
	writeFile(t, checkout, "data/sqlite/.gitkeep", "")
	if got := wiki.RootFrom(bin); got != checkout {
		t.Fatal(got)
	}
	writeFile(t, bin, "data/sqlite/wiki.sqlite", "x")
	if got := wiki.RootFrom(bin); got != bin {
		t.Fatal(got)
	}
}
