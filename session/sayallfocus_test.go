package session

import (
	"reflect"
	"testing"
)

// The page's UTF-16 offsets and the text's rune offsets: an emoji is two
// code units, one rune.
func TestRuneOffsets(t *testing.T) {
	const text = "a😀b"
	for u, want := range []int{0, 1, 2, 2, 3} {
		if got := runeOffset(text, u); got != want {
			t.Errorf("runeOffset(%d) = %d, want %d", u, got, want)
		}
	}
	for n, want := range []int{0, 1, 3, 4} {
		if got := utf16Offset([]rune(text), n); got != want {
			t.Errorf("utf16Offset(%d) = %d, want %d", n, got, want)
		}
	}
}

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
