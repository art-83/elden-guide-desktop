package wiki_test

import (
	"context"
	"strings"
	"testing"

	"github.com/art-83/elden-guide-desktop/src/models"
	service "github.com/art-83/elden-guide-desktop/src/services/wiki"
)

type nearbySource struct{ atlasSource }

func (s nearbySource) MapFrame(context.Context, string) (*models.MapFrame, error) { return nil, nil }
func (s nearbySource) NearbyPoints(context.Context, models.WikiQuery, string, models.MapPosition) ([]models.NearbyPoint, error) {
	return []models.NearbyPoint{{ID: "done", Flag: 1}, {ID: "unknown"}, {ID: "left", Title: "Smithing Stone", Flag: 2, PixelX: 4500, PixelY: 4100, Distance: 500}}, nil
}
func TestNearbyChatAndVoiceUseOnlyConfirmedRemainingPoints(t *testing.T) {
	s := &nearbySource{}
	c := models.Character{Name: "Private", Slot: 0, Location: models.SavedLocation{MapID: "m60_42_36_00"}, EventFlags: &models.EventFlags{Check: func(id uint32) (bool, bool) { return id == 1, true }}}
	s.state.Characters = []models.Character{c}
	n := &service.Nearby{Context: t.Context(), Snapshot: s, Reader: s}
	a := service.Ask{Search: service.Search{Context: t.Context()}, Nearby: n}
	q := models.WikiQuery{Language: "pt", Query: "Qual a pedra de forja mais próxima?"}
	out, err := a.Execute(q)
	if err != nil {
		t.Fatal(err)
	}
	answer := out.(models.WikiAnswer)
	if answer.Status != "supported" || answer.Nearby.Point.ID != "left" || !strings.Contains(answer.Statements[0], "sem progresso") || strings.Contains(answer.Statements[0], "Private") {
		t.Fatal(answer)
	}
	voice := service.VoiceEvidence{Nearby: n}
	res, err := voice.Search(t.Context(), q)
	if err != nil || len(res.Hits) != 1 || res.Hits[0].Source != "left" {
		t.Fatal(res, err)
	}
	s.state.Characters = append(s.state.Characters, models.Character{Slot: 1})
	assertStatus := func(want string) {
		v, err := n.Execute(q)
		if err != nil || v.(models.NearbyResult).Status != want {
			t.Fatal(v, err)
		}
	}
	assertStatus("select_slot")
	q.Slot = new(int)
	assertStatus("found")
	s.state.Characters[0].EventFlags = nil
	assertStatus("unknown")
	s.state.Unavailable = true
	assertStatus("no_save")
}
