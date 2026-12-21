package session

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's speech dictionary dialogs, from its menu (Preferences > Speech
// dictionaries) and from a bound script: an entry added, edited and removed
// by keyboard, read with NVDA's labels; OK applies it, the page then spoken
// with it. NVDA's global commands work in the dialogs, a modal message box
// blocks NVDA+N, and no key reaches the page. VoiceOver hears none of it.
func TestE2ENVDASpeechDictDialogs(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/doc")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	b.active.Evaluate(`() => window.keys.splice(0)`)
	step := func(key string, want ...string) []string {
		t.Helper()
		nvda, vo, results := browseStep(t, b, press(key))
		if len(vo) != 0 {
			t.Errorf("%s: VoiceOver heard %q", key, vo)
		}
		if want != nil && !reflect.DeepEqual(nvda, want) {
			t.Errorf("%s: NVDA %q, want %q", key, nvda, want)
		}
		if len(results) != 1 {
			t.Fatalf("%s: results %q", key, results)
		}
		return append(nvda, results[0])
	}
	typeText := func(text string) {
		t.Helper()
		for _, r := range text {
			step(string(r), string(r))
		}
	}
	if got := step("Control+Home"); !slices.Contains(got, "Welcome") {
		t.Fatalf("Control+Home: %q, want Welcome", got)
	}

	// The menu's Default dictionary...: focus on the empty list.
	step("NVDA+n")
	step("p")
	step("d", "Default dictionary dot dot dot", "D")
	step("d", "Default Dictionary", "dialog", "Dictionary entries", "list", "Alt plus D")
	focus := step("NVDA+Tab")
	checkNVDAWindowGlobals(t, b, "Default Dictionary", focus[:len(focus)-1])
	// Add an entry.
	step("Alt+a", "Add Dictionary Entry", "dialog", "Pattern", "edit", "Alt plus P", "blank")
	typeText("welcome")
	step("Tab", "Replacement", "edit", "Alt plus R", "blank")
	typeText("greetings")
	step("Tab", "Comment", "edit", "Alt plus C", "blank")
	step("Tab", "Case sensitive", "check box", "not checked", "Alt plus S")
	step("Tab", "Type", "grouping", "Anywhere", "radio button", "checked", "Alt plus A", "1 of 7")
	step("ArrowDown", "Whole word", "radio button", "checked", "Alt plus W", "2 of 7")
	step("Enter", "Default Dictionary", "dialog", "Dictionary entries", "list", "Alt plus D",
		"Pattern: welcome; Replacement: greetings; case: off; Type: Whole word", "1 of 1")
	// Edit it: Enter on the entry.
	step("Enter", "Edit Dictionary Entry", "dialog", "Pattern", "edit", "Alt plus P", "welcome")
	step("Alt+r", "Replacement", "edit", "Alt plus R", "selected greetings")
	typeText("hello")
	step("Enter", "Default Dictionary", "dialog", "Dictionary entries", "list", "Alt plus D",
		"Pattern: welcome; Replacement: hello; case: off; Type: Whole word", "1 of 1")
	// OK applies it: the page is spoken with it.
	for range 5 {
		step("Tab")
	}
	if got := step("Enter"); !slices.Contains(got, "document") && !strings.Contains(got[len(got)-1], "back in the document") {
		t.Errorf("OK: %q", got)
	}
	want := []preset.NVDASpeechDictEntry{{Pattern: "welcome", Replacement: "hello", Type: preset.NVDADictWord}}
	if got := NVDASettings(b).DefaultDictionary; !reflect.DeepEqual(got, want) {
		t.Errorf("default dictionary after OK: %+v, want %+v", got, want)
	}
	if got := step("Control+Home"); !slices.Contains(got, "hello") || slices.Contains(got, "Welcome") {
		t.Errorf("Control+Home with the entry: %q, want hello for Welcome", got)
	}

	// A bound script opens the temporary dictionary's; input help names it.
	s := NVDASettings(b)
	s.Gestures = map[string]string{"kb:NVDA+shift+j": "activateTemporaryDictionaryDialog"}
	SetNVDASettings(b, &s)
	step("NVDA+1")
	step("NVDA+shift+j", "NVDA plus shift plus j", "Shows the NVDA temporary dictionary dialog")
	step("NVDA+1")
	step("NVDA+shift+j", "Temporary dictionary", "dialog", "Dictionary entries", "list", "Alt plus D")
	// Remove all asks; a modal message box blocks NVDA+N.
	for range 4 {
		step("Tab")
	}
	step("Space", "Remove all", "dialog", "Are you sure you want to remove all the entries in this dictionary?", "No", "button")
	step("NVDA+n", "Action unavailable while a dialog requires a response")
	step("Enter", "Temporary dictionary", "dialog", "Remove all", "button")
	step("Escape")
	if b.nvda.settingsPanel != nil {
		t.Fatal("the temporary dictionary dialog is still open after Escape")
	}

	// Remove the default dictionary's entry: Delete, then OK (its context
	// menu first).
	step("NVDA+n")
	step("p")
	step("d")
	step("d")
	step("ArrowDown", "Pattern: welcome; Replacement: hello; case: off; Type: Whole word", "1 of 1")
	// The list's context menu: Edit and Remove. Escape closes it; its E
	// is the Edit button.
	step("ContextMenu", "context", "menu")
	step("ArrowDown", "Edit", "E")
	step("ArrowDown", "Remove", "R")
	step("Escape", "Default Dictionary", "dialog", "Dictionary entries", "list", "Alt plus D",
		"Pattern: welcome; Replacement: hello; case: off; Type: Whole word", "1 of 1")
	step("Shift+F10", "context", "menu")
	step("e", "Edit Dictionary Entry", "dialog", "Pattern", "edit", "Alt plus P", "welcome")
	step("Escape", "Default Dictionary", "dialog", "Dictionary entries", "list", "Alt plus D",
		"Pattern: welcome; Replacement: hello; case: off; Type: Whole word", "1 of 1")
	step("Delete", "Dictionary entries", "list", "Alt plus D")
	for range 5 {
		step("Tab")
	}
	step("Space")
	if got := NVDASettings(b).DefaultDictionary; len(got) != 0 {
		t.Errorf("default dictionary after Delete and OK: %+v", got)
	}
	if got := step("Control+Home"); !slices.Contains(got, "Welcome") {
		t.Errorf("Control+Home without the entry: %q, want Welcome", got)
	}
	// The voice dictionary's is named by the ring's voice.
	step("NVDA+n")
	step("p")
	step("d")
	step("v", "Voice dictionary (oneCore-Microsoft David - English (United States) dot dic)", "dialog", "Dictionary entries", "list", "Alt plus D")
	step("Escape")
	// Alt+F4 (WM_CLOSE) is Cancel, as Escape: the entry dialog closes, back
	// on the list, then the dictionary dialog closes dropping the entry it
	// added, NVDA back in the document, the page spoken as before.
	step("NVDA+n")
	step("p")
	step("d")
	step("d", "Default Dictionary", "dialog", "Dictionary entries", "list", "Alt plus D")
	step("Alt+a", "Add Dictionary Entry", "dialog", "Pattern", "edit", "Alt plus P", "blank")
	typeText("welcome")
	step("Enter", "Default Dictionary", "dialog", "Dictionary entries", "list", "Alt plus D",
		"Pattern: welcome; case: off; Type: Anywhere", "1 of 1")
	step("Enter", "Edit Dictionary Entry", "dialog", "Pattern", "edit", "Alt plus P", "welcome")
	step("Alt+F4", "Default Dictionary", "dialog", "Dictionary entries", "list", "Alt plus D",
		"Pattern: welcome; case: off; Type: Anywhere", "1 of 1")
	if got := step("Alt+F4"); !slices.Contains(got, "document") || b.nvda.settingsPanel != nil || len(NVDASettings(b).DefaultDictionary) != 0 {
		t.Errorf("Alt+F4 in the dictionary dialog: %q, entries %+v", got, NVDASettings(b).DefaultDictionary)
	}
	if got := step("Control+Home"); !slices.Contains(got, "Welcome") {
		t.Errorf("Control+Home after Alt+F4: %q, want Welcome", got)
	}
	if v, err := b.active.Evaluate(`() => window.keys.join(",")`); err != nil || v != "" {
		t.Errorf("the page got %v (%v), want no key", v, err)
	}
}
