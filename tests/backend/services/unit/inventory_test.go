package services_test

import (
	"context"
	"errors"
	"testing"

	"github.com/art-83/elden-guide-desktop/src/models"
	"github.com/art-83/elden-guide-desktop/src/services/inventory"
)

type titles struct {
	names map[string]string
	err   error
}

func (t *titles) Translations(context.Context, []string) (map[string]string, error) {
	return t.names, t.err
}

func TestInventoryItems(t *testing.T) {
	source := &snapshots{}
	wiki := &titles{names: map[string]string{"Smithing Stone [1]": "Pedra de Forja [1]"}}
	s := inventory.Items{Context: t.Context(), Titles: wiki, Snapshots: source}
	if _, err := s.Execute(); err == nil {
		t.Fatal("missing character")
	}
	saved := []models.InventoryItem{{Name: "Smithing Stone [1]", Quantity: 7}, {Name: "Rowa Fruit", Quantity: 3}}
	source.state = models.SaveSnapshot{Unavailable: true, Characters: []models.Character{{Slot: 3, Name: "Hero", Items: saved}, {Slot: 4}}}
	if _, err := s.Execute(); err == nil {
		t.Fatal("ambiguous slot")
	}
	raw, err := s.Execute(map[string]int{"slot": 3})
	if err != nil {
		t.Fatal(err)
	}
	got := raw.(models.Inventory)
	if got.Slot != 3 || got.Name != "Hero" || !got.Stale || len(got.Items) != 2 ||
		got.Items[0].Translation != "Pedra de Forja [1]" || got.Items[1].Translation != "" {
		t.Fatal(got)
	}
	if saved[0].Translation != "" {
		t.Fatal("changed the shared snapshot")
	}
	source.state.Characters[0].Items = []models.InventoryItem{{Name: "Smithing Stone [1]", Quantity: 6}}
	wiki.names, wiki.err = nil, errors.New("wiki unavailable")
	raw, err = s.Execute(map[string]int{"slot": 3})
	if got = raw.(models.Inventory); err != nil || len(got.Items) != 1 || got.Items[0].Quantity != 6 {
		t.Fatal(got, err)
	}
	raw, err = s.Execute(map[string]int{"slot": 4})
	if got = raw.(models.Inventory); err != nil || got.Items == nil || len(got.Items) != 0 {
		t.Fatal(got, err)
	}
}

func TestInventoryMatchesWikiTitles(t *testing.T) {
	wiki := &titles{names: map[string]string{
		"Smithing Stone (1)": "Pedra de Forja [1]", "Map (Caelid)": "Mapa (Caelid)",
		"Map: Abyss": "Mapa: Abismo", "Flask of Crimson Tears": "Frasco de Lágrimas Carmesins",
	}}
	source := &snapshots{state: models.SaveSnapshot{Characters: []models.Character{{Items: []models.InventoryItem{
		{Name: "Smithing Stone [1]"}, {Name: "Map: Caelid"}, {Name: "Map: Abyss"}, {Name: "Flask of Crimson Tears +1"}, {Name: "Unlisted +2"},
	}}}}}
	got, err := (inventory.Items{Titles: wiki, Snapshots: source}).Get(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{"Pedra de Forja [1]", "Mapa (Caelid)", "Mapa: Abismo", "Frasco de Lágrimas Carmesins +1", ""} {
		if got.Items[i].Translation != want {
			t.Errorf("%s: %q", got.Items[i].Name, got.Items[i].Translation)
		}
	}
}

func TestInventoryFilter(t *testing.T) {
	items := []models.InventoryItem{
		{Name: "Smithing Stone [1]", Translation: "Pedra de Forja [1]", Category: "bolstering_materials"},
		{Name: "Rowa Fruit", Translation: "Fruta Rôwa", Category: "crafting_materials"},
		{Category: "crafting_materials"},
	}
	for _, c := range []struct {
		category, query string
		want            int
	}{
		{"", "pedras de forja", 1}, {"", "SMITHING stone 1", 1}, {"", "smithing stone 2", 0},
		{"", "fruta rowa", 1}, {"", "fruit forja", 0}, {"crafting_materials", "", 2}, {"talismans", "", 0},
	} {
		if got := inventory.Filter(items, c.category, c.query); got == nil || len(got) != c.want {
			t.Errorf("%q %q: %v", c.category, c.query, got)
		}
	}
}
