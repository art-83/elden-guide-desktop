package mcp_test

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/art-83/elden-guide-desktop/src/core/ai/history"
	"github.com/art-83/elden-guide-desktop/src/core/ai/mcp/tools/conversations"
	"github.com/art-83/elden-guide-desktop/src/models"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestConversationHistoryTools(t *testing.T) {
	db, err := history.Open(filepath.Join(t.TempDir(), "history.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var long []models.VoiceMessage
	for i := 1; i <= 45; i++ {
		long = append(long, models.VoiceMessage{Role: "user", Text: fmt.Sprint("line ", i)})
	}
	long[0].Text = strings.Repeat("filler ", 60) + "a Podridão Escarlate de Malenia " + strings.Repeat("tail ", 60)
	save := func(id string, lines ...models.VoiceMessage) {
		t.Helper()
		if err := db.Save(id, "codex", "2026-01-01T00:00:00Z", lines); err != nil {
			t.Fatal(err)
		}
	}
	save("long", long...)
	save("large", models.VoiceMessage{Role: "user", Text: strings.Repeat("é", 9000)}, models.VoiceMessage{Role: "assistant", Text: strings.Repeat("é", 9000)})
	for i := range 9 {
		save(fmt.Sprint("recent", i), models.VoiceMessage{Role: "user", Text: "Malenia"})
	}
	server := sdk.NewServer(&sdk.Implementation{Name: "test", Version: "1"}, nil)
	conversations.Register(server, nil)
	conversations.Register(server, db)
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
	call := func(name string, args map[string]any, out any) bool {
		t.Helper()
		r, err := cs.CallTool(t.Context(), &sdk.CallToolParams{Name: name, Arguments: args})
		if err != nil {
			t.Fatal(err)
		}
		if r.IsError {
			return false
		}
		if err = json.Unmarshal([]byte(r.Content[0].(*sdk.TextContent).Text), out); err != nil {
			t.Fatal(err)
		}
		return true
	}
	search := func(query string) []models.ConversationSummary {
		t.Helper()
		var out models.ConversationMatches
		if !call("search_conversations", map[string]any{"query": query}, &out) {
			t.Fatal("search failed: ", query)
		}
		return out.Conversations
	}
	if got := search(""); len(got) != 8 || got[0].ID != "recent8" || len(got[0].Excerpts) != 0 {
		t.Fatal(got)
	}
	got := search("a PODRIDAO da malenia")
	if len(got) != 8 || got[0].ID != "long" || got[1].ID != "recent8" {
		t.Fatal(got)
	}
	if e := got[0].Excerpts[0]; e.Number != 1 || !strings.Contains(e.Text, "Podridão Escarlate") || len(strings.Fields(e.Text)) > 41 || !strings.HasPrefix(e.Text, "…") {
		t.Fatal(e)
	}
	if got = search("radahn"); len(got) != 0 {
		t.Fatal(got)
	}
	read := func(id string, before int) models.ConversationPage {
		t.Helper()
		var out models.ConversationPage
		if !call("read_conversation", map[string]any{"id": id, "before": before}, &out) {
			t.Fatal("read failed: ", id)
		}
		return out
	}
	for _, want := range []struct{ before, first, last, next int }{{0, 26, 45, 26}, {26, 6, 25, 6}, {6, 1, 5, 0}} {
		page := read("long", want.before)
		if page.Total != 45 || page.Messages[0].Number != want.first || page.Messages[len(page.Messages)-1].Number != want.last || page.Before != want.next {
			t.Fatal(want, page)
		}
	}
	if page := read("large", 0); len(page.Messages) != 2 || len([]rune(page.Messages[0].Text)) != 1001 {
		t.Fatal(len(page.Messages))
	}
	for name, args := range map[string]map[string]any{"missing": {"id": "missing"}, "negative": {"id": "long", "before": -1}} {
		if call("read_conversation", args, &struct{}{}) {
			t.Error("accepted ", name)
		}
	}
	for _, query := range []string{"?!", strings.Repeat("a", 121)} {
		if call("search_conversations", map[string]any{"query": query}, &struct{}{}) {
			t.Error("accepted ", query)
		}
	}
}
