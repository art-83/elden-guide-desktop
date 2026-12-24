// Package edition defines the database shared by every way of publishing a wiki.
package edition

import (
	_ "embed"
	"strings"
	"unicode"
)

//go:embed schema.sql
var Schema string

func splitText(text string) []string {
	var chunks []string
	const limit = 1200
	runes := []rune(text)
	for len(runes) > limit {
		end := limit
		for end > limit/2 && runes[end-1] != '\n' {
			end--
		}
		if end == limit/2 {
			end = limit
			for end > limit/2 && !unicode.IsSpace(runes[end-1]) {
				end--
			}
			if end == limit/2 {
				end = limit
			}
		}
		if part := strings.TrimSpace(string(runes[:end])); part != "" {
			chunks = append(chunks, part)
		}
		runes = runes[end:]
	}
	if part := strings.TrimSpace(string(runes)); part != "" {
		chunks = append(chunks, part)
	}
	return chunks
}

// Chunks splits plain text into search passages and repeats table headers.
func Chunks(plain string) []string {
	lines := strings.Split(plain, "\n")
	var parts []string
	var group []string
	flush := func() { parts = append(parts, splitText(strings.TrimSpace(strings.Join(group, "\n")))...); group = nil }
	for i := 0; i < len(lines); {
		if !strings.HasPrefix(lines[i], "| ") {
			group = append(group, lines[i])
			i++
			continue
		}
		start := i
		for i < len(lines) && strings.HasPrefix(lines[i], "| ") {
			i++
		}
		table := lines[start:i]
		if len(table) < 3 || len([]rune(strings.Join(table, "\n"))) < 1000 {
			group = append(group, table...)
			continue
		}
		flush()
		headers := table[:1]
		if strings.Count(table[1], "|") > strings.Count(table[0], "|") {
			headers = table[:2]
		}
		group = append(group, headers...)
		for _, row := range table[len(headers):] {
			if len(group) > len(headers) && len([]rune(strings.Join(group, "\n")))+len([]rune(row))+1 > 1200 {
				flush()
				group = append(group, headers...)
			}
			group = append(group, row)
		}
		flush()
	}
	flush()
	return parts
}
