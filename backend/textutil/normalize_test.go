package textutil

import "testing"

func TestNormalize(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{"\u0218tefan Munteanu", "stefan munteanu"},
		{"\u015etefania \u0162urcanu", "stefania turcanu"},
		{"  Ioana   R\u0103dulescu  ", "ioana radulescu"},
		{"C\u0102UTARE \u00ceN\u0102L\u021aIME", "cautare inaltime"},
		{"   ", ""},
	}

	for _, tc := range cases {
		got := Normalize(tc.input)
		if got != tc.want {
			t.Errorf("Normalize(%q) = %q, asteptam %q", tc.input, got, tc.want)
		}
	}
}
