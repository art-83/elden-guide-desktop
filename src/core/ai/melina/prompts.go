// Package melina assembles the voice guide from files embedded in the executable.
package melina

import (
	"embed"
	"strings"
)

//go:embed AGENTS.md prompts/*.md skills/*/SKILL.md
var files embed.FS

func read(path string) string {
	data, err := files.ReadFile(path)
	if err != nil {
		panic(err)
	}
	return strings.TrimSpace(string(data))
}

var (
	Developer = read("prompts/developer.md")
	Evidence  = read("prompts/evidence.md")
	Ambiguous = read("prompts/ambiguous.md")
)

// A tool needs both a skill entry and a live implementation.
var skills = loadSkills()

func loadSkills() map[string]string {
	entries := map[string]string{}
	for _, domain := range []string{"wiki", "characters", "game", "beacons", "conversations"} {
		content := read("skills/" + domain + "/SKILL.md")
		for _, section := range strings.Split(content, "\n## ")[1:] {
			name, body, ok := strings.Cut(section, "\n")
			if !ok || name == "" || strings.TrimSpace(body) == "" || entries[name] != "" {
				panic("invalid Melina tool section: " + name)
			}
			entries[name] = strings.TrimSpace(body)
		}
	}
	return entries
}

func Enabled(name string) bool { return skills[name] != "" }

// catalog gives each tool one line, so a call opens with a full view of what Melina can do.
var catalog = loadCatalog()

func loadCatalog() map[string]string {
	entries := map[string]string{}
	for _, line := range strings.Split(read("prompts/tools.md"), "\n") {
		name, purpose, _ := strings.Cut(line, ": ")
		if purpose == "" || entries[name] != "" || !Enabled(name) {
			panic("invalid Melina catalog entry: " + line)
		}
		entries[name] = purpose
	}
	if len(entries) != len(skills) {
		panic("Melina catalog does not list every tool")
	}
	return entries
}

func toolkit(tools []string) string {
	lines := []string{}
	for _, name := range tools {
		if Enabled(name) {
			lines = append(lines, "- "+name+": "+catalog[name])
		}
	}
	if len(lines) == 0 {
		return ""
	}
	return read("prompts/toolkit.md") + "\n\n" + strings.Join(lines, "\n")
}

const (
	Moderate    = "moderate"
	Descriptive = "descriptive"
)

func ValidStyle(style string) bool { return style == Moderate || style == Descriptive }

func answerStyle(style string) string {
	if style != Descriptive {
		style = Moderate
	}
	return read("prompts/"+style+".md") + "\n\n" + read("prompts/style.md")
}

type Prompts struct{ Base, Realtime string }

func Antigravity(language, style string, tools []string) string {
	prompt := Compose(language, style, tools).Realtime
	if language == "pt" {
		prompt += "\n\n" + read("prompts/antigravity-pt.md")
	}
	return prompt
}

func Compose(language, style string, tools []string) Prompts {
	locale := "pt"
	if language == "en" {
		locale = "en"
	}
	parts := []string{read("prompts/" + locale + ".md"), read("AGENTS.md"), answerStyle(style)}
	if list := toolkit(tools); list != "" {
		parts = append(parts, list)
	}
	for _, name := range tools {
		if Enabled(name) {
			parts = append(parts, "## "+name+"\n"+skills[name])
		}
	}
	base := strings.Join(parts, "\n\n")
	return Prompts{Base: base, Realtime: base + "\n\n" + read("prompts/realtime.md")}
}

func VoiceStart(lang string) string {
	if lang != "en" {
		lang = "pt"
	}
	return read("prompts/start-" + lang + ".md")
}
