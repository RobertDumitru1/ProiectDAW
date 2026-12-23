package textutil

import "strings"

var diacritics = map[rune]rune{
	'\u0103': 'a',
	'\u00e2': 'a',
	'\u00ee': 'i',
	'\u0219': 's',
	'\u015f': 's',
	'\u021b': 't',
	'\u0163': 't',
	'\u00e1': 'a',
	'\u00e0': 'a',
	'\u00e4': 'a',
	'\u00e3': 'a',
	'\u00e5': 'a',
	'\u00e9': 'e',
	'\u00e8': 'e',
	'\u00ea': 'e',
	'\u00eb': 'e',
	'\u00ed': 'i',
	'\u00ec': 'i',
	'\u00ef': 'i',
	'\u00f3': 'o',
	'\u00f2': 'o',
	'\u00f4': 'o',
	'\u00f6': 'o',
	'\u00f5': 'o',
	'\u00fa': 'u',
	'\u00f9': 'u',
	'\u00fb': 'u',
	'\u00fc': 'u',
	'\u00e7': 'c',
	'\u00f1': 'n',
	'\u00fd': 'y',
	'\u00ff': 'y',
}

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
