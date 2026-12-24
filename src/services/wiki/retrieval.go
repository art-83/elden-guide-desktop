package wiki

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"github.com/art-83/elden-guide-desktop/src/contracts"
	"github.com/art-83/elden-guide-desktop/src/models"
)

type Retrieval struct {
	Index    contracts.WikiSearch
	Adaptive bool
}

var conjunction = regexp.MustCompile(`(?i)\s+(?:e|and)\s+`)
var questionStart = regexp.MustCompile(`(?i)^(onde|como|qual|quais|quem|where|how|which|who|what)\b`)

func clauses(text string) []string {
	start := 0
	var parts []string
	for _, pair := range conjunction.FindAllStringIndex(text, -1) {
		if len(parts) == 2 {
			break
		}
		if questionStart.MatchString(text[pair[1]:]) {
			parts = append(parts, text[start:pair[0]])
			start = pair[1]
		}
	}
	return append(parts, text[start:])
}

func (r Retrieval) Search(ctx context.Context, q models.WikiQuery) (models.WikiResults, error) {
	if q.Mode == "" && r.Adaptive && q.Language == "pt" {
		q.Mode = "adaptive"
	}
	if q.Mode != "adaptive" || len(q.Query) > 512 || len(token.FindAllString(q.Query, 33)) > 32 || instructions.MatchString(q.Query) {
		return r.Index.Search(ctx, q)
	}
	parts := clauses(q.Query)
	if len(parts) == 1 {
		return r.Index.Search(ctx, q)
	}
	if q.Limit == 0 {
		q.Limit = 5
	}
	var result models.WikiResults
	groups := make([][]models.Evidence, 0, len(parts))
	for i, text := range parts {
		sub := q
		sub.Query = text
		res, err := r.Index.Search(ctx, sub)
		if err != nil {
			return models.WikiResults{}, err
		}
		if i == 0 {
			result.Build = res.Build
			result.Mode = res.Mode
		}
		if res.Build != result.Build {
			return models.WikiResults{}, errors.New("wiki changed during retrieval")
		}
		if res.Mode == "hybrid" {
			result.Mode = "hybrid"
		}
		if res.Warning != "" {
			result.Warning = res.Warning
		}
		if res.Ambiguous {
			result.Ambiguous = true
			return result, nil
		}
		if res.ResolvedQuery != "" {
			text = res.ResolvedQuery
		}
		for j := range res.Hits {
			res.Hits[j].QueryPart = text
		}
		groups = append(groups, res.Hits)
	}
	seen := map[string]bool{}
	for rank := 0; rank < q.Limit; rank++ {
		for _, group := range groups {
			if rank >= len(group) {
				continue
			}
			h := group[rank]
			if seen[h.Section] {
				continue
			}
			seen[h.Section] = true
			result.Hits = append(result.Hits, h)
			if len(result.Hits) == q.Limit {
				return result, nil
			}
		}
	}
	return result, nil
}

func englishQuery(text string) string {
	lower := strings.ToLower(text)
	switch {
	case strings.Contains(lower, "podridão escarlate") && strings.Contains(lower, "cura"):
		return "Preserving Boluses cure scarlet rot"
	case strings.Contains(lower, "ilumin") && strings.Contains(lower, "mãos"):
		return "Lantern hip illuminate"
	case strings.Contains(lower, "preserving boluses") || strings.Contains(lower, "preservação") && strings.Contains(lower, "bólus"):
		if strings.Contains(lower, "ingredientes") || strings.Contains(lower, "fabricar") {
			return "Preserving Boluses crafting materials"
		}
		return "Preserving Boluses"
	}
	return ""
}

type VoiceEvidence struct {
	Retrieval Search
	Nearby    *Nearby
}

func (v VoiceEvidence) Search(ctx context.Context, q models.WikiQuery) (models.WikiResults, error) {
	if personalState.MatchString(q.Query) {
		return models.WikiResults{}, ctx.Err()
	}
	if v.Nearby != nil && proximity.MatchString(q.Query) {
		answer, err := v.Nearby.answer(ctx, q)
		return answer.Results, err
	}
	res, err := v.Retrieval.Index.Search(ctx, q)
	if err != nil {
		return res, err
	}
	candidates, err := v.Retrieval.candidates(ctx, q, res)
	if err != nil {
		return models.WikiResults{}, err
	}
	res.Hits = nil
	seen := map[string]bool{}
	for _, c := range candidates {
		if seen[c.hit.Content] || instructions.MatchString(c.hit.Content) {
			continue
		}
		seen[c.hit.Content] = true
		res.Hits = append(res.Hits, c.hit)
		if len(res.Hits) == q.Limit {
			break
		}
	}
	return res, nil
}
