package wiki

import (
	"context"
	"encoding/json"
	"math"
	"regexp"
	"strings"

	"github.com/art-83/elden-guide-desktop/src/models"
)

func (s *Store) MapFrame(ctx context.Context, layer string) (*models.MapFrame, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if err := s.ready(); err != nil {
		return nil, err
	}
	s.atlasMu.Lock()
	defer s.atlasMu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return s.frame(ctx, layer)
}

type mapName struct{ alias, title string }

func (s *Store) mapNames() ([]mapName, error) {
	rows, err := s.db.Query(`SELECT DISTINCT p.title,coalesce(t.title,'') FROM map_points p
 LEFT JOIN map_points w ON w.linked_id=p.point_id
 LEFT JOIN map_pt t ON t.layer=p.layer AND t.marker_id=coalesce(p.marker_id,w.marker_id)
 WHERE p.event_kind IS NOT NULL AND p.layer IS NOT NULL AND p.linked_id IS NULL ORDER BY p.title`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var names []mapName
	for rows.Next() {
		var title, pt string
		if err := rows.Scan(&title, &pt); err != nil {
			return nil, err
		}
		for _, name := range []string{title, strings.Split(pt, " · ")[0]} {
			alias := strings.Join(words(name), " ")
			if len(alias) >= 4 {
				names = append(names, mapName{" " + alias + " ", title})
			}
		}
	}
	return names, rows.Err()
}

var categoryIntent = []struct {
	pattern       *regexp.Regexp
	filter, value string
}{
	{regexp.MustCompile(`\b(graca|gracas|sites? of grace|grace)\b`), "p.source=?", "grace"},
	{regexp.MustCompile(`\b(chefe|chefes|boss|bosses)\b`), "p.source=?", "boss"},
	{regexp.MustCompile(`\b(katana|katanas)\b`), "p.title IN (SELECT title FROM page_translations JOIN page_categories USING(page_id) WHERE language='en' AND category_path=?)", "07-equipment/weapons/katanas"},
	{regexp.MustCompile(`\b(material|pedra|materiais|pedras) .*?(aprimorar|aprimoramento|melhorar) .*?armas?\b`), "p.title LIKE ?", "Smithing Stone [%"},
}

var stoneName = regexp.MustCompile(`\b(somber smithing stone|smithing stone|pedra de forja sombria|pedra de forja|pedra de aprimoramento)(?: (?:nivel |level )?([0-9]+))?\b`)

func mapSubject(query string, names []mapName) (string, bool) {
	if parts := stoneName.FindStringSubmatch(query); parts != nil {
		title := "Smithing Stone"
		if strings.Contains(parts[1], "sombr") || strings.Contains(parts[1], "somber") {
			title = "Somber " + title
		}
		if parts[2] != "" {
			return title + " [" + parts[2] + "]", false
		}
		return title + " [", true
	}
	if strings.Contains(query, " lagrima sagrada ") {
		return "Sacred Tear", false
	}
	if strings.Contains(query, " semente dourada ") || strings.Contains(query, " semente ") && strings.Contains(query, " frasco") {
		return "Golden Seed", false
	}
	longest, title := 0, ""
	for _, n := range names {
		if len(n.alias) > longest && strings.Contains(query, n.alias) {
			longest, title = len(n.alias), n.title
		}
	}
	return title, false
}

var pointTranslations = strings.NewReplacer("Somber Smithing Stone", "Pedra de Forja Sombria", "Smithing Stone", "Pedra de Forja", "Golden Seed", "Semente Dourada", "Sacred Tear", "Lágrima Sagrada")

type titleKey struct {
	query, language, layer string
	limit                  int
}

type candidateText struct{ title, content string }

func (s *Store) mapCandidates(ctx context.Context, ids []int, layer, language string) (map[int]candidateText, error) {
	encoded, err := json.Marshal(ids)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `WITH candidates AS (
 SELECT d.document_id,min(p.title) AS title,min(e.content) AS body,max(m.page_id) AS page
 FROM map_documents d CROSS JOIN map_points p USING(point_id) JOIN map_embeddings e USING(document_id)
 LEFT JOIN map_points w ON w.linked_id=p.point_id
 LEFT JOIN map_markers m ON m.layer=p.layer AND m.marker_id=coalesce(w.marker_id,p.marker_id)
 WHERE d.document_id IN (SELECT value FROM json_each(?)) AND p.event_kind IS NOT NULL AND p.layer=? AND p.linked_id IS NULL
 GROUP BY d.document_id)
 SELECT document_id,coalesce(title,''),coalesce(body,'') || ' ' || coalesce((
 SELECT substr(content,1,450) FROM chunks WHERE page_id=c.page AND language=? ORDER BY chunk_id LIMIT 1),'')
 FROM candidates c`, string(encoded), layer, language)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	candidates := make(map[int]candidateText, len(ids))
	for rows.Next() {
		var id int
		var candidate candidateText
		if err := rows.Scan(&id, &candidate.title, &candidate.content); err != nil {
			return nil, err
		}
		candidates[id] = candidate
	}
	return candidates, rows.Err()
}

func (s *Store) semanticTitle(ctx context.Context, q models.WikiQuery, layer string) (string, error) {
	if s.vector == nil {
		return "", nil
	}
	var keywords []string
	for _, word := range terms(words(q.Query)) {
		if len(word) < 4 || strings.Contains(" mais proximo proxima perto closest nearest nearby onde esta fica aqui consigo encontrar pegar ajuda ainda tenho ", " "+word+" ") {
			continue
		}
		if word == "amuleto" {
			word = "talisma"
		}
		keywords = append(keywords, word)
	}
	if len(keywords) == 0 {
		return "", nil
	}
	key := titleKey{q.Query, q.Language, layer, q.Limit}
	s.titleMu.Lock()
	cached := s.titles[key]
	s.titleMu.Unlock()
	if cached != "" {
		return cached, nil
	}
	q.Mode, q.Category = "map", ""
	hits, err := s.vector.Nearest(ctx, q, s.build)
	if err != nil {
		return "", err
	}
	ids := make([]int, 0, len(hits))
	for _, h := range hits {
		if h.Score < 0.81 {
			break
		}
		ids = append(ids, h.ID)
	}
	if len(ids) == 0 {
		return "", nil
	}
	candidates, err := s.mapCandidates(ctx, ids, layer, q.Language)
	if err != nil {
		return "", err
	}
	best := ""
	bestScore := 0.0
	for _, h := range hits[:len(ids)] {
		candidate := candidates[h.ID]
		if candidate.title == "" {
			continue
		}
		text := " " + strings.Join(words(candidate.content), " ") + " "
		matches := 0
		for _, w := range keywords {
			if strings.Contains(text, " "+w+" ") {
				matches++
			}
		}
		if matches == 0 || matches*2 <= len(keywords) {
			continue
		}
		score := h.Score + 0.05*float64(matches)
		if score > bestScore {
			bestScore, best = score, candidate.title
		}
	}
	if best != "" {
		s.titleMu.Lock()
		if len(s.titles) >= 128 {
			clear(s.titles)
		}
		s.titles[key] = best
		s.titleMu.Unlock()
	}
	return best, nil
}

func (s *Store) NearbyPoints(ctx context.Context, q models.WikiQuery, layer string, origin models.MapPosition) ([]models.NearbyPoint, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if err := s.ready(); err != nil {
		return nil, err
	}
	names, err := s.pointNames()
	if err != nil {
		return nil, err
	}
	query := queryText(q)
	title, prefix := mapSubject(query, names)
	match := "p.title=?"
	if prefix {
		match = "p.title LIKE ?"
		title += "%"
	}
	if title == "" {
		for _, category := range categoryIntent {
			if category.pattern.MatchString(query) {
				match, title = category.filter, category.value
				break
			}
		}
	}
	if title == "" {
		title, err = s.semanticTitle(ctx, q, layer)
		if err != nil || title == "" {
			return nil, err
		}
	}
	if match == "p.title=?" {
		if categoryIntent[0].pattern.MatchString(query) {
			match += " AND p.event_kind='activated'"
		} else if categoryIntent[1].pattern.MatchString(query) {
			match += " AND p.event_kind='defeated'"
		}
	}
	rows, err := s.db.QueryContext(ctx, `SELECT p.point_id,coalesce(p.wiki_marker_id,''),p.title,coalesce(t.title,''),
 coalesce(m.description,''),coalesce(t.description,''),p.pixel_x,p.pixel_y,coalesce(p.event_flag,0),p.event_kind,coalesce(m.page_id,0),
 (p.pixel_x-?1)*(p.pixel_x-?1)+(p.pixel_y-?2)*(p.pixel_y-?2) AS dist
 FROM map_pixels p LEFT JOIN map_markers m ON m.layer=p.layer AND m.marker_id=p.wiki_marker_id
 LEFT JOIN map_pt t ON t.layer=m.layer AND t.marker_id=m.marker_id
 WHERE p.layer=?3 AND p.event_kind IS NOT NULL AND `+match+` ORDER BY dist,p.point_id`, origin.PixelX, origin.PixelY, layer, title)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var points []models.NearbyPoint
	for rows.Next() {
		var p models.NearbyPoint
		var pt, description string
		if err := rows.Scan(&p.ID, &p.Marker, &p.Title, &pt, &p.Description, &description, &p.PixelX, &p.PixelY, &p.Flag, &p.Event, &p.PageID, &p.Distance); err != nil {
			return nil, err
		}
		if q.Language == "pt" && pt == "" {
			p.Title = pointTranslations.Replace(p.Title)
		}
		if q.Language == "pt" && pt != "" {
			p.Title = pt
			if description != "" {
				p.Description = description
			}
		}
		p.Layer = layer
		p.Distance = math.Sqrt(p.Distance)
		points = append(points, p)
	}
	return points, rows.Err()
}
