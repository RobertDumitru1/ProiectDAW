package textutil

import "testing"

func TestNormalize(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{"Ștefan Munteanu", "stefan munteanu"},
		{"Ştefania Ţurcanu", "stefania turcanu"},
		{"  Ioana   Rădulescu  ", "ioana radulescu"},
		{"CĂUTARE ÎNĂLȚIME", "cautare inaltime"},
		{"   ", ""},
	}

	for _, tc := range cases {
		got := Normalize(tc.input)
		if got != tc.want {
			t.Errorf("Normalize(%q) = %q, așteptam %q", tc.input, got, tc.want)
		}
	}
}
