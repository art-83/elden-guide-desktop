package wiki

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/art-83/elden-guide-desktop/src/models"
	"golang.org/x/text/unicode/norm"
)

var categoryPattern = regexp.MustCompile("^[a-z0-9-]+(/[a-z0-9-]+)*$")

const fields = `SELECT c.chunk_id,c.page_id,c.section_id,p.revision_id,c.language,c.position,t.title,s.title,c.content,p.source_url,t.path
FROM chunks c JOIN pages p USING(page_id) JOIN page_translations t USING(page_id,language)
JOIN sections s USING(page_id,language,section_id) `

func words(text string) []string {
	plain := strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return ' '
	}, norm.NFD.String(text))
	return strings.Fields(plain)
}

func terms(tokens []string) []string {
	var out []string
	for _, w := range tokens {
		if strings.Contains(" a an are as at by can do does for from how i in is it of on or the to what when where which who with get find my and that this me you da de do dos das a o e eu os as um uma em que qual onde como no na nos nas para com por pegar encontrar consigo obter fica se ao ", " "+w+" ") {
			continue
		}
		if !slices.Contains(out, w) {
			out = append(out, w)
		}
	}
	return out
}

func (s *Store) entities(tokens []string) []int {
	var ids []int
	for len(tokens) > 0 && len(ids) < 8 {
		size := min(12, len(tokens))
		for ; size > 0; size-- {
			name := strings.Join(tokens[:size], " ")
			if matches := s.names[name]; len(matches) > 0 && (size > 1 || len(terms(tokens[:1])) > 0) {
				for _, id := range matches {
					if !slices.Contains(ids, id) {
						ids = append(ids, id)
					}
				}
				break
			}
		}
		tokens = tokens[max(1, size):]
	}
	return ids[:min(len(ids), 8)]
}

func (s *Store) fetch(ctx context.Context, q models.WikiQuery, join, where, order string, args ...any) ([]models.Evidence, error) {
	filter := "c.language=? AND t.path NOT LIKE '%wiki-drafts/%' AND t.path LIKE ? AND "
	path := "%"
	if q.Category != "" {
		path = q.Category + "/%"
	}
	rows, err := s.db.QueryContext(ctx, fields+join+" WHERE "+filter+where+" ORDER BY "+order, append([]any{q.Language, path}, args...)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var hits []models.Evidence
	for rows.Next() {
		var h models.Evidence
		if err = rows.Scan(&h.ID, &h.PageID, &h.Section, &h.Revision, &h.Language, &h.Position, &h.Title, &h.Heading, &h.Content, &h.Source, &h.Path); err != nil {
			return nil, err
		}
		hits = append(hits, h)
	}
	return hits, rows.Err()
}

func intent(query string, h models.Evidence) float64 {
	heading := " " + strings.Join(words(h.Heading), " ") + " "
	match := func(s, list string) bool {
		for _, w := range strings.Fields(list) {
			if strings.Contains(s, " "+w+" ") {
				return true
			}
		}
		return false
	}
	switch {
	case match(query, "requirements required stats requisitos atributos equipar wield"):
		if strings.HasSuffix(h.Section, "-s1") {
			return 2
		}
	case match(query, "strategy defeat beat derrotar estrategia"):
		if match(heading, "strategy guide estrategia guia") {
			return 2
		}
	case match(query, "where locate obtain find get onde localizar encontrar pegar obter location conseguir"):
		if match(heading, "where location locations onde localizacao localizacoes obter") {
			return 2
		}
	}
	if strings.HasSuffix(h.Section, "-s1") {
		return 1
	}
	return 0
}

func queryText(q models.WikiQuery) string { return " " + strings.Join(words(q.Query), " ") + " " }

func (s *Store) page(ctx context.Context, q models.WikiQuery, id int, anchor string) ([]models.Evidence, error) {
	cond := "c.page_id=? AND c.position=(SELECT min(position) FROM chunks x WHERE x.page_id=c.page_id AND x.language=c.language AND x.section_id=c.section_id)"
	args := []any{id}
	if anchor != "" {
		cond += " AND c.section_id=?"
		args = append(args, anchor)
	}
	hits, err := s.fetch(ctx, q, "", cond, "s.position LIMIT 50", args...)
	if len(hits) > 1 {
		query := queryText(q)
		priorities := make(map[int]float64, len(hits))
		for _, h := range hits {
			priorities[h.ID] = intent(query, h)
		}
		slices.SortStableFunc(hits, func(a, b models.Evidence) int { return int(priorities[b.ID] - priorities[a.ID]) })
	}
	return hits, err
}

func (s *Store) lexical(ctx context.Context, q models.WikiQuery, tokens []string) ([]models.Evidence, error) {
	var hits, extra []models.Evidence
	if q.Mode != "strict" {
		for _, id := range s.entities(tokens) {
			list, err := s.page(ctx, q, id, "")
			if q.Mode == "adaptive" && len(list) > 1 {
				kind := requestIntent(tokens)
				if kind != "" {
					relevant := make(map[int]bool, len(list))
					for _, h := range list {
						relevant[h.ID] = relevantHeading(kind, h)
					}
					slices.SortStableFunc(list, func(a, b models.Evidence) int {
						if relevant[a.ID] == relevant[b.ID] {
							return 0
						}
						if relevant[a.ID] {
							return -1
						}
						return 1
					})
				}
			}
			if err != nil {
				return nil, err
			}
			if len(list) > 0 {
				hits = append(hits, list[0])
				extra = append(extra, list[1:min(3, len(list))]...)
			}
		}
		hits = append(hits, extra...)
		tokens = terms(tokens)
	}
	for len(tokens) > 0 {
		quoted := make([]string, len(tokens))
		for i, t := range tokens {
			quoted[i] = `"` + t + `"`
		}
		rows, err := s.fetch(ctx, q, "JOIN chunks_fts ON chunks_fts.rowid=c.chunk_id", "chunks_fts MATCH ?", "bm25(chunks_fts,6,3,1),c.chunk_id LIMIT 90", strings.Join(quoted, " AND "))
		if err != nil {
			return nil, err
		}
		hits = append(hits, rows...)
		if q.Mode == "strict" || len(hits) >= 5 || len(tokens) == 1 {
			break
		}
		shortest := 0
		for i, w := range tokens {
			if len(w) < len(tokens[shortest]) {
				shortest = i
			}
		}
		tokens = slices.Delete(tokens, shortest, shortest+1)
	}
	return hits, nil
}

// semanticBudget leaves time for text results while the encoder loads.
func semanticBudget(ctx context.Context) (context.Context, context.CancelFunc) {
	if deadline, ok := ctx.Deadline(); ok {
		return context.WithTimeout(ctx, time.Until(deadline)/2)
	}
	return context.WithCancel(ctx)
}

func (s *Store) semantic(ctx context.Context, q models.WikiQuery) ([]models.Evidence, error) {
	if s.vector == nil {
		return nil, errors.New("missing encoder")
	}
	if s.unindexed {
		return nil, errors.New("wiki has no vectors")
	}
	list, err := s.vector.Nearest(ctx, q, s.build)
	if err != nil || len(list) == 0 {
		return nil, err
	}
	scores := map[int]float64{}
	var ids []any
	for _, v := range list {
		ids = append(ids, v.ID)
		scores[v.ID] = v.Score
	}
	hits, err := s.fetch(ctx, q, "", "c.chunk_id IN (?"+strings.Repeat(",?", len(ids)-1)+")", "c.chunk_id", ids...)
	if err != nil {
		return nil, err
	}
	for i := range hits {
		hits[i].Score = scores[hits[i].ID]
	}
	slices.SortStableFunc(hits, compare)
	return hits, nil
}

func compare(a, b models.Evidence) int {
	if a.Score > b.Score {
		return -1
	}
	if a.Score < b.Score {
		return 1
	}
	if a.PageID != b.PageID {
		return a.PageID - b.PageID
	}
	return a.ID - b.ID
}

func fuse(q models.WikiQuery, lex, vec []models.Evidence) []models.Evidence {
	merged := map[string]models.Evidence{}
	for i, list := range [][]models.Evidence{lex, vec} {
		seen := map[string]bool{}
		for _, h := range list {
			if seen[h.Section] {
				continue
			}
			seen[h.Section] = true
			h.Reason = []string{"lexical", "vector"}[i]
			h.Score = 1 / float64(60+len(seen))
			if prev, ok := merged[h.Section]; ok {
				prev.Score += h.Score
				prev.Reason = "lexical + vector"
				h = prev
			}
			merged[h.Section] = h
			if len(seen) == 30 {
				break
			}
		}
	}
	var ranked []models.Evidence
	var query string
	var keywords []string
	if q.Rerank {
		query = queryText(q)
		keywords = terms(words(query))
	}
	for _, h := range merged {
		if q.Rerank {
			h.Score += intent(query, h) * 0.003
			title := strings.ToLower(h.Title)
			for _, term := range keywords {
				if strings.Contains(title, term) {
					h.Score += 0.002
				}
			}
		}
		ranked = append(ranked, h)
	}
	slices.SortFunc(ranked, compare)
	return ranked
}

func (s *Store) expand(ctx context.Context, q models.WikiQuery, hits []models.Evidence) ([]models.Evidence, error) {
	seen := map[int]bool{}
	sources := hits[:min(3, len(hits))]
	for _, h := range sources {
		seen[h.PageID] = true
	}
	var extra []models.Evidence
	for _, h := range sources {
		rows, err := s.db.QueryContext(ctx, `SELECT DISTINCT r.target_page_id,coalesce(r.target_section_id,''),t.title FROM page_references r
 JOIN page_translations t ON t.page_id=r.target_page_id AND t.language=r.language
 WHERE r.language=? AND r.source_page_id=? AND r.source_section_id=? ORDER BY r.target_section_id IS NULL,r.target_page_id LIMIT 21`, q.Language, h.PageID, h.Section)
		if err != nil {
			return nil, err
		}
		links, err := readLinks(rows)
		if err != nil {
			return nil, err
		}
		for _, l := range links {
			if len(extra) >= 5 {
				break
			}
			if seen[l.PageID] || len(links) > 20 && l.Section == "" {
				continue
			}
			seen[l.PageID] = true
			found, err := s.page(ctx, q, l.PageID, l.Section)
			if err != nil {
				return nil, err
			}
			if len(found) > 0 {
				e := found[0]
				e.Reason = "via " + h.Section
				extra = append(extra, e)
			}
		}
	}
	return append(append(slices.Clone(sources), extra...), hits[len(sources):]...), nil
}

func (s *Store) Search(ctx context.Context, q models.WikiQuery) (models.WikiResults, error) {
	var result models.WikiResults
	if q.Mode == "" {
		q.Mode = "hybrid"
	}
	if q.Limit == 0 {
		q.Limit = 5
	}
	if len(q.Query) > 512 {
		return result, errors.New("wiki query too long")
	}
	tokens := words(q.Query)
	if !validLang(q.Language) || len(tokens) == 0 || len(tokens) > 32 || q.Limit < 1 || q.Limit > 20 || len(q.Category) > 120 || q.Category != "" && !categoryPattern.MatchString(q.Category) {
		return result, errors.New("invalid wiki query, language, category or limit")
	}
	if !slices.Contains([]string{"strict", "lexical", "vector", "hybrid", "adaptive"}, q.Mode) {
		return result, fmt.Errorf("unknown retrieval mode %q", q.Mode)
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if err := s.ready(); err != nil {
		return result, err
	}
	result = models.WikiResults{Build: s.build, Mode: q.Mode, Hits: []models.Evidence{}}
	var lex, vec []models.Evidence
	var err error
	if q.Mode == "adaptive" {
		if len(s.entities(tokens)) == 0 {
			corrected, ambiguous := s.resolve(tokens)
			if ambiguous {
				result.Ambiguous = true
				return result, nil
			}
			if !slices.Equal(corrected, tokens) {
				tokens = corrected
				q.Query = strings.Join(tokens, " ")
				result.ResolvedQuery = q.Query
			}
		}
		lex, err = s.lexical(ctx, q, slices.Clone(tokens))
		if err != nil {
			return result, err
		}
		ids := s.entities(tokens)
		result.Mode = "hybrid"
		if len(ids) == 1 && len(lex) > 0 && lex[0].PageID == ids[0] && relevantHeading(requestIntent(tokens), lex[0]) && !containsAny(tokens, "e and ou or") {
			result.Mode = "lexical"
		}
	}
	if result.Mode == "vector" || result.Mode == "hybrid" {
		limited, stop := semanticBudget(ctx)
		vec, err = s.semantic(limited, q)
		slow := limited.Err() != nil
		stop()
		if ctx.Err() != nil {
			return result, ctx.Err()
		}
		if err != nil {
			result.Mode = "lexical"
			result.Warning = "Vector search unavailable. Run make rag-install and make wiki-embed. Showing text results."
			if slow {
				result.Warning = "Vector search is still loading. Showing text results."
			}
		}
	}
	if result.Mode != "vector" && q.Mode != "adaptive" {
		lex, err = s.lexical(ctx, q, tokens)
		if err != nil {
			return result, err
		}
	}
	if q.Mode == "adaptive" && requestIntent(tokens) == "" {
		q.Rerank = true
	}
	hits := fuse(q, lex, vec)
	if q.Mode == "adaptive" {
		ids := s.entities(tokens)
		kind := requestIntent(tokens)
		for i, h := range hits {
			if kind != "" && slices.Contains(ids, h.PageID) {
				hits[i].Score += 0.020
				if relevantHeading(kind, h) {
					hits[i].Score += 0.025
				}
			}
		}
		slices.SortFunc(hits, compare)
	}
	if q.Expand && q.Limit > 3 {
		hits, err = s.expand(ctx, q, hits)
		if err != nil {
			return result, err
		}
	}
	seen := map[string]bool{}
	counts := map[int]int{}
	for _, h := range hits {
		if seen[h.Section] || counts[h.PageID] >= 3 {
			continue
		}
		counts[h.PageID]++
		seen[h.Section] = true
		result.Hits = append(result.Hits, h)
		if len(result.Hits) == q.Limit {
			break
		}
	}
	return result, nil
}
