package faircopy

import (
	"reflect"
	"testing"
)

// The same cases as packages/core/test/allowed-phrases.test.mjs.
func TestAllowedPhrasesMatchWholeWordsOfAnyLanguage(t *testing.T) {
	cases := []struct {
		phrase, text string
		want         []string
	}{
		{"best buy", "Best Buyers", nil},
		{"best  buy", "Our Best\n  Buy card", []string{"Best\n  Buy"}},
		{"(best)", "the (best) one", []string{"(best)"}},
		{"best café", "Best cafés, best CAFÉ", []string{"best CAFÉ"}},
		{"étoile best", "préétoile best, étoile best", []string{"étoile best"}},
		{"a a", "xa a a", []string{"a a"}},
	}
	for _, tc := range cases {
		var got []string
		for _, m := range allowedPhraseMatches(tc.phrase, tc.text) {
			got = append(got, tc.text[m[0]:m[1]])
		}
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%q in %q: got %q, want %q", tc.phrase, tc.text, got, tc.want)
		}
	}
}
