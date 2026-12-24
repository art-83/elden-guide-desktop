package save

import (
	"strings"

	"github.com/art-83/elden-guide-desktop/src/models"
)

// https://www.soulsmodding.com/doku.php?id=er-refmat:map-name-list
var places = map[string]models.PlaceName{
	"m10_00_00_00": {EN: "Stormveil Castle", PT: "Castelo Tempesvéu"},
	"m10_01_00_00": {EN: "Chapel of Anticipation", PT: "Capela da Antecipação"},
	"m11_00_00_00": {EN: "Leyndell, Royal Capital", PT: "Leyndell, Capital Real"},
	"m11_05_00_00": {EN: "Leyndell, Ashen Capital", PT: "Leyndell, Capital das Cinzas"},
	"m11_10_00_00": {EN: "Roundtable Hold", PT: "Mesa-Redonda"},
	"m12_01_00_00": {EN: "Ainsel River / Lake of Rot", PT: "Rio Ainsel / Lago da Podridão"},
	"m12_02_00_00": {EN: "Siofra River / Nokron", PT: "Rio Siofra / Nokron"},
	"m12_03_00_00": {EN: "Deeproot Depths", PT: "Profundezas da Raiz Profunda"},
	"m12_05_00_00": {EN: "Mohgwyn Palace", PT: "Palácio de Mohgwyn"},
	"m12_07_00_00": {EN: "Nokron", PT: "Nokron"},
	"m13_00_00_00": {EN: "Crumbling Farum Azula", PT: "Farum Azula em Ruínas"},
	"m14_00_00_00": {EN: "Academy of Raya Lucaria", PT: "Academia de Raya Lucaria"},
	"m15_00_00_00": {EN: "Miquella's Haligtree", PT: "Árvore Sacra de Miquella"},
	"m16_00_00_00": {EN: "Volcano Manor", PT: "Mansão Vulcânica"},
	"m18_00_00_00": {EN: "Stranded Graveyard", PT: "Cemitério à Deriva"},
}

func placeName(id string) models.PlaceName {
	switch {
	case strings.HasPrefix(id, "m60_"):
		return models.PlaceName{EN: "Lands Between", PT: "Terras Intermédias"}
	case strings.HasPrefix(id, "m61_"):
		return models.PlaceName{EN: "Realm of Shadow", PT: "Reino das Sombras"}
	default:
		return places[id]
	}
}
