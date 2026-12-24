package inventory

import (
	"slices"
	"strings"
	"unicode"

	"github.com/art-83/elden-guide-desktop/src/models"
	"golang.org/x/text/unicode/norm"
)

// Filter keeps items in the category whose English or Portuguese name has every
// word of the query, ignoring accents, case and plural endings.
func Filter(items []models.InventoryItem, category, query string) []models.InventoryItem {
	wanted := words(query)
	result := []models.InventoryItem{}
	for _, item := range items {
		if category != "" && item.Category != category {
			continue
		}
		if contains(words(item.Name), wanted) || contains(words(item.Translation), wanted) {
			result = append(result, item)
		}
	}
	return result
}

func contains(name, wanted []string) bool {
	for _, word := range wanted {
		if !slices.ContainsFunc(name, func(part string) bool { return strings.HasPrefix(part, word) }) {
			return false
		}
	}
	return true
}

func words(text string) []string {
	plain := strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		return unicode.ToLower(r)
	}, norm.NFD.String(text))
	list := strings.FieldsFunc(plain, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	for i, word := range list {
		if len(word) > 3 {
			list[i] = strings.TrimSuffix(word, "s")
		}
	}
	return list
}
