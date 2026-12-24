package wiki

import (
	"slices"
	"strings"

	"github.com/art-83/elden-guide-desktop/src/models"
)

type vocabulary struct {
	id      int
	title   string
	aliases []string
}

var glossary = []vocabulary{
	{21962, "Nagakiba", []string{"naga kiba"}},
	{26603, "Wakizashi", []string{"waki zashi"}},
	{25288, "Uchigatana", []string{"uchi gatana"}},
	{26780, "Preserving Boluses", []string{"bolus de preservacao", "bolinho de preservacao", "bolus da preservacao"}},
	{23299, "Lantern", []string{"lanterna"}},
	{23448, "Celestial Dew", []string{"orvalho celestial"}},
}

func (s *Store) addGlossary() {
	for _, g := range glossary {
		if !slices.Contains(s.names[strings.ToLower(g.title)], g.id) {
			continue
		}
		for _, alias := range g.aliases {
			if !slices.Contains(s.names[alias], g.id) {
				s.names[alias] = append(s.names[alias], g.id)
			}
		}
	}
}

var weaponVariants = []struct {
	heard, name string
	page        int
}{
	{"hakiba", "nagakiba", 21962},
}

var sounds = strings.NewReplacer("oo", "u", "ee", "i", "ph", "f", "sh", "x", "ch", "x", "qu", "k", "y", "i", "w", "v", "z", "s", "k", "c", "j", "g")

func distance(a, b string) int {
	x, y := []rune(a), []rune(b)
	row := make([]int, len(y)+1)
	for i := range row {
		row[i] = i
	}
	for i, r := range x {
		prev := row[0]
		row[0] = i + 1
		for j, t := range y {
			cost := 0
			if r != t {
				cost = 1
			}
			prev, row[j+1] = row[j+1], min(row[j]+1, row[j+1]+1, prev+cost)
		}
	}
	return row[len(y)]
}

func containsAny(tokens []string, set string) bool {
	for _, v := range strings.Fields(set) {
		if slices.Contains(tokens, v) {
			return true
		}
	}
	return false
}

func (s *Store) resolve(tokens []string) ([]string, bool) {
	if len(tokens) == 0 {
		return tokens, false
	}
	word := tokens[len(tokens)-1]
	if len(word) < 6 || len(word) > 30 || len(s.names[word]) > 0 {
		return tokens, false
	}
	equipment := containsAny(tokens, "arma weapon espada katana sword adaga")
	if !equipment && !containsAny(tokens, "onde where pegar encontrar") {
		return tokens, false
	}
	if equipment {
		for _, variant := range weaponVariants {
			if word == variant.heard && slices.Contains(s.names[variant.name], variant.page) {
				return append(slices.Clone(tokens[:len(tokens)-1]), variant.name), false
			}
		}
	}
	sound := sounds.Replace(word)
	best, second := 100, 100
	scores := map[int]int{}
	names := map[int]string{}
	match := ""

	for name, ids := range s.names {
		if len(ids) != 1 || strings.Contains(name, " ") || len(name) < 6 || len(name) > len(word)+2 || len(name)+2 < len(word) {
			continue
		}
		if equipment && !s.weapons[ids[0]] {
			continue
		}
		if name[:2] != word[:2] && name[len(name)-3:] != word[len(word)-3:] {
			continue
		}
		edits := distance(word, name)
		if edits > 2 {
			continue
		}
		score := edits + distance(sound, sounds.Replace(name))
		id := ids[0]
		if old, ok := scores[id]; !ok || score < old || score == old && name < names[id] {
			scores[id] = score
			names[id] = name
		}
	}
	for id, score := range scores {
		if score < best {
			second = best
			best, match = score, names[id]
		} else {
			second = min(second, score)
		}
	}
	if best > 2 && (!equipment || len(word) < 8 || best > 3) {
		return tokens, false
	}
	if second-best < 2 {
		return tokens, true
	}
	return append(slices.Clone(tokens[:len(tokens)-1]), match), false
}

func requestIntent(tokens []string) string {
	switch {
	case containsAny(tokens, "onde encontro consigo localizacao pegar encontrar pego acho obter conseguir comprar compro where find get locate"):
		return "location"
	case containsAny(tokens, "fabricar criar ingredientes receita craft ingredients crafting"):
		return "craft"
	case containsAny(tokens, "parry aparar parryable"):
		return "parry"
	case containsAny(tokens, "sangra sangrar sangramento hemorragia bleed bleeding hemorrhage"):
		return "bleed"
	case containsAny(tokens, "fraqueza fraquezas vulnerabilidade weakness weaknesses"):
		return "weakness"
	case containsAny(tokens, "serve usar uso use"):
		return "use"
	case containsAny(tokens, "requisitos atributos requirements stats"):
		return "stats"
	}
	return ""
}

func relevantHeading(kind string, h models.Evidence) bool {
	w := words(h.Heading)
	switch kind {
	case "location":
		return containsAny(w, "onde localizacao localizacoes where location locations purchase")
	case "craft":
		return containsAny(w, "criar fabricar fabricacao crafting craft")
	case "parry":
		return containsAny(w, "combate combat") && containsAny(words(h.Content), "parryable parry aparar aparavel")
	case "bleed":
		return containsAny(w, "resistencias resistances") && containsAny(words(h.Content), "hemorragia sangramento bleed hemorrhage")
	case "weakness":
		return containsAny(w, "negacoes negations absorcoes absorptions fraquezas weaknesses")
	case "use":
		return containsAny(w, "usar uso use uses")
	case "stats":
		return strings.HasSuffix(h.Section, "-s1")
	}
	return false
}
