package wiki_test

import (
	"database/sql"
	"path/filepath"
	"slices"
	"testing"

	"github.com/art-83/elden-guide-desktop/src/core/wiki"
	"github.com/art-83/elden-guide-desktop/src/models"
)

func TestBossRosterListsEachEncounterOnce(t *testing.T) {
	dir := t.TempDir()
	seedSearchIndex(t, dir)
	file := filepath.Join(dir, "wiki.sqlite")
	db, err := sql.Open("sqlite", file)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = db.Exec(`
CREATE TABLE map_points(title,layer,marker_id,event_kind,event_flag,map_id,source);
CREATE TABLE map_pt(layer,marker_id,title,description);
INSERT INTO map_points VALUES
 ('Messmer',NULL,NULL,'defeated',21010800,'m21_01_00_00','boss'),
 ('Margit','overland',NULL,'defeated',10000850,'m10_00_00_00','boss'),
 ('Margit','overland','1','defeated',10000850,'m10_00_00_00','wiki'),
 ('Margit','ashen','1','defeated',10000850,'m10_00_00_00','wiki'),
 ('Night''s Cavalry (Weeping Peninsula)',NULL,NULL,'defeated',5,NULL,'boss'),
 ('Night''s Cavalry (NE)',NULL,NULL,'defeated',6,NULL,'boss'),
 ('Shade (Limgrave)','overland',NULL,'defeated',7,NULL,'boss'),
 ('Shade','overland','3','defeated',7,NULL,'wiki'),
 ('Unlinked','overland','2','defeated',NULL,NULL,'wiki'),
 ('Grace','overland',NULL,'activated',71000,NULL,'grace');
INSERT INTO map_pt VALUES('overland','1','Margit, o Agouro',''),('ashen','1','Margit, o Agouro',''),('overland','3','Sombra (Caverna)','');
INSERT INTO pages VALUES(9001,1,'https://example.org/9001'),(9002,1,'https://example.org/9002');
INSERT INTO page_translations(page_id,language,title,path) VALUES
 (9001,'en','Night''s Cavalry','en/a'),(9001,'pt','Cavalaria da Noite','pt/a'),
 (9002,'en','Weeping Peninsula','en/b'),(9002,'pt','Península das Lágrimas','pt/b');`); err != nil {
		t.Fatal(err)
	}
	store := wiki.New(file, nil)
	defer store.Close()
	got, err := store.Bosses(t.Context())
	want := []models.Boss{
		{Title: "Margit", Translation: "Margit, o Agouro", MapID: "m10_00_00_00", Flag: 10000850},
		{Title: "Messmer", MapID: "m21_01_00_00", Flag: 21010800},
		{Title: "Night's Cavalry (NE)", Translation: "Cavalaria da Noite (NE)", Flag: 6},
		{Title: "Night's Cavalry (Weeping Peninsula)", Translation: "Cavalaria da Noite (Península das Lágrimas)", Flag: 5},
		{Title: "Shade (Limgrave)", Translation: "Sombra (Caverna)", Flag: 7},
	}
	if err != nil || !slices.Equal(got, want) {
		t.Fatal(got, err)
	}
}
