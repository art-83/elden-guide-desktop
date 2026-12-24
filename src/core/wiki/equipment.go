package wiki

import (
	"regexp"
	"strings"
)

// Both inputs are sanitized sections from the same page and revision.
// Some headings were indexed as sections even when nested inside a table.
func restoreEquipment(translated, source string) string {
	if strings.Contains(source, "<h5>Name</h5>") && strings.Contains(translated, "<h5>Nome</h5>") {
		intro, flat, _ := strings.Cut(translated, "<h5>Nome</h5>")
		_, rows, _ := strings.Cut(source, "<h5>Name</h5>")
		columns, body, ok := strings.Cut(rows, "<tr>")
		end := strings.LastIndex(body, "</tr>")
		if ok && end >= 0 && strings.Contains(columns, "<th>") && !strings.Contains(columns, "<table") {
			table := `<table class="equipment-comparison base-values"><thead><tr><th>Nome</th>` + columns + "</tr></thead><tbody><tr>" + body[:end+5] + "</tbody></table>"
			return comparisonSection(intro, table, flat)
		}
	}
	if strings.Contains(source, "Attack Power") && strings.Contains(source, "Stat Scaling") {
		return restoreUpgrades(translated, source)
	}
	if !strings.Contains(translated, "Nome") {
		return translated
	}
	start := comparisonHeader.FindStringIndex(translated)
	if start == nil {
		return translated
	}
	var tables strings.Builder
	for _, table := range sourceTables.FindAllString(source, -1) {
		if strings.Count(table, "<tr>") < 2 {
			continue
		}
		header, rows, ok := strings.Cut(table, "</tr>")
		if !ok || !strings.Contains(header, "Name") || !strings.Contains(header, "Phy") {
			continue
		}
		_, labels, ok := strings.Cut(header, "<tr>")
		if !ok {
			continue
		}
		tables.WriteString(`<table class="equipment-comparison"><thead><tr>` + labels + "</tr></thead><tbody>" + rows)
	}
	if tables.Len() == 0 {
		return translated
	}
	return comparisonSection(translated[:start[0]], tables.String(), translated[start[0]:])
}

var comparisonHeader = regexp.MustCompile(`<p>(?:<strong>)?(?:Tipo de |Definir o )?Nome[^\n]{0,100}(?:Fís|Phy)`)
var sourceTables = regexp.MustCompile(`(?s)<table>.*?</table>`)

func comparisonSection(intro, tables, flat string) string {
	return intro + tables + `<details class="comparison-text"><summary>Texto da tradução original</summary>` + strings.TrimSuffix(flat, "</section>") + "</details></section>"
}
