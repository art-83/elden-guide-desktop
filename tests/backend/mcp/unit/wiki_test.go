package mcp_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	tools "github.com/art-83/elden-guide-desktop/src/core/ai/mcp/tools/wiki"
	"github.com/art-83/elden-guide-desktop/src/models"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

type localWiki struct{}

func (localWiki) Search(ctx context.Context, q models.WikiQuery) (models.WikiResults, error) {
	deadline, ok := ctx.Deadline()
	if !ok || time.Until(deadline) > 4*time.Second || q.Limit != 4 {
		panic("lookup must be bounded")
	}
	r := models.WikiResults{Build: "private", Ambiguous: q.Query == "ambiguous"}
	for range 6 {
		r.Hits = append(r.Hits, models.Evidence{Title: "Cave", Content: q.Language, Path: "private", Source: "private", Heading: "Route", Section: "s1"})
	}
	r.Hits[0].Source = "https://eldenring.wiki.fextralife.com/Cave"
	r.Hits[0].Revision = 12
	return r, nil
}

func TestWikiSearchSharesOnlySelectedPassages(t *testing.T) {
	server := sdk.NewServer(&sdk.Implementation{Name: "test", Version: "1"}, nil)
	tools.Register(server, localWiki{})
	a, b := sdk.NewInMemoryTransports()
	ss, err := server.Connect(t.Context(), a, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ss.Close()
	cs, err := sdk.NewClient(&sdk.Implementation{Name: "test", Version: "1"}, nil).Connect(t.Context(), b, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()
	for _, tc := range []struct {
		query, lang, want string
		fail              bool
	}{{"cave", "", "pt", false}, {"cave", "en", "en", false}, {"ambiguous", "", "", false}, {"", "pt", "", true}, {"cave", "xx", "", true}, {strings.Repeat("a", 513), "", "", true}} {
		r, err := cs.CallTool(t.Context(), &sdk.CallToolParams{Name: "wiki_search", Arguments: map[string]string{"query": tc.query, "language": tc.lang}})
		if err != nil || r.IsError != tc.fail {
			t.Fatal(r, err)
		}
		if tc.fail {
			continue
		}
		raw := r.Content[0].(*sdk.TextContent).Text
		var out models.PassageResult
		if strings.Contains(raw, "private") || json.Unmarshal([]byte(raw), &out) != nil {
			t.Fatal(raw)
		}
		if tc.query == "ambiguous" {
			if !out.Ambiguous || len(out.Passages) != 0 {
				t.Fatal(raw)
			}
		} else if len(out.Passages) != 4 || out.Passages[0].Text != tc.want || out.Passages[0].Revision != 12 || out.Passages[0].Source != "https://eldenring.wiki.fextralife.com/Cave" || out.Passages[1].Source != "" {
			t.Fatal(raw)
		}
	}
}
