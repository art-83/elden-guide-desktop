package inventory

import (
	"context"
	"regexp"
	"strings"

	"github.com/art-83/elden-guide-desktop/src/contracts"
	"github.com/art-83/elden-guide-desktop/src/models"
	"github.com/art-83/elden-guide-desktop/src/services/character"
)

type Items struct {
	Context   context.Context
	Titles    contracts.TitleTranslator
	Snapshots contracts.SnapshotProvider
}

func (s Items) Execute(args ...any) (any, error) {
	slot, err := character.RequestedSlot(args)
	if err != nil {
		return nil, err
	}
	return s.Get(s.Context, slot)
}

func (s Items) Get(ctx context.Context, slot *int) (models.Inventory, error) {
	snapshot := s.Snapshots.Snapshot()
	c, err := character.SelectSaved(snapshot, slot)
	if err != nil {
		return models.Inventory{}, err
	}
	result := models.Inventory{
		Slot: c.Slot, Name: c.Name, UpdatedAt: snapshot.UpdatedAt, Stale: snapshot.Unavailable,
		Items: append([]models.InventoryItem{}, c.Items...),
	}
	if s.Titles == nil {
		return result, nil
	}
	var titles []string
	for _, item := range result.Items {
		name, _ := splitLevel(item.Name)
		titles = append(titles, name, wikiTitle(name))
	}
	// The save already has English names, so the list works without a wiki.
	translations, _ := s.Titles.Translations(ctx, titles)
	for i := range result.Items {
		name, level := splitLevel(result.Items[i].Name)
		title := translations[name]
		if title == "" {
			title = translations[wikiTitle(name)]
		}
		if title != "" {
			result.Items[i].Translation = title + level
		}
	}
	return result, nil
}

var flaskLevel = regexp.MustCompile(` \+\d+$`)

// splitLevel separates the level that flask names carry, as in "Flask of Crimson Tears +1".
func splitLevel(name string) (base, level string) {
	level = flaskLevel.FindString(name)
	return strings.TrimSuffix(name, level), level
}

// wikiTitle rewrites names such as "Smithing Stone [1]" and "Map: Caelid" with
// the parentheses used in page titles.
func wikiTitle(name string) string {
	if place, ok := strings.CutPrefix(name, "Map: "); ok {
		return "Map (" + place + ")"
	}
	return strings.NewReplacer("[", "(", "]", ")").Replace(name)
}
