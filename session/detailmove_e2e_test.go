package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// Moving by character or word says the fields it enters and leaves before
// the character or word (speech's extraDetail): a link's role and states
// ("out of link" leaving it), a list and each list item with its level
// (nested: "level 2"), and nothing within the same field.
func TestE2EDetailMoves(t *testing.T) {
	e2e(t)
	type step struct {
		key  string
		want []string
	}
	run := func(path string, setup []action.Action, steps []step) {
		t.Helper()
		b := openAnnouncing(t, liveServer(t), path)
		browseStep(t, b, append([]action.Action{nvdaMode(action.NVDAModeBrowse)}, setup...)...)
		for _, s := range steps {
			if nvda, _, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) {
				t.Errorf("%s %s: NVDA %q, want %q", path, s.key, nvda, s.want)
			}
		}
	}
	run("/doc", []action.Action{press("Control+Home"), press("ArrowDown")}, []step{ // "Read the terms first."
		{"Control+ArrowRight", []string{"the"}},
		// NVDA's word is "terms " up to the next word: its space is past the
		// link's end, said within the word (getTextInfoSpeech's controlEnd),
		// which also takes the link out of the speech cache, so "first"
		// leaves nothing more.
		{"Control+ArrowRight", []string{"same page", "link", "terms", "out of link"}},
		{"Control+ArrowRight", []string{"first"}},
		{"Control+ArrowRight", []string{"dot"}}, // NVDA's word: punctuation alone, spelled
		{"Control+ArrowRight", []string{"list", "with 2 items", "list item", "level 1", "bullet"}},
		{"ArrowRight", []string{"space"}},
		{"ArrowRight", []string{"(higher pitch)", "A"}},
		{"Control+ArrowRight", []string{"list item", "level 1", "bullet"}}, // the next item: a list item says nothing leaving it
		{"ArrowLeft", []string{"list item", "level 1", "s"}},
	})
	run("/nested", []action.Action{press("Control+Home")}, []step{
		{"Control+ArrowRight", []string{"Fruit"}},
		{"Control+ArrowRight", []string{"list", "with 2 items", "list item", "level 2", "white bullet"}},
		{"Control+ArrowRight", []string{"Apples"}},
		{"Control+ArrowRight", []string{"list item", "level 2", "white bullet"}},
		{"Control+ArrowRight", []string{"Pears"}},
		{"Control+ArrowRight", []string{"out of list", "list item", "level 1", "bullet"}},
	})
}
