package wiki_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/art-83/elden-guide-desktop/src/core/wiki/bundle"
	"github.com/art-83/elden-guide-desktop/src/models"
)

func TestDatabaseInstallsDirectly(t *testing.T) {
	source := filepath.Join(seedEdition(t, ""), "data", "sqlite", "wiki.sqlite")
	want, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	// The content identifies a database, not its extension.
	file := filepath.Join(t.TempDir(), "backup.db")
	if err := os.WriteFile(file, want, 0o600); err != nil {
		t.Fatal(err)
	}
	root, store := installed(t, file)
	if build(t, store) == "" || readFile(t, root, "data/sqlite/wiki.sqlite") != string(want) {
		t.Fatal("database changed")
	}

	installer := bundle.NewInstaller(root, store)
	if err := os.WriteFile(file+"-wal", []byte("pending"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := installer.Install(t.Context(), file); err == nil || !strings.Contains(err.Error(), "pending changes") {
		t.Fatal(err)
	}
	unsafe := filepath.Join(seedEdition(t, "UPDATE section_html SET html='<script>x</script>'"), "data", "sqlite", "wiki.sqlite")
	other := filepath.Join(seedEdition(t, "PRAGMA user_version=2"), "data", "sqlite", "wiki.sqlite")
	for _, file := range []string{unsafe, other} {
		if _, err := installer.Install(t.Context(), file); err == nil {
			t.Fatal("accepted", file)
		}
	}
	if readFile(t, root, "data/sqlite/wiki.sqlite") != string(want) {
		t.Fatal("rejected database replaced the wiki")
	}
}

func TestEditionsCanBeSwitched(t *testing.T) {
	root := seedEdition(t, "")
	store := newStore(t, root)
	installer := bundle.NewInstaller(root, store)
	editions := func() []models.WikiEdition {
		t.Helper()
		list, err := installer.Editions(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		return list
	}
	original := editions()
	if len(original) != 1 || !original[0].Current || original[0].Title != "Root" || original[0].Pages != 2 || !original[0].Vectors || original[0].Size == 0 {
		t.Fatalf("%+v", original)
	}
	database := readFile(t, root, "data/sqlite/wiki.sqlite")
	source := folderOf(t, map[string]string{"my-notes/x/page.md": "# Page\n\n![x](../a.png)", "my-notes/a.png": png})
	if _, err := installer.Install(t.Context(), filepath.Join(source, "my-notes")); err != nil {
		t.Fatal(err)
	}
	list := editions()
	if len(list) != 2 || list[0].Title != "My notes" || !list[0].Current || list[1].ID != original[0].ID || list[1].Current {
		t.Fatalf("%+v", list)
	}
	notes := list[0].ID
	for range 2 {
		if err := installer.Activate(t.Context(), original[0].ID); err != nil {
			t.Fatal(err)
		}
		if readFile(t, root, "data/sqlite/wiki.sqlite") != database || editions()[0].ID != original[0].ID {
			t.Fatal("original edition not restored")
		}
		if err := installer.Activate(t.Context(), notes); err != nil {
			t.Fatal(err)
		}
		document(t, store, "en", "Page")
		if list := editions(); len(list) != 2 || list[0].ID != notes {
			t.Fatalf("%+v", list)
		}
		if entries, _ := os.ReadDir(filepath.Join(root, filepath.FromSlash(bundle.Previous))); len(entries) != 1 {
			t.Fatal("empty folder left behind", entries)
		}
	}
	for _, id := range []string{"", "..", "../../..", notes, strings.Repeat("0", 16)} {
		if err := installer.Activate(t.Context(), id); err == nil {
			t.Error("activated", id)
		}
	}
	document(t, store, "en", "Page")
}

func TestEditionsWithoutAnyWiki(t *testing.T) {
	root := t.TempDir()
	if list, err := bundle.NewInstaller(root, newStore(t, root)).Editions(t.Context()); err != nil || list == nil || len(list) != 0 {
		t.Fatal(list, err)
	}
}

func TestDatabasesOfOneBuildAreSeparateAndRemovable(t *testing.T) {
	same := "UPDATE wiki_metadata SET build_id='" + strings.Repeat("a", 64) + "';"
	root := seedEdition(t, same)
	store := newStore(t, root)
	installer := bundle.NewInstaller(root, store)
	first := build(t, store)
	larger := seedEdition(t, same+"CREATE TABLE extra(data); INSERT INTO extra VALUES(zeroblob(50000))")
	if _, err := installer.Install(t.Context(), filepath.Join(larger, "data", "sqlite", "wiki.sqlite")); err != nil {
		t.Fatal(err)
	}
	list, err := installer.Editions(t.Context())
	if err != nil || len(list) != 2 || list[0].ID == list[1].ID || build(t, store) != first {
		t.Fatalf("%+v %v", list, err)
	}
	for _, id := range []string{"", "..", "../../..", strings.Repeat("0", 16)} {
		if err := installer.Remove(t.Context(), id); err == nil {
			t.Error("removed", id)
		}
	}
	current := readFile(t, root, "data/sqlite/wiki.sqlite")
	if err := installer.Remove(t.Context(), list[1].ID); err != nil {
		t.Fatal(err)
	}
	if left, err := installer.Editions(t.Context()); err != nil || len(left) != 1 || left[0].ID != list[0].ID {
		t.Fatalf("%+v %v", left, err)
	}
	if entries, _ := os.ReadDir(filepath.Join(root, filepath.FromSlash(bundle.Previous))); len(entries) != 0 {
		t.Fatal(entries)
	}
	if readFile(t, root, "data/sqlite/wiki.sqlite") != current {
		t.Fatal("removal changed the current wiki")
	}

	writeFile(t, root, "data/sqlite/wiki.sqlite-journal", "pending")
	if err := installer.Remove(t.Context(), list[0].ID); err == nil || readFile(t, root, "data/sqlite/wiki.sqlite") != current {
		t.Fatal("removed a database in use by another program", err)
	}
	if err := os.Remove(filepath.Join(root, "data", "sqlite", "wiki.sqlite-journal")); err != nil {
		t.Fatal(err)
	}
	if err := installer.Remove(t.Context(), list[0].ID); err != nil {
		t.Fatal(err)
	}
	if left, err := installer.Editions(t.Context()); err != nil || len(left) != 0 {
		t.Fatalf("%+v %v", left, err)
	}
	if _, err := store.Catalog(t.Context(), "en"); err == nil {
		t.Fatal("removed wiki still answers")
	}
	if readFile(t, root, "static/wiki/html/1.json") != "snapshot" {
		t.Fatal("removal deleted source files")
	}
	if _, err := installer.Install(t.Context(), filepath.Join(larger, "data", "sqlite", "wiki.sqlite")); err != nil || build(t, store) != first {
		t.Fatal("wiki not usable after a new import", err)
	}
}
