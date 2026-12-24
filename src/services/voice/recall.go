package voice

import (
	"errors"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/art-83/elden-guide-desktop/src/contracts"
	"github.com/art-83/elden-guide-desktop/src/models"
	"golang.org/x/text/unicode/norm"
)

const (
	recallLimit    = 8
	recallExcerpts = 2
	excerptWords   = 40
	pageMessages   = 20
	pageBytes      = 6000
	messageRunes   = 1000
)

// SearchConversations finds past calls by topic. An empty query lists the latest ones.
type SearchConversations struct{ Store contracts.Conversations }

// RecallConversation reads one past call in pages, starting with its latest messages.
type RecallConversation struct{ Store contracts.Conversations }

func (s SearchConversations) Execute(args ...any) (any, error) {
	p, err := arguments(s.Store, args, 1)
	if err != nil {
		return nil, err
	}
	list, err := s.Store.List()
	if err != nil {
		return nil, err
	}
	words := terms(p[0])
	if p[0] != "" && len(words) == 0 {
		return nil, errors.New("invalid conversation query")
	}
	type match struct {
		summary models.ConversationSummary
		score   int
	}
	var matches []match
	for _, c := range list {
		m := match{summary: models.ConversationSummary{ID: c.ID, Title: c.Title, Updated: c.Updated, Count: c.Count}}
		if len(words) > 0 {
			lines, err := s.Store.Read(c.ID)
			if err != nil {
				return nil, err
			}
			if m.score = rank(c.Title, lines, words, &m.summary); m.score == 0 {
				continue
			}
		}
		matches = append(matches, m)
	}
	// Equal scores keep the newest conversation first.
	slices.SortStableFunc(matches, func(a, b match) int { return b.score - a.score })
	out := models.ConversationMatches{Conversations: []models.ConversationSummary{}}
	for _, m := range matches[:min(len(matches), recallLimit)] {
		out.Conversations = append(out.Conversations, m.summary)
	}
	return out, nil
}

func (s RecallConversation) Execute(args ...any) (any, error) {
	if len(args) != 2 {
		return nil, errors.New("invalid conversation arguments")
	}
	before, ok := args[1].(int)
	if !ok || before < 0 {
		return nil, errors.New("invalid conversation position")
	}
	p, err := arguments(s.Store, args[:1], 1)
	if err != nil {
		return nil, err
	}
	lines, err := s.Store.Read(p[0])
	if err != nil {
		return nil, err
	}
	if len(lines) == 0 {
		return nil, errors.New("conversation not found")
	}
	end := len(lines)
	if before > 0 {
		end = min(end, before-1)
	}
	page := models.ConversationPage{ID: p[0], Total: len(lines), Messages: []models.RecalledMessage{}}
	size := 0
	for i := end - 1; i >= 0 && len(page.Messages) < pageMessages; i-- {
		text := lines[i].Text
		if utf8.RuneCountInString(text) > messageRunes {
			text = string([]rune(text)[:messageRunes]) + "…"
		}
		if size += len(text); size > pageBytes && len(page.Messages) > 0 {
			break
		}
		page.Messages = append(page.Messages, models.RecalledMessage{Number: i + 1, Role: lines[i].Role, Text: text, Started: lines[i].Started})
	}
	slices.Reverse(page.Messages)
	if len(page.Messages) > 0 && page.Messages[0].Number > 1 {
		page.Before = page.Messages[0].Number
	}
	return page, nil
}

func rank(title string, lines []models.TranscriptLine, words []string, summary *models.ConversationSummary) int {
	found := map[string]bool{}
	count := func(text string) int {
		n := 0
		text = plain(text)
		for _, w := range words {
			if strings.Contains(text, w) {
				found[w] = true
				n++
			}
		}
		return n
	}
	count(title)
	type hit struct{ line, score int }
	var hits []hit
	for i, line := range lines {
		if n := count(line.Text); n > 0 {
			hits = append(hits, hit{i, n})
		}
	}
	slices.SortStableFunc(hits, func(a, b hit) int { return b.score - a.score })
	for _, h := range hits[:min(len(hits), recallExcerpts)] {
		summary.Excerpts = append(summary.Excerpts, models.RecalledMessage{Number: h.line + 1, Role: lines[h.line].Role, Text: excerpt(lines[h.line].Text, words), Started: lines[h.line].Started})
	}
	return len(found)
}

func excerpt(text string, words []string) string {
	fields := strings.Fields(text)
	first := max(0, slices.IndexFunc(fields, func(f string) bool {
		f = plain(f)
		return slices.ContainsFunc(words, func(w string) bool { return strings.Contains(f, w) })
	})-excerptWords/4)
	last := min(len(fields), first+excerptWords)
	out := []rune(strings.Join(fields[first:last], " "))
	short := string(out[:min(len(out), messageRunes)])
	if first > 0 {
		short = "…" + short
	}
	if last < len(fields) || len(out) > messageRunes {
		short += "…"
	}
	return short
}

// terms drops short words such as articles unless the query has nothing else.
func terms(query string) []string {
	all := strings.FieldsFunc(plain(query), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	slices.Sort(all)
	all = slices.Compact(all)
	long := slices.DeleteFunc(slices.Clone(all), func(w string) bool { return utf8.RuneCountInString(w) < 3 })
	if len(long) > 0 {
		return long
	}
	return all
}

func plain(text string) string {
	return strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		return unicode.ToLower(r)
	}, norm.NFD.String(text))
}
