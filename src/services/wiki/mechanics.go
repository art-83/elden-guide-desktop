package wiki

import (
	"context"
	"regexp"
	"slices"
	"strings"

	"github.com/art-83/elden-guide-desktop/src/models"
)

var powerStance = regexp.MustCompile(`(?i)\b(power[ -]?(in)?stance|dual[ -]?wield(ing)?)\b`)

type candidate struct {
	hit   models.Evidence
	terms string
}

func mechanicQueries(question string) []string {
	if !powerStance.MatchString(question) {
		return nil
	}
	normalized := powerStance.ReplaceAllString(strings.ToLower(question), "powerstance")
	var keywords []string
	for _, word := range token.FindAllString(normalized, -1) {
		if strings.Contains(" quero fazer da de do um uma com e ou que consegue dar tem alguma algum qual arma armas posso usar para como em na no a o as os is it there any can i use with and or the an weapon weapons that to how do which what ", " "+word+" ") {
			continue
		}
		if !slices.Contains(keywords, word) {
			keywords = append(keywords, word)
		}
	}
	queries := []string{strings.Join(keywords, " ")}
	if slices.Contains(keywords, "parry") {
		if len(keywords) > 2 {
			queries = append(queries, "powerstance parry")
		}
		queries = append(queries, "parry priority left")
	}
	return queries
}

func (a Search) candidates(ctx context.Context, q models.WikiQuery, result models.WikiResults) ([]candidate, error) {
	var candidates []candidate
	seen := map[string]bool{}
	if result.Ambiguous || instructions.MatchString(q.Query) {
		return nil, nil
	}
	if result.ResolvedQuery != "" {
		q.Query = result.ResolvedQuery
	}
	queries := mechanicQueries(q.Query)
	if q.Language == "pt" && len(queries) == 0 {
		if en := englishQuery(q.Query); en != "" {
			queries = append(queries, en)
		}
	}
	for _, terms := range queries {
		if terms == "powerstance parry" && len(candidates) > 0 {
			continue
		}
		sub := models.WikiQuery{Query: terms, Language: "en", Category: q.Category, Mode: "strict", Limit: 3}
		matches, err := a.Index.Search(ctx, sub)
		if err != nil {
			return nil, err
		}
		if matches.Build != result.Build {
			continue
		}
		for _, h := range matches.Hits {
			if h.Language != "en" || seen[h.Section] || !supports(terms, h) {
				continue
			}
			seen[h.Section] = true
			candidates = append(candidates, candidate{h, terms})
			break
		}
	}
	for _, h := range result.Hits {
		if h.Language == q.Language && !seen[h.Section] {
			text := q.Query
			if h.QueryPart != "" {
				text = h.QueryPart
			}
			seen[h.Section] = true
			candidates = append(candidates, candidate{h, text})
		}
	}
	return candidates, nil
}
