package wiki_test

import (
	"database/sql"
	"path/filepath"
	"slices"
	"sync"
	"testing"

	"github.com/art-83/elden-guide-desktop/src/core/wiki"
	"github.com/art-83/elden-guide-desktop/src/models"
)

func TestGracesUseLocalPositionsAndTranslations(t *testing.T) {
	dir := t.TempDir()
	seedSearchIndex(t, dir)
	file := filepath.Join(dir, "wiki.sqlite")
	db, err := sql.Open("sqlite", file)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = db.Exec(`
CREATE TABLE map_points(title,layer,marker_id,event_kind,event_flag,map_id,x,y,z,source);
CREATE TABLE map_pt(layer,marker_id,title,description);
INSERT INTO map_points VALUES
 ('Stormfoot Catacombs','overland',NULL,'activated',73002,'m30_02_00_00',1.5,2,3,'grace'),
 ('Stormfoot Catacombs','overland','1','activated',73002,NULL,NULL,NULL,NULL,'wiki'),
 ('Groveside Cave','overland',NULL,'activated',73103,'m31_03_00_00',4,5,6,'grace'),
 ('No position',NULL,NULL,'activated',9,NULL,NULL,NULL,NULL,'grace'),
 ('Summoning Pool','overland',NULL,'activated',10,'m30_02_00_00',1,2,3,'pool');
INSERT INTO map_pt VALUES('overland','1','Catacumbas','');`); err != nil {
		t.Fatal(err)
	}
	store := wiki.New(file, nil)
	want := []models.Grace{
		{Title: "Stormfoot Catacombs", Translation: "Catacumbas", MapID: "m30_02_00_00", X: 1.5, Y: 2, Z: 3},
		{Title: "Groveside Cave", MapID: "m31_03_00_00", X: 4, Y: 5, Z: 6},
	}
	var group sync.WaitGroup
	for range 4 {
		group.Go(func() {
			if got, err := store.Graces(t.Context()); err != nil || !slices.Equal(got, want) {
				t.Error(got, err)
			}
		})
	}
	group.Wait()
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Graces(t.Context()); err == nil {
		t.Fatal("closed store returned graces")
	}
}
