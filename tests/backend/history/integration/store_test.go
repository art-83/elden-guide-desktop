package history_test

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/art-83/elden-guide-desktop/src/core/ai/history"
	"github.com/art-83/elden-guide-desktop/src/models"
	_ "modernc.org/sqlite"
)

func TestEachCallIsItsOwnConversation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data", "conversations.sqlite")
	db, err := history.Open(path)
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	check(err)
	check(db.Save("silent", "codex", "a", []models.VoiceMessage{{Role: "tool", Text: "hidden"}, {Role: "user", Text: "  "}}))
	check(db.Save("first", "codex", "a", []models.VoiceMessage{{Role: "assistant", Text: "Hi", At: "a1"}, {Role: "user", Text: " Where  is\nMargit? "}, {Role: "user", Text: "And Godrick?"}}))
	check(db.Save("second", "antigravity", "b", []models.VoiceMessage{{Role: "assistant", Text: "reply"}}))
	check(db.Close())
	db, err = history.Open(path)
	check(err)
	defer db.Close()
	list, err := db.List()
	check(err)
	if len(list) != 2 || list[0].ID != "second" || list[1].Title != "Where is Margit?" || list[1].Count != 3 {
		t.Fatal(list)
	}
	check(db.Rename("first", "Journey"))
	if db.Rename("missing", "x") == nil || db.Delete("missing") == nil {
		t.Fatal("changed a missing conversation")
	}
	lines, err := db.Read("first")
	check(err)
	if len(lines) != 3 || lines[0].CallID != lines[2].CallID || lines[0].Provider != "codex" || lines[0].At != "a1" || lines[0].Started != "a" || lines[1].At != "" {
		t.Fatal(lines)
	}
	check(db.Delete("first"))
	if lines, err = db.Read("first"); err != nil || len(lines) != 0 {
		t.Fatal(lines, err)
	}
}

func TestOpensFilesWithASelectedConversation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "conversations.sqlite")
	raw, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = raw.Exec(`CREATE TABLE conversations(id TEXT PRIMARY KEY,title TEXT NOT NULL,active INTEGER NOT NULL);
 CREATE UNIQUE INDEX selected ON conversations(active) WHERE active=1;
 CREATE TABLE messages(seq INTEGER PRIMARY KEY,conversation TEXT NOT NULL,call_id TEXT NOT NULL,started TEXT NOT NULL,provider TEXT NOT NULL,role TEXT NOT NULL,text TEXT NOT NULL);
 INSERT INTO conversations VALUES('old','Old',1);
 INSERT INTO messages VALUES(1,'old','c','a','codex','user','hello')`)
	raw.Close()
	if err != nil {
		t.Fatal(err)
	}
	db, err := history.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, id := range []string{"one", "two"} {
		if err = db.Save(id, "codex", "b", []models.VoiceMessage{{Role: "user", Text: id}}); err != nil {
			t.Fatal(err)
		}
	}
	list, err := db.List()
	if err != nil || len(list) != 3 || list[2].Title != "Old" || list[2].Count != 1 {
		t.Fatal(list, err)
	}
	old, err := db.Read("old")
	if err != nil || len(old) != 1 || old[0].Text != "hello" || old[0].At != "" {
		t.Fatal(old, err)
	}
}

func TestCannotOpenDirectory(t *testing.T) {
	if db, err := history.Open(t.TempDir()); err == nil {
		db.Close()
		t.Fatal("accepted a directory")
	}
}
