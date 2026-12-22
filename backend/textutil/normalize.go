package textutil

import "strings"

// diacritics traduce literele cu diacritice (inclusiv variantele românești cu virgulă și cu sedilă)
// în literele latine de bază, astfel încât căutarea să găsească „Ștefan” și după „stefan”.
var diacritics = map[rune]rune{
	'ă': 'a',
	'â': 'a',
	'î': 'i',
	'ș': 's',
	'ş': 's',
	'ț': 't',
	'ţ': 't',
	'á': 'a',
	'à': 'a',
	'ä': 'a',
	'ã': 'a',
	'å': 'a',
	'é': 'e',
	'è': 'e',
	'ê': 'e',
	'ë': 'e',
	'í': 'i',
	'ì': 'i',
	'ï': 'i',
	'ó': 'o',
	'ò': 'o',
	'ô': 'o',
	'ö': 'o',
	'õ': 'o',
	'ú': 'u',
	'ù': 'u',
	'û': 'u',
	'ü': 'u',
	'ç': 'c',
	'ñ': 'n',
	'ý': 'y',
	'ÿ': 'y',
}

// Normalize transformă textul în litere mici, fără diacritice și fără spații în plus.
func Normalize(input string) string {
	lower := strings.ToLower(strings.TrimSpace(input))
	if lower == "" {
		return ""
	}

	var builder strings.Builder
	builder.Grow(len(lower))

	for _, r := range lower {
		if clean, ok := diacritics[r]; ok {
			builder.WriteRune(clean)
		} else {
			builder.WriteRune(r)
		}
	}

	return strings.Join(strings.Fields(builder.String()), " ")
}
