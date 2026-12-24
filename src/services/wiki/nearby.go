package wiki

import (
	"context"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strings"
	"time"

	"github.com/art-83/elden-guide-desktop/src/contracts"
	"github.com/art-83/elden-guide-desktop/src/models"
)

type Nearby struct {
	Context  context.Context
	Reader   contracts.NearbyReader
	Snapshot contracts.SnapshotProvider
}

var proximity = regexp.MustCompile(`(?i)\b(nearest|closest|nearby|near me|mais pr[oó]xim[ao]s?|por perto|mais perto|perto de mim|nas proximidades|aqui perto)\b`)

func (s Nearby) Execute(args ...any) (any, error) {
	q, err := decode[models.WikiQuery](args)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(s.Context, 12*time.Second)
	defer cancel()
	return s.find(ctx, q)
}

func (s Nearby) find(ctx context.Context, q models.WikiQuery) (models.NearbyResult, error) {
	if len(q.Query) > 512 || strings.TrimSpace(q.Query) == "" || q.Language != "pt" && q.Language != "en" {
		return models.NearbyResult{}, errors.New("invalid nearby query")
	}
	local := func(pt, en string) string {
		if q.Language == "pt" {
			return pt
		}
		return en
	}
	state := s.Snapshot.Snapshot()
	var character *models.Character
	if !state.Unavailable {
		for i := range state.Characters {
			c := &state.Characters[i]
			if q.Slot != nil && c.Slot != *q.Slot {
				continue
			}
			if character != nil {
				return models.NearbyResult{Status: "select_slot", Message: local("Selecione um personagem.", "Select a character.")}, nil
			}
			character = c
		}
	}
	if character == nil {
		return models.NearbyResult{Status: "no_save", Message: local("Não há save disponível para esse personagem.", "No save available for this character.")}, nil
	}
	layer := locationLayer(character.Location.MapID)
	frame, err := s.Reader.MapFrame(ctx, layer)
	if err != nil {
		return models.NearbyResult{}, err
	}
	origin, ok := ProjectPosition(character.Location, layer, frame)
	if !ok {
		return models.NearbyResult{Status: "no_position", Message: local("Não há posição disponível neste mapa.", "Position unavailable on this map.")}, nil
	}
	points, err := s.Reader.NearbyPoints(ctx, q, layer, origin)
	if err != nil {
		return models.NearbyResult{}, err
	}
	unknown := false
	for _, p := range points {
		done, known := progress(character, p.Flag, 0)
		if !known {
			unknown = true
			continue
		}
		if done || instructions.MatchString(p.Title) || instructions.MatchString(p.Description) {
			continue
		}
		p.Completed = &done
		direction := int(math.Round(math.Atan2(p.PixelX-origin.PixelX, origin.PixelY-p.PixelY)*4/math.Pi)+8) % 8
		compass := strings.Fields(local("norte nordeste leste sudeste sul sudoeste oeste noroeste", "north northeast east southeast south southwest west northwest"))
		message := fmt.Sprintf(local("%s fica a %s da última posição salva, a cerca de %.0f pixels no mapa original (X %.0f, Y %.0f).", "%s is %s of the last saved position, about %.0f original map pixels away (X %.0f, Y %.0f)."), p.Title, compass[direction], p.Distance, p.PixelX, p.PixelY)
		switch p.Event {
		case "activated":
			message += local(" Graça ainda não ativada.", " Grace not yet activated.")
		case "defeated":
			message += local(" Chefe ainda não derrotado.", " Boss not yet defeated.")
		case "collected":
			message += local(" Coleta ainda não registrada.", " Pickup not yet recorded.")
		}
		if p.Description != "" {
			message += " " + excerpt(p.Description, 350)
		}
		if unknown {
			message += local(" Há pontos mais próximos sem progresso confirmado.", " Closer points have unknown progress.")
		}
		return models.NearbyResult{Status: "found", Message: message, Point: &p}, nil
	}
	if unknown {
		return models.NearbyResult{Status: "unknown", Message: local("Não consegui confirmar pelo save quais pontos ainda estão pendentes.", "I could not confirm remaining points from this save.")}, nil
	}
	return models.NearbyResult{Status: "no_match", Message: local("Não encontrei um ponto pendente confirmado nesta camada.", "No confirmed remaining point found on this layer.")}, nil
}

func (s Nearby) answer(ctx context.Context, q models.WikiQuery) (models.WikiAnswer, error) {
	result, err := s.find(ctx, q)
	if err != nil {
		return models.WikiAnswer{}, err
	}
	hit := models.Evidence{Language: q.Language, Reason: "map", Content: result.Message, Title: "Map"}
	if p := result.Point; p != nil {
		hit.Title, hit.PageID, hit.Source = p.Title, p.PageID, p.ID
	}
	answer := models.WikiAnswer{Status: result.Status, Statements: []string{result.Message}, Results: models.WikiResults{Mode: "map", Hits: []models.Evidence{hit}}, Nearby: &result}
	if result.Point != nil {
		answer.Status = "supported"
		answer.Citations = answer.Results.Hits
	}
	return answer, nil
}

func locationLayer(id string) string {
	if strings.HasPrefix(id, "m12_") {
		return "underground"
	}
	if strings.HasPrefix(id, "m11_05_") || strings.HasPrefix(id, "m19_00_") {
		return "ashen"
	}
	return "overland"
}
