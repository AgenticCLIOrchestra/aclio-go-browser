package session

import (
	"reflect"
	"testing"
)

// A field's reading chunks from the caret: the rest of its sentence, then
// each sentence, none past a line break; an empty line is a chunk of its own.
func TestFieldChunks(t *testing.T) {
	chunk := func(text string, from int) []string {
		r := []rune(text)
		starts, ends := fieldChunks(r, from)
		var out []string
		for i := range starts {
			out = append(out, string(r[starts[i]:ends[i]]))
		}
		return out
	}
	for _, c := range []struct {
		text string
		from int
		want []string
	}{
		{"One. Two.\nThree", 0, []string{"One. ", "Two.\n", "Three"}},
		{"One. Two.\nThree", 2, []string{"e. ", "Two.\n", "Three"}},
		{"A\n\nB", 0, []string{"A\n", "\n", "B"}},
		{"A\n", 2, nil},
	} {
		if got := chunk(c.text, c.from); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q from %d: %q, want %q", c.text, c.from, got, c.want)
		}
	}
}
