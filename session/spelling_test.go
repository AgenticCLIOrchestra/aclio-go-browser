package session

import (
	"reflect"
	"testing"
)

// NVDA's spelling: each character by its symbol name or letter, with
// descriptions for letters only, "blank" for nothing, trailing spaces
// dropped.
func TestSpellItems(t *testing.T) {
	for _, c := range []struct {
		text string
		desc bool
		want []string
	}{
		{"Ab, 1", false, []string{"A", "b", "comma", "space", "1"}},
		{"Ab, 1", true, []string{"Alfa", "Bravo", "comma", "space", "1"}},
		{"hi  ", false, []string{"h", "i"}},
		{"  ", false, []string{"space", "space"}},
		{"", true, []string{"blank"}},
		{"☭", false, []string{"hammer and sickle"}},
	} {
		if got := spellItems(nil, nil, c.text, c.desc); !reflect.DeepEqual(got, c.want) {
			t.Errorf("spellItems(%q, %v) = %q, want %q", c.text, c.desc, got, c.want)
		}
	}
}
