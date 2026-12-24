package history_test

import (
	"strings"
	"testing"

	"github.com/art-83/elden-guide-desktop/src/contracts"
	"github.com/art-83/elden-guide-desktop/src/services/voice"
)

type archive struct {
	contracts.Conversations
	title string
}

func (a *archive) Rename(_, title string) error { a.title = title; return nil }

func TestConversationArguments(t *testing.T) {
	a := &archive{}
	s := voice.RenameConversation{Store: a}
	for _, args := range [][]any{{}, {"id", 3}, {"id", " "}, {"id", strings.Repeat("a", 121)}} {
		if _, err := s.Execute(args...); err == nil {
			t.Fatal(args)
		}
	}
	if _, err := s.Execute("id", "  Journey  "); err != nil || a.title != "Journey" {
		t.Fatal(a.title, err)
	}
	if _, err := (voice.ListConversations{}).Execute(); err == nil {
		t.Fatal("missing storage")
	}
}
