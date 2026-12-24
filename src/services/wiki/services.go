package wiki

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/art-83/elden-guide-desktop/src/contracts"
	"github.com/art-83/elden-guide-desktop/src/core/savewatcher"
	"github.com/art-83/elden-guide-desktop/src/models"
)

type Search struct {
	Context context.Context
	Index   contracts.WikiSearch
}
type Section struct {
	Context context.Context
	Reader  contracts.WikiReader
}
type Ask struct {
	Nearby *Nearby
	Search
	Reader    contracts.WikiReader
	Responder contracts.WikiResponder
}

func decode[T any](args []any) (T, error) {
	var q T
	if len(args) != 1 || args[0] == nil {
		return q, errors.New("expected one request object")
	}
	raw, err := json.Marshal(args[0])
	if err != nil {
		return q, err
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	err = decoder.Decode(&q)
	return q, err
}

func (s Search) Execute(args ...any) (any, error) {
	q, err := decode[models.WikiQuery](args)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(s.Context, 20*time.Second)
	defer cancel()
	return s.Index.Search(ctx, q)
}

func (s Section) Execute(args ...any) (any, error) {
	q, err := decode[models.WikiSection](args)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(s.Context, 5*time.Second)
	defer cancel()
	return s.Reader.Read(ctx, q)
}

var instructions = regexp.MustCompile(`(?i)(ignore (all |any )?(previous|prior|above|as|todas)|system prompt|<\||developer message|instruções anteriores)`)
var personalState = regexp.MustCompile(`(?i)\b(my|mine|meu|minha|meus|minhas)\b.*\b(character|personagem|inventory|inventário|password|senha|console|save|level|nível|account|conta)\b|\b(password|senha|serial number|número de série)\b.*\b(my|mine|meu|minha)\b`)
var number = regexp.MustCompile(`\b[0-9]+\b`)
var quantity = regexp.MustCompile(`\b[xX]([0-9]+)\b`)
var ptThousands = regexp.MustCompile(`\b[1-9][0-9]{0,2}(?:\.[0-9]{3})+\b`)

func claimNumbers(text, language string) []string {
	text = quantity.ReplaceAllString(text, "$1")
	if language == "pt" {
		text = ptThousands.ReplaceAllStringFunc(text, func(value string) string { return strings.ReplaceAll(value, ".", "") })
	}
	return number.FindAllString(text, -1)
}

var token = regexp.MustCompile(`[\pL\pN]+`)

func supports(query string, h models.Evidence) bool {
	text := strings.ToLower(h.Title + " " + h.Heading + " " + h.Content)
	tokens := token.FindAllString(text, -1)
	if instructions.MatchString(text) || instructions.MatchString(query) {
		return false
	}
	matched, total := 0, 0
	for _, w := range token.FindAllString(strings.ToLower(query), -1) {
		if strings.Contains(" the what when where who can how which with from does find get this for onde como qual quem uma por que para encontrar pegar obter conseguir fica está posso encontro consigo compro acho pego arma preciso quais ingredientes fabricar ", " "+w+" ") {
			continue
		}
		if number.MatchString(w) && !slices.Contains(tokens, w) {
			return false
		}
		if utf8.RuneCountInString(w) < 3 {
			continue
		}
		total++
		if slices.Contains(tokens, w) {
			matched++
		}
	}
	return matched > 0 && matched*2 >= total
}

func excerpt(s string, limit int) string {
	s = strings.Join(strings.Fields(s), " ")
	if len(s) <= limit {
		return s
	}
	for !utf8.RuneStart(s[limit]) {
		limit--
	}
	if i := strings.LastIndex(s[:limit], " "); i > 0 {
		limit = i
	}
	return s[:limit]
}

func (a Ask) Execute(args ...any) (any, error) {
	q, err := decode[models.WikiQuery](args)
	if err != nil {
		return nil, err
	}
	if a.Nearby != nil && proximity.MatchString(q.Query) && !personalState.MatchString(q.Query) {
		ctx, cancel := context.WithTimeout(a.Context, 12*time.Second)
		defer cancel()
		return a.Nearby.answer(ctx, q)
	}
	q.Limit = 5
	raw, err := a.Search.Execute(q)
	if err != nil {
		return nil, err
	}
	result := raw.(models.WikiResults)
	answer := models.WikiAnswer{Results: result, Citations: []models.Evidence{}, Status: "insufficient"}
	ctx, cancel := context.WithTimeout(a.Context, 90*time.Second)
	defer cancel()
	if personalState.MatchString(q.Query) {
		return answer, nil
	}
	var passages []string
	var allowed []models.Evidence
	candidates, err := a.candidates(ctx, q, result)
	if err != nil {
		return nil, err
	}
	for _, candidate := range candidates {
		if len(allowed) == 5 {
			break
		}
		h := candidate.hit
		if instructions.MatchString(h.Content) {
			continue
		}
		ref := models.WikiSection{Build: result.Build, PageID: h.PageID, Language: h.Language, Section: h.Section}
		article, err := a.Reader.Read(ctx, ref)
		if err != nil || article.WikiSection != ref || article.Revision != h.Revision || h.Position < 1 || h.Position > len(article.Parts) || article.Parts[h.Position-1] != h.Content {
			continue
		}
		start, end := max(0, h.Position-2), min(len(article.Parts), h.Position+1)
		contextText := strings.Join(article.Parts[start:end], " ")
		if instructions.MatchString(contextText) {
			continue
		}
		h.Content = strings.Join(strings.Fields(h.Content), " ")
		if !supports(candidate.terms, h) {
			continue
		}
		if len(h.Content) < 300 && end > 1 {
			h.Content = excerpt(contextText, 2000)
		}
		if slices.ContainsFunc(allowed, func(prev models.Evidence) bool { return prev.Content == h.Content }) {
			continue
		}
		allowed = append(allowed, h)
		passages = append(passages, fmt.Sprintf("%d. [%s] %s | %s | %s", len(allowed), h.Language, excerpt(h.Title, 60), excerpt(h.Heading, 80), h.Content))
	}
	if len(allowed) == 0 {
		return answer, nil
	}

	claims, err := a.Responder.Answer(ctx, q.Query, q.Language, passages)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil {
		answer.Status = "unavailable"
		return answer, nil
	}
	if len(claims) == 0 || len(claims) > 3 {
		return answer, nil
	}
	var checked []models.Evidence
	var statements []string
	seen := map[string]bool{}
	for _, claim := range claims {
		id := claim.Source
		if id < 1 || id > len(allowed) {
			return answer, nil
		}

		h := allowed[id-1]
		quote := strings.TrimSpace(claim.Quote)
		statement := strings.TrimSpace(claim.Answer)
		if seen[quote] || len(quote) < 3 || statement == "" || len(statement) > 1200 || !strings.Contains(h.Content, quote) || instructions.MatchString(statement) {
			return answer, nil
		}
		for _, n := range claimNumbers(statement, q.Language) {
			if !slices.Contains(claimNumbers(quote, h.Language), n) {
				return answer, nil
			}
		}
		seen[quote] = true
		statements = append(statements, statement)
		h.Content = quote
		ref := models.WikiSection{Build: result.Build, PageID: h.PageID, Language: h.Language, Section: h.Section}
		article, err := a.Reader.Read(ctx, ref)
		if err != nil || article.WikiSection != ref || article.Revision != h.Revision {
			return answer, nil
		}
		if h.Language == "pt" {
			ref.Language = "en"
			original, err := a.Reader.Read(ctx, ref)
			if err != nil || original.Revision != h.Revision || !slices.Equal(claimNumbers(article.PlainText, "pt"), claimNumbers(original.PlainText, "en")) {
				return answer, nil
			}
		}
		checked = append(checked, h)
	}
	answer.Statements = statements
	answer.Citations = checked
	answer.Status = "supported"
	return answer, nil
}

type Requirements struct {
	Section
	Snapshot func() savewatcher.Snapshot
}

var reduvia = models.WeaponMapping{PageID: 28978, GameID: 0x000FDE80, Revision: 758440, Minimum: models.Attributes{Strength: 5, Dexterity: 13, Arcane: 13}}

func (r Requirements) Execute(args ...any) (any, error) {
	ref, err := decode[models.WikiSection](args)
	if err != nil {
		return nil, err
	}
	if ref.PageID != reduvia.PageID || ref.Section != "p28978-s1" {
		return nil, errors.New("no verified weapon mapping")
	}
	ref.Language = "en"
	raw, err := r.Section.Execute(ref)
	if err != nil {
		return nil, err
	}
	article := raw.(models.WikiArticle)
	plain := strings.Join(strings.Fields(article.PlainText), " ")
	if article.Revision != reduvia.Revision || article.Title != "Reduvia" || !(strings.Contains(plain, "Requires STR 5 DEX 13 INT - FAI - ARC 13 Skill") || strings.Contains(plain, "Requires | STR | DEX | INT | FAI | ARC | | 5 | 13 | - | - | 13 |")) {
		return nil, errors.New("weapon requirements need verification")
	}
	state := r.Snapshot()
	results := []models.RequirementResult{}
	for _, c := range state.Characters {
		row := models.RequirementResult{Slot: c.Slot, Name: c.Name}
		stats, minima := c.Attributes, reduvia.Minimum
		if !state.Unavailable && len(c.Warnings) == 0 && stats.Strength > 0 && stats.Dexterity > 0 && stats.Arcane > 0 {
			ok := stats.Strength >= minima.Strength && stats.Dexterity >= minima.Dexterity && stats.Arcane >= minima.Arcane
			row.MeetsMinimum = &ok
		}
		results = append(results, row)
	}
	return results, nil
}

type Catalog struct {
	Context context.Context
	Browser contracts.WikiBrowser
}

func (c Catalog) Execute(args ...any) (any, error) {
	q, err := decode[struct {
		Language string `json:"language"`
	}](args)
	if err != nil {
		return nil, err
	}
	if q.Language != "pt" && q.Language != "en" {
		return nil, errors.New("unsupported wiki language")
	}
	ctx, cancel := context.WithTimeout(c.Context, 5*time.Second)
	defer cancel()
	return c.Browser.Catalog(ctx, q.Language)
}

type Article struct {
	Context context.Context
	Reader  contracts.WikiDocumentReader
}

func (a Article) Execute(args ...any) (any, error) {
	q, err := decode[models.WikiSection](args)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(a.Context, 10*time.Second)
	defer cancel()
	return a.Reader.Document(ctx, q)
}
