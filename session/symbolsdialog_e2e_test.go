package session

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's Punctuation/symbol pronunciation dialog, from its menu
// (Preferences) and from a bound script: a symbol's replacement and level
// changed by keyboard, read with NVDA's labels; OK saves it, the page then
// spoken with it at that level. NVDA's global commands work in the dialog,
// and no key reaches the page. VoiceOver hears none of it, and reads the
// page as before.
func TestE2ENVDASymbolsDialog(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/doc")
	do(t, b, js(`document.querySelector('h1').textContent = 'Mail @home #1'`))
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
	heading := func(label, want string) {
		t.Helper()
		nvda, _, _ := browseStep(t, b, press("Control+Home"))
		if !slices.Contains(nvda, want) {
			t.Errorf("%s: Control+Home %q, want %q", label, nvda, want)
		}
	}
	heading("NVDA's symbols", "Mail at home number 1")
	first := "dot sentence ending; Replacement: dot; Level: all; Preserve: always"

	// The menu's Punctuation/symbol pronunciation...: focus on the list.
	step("NVDA+n")
	step("p")
	step("p", "Symbol Pronunciation (English)", "dialog", "Symbols", "list", "Alt plus S", first, "1 of 4773")
	// Type-ahead and paging, as the native list does.
	at := func(key, pos string) {
		t.Helper()
		got := step(key)
		if got[len(got)-2] != pos {
			t.Errorf("%s: %q, want position %q", key, got, pos)
		}
	}
	at("n", "9 of 4773")
	at("n", "10 of 4773")
	at("PageDown", "20 of 4773")
	at("Home", "1 of 4773")
	focus := step("NVDA+Tab")
	checkNVDAWindowGlobals(t, b, "Symbol Pronunciation (English)", focus[:len(focus)-1])
	// The filter: "@" lists it alone.
	step("Alt+f", "Filter by:", "edit", "Alt plus F", "blank")
	step("@", "at")
	step("Tab", "Symbols", "list", "Alt plus S", "at ; Replacement: at; Level: some; Preserve: never", "1 of 1")
	// Its replacement and level.
	step("Alt+r", "Change selected symbol", "grouping", "Replacement", "edit", "Alt plus R", "selected at")
	for _, k := range []string{"m", "o", "n", "k", "e", "y"} {
		step(k, k)
	}
	step("Alt+l", "Level", "combo box", "some", "collapsed", "Alt plus L")
	step("Home", "none")
	// OK saves it: the page is spoken with it.
	if got := step("Enter"); !strings.Contains(got[len(got)-1], "back in the document") {
		t.Errorf("OK: %q", got)
	}
	want := map[string][]preset.NVDAUserSymbol{"en": {{Symbol: "@", Replacement: "monkey", Level: preset.NVDASymbolNone}}}
	if got := NVDASettings(b).UserSymbols; !reflect.DeepEqual(got, want) {
		t.Errorf("user symbols after OK: %+v, want %+v", got, want)
	}
	heading("the user's @", "Mail monkey home number 1")
	// At level none, "#" is dropped and the user's "@" still spoken.
	for _, k := range []string{"NVDA+p", "NVDA+p"} {
		step(k)
	}
	step("NVDA+p", "Symbol level none")
	heading("the user's @ at none", "Mail monkey home 1")

	// A bound script opens it too; input help names it. The user's "@"
	// comes after the complex symbols.
	s := NVDASettings(b)
	s.Gestures = map[string]string{"kb:NVDA+shift+j": "activateSpeechSymbolsDialog"}
	// A symbol of the user's own, which no built-in source has, after it.
	want["en"] = append(want["en"], preset.NVDAUserSymbol{Symbol: "ʘ", Replacement: "eye", Level: preset.NVDASymbolAll, Preserve: preset.NVDAPreserveNever})
	s.UserSymbols = map[string][]preset.NVDAUserSymbol{"en": slices.Clone(want["en"])}
	SetNVDASettings(b, &s)
	step("NVDA+p", "Symbol level some")
	step("NVDA+1")
	step("NVDA+shift+j", "NVDA plus shift plus j", "Shows the NVDA symbol pronunciation dialog")
	step("NVDA+1")
	step("NVDA+shift+j", "Symbol Pronunciation (English)", "dialog", "Symbols", "list", "Alt plus S", first, "1 of 4774")
	for range 8 {
		step("ArrowDown")
	}
	step("ArrowDown", "monkey ; Replacement: monkey; Level: none; Preserve: never", "10 of 4774")
	// The list's context menu: empty on a built-in symbol (the user's "@"
	// changes one), so nothing pops up; on one the user added, Remove.
	if got := step("ContextMenu", []string{}...); !strings.Contains(got[len(got)-1], "empty") {
		t.Errorf("a built-in symbol's context menu: %q", got)
	}
	// ʘ (level all) isn't spoken at level some.
	step("ArrowDown", "; Replacement: eye; Level: all; Preserve: never", "11 of 4774")
	step("ContextMenu", "context", "menu")
	step("ArrowDown", "Remove", "m")
	step("Escape", "Symbol Pronunciation (English)", "dialog", "Symbols", "list", "Alt plus S", "; Replacement: eye; Level: all; Preserve: never", "11 of 4774")
	step("Shift+F10", "context", "menu")
	if got := step("m"); !strings.Contains(got[len(got)-1], "removed") || len(b.nvda.settingsPanel.symbols.symbols) != 4773 {
		t.Errorf("the context menu's Remove: %q", got)
	}
	// Escape drops the removal.
	step("Home")
	step("Escape")
	if b.nvda.settingsPanel != nil {
		t.Fatal("the dialog is still open after Escape")
	}
	if got := NVDASettings(b).UserSymbols; !reflect.DeepEqual(got, want) {
		t.Errorf("user symbols after Cancel: %+v, want %+v", got, want)
	}
	// Alt+F4 (WM_CLOSE) is Cancel, as Escape: the Add Symbol dialog closes
	// adding nothing, focus back on Add; the dialog closes dropping a
	// change, NVDA back in the document.
	step("NVDA+shift+j", "Symbol Pronunciation (English)", "dialog", "Symbols", "list", "Alt plus S", first, "1 of 4774")
	step("Alt+a", "Add Symbol", "dialog", "Symbol:", "edit", "Alt plus S", "blank")
	step("ʭ")
	step("Alt+F4", "Symbol Pronunciation (English)", "dialog", "Add", "button", "Alt plus A")
	if d := b.nvda.settingsPanel; d == nil || d.symbols == nil || d.symbols.add != nil || len(d.symbols.symbols) != 4774 {
		t.Fatal("Alt+F4 in the Add Symbol dialog didn't go back to the dialog, adding nothing")
	}
	step("Alt+r")
	step("x")
	if got := step("Alt+F4"); !slices.Contains(got, "document") || b.nvda.settingsPanel != nil {
		t.Errorf("Alt+F4 in the dialog: %q, want the document again", got)
	}
	if got := NVDASettings(b).UserSymbols; !reflect.DeepEqual(got, want) {
		t.Errorf("user symbols after Alt+F4: %+v, want %+v", got, want)
	}
	if v, err := b.active.Evaluate(`() => window.keys.join(",")`); err != nil || v != "" {
		t.Errorf("the page got %v (%v), want no key", v, err)
	}
}
