package session

import (
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's Punctuation/symbol pronunciation dialog (gui/settingsDialogs.py's
// SpeechSymbolsDialog), a window of NVDA's own: its menu's Preferences >
// Punctuation/symbol pronunciation... (onSpeechSymbolsCommand,
// popupSettingsDialog) and the activateSpeechSymbolsDialog script
// (blockAction.when(MODAL_DIALOG_OPEN): "Action unavailable while a dialog
// requires a response" while a modal message box waits). It runs on the
// settings dialog's machinery (settingspanel.go: its controls, focus, message
// boxes and report commands; nvdawindow.go: NVDA's global commands work in
// it as in NVDA's other windows), a settingsPanel whose symbols is set.
//
// It edits the symbols of the processor for NVDA's speech language
// (speech.getCurrentLanguage(): here the language NVDA speaks in,
// SetNVDALocale; English for its own), the one whose user symbols file it
// writes (nvdalocale.SymbolsLocale), and is titled "Symbol Pronunciation
// (<language>)" by languageHandler.getLanguageDescription. Its controls, in
// tab order:
//   - "&Filter by:" (pgettext "speechSymbols"), an edit: typing in it lists
//     the symbols whose display name or replacement holds its text, ignoring
//     case, keeping the selected symbol selected when it is still listed,
//     else the first; with none listed, the controls changing a symbol (and
//     Remove) are disabled.
//   - "&Symbols", a report list view (virtual, single selection) of every
//     symbol the processor computed (computedSymbols: its complex symbols
//     too), in its order, with columns Symbol (the display name), Replacement,
//     Level and Preserve, read as NVDA reads a list view item (the columns
//     that aren't empty, "; " between them, each after the first headed
//     while table headers are reported for columns). Focus starts on it,
//     its first symbol selected (postInit). The arrows, Home and End move
//     the selection, Page Up and Page Down by a page (nativeListPage
//     symbols, clamped at either end), and typing selects the next symbol
//     whose display name (column 0's text) starts with the letters typed
//     together, or with the same letter again (the list view's incremental
//     search; it beeps with no match). NVDA reads the symbol selected as it
//     does for the arrows. Delete removes a symbol the user added (onCharHook),
//     and so does its context menu's one item, "Re&move" (onContextMenu,
//     NVDA 2027.2: Applications, Shift+Applications, Shift+F10; see
//     popupmenu.go), for a symbol the user added: on a built-in one it is
//     empty, and nothing pops up. Enter is OK.
//   - In the "Change selected symbol" group: "&Replacement" (an edit), and
//     the "&Level" (none, some, most, all, character:
//     SPEECH_SYMBOL_LEVEL_LABELS) and "&Send actual symbol to synthesizer"
//     (never, always, only below symbol's level:
//     SPEECH_SYMBOL_PRESERVE_LABELS) combo boxes, which show the selected
//     symbol and change it as they change (onSymbolEdited).
//   - "&Add": AddSymbolDialog, "Add Symbol", with its "&Symbol:" edit (focus
//     on it, put there by SetFocus), then OK and Cancel. OK with a symbol
//     clears the filter, and adds it last, selected, focus on the list
//     (empty replacement, level all, preserve never); one the list has
//     already is refused, `Symbol "%s" is already present.` in an "Error"
//     message box, after which that symbol is selected, focus on the list.
//     OK with nothing typed, or Cancel, adds nothing.
//   - "Re&move", enabled for a symbol no built-in source has (isBuiltin): it
//     goes from the list (its removal pending), the next one selected, focus
//     on the list.
//
// Then OK and Cancel. OK (onOk) removes the pending removals' user entries
// (deleteSymbol), then gives every listed symbol with a replacement to
// updateSymbol (a symbol left with an empty one is dropped), which sets in
// its user entry the fields that differ from the processor's (all of them
// for one added), and writes the user symbols file at once: from the next
// utterance NVDA's speech goes through them (NVDASettings.UserSymbols), and
// NVDA+Control+C and NVDA+Control+R don't touch them. Cancel drops all of
// it. Either way NVDA speaks the document's focus again. Opening the dialog
// while it is open goes back to it (MultiInstanceErrorWithDialog); opening
// it alongside another of NVDA's windows isn't simulated.
//
// VoiceOver hears none of it, and its punctuation doesn't change.

// symbolsDialog is the open symbol pronunciation dialog: its processor's
// locale (code) and locale (loc, nil for NVDA's own English, for its
// title), the symbols as the processor computed them (computed), the
// dialog's copies of them (symbols; filtered, while the filter has text, the
// ones listed), the item being edited (editing, the listed one's index; -1
// for none), the symbols whose removal is pending (removals) and the Add
// Symbol dialog over it, while open (add: the dialog's controls under it).
type symbolsDialog struct {
	code     string
	loc      *nvdalocale.Locale
	computed map[string]nvdalocale.Symbol
	symbols  []*symbolItem
	filtered []*symbolItem
	filterOn bool
	editing  int
	removals []string
	nextID   int
	add      *dictPage
	st       *nvdaState
	// search is the list's type-ahead search typed so far.
	search string
}

// symbolItem is one of the dialog's symbols, with an id telling it apart
// (its list item's).
type symbolItem struct {
	nvdalocale.Symbol
	id int
}

// The dialog's controls, by index.
const (
	symFilter = iota
	symList
	symReplacement
	symLevel
	symPreserve
	symAddButton
	symRemoveButton
)

// symbolLevelOrder are the Level combo box's levels
// (SPEECH_SYMBOL_LEVELS), symbolPreserveOrder the Send actual symbol to
// synthesizer one's preserves (SPEECH_SYMBOL_PRESERVES).
var (
	symbolLevelOrder    = []int{nvdalocale.SymbolNone, nvdalocale.SymbolSome, nvdalocale.SymbolMost, nvdalocale.SymbolAll, nvdalocale.SymbolChar}
	symbolPreserveOrder = []int{nvdalocale.PreserveNever, nvdalocale.PreserveAlways, nvdalocale.PreserveNorep}
)

// symbolLevelChoices and symbolPreserveChoices are their labels.
var (
	symbolLevelChoices = []panelChoice{{ctx: "symbolLevel", id: "none"}, {ctx: "symbolLevel", id: "some"},
		{ctx: "symbolLevel", id: "most"}, {ctx: "symbolLevel", id: "all"}, {ctx: "symbolLevel", id: "character"}}
	symbolPreserveChoices = []panelChoice{{ctx: "symbolPreserve", id: "never"}, {ctx: "symbolPreserve", id: "always"},
		{ctx: "symbolPreserve", id: "only below symbol's level"}}
)

// symbolsGroup is the group box of the controls changing a symbol.
const symbolsGroup = "Change selected symbol"

// symbolsCtls are SpeechSymbolsDialog's controls, in tab order (OK and
// Cancel after them).
var symbolsCtls = func() []panelCtl {
	editing := func(d *settingsPanel) bool { return d.symbols.editing >= 0 }
	return []panelCtl{
		{kind: ctlEdit, label: "&Filter by:", labelCtx: "speechSymbols", get: noGet, set: noSet, changed: symbolsFilterChanged},
		{kind: ctlReport, label: "&Symbols", get: noGet, set: noSet},
		{kind: ctlEdit, label: "&Replacement", group: symbolsGroup, get: noGet, set: noSet, enabled: editing, changed: symbolEdited},
		{kind: ctlCombo, label: "&Level", group: symbolsGroup, choices: symbolLevelChoices, get: noGet, set: noSet, enabled: editing, changed: symbolEdited},
		{kind: ctlCombo, label: "&Send actual symbol to synthesizer", group: symbolsGroup, choices: symbolPreserveChoices,
			get: noGet, set: noSet, enabled: editing, changed: symbolEdited},
		{kind: ctlButton, label: "&Add", get: noGet, set: noSet, act: openAddSymbol},
		{kind: ctlButton, label: "Re&move", get: noGet, set: noSet, act: symbolRemove,
			enabled: func(d *settingsPanel) bool {
				sd := d.symbols
				return sd.editing >= 0 && !symbolsListed(sd)[sd.editing].Builtin
			}},
	}
}()

// addSymbolCtls are AddSymbolDialog's controls.
var addSymbolCtls = []panelCtl{{kind: ctlEdit, label: "&Symbol:", get: noGet, set: noSet}}

// symbolsListed are the symbols listed: those the filter keeps, all without one.
func symbolsListed(sd *symbolsDialog) []*symbolItem {
	if sd.filterOn {
		return sd.filtered
	}
	return sd.symbols
}

// ownDialog reports whether d is one of NVDA's dialogs on the settings
// dialog's machinery (a speech dictionary dialog, the symbol pronunciation
// dialog, the Select Synthesizer dialog, on its own or over the settings
// dialog, the Configuration Profiles dialog, the Input Gestures dialog),
// not the settings dialog: it has no categories list.
func ownDialog(d *settingsPanel) bool {
	return d.dict != nil || d.symbols != nil || d.synth != nil || d.profiles != nil || d.gestures != nil
}

// symbolsTitle is the dialog's title in loc.
func symbolsTitle(loc *nvdalocale.Locale, sd *symbolsDialog) string {
	return nvdalocale.TF(loc, "", "Symbol Pronunciation (%s)", languageName(loc, sd.code))
}

// symbolsWindowTitle is the title of d's foreground window: the Add Symbol
// dialog's while it is open, else the symbol pronunciation dialog's.
func symbolsWindowTitle(loc *nvdalocale.Locale, d *settingsPanel) string {
	if d.symbols.add != nil {
		return nvdalocale.T(loc, "", "Add Symbol")
	}
	return symbolsTitle(loc, d.symbols)
}

// ownWindowTitle is the title of own dialog d's foreground window.
func ownWindowTitle(loc *nvdalocale.Locale, d *settingsPanel) string {
	if d.gestures != nil {
		return nvdalocale.T(loc, "", gesturesTitle)
	}
	if d.profiles != nil {
		return profilesTitle(loc, d.profiles)
	}
	if d.synth != nil {
		return synthDialogTitle(loc)
	}
	if d.symbols != nil {
		return symbolsWindowTitle(loc, d)
	}
	return dictWindowTitle(loc, d)
}

// symbolsDialogName is d's foreground window for the agent ("NVDA's Symbol
// Pronunciation (English) dialog").
func symbolsDialogName(d *settingsPanel) string {
	return "NVDA's " + symbolsWindowTitle(nil, d) + " dialog"
}

// symbolsOpen reports whether the symbol pronunciation dialog is open in st.
func symbolsOpen(st *nvdaState) bool {
	return st.settingsPanel != nil && st.settingsPanel.symbols != nil
}

// symbolsCommand is gui's onSpeechSymbolsCommand (the menu's item, the
// activateSpeechSymbolsDialog script): the dialog, unless it is open
// already (focus goes back to it) or another of NVDA's windows is (opening
// it alongside isn't simulated). It returns the result.
func symbolsCommand(a *announcer, buf *vbuf) string {
	st := a.nvda
	if symbolsOpen(st) {
		where := returnFocus(a, buf)
		return "NVDA's " + symbolsTitle(nil, st.settingsPanel.symbols) + " dialog is already open: NVDA went back to " + where + "."
	}
	if nvdaWindowOpen(st) || st.message != nil {
		what := symbolsTitle(nil, &symbolsDialog{code: nvdalocale.SymbolsLocale(symbolLocale(speechLocale(a), &st.settings))})
		return "NVDA would open its " + what + " dialog alongside " + nvdaWindowName(st) + ", which isn't simulated: nothing was opened, back in " + returnFocus(a, buf) + "."
	}
	openSymbolsDialog(a)
	return symbolsOpened(st.settingsPanel)
}

// openSymbolsDialog opens the dialog on the symbols of NVDA's speech
// language, focus on the list's first symbol.
func openSymbolsDialog(a *announcer) {
	st := a.nvda
	loc := speechLocale(a)
	sd := &symbolsDialog{code: nvdalocale.SymbolsLocale(symbolLocale(loc, &st.settings)), loc: loc,
		computed: map[string]nvdalocale.Symbol{}, editing: -1, st: st}
	for _, s := range symbolList(loc, &st.settings) {
		sd.computed[s.Identifier] = s
		sd.symbols = append(sd.symbols, &symbolItem{Symbol: s, id: sd.nextID})
		sd.nextID++
	}
	d := &settingsPanel{pages: map[settingsPanelKind]*settingsPage{}, base: panelSettingsOf(st), voiceDict: voiceDictFile(st), symbols: sd}
	setDictPage(d, dictPage{ctls: symbolsCtls, vals: make([]int, len(symbolsCtls)), texts: make([]string, len(symbolsCtls)),
		sel: []int{0, -1, 0, 0, 0, 0, 0}, focus: symList})
	symbolsFilter(d, "")
	st.settingsPanel = d
	saySettingsControl(a, d)
}

// symbolsOpened is the result for the agent of opening d.
func symbolsOpened(d *settingsPanel) string {
	n := len(d.symbols.symbols)
	return symbolsDialogName(d) + " is open (" + strconv.Itoa(n) + " symbols; the user's are NVDASettings.UserSymbols[" + strconv.Quote(d.symbols.code) + "]): keys go to it " +
		"(Tab and Shift+Tab between the Filter by edit, the Symbols list, the Replacement edit, the Level and Send actual symbol to synthesizer combo boxes, " +
		"the Add and Remove buttons, OK and Cancel; arrows move in the list, Delete removes a symbol you added (as does Remove in the context menu the Applications key or Shift+F10 opens); Alt+A adds a symbol; " +
		"Enter is OK, applying the changes, Escape or Alt+F4 is Cancel, dropping them)."
}

// symbolsFilter is the dialog's filter (filter): the symbols whose display
// name or replacement holds text, ignoring case (all of them for ""), the
// one selected before kept selected when it still is listed, else the
// first; none listed, nothing is edited.
func symbolsFilter(d *settingsPanel, text string) {
	sd := d.symbols
	var prev *symbolItem
	if i := d.sel[symList]; i >= 0 && i < len(symbolsListed(sd)) {
		prev = symbolsListed(sd)[i]
	}
	sd.filterOn, sd.filtered = text != "", nil
	if text != "" {
		text = strings.ToLower(text)
		for _, s := range sd.symbols {
			if strings.Contains(strings.ToLower(s.DisplayName), text) || strings.Contains(strings.ToLower(s.Replacement), text) {
				sd.filtered = append(sd.filtered, s)
			}
		}
	}
	list := symbolsListed(sd)
	if len(list) == 0 {
		sd.editing, d.sel[symList] = -1, -1
		return
	}
	i := 0
	if prev != nil {
		i = max(0, slices.Index(list, prev))
	}
	d.sel[symList] = i
	symbolFocused(d, i)
}

// symbolsFilterChanged is the filter edit's text changing
// (onFilterEditTextChange).
func symbolsFilterChanged(d *settingsPanel) { symbolsFilter(d, d.texts[symFilter]) }

// symbolFocused is the list's item i focused (onListItemFocused): the
// controls show its symbol, which they edit.
func symbolFocused(d *settingsPanel, i int) {
	sd := d.symbols
	s := symbolsListed(sd)[i]
	sd.editing = i
	d.texts[symReplacement] = s.Replacement
	d.vals[symLevel] = max(0, slices.Index(symbolLevelOrder, s.Level))
	d.vals[symPreserve] = max(0, slices.Index(symbolPreserveOrder, s.Preserve))
}

// symbolEdited is a change in the Replacement edit or a combo box
// (onSymbolEdited): the symbol edited takes the controls' values.
func symbolEdited(d *settingsPanel) {
	sd := d.symbols
	if sd.editing < 0 {
		return
	}
	s := symbolsListed(sd)[sd.editing]
	s.Replacement = d.texts[symReplacement]
	s.Level = symbolLevelOrder[d.vals[symLevel]]
	s.Preserve = symbolPreserveOrder[d.vals[symPreserve]]
}

// symbolRowText is s as the list names its item, in loc: its columns that
// aren't empty, "; " between them, each after the first headed with
// headers on.
func symbolRowText(loc *nvdalocale.Locale, s nvdalocale.Symbol, headers bool) string {
	level := symbolLevelChoices[max(0, slices.Index(symbolLevelOrder, s.Level))]
	preserve := symbolPreserveChoices[max(0, slices.Index(symbolPreserveOrder, s.Preserve))]
	return reportRowText(loc, headers, []reportColumn{
		{"Symbol", s.DisplayName},
		{"Replacement", s.Replacement},
		{"Level", nvdalocale.T(loc, level.ctx, level.id)},
		{"Preserve", nvdalocale.T(loc, preserve.ctx, preserve.id)},
	})
}

// reportColumn is a report list view item's column: its header and its
// content.
type reportColumn struct{ header, content string }

// reportRowText is a report list view item of cols as NVDA names it
// (ListItem._get_name), in loc: the columns that aren't empty, "; "
// between them, each after the first headed ("Replacement: number") with
// headers on.
func reportRowText(loc *nvdalocale.Locale, headers bool, cols []reportColumn) string {
	var parts []string
	for i, c := range cols {
		if c.content == "" {
			continue
		}
		if headers && i > 0 {
			parts = append(parts, nvdalocale.T(loc, "", c.header)+": "+c.content)
			continue
		}
		parts = append(parts, c.content)
	}
	return strings.Join(parts, "; ")
}

// listHeadersOn reports whether a list view reads its column headers under
// st's settings (documentFormatting.reportTableHeaders rows and columns,
// or columns).
func listHeadersOn(st *nvdaState) bool {
	h := nvdaSettingsOf(st).ReportTableHeaders
	if h == "" {
		h = preset.NVDATableHeadersRowsAndColumns
	}
	return h == preset.NVDATableHeadersRowsAndColumns || h == preset.NVDATableHeadersColumns
}

// NodeIDs of the symbol pronunciation dialog's objects.
const (
	nodeSymOK        = 730
	nodeSymCancel    = 731
	nodeAddSymOK     = 732
	nodeAddSymCancel = 733
	nodeSymControl   = 60000   // + a control's index * 1000
	nodeAddSymEdit   = 70000   // the Add Symbol dialog's edit
	nodeSymListItem  = 3000000 // + the symbol's id
	nodeSymListEmpty = 59999   // the list, with no item
)

// symbolsControlElement is d's focused control (the symbol pronunciation
// dialog's, or its Add Symbol dialog's) as NVDA sees it, in loc.
func symbolsControlElement(loc *nvdalocale.Locale, d *settingsPanel) *preset.FocusedElement {
	str := func(s string) *string { return &s }
	num := func(n int) *int { return &n }
	sd := d.symbols
	ctx := []preset.ContextItem{{Role: "dialog", Name: symbolsWindowTitle(loc, d)}}
	switch d.focus {
	case panelOK:
		id := nodeSymOK
		if sd.add != nil {
			id = nodeAddSymOK
		}
		return &preset.FocusedElement{Role: str("button"), Name: str(nvdalocale.T(loc, "", "OK")), NodeID: id, Context: ctx}
	case panelCancel:
		id := nodeSymCancel
		if sd.add != nil {
			id = nodeAddSymCancel
		}
		return &preset.FocusedElement{Role: str("button"), Name: str(nvdalocale.T(loc, "", "Cancel")), NodeID: id, Context: ctx}
	}
	c := d.ctls[d.focus]
	label := ctlLabel(loc, c)
	name, _ := stripAccel(label)
	id := nodeSymControl + d.focus*1000
	if sd.add != nil {
		id = nodeAddSymEdit
	}
	if c.group != "" {
		ctx = append(ctx, preset.ContextItem{Role: "group", Name: nvdalocale.T(loc, c.groupCtx, c.group)})
	}
	if c.kind == ctlReport {
		list := symbolsListed(sd)
		row := d.sel[d.focus]
		if row < 0 || row >= len(list) {
			fe := &preset.FocusedElement{Role: str("list"), Name: str(name), NodeID: nodeSymListEmpty, Context: ctx}
			fe.KeyShortcuts = accelOf(label)
			return fe
		}
		lc := preset.ContextItem{Role: "list", Name: name}
		lc.State.KeyShortcuts = accelOf(label)
		n := len(list)
		fe := &preset.FocusedElement{Role: str("listitem"), Name: str(symbolRowText(loc, list[row].Symbol, listHeadersOn(sd.st))),
			NodeID: nodeSymListItem + list[row].id, PosInSet: num(row + 1), SetSize: num(n), NVDAPosInSet: row + 1, NVDASetSize: n,
			Context: append(ctx, lc)}
		selected := row == sd.editing // the selected item (a single-selection list selects the one focused)
		fe.Selected = &selected
		return fe
	}
	fe := &preset.FocusedElement{Name: str(name), NodeID: id, Context: ctx}
	fe.KeyShortcuts = accelOf(label)
	switch c.kind {
	case ctlCombo:
		collapsed := false
		fe.Role, fe.Value, fe.Expanded, fe.Win32 = str("combobox"), str(choiceLabel(loc, d, c.choices[d.vals[d.focus]])), &collapsed, true
	case ctlButton:
		fe.Role = str("button")
	case ctlEdit:
		fe.Role, fe.Value = str("textbox"), str(d.texts[d.focus])
	}
	return fe
}

// symbolsListKey handles k in the dialog's list; ok is false for a key it
// leaves to the dialog (Tab, Alt with a letter, Escape, Enter).
func symbolsListKey(a *announcer, d *settingsPanel, k key) (string, bool) {
	sd := d.symbols
	name := symbolsDialogName(d)
	list := symbolsListed(sd)
	row := d.sel[symList]
	n := len(list)
	move := func(to int) (string, bool) {
		if to == row {
			return name + ": no more symbols that way in the list.", true
		}
		d.sel[symList] = to
		symbolFocused(d, to)
		saySettingsControl(a, d)
		return name + ": moved to another symbol in the list (selected; the Replacement, Level and Send actual symbol to synthesizer controls show it).", true
	}
	typed := (k.plain() || k.shift && !k.ctrl && !k.alt && !k.meta && !k.nvda && !k.vo) && singleChar(k)
	if !typed {
		sd.search = "" // any other key ends the type-ahead search
	}
	switch {
	case contextMenuKey(k):
		return symbolsContextMenu(a, d), true
	case typed:
		// The list view's incremental search, on column 0's text
		// (getItemTextForList: the symbol's display name).
		labels := make([]string, n)
		for i, s := range list {
			labels[i] = s.DisplayName
		}
		i := typeAheadSearch(&sd.search, k, a.nvda.typingBurst, labels, row)
		switch {
		case n == 0:
			return name + ": the list has no symbols (the filter keeps none).", true
		case i < 0:
			return name + ": no symbol starts with what was typed (the list beeped).", true
		case i == row:
			return name + ": the selected symbol starts with what was typed (it stays selected).", true
		}
		return move(i)
	case !k.plain():
		return "", false
	case k.base == "ArrowDown" || k.base == "ArrowUp" || k.base == "Home" || k.base == "End" ||
		k.base == "PageDown" || k.base == "PageUp":
		if n == 0 {
			return name + ": the list has no symbols (the filter keeps none).", true
		}
		switch k.base {
		case "ArrowDown":
			return move(min(row+1, n-1))
		case "ArrowUp":
			return move(max(row-1, 0))
		case "PageDown":
			return move(min(row+nativeListPage, n-1))
		case "PageUp":
			return move(max(row-nativeListPage, 0))
		case "Home":
			return move(0)
		}
		return move(n - 1)
	case k.base == "Delete":
		if row < 0 || list[row].Builtin {
			return name + ": Delete did nothing: a built-in symbol can't be removed (only one you added can).", true
		}
		return symbolRemove(a, d), true
	case k.base == "Space":
		if row < 0 {
			return name + ": the list has no symbols.", true
		}
		return name + ": the focused symbol is already selected.", true
	case k.base == "Enter" || k.base == "Escape" || k.base == "Tab":
		return "", false
	}
	return "", false
}

// symbolsContextMenu is the list's context menu (onContextMenu, NVDA
// 2027.2): "Re&move" (OnRemoveClick) for a selected symbol no built-in
// source has (isBuiltin); otherwise it is empty, and nothing pops up.
func symbolsContextMenu(a *announcer, d *settingsPanel) string {
	list := symbolsListed(d.symbols)
	row := d.sel[symList]
	if row < 0 || row >= len(list) || list[row].Builtin {
		why := "a built-in symbol can't be removed"
		if row < 0 || row >= len(list) {
			why = "no symbol is selected"
		}
		return openContextMenu(a, d, "list", nil, nil, why)
	}
	remove := func(a *announcer) string { return symbolRemove(a, d) }
	return openContextMenu(a, d, "list", []string{"Re&move"}, []func(a *announcer) string{remove}, "")
}

// symbolRemove is the Remove button and Delete (OnRemoveClick): the
// selected symbol out of the list, its removal pending until OK, the one
// after it (the one before, for the last) selected; focus goes to the list.
func symbolRemove(a *announcer, d *settingsPanel) string {
	sd := d.symbols
	row := d.sel[symList]
	list := symbolsListed(sd)
	if row < 0 || row >= len(list) || list[row].Builtin {
		return symbolsDialogName(d) + ": Remove did nothing: a built-in symbol can't be removed."
	}
	s := list[row]
	if !slices.Contains(sd.removals, s.Identifier) {
		sd.removals = append(sd.removals, s.Identifier)
	}
	sd.symbols = slices.DeleteFunc(sd.symbols, func(x *symbolItem) bool { return x == s })
	if sd.filterOn {
		sd.filtered = slices.DeleteFunc(sd.filtered, func(x *symbolItem) bool { return x == s })
	}
	if n := len(symbolsListed(sd)); n == 0 {
		sd.editing, d.sel[symList] = -1, -1
	} else {
		d.sel[symList] = min(row, n-1)
		symbolFocused(d, d.sel[symList])
	}
	d.focus = symList
	saySettingsControl(a, d)
	return symbolsDialogName(d) + ": removed " + strconv.Quote(s.Identifier) + " from the list (applied by OK); focus is on the list."
}

// openAddSymbol is the Add button (OnAddClick): the Add Symbol dialog over
// d, focus on its Symbol field.
func openAddSymbol(a *announcer, d *settingsPanel) string {
	sd := d.symbols
	sd.add = &dictPage{ctls: d.ctls, vals: d.vals, texts: d.texts, sel: d.sel, focus: d.focus}
	setDictPage(d, dictPage{ctls: addSymbolCtls, vals: []int{0}, texts: []string{""}, sel: []int{0}, focus: 0})
	d.setFocus = true
	saySettingsControl(a, d)
	return symbolsDialogName(d) + " is open over the symbol pronunciation dialog: keys go to it (type the symbol into its Symbol field; Tab to OK and Cancel; Enter is OK, Escape or Alt+F4 is Cancel)."
}

// closeAddSymbol closes the Add Symbol dialog: with ok and a symbol typed,
// the filter is cleared and the symbol added last, selected and focused, or,
// when the list has it already, an "Error" message box says so, that symbol
// then selected; else nothing is added, focus going back where it was.
func closeAddSymbol(a *announcer, d *settingsPanel, ok bool) string {
	sd := d.symbols
	id := d.texts[0]
	main := *sd.add
	sd.add = nil
	setDictPage(d, main)
	name := symbolsDialogName(d)
	if !ok || id == "" {
		saySettingsControl(a, d)
		if ok {
			return "NVDA closed its Add Symbol dialog: no symbol was typed, so nothing was added; back in " + name + "."
		}
		return "NVDA closed its Add Symbol dialog without adding a symbol (Cancel), back in " + name + "."
	}
	// Clean the filter, so the new entry can be selected.
	d.texts[symFilter] = ""
	symbolsFilter(d, "")
	loc := localeOf(a)
	for i, s := range sd.symbols {
		if s.Identifier != id {
			continue
		}
		text := nvdalocale.TF(loc, "", `Symbol "%s" is already present.`, id)
		openPanelMessage(a, d, &panelMessage{title: nvdalocale.T(loc, "", "Error"), text: text,
			onOK: func() {
				d.sel[symList] = i
				symbolFocused(d, i)
				d.focus = symList
			}})
		return "NVDA didn't add the symbol: its \"Error\" message box says " + strconv.Quote(text) + " (Enter closes it, that symbol then selected in the list)."
	}
	sd.removals = slices.DeleteFunc(sd.removals, func(r string) bool { return r == id })
	sd.symbols = append(sd.symbols, &symbolItem{Symbol: nvdalocale.Symbol{Identifier: id, DisplayName: id,
		Level: nvdalocale.SymbolAll, Preserve: nvdalocale.PreserveNever}, id: sd.nextID})
	sd.nextID++
	d.sel[symList] = len(sd.symbols) - 1
	symbolFocused(d, d.sel[symList])
	d.focus = symList
	saySettingsControl(a, d)
	return "NVDA added " + strconv.Quote(id) + " to the list, last, selected and focused, with no replacement yet (give it one in the Replacement edit: OK drops a symbol without one), level all, preserve never; applied by OK in " + name + "."
}

// closeSymbolsDialog closes d's Add Symbol dialog when it is open
// (closeAddSymbol), else d: with ok (onOk) the user symbols for its locale
// become what deleteSymbol and updateSymbol make of the dialog's symbols
// (userSymbolUpdate), saved at once; else (Cancel) they stay as they were.
// NVDA speaks the document's focus again.
func closeSymbolsDialog(a *announcer, buf *vbuf, d *settingsPanel, ok bool) string {
	sd := d.symbols
	if sd.add != nil {
		return closeAddSymbol(a, d, ok)
	}
	st := a.nvda
	name := symbolsDialogName(d)
	changed := false
	if ok {
		symbolEdited(d)
		old := st.settings.UserSymbols[sd.code]
		edited := make([]nvdalocale.Symbol, 0, len(sd.symbols))
		for _, s := range sd.symbols {
			edited = append(edited, s.Symbol)
		}
		user := userSymbolUpdate(old, sd.computed, sd.removals, edited)
		if changed = !slices.Equal(user, old); changed {
			m := maps.Clone(st.settings.UserSymbols)
			if m == nil {
				m = map[string][]preset.NVDAUserSymbol{}
			}
			if len(user) == 0 {
				delete(m, sd.code)
			} else {
				m[sd.code] = user
			}
			if len(m) == 0 {
				m = nil
			}
			st.settings.UserSymbols = m
		}
	}
	st.settingsPanel = nil
	returnToDocument(a, buf)
	switch {
	case ok && changed:
		return "NVDA saved " + name + "'s changes (OK) to its user symbols for " + strconv.Quote(sd.code) + " (NVDASettings.UserSymbols): its speech goes through them from now on; back in the document."
	case ok:
		return "NVDA closed " + name + " (OK): no symbol changed; back in the document."
	}
	return "NVDA closed " + name + " without applying its changes (Cancel), back in the document."
}
