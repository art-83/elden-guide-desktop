package melina

import (
	"regexp"
	"strings"
)

var address = regexp.MustCompile(`(?i)^[[:space:][:punct:]]*(?:(?:oi|ei|hey|hi|olá|ô|ah)[[:space:][:punct:]]+)?melina[[:space:][:punct:]]+(.+)$`)
var wikiQuestion = regexp.MustCompile(`(?i)^(?:onde|como|qual|quais|quanto|quantos|quem|where|how|what|which|who|can i|posso)\s+\p{L}`)
var presence = regexp.MustCompile(`(?i)\b(?:escuta|escutando|ouve|ouvindo|hear me|are you|você está|você tá|te encontro|te achar)(?:$|[^\p{L}])`)

// SpokenLookup only selects speculative wiki searches. The provider can still
// request a focused lookup for a clear follow-up without a repeated name.
func SpokenLookup(text string) string {
	match := address.FindStringSubmatch(text)
	if match == nil {
		return ""
	}
	question := strings.TrimSpace(match[1])
	if !wikiQuestion.MatchString(question) || presence.MatchString(question) || len(strings.Fields(question)) < 3 {
		return ""
	}
	return question
}
