package session

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's review cursor and navigator object, in every mode: object review of
// the focused element by default, NVDA+Numpad7 / 1 switching review modes,
// object navigation in simple review mode, the review cursor following the
// browse mode cursor (document review), copying from it (NVDA+F9, NVDA+F10
// twice), formatting at it (NVDA+Shift+F), and the laptop layout's keys for
// the same commands. The numpad keys are NVDA's, so they don't reach the
// page.
func TestE2EReviewEverywhere(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/doc")
	b.active.Evaluate(`() => { document.getElementById('q').value = 'cats' }`)
	if err := b.active.Focus("#q"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	b.active.Evaluate(`() => { window.keys.length = 0 }`)
	check := func(steps []struct {
		key  string
		want []string
	}) {
		t.Helper()
		for _, s := range steps {
			nvda, vo, _ := browseStep(t, b, press(s.key))
			if len(s.want) == 1 && strings.HasPrefix(s.want[0], fontPlaceholder) {
				nvda = withoutFont(nvda)
			}
			if !reflect.DeepEqual(nvda, s.want) || len(vo) != 0 {
				t.Errorf("%s: NVDA %q (VoiceOver %q), want NVDA %q", s.key, nvda, vo, s.want)
			}
		}
	}
	type step = struct {
		key  string
		want []string
	}

	// Focus mode: the review keys read the focused field (object review).
	check([]step{
		{"Numpad8", []string{"cats"}},
		{"NVDA+Numpad7", []string{"Document review", "Query", "edit", "cats", "button", "Go"}},
		{"NVDA+Numpad7", []string{"Screen review", "blank"}},
		{"NVDA+Numpad7", []string{"No next review mode"}},
		{"NVDA+Numpad1", []string{"Document review", "Query", "edit", "cats", "button", "Go"}},
		{"NVDA+Numpad1", []string{"Object review", "cats"}},
		{"NVDA+Numpad1", []string{"No previous review mode"}},
		// Object navigation, skipping layout (the paragraph).
		{"NVDA+Numpad5", []string{"Query", "edit", "focused", "cats"}},
		{"NVDA+Numpad8", []string{"main landmark"}},
		{"NVDA+Numpad2", []string{"Welcome", "heading", "level 1"}},
		{"NVDA+Numpad6", []string{"Read the"}},
		{"NVDA+Numpad6", []string{"terms", "link"}},
		{"Numpad8", []string{"terms"}}, // object review: the link's text
		{"NVDA+Numpad6", []string{"first."}},
		{"NVDA+Numpad4", []string{"terms", "link"}},
		{"NVDA+Numpad3", []string{"terms"}}, // into the link, in the flattened view
		{"NVDA+Numpad9", []string{"terms", "link"}},
		{"NVDA+NumpadSubtract", []string{"Move to focus", "Query", "edit", "cats"}},
	})
	if v, _ := b.active.Evaluate(`() => window.keys.join(",")`); v != "" {
		t.Errorf("numpad keys reached the page: %q", v)
	}

	// Browse mode: the review cursor follows the browse mode cursor.
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	check([]step{
		{"Control+Home", []string{"heading", "level 1", "Welcome"}},
		{"Numpad8", []string{"heading", "level 1", "Welcome"}},
		{"NVDA+F9", []string{"Start marked"}},
		{"Numpad3", []string{"e"}},
		{"Numpad3", []string{"l"}},
		{"NVDA+F10", []string{"Wel selected"}},
		{"NVDA+F10", []string{"Copied to clipboard: Wel"}},
		{"NVDA+c", []string{"Wel"}},
		{"NVDA+Shift+F9", []string{"No start marker set"}}, // copying clears it
		{"NVDA+Shift+f", []string{"<font> 24 pt black on white bold align left"}},
	})
	// A start marked in document review isn't one in object review.
	check([]step{
		{"NVDA+F9", []string{"Start marked"}},
		{"NVDA+Numpad1", []string{"Object review", "Welcome"}},
		{"NVDA+F10", []string{"No start marker set"}},
	})

	// The laptop layout: the same commands on other keys.
	SetNVDAKeyboardLayout(b, preset.NVDAKeyboardLaptop)
	check([]step{
		{"Control+Home", []string{"heading", "level 1", "Welcome", "Wel unselected"}},
		{"NVDA+Shift+.", []string{"heading", "level 1", "Welcome"}}, // review current line
		{"NVDA+l", []string{"heading", "level 1", "Welcome"}},       // report current line
		{"NVDA+DownArrow", []string{"Read the", "same page", "link", "terms", "first."}},
		{"NVDA+Shift+UpArrow", []string{"main landmark"}},                             // parent object
		{"NVDA+PageDown", []string{"Object review", "heading", "level 1", "Welcome"}}, // previous review mode: main's text
	})
	if got := NVDAKeyboardLayout(b); got != preset.NVDAKeyboardLaptop {
		t.Errorf("layout %q", got)
	}
}

// NVDA+Numpad5 and NVDA+Shift+NumpadMinus pressed again
// (navigatorObject_current, navigatorObject_moveFocus): the navigator
// object spelled, then copied; the caret moved to the review cursor and its
// line read, in browse mode (the browse mode cursor) and in a focused field
// (its caret); in screen review, "No caret".
func TestE2ENavigatorRepeats(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/doc")
	b.active.Evaluate(`() => { document.getElementById('q').value = 'cats' }`)
	type step = struct {
		key  string
		want []string
	}
	check := func(steps []step) {
		t.Helper()
		for _, s := range steps {
			nvda, vo, _ := browseStep(t, b, press(s.key))
			if !reflect.DeepEqual(nvda, s.want) || len(vo) != 0 {
				t.Errorf("%s: NVDA %q (VoiceOver %q), want NVDA %q", s.key, nvda, vo, s.want)
			}
		}
	}

	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	check([]step{
		{"Control+Home", []string{"main landmark", "heading", "level 1", "Welcome"}},
		// The review cursor down two lines (the list), then the browse mode
		// cursor brought there: the list item can't take focus.
		{"Numpad9", []string{"Read the", "same page", "link", "terms", "first."}},
		{"Numpad9", []string{"list", "with 2 items", "bullet", "Apples"}},
		{"NVDA+Shift+NumpadSubtract", []string{"Move focus"}},
		{"NVDA+Shift+NumpadSubtract", []string{"list", "with 2 items", "bullet", "Apples"}},
		{"ArrowDown", []string{"bullet", "Pears"}},
		// Object navigation to the link.
		{"Control+Home", []string{"out of list", "heading", "level 1", "Welcome"}},
		{"NVDA+Numpad6", []string{"Read the"}},
		{"NVDA+Numpad6", []string{"terms", "link"}},
		// A query (OutputReason.QUERY): linked, not focused.
		{"NVDA+Numpad5", []string{"terms", "link", "linked"}},
		// Its name, then its text's line: "terms terms".
		{"NVDA+Numpad5", []string{"t", "e", "r", "m", "s", "space", "t", "e", "r", "m", "s"}},
		{"NVDA+Numpad5", []string{"Copied to clipboard: terms terms"}},
		{"NVDA+c", []string{"terms terms"}},
	})

	// A focused field in object review: its caret goes to the review cursor.
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	if err := b.active.Focus("#q"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	check([]step{
		{"NVDA+Numpad1", []string{"Object review", "cats"}},
		{"Numpad3", []string{"a"}},
		{"Numpad3", []string{"t"}},
		{"NVDA+Shift+NumpadSubtract", []string{"Move focus"}},
		{"NVDA+Shift+NumpadSubtract", []string{"cats"}},
	})
	if v, _ := b.active.Evaluate(`() => document.getElementById('q').selectionStart`); v != float64(2) && v != 2 {
		t.Errorf("caret at %v, want 2", v)
	}

	// The laptop layout: NVDA+Shift+Backspace.
	SetNVDAKeyboardLayout(b, preset.NVDAKeyboardLaptop)
	check([]step{
		{"NVDA+LeftArrow", []string{"a"}},
		{"NVDA+Shift+Backspace", []string{"Move focus"}},
		{"NVDA+Shift+Backspace", []string{"cats"}},
	})
	if v, _ := b.active.Evaluate(`() => document.getElementById('q').selectionStart`); v != float64(1) && v != 1 {
		t.Errorf("caret at %v, want 1", v)
	}

	// Screen review: its display model can't take a caret, "No caret".
	screen := false
	for range 3 {
		if nvda, _, _ := browseStep(t, b, press("NVDA+PageUp")); slices.Contains(nvda, "Screen review") {
			screen = true
			break
		}
	}
	if !screen {
		t.Fatal("NVDA+PageUp never reached screen review")
	}
	browseStep(t, b, press("NVDA+Shift+Backspace"))
	check([]step{{"NVDA+Shift+Backspace", []string{"No caret"}}})
	if v, _ := b.active.Evaluate(`() => document.getElementById('q').selectionStart`); v != float64(1) && v != 1 {
		t.Errorf("caret at %v, want 1 (unmoved)", v)
	}
}
