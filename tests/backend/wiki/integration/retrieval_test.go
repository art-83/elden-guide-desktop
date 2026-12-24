package wiki_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/art-83/elden-guide-desktop/src/core/wiki"
	"github.com/art-83/elden-guide-desktop/src/models"
)

type vectorStub []models.VectorHit

func (v vectorStub) Nearest(_ context.Context, _ models.WikiQuery, _ string) ([]models.VectorHit, error) {
	return v, nil
}

func TestRetrieval(t *testing.T) {
	dir := t.TempDir()
	seedSearchIndex(t, dir)
	file := filepath.Join(dir, "wiki.sqlite")
	db, err := sql.Open("sqlite", file)
	if err != nil {
		t.Fatal(err)
	}
	var id int
	if err = db.QueryRow("SELECT chunk_id FROM chunks WHERE page_id=1 AND language='pt'").Scan(&id); err != nil {
		t.Fatal(err)
	}
	db.Close()
	info, _ := os.Stat(file)
	s := wiki.New(file, vectorStub{{ID: id, Score: 1}, {ID: id, Score: 1}, {ID: 9999, Score: 0.1}})
	defer s.Close()
	search := func(q models.WikiQuery) models.WikiResults {
		t.Helper()
		result, err := s.Search(t.Context(), q)
		if err != nil {
			t.Fatal(err)
		}
		for _, h := range result.Hits {
			if h.Language != q.Language {
				t.Fatal("language leak")
			}
		}
		return result
	}
	q := models.WikiQuery{Query: "Onde pegar Blade?", Language: "pt", Expand: true}
	result := search(q)
	if result.Mode != "hybrid" || len(result.Hits) != 2 || result.Hits[0].Score != 2.0/61 || result.Hits[1].Reason != "via p1-s1" {
		t.Fatalf("%+v", result)
	}
	ref := models.WikiSection{PageID: 1, Section: "p1-s1", Build: result.Build, Language: "pt"}
	a, err := s.Read(t.Context(), ref)
	if err != nil || !strings.Contains(a.HTML, "Lâmina") || len(a.Links) != 1 || a.Links[0].Section != "p2-s1" {
		t.Fatalf("%+v %v", a, err)
	}
	ref.Build = "stale"
	if _, err = s.Read(t.Context(), ref); err == nil {
		t.Fatal("accepted stale citation")
	}
	q.Category = "other"
	if len(search(q).Hits) > 0 {
		t.Fatal("category leak")
	}
	q.Category = "items"
	q.Mode = "lexical"
	q.Query = "Alias"
	q.Expand = false
	if len(search(q).Hits) != 2 {
		t.Fatal("ambiguous alias lost")
	}
	q.Query = "LAMINA"
	if search(q).Hits[0].PageID != 1 {
		t.Fatal("accent handling")
	}
	q.Query = `" OR * NEAR() ';`
	q.Mode = "strict"
	search(q)
	q.Mode = "vector"
	q.Language = "en"
	if len(search(q).Hits) > 0 {
		t.Fatal("language leak")
	}
	fallback := wiki.New(file, nil)
	defer fallback.Close()
	q.Query = "Blade"
	q.Mode = "hybrid"
	res, err := fallback.Search(t.Context(), q)
	if err != nil || res.Warning == "" || res.Mode != "lexical" || len(res.Hits) == 0 {
		t.Fatal(res, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err = s.Search(ctx, q); err == nil {
		t.Fatal("cancellation ignored")
	}
	after, _ := os.Stat(file)
	if info.ModTime() != after.ModTime() {
		t.Fatal("database changed")
	}
	s.Close()
	if _, err = s.Search(t.Context(), q); err == nil {
		t.Fatal("closed store")
	}
}

func TestIncompatibleWiki(t *testing.T) {
	file := filepath.Join(t.TempDir(), "wiki.sqlite")
	if err := os.WriteFile(file, nil, 0600); err != nil {
		t.Fatal(err)
	}
	s := wiki.New(file, nil)
	defer s.Close()
	if _, err := s.Search(t.Context(), models.WikiQuery{Language: "en", Query: "Blade"}); err == nil {
		t.Fatal("accepted unknown schema")
	}
}

func TestAdaptiveResolution(t *testing.T) {
	dir := t.TempDir()
	seedSearchIndex(t, dir)
	path := filepath.Join(dir, "wiki.sqlite")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec("INSERT INTO aliases VALUES(1,'pt','Katarina'),(2,'pt','Katarine'),(1,'pt','Flamberge')"); err != nil {
		t.Fatal(err)
	}
	db.Close()
	store := wiki.New(path, nil)
	defer store.Close()
	for _, tc := range []struct {
		query, match string
		ambiguous    bool
	}{
		{"Onde encontro Flamberje?", "onde encontro flamberge", false},
		{"Onde encontro Katarino?", "", true},
		{"Onde encontro Katarina?", "", false},
		{"Onde encontro Akira?", "", false},
	} {
		res, err := store.Search(t.Context(), models.WikiQuery{Mode: "adaptive", Language: "pt", Query: tc.query})
		if err != nil || res.ResolvedQuery != tc.match || res.Ambiguous != tc.ambiguous {
			t.Fatalf("%s => %+v %v", tc.query, res, err)
		}
	}
}

func seedSearchIndex(t *testing.T, dir string) {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(dir, "wiki.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.Exec(`PRAGMA user_version=3;
 CREATE TABLE wiki_metadata AS SELECT 1 AS id,hex(randomblob(32)) AS build_id;
 CREATE TABLE pages(page_id,revision_id,source_url);
 INSERT INTO pages VALUES(1,7,'https://example.org/1'),(2,7,'https://example.org/2');
 CREATE TABLE page_translations(page_id,language,title,path);
 INSERT INTO page_translations VALUES(1,'en','Blade','items/1.html'),(1,'pt','Lâmina','items/1.html'),
 (2,'en','Rune','items/2.html'),(2,'pt','Rune','items/2.html');
 CREATE TABLE aliases AS SELECT page_id,language,'Alias' AS alias FROM page_translations;
 CREATE TABLE sections AS SELECT page_id,language,'p'||page_id||'-s1' AS section_id,1 AS position,title FROM page_translations;
 CREATE TABLE section_html AS SELECT page_id,language,section_id,title AS plain_text,'<h1>'||title||'</h1>' AS html FROM sections;
 CREATE TABLE page_references(source_page_id,language,source_section_id,target_page_id,target_section_id);
 INSERT INTO page_references VALUES(1,'pt','p1-s1',2,'p2-s1');
 CREATE TABLE chunks(chunk_id INTEGER PRIMARY KEY,page_id,language,section_id,position,content);
 INSERT INTO chunks SELECT NULL,page_id,language,section_id,position,title FROM sections;
 CREATE VIRTUAL TABLE chunks_fts USING fts5(title,heading,content);
 INSERT INTO chunks_fts(rowid,title,heading,content) SELECT chunk_id,content,content,content FROM chunks;`)
	if err != nil {
		t.Fatal(err)
	}
}

func TestCatalogNavigation(t *testing.T) {
	dir := t.TempDir()
	seedSearchIndex(t, dir)
	file := filepath.Join(dir, "wiki.sqlite")
	db, err := sql.Open("sqlite", file)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.Exec(`CREATE TABLE categories(path,parent_path,title_pt,title_en);
 INSERT INTO categories VALUES('.',NULL,'Raiz','Root'),('items','.','Itens','Items');
 CREATE TABLE page_categories(page_id,category_path);
 INSERT INTO page_categories VALUES(1,'items'),(2,'items');
 UPDATE page_translations SET path='wiki-drafts/2.html' WHERE page_id=2;`)
	if err != nil {
		t.Fatal(err)
	}
	s := wiki.New(file, nil)
	defer s.Close()
	for lang, title := range map[string]string{"pt": "Itens", "en": "Items"} {
		c, err := s.Catalog(t.Context(), lang)
		if err != nil || len(c.Categories) != 1 || c.Categories[0].Title != title || len(c.Pages) != 1 || c.Pages[0].ID != 1 {
			t.Fatalf("%+v %v", c, err)
		}
		p := c.Pages[0]
		a, err := s.Read(t.Context(), models.WikiSection{Build: c.Build, Language: lang, PageID: p.ID, Section: p.Section})
		if err != nil || a.Title != p.Title {
			t.Fatalf("%+v %v", a, err)
		}
	}
}

func TestContinuousArticle(t *testing.T) {
	dir := t.TempDir()
	seedSearchIndex(t, dir)
	file := filepath.Join(dir, "wiki.sqlite")
	db, err := sql.Open("sqlite", file)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.Exec(`INSERT INTO sections VALUES(1,'pt','p1-s2',2,'Details');
 INSERT INTO section_html VALUES(1,'pt','p1-s2','Details','<h2>Details</h2>');`)
	if err != nil {
		t.Fatal(err)
	}
	s := wiki.New(file, nil)
	defer s.Close()
	result, err := s.Search(t.Context(), models.WikiQuery{Query: "Blade", Language: "pt"})
	if err != nil {
		t.Fatal(err)
	}
	q := models.WikiSection{Language: "pt", PageID: 1, Build: result.Build, Section: "p1-s2"}
	doc, err := s.Document(t.Context(), q)
	if err != nil || len(doc.Sections) != 2 || !strings.Contains(doc.HTML, "Lâmina</h1><h2>Details") {
		t.Fatal(doc, err)
	}
	q.Section = "p1-s3"
	if _, err := s.Document(t.Context(), q); err == nil {
		t.Fatal("unknown section accepted")
	}
	q.Build = "stale"
	if _, err := s.Document(t.Context(), q); err == nil {
		t.Fatal("stale build accepted")
	}
}

func TestArticleUsesOnlyMatchingSnapshotAndPreservesOriginalTable(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "data", "sqlite")
	snapshots := filepath.Join(root, "static", "wiki", "html")
	for _, path := range []string{dir, snapshots} {
		if err := os.MkdirAll(path, 0755); err != nil {
			t.Fatal(err)
		}
	}
	seedSearchIndex(t, dir)
	store := wiki.New(filepath.Join(dir, "wiki.sqlite"), nil)
	defer store.Close()
	result, err := store.Search(t.Context(), models.WikiQuery{Language: "en", Query: "Blade"})
	if err != nil {
		t.Fatal(err)
	}
	q := models.WikiSection{Build: result.Build, PageID: 1, Language: "en", Section: "p1-s1"}
	base, err := store.Document(t.Context(), q)
	if err != nil {
		t.Fatal(err)
	}
	for _, rev := range []int{base.Revision + 1, base.Revision} {
		data, err := json.Marshal(map[string]any{"ID": 1, "Revision": rev, "Title": "Blade", "HTML": `<aside><table><tr><td>Original</td></tr></table></aside><script>unsafe</script>`})
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(snapshots, "1.json"), data, 0600); err != nil {
			t.Fatal(err)
		}
		got, err := store.Document(t.Context(), q)
		if err != nil || strings.Contains(got.HTML, "unsafe") || strings.Contains(got.HTML, "Original") != (rev == base.Revision) {
			t.Fatal(got.HTML, err)
		}
	}
}

func TestOfflineMapReferences(t *testing.T) {
	dir := t.TempDir()
	seedSearchIndex(t, dir)
	file := filepath.Join(dir, "wiki.sqlite")
	db, err := sql.Open("sqlite", file)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.Exec(`
 UPDATE section_html SET html='<a href="#p20769-s1">Map</a>';
 CREATE TABLE map_links(page_id, revision, targets);
 INSERT INTO map_links VALUES(1,7,'["underground/3"]'),(2,6,'["overland/4"]');
 CREATE TABLE map_layers(layer,image,width,height);
 INSERT INTO map_layers VALUES('underground','full.jpg',8192,8192);
 CREATE TABLE map_frames(layer,left_x,span_x,top_z,span_z);
 INSERT INTO map_frames VALUES('underground',0,1,1,-1);
 CREATE TABLE map_transforms(id,area,tx,tz,sx,sz,target,dx,dz,px,pz);
 CREATE TABLE map_levels(layer,image,size);
 INSERT INTO map_levels VALUES('underground','small.jpg',1024);
 CREATE TABLE map_markers(layer,marker_id,category,title,description,x,y,icon,photo,page_id);
 INSERT INTO map_markers(layer,marker_id,category,title) VALUES
 ('overland','835','Locations','Deathtouched Catacombs'),
 ('overland','836','Sites of Grace','Deathtouched Catacombs'),
 ('overland','846','Weapons','Uchigatana'),
 ('overland','11','Locations','Duplicate'),('overland','12','Locations','Duplicate'),
 ('ashen','13','Locations','Underworld');
 INSERT INTO map_markers VALUES('underground','3','Weapons','Blade','Found here',0.2,0.8,'icon.png',NULL,1);
 CREATE TABLE map_points(layer,marker_id,event_kind,event_flag,region_id);
 INSERT INTO map_points VALUES('underground','3','collected',123,NULL),('overland','3','activated',234,NULL);
 CREATE TABLE map_pt(layer,marker_id,title,description);
 INSERT INTO map_pt VALUES('overland','835','Catacumbas Toque da Morte',''),('underground','3','Lâmina','Aqui'),('overland','3','Other','Elsewhere');`)
	if err != nil {
		t.Fatal(err)
	}
	store := wiki.New(file, nil)
	defer store.Close()
	for _, name := range []string{"Catacumbas Toque da Morte", "deathtouched catacombs"} {
		if id, err := store.OverlandLocation(t.Context(), name); err != nil || id != "835" {
			t.Fatal(id, err)
		}
	}
	for _, name := range []string{"Uchigatana", "Duplicate", "Underworld", "Catacombs"} {
		if _, err := store.OverlandLocation(t.Context(), name); err == nil {
			t.Fatal("invalid landmark accepted", name)
		}
	}
	m, err := store.Map(t.Context(), "underground")
	if err != nil || len(m.Markers) != 1 || m.Markers[0].EventFlag != 123 || m.Markers[0].EventKind != "collected" || m.Markers[0].TitlePT != "Lâmina" || len(m.Levels) != 1 || m.Levels[0].Size != 1024 {
		t.Fatal(m, err)
	}
	var wg sync.WaitGroup
	for range 12 {
		wg.Go(func() {
			cached, err := store.Map(t.Context(), "underground")
			if err != nil || len(cached.Markers) != 1 || &cached.Markers[0] != &m.Markers[0] {
				t.Error("layer not reused", err)
			}
			frame, err := store.MapFrame(t.Context(), "underground")
			if err != nil || frame != m.Frame {
				t.Error("frame not reused", err)
			}
		})
	}
	wg.Wait()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := store.Map(ctx, "underground"); err != context.Canceled {
		t.Fatal("cancellation ignored", err)
	}
	if _, err := store.Map(t.Context(), "overland"); err == nil {
		t.Fatal("wrong layer returned")
	}
	for _, lang := range []string{"en", "pt"} {
		cat, err := store.Search(t.Context(), models.WikiQuery{Language: lang, Query: "Blade"})
		if err != nil {
			t.Fatal(err)
		}
		for i, section := range []string{"p1-s1", "p2-s1"} {
			doc, err := store.Document(t.Context(), models.WikiSection{Language: lang, PageID: i + 1, Build: cat.Build, Section: section})
			if err != nil || len(doc.MapTargets) != 1-i || i == 0 && doc.MapTargets[0] != "underground/3" {
				t.Fatal(doc, err)
			}
		}
	}
}

type mapVectors struct{ calls int }

func (v *mapVectors) Nearest(context.Context, models.WikiQuery, string) ([]models.VectorHit, error) {
	v.calls++
	return []models.VectorHit{{ID: 10, Score: .95}, {ID: 12, Score: .91}}, nil
}

func TestNearbyLexicalAndSemanticRanking(t *testing.T) {
	dir := t.TempDir()
	seedSearchIndex(t, dir)
	file := filepath.Join(dir, "wiki.sqlite")
	db, err := sql.Open("sqlite", file)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.Exec(`
 CREATE TABLE map_points(point_id,title,layer,marker_id,linked_id,event_kind,event_flag,pixel_x,pixel_y);
 CREATE VIEW map_pixels AS SELECT *,marker_id AS wiki_marker_id,NULL AS region_id FROM map_points;
 CREATE TABLE map_pt(layer,marker_id,title,description);
 CREATE TABLE map_markers(layer,marker_id,description,page_id,category);
 CREATE TABLE map_documents(point_id,document_id);
 CREATE TABLE map_embeddings(document_id,content);
 INSERT INTO map_points VALUES
 ('far','Smithing Stone [1]','overland',NULL,NULL,'collected',1,10,10),
 ('near','Smithing Stone [1]','overland',NULL,NULL,'collected',2,3,4),
 ('wrong','Somber Smithing Stone [1]','overland',NULL,NULL,'collected',3,1,1),
 ('tier','Smithing Stone [10]','overland',NULL,NULL,'collected',4,1,2),
 ('other','Smithing Stone [1]','underground',NULL,NULL,'collected',5,0,1),
 ('charm','Green Turtle Talisman','overland',NULL,NULL,'collected',6,4,6);
 UPDATE map_points SET marker_id='turtle' WHERE point_id='charm';
 INSERT INTO map_markers VALUES('overland','turtle','',NULL,'Talismans');
 INSERT INTO map_documents VALUES('charm',12),('wrong',10);
 INSERT INTO map_embeddings VALUES(12,'Talismã da Tartaruga Verde'),(10,'Somber Stone');
 `)
	if err != nil {
		t.Fatal(err)
	}
	vectors := &mapVectors{}
	store := wiki.New(file, vectors)
	defer store.Close()
	radar, err := (wiki.ExplorationMap{Store: store}).WorldPoints(t.Context(), "", "overland", models.MapPosition{})
	if err != nil || len(radar) != 1 || radar[0].ID != "charm" {
		t.Fatal(radar, err)
	}
	worldPoints, err := store.WorldPoints(t.Context(), "Stone [1]", "overland", models.MapPosition{PixelX: 3, PixelY: 4})
	if err != nil || len(worldPoints) != 3 || worldPoints[0].ID != "near" || worldPoints[0].Flag != 2 {
		t.Fatal(worldPoints, err)
	}
	worldPoints, err = store.WorldPoints(t.Context(), "Talisman", "", models.MapPosition{})
	if err != nil || len(worldPoints) != 1 || worldPoints[0].ID != "charm" {
		t.Fatal(worldPoints, err)
	}
	for _, tc := range []struct {
		q, id string
		n     int
	}{{"pedra de forja 1", "near", 2}, {"somber smithing stone 1", "wrong", 1}, {"amuleto de tartaruga", "charm", 1}, {"abacaxi", "", 0}} {
		points, err := store.NearbyPoints(t.Context(), models.WikiQuery{Query: tc.q, Language: "pt"}, "overland", models.MapPosition{})
		if err != nil || len(points) != tc.n || tc.n > 0 && points[0].ID != tc.id {
			t.Fatalf("%s: %v %v", tc.q, points, err)
		}
	}
	before := vectors.calls
	q := models.WikiQuery{Query: "amuleto de tartaruga", Language: "pt"}
	points, err := store.NearbyPoints(t.Context(), q, "overland", models.MapPosition{PixelX: 4, PixelY: 6})
	if err != nil || len(points) != 1 || points[0].Distance != 0 || vectors.calls != before {
		t.Fatal("expected cached title with fresh distance", points, err)
	}
	points, err = store.NearbyPoints(t.Context(), q, "underground", models.MapPosition{})
	if err != nil || len(points) != 0 || vectors.calls != before+1 {
		t.Fatal("layer cache leaked", points, err)
	}
}

func TestAdaptiveHeadingOrder(t *testing.T) {
	dir := t.TempDir()
	seedSearchIndex(t, dir)
	file := filepath.Join(dir, "wiki.sqlite")
	db, err := sql.Open("sqlite", file)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`INSERT INTO sections VALUES (1,'pt','p1-s2',2,'Localização'),(1,'pt','p1-s3',3,'Onde pegar');
 INSERT INTO chunks SELECT NULL,page_id,language,section_id,position,title FROM sections WHERE position>1;`)
	db.Close()
	if err != nil {
		t.Fatal(err)
	}
	store := wiki.New(file, nil)
	defer store.Close()
	result, err := store.Search(t.Context(), models.WikiQuery{Mode: "adaptive", Query: "Onde pegar Blade?", Language: "pt"})
	if err != nil || result.Mode != "lexical" || len(result.Hits) != 3 || result.Hits[0].Section != "p1-s2" || result.Hits[1].Section != "p1-s3" {
		t.Fatalf("%+v %v", result, err)
	}
}

func TestEquipmentComparisonRecovery(t *testing.T) {
	dir := t.TempDir()
	seedSearchIndex(t, dir)
	file := filepath.Join(dir, "wiki.sqlite")
	db, err := sql.Open("sqlite", file)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`UPDATE page_translations SET path='07-equipment/weapons/test.html' WHERE page_id=1;
 UPDATE section_html SET html='<section id="p1-s1"><h5>Name</h5><th>Phy</th><tr><td>Blade</td><td>75</td></tr></section>' WHERE page_id=1 AND language='en';
 UPDATE section_html SET html='<section id="p1-s1"><h5>Nome</h5><p>Lâmina</p><p>75</p></section>' WHERE page_id=1 AND language='pt';
 INSERT INTO sections VALUES(1,'pt','p1-s2',2,'Occult');
 INSERT INTO section_html VALUES(1,'pt','p1-s2','','<section id="p1-s2"><h3>Occult</h3><p>Nome <strong>Fís.</strong></p><p>Lâmina 123</p></section>'),(1,'en','p1-s2','','<section id="p1-s2"><table><tbody><tr><th>Name</th><th>Phy</th></tr><tr><td>Blade</td><td>123</td></tr></tbody></table></section>');`)
	db.Close()
	if err != nil {
		t.Fatal(err)
	}
	store := wiki.New(file, nil)
	defer store.Close()
	result, err := store.Search(t.Context(), models.WikiQuery{Language: "pt", Query: "Blade", Mode: "lexical"})
	if err != nil {
		t.Fatal(err)
	}
	doc, err := store.Document(t.Context(), models.WikiSection{Language: "pt", PageID: 1, Section: "p1-s1", Build: result.Build})
	if err != nil || strings.Count(doc.HTML, "equipment-comparison") != 2 || !strings.Contains(doc.HTML, "<td>75</td>") || !strings.Contains(doc.HTML, "<td>123</td>") || !strings.Contains(doc.HTML, "Lâmina 123") {
		t.Fatalf("%s: %v", doc.HTML, err)
	}
}

func TestAdaptiveCombatEvidence(t *testing.T) {
	dir := t.TempDir()
	seedSearchIndex(t, dir)
	file := filepath.Join(dir, "wiki.sqlite")
	db, err := sql.Open("sqlite", file)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`UPDATE page_translations SET title='Margit, the Omen',path='enemies/bosses/1.html' WHERE page_id=1 AND language='en';
 UPDATE page_translations SET title='Astel, Stars',path='enemies/bosses/1.html' WHERE page_id=1 AND language='pt';
 UPDATE page_translations SET title='Astel, Void',path='enemies/bosses/2.html' WHERE page_id=2;
 INSERT INTO sections VALUES (1,'pt','p1-s2',2,'Informações de combate'),(1,'pt','p1-s3',3,'Resistências'),(1,'pt','p1-s4',4,'Negações de dano');
 INSERT INTO chunks SELECT NULL,page_id,language,section_id,position,CASE position WHEN 2 THEN 'Parryable: Sim' WHEN 3 THEN 'Hemorragia: Imune' ELSE 'Fogo: 20' END FROM sections WHERE position>1;`)
	db.Close()
	if err != nil {
		t.Fatal(err)
	}
	store := wiki.New(file, nil)
	defer store.Close()
	ambiguous, err := store.Search(t.Context(), models.WikiQuery{Mode: "adaptive", Query: "Astel sangra?", Language: "pt"})
	if err != nil || len(ambiguous.Hits) > 0 {
		t.Fatal(ambiguous, err)
	}
	for q, section := range map[string]string{"Margit sangra?": "p1-s3", "Posso dar parry no Margit?": "p1-s2", "Qual a fraqueza do Margit?": "p1-s4"} {
		result, err := store.Search(t.Context(), models.WikiQuery{Mode: "adaptive", Query: q, Language: "pt"})
		if err != nil || result.Mode != "lexical" || len(result.Hits) == 0 || result.Hits[0].Section != section {
			t.Fatalf("%s %+v %v", q, result, err)
		}
	}
}

type loadingVectors struct{}

func (loadingVectors) Nearest(ctx context.Context, _ models.WikiQuery, _ string) ([]models.VectorHit, error) {
	<-ctx.Done()
	return nil, ctx.Err()
}

func TestTextResultsWhileEncoderLoads(t *testing.T) {
	dir := t.TempDir()
	seedSearchIndex(t, dir)
	s := wiki.New(filepath.Join(dir, "wiki.sqlite"), loadingVectors{})
	defer s.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	result, err := s.Search(ctx, models.WikiQuery{Query: "Onde pegar Blade?", Language: "pt"})
	if err != nil || result.Mode != "lexical" || len(result.Hits) == 0 || !strings.Contains(result.Warning, "still loading") {
		t.Fatalf("%+v %v", result, err)
	}
}
