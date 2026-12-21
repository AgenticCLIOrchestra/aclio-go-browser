package session

import (
	"reflect"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// NVDA's Elements List on /doc: it opens on links, in the tree; Shift+Tab
// reaches the type radio buttons, the arrows choose headings (nested by
// level); Enter moves to the selected heading; opened again, it is on
// headings, at the cursor; typing in the filter field filters the tree;
// Escape goes back to the document.
func TestE2EElementsList(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/doc")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	for _, c := range []struct {
		do   action.Action
		want []string
	}{
		{press("NVDA+F7"), []string{"Elements List", "dialog", "tree view", "level 1", "terms; same page", "1 of 1"}},
		// The access key is spoken as NVDA's getKeyboardShortcutsSpeech does,
		// "+" through its symbol processing.
		{press("Shift+Tab"), []string{"Type:", "grouping", "Links", "radio button", "checked", "Alt plus K", "1 of 5"}},
		{press("ArrowDown"), []string{"Headings", "radio button", "checked", "Alt plus H", "2 of 5"}},
		// Level 1 as last said (the link's, NVDA's oldTreeLevel, across the
		// radio buttons): last.
		{press("Tab"), []string{"tree view", "Welcome", "expanded", "1 of 1", "level 1"}},
		{press("ArrowDown"), []string{"level 2", "Search", "1 of 1"}},
		// Read as quick navigation reads it, from the cursor's containers
		// (the top line's: no list to leave).
		{press("Enter"), []string{"Search", "heading", "level 2"}},
		{press("NVDA+F7"), []string{"Elements List", "dialog", "tree view", "Search", "1 of 1", "level 2"}}, // level 2 as last said
		{press("Tab"), []string{"Filter by:", "edit", "Alt plus Y", "blank"}},
		{typeKeys("wel"), []string{"w", "e", "l"}},
		{press("Shift+Tab"), []string{"tree view", "level 1", "Welcome", "1 of 1"}},
		{press("Escape"), []string{"Doc", "document", "heading", "level 2", "Search"}},
	} {
		nvda, vo, _ := browseStep(t, b, c.do)
		if !reflect.DeepEqual(nvda, c.want) || len(vo) != 0 {
			t.Errorf("%v %+v: NVDA %q (VoiceOver %q), want %q", c.do.Type, c.do.Data, nvda, vo, c.want)
		}
	}
	if got := NVDAMode(b); got != action.NVDAModeBrowse {
		t.Errorf("mode = %q", got)
	}

	// NVDA's global commands run in the Elements List (see nvdawindow.go),
	// the report commands at its focused control: the filter field's text,
	// with no selection.
	browseStep(t, b, press("NVDA+F7"), press("Tab"), typeKeys("se"))
	checkNVDAWindowGlobals(t, b, "Elements List", []string{"Filter by:", "edit", "focused", "Alt plus Y", "se"})
	// NVDA+X pressed twice would open a message window over the dialog:
	// not simulated, so the dialog keeps the keys and no window opens.
	// Repeats count only within one batch: the first press speaks, the second
	// says nothing.
	if nvda, vo, _ := browseStep(t, b, press("NVDA+x"), press("NVDA+x")); !reflect.DeepEqual(nvda, []string{"Speech mode talk"}) || len(vo) != 0 {
		t.Errorf("second NVDA+X in the Elements List: NVDA %q (VoiceOver %q), want only the first press's speech", nvda, vo)
	}
	if st := b.nvda; st == nil || st.message != nil || st.dialog == nil {
		t.Errorf("second NVDA+X: message window opened over the dialog")
	}
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"NVDA+ArrowUp", []string{"se"}},
		{"NVDA+Shift+ArrowUp", []string{"No selection"}},
	} {
		if nvda, vo, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) || len(vo) != 0 {
			t.Errorf("%s in the filter field: NVDA %q (VoiceOver %q), want %q", s.key, nvda, vo, s.want)
		}
	}
	// The review cursor and object navigation (see winreview.go): the
	// filter field's text, the dialog above it, its Type grouping first
	// inside, the radio buttons in it; NVDA+NumpadMinus back to the field.
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"Numpad8", []string{"se"}},
		{"Numpad1", []string{"s"}}, // Numpad8 left it at the caret's character, the last
		{"NVDA+Numpad8", []string{"Elements List", "dialog"}},
		{"NVDA+Numpad2", []string{"Type:", "grouping"}},
		{"NVDA+Numpad2", []string{"Links", "radio button", "not checked", "Alt plus K", "1 of 5"}},
		{"Numpad8", []string{"Links"}},
		{"NVDA+Numpad6", []string{"Headings", "radio button", "checked", "Alt plus H", "2 of 5"}},
		{"NVDA+Numpad8", []string{"Type:", "grouping"}},
		{"NVDA+Numpad5", []string{"Type:", "grouping"}},
		{"NVDA+NumpadSubtract", []string{"Move to focus", "Filter by:", "edit", "Alt plus Y", "se"}},
	} {
		if nvda, vo, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) || len(vo) != 0 {
			t.Errorf("%s in the Elements List: NVDA %q (VoiceOver %q), want %q", s.key, nvda, vo, s.want)
		}
	}
	if st := b.nvda; st == nil || st.dialog == nil {
		t.Fatal("the review keys closed the Elements List")
	}
	if nvda, _, _ := browseStep(t, b, press("Escape")); len(nvda) == 0 || nvda[0] != "Doc" {
		t.Errorf("Escape after the global commands: NVDA %q, want the document", nvda)
	}

	// Alt+F4 (WM_CLOSE) closes it as Escape, its Cancel button, does: NVDA
	// says the same, back in the document, and the page gets no keydown.
	if _, err := b.active.Evaluate(`() => { window.keydowns = 0; addEventListener("keydown", () => window.keydowns++, true); }`); err != nil {
		t.Fatal(err)
	}
	escNVDA, _, escResults := browseStep(t, b, press("NVDA+F7"), press("Tab"), typeKeys("se"), press("Escape"))
	nvda, vo, results := browseStep(t, b, press("NVDA+F7"), press("Tab"), typeKeys("se"), press("Alt+F4"))
	if !reflect.DeepEqual(nvda, escNVDA) || len(vo) != 0 || len(nvda) == 0 || results[len(results)-1] != escResults[len(escResults)-1] {
		t.Errorf("Alt+F4 in the Elements List: NVDA %q (VoiceOver %q), results %q; after Escape NVDA %q, results %q", nvda, vo, results, escNVDA, escResults)
	}
	if st := b.nvda; st == nil || st.dialog != nil || NVDAMode(b) != action.NVDAModeBrowse {
		t.Error("Alt+F4 left the Elements List open, or out of browse mode")
	}
	if v, err := b.active.Evaluate(`() => window.keydowns`); err != nil || (v != 0 && v != 0.0) {
		t.Errorf("the page got %v keydowns (%v)", v, err)
	}
}

// The Landmarks type: a landmark by its name and landmark word, a named
// region (<section aria-label> and role="region") by its name alone, as
// NVDA's aria.landmarkRoles has no region.
func TestE2EElementsListRegions(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, `<!doctype html><title>Regions</title><nav aria-label="Primary"><a href="#a">A</a></nav><section aria-label="Sales"><p>x</p></section><div role="region" aria-label="Stats"><p>y</p></div>`), "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	browseStep(t, b, press("NVDA+F7"), press("Alt+D"))
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"Tab", []string{"tree view", "Primary; navigation", "1 of 3", "level 1"}},
		{"ArrowDown", []string{"Sales", "2 of 3", "level 1"}},
		{"ArrowDown", []string{"Stats", "3 of 3", "level 1"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(c.key)); !reflect.DeepEqual(nvda, c.want) {
			t.Errorf("%s: NVDA %q, want %q", c.key, nvda, c.want)
		}
	}
}

// typeKeys types text into whatever has the keys (no target).
func typeKeys(text string) action.Action {
	return action.Action{Type: action.TypeType, Data: action.Typing{Text: text}}
}

// In the tree, typing a letter selects the next element starting with it;
// letters typed together search for what they spell.
func TestE2EElementsListSearch(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/doc")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	browseStep(t, b, press("NVDA+F7"), press("Alt+F")) // form fields: "Query; edit", "Go; button"
	browseStep(t, b, press("Tab"))
	if nvda, _, _ := browseStep(t, b, press("g")); !reflect.DeepEqual(nvda, []string{"Go; button", "2 of 2", "level 1"}) {
		t.Errorf("g: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, typeKeys("qu")); !reflect.DeepEqual(nvda, []string{"Query; edit", "1 of 2", "level 1"}) {
		t.Errorf("qu: NVDA %q", nvda)
	}
	// NVDA's global commands run in the tree (see nvdawindow.go): NVDA+Up
	// arrow the tree item's text (its name), NVDA+Shift+Up arrow no
	// selection; the search goes on after them.
	checkNVDAWindowGlobals(t, b, "Elements List", []string{"Query; edit", "tree view item", "focused", "1 of 2", "level 1"})
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"NVDA+ArrowUp", []string{"Query; edit"}},
		{"NVDA+Shift+ArrowUp", []string{"No selection"}},
	} {
		if nvda, vo, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) || len(vo) != 0 {
			t.Errorf("%s in the tree: NVDA %q (VoiceOver %q), want %q", s.key, nvda, vo, s.want)
		}
	}
	// F2: NVDA vetoes renaming a web page's element, silently.
	if nvda, _, results := browseStep(t, b, press("F2")); len(nvda) != 0 || len(results) != 1 || !strings.Contains(results[0], "renamed") {
		t.Errorf("F2: NVDA %q, results %q", nvda, results)
	}
	// Enter on a form field moves to it; in browse mode the cursor goes there.
	if nvda, _, _ := browseStep(t, b, press("Enter")); !reflect.DeepEqual(nvda, []string{"Query", "edit"}) {
		t.Errorf("Enter: NVDA %q", nvda)
	}
	if got := NVDAMode(b); got != action.NVDAModeBrowse {
		t.Errorf("mode after moving to the field = %q, want browse (moving doesn't focus it)", got)
	}
}
