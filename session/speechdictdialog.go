package session

import (
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's speech dictionary dialogs (gui/speechDict.py), windows of NVDA's
// own: its menu's Preferences > Speech dictionaries > Default dictionary...,
// Voice dictionary... and Temporary dictionary... (onDefaultDictionaryCommand,
// …, popupSettingsDialog), and the scripts activateDefaultDictionaryDialog,
// activateVoiceDictionaryDialog and activateTemporaryDictionaryDialog
// (blockAction.when(MODAL_DIALOG_OPEN): "Action unavailable while a dialog
// requires a response" while a modal message box waits). They run on the
// settings dialog's machinery (settingspanel.go: its controls, focus, message
// boxes and report commands; nvdawindow.go: NVDA's global commands work in
// them as in its other windows), a settingsPanel whose dict is set.
//
// DictionaryDialog is a SettingsDialog titled by the dictionary
// definition's displayName: "Default Dictionary", "Temporary dictionary", or
// "Voice dictionary (oneCore-<voice>.dic)" for the synth settings ring's
// voice. It copies the dictionary's entries (tempSpeechDict) and turns
// speech dictionary processing off while it is open
// (globalVars.speechDictionaryProcessing: processText returns its text as
// it is, so neither the user dictionaries nor the builtin one apply, to any
// of NVDA's speech) until OK or Cancel. Focus starts on its "&Dictionary
// entries" list (postInit), a report list view (LC_REPORT, single
// selection) whose columns are Comment, Pattern, Replacement, case ("off",
// "on") and Type (the type's radio button label without its "&"); NVDA reads
// an item as sysListView32's ListItem names it: its columns that aren't
// empty, "; " between them, each after the first headed ("Pattern: lol")
// while table headers are reported for columns (ReportTableHeaders rows and
// columns, or columns). The arrows, Home and End move the focus and the
// selection; Space selects the focused item; Enter on an item edits it
// (EVT_LIST_ITEM_ACTIVATED), Delete removes it (onCharHook); its context
// menu (onContextMenu: Applications, Shift+Applications, Shift+F10; see
// popupmenu.go) has "&Edit" and "&Remove", doing what the buttons do. Then
// come the buttons "&Add", "&Edit", "&Remove" and "Remove all", then OK
// and Cancel. Add and Edit (nothing unless an item is selected) open the
// entry dialog; Remove removes the selected item, focus going to the list
// (the item after it focused, not selected, as the list view moves its
// focus); Remove all asks first, "Are you sure you want to remove all the
// entries in this dictionary?" (titled "Remove all"; Yes and No, No the
// default). OK replaces the dictionary's entries with the copy if they
// differ (the next utterance is processed with them), Cancel drops it; either
// way NVDA speaks the document's focus again. The dialogs are a class each
// (DefaultDictionaryDialog, …): opening one already open goes back to it
// (MultiInstanceErrorWithDialog); opening one alongside another of NVDA's
// windows isn't simulated.
//
// DictionaryEntryDialog, "Add Dictionary Entry" or "Edit Dictionary Entry",
// modal over it: the "&Pattern", "&Replacement" and "&Comment" edits, the
// "Case &sensitive" check box (unchecked) and the "&Type" radio box
// (Anywhere, Whole word, Part of word, Start of word, End of word, Regular
// expression, Unix shell-style wildcards: TYPE_LABELS_ORDERING; Anywhere
// chosen), then OK and Cancel. Focus starts on Pattern, put there by
// SetFocus (its text not selected). OK checks it (onOk): an empty pattern
// says "A pattern is required.", a regular expression that doesn't compile
// 'Regular Expression error in the pattern field: "{error}".' and a bad
// group reference in its replacement 'Regular Expression error in the
// replacement field: "{error}".', each in a "Dictionary Entry Error" message
// box, focus going back to the field at fault as it closes; the errors are
// preset.NVDASpeechDictEntryError's, worded by regexp2, not Python's re.
// Back in the dictionary dialog, an added entry is the list's last item,
// selected and focused; an edited one stays where it was. Cancel (Escape)
// goes back to the control that had focus.
//
// VoiceOver hears none of it, and its pronunciations stay
// Preset.VoiceOverPronunciations.

// dictKind is one of NVDA's user speech dictionaries a dialog edits.
type dictKind int

const (
	dictDefault dictKind = iota
	dictVoice
	dictTemporary
)

// dictDialog is an open speech dictionary dialog: the dictionary it
// edits (the voice's, for voice, as the ring had it when it opened, its
// file named file), its entries as they were (orig) and as edited
// (entries: tempSpeechDict), an id for each entry (to tell list items
// apart), whether the list's focused item is selected, and the entry dialog
// over it, while open. st is NVDA, whose settings say how the list reads
// its items.
type dictDialog struct {
	kind     dictKind
	voice    string
	file     string
	orig     []preset.NVDASpeechDictEntry
	entries  []preset.NVDASpeechDictEntry
	ids      []int
	nextID   int
	selected bool
	entry    *dictEntryDialog
	st       *nvdaState
}

// dictEntryDialog is an open entry dialog: the entry it edits (-1 for an
// added one) and the dictionary dialog's controls under it, as they were.
type dictEntryDialog struct {
	edit int
	main dictPage
}

// dictPage is a dialog's controls, their values and its focus.
type dictPage struct {
	ctls  []panelCtl
	vals  []int
	texts []string
	sel   []int
	focus int
}

// The dictionary dialog's controls, by index.
const (
	dictList = iota
	dictAddButton
	dictEditButton
	dictRemoveButton
	dictRemoveAllButton
)

// The entry dialog's controls, by index.
const (
	entryPattern = iota
	entryReplacement
	entryComment
	entryCase
	entryType
)

// dictEntriesLabel is the dictionary dialog's list's label.
const dictEntriesLabel = "&Dictionary entries"

// dictTypeOrder is the entry dialog's Type radio box's order
// (TYPE_LABELS_ORDERING), dictTypeLabels its labels (EntryType's
// _displayStringLabels).
var (
	dictTypeOrder = []preset.NVDASpeechDictEntryType{preset.NVDADictAnywhere, preset.NVDADictWord, preset.NVDADictPartOfWord,
		preset.NVDADictStartOfWord, preset.NVDADictEndOfWord, preset.NVDADictRegexp, preset.NVDADictUnix}
	dictTypeLabels = map[preset.NVDASpeechDictEntryType]string{
		preset.NVDADictAnywhere: "&Anywhere", preset.NVDADictRegexp: "Regular &expression", preset.NVDADictWord: "Whole &word",
		preset.NVDADictPartOfWord: "&Part of word", preset.NVDADictStartOfWord: "&Start of word",
		preset.NVDADictEndOfWord: "E&nd of word", preset.NVDADictUnix: "&Unix shell-style wildcards",
	}
)

// noGet and noSet are the get and set of a control that holds no setting.
var (
	noGet = func(panelSettings) int { return 0 }
	noSet = func(*panelSettings, int) {}
)

// dictButton is one of the dictionary dialog's buttons, doing act.
func dictButton(label string, act func(a *announcer, d *settingsPanel) string) panelCtl {
	return panelCtl{kind: ctlButton, label: label, get: noGet, set: noSet, act: act}
}

// dictCtls are DictionaryDialog's controls, in tab order (OK and Cancel
// after them).
var dictCtls = []panelCtl{
	{kind: ctlReport, label: dictEntriesLabel, get: noGet, set: noSet},
	dictButton("&Add", func(a *announcer, d *settingsPanel) string { return openDictEntry(a, d, -1) }),
	dictButton("&Edit", dictEdit),
	dictButton("&Remove", dictRemove),
	dictButton("Remove all", dictRemoveAll),
}

// dictEntryCtls are DictionaryEntryDialog's controls, in tab order.
var dictEntryCtls = func() []panelCtl {
	edit := func(label string) panelCtl { return panelCtl{kind: ctlEdit, label: label, get: noGet, set: noSet} }
	var types []panelChoice
	for _, t := range dictTypeOrder {
		types = append(types, panelChoice{id: dictTypeLabels[t]})
	}
	return []panelCtl{
		edit("&Pattern"), edit("&Replacement"), edit("&Comment"),
		{kind: ctlCheck, label: "Case &sensitive", get: noGet, set: noSet},
		{kind: ctlRadioBox, label: "&Type", choices: types, get: noGet, set: noSet},
	}
}()

// dictScripts are the scripts opening the dialogs, by dictionary.
var dictScripts = map[string]dictKind{
	"activateDefaultDictionaryDialog":   dictDefault,
	"activateVoiceDictionaryDialog":     dictVoice,
	"activateTemporaryDictionaryDialog": dictTemporary,
}

// dictEntriesOf are st's entries of dictionary kind (voice's, for the
// voice's).
func dictEntriesOf(st *nvdaState, kind dictKind, voice string) []preset.NVDASpeechDictEntry {
	switch kind {
	case dictDefault:
		return st.settings.DefaultDictionary
	case dictVoice:
		return st.settings.VoiceDictionaries[voice]
	}
	return st.settings.TemporaryDictionary
}

// ringVoice is the synth settings ring's voice.
func ringVoice(st *nvdaState) string {
	if st.ring.set {
		return ringVoices[st.ring.voice]
	}
	return ringVoices[0]
}

// dictTitle is the dialog's title in loc (the definition's displayName).
func dictTitle(loc *nvdalocale.Locale, dd *dictDialog) string {
	switch dd.kind {
	case dictDefault:
		return nvdalocale.T(loc, "", "Default Dictionary")
	case dictVoice:
		return nvdalocale.TF(loc, "", "Voice dictionary (%s)", dd.file)
	}
	return nvdalocale.T(loc, "", "Temporary dictionary")
}

// dictEntryTitle is the entry dialog's title in loc.
func dictEntryTitle(loc *nvdalocale.Locale, e *dictEntryDialog) string {
	if e.edit < 0 {
		return nvdalocale.T(loc, "", "Add Dictionary Entry")
	}
	return nvdalocale.T(loc, "", "Edit Dictionary Entry")
}

// dictWindowTitle is the title of d's foreground window: the entry
// dialog's while it is open, else the dictionary dialog's.
func dictWindowTitle(loc *nvdalocale.Locale, d *settingsPanel) string {
	if d.dict.entry != nil {
		return dictEntryTitle(loc, d.dict.entry)
	}
	return dictTitle(loc, d.dict)
}

// dictDialogName is d's foreground window for the agent ("NVDA's Default
// Dictionary dialog").
func dictDialogName(d *settingsPanel) string {
	return "NVDA's " + dictWindowTitle(nil, d) + " dialog"
}

// dictOpenWith reports whether a dictionary dialog for kind is open in st.
func dictOpenWith(st *nvdaState, kind dictKind) bool {
	return st.settingsPanel != nil && st.settingsPanel.dict != nil && st.settingsPanel.dict.kind == kind
}

// speechDictsOff reports whether NVDA's speech dictionary processing is off
// (globalVars.speechDictionaryProcessing): while a dictionary dialog is
// open.
func speechDictsOff(st *nvdaState) bool {
	return st != nil && st.settingsPanel != nil && st.settingsPanel.dict != nil
}

// dictCommand is gui's on…DictionaryCommand (the menu's items, the
// activate…DictionaryDialog scripts): the dialog for kind, unless it is
// open already (focus goes back to it) or another of NVDA's windows is
// (opening one alongside isn't simulated). It returns the result.
func dictCommand(a *announcer, buf *vbuf, kind dictKind) string {
	st := a.nvda
	if dictOpenWith(st, kind) {
		where := returnFocus(a, buf)
		return "NVDA's " + dictTitle(nil, st.settingsPanel.dict) + " dialog is already open: NVDA went back to " + where + "."
	}
	if nvdaWindowOpen(st) || st.message != nil {
		what := dictTitle(nil, &dictDialog{kind: kind, file: voiceDictFile(st)})
		return "NVDA would open its " + what + " dialog alongside " + nvdaWindowName(st) + ", which isn't simulated: nothing was opened, back in " + returnFocus(a, buf) + "."
	}
	openDictDialog(a, kind)
	return dictOpened(st.settingsPanel)
}

// openDictDialog opens the dictionary dialog for kind, focus on its list.
func openDictDialog(a *announcer, kind dictKind) {
	st := a.nvda
	dd := &dictDialog{kind: kind, voice: voiceDictKey(st), file: voiceDictFile(st), st: st}
	dd.orig = slices.Clone(dictEntriesOf(st, kind, dd.voice))
	dd.entries = slices.Clone(dd.orig)
	for range dd.entries {
		dd.ids = append(dd.ids, dd.nextID)
		dd.nextID++
	}
	d := &settingsPanel{pages: map[settingsPanelKind]*settingsPage{}, base: panelSettingsOf(st), voiceDict: dd.file, dict: dd}
	setDictPage(d, dictPage{ctls: dictCtls, vals: make([]int, len(dictCtls)), texts: make([]string, len(dictCtls)),
		sel: []int{-1, 0, 0, 0, 0}, focus: dictList})
	st.settingsPanel = d
	saySettingsControl(a, d)
}

// dictOpened is the result for the agent of opening d.
func dictOpened(d *settingsPanel) string {
	n := len(d.dict.entries)
	return dictDialogName(d) + " is open (" + strconv.Itoa(n) + " entries; speech dictionaries aren't applied while it is open): keys go to it " +
		"(Tab and Shift+Tab between the Dictionary entries list, the Add, Edit, Remove and Remove all buttons, OK and Cancel; " +
		"arrows move in the list, Enter on an entry edits it, Delete removes it, the Applications key or Shift+F10 opens its context menu (Edit, Remove); Alt+A adds an entry; " +
		"Enter is OK, applying the entries, Escape or Alt+F4 is Cancel, dropping them)."
}

// setDictPage shows p's controls in d.
func setDictPage(d *settingsPanel, p dictPage) {
	d.ctls, d.vals, d.texts, d.sel, d.focus = p.ctls, p.vals, p.texts, p.sel, p.focus
}

// dictRowText is entry e as the list names its item, in loc: its columns
// that aren't empty, "; " between them, each after the first headed with
// headers on (ListItem._get_name).
func dictRowText(loc *nvdalocale.Locale, e preset.NVDASpeechDictEntry, headers bool) string {
	offOn := []string{nvdalocale.T(loc, "", "off"), nvdalocale.T(loc, "", "on")}
	return reportRowText(loc, headers, []reportColumn{
		{"Comment", e.Comment},
		{"Pattern", e.Pattern},
		{"Replacement", e.Replacement},
		{"case", offOn[boolInt(e.CaseSensitive)]},
		{"Type", strings.ReplaceAll(nvdalocale.T(loc, "", dictTypeLabels[e.Type]), "&", "")},
	})
}

// dictListHeaders reports whether the list reads its column headers
// (documentFormatting.reportTableHeaders rows and columns, or columns).
func dictListHeaders(dd *dictDialog) bool { return listHeadersOn(dd.st) }

// NodeIDs of the dictionary dialogs' objects.
const (
	nodeDictOK        = 710
	nodeDictCancel    = 711
	nodeEntryOK       = 712
	nodeEntryCancel   = 713
	nodeDictControl   = 40000   // + a control's index * 1000 (+ 1 + a radio button's)
	nodeEntryControl  = 50000   // the entry dialog's
	nodeDictListItem  = 1000000 // + the entry's id
	nodeDictListEmpty = 39999   // the list, with no item focused
)

// dictControlElement is d's focused control (a dictionary dialog's, or its
// entry dialog's) as NVDA sees it, in loc.
func dictControlElement(loc *nvdalocale.Locale, d *settingsPanel) *preset.FocusedElement {
	str := func(s string) *string { return &s }
	num := func(n int) *int { return &n }
	dd := d.dict
	ctx := []preset.ContextItem{{Role: "dialog", Name: dictWindowTitle(loc, d)}}
	switch d.focus {
	case panelOK:
		id := nodeDictOK
		if dd.entry != nil {
			id = nodeEntryOK
		}
		return &preset.FocusedElement{Role: str("button"), Name: str(nvdalocale.T(loc, "", "OK")), NodeID: id, Context: ctx}
	case panelCancel:
		id := nodeDictCancel
		if dd.entry != nil {
			id = nodeEntryCancel
		}
		return &preset.FocusedElement{Role: str("button"), Name: str(nvdalocale.T(loc, "", "Cancel")), NodeID: id, Context: ctx}
	}
	base := nodeDictControl
	if dd.entry != nil {
		base = nodeEntryControl
	}
	c := d.ctls[d.focus]
	label := ctlLabel(loc, c)
	name, _ := stripAccel(label)
	id := base + d.focus*1000
	v := d.vals[d.focus]
	switch c.kind {
	case ctlReport:
		row := d.sel[d.focus]
		if row < 0 || row >= len(dd.entries) {
			fe := &preset.FocusedElement{Role: str("list"), Name: str(name), NodeID: nodeDictListEmpty, Context: ctx}
			fe.KeyShortcuts = accelOf(label)
			return fe
		}
		list := preset.ContextItem{Role: "list", Name: name}
		list.State.KeyShortcuts = accelOf(label)
		n := len(dd.entries)
		fe := &preset.FocusedElement{Role: str("listitem"), Name: str(dictRowText(loc, dd.entries[row], dictListHeaders(dd))),
			NodeID: nodeDictListItem + dd.ids[row], PosInSet: num(row + 1), SetSize: num(n), NVDAPosInSet: row + 1, NVDASetSize: n,
			Context: append(ctx, list)}
		selected := dd.selected
		fe.Selected = &selected
		return fe
	case ctlRadioBox:
		// A wx.RadioBox: its static box a grouping, focus on the radio
		// button chosen.
		ch := nvdalocale.T(loc, "", c.choices[v].id)
		chName, _ := stripAccel(ch)
		fe := &preset.FocusedElement{Role: str("radio"), Name: str(chName), NodeID: id + 1 + v,
			PosInSet: num(v + 1), SetSize: num(len(c.choices)), NVDAPosInSet: v + 1, NVDASetSize: len(c.choices),
			Context: append(ctx, preset.ContextItem{Role: "group", Name: name})}
		fe.Checked, fe.KeyShortcuts = str("true"), accelOf(ch)
		return fe
	}
	fe := &preset.FocusedElement{Name: str(name), NodeID: id, Context: ctx}
	fe.KeyShortcuts = accelOf(label)
	switch c.kind {
	case ctlCheck:
		fe.Role, fe.Checked = str("checkbox"), str(strconv.FormatBool(v == 1))
	case ctlButton:
		fe.Role = str("button")
	case ctlEdit:
		fe.Role, fe.Value = str("textbox"), str(d.texts[d.focus])
	}
	return fe
}

// dictListKey handles k in the dictionary dialog's list; ok is false for a
// key it leaves to the dialog (Tab, Alt with a letter, Escape, Enter with no
// item).
func dictListKey(a *announcer, d *settingsPanel, k key) (string, bool) {
	dd := d.dict
	name := dictDialogName(d)
	row := d.sel[dictList]
	n := len(dd.entries)
	move := func(to int) (string, bool) {
		if to == row && dd.selected {
			return name + ": no more entries that way in the list.", true
		}
		d.sel[dictList], dd.selected = to, true
		saySettingsControl(a, d)
		return name + ": moved to another entry in the list (selected).", true
	}
	switch {
	case contextMenuKey(k):
		return dictContextMenu(a, d), true
	case !k.plain():
		return "", false
	case k.base == "ArrowDown" || k.base == "ArrowUp" || k.base == "Home" || k.base == "End":
		if n == 0 {
			return name + ": the list has no entries.", true
		}
		switch k.base {
		case "ArrowDown":
			return move(min(max(row+1, 0), n-1))
		case "ArrowUp":
			return move(max(row-1, 0))
		case "Home":
			return move(0)
		}
		return move(n - 1)
	case k.base == "Space":
		if row < 0 || dd.selected {
			return name + ": that key changes nothing in the list.", true
		}
		dd.selected = true
		sayNVDA(a, tr(a, "selected"))
		d.last = settingsControlElement(localeOf(a), d)
		return name + ": selected the focused entry.", true
	case k.base == "Delete":
		return dictRemove(a, d), true
	case k.base == "Enter" && row >= 0:
		// EVT_LIST_ITEM_ACTIVATED: onEditClick.
		return dictEdit(a, d), true
	}
	return "", false
}

// dictContextMenu is the list's context menu (onContextMenu): "&Edit"
// (onEditClick) and "&Remove" (onRemoveClick), whether or not an entry is
// selected.
func dictContextMenu(a *announcer, d *settingsPanel) string {
	edit := func(a *announcer) string {
		if d.sel[dictList] < 0 || !d.dict.selected {
			// onEditClick does nothing: focus is back on the list.
			saySettingsControl(a, d)
			return dictDialogName(d) + ": Edit did nothing: no entry is selected; focus is back on the list."
		}
		return dictEdit(a, d)
	}
	remove := func(a *announcer) string { return dictRemove(a, d) }
	return openContextMenu(a, d, "list", []string{"&Edit", "&Remove"}, []func(a *announcer) string{edit, remove}, "")
}

// dictEdit is the Edit button (onEditClick): the entry dialog on the
// selected entry, nothing without one.
func dictEdit(a *announcer, d *settingsPanel) string {
	row := d.sel[dictList]
	if row < 0 || !d.dict.selected {
		// BM_CLICK moved focus to the button (Alt+E): NVDA says it.
		if from := d.accessFrom; from != nil && (d.last == nil || from.NodeID != d.last.NodeID) {
			d.last = from
			saySettingsControl(a, d)
		}
		return dictDialogName(d) + ": Edit did nothing: no entry is selected."
	}
	return openDictEntry(a, d, row)
}

// dictRemove is the Remove button and Delete (onRemoveClick): the selected
// entry removed, the list view's focus moving to the entry after it (the
// one before, for the last), not selected; focus goes to the list.
func dictRemove(a *announcer, d *settingsPanel) string {
	dd := d.dict
	row := d.sel[dictList]
	removed := false
	if row >= 0 && dd.selected {
		dd.entries = slices.Delete(dd.entries, row, row+1)
		dd.ids = slices.Delete(dd.ids, row, row+1)
		d.sel[dictList] = min(row, len(dd.entries)-1)
		dd.selected = false
		removed = true
	}
	d.focus = dictList
	saySettingsControl(a, d)
	if !removed {
		return dictDialogName(d) + ": Remove did nothing (no entry is selected); focus is on the list."
	}
	return dictDialogName(d) + ": removed the entry (applied by OK); focus is on the list."
}

// dictRemoveAll is Remove all (onRemoveAll): asked first, Yes empties the
// list, focus going to it.
func dictRemoveAll(a *announcer, d *settingsPanel) string {
	loc := localeOf(a)
	dd := d.dict
	openPanelMessage(a, d, &panelMessage{
		title: nvdalocale.T(loc, "", "Remove all"),
		text:  nvdalocale.T(loc, "", "Are you sure you want to remove all the entries in this dictionary?"),
		yesNo: true, no: true,
		onYes: func() {
			dd.entries, dd.ids = nil, nil
			d.sel[dictList], dd.selected = -1, false
			d.focus = dictList
		},
	})
	return "NVDA's \"Remove all\" message box asks \"Are you sure you want to remove all the entries in this dictionary?\" (focus on No, the default; Yes removes them all)."
}

// openDictEntry opens the entry dialog over d, for entry row (-1 for a new
// one), focus on its Pattern field.
func openDictEntry(a *announcer, d *settingsPanel, row int) string {
	dd := d.dict
	var e preset.NVDASpeechDictEntry
	if row >= 0 {
		e = dd.entries[row]
	}
	dd.entry = &dictEntryDialog{edit: row, main: dictPage{ctls: d.ctls, vals: d.vals, texts: d.texts, sel: d.sel, focus: d.focus}}
	setDictPage(d, dictPage{ctls: dictEntryCtls,
		vals:  []int{0, 0, 0, boolInt(e.CaseSensitive), max(0, slices.Index(dictTypeOrder, e.Type))},
		texts: []string{e.Pattern, e.Replacement, e.Comment, "", ""},
		sel:   make([]int, len(dictEntryCtls)), focus: entryPattern})
	d.setFocus = true
	saySettingsControl(a, d)
	return dictDialogName(d) + " is open over the dictionary dialog: keys go to it (Tab between Pattern, Replacement, Comment, Case sensitive, the Type radio buttons (arrows choose one), OK and Cancel; type into an edit; Enter is OK, Escape or Alt+F4 is Cancel)."
}

// closeDictEntry closes the entry dialog: with ok, checked first (onOk),
// then put in the list, focus on it; without, dropped, focus back where it
// was.
func closeDictEntry(a *announcer, d *settingsPanel, ok bool) string {
	dd := d.dict
	ed := dd.entry
	loc := localeOf(a)
	if ok {
		e := preset.NVDASpeechDictEntry{Pattern: d.texts[entryPattern], Replacement: d.texts[entryReplacement],
			Comment: d.texts[entryComment], CaseSensitive: d.vals[entryCase] == 1, Type: dictTypeOrder[d.vals[entryType]]}
		field, err := preset.NVDASpeechDictEntryError(e, preset.NVDASpeechDictsUseModernRegex(d.base.NVDASettings))
		if field != preset.NVDADictEntryOK {
			var text string
			switch {
			case err == nil:
				text = nvdalocale.T(loc, "", "A pattern is required.")
			case e.Type != preset.NVDADictRegexp:
				return dictDialogName(d) + ": NVDA failed to build the entry (" + err.Error() + "): its OK raised an error, and the dialog stays as it is."
			case field == preset.NVDADictEntryPattern:
				text = nvdalocale.TNamed(loc, "", `Regular Expression error in the pattern field: "{error}".`, map[string]string{"error": err.Error()})
			default:
				text = nvdalocale.TNamed(loc, "", `Regular Expression error in the replacement field: "{error}".`, map[string]string{"error": err.Error()})
			}
			target := entryPattern
			if field == preset.NVDADictEntryReplacement {
				target = entryReplacement
			}
			openPanelMessage(a, d, &panelMessage{title: nvdalocale.T(loc, "", "Dictionary Entry Error"), text: text,
				onOK: func() {
					if d.focus != target {
						d.focus, d.editSel = target, false
					}
				}})
			return "NVDA didn't take the entry: its \"Dictionary Entry Error\" message box says " + strconv.Quote(text) + " (Enter closes it, focus going back to the field at fault)."
		}
		dd.entry = nil
		setDictPage(d, ed.main)
		if ed.edit < 0 {
			dd.entries = append(dd.entries, e)
			dd.ids = append(dd.ids, dd.nextID)
			dd.nextID++
			d.sel[dictList], dd.selected = len(dd.entries)-1, true
		} else {
			dd.entries[ed.edit] = e
		}
		d.focus = dictList
		saySettingsControl(a, d)
		if ed.edit < 0 {
			return "NVDA added the entry to the list, selected and focused (applied by OK in " + dictDialogName(d) + ")."
		}
		return "NVDA changed the entry in the list (applied by OK in " + dictDialogName(d) + ")."
	}
	dd.entry = nil
	setDictPage(d, ed.main)
	saySettingsControl(a, d)
	return "NVDA closed its entry dialog without changing the list (Cancel), back in " + dictDialogName(d) + "."
}

// closeDictDialog closes d's entry dialog when it is open (closeDictEntry),
// else d: with ok (OK) the dictionary's entries become the list's if they
// changed, else (Cancel) they stay as they were. Speech dictionary
// processing is on again, and NVDA speaks the document's focus.
func closeDictDialog(a *announcer, buf *vbuf, d *settingsPanel, ok bool) string {
	if d.dict.entry != nil {
		return closeDictEntry(a, d, ok)
	}
	st := a.nvda
	dd := d.dict
	name := dictDialogName(d)
	changed := !slices.Equal(dd.entries, dd.orig)
	if ok && changed {
		entries := slices.Clone(dd.entries)
		switch dd.kind {
		case dictDefault:
			st.settings.DefaultDictionary = entries
		case dictTemporary:
			st.settings.TemporaryDictionary = entries
		case dictVoice:
			m := maps.Clone(st.settings.VoiceDictionaries)
			if m == nil {
				m = map[string][]preset.NVDASpeechDictEntry{}
			}
			if len(entries) == 0 {
				delete(m, dd.voice)
			} else {
				m[dd.voice] = entries
			}
			if len(m) == 0 {
				m = nil
			}
			st.settings.VoiceDictionaries = m
		}
	}
	st.settingsPanel = nil
	returnToDocument(a, buf)
	switch {
	case ok && changed:
		return "NVDA applied " + name + "'s entries (OK): its speech goes through them from now on; back in the document."
	case ok:
		return "NVDA closed " + name + " (OK): the entries didn't change; back in the document."
	}
	return "NVDA closed " + name + " without applying its changes (Cancel), back in the document."
}

// radioKey handles k in radio box c: the arrows choose (and focus) the
// next or previous radio button, wrapping.
func radioKey(a *announcer, d *settingsPanel, c panelCtl, k key, name string) (string, bool) {
	step := map[string]int{"ArrowDown": 1, "ArrowRight": 1, "ArrowUp": -1, "ArrowLeft": -1}
	s, ok := step[k.base]
	if !ok || !k.plain() {
		return "", false
	}
	d.vals[d.focus] = (d.vals[d.focus] + s + len(c.choices)) % len(c.choices)
	if c.changed != nil {
		c.changed(d) // EVT_RADIOBOX (the New Profile dialog's onTriggerChoice)
	}
	saySettingsControl(a, d)
	return name + ": chose another radio button (" + panelApplyNote(d) + ").", true
}
