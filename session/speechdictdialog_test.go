package session

import (
	"reflect"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's speech dictionary dialogs (gui/speechDict.py): the dictionary
// dialog opens on its "Dictionary entries" list; Add opens the entry
// dialog on its Pattern field, whose OK checks the entry ("Dictionary Entry
// Error", focus back to the field at fault) and puts it in the list,
// selected; Enter on an entry edits it, Delete and Remove remove it, Remove
// all asks first; OK applies the list to the dictionary, Cancel drops it.
// Speech dictionary processing is off while one is open.
func TestSpeechDictDialog(t *testing.T) {
	b := &Browser{}
	a := &announcer{nvda: nvdaOf(b)}
	a.last = &preset.FocusedElement{} // focus mode with an announced element: closing needs no page
	step := func(k string, want ...string) string {
		t.Helper()
		from := len(a.said)
		result := settingsPanelKeyPressed(a, &vbuf{}, parseKey(k))
		if got := preset.NVDASaid(a.said[from:]); want != nil && !reflect.DeepEqual(got, want) {
			t.Errorf("%s: NVDA said %q, want %q", k, got, want)
		}
		return result
	}
	open := func(kind dictKind, want ...string) {
		t.Helper()
		from := len(a.said)
		openDictDialog(a, kind)
		if got := preset.NVDASaid(a.said[from:]); !reflect.DeepEqual(got, want) {
			t.Errorf("open: NVDA said %q, want %q", got, want)
		}
	}
	focusOn := func(i int) {
		t.Helper()
		for n := 0; a.nvda.settingsPanel.focus != i; n++ {
			if n > 10 {
				t.Fatalf("Tab never reached control %d", i)
			}
			settingsPanelKeyPressed(a, &vbuf{}, parseKey("Tab"))
		}
	}

	open(dictDefault, "Default Dictionary", "dialog", "Dictionary entries", "list", "Alt plus D")
	if !speechDictsOff(a.nvda) {
		t.Error("speech dictionaries are processed while the dialog is open")
	}
	d := a.nvda.settingsPanel
	if got, want := settingsWindow(nil, d).title, "Default Dictionary"; got != want {
		t.Errorf("title %q, want %q", got, want)
	}
	// Add: the entry dialog, focus on Pattern.
	step("Alt+A", "Add Dictionary Entry", "dialog", "Pattern", "edit", "Alt plus P", "blank")
	for _, k := range []string{"l", "o", "l"} {
		step(k, k)
	}
	step("Tab", "Replacement", "edit", "Alt plus R", "blank")
	for _, k := range []string{"x", "y"} {
		step(k)
	}
	step("Tab", "Comment", "edit", "Alt plus C", "blank")
	step("Tab", "Case sensitive", "check box", "not checked", "Alt plus S")
	step("Tab", "Type", "grouping", "Anywhere", "radio button", "checked", "Alt plus A", "1 of 7")
	step("ArrowDown", "Whole word", "radio button", "checked", "Alt plus W", "2 of 7")
	step("Alt+N", "End of word", "radio button", "checked", "Alt plus N", "5 of 7")
	step("Alt+W", "Whole word", "radio button", "checked", "Alt plus W", "2 of 7")
	// Alt+S: Case sensitive and Start of word share it, each press going to
	// the next one, wrapping.
	step("Alt+S", "Start of word", "radio button", "checked", "Alt plus S", "4 of 7")
	step("Alt+S", "Case sensitive", "check box", "not checked", "Alt plus S")
	step("Alt+W", "Type", "grouping", "Whole word", "radio button", "checked", "Alt plus W", "2 of 7")
	// OK: back in the list, the entry added, selected and focused.
	step("Enter", "Default Dictionary", "dialog", "Dictionary entries", "list", "Alt plus D",
		"Pattern: lol; Replacement: xy; case: off; Type: Whole word", "1 of 1")
	if len(a.nvda.settings.DefaultDictionary) != 0 {
		t.Error("the entry was applied before OK")
	}
	// Enter on it edits it, its pattern not selected (SetFocus).
	step("Enter", "Edit Dictionary Entry", "dialog", "Pattern", "edit", "Alt plus P", "lol")
	step("Tab", "Replacement", "edit", "Alt plus R", "selected xy")
	step("l", "l")
	step("Alt+C")
	for _, k := range []string{"h", "i"} {
		step(k)
	}
	step("Enter", "Default Dictionary", "dialog", "Dictionary entries", "list", "Alt plus D",
		"hi; Pattern: lol; Replacement: l; case: off; Type: Whole word", "1 of 1")
	// The list's context menu (onContextMenu): Edit and Remove; Escape
	// closes it, nothing changed, focus back on the list.
	if got := step("Applications", "context", "menu"); !strings.Contains(got, "Edit, Remove") || d.menu == nil {
		t.Errorf("context menu: %q", got)
	}
	step("ArrowDown", "Edit", "E")
	step("ArrowDown", "Remove", "R")
	step("ArrowDown", "Edit", "E") // wrapping
	step("Escape", "Default Dictionary", "dialog", "Dictionary entries", "list", "Alt plus D",
		"hi; Pattern: lol; Replacement: l; case: off; Type: Whole word", "1 of 1")
	if d.menu != nil || len(d.dict.entries) != 1 || d.focus != dictList {
		t.Errorf("after Escape: menu %v, %d entries, focus %d", d.menu, len(d.dict.entries), d.focus)
	}
	// Its E (Shift+F10 pops it up too) is the Edit button: the entry dialog.
	step("Shift+F10", "context", "menu")
	step("e", "Edit Dictionary Entry", "dialog", "Pattern", "edit", "Alt plus P", "lol")
	step("Escape", "Default Dictionary", "dialog", "Dictionary entries", "list", "Alt plus D",
		"hi; Pattern: lol; Replacement: l; case: off; Type: Whole word", "1 of 1")
	// Cancel in the entry dialog changes nothing, focus going back where
	// it was.
	step("Tab", "Add", "button", "Alt plus A")
	step("Enter", "Add Dictionary Entry", "dialog", "Pattern", "edit", "Alt plus P", "blank")
	step("Escape", "Default Dictionary", "dialog", "Add", "button", "Alt plus A")
	// OK applies the list.
	focusOn(panelOK)
	if got := step("Space"); !strings.Contains(got, "applied") {
		t.Errorf("OK: %q", got)
	}
	if a.nvda.settingsPanel != nil || speechDictsOff(a.nvda) {
		t.Fatal("the dialog is still open after OK")
	}
	want := []preset.NVDASpeechDictEntry{{Pattern: "lol", Replacement: "l", Comment: "hi", Type: preset.NVDADictWord}}
	if got := a.nvda.settings.DefaultDictionary; !reflect.DeepEqual(got, want) {
		t.Errorf("after OK: %+v, want %+v", got, want)
	}

	// The entry dialog's errors, focus going back to the field at fault.
	open(dictTemporary, "Temporary dictionary", "dialog", "Dictionary entries", "list", "Alt plus D")
	step("Alt+A")
	step("Tab")
	step("Enter", "Dictionary Entry Error", "dialog", "A pattern is required.", "OK", "button")
	step("Enter", "Add Dictionary Entry", "dialog", "Pattern", "edit", "Alt plus P", "blank")
	d = a.nvda.settingsPanel
	d.texts[entryPattern], d.texts[entryReplacement] = "(a", "x"
	step("Alt+E", "Type", "grouping", "Regular expression", "radio button", "checked", "Alt plus E", "6 of 7")
	if got := step("Enter"); !strings.Contains(got, `Regular Expression error in the pattern field: \"`) {
		t.Errorf("a pattern that doesn't compile: %q", got)
	}
	step("Enter")
	if d.focus != entryPattern {
		t.Errorf("after the pattern error, focus on %d, want the pattern", d.focus)
	}
	d.texts[entryPattern], d.texts[entryReplacement] = "(a)", `\2`
	if got := step("Enter"); !strings.Contains(got, `Regular Expression error in the replacement field: \"`) {
		t.Errorf("a bad group reference: %q", got)
	}
	step("Enter", "Add Dictionary Entry", "dialog", "Replacement", "edit", "Alt plus R", "2") // "\\" isn't spoken at level some
	d.texts[entryReplacement] = `\1\1`
	step("Enter", "Temporary dictionary", "dialog", "Dictionary entries", "list", "Alt plus D",
		"Pattern: (a); Replacement: 1 1; case: off; Type: Regular expression", "1 of 1")
	// The context menu's Remove removes the selected entry, focus on the
	// list (nothing selected); its Edit then does nothing.
	step("Applications", "context", "menu")
	if got := step("r", "Temporary dictionary", "dialog", "Dictionary entries", "list", "Alt plus D"); !strings.Contains(got, "removed the entry") || len(d.dict.entries) != 0 {
		t.Errorf("the context menu's Remove: %q, %d entries", got, len(d.dict.entries))
	}
	step("Applications", "context", "menu")
	step("ArrowDown", "Edit", "E")
	if got := step("Enter", "Temporary dictionary", "dialog", "Dictionary entries", "list", "Alt plus D"); !strings.Contains(got, "no entry is selected") || d.dict.entry != nil {
		t.Errorf("the context menu's Edit with no entry: %q", got)
	}
	step("Escape")
	if len(a.nvda.settings.TemporaryDictionary) != 0 {
		t.Errorf("Cancel applied the entry: %+v", a.nvda.settings.TemporaryDictionary)
	}

	// Delete removes the selected entry; Remove all asks first, No the
	// default.
	open(dictDefault, "Default Dictionary", "dialog", "Dictionary entries", "list", "Alt plus D")
	step("ArrowDown", "hi; Pattern: lol; Replacement: l; case: off; Type: Whole word", "1 of 1")
	step("Delete", "Dictionary entries", "list", "Alt plus D")
	step("Escape")
	if len(a.nvda.settings.DefaultDictionary) != 1 {
		t.Error("Cancel applied the removal")
	}
	open(dictDefault, "Default Dictionary", "dialog", "Dictionary entries", "list", "Alt plus D")
	focusOn(dictRemoveAllButton)
	step("Space", "Remove all", "dialog", "Are you sure you want to remove all the entries in this dictionary?", "No", "button")
	step("Enter", "Default Dictionary", "dialog", "Remove all", "button")
	step("Space")
	step("Tab", "Yes", "button")
	step("Enter", "Default Dictionary", "dialog", "Dictionary entries", "list", "Alt plus D")
	focusOn(panelOK)
	step("Enter")
	if len(a.nvda.settings.DefaultDictionary) != 0 {
		t.Errorf("Remove all and OK left %+v", a.nvda.settings.DefaultDictionary)
	}

	// The voice dictionary is the ring's voice's.
	// Spoken with no dictionary, the builtin one included: "oneCore" isn't
	// split.
	open(dictVoice, "Voice dictionary (oneCore-Microsoft David - English (United States) dot dic)", "dialog",
		"Dictionary entries", "list", "Alt plus D")
	if got, want := settingsWindow(nil, a.nvda.settingsPanel).title, "Voice dictionary (oneCore-Microsoft David - English (United States).dic)"; got != want {
		t.Errorf("voice dictionary title %q, want %q", got, want)
	}
	step("Alt+A")
	step("q")
	step("Enter")
	// Opening it again goes back to it; another one alongside isn't
	// simulated.
	if got := dictCommand(a, &vbuf{}, dictVoice); !strings.Contains(got, "already open") {
		t.Errorf("the voice dictionary again: %q", got)
	}
	if got := dictCommand(a, &vbuf{}, dictDefault); !strings.Contains(got, "isn't simulated") || a.nvda.settingsPanel.dict.kind != dictVoice {
		t.Errorf("the default dictionary over it: %q", got)
	}
	step("Enter") // Edit
	step("Escape")
	focusOn(panelOK)
	step("Enter")
	if got := a.nvda.settings.VoiceDictionaries[ringVoices[0]]; !reflect.DeepEqual(got, []preset.NVDASpeechDictEntry{{Pattern: "q"}}) {
		t.Errorf("voice dictionary after OK: %+v", got)
	}
	if got := preset.NVDAProcessSpeechDicts(a.nvda.settings, ringVoices[0], "Q"); got != "" {
		t.Errorf("the voice dictionary processes Q to %q, want it removed", got)
	}

	// Alt+F4 (WM_CLOSE) is Cancel, as Escape (wxDialog's close handler):
	// the entry dialog closes, focus back on Add; then the dictionary dialog
	// closes, dropping the entry it added, NVDA speaking focus back in the
	// document. NVDA says the same for either key, and the results match.
	type closed struct {
		said    []string
		results []string
	}
	closeWith := func(key string) closed {
		t.Helper()
		var c closed
		open(dictTemporary, "Temporary dictionary", "dialog", "Dictionary entries", "list", "Alt plus D")
		step("Alt+A")
		step("q")
		step("Enter")
		step("Tab", "Add", "button", "Alt plus A")
		step("Enter", "Add Dictionary Entry", "dialog", "Pattern", "edit", "Alt plus P", "blank")
		step("z", "z")
		from := len(a.said)
		c.results = append(c.results, step(key, "Temporary dictionary", "dialog", "Add", "button", "Alt plus A"))
		if d := a.nvda.settingsPanel; d == nil || d.dict == nil || d.dict.entry != nil || len(d.dict.entries) != 1 {
			t.Fatalf("%s in the entry dialog: it didn't close, back in the dictionary dialog", key)
		}
		c.results = append(c.results, step(key))
		c.said = preset.NVDASaid(a.said[from:])
		if a.nvda.settingsPanel != nil || speechDictsOff(a.nvda) {
			t.Fatalf("%s: the dictionary dialog is still open", key)
		}
		if len(a.nvda.settings.TemporaryDictionary) != 0 {
			t.Errorf("%s applied the entry: %+v", key, a.nvda.settings.TemporaryDictionary)
		}
		return c
	}
	if esc, altF4 := closeWith("Escape"), closeWith("Alt+F4"); !reflect.DeepEqual(esc, altF4) {
		t.Errorf("Alt+F4 closed the dialogs as %+v, Escape as %+v", altF4, esc)
	}
}
