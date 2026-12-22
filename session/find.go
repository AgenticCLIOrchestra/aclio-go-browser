package session

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's browse mode find (cursorManager): NVDA+Control+F opens NVDA's Find
// dialog (FindDialog) on the text searched for last, with its case
// sensitivity; OK searches the document from the cursor (doFindText).
// NVDA+F3 and NVDA+Shift+F3 search for that text again, forwards and
// backwards, opening the dialog when nothing was searched for yet. The
// search (OffsetsTextInfo.find) is over the buffer's text: forwards from
// one past the cursor, backwards up to it, ignoring case unless asked;
// found, the cursor moves to the match's start and NVDA reads from there to
// the end of its line. Not found from the dialog's OK, NVDA shows a message
// box ("0 matches", 'text "…" not found'); not found by NVDA+F3 or
// NVDA+Shift+F3, it opens no window and says "No next occurrence" or "No
// previous occurrence" (doFindText's shouldUseNotFoundDialog, False for
// script_findNext and script_findPrevious; NVDA 2027.2, #7422), the cursor
// and the mode left alone. The text searched for, its case sensitivity and
// the search history (the dialog's drop down, most recent first, at most
// 20) are NVDA's, kept across documents. A search is added to the history
// while virtualBuffers.findHistory ("Keep search history", on by default;
// preset.NVDASettings.FindHistory) is on (doFindText): off, it isn't, but
// what the history holds stays, back when the setting is. The scripts are
// browse mode's: in focus mode they aren't NVDA's.
//
// The dialog's controls, in tab order: the "Type the text you wish to find"
// field (focus starts in it with its text selected), the "Case sensitive"
// check box (Alt+S), and the OK and Cancel buttons. The field is an editable
// combo box whose drop down holds the history while findHistory is on, a
// plain edit (wx.TextCtrl, no history) while it is off, as the setting was
// when the dialog opened (FindDialog.__init__); either way it starts on the
// text searched for last. Keys go to the dialog while it is open, but
// for NVDA's global commands that don't look at the page (windowGlobalKeys),
// which work there as anywhere; its report commands answer at the focused
// control (see nvdawindow.go). NVDA speaks its controls as it speaks any
// object (preset.AnnounceNVDA).

// findHistoryMax is how many search terms NVDA keeps
// (_MAX_SEARCH_HISTORY_ENTRIES).
const findHistoryMax = 20

// The Find dialog's controls.
type findControl int

const (
	findText findControl = iota
	findCase
	findOK
	findCancel
)

// findDialog is the open Find dialog.
type findDialog struct {
	text     []rune
	selected bool // the field's text is all selected (typing replaces it)
	matchCase,
	reverse bool // opened by NVDA+Shift+F3: OK searches backwards
	focus   findControl
	combo   bool // the field is a combo box holding the history (findHistory on as the dialog opened), else a plain edit
	history int  // the history entry the field shows (ArrowUp / ArrowDown), -1 for none
	last    *preset.FocusedElement
}

// openFind opens the Find dialog (script_find), on the text searched for
// last.
func openFind(a *announcer, reverse bool) {
	st := a.nvda
	d := &findDialog{text: []rune(st.findText), matchCase: st.findCase, reverse: reverse, history: -1,
		combo: nvdaSettingsOf(st).FindHistory}
	d.selected = len(d.text) > 0
	for i, h := range st.findHistory {
		if !d.combo {
			break // a plain edit: no drop down
		}
		if h == st.findText { // the drop down's item the field shows
			d.history = i
			break
		}
	}
	st.find = d
	sayFindControl(a, d)
}

// findElement is d's focused control as NVDA sees it, in loc.
func findElement(loc *nvdalocale.Locale, d *findDialog) *preset.FocusedElement {
	str := func(s string) *string { return &s }
	dialog := []preset.ContextItem{{Role: "dialog", Name: nvdalocale.T(loc, "", "Find")}}
	switch d.focus {
	case findText:
		label := nvdalocale.T(loc, "", "Type the text you wish to find")
		fe := &preset.FocusedElement{Role: str("textbox"), Name: str(label), Value: str(string(d.text)), NodeID: 400, Context: dialog}
		if d.combo { // the combo box's edit
			fe.Context = append(dialog, preset.ContextItem{Role: "combobox", Name: label, State: preset.AXState{Win32: true}})
		}
		fe.Editable = true
		return fe
	case findCase:
		label := nvdalocale.T(loc, "", "Case &sensitive")
		name, _ := stripAccel(label)
		checked := "false"
		if d.matchCase {
			checked = "true"
		}
		fe := &preset.FocusedElement{Role: str("checkbox"), Name: str(name), NodeID: 401, Context: dialog}
		fe.Checked, fe.KeyShortcuts = str(checked), accelOf(label)
		return fe
	case findOK:
		return &preset.FocusedElement{Role: str("button"), Name: str(nvdalocale.T(loc, "", "OK")), NodeID: 402, Context: dialog}
	}
	return &preset.FocusedElement{Role: str("button"), Name: str(nvdalocale.T(loc, "", "Cancel")), NodeID: 403, Context: dialog}
}

// sayFindControl says d's focused control, as NVDA speaks a focus change (or
// what changed in it) since the control it spoke last. An edit gaining
// focus with its text selected is read "selected <text>"
// (getPreselectedTextSpeech) instead of its value.
func sayFindControl(a *announcer, d *findDialog) {
	cur := findElement(localeOf(a), d)
	spoken := cur
	if d.focus == findText && d.selected && (d.last == nil || d.last.NodeID != cur.NodeID) {
		c := *cur
		c.Value = nil
		spoken = &c
	}
	items := preset.AnnounceNVDA(localeOf(a), settingsOf(a), spoken, d.last)
	if spoken != cur {
		if i := len(items) - 1; i >= 0 && items[i] == nvdalocale.T(localeOf(a), "", "blank") {
			items = items[:i] // there is text: it's said selected
		}
		items = append(items, nvdalocale.TF(localeOf(a), "", "selected %s", string(d.text)))
	}
	sayNVDA(a, items...)
	d.last = cur
}

// findKey handles key k while the Find dialog is open, and returns what to
// report back.
func findKey(a *announcer, buf *vbuf, k key) string {
	st := a.nvda
	d := st.find
	switch {
	case k.base == "Escape" && !k.ctrl && !k.alt && !k.nvda, k.altF4():
		// Alt+F4 is the dialog's Cancel button too (wxDialog's close
		// handler, as Escape).
		st.find = nil
		returnToDocument(a, buf)
		return "NVDA closed its Find dialog without searching, back in the document."
	case windowReportCommand(k) != reportNone:
		// NVDA's report commands, at the focused control (see nvdawindow.go).
		return nvdaWindowReport(a, findWindow(localeOf(a), d), windowReportCommand(k), st.repeats)
	case k.nvda || k.meta:
		return "NVDA's Find dialog is open: that command isn't simulated there, and the key didn't reach the page."
	case k.alt && !k.ctrl && singleChar(k):
		r, _ := utf8.DecodeRuneInString(strings.ToLower(k.base))
		if _, acc := stripAccel(nvdalocale.T(localeOf(a), "", "Case &sensitive")); acc == r {
			d.focus = findCase
			d.matchCase = !d.matchCase
			sayFindControl(a, d)
			return "NVDA's Find dialog: toggled the Case sensitive check box."
		}
		return "NVDA's Find dialog: no control has that access key."
	case k.base == "Tab" && !k.ctrl && !k.alt:
		step := 1
		if k.shift {
			step = 3
		}
		d.focus = (d.focus + findControl(step)) % 4
		d.selected = d.focus == findText && len(d.text) > 0 // tabbing into a field selects its text
		sayFindControl(a, d)
		return "NVDA's Find dialog: focus moved to the next control."
	case k.base == "Enter" && !k.ctrl && !k.alt:
		if d.focus == findCancel {
			st.find = nil
			returnToDocument(a, buf)
			return "NVDA closed its Find dialog without searching, back in the document."
		}
		return findOKPressed(a, buf, d)
	case k.base == "Space" && k.plain() && d.focus != findText:
		switch d.focus {
		case findCase:
			d.matchCase = !d.matchCase
			sayFindControl(a, d)
			return "NVDA's Find dialog: toggled the Case sensitive check box."
		case findOK:
			return findOKPressed(a, buf, d)
		}
		st.find = nil
		returnToDocument(a, buf)
		return "NVDA closed its Find dialog without searching, back in the document."
	}
	if d.focus == findText {
		return findFieldKey(a, d, k)
	}
	return "NVDA's Find dialog: that key does nothing here, and it didn't reach the page."
}

// findFieldKey handles k in the dialog's field: a typed character is added
// (replacing the text while it is all selected; echoed as NVDA echoes
// typing), Backspace takes the last off (or all of a selected text), and
// ArrowDown / ArrowUp go through the search history, NVDA reading each (in
// the combo box; a plain edit has no history, and there NVDA's line movement
// speaks the field's line, its text, whether or not the caret moved).
func findFieldKey(a *announcer, d *findDialog, k key) string {
	st := a.nvda
	switch {
	case (k.base == "ArrowDown" || k.base == "ArrowUp") && k.plain() && !d.combo:
		if len(d.text) == 0 {
			sayNVDA(a, nvdalocale.T(localeOf(a), "", "blank"))
		} else {
			sayNVDA(a, string(d.text))
		}
		return "NVDA's Find dialog: the field is a plain edit (Keep search history is off), with no search history to go through."
	case (k.base == "ArrowDown" || k.base == "ArrowUp") && k.plain():
		next := d.history + 1
		if k.base == "ArrowUp" {
			next = d.history - 1
		}
		if next < 0 || next >= len(st.findHistory) {
			return "NVDA's Find dialog: no more searches in the history."
		}
		d.history, d.text, d.selected = next, []rune(st.findHistory[next]), true
		sayNVDA(a, st.findHistory[next])
		d.last = findElement(localeOf(a), d)
		return "NVDA's Find dialog: the field shows an earlier search."
	case k.base == "Backspace" && k.plain():
		if len(d.text) == 0 {
			return "NVDA's Find dialog: the field is empty."
		}
		if d.selected {
			sayNVDA(a, string(d.text))
			d.text, d.selected = nil, false
		} else {
			r := d.text[len(d.text)-1]
			d.text = d.text[:len(d.text)-1]
			sayNVDA(a, spellChar(a, []rune{r}, 0)...)
		}
		d.last = findElement(localeOf(a), d)
		return "NVDA's Find dialog: deleted from the field."
	case (k.plain() || k.shift) && (singleChar(k) || k.base == "Space"):
		r, _ := typedRune(k)
		if d.selected {
			d.text, d.selected = nil, false
		}
		d.text = append(d.text, r)
		if preset.NVDATypedCharactersOf(st.settings) != preset.NVDAEchoOff {
			sayNVDA(a, spellChar(a, []rune{r}, 0)...)
		}
		d.last = findElement(localeOf(a), d)
		return "NVDA's Find dialog: typed into the field; Enter searches."
	}
	return "NVDA's Find dialog: that key does nothing in the field."
}

// findOKPressed closes d and searches for its text (onOK), back in the
// document.
func findOKPressed(a *announcer, buf *vbuf, d *findDialog) string {
	st := a.nvda
	st.find = nil
	if len(d.text) == 0 {
		returnToDocument(a, buf)
		return "NVDA closed its Find dialog: with no text, it searched for nothing."
	}
	return doFind(a, buf, string(d.text), d.reverse, d.matchCase, true)
}

// findAgain is NVDA+F3 (reverse: NVDA+Shift+F3): the text searched for last
// again, or the Find dialog when there is none.
func findAgain(a *announcer, buf *vbuf, reverse bool) string {
	st := a.nvda
	if st.findText == "" {
		openFind(a, reverse)
		return "Nothing was searched for yet, so NVDA opened its Find dialog: type the text and press Enter."
	}
	return doFind(a, buf, st.findText, reverse, st.findCase, false)
}

// doFind searches buf for text from the cursor (doFindText): found, the
// cursor moves to the match's start and NVDA reads from it to the end of its
// line. Not found, from the Find dialog's OK (fromDialog) NVDA shows its
// "0 matches" message box; from NVDA+F3 / NVDA+Shift+F3 NVDA says "No next
// occurrence" or "No previous occurrence" (ui.message, whether or not say all
// will resume), opening no window and leaving the cursor and the mode alone
// (shouldUseNotFoundDialog: only the dialog's OK uses the box). The text is
// remembered either way (rememberFind). fromDialog: focus comes back to the
// document from the Find dialog first; NVDA's speech of that is cut off by the
// match's.
func doFind(a *announcer, buf *vbuf, text string, reverse, matchCase, fromDialog bool) string {
	st := a.nvda
	rememberFind(st, text, matchCase)
	story, starts := storyText(buf)
	caret := 0
	if st.line >= 0 && st.line < len(starts) {
		caret = starts[st.line] + st.offset
	}
	at := findIn(story, []rune(text), caret, reverse, matchCase)
	if at < 0 {
		if !fromDialog {
			msg := "No next occurrence"
			if reverse {
				msg = "No previous occurrence"
			}
			messageNVDA(a, tr(a, msg))
			return "NVDA didn't find the text and said \"" + msg + "\" (no message box): its reading cursor stayed where it was."
		}
		returnToDocument(a, buf)
		st.notFound = nvdalocale.TF(localeOf(a), "", `text "%s" not found`, text)
		sayNotFound(a)
		return "NVDA didn't find the text and showed its \"0 matches\" message box: Enter, Escape or Alt+F4 closes it."
	}
	l, off := storyPos(buf, starts, at)
	sayFrom(a, buf, l, off)
	reviewFollow(st)          // the review cursor follows the caret (_set_selection)
	nvdaScrollToCaret(a, buf) // and the page scrolls to it (_set_selection)
	return "NVDA found the text: its reading cursor is at the match, and it read from there to the end of the line."
}

// rememberFind keeps text and its case sensitivity as the search made last
// (_lastFindText, _lastCaseSensitivity), and adds text to the search
// history while findHistory is on (doFindText's _updateSearchHistory).
func rememberFind(st *nvdaState, text string, matchCase bool) {
	st.findText, st.findCase = text, matchCase
	if nvdaSettingsOf(st).FindHistory {
		st.findHistory = addFindHistory(st.findHistory, text)
	}
}

// addFindHistory is history with text in front (_updateSearchHistory): an
// entry differing only in case taken out, at most findHistoryMax kept.
func addFindHistory(history []string, text string) []string {
	out := []string{text}
	for _, h := range history {
		if !strings.EqualFold(h, text) {
			out = append(out, h)
		}
	}
	return out[:min(len(out), findHistoryMax)]
}

// storyText is buf's text as NVDA searches it: the lines one after another
// (a block's text runs straight on into the next block's, as in NVDA's
// buffer; a line cut at the maximum line length goes on after a space), and
// where each line starts in it.
func storyText(buf *vbuf) ([]rune, []int) {
	var story []rune
	starts := make([]int, len(buf.lines))
	for i, l := range buf.lines {
		starts[i] = len(story)
		story = append(story, []rune(lineText(l))...)
		if l.wraps {
			story = append(story, ' ')
		}
	}
	return story, starts
}

// storyPos is the line and offset of story offset at, given where each line
// starts (a wrapped line's trailing space counts as the next line's start).
func storyPos(buf *vbuf, starts []int, at int) (int, int) {
	l := 0
	for i, s := range starts {
		if s <= at {
			l = i
		}
	}
	off := at - starts[l]
	if off >= utf8.RuneCountInString(lineText(buf.lines[l])) && l+1 < len(buf.lines) {
		return l + 1, 0
	}
	return l, off
}

// findIn is where text is in story searching from caret
// (OffsetsTextInfo.find): forwards, the first match starting past caret;
// backwards, the match ending last at or before caret; -1 for none. Case is
// ignored unless matchCase.
func findIn(story, text []rune, caret int, reverse, matchCase bool) int {
	if len(text) == 0 {
		return -1
	}
	eq := func(a, b rune) bool { return a == b || !matchCase && unicode.ToLower(a) == unicode.ToLower(b) }
	matchAt := func(i int) bool {
		if i < 0 || i+len(text) > len(story) {
			return false
		}
		for j, r := range text {
			if !eq(story[i+j], r) {
				return false
			}
		}
		return true
	}
	if reverse {
		for i := min(caret, len(story)) - len(text); i >= 0; i-- {
			if matchAt(i) {
				return i
			}
		}
		return -1
	}
	for i := caret + 1; i+len(text) <= len(story); i++ {
		if matchAt(i) {
			return i
		}
	}
	return -1
}

// sayFrom moves the cursor to offset off on line l and reads from there to
// the end of the line, as NVDA reads a match (the containers entered on the
// way announced). A match inside a link (or another field read as one
// piece) reads its role, then its text from the match on.
func sayFrom(a *announcer, buf *vbuf, l, off int) {
	st := a.nvda
	var segs []vbufSeg
	pos := 0 // where s starts in the line's text (segOffset's count)
	for _, s := range buf.lines[l].segs {
		n := utf8.RuneCountInString(s.text)
		switch {
		case len(segs) > 0:
			segs = append(segs, s)
		case s.text == "" && pos >= off:
			segs = append(segs, s)
		case s.text != "" && off < pos+n:
			if off > pos && !s.field {
				s.text = string([]rune(s.text)[off-pos:])
			} else if off > pos && (s.cut || buf.nodes[s.node].field.Content == s.text) {
				// Inside a field read as one piece (a link), or the piece
				// of it on this line: its role, and its text from the match
				// on (a name that is its text too; see cutField).
				s.text = string([]rune(s.text)[off-pos:])
				s.at += off - pos
				s.cut = true
			}
			segs = append(segs, s)
		}
		if n > 0 {
			pos += n + 1
		}
	}
	items, stack := speakSegsMarks(localeOf(a), buf, segs, nodesOf(buf, st.stack), preset.BrowseCaret, &st.cell, &st.format)
	sayNVDA(a, items...)
	st.stack = backendIDs(buf, stack)
	setCursor(st, buf, l, off)
}

// sayNotFound says NVDA's "0 matches" message box as it opens: the dialog,
// its text, and its OK button, which has focus.
func sayNotFound(a *announcer) {
	sayNVDA(a, preset.AnnounceNVDA(localeOf(a), settingsOf(a), notFoundElement(a), nil)...)
}

// notFoundElement is the "0 matches" message box's OK button, its focused
// control, as NVDA sees it.
func notFoundElement(a *announcer) *preset.FocusedElement {
	str := func(s string) *string { return &s }
	loc := localeOf(a)
	return &preset.FocusedElement{Role: str("button"), Name: str(nvdalocale.T(loc, "", "OK")), NodeID: 410,
		Context: []preset.ContextItem{{Role: "dialog", Name: nvdalocale.T(loc, "", "0 matches"), Description: a.nvda.notFound}}}
}

// notFoundKey handles key k while NVDA's "0 matches" message box is open:
// Enter, Space, Escape or Alt+F4 closes it, back in the document; NVDA's report
// commands answer at its OK button.
func notFoundKey(a *announcer, buf *vbuf, k key) string {
	if cmd := windowReportCommand(k); cmd != reportNone {
		return nvdaWindowReport(a, notFoundWindow(a), cmd, a.nvda.repeats)
	}
	if (k.base == "Enter" || k.base == "Escape" || k.base == "Space") && !k.ctrl && !k.alt && !k.nvda && !k.meta || k.altF4() {
		a.nvda.notFound = ""
		returnToDocument(a, buf)
		return "NVDA closed its \"0 matches\" message box, back in the document."
	}
	return "NVDA's \"0 matches\" message box is open: only Enter, Space, Escape or Alt+F4 (closing it) and NVDA's global commands do anything, and the key didn't reach the page."
}
