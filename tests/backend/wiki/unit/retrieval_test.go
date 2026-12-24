package wiki_test

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/art-83/elden-guide-desktop/src/models"
	service "github.com/art-83/elden-guide-desktop/src/services/wiki"
)

type recorder struct {
	requests []models.WikiQuery
	stale    bool
	fail     bool
}

func (r *recorder) Search(ctx context.Context, q models.WikiQuery) (models.WikiResults, error) {
	r.requests = append(r.requests, q)
	if r.fail {
		return models.WikiResults{}, context.Canceled
	}
	n := len(r.requests)
	build := "same"
	if r.stale && n == 2 {
		build = "new"
	}
	return models.WikiResults{Mode: q.Mode, Build: build, Hits: []models.Evidence{{Section: fmt.Sprint(n)}, {Section: "common"}}}, nil
}

func TestAdaptiveRetrieval(t *testing.T) {
	r := &recorder{}
	retrieve := service.Retrieval{Index: r, Adaptive: true}
	q := models.WikiQuery{Language: "pt", Query: "Onde encontro A e onde encontro B e como uso C e qual item D?"}
	result, err := retrieve.Search(t.Context(), q)
	if err != nil || len(r.requests) != 3 || len(result.Hits) != 4 || result.Hits[1].QueryPart != "onde encontro B" || result.Hits[2].Section != "3" || r.requests[0].Mode != "adaptive" {
		t.Fatalf("%+v %+v %v", r.requests, result, err)
	}
	for _, mode := range []string{"hybrid", "lexical", "strict", "vector"} {
		r.requests = nil
		q.Mode = mode
		if _, err = retrieve.Search(t.Context(), q); err != nil || len(r.requests) != 1 || r.requests[0] != q {
			t.Fatal(mode, err)
		}
	}
	q.Mode = "adaptive"
	r.requests = nil
	r.stale = true
	if _, err = retrieve.Search(t.Context(), q); err == nil {
		t.Fatal("combined different wiki snapshots")
	}
	r.fail = true
	if _, err = retrieve.Search(t.Context(), q); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestPortugueseSuite(t *testing.T) {
	file, err := os.Open("testdata/portuguese.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	records, err := csv.NewReader(file).ReadAll()
	if err != nil || len(records) != 101 {
		t.Fatal(len(records), err)
	}
	split := map[string]string{}
	counts := map[string]int{}
	for _, row := range records[1:] {
		counts[row[0]+row[1]]++
		if row[3] == "-" {
			f := fakeWiki{hit: models.Evidence{Language: "pt", Section: "p1-s1", Content: row[2]}}
			r := service.VoiceEvidence{Retrieval: service.Search{Index: f}}
			result, err := r.Search(t.Context(), models.WikiQuery{Language: "pt", Query: row[2]})
			if err != nil || len(result.Hits) > 0 {
				t.Fatal(row, err)
			}
			continue
		}
		for _, target := range strings.Split(row[3], ";") {
			id, _, ok := strings.Cut(target, "-")
			if !ok || split[id] != "" && split[id] != row[0] {
				t.Fatal("invalid or overlapping target", row)
			}
			split[id] = row[0]
		}
	}
	for _, kind := range []string{"name", "noisy", "paraphrase", "multi", "unsupported"} {
		if counts["tune"+kind] != 8 || counts["holdout"+kind] != 12 {
			t.Fatal(kind, counts)
		}
	}
}

func TestEnglishKeepsDefaultRoute(t *testing.T) {
	rec := &recorder{}
	r := service.Retrieval{Index: rec, Adaptive: true}
	q := models.WikiQuery{Language: "en", Query: "Where is the lantern?"}
	if _, err := r.Search(t.Context(), q); err != nil || len(rec.requests) != 1 || rec.requests[0] != q {
		t.Fatal(err, rec.requests)
	}
}

func TestVoiceSkipsWikiForPersonalState(t *testing.T) {
	rec := &recorder{fail: true}
	v := service.VoiceEvidence{Retrieval: service.Search{Index: rec}}
	for _, q := range []string{"Qual meu nível?", "What is my character level?"} {
		r, err := v.Search(t.Context(), models.WikiQuery{Language: "pt", Query: q})
		if err != nil || len(r.Hits) != 0 || len(rec.requests) != 0 {
			t.Fatal(r, err, rec.requests)
		}
	}
}
