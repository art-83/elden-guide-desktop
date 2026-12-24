package wiki

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/art-83/elden-guide-desktop/src/contracts"
	"github.com/art-83/elden-guide-desktop/src/models"
)

func LookupPassages(ctx context.Context, index contracts.WikiSearch, lang, query string) (models.PassageResult, models.WikiResults, error) {
	shared := models.PassageResult{Passages: []models.WikiPassage{}}
	query = strings.TrimSpace(query)
	if index == nil || query == "" || len(query) > 512 || lang != "pt" && lang != "en" {
		return shared, models.WikiResults{}, errors.New("invalid wiki request")
	}
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	local, err := index.Search(ctx, models.WikiQuery{Query: query, Language: lang, Limit: 4})
	if err != nil {
		return shared, models.WikiResults{}, errors.New("local wiki lookup unavailable")
	}
	if local.Ambiguous {
		shared.Ambiguous = true
		return shared, local, nil
	}
	for _, hit := range local.Hits[:min(4, len(local.Hits))] {
		passage := models.WikiPassage{Title: hit.Title, Heading: hit.Heading, Section: hit.Section, Text: hit.Content}
		if hit.Revision > 0 && strings.HasPrefix(hit.Source, "https://eldenring.wiki.fextralife.com/") {
			passage.Source, passage.Revision = hit.Source, hit.Revision
		}
		shared.Passages = append(shared.Passages, passage)
	}
	return shared, local, nil
}
