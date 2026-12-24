package session

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's Punctuation/symbol pronunciation dialog (SpeechSymbolsDialog): it
// opens on its Symbols list, the first symbol selected; the Replacement,
// Level and Send actual symbol to synthesizer controls change the selected
// symbol; the filter narrows the list (empty, they are disabled); Add
// ("Add Symbol", "&Symbol:") adds a symbol last, or refuses one listed
// already; Remove and Delete take out a symbol the user added, never a
// built-in one; OK writes the user symbols (only the fields that changed),
// Cancel drops it all. NVDA+Control+R keeps them.
func TestSymbolsDialog(t *testing.T) {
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
	open := func(want ...string) {
		t.Helper()
		from := len(a.said)
		openSymbolsDialog(a)
		if got := preset.NVDASaid(a.said[from:]); !reflect.DeepEqual(got, want) {
			t.Errorf("open: NVDA said %q, want %q", got, want)
		}
	}
	first := "dot sentence ending; Replacement: dot; Level: all; Preserve: always"
	n := "4773"
	open("Symbol Pronunciation (English)", "dialog", "Symbols", "list", "Alt plus S", first, "1 of "+n)
	d := a.nvda.settingsPanel
	if got, want := settingsWindow(nil, d).title, "Symbol Pronunciation (English)"; got != want {
		t.Errorf("title %q, want %q", got, want)
	}
	step("ArrowDown", "sentence ending; Replacement: bang; Level: all; Preserve: always", "2 of "+n)
	step("Home", first, "1 of "+n)
	// Type-ahead (the list view's incremental search) on column 0's text,
	// the display name: "n" selects the next symbol whose name starts with
	// n, read as the arrows read it; "n" again the one after; letters typed
	// together (one batch) extend the search, a letter on its own starts a
	// new one. No built-in English symbol's name starts with s: "s" beeps.
	step("n", "negative number; Replacement: minus; Level: none; Preserve: only below symbol's level", "9 of "+n)
	step("n", "null; Replacement: blank; Level: character; Preserve: never", "10 of "+n)
	a.nvda.typingBurst = true
	if got := step("u", []string{}...); !strings.Contains(got, "stays selected") {
		t.Errorf("nu: %q", got)
	}
	a.nvda.typingBurst = false
	step("Shift+N", "no-break space; Replacement: space; Level: character; Preserve: never", "16 of "+n)
	if got := step("s", []string{}...); !strings.Contains(got, "beeped") || d.sel[symList] != 15 {
		t.Errorf("s: %q, row %d", got, d.sel[symList])
	}
	// Page Down / Page Up move by a page, clamped at either end.
	step("Home", first, "1 of "+n)
	step("PageDown", "Replacement: tab; Level: all; Preserve: never", "11 of "+n)
	step("PageUp", first, "1 of "+n)
	if got := step("PageUp", []string{}...); !strings.Contains(got, "no more symbols") {
		t.Errorf("PageUp at the top: %q", got)
	}
	step("End", "Spanish Peseta ; Replacement: Spanish Peseta; Level: none; Preserve: never", n+" of "+n)
	if got := step("PageDown", []string{}...); !strings.Contains(got, "no more symbols") {
		t.Errorf("PageDown at the bottom: %q", got)
	}
	step("PageUp", "Vietnamese Dong ; Replacement: Vietnamese Dong; Level: none; Preserve: never", "4763 of "+n)
	step("Home", first, "1 of "+n)
	// A built-in symbol can't be removed: Delete does nothing, and Remove
	// is disabled (Tab passes it).
	if got := step("Delete"); !strings.Contains(got, "built-in symbol can't be removed") {
		t.Errorf("Delete on a built-in symbol: %q", got)
	}
	// Its context menu (onContextMenu) is empty on a built-in symbol:
	// nothing pops up.
	if got := step("Applications", []string{}...); !strings.Contains(got, "empty") || d.menu != nil {
		t.Errorf("a built-in symbol's context menu: %q", got)
	}
	step("Tab", "Change selected symbol", "grouping", "Replacement", "edit", "Alt plus R", "selected dot")
	step("Tab", "Level", "combo box", "all", "collapsed", "Alt plus L")
	step("Tab", "Send actual symbol to synthesizer", "combo box", "always", "collapsed", "Alt plus S")
	step("Tab", "Add", "button", "Alt plus A")
	step("Tab", "OK", "button")
	step("Tab", "Cancel", "button")
	step("Tab", "Filter by:", "edit", "Alt plus F", "blank")
	// The filter, case-insensitive on the display name and the
	// replacement: "NUMBER" lists "#" (number) and the others named so.
	for _, k := range []string{"N", "U", "M", "B", "E", "R"} {
		step(k)
	}
	sd := d.symbols
	if got := symbolsListed(sd)[0].Identifier; got != "negative number" || len(symbolsListed(sd)) != 13 || sd.editing != 0 {
		t.Errorf("filtered on NUMBER: first %q of %d, editing %d", got, len(symbolsListed(sd)), sd.editing)
	}
	step("Tab", "Symbols", "list", "Alt plus S", "negative number; Replacement: minus; Level: none; Preserve: only below symbol's level", "1 of 13")
	step("ArrowDown", "number ; Replacement: number; Level: some; Preserve: never", "2 of 13")
	// Its level none, from the combo box: the list shows it.
	step("Alt+l", "Change selected symbol", "grouping", "Level", "combo box", "some", "collapsed", "Alt plus L")
	step("Home", "none")
	// Alt+S is the list's and Send actual symbol to synthesizer's: each
	// press goes to the next one.
	step("Alt+s", "Send actual symbol to synthesizer", "combo box", "never", "collapsed", "Alt plus S")
	step("Alt+s", "Symbols", "list", "Alt plus S", "number ; Replacement: number; Level: none; Preserve: never", "2 of 13")
	// Typing over the filter (Alt+F selects its text): "N" still lists
	// "#", which stays selected.
	step("Alt+f", "Filter by:", "edit", "Alt plus F", "selected NUMBER")
	step("n")
	if got := symbolsListed(sd)[sd.editing].Identifier; got != "#" || d.sel[symList] != sd.editing {
		t.Errorf("filtered on n: editing %q, want #", got)
	}
	// A filter keeping nothing disables the controls changing a symbol.
	for _, k := range []string{"q", "q", "q"} {
		step(k)
	}
	if len(symbolsListed(sd)) != 0 || sd.editing != -1 {
		t.Errorf("filtered on nqqq: %d listed, editing %d", len(symbolsListed(sd)), sd.editing)
	}
	if order := panelTabOrder(d); slices.Contains(order, symReplacement) || slices.Contains(order, symLevel) || slices.Contains(order, symRemoveButton) {
		t.Errorf("tab order with nothing listed: %v", order)
	}
	step("Tab", "Symbols", "list", "Alt plus S")
	// The filter cleared: the first symbol selected (none was).
	step("Shift+Tab")
	for range 4 {
		step("Backspace")
	}
	if got := symbolsListed(sd)[d.sel[symList]].Identifier; got != ". sentence ending" || len(symbolsListed(sd)) != 4773 {
		t.Errorf("filter cleared: %q selected of %d, want . sentence ending of 4773", got, len(symbolsListed(sd)))
	}

	// Add: an identifier listed already is refused, that symbol then
	// selected.
	step("Alt+a", "Add Symbol", "dialog", "Symbol:", "edit", "Alt plus S", "blank")
	step("@", "at")
	if got := step("Enter", "Error", "dialog", `Symbol at is already present.`, "OK", "button"); !strings.Contains(got, `Symbol \"@\" is already present.`) {
		t.Errorf("a symbol already present: %q", got)
	}
	step("Enter", "Symbol Pronunciation (English)", "dialog", "Symbols", "list", "Alt plus S", "at ; Replacement: at; Level: some; Preserve: never", "51 of "+n)
	// Escape, or OK with nothing typed, adds nothing.
	step("Alt+a")
	step("Escape", "Symbol Pronunciation (English)", "dialog", "Add", "button", "Alt plus A")
	step("Enter", "Add Symbol", "dialog", "Symbol:", "edit", "Alt plus S", "blank")
	step("Enter", "Symbol Pronunciation (English)", "dialog", "Add", "button", "Alt plus A")
	// A new one: last, selected, focus on the list; given a replacement.
	step("Alt+a")
	step("ʘ", "ʘ")
	step("Enter", "Symbol Pronunciation (English)", "dialog", "Symbols", "list", "Alt plus S", "ʘ; Level: all; Preserve: never", "4774 of 4774")
	step("Alt+r", "Change selected symbol", "grouping", "Replacement", "edit", "Alt plus R", "blank")
	for _, k := range []string{"e", "y", "e"} {
		step(k, k)
	}
	// Another one, left without a replacement: OK drops it.
	step("Alt+a")
	step("ʬ")
	step("Enter")
	// Remove is enabled for a symbol of the user's; Delete removes one too.
	if !slices.Contains(panelTabOrder(d), symRemoveButton) {
		t.Error("Remove disabled for a symbol the user added")
	}
	step("ArrowUp", "ʘ; Replacement: eye; Level: all; Preserve: never", "4774 of 4775")
	step("ArrowDown")
	// The list's context menu on a symbol of the user's: Re&move alone.
	// Escape closes it, nothing changed, focus back on the list.
	if got := step("Applications", "context", "menu"); !strings.Contains(got, "Remove") || d.menu == nil {
		t.Errorf("context menu: %q", got)
	}
	step("ArrowDown", "Remove", "m")
	step("ArrowDown", "Remove", "m") // one item: Down wraps to it
	if got := step("Escape", "Symbol Pronunciation (English)", "dialog", "Symbols", "list", "Alt plus S", "ʬ; Level: all; Preserve: never", "4775 of 4775"); !strings.Contains(got, "without choosing") {
		t.Errorf("Escape in the context menu: %q", got)
	}
	if len(d.symbols.symbols) != 4775 || d.menu != nil || d.focus != symList {
		t.Errorf("after Escape: %d symbols, menu %v, focus %d", len(d.symbols.symbols), d.menu, d.focus)
	}
	// Shift+F10 pops it up too; its access letter, M, chooses Remove
	// (OnRemoveClick).
	step("Shift+F10", "context", "menu")
	step("m", "Symbol Pronunciation (English)", "dialog", "Symbols", "list", "Alt plus S", "ʘ; Replacement: eye; Level: all; Preserve: never", "4774 of 4774")
	if d.menu != nil || slices.ContainsFunc(d.symbols.symbols, func(s *symbolItem) bool { return s.Identifier == "ʬ" }) {
		t.Error("the context menu's Remove didn't remove ʬ")
	}
	if a.nvda.settings.UserSymbols != nil {
		t.Error("the symbols were applied before OK")
	}
	// OK: the fields that changed, a new symbol's all of them.
	for range 4 {
		step("Tab")
	}
	step("Tab", "Remove", "button", "Alt plus M")
	step("Tab", "OK", "button")
	if got := step("Space"); !strings.Contains(got, "saved") {
		t.Errorf("OK: %q", got)
	}
	if a.nvda.settingsPanel != nil {
		t.Fatal("the dialog is still open after OK")
	}
	want := map[string][]preset.NVDAUserSymbol{"en": {
		{Symbol: "#", Level: preset.NVDASymbolNone},
		{Symbol: "ʘ", Replacement: "eye", Level: preset.NVDASymbolAll, Preserve: preset.NVDAPreserveNever},
	}}
	if got := a.nvda.settings.UserSymbols; !reflect.DeepEqual(got, want) {
		t.Errorf("after OK: %+v, want %+v", got, want)
	}
	// NVDA's speech goes through them.
	if got := strings.Join(strings.Fields(processUserSymbols("Q#1 ʘ", symbolNone, true, 4, englishUserSymbols(want["en"], true))), " "); got != "Q number 1" {
		t.Errorf("spoken at none: %q", got)
	}

	// Reopened: the user's symbols are listed first (after the complex
	// ones), with their fields; Cancel drops a change.
	open("Symbol Pronunciation (English)", "dialog", "Symbols", "list", "Alt plus S", first, "1 of 4774")
	d = a.nvda.settingsPanel
	if got := symbolsListed(d.symbols)[9]; got.Identifier != "#" || got.Level != 0 || !got.Builtin {
		t.Errorf("the user's # in tenth place: %+v", got.Symbol)
	}
	if got := symbolsListed(d.symbols)[10]; got.Identifier != "ʘ" || got.Builtin {
		t.Errorf("the user's ʘ in eleventh place: %+v", got.Symbol)
	}
	// symbolsCommand with it open goes back to it.
	if got := symbolsCommand(a, &vbuf{}); !strings.Contains(got, "already open") {
		t.Errorf("reopening: %q", got)
	}
	for range 10 {
		step("ArrowDown")
	}
	step("Delete", "null; Replacement: blank; Level: character; Preserve: never", "11 of 4773")
	step("Escape")
	if got := a.nvda.settings.UserSymbols; !reflect.DeepEqual(got, want) {
		t.Errorf("after Cancel: %+v, want %+v", got, want)
	}
	// A symbol back to its built-in fields keeps the field the user set
	// (updateSymbol sets the fields that differ), and one removed goes.
	open("Symbol Pronunciation (English)", "dialog", "Symbols", "list", "Alt plus S", first, "1 of 4774")
	for range 10 {
		step("ArrowDown")
	}
	step("Delete")
	step("Enter")
	want = map[string][]preset.NVDAUserSymbol{"en": {{Symbol: "#", Level: preset.NVDASymbolNone}}}
	if got := a.nvda.settings.UserSymbols; !reflect.DeepEqual(got, want) {
		t.Errorf("after removing ʘ: %+v, want %+v", got, want)
	}

	// They are NVDA's symbols-en.dic, not nvda.ini: NVDA+Control+R, factory
	// defaults too, keeps them, and NVDA+Control+C doesn't save them.
	st := a.nvda
	resetConfig(st, false)
	resetConfig(st, true)
	if got := st.settings.UserSymbols; !reflect.DeepEqual(got, want) {
		t.Errorf("after NVDA+Control+R: %+v, want %+v", got, want)
	}

	// Alt+F4 (WM_CLOSE) is Cancel, as Escape (wxDialog's close handler):
	// the Add Symbol dialog closes adding nothing, focus back on Add; then
	// the dialog closes dropping the symbol it removed, NVDA speaking focus
	// back in the document as for Escape.
	closeWith := func(key string) (said, results []string) {
		t.Helper()
		open("Symbol Pronunciation (English)", "dialog", "Symbols", "list", "Alt plus S", first, "1 of "+n)
		step("Alt+a", "Add Symbol", "dialog", "Symbol:", "edit", "Alt plus S", "blank")
		step("ʭ")
		from := len(a.said)
		results = append(results, step(key, "Symbol Pronunciation (English)", "dialog", "Add", "button", "Alt plus A"))
		if d := a.nvda.settingsPanel; d == nil || d.symbols == nil || d.symbols.add != nil || len(d.symbols.symbols) != 4773 {
			t.Fatalf("%s in the Add Symbol dialog: it didn't close adding nothing", key)
		}
		for range 10 {
			step("ArrowDown")
		}
		step("Delete")
		results = append(results, step(key))
		if a.nvda.settingsPanel != nil {
			t.Fatalf("%s: the dialog is still open", key)
		}
		if got := a.nvda.settings.UserSymbols; !reflect.DeepEqual(got, want) {
			t.Errorf("after %s: %+v, want %+v", key, got, want)
		}
		return preset.NVDASaid(a.said[from:]), results
	}
	escSaid, escResults := closeWith("Escape")
	if said, results := closeWith("Alt+F4"); !reflect.DeepEqual(said, escSaid) || !reflect.DeepEqual(results, escResults) {
		t.Errorf("Alt+F4 closed the dialogs saying %q (%q), Escape %q (%q)", said, results, escSaid, escResults)
	}

	// A symbol whose display name starts with s: from the top, "s" selects
	// it, NVDA reading it as the arrows read it.
	open("Symbol Pronunciation (English)", "dialog", "Symbols", "list", "Alt plus S", first, "1 of "+n)
	step("Alt+a")
	step("s")
	step("h")
	step("Enter")
	step("Home", first, "1 of 4774")
	step("s", "sh; Level: all; Preserve: never", "4774 of 4774")
	step("Escape")
}
