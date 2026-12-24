package wiki

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/art-83/elden-guide-desktop/src/core/wiki/sanitizer"
	"github.com/art-83/elden-guide-desktop/src/models"
)

func (s *Store) sourceCatalog() (*sanitizer.Catalog, error) {
	rows, err := s.db.Query(`SELECT t.page_id,t.title,s.title FROM page_translations t JOIN sections s USING(page_id,language) WHERE t.language='en' AND t.path NOT LIKE '%wiki-drafts/%' ORDER BY t.page_id,s.position`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	names := map[int]string{}
	titles := map[int][]string{}
	aliases := map[int][]string{}
	for rows.Next() {
		var id int
		var name, title string
		if err := rows.Scan(&id, &name, &title); err != nil {
			return nil, err
		}
		names[id] = name
		titles[id] = append(titles[id], title)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	redirects, err := s.db.Query("SELECT page_id,alias FROM aliases WHERE language='en'")
	if err != nil {
		return nil, err
	}
	defer redirects.Close()
	for redirects.Next() {
		var id int
		var alias string
		if err := redirects.Scan(&id, &alias); err != nil {
			return nil, err
		}
		aliases[id] = append(aliases[id], alias)
	}
	if err := redirects.Err(); err != nil {
		return nil, err
	}
	c := sanitizer.NewCatalog()
	for id, name := range names {
		c.Add(id, name, titles[id], aliases[id]...)
	}
	return c, nil
}

func (s *Store) Document(ctx context.Context, q models.WikiSection) (models.WikiArticle, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	a := models.WikiArticle{WikiSection: q}
	if err := s.ready(); err != nil {
		return a, err
	}
	if q.Build != s.build || !validLang(q.Language) || q.PageID < 1 {
		return a, errors.New("invalid or stale wiki citation")
	}
	rows, err := s.db.QueryContext(ctx, `SELECT t.title,p.revision_id,s.section_id,s.title,h.html,
 CASE WHEN t.language='pt' AND instr(h.html,'<table')=0 AND (instr(h.html,'Poder de ataque')>0 OR (t.path LIKE '07-equipment/%' AND instr(h.html,'Nome')>0)) THEN
  (SELECT html FROM section_html WHERE page_id=t.page_id AND language='en' AND section_id=s.section_id)
 END
 FROM page_translations t JOIN pages p USING(page_id) JOIN sections s USING(page_id,language)
 JOIN section_html h USING(page_id,language,section_id)
 WHERE t.language=? AND t.page_id=? AND t.path NOT LIKE '%wiki-drafts/%' ORDER BY s.position`, q.Language, q.PageID)
	if err != nil {
		return a, err
	}
	defer rows.Close()
	var body strings.Builder
	var titles []string
	found := false
	for rows.Next() {
		link := models.WikiLink{PageID: q.PageID}
		var markup string
		var original *string
		if err := rows.Scan(&a.Title, &a.Revision, &link.Section, &link.Title, &markup, &original); err != nil {
			return a, err
		}
		if q.Section == link.Section {
			found = true
		}
		a.Sections = append(a.Sections, link)
		titles = append(titles, link.Title)
		if original != nil {
			markup = restoreEquipment(markup, *original)
		}
		body.WriteString(markup)
	}
	if err := rows.Err(); err != nil {
		return a, err
	}
	if !found {
		return a, errors.New("section not found")
	}
	a.HTML = body.String()
	if q.Language == "en" {
		file := filepath.Join(filepath.Dir(s.file), "..", "..", "static", "wiki", "html", strconv.Itoa(q.PageID)+".json")
		var snapshot struct {
			ID, Revision int
			Title, HTML  string
		}
		raw, err := s.stored(ctx, "SELECT data FROM wiki_snapshots WHERE page_id=?", q.PageID)
		if err != nil {
			raw, err = os.ReadFile(file)
		}
		if err == nil && json.Unmarshal(raw, &snapshot) == nil && snapshot.ID == q.PageID && snapshot.Revision == a.Revision && snapshot.Title == a.Title {
			if c, err := s.catalog(); err == nil {
				if doc, err := c.Document(q.PageID, snapshot.HTML, titles); err == nil {
					a.HTML = doc
				}
			}
		}
	}
	if strings.Contains(a.HTML, `href="#p20769-s1"`) {
		var raw string
		if err := s.db.QueryRowContext(ctx, "SELECT targets FROM map_links WHERE page_id=? AND revision=?", q.PageID, a.Revision).Scan(&raw); err == nil {
			var targets []string
			if json.Unmarshal([]byte(raw), &targets) == nil && len(targets) == strings.Count(a.HTML, `href="#p20769-s1"`) {
				a.MapTargets = targets
			}
		}
	}
	return a, nil
}

func restoreUpgrades(translated, source string) string {
	marker := "<p>Poder de ataque</p>"
	if strings.Contains(translated, "<p><strong>Poder de ataque</strong></p>") {
		marker = "<p><strong>Poder de ataque</strong></p>"
	}
	intro, flat, ok := strings.Cut(translated, marker)
	if !ok || !strings.Contains(flat, "Escalonamento") || !strings.Contains(flat, "Redução de dano") {
		return translated
	}
	_, rest, ok := strings.Cut(source, "<table>")
	if !ok {
		return translated
	}
	rows, _, ok := strings.Cut(rest, "</table>")
	if !ok || !strings.Contains(rows, "Attack Power") || !strings.Contains(rows, "Stat Scaling") {
		return translated
	}
	return intro + "<table class=\"source-upgrades\">" + rows + "</table><details><summary>Texto da tradução original</summary>" + marker + strings.TrimSuffix(flat, "</section>") + "</details></section>"
}
