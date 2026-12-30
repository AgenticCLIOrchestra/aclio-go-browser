package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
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
		// Each run of the same key in one batch of actions: NVDA counts a
		// repeat only within multiPressTimeout.
		for i := 0; i < len(steps); {
			var presses []action.Action
			want := []string{}
			j := i
			for ; j < len(steps) && steps[j].key == steps[i].key; j++ {
				presses = append(presses, press(steps[j].key))
				want = append(want, steps[j].want...)
			}
			nvda, vo, _ := browseStep(t, b, presses...)
			if len(want) == 1 && strings.HasPrefix(want[0], fontPlaceholder) {
				nvda = withoutFont(nvda)
			}
			if !reflect.DeepEqual(nvda, want) || len(vo) != 0 {
				t.Errorf("%s ×%d: NVDA %q (VoiceOver %q), want NVDA %q", steps[i].key, j-i, nvda, vo, want)
			}
			i = j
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
	// Simple review mode off (reviewCursor.simpleReviewMode): the plain
	// tree, the paragraph an object of its own, next and previous staying
	// among siblings; the flattened view is still simple.
	off := preset.NVDADefaults()
	off.SimpleReviewMode = false
	SetNVDASettings(b, &off)
	check([]step{
		{"NVDA+Numpad8", []string{"main landmark"}},
		{"NVDA+Numpad2", []string{"Welcome", "heading", "level 1"}},
		{"NVDA+Numpad6", []string{"paragraph"}},
		{"NVDA+Numpad2", []string{"Read the"}},
		{"NVDA+Numpad4", []string{"No previous"}},
		{"NVDA+Numpad6", []string{"terms", "link"}},
		{"NVDA+Numpad6", []string{"first."}},
		{"NVDA+Numpad6", []string{"No next"}},
		{"NVDA+Numpad8", []string{"paragraph"}},
		{"NVDA+Numpad9", []string{"Welcome"}}, // the heading's text, as simple review mode has it
		{"NVDA+Numpad3", []string{"Read the"}},
		{"NVDA+NumpadSubtract", []string{"Move to focus", "Query", "edit", "cats"}},
	})
	SetNVDASettings(b, nil)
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
	// Simple review mode off, on the laptop keys: the plain tree too.
	SetNVDASettings(b, &off)
	check([]step{
		{"NVDA+Shift+DownArrow", []string{"Welcome", "heading", "level 1"}},
		{"NVDA+Shift+RightArrow", []string{"paragraph"}},
		{"NVDA+Shift+DownArrow", []string{"Read the"}},
		{"NVDA+Shift+UpArrow", []string{"paragraph"}},
		{"NVDA+Shift+LeftArrow", []string{"Welcome", "heading", "level 1"}},
	})

	// A message window's web view is a browse mode document (a tree
	// interceptor): document review reads the message there, from the
	// navigator object's line (review.getDocumentPosition); on its buttons
	// there is none, and NVDA+Numpad7 / 1 skip it.
	SetNVDASettings(b, nil)
	SetNVDAKeyboardLayout(b, preset.NVDAKeyboardDesktop)
	b.announcer.mu.Lock()
	openBrowseable(b.announcer, "NVDA Message", "First line\nSecond line")
	b.announcer.mu.Unlock()
	browseStep(t, b)
	check([]step{
		{"NVDA+Numpad7", []string{"Document review", "First line"}},
		{"Numpad9", []string{"Second line"}},
		{"Numpad9", []string{"Bottom", "Second line"}},
		{"Numpad6", []string{"line"}},
		{"Numpad4", []string{"Second"}},
		{"NVDA+Numpad7", []string{"Screen review", "blank"}},
		{"NVDA+Numpad1", []string{"Document review", "First line"}},
		{"NVDA+Numpad1", []string{"Object review", "NVDA Message"}},
		{"Tab", []string{"Copy", "button", "Alt plus C"}},
		{"NVDA+Numpad7", []string{"Screen review", "blank"}},
		{"NVDA+Numpad1", []string{"Object review", "Copy"}},
		{"NVDA+Numpad1", []string{"No previous review mode"}},
	})
	browseStep(t, b, press("Escape"))

	// Say all moves the review position to the caret's line without leaving
	// object review (api.setReviewPosition): Numpad8 reads that line.
	b.announcer.mu.Lock()
	openBrowseable(b.announcer, "NVDA Message", "First line\nSecond line\nThird")
	b.announcer.mu.Unlock()
	browseStep(t, b)
	check([]step{
		{"Numpad8", []string{"Third"}},
		{"Numpad7", []string{"Second line"}},
	})
	browseStep(t, b, press("NVDA+ArrowDown"))
	check([]step{
		{"Numpad8", []string{"Third"}},
		// Moving the navigator object clears the review position.
		{"NVDA+Numpad8", []string{"NVDA Message", "dialog"}},
		{"NVDA+Numpad2", []string{"NVDA Message", "document"}},
		{"Numpad8", []string{"NVDA Message"}},
	})
}

// Object navigation speaks each object with OutputReason.FOCUS, but NVDA
// says "not selected" only for one that is SELECTABLE and FOCUSABLE
// (_processNegativeStates): a row or an option with aria-selected and no
// tabindex can't take focus (Chromium gives it no STATE_SYSTEM_FOCUSABLE),
// so it gets none; with tabindex it does, and so does an ARIA grid cell
// without (ia2Web makes an xml-roles gridcell FOCUSABLE). VoiceOver hears
// none of NVDA's keys.
func TestE2ENavigatorSelectable(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<button id="start">Start</button>'
		+ '<div role="grid" aria-label="Inbox">'
		+ '<div role="row" aria-selected="false"><span role="gridcell" aria-selected="false">Ann</span><span role="gridcell" aria-selected="false" tabindex="-1">Hi</span></div>'
		+ '<div role="row" tabindex="-1" aria-selected="false"><span role="gridcell">Bo</span></div>'
		+ '</div>'
		+ '<div role="listbox" aria-label="Fruit"><div role="option" aria-selected="false">Apple</div><div role="option" tabindex="-1" aria-selected="false">Pear</div></div>'
		+ '<div role="listbox" aria-label="Veg" tabindex="0" aria-activedescendant="o1"><div role="option" id="o1" aria-selected="false">Leek</div><div role="option" id="o2" aria-selected="false">Kale</div></div>'
		+ '<input role="combobox" aria-label="Pick" aria-controls="lb" aria-activedescendant="c1">'
		+ '<div role="listbox" id="lb" aria-label="Pick list"><div role="option" id="c1" aria-selected="false">Fig</div><div role="option" id="c2" aria-selected="false">Plum</div></div>'
		+ '<span role="GridCell" aria-selected="false">Cy</span>';
		document.getElementById('start').focus()`))
	browseStep(t, b)
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"NVDA+Numpad6", []string{"Inbox", "table"}},
		{"NVDA+Numpad3", []string{"Ann Hi", "row"}},
		{"NVDA+Numpad3", []string{"Ann", "not selected"}},
		{"NVDA+Numpad6", []string{"Hi", "not selected"}},
		{"NVDA+Numpad8", []string{"Ann Hi", "row"}},
		{"NVDA+Numpad6", []string{"Bo", "row", "not selected"}},
		{"NVDA+Numpad8", []string{"Inbox", "table"}},
		{"NVDA+Numpad6", []string{"Fruit", "list"}},
		{"NVDA+Numpad3", []string{"Apple", "1 of 2"}},
		{"NVDA+Numpad6", []string{"Pear", "not selected", "2 of 2"}},
		{"NVDA+Numpad8", []string{"Fruit", "list"}},
		{"NVDA+Numpad6", []string{"Veg", "list"}},
		{"NVDA+Numpad3", []string{"Leek", "not selected", "1 of 2"}},
		{"NVDA+Numpad6", []string{"Kale", "not selected", "2 of 2"}},
		{"NVDA+Numpad8", []string{"Veg", "list"}},
		{"NVDA+Numpad6", []string{"Pick", "combo box", "editable", "opens list", "blank"}},
		{"NVDA+Numpad6", []string{"Pick list", "list"}},
		{"NVDA+Numpad3", []string{"Fig", "not selected", "1 of 2"}},
		{"NVDA+Numpad6", []string{"Plum", "not selected", "2 of 2"}},
		{"NVDA+Numpad8", []string{"Pick list", "list"}},
		{"NVDA+Numpad6", []string{"Cy"}},
	} {
		if nvda, vo, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) || len(vo) != 0 {
			t.Errorf("%s: NVDA %q (VoiceOver %q), want NVDA %q", s.key, nvda, vo, s.want)
		}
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
		// Each run of the same key in one batch of actions: NVDA counts a
		// repeat only within multiPressTimeout.
		for i := 0; i < len(steps); {
			var presses []action.Action
			want := []string{}
			j := i
			for ; j < len(steps) && steps[j].key == steps[i].key; j++ {
				presses = append(presses, press(steps[j].key))
				want = append(want, steps[j].want...)
			}
			nvda, vo, _ := browseStep(t, b, presses...)
			if !reflect.DeepEqual(nvda, want) || len(vo) != 0 {
				t.Errorf("%s ×%d: NVDA %q (VoiceOver %q), want NVDA %q", steps[i].key, j-i, nvda, vo, want)
			}
			i = j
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

	// Simple review mode off: the paragraph is the link's parent, an object
	// of its own, said and reported (NVDA+Numpad5) by its role.
	off := preset.NVDADefaults()
	off.SimpleReviewMode = false
	SetNVDASettings(b, &off)
	check([]step{
		{"NVDA+Numpad8", []string{"paragraph"}},
		{"NVDA+Numpad5", []string{"paragraph"}},
		{"NVDA+Numpad6", []string{"list"}}, // its next sibling
	})
	SetNVDASettings(b, nil)

	// A focused field in object review: its caret goes to the review cursor.
	// Focused in focus mode, object review (api.setNavigatorObject), the
	// review cursor at the caret: after the text set, then where Home took
	// it (handleCaretMove).
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	if err := b.active.Focus("#q"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	check([]step{
		{"NVDA+Numpad1", []string{"No previous review mode"}},
		{"Numpad5", []string{"cats"}},
	})
	// Home reaches the field (VoiceOver echoes it, as it always did).
	if nvda, _, _ := browseStep(t, b, press("Home")); !reflect.DeepEqual(nvda, []string{"c"}) {
		t.Errorf("Home: NVDA %q, want c", nvda)
	}
	check([]step{
		{"Numpad2", []string{"c"}},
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
	if nvda, _, _ := browseStep(t, b, press("NVDA+Shift+Backspace"), press("NVDA+Shift+Backspace")); len(nvda) == 0 || nvda[len(nvda)-1] != "No caret" {
		t.Errorf("NVDA+Shift+Backspace pressed twice in screen review: NVDA %q, want No caret last", nvda)
	}
	if v, _ := b.active.Evaluate(`() => document.getElementById('q').selectionStart`); v != float64(1) && v != 1 {
		t.Errorf("caret at %v, want 1 (unmoved)", v)
	}
}

// Object review of the focused field (review.getObjectPosition,
// handleCaretMove): the review cursor at its caret, following it as keys
// move it or typing does, unless followCaret is off (NVDA+6); a textarea
// reviewed by line. VoiceOver, with no review cursor, says nothing.
func TestE2EReviewFieldCaret(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Fields</title><input aria-label="Name">
<textarea aria-label="Notes" rows="4" cols="40">First line
Second line
Third line</textarea>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	type step = struct {
		key  string
		want []string
	}
	check := func(steps []step) {
		t.Helper()
		for _, s := range steps {
			nvda, vo, _ := browseStep(t, b, press(s.key))
			// VoiceOver has no review cursor: a review key says nothing to
			// it; a key reaching the field is echoed as it always was.
			review := strings.HasPrefix(s.key, "Numpad") || strings.HasPrefix(s.key, "NVDA+")
			if !reflect.DeepEqual(nvda, s.want) || review && len(vo) != 0 {
				t.Errorf("%s: NVDA %q (VoiceOver %q), want NVDA %q", s.key, nvda, vo, s.want)
			}
		}
	}

	// Typing: the review cursor follows the caret to the last word; NVDA+6
	// (followCaret off) leaves it where it is.
	browseStep(t, b, nvdaMode(action.NVDAModeFocus), press("Tab"))
	browseStep(t, b, typeKeys("hello world"))
	check([]step{
		{"Numpad5", []string{"world"}},
		{"Numpad4", []string{"hello"}},
		{"End", []string{"blank"}},
		{"Numpad5", []string{"world"}},
		{"NVDA+6", []string{"caret moves review cursor off"}},
		{"Home", []string{"h"}},
		{"Numpad5", []string{"world"}},
		{"NVDA+6", []string{"caret moves review cursor on"}},
		{"ArrowRight", []string{"e"}},
		{"Numpad2", []string{"e"}},
	})

	// A textarea: by line, the review cursor starting at the caret's and
	// following it.
	browseStep(t, b, press("Tab"))
	b.active.Evaluate(`() => document.activeElement.setSelectionRange(14, 14)`)
	check([]step{
		{"Numpad8", []string{"Second line"}},
		{"Numpad9", []string{"Third line"}},
		{"Numpad9", []string{"Bottom", "Third line"}},
		{"Numpad7", []string{"Second line"}},
		{"Numpad7", []string{"First line"}},
		{"Numpad7", []string{"Top", "First line"}},
		{"Control+End", []string{"Third line"}},
		{"Numpad8", []string{"Third line"}},
	})
}
