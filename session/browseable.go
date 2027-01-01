package session

import (
	"slices"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's browseable messages (ui.browseableMessage): a dialog of NVDA's
// own, titled, showing a message in a web view, one line per line of the
// text, with Copy and Close buttons. NVDA+X pressed twice shows the last
// speech in one, NVDA+F and NVDA+Shift+F pressed twice the formatting,
// NVDA+Shift+Up arrow pressed four times the selection, NVDA+K pressed
// twice a link's destination. The web view is a document NVDA opens in
// browse mode, so as focus lands in it NVDA says the dialog ("<title>
// dialog") and, as on any page load, the document's name (its title) and
// reads it through (autoSayAllOnPageLoad). Keys go to the dialog while it
// is open: Tab moves to the buttons, Alt+C copies the message ("Copied to
// clipboard"), Escape closes it, back in the page (or in the JavaScript
// dialog it opened over, see jsdialog.go). Its document is read
// with browse mode's caret keys (cursorManager's, see cursorManagerKey):
// the arrows by line and character, Control with them by word and
// paragraph, Alt+Up / Down arrow by sentence, Home / End, Page Up / Down,
// Control+Home / End, Shift with them selecting ("… selected" /
// "… unselected"), Control+A selecting all and Control+C copying the
// selection ("Copied to clipboard: …", or "No selection"); the review
// cursor follows its caret, in document review (review.handleCaretMove).

// The message window's controls, in tab order.
type messageControl int

const (
	msgDocument messageControl = iota
	msgCopy
	msgClose
)

// browseableMsg is the open message window.
type browseableMsg struct {
	title string
	text  string
	lines []string
	// doc is the text NVDA reads: lines, each ended by "\n" (the Log
	// Viewer's: text); caret its selection, the browse mode caret's (the Log
	// Viewer's edit's, its caret at the active end).
	doc   *recogResult
	caret docCaret
	focus messageControl
	// logViewer is set for NVDA's Log Viewer (see devinfo.go), a read-only
	// edit, not a browse mode message: lines keeps its empty lines.
	logViewer bool
}

// messageDoc is a message window's document text, its lines in a browse
// mode document (breakless), its words browse mode's (wordUnitOf, within
// the line: each line is a text node of its own).
func messageDoc(st *nvdaState, lines []string) *recogResult {
	var b strings.Builder
	for _, l := range lines {
		b.WriteString(l)
		b.WriteByte('\n')
	}
	return newTextResult(b.String(), func(text []rune, o int) (int, int) {
		return lineWordAt(wordUnitOf(st), text, o, true)
	}, true)
}

// lineWordAt is the word at o of text (its lines ended by "\n") as u finds
// it in o's line alone (nvdaWordOffsets). With breakless the line feed goes
// with the line's last word (a line has no character after it in NVDA's
// buffer); otherwise a line feed, and the end of the text, is a unit of its
// own.
func lineWordAt(u wordUnit, text []rune, o int, breakless bool) (int, int) {
	if o < 0 || o >= len(text) {
		return o, o + 1
	}
	ls, le := o, o
	for ls > 0 && text[ls-1] != '\n' {
		ls--
	}
	for le < len(text) && text[le] != '\n' {
		le++
	}
	if o == le {
		if !breakless || le == ls {
			return o, o + 1
		}
		o = le - 1
	}
	s, e := nvdaWordOffsets(u, text[ls:le], o-ls)
	s, e = ls+s, ls+min(e, le-ls)
	if breakless && e == le && le < len(text) {
		e++
	}
	return s, e
}

// messageCaretPos is m's caret: its selection's start in a message window (the
// cursor manager's caret), its active end in the Log Viewer (an edit's).
func messageCaretPos(m *browseableMsg) int {
	if m.logViewer && m.caret.anchoredAtStart {
		return m.caret.end
	}
	return m.caret.start
}

// messageCaretLine is the line of m.lines the caret is on.
func messageCaretLine(m *browseableMsg) int {
	p := min(max(messageCaretPos(m), 0), len(m.doc.text))
	return max(0, min(strings.Count(string(m.doc.text[:p]), "\n"), len(m.lines)-1))
}

// messageLineStart is where line l of m starts in its text.
func messageLineStart(m *browseableMsg, l int) int {
	if l <= 0 || len(m.doc.lines) == 0 {
		return 0
	}
	return m.doc.lines[min(l, len(m.doc.lines))-1]
}

// messageCaretToLine collapses m's caret to the start of line l.
func messageCaretToLine(m *browseableMsg, l int) {
	p := messageLineStart(m, l)
	m.caret = docCaret{start: p, end: p, anchoredAtStart: true}
}

// messageSelectedText is m's selected text, empty for none.
func messageSelectedText(m *browseableMsg) []rune {
	return m.doc.textOf(m.caret.start, m.caret.end)
}

// openBrowseable shows text in a message window titled title and reads it
// as NVDA does as it opens.
func openBrowseable(a *announcer, title, text string) {
	st := a.nvda
	m := &browseableMsg{title: title, text: text}
	for _, l := range strings.Split(strings.TrimRight(text, "\n"), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			m.lines = append(m.lines, l)
		}
	}
	m.doc = messageDoc(st, m.lines)
	m.caret.anchoredAtStart = true
	st.message = m
	// The window's own speech isn't a command's report: in on-demand speech
	// mode it is silent, even when the command that opened it speaks.
	was := st.onDemand
	st.onDemand = false
	defer func() { st.onDemand = was }()
	sayNVDA(a, title, tr(a, "dialog"))
	sayNVDA(a, title) // the document's name, then say all
	for i, l := range m.lines {
		sayNVDA(a, l)
		messageCaretToLine(m, i)
	}
	messageReviewFollows(a, m, false)
}

// sayWindowSelection is NVDA+Shift+Up arrow (script_reportCurrentSelection)
// over selected text t: "No selection"; pressed twice (repeats 1) spelled,
// three times with character descriptions, when shorter than
// MaxSelectionReportingLength; otherwise "… selected".
func sayWindowSelection(a *announcer, t []rune, repeats int) {
	switch {
	case len(t) == 0:
		messageNVDA(a, tr(a, "No selection"))
	case repeats > 0 && len(t) < maxSelectionLength(settingsOf(a)):
		saySpelling(a, string(t), repeats > 1)
	default:
		sayNVDA(a, selectedMessage(localeOf(a), settingsOf(a), t))
	}
}

// windowReport runs report command k at message window m's own cursor and
// returns what to report back, "" for a command it doesn't simulate:
// NVDA+Up arrow its line (spelled pressed twice), NVDA+Down arrow its lines
// from there on (say all), NVDA+Shift+Up arrow its selection, NVDA+Tab its
// document ("<title> document"), NVDA+T its title.
func windowReport(a *announcer, m *browseableMsg, k key, repeats int) string {
	const reported = "NVDA reported this in its message window; nothing changed."
	switch {
	case k.base == "ArrowUp" && !k.shift:
		switch {
		case len(m.lines) == 0:
			sayNVDA(a, tr(a, "blank"))
		case repeats > 0:
			saySpelling(a, m.lines[messageCaretLine(m)], repeats > 1)
		default:
			sayNVDA(a, m.lines[messageCaretLine(m)])
		}
		return reported
	case k.base == "ArrowDown" && !k.shift:
		textSayAll(a, m.doc, &m.caret)
		messageReviewFollows(a, m, false)
		return "NVDA read its message window to the end."
	case k.base == "ArrowUp" && k.shift:
		sayWindowSelection(a, messageSelectedText(m), repeats)
		return reported
	case k.base == "Tab" && !k.shift:
		sayNVDA(a, m.title, tr(a, "document"))
		return reported
	case strings.EqualFold(k.base, "t") && !k.shift:
		sayNVDA(a, m.title)
		return reported
	}
	return ""
}

// windowGlobalKeys are NVDA's global commands that don't look at the page
// or the cursor, which work in a message window and in NVDA's own dialogs
// (see nvdawindow.go) as anywhere: repeating and copying the last speech,
// the clipboard, the status line, the time, the battery status, the
// program's name, the audio ducking and sound split modes, the speech mode,
// the setting keys, and saving and reverting the configuration (see
// nvdaconfig.go), and the screen curtain (see screencurtain.go).
var windowGlobalKeys = []string{
	"NVDA+x", "NVDA+control+x", "NVDA+c", "NVDA+end", "NVDA+f12", "NVDA+s",
	"NVDA+shift+b", "NVDA+control+f1", "NVDA+shift+d", "NVDA+alt+s",
	"NVDA+2", "NVDA+3", "NVDA+4", "NVDA+5", "NVDA+6", "NVDA+7", "NVDA+p", "NVDA+u", "NVDA+m",
	"NVDA+control+c", "NVDA+control+r", "NVDA+control+escape",
}

// windowGlobal reports whether k is one of windowGlobalKeys.
func windowGlobal(k key) bool {
	id := gestureID(k)
	for _, g := range windowGlobalKeys {
		if gestureID(parseKey(g)) == id {
			return true
		}
	}
	return false
}

// browseableResult is what an action that opened a message window reports.
func browseableResult(what string) string {
	return "NVDA showed " + what + " in a window of its own (a browseable message) and read it: keys go to it (the arrows, Control+arrows, Home and End read it as browse mode does, Shift selects, Control+C copies the selection; Tab reaches its Copy and Close buttons, Alt+C copies the message, Escape or Alt+F4 closes it)."
}

// sayMessageFocus says message window m's focus as focus moves to it: its
// Copy or Close button, or its document (its name and role, then its line).
// withDialog: focus comes from outside the window (NVDA's menu closing),
// whose title and role come first.
func sayMessageFocus(a *announcer, m *browseableMsg, withDialog bool) {
	loc := localeOf(a)
	str := func(s string) *string { return &s }
	dialog := []preset.ContextItem{{Role: "dialog", Name: m.title}}
	prev := &preset.FocusedElement{Context: dialog}
	if withDialog {
		prev = nil
	}
	switch m.focus {
	case msgCopy:
		label := nvdalocale.T(loc, "", "&Copy")
		name, _ := stripAccel(label)
		fe := &preset.FocusedElement{Role: str("button"), Name: str(name), NodeID: 501, Context: dialog}
		fe.KeyShortcuts = accelOf(label)
		sayNVDA(a, preset.AnnounceNVDA(loc, settingsOf(a), fe, prev)...)
	case msgClose:
		fe := &preset.FocusedElement{Role: str("button"), Name: str(nvdalocale.T(loc, "", "Close")), NodeID: 502, Context: dialog}
		sayNVDA(a, preset.AnnounceNVDA(loc, settingsOf(a), fe, prev)...)
	default:
		if withDialog {
			sayNVDA(a, m.title, tr(a, "dialog"))
		}
		sayNVDA(a, m.title, tr(a, "document"))
		if len(m.lines) > 0 {
			sayNVDA(a, m.lines[messageCaretLine(m)])
		}
	}
}

// browseableKey handles key k (pressed repeats times before it) while a
// message window is open, and returns what to report back. buf is the
// page's document closing it returns to; nil when the window is open over a
// JavaScript dialog, which gets the focus back instead.
func browseableKey(a *announcer, buf *vbuf, k key, repeats int) string {
	st := a.nvda
	m := st.message
	if m.logViewer {
		return logViewerKey(a, buf, k, repeats)
	}
	closeIt := func() string {
		st.message = nil
		if st.recog != nil {
			// Opened from its Result document (see recog.go), which gets
			// the focus back (event_gainFocus: LiveText watches again).
			recogGainFocus(a, st.recog)
			return "NVDA closed its message window, back in its Result document."
		}
		if jd := st.jsDialog; jd != nil {
			// Opened over a JavaScript dialog (see jsdialog.go), whose
			// control gets the focus back: NVDA says the dialog again, then
			// the control (eventHandler.doPreGainFocus: the foreground and
			// the focus ancestors that changed).
			jd.last = nil
			if jd.kind == colorChooserKind {
				// A field gets its number read as selected again.
				colorFocus(a, jd, jd.focus)
			} else {
				sayJSDialogControl(a, jd)
			}
			return "NVDA closed its message window, back in " + dialogWhat(jd) + ", which is still open."
		}
		returnToDocument(a, buf)
		return "NVDA closed its message window, back in the page."
	}
	copyIt := func() string {
		if !writeClipboard(a, m.text) {
			messageNVDA(a, tr(a, "Unable to copy"))
			return "NVDA couldn't copy the message."
		}
		messageNVDA(a, tr(a, "Copied to clipboard"))
		return "NVDA copied the message to the clipboard."
	}
	switch {
	case k.base == "Escape" && !k.ctrl && !k.alt && !k.nvda, k.altF4():
		// Alt+F4 closes the window as Escape does (its close handler, the
		// Close button's).
		return closeIt()
	case k.alt && !k.ctrl && !k.nvda && strings.EqualFold(k.base, "c"):
		return copyIt()
	case k.base == "Tab" && !k.ctrl && !k.alt && !k.nvda:
		step := 1
		if k.shift {
			step = 2
		}
		m.focus = (m.focus + messageControl(step)) % 3
		sayMessageFocus(a, m, false)
		return "NVDA's message window: focus moved."
	case (k.base == "Enter" || k.base == "Space") && k.plain() && m.focus != msgDocument:
		if m.focus == msgCopy {
			return copyIt()
		}
		return closeIt()
	case k.nvda && !k.ctrl && !k.alt && m.focus == msgDocument:
		// The report commands, at the window's own cursor (spoken on
		// demand too).
		msg := ""
		onDemand(a.nvda, func() { msg = windowReport(a, m, k, repeats) })
		if msg != "" {
			return msg
		}
		return "NVDA's message window is open: that key isn't simulated there, and it didn't reach the page."
	case k.nvda || k.meta || m.focus != msgDocument:
		return "NVDA's message window is open: that key isn't simulated there, and it didn't reach the page."
	}
	// The document, in browse mode (cursorManager's keys).
	if len(m.lines) == 0 {
		sayNVDA(a, tr(a, "blank"))
		return "NVDA's message window is empty."
	}
	id := gestureID(k)
	is := func(gs ...string) bool {
		return slices.ContainsFunc(gs, func(g string) bool { return gestureID(parseKey(g)) == id })
	}
	if is("control+c") {
		// script_copyToClipboard: NVDA copies its selection itself.
		t := messageSelectedText(m)
		if len(t) == 0 {
			messageNVDA(a, tr(a, "No selection"))
			return "NVDA's message window has no selection: nothing was copied, and the key didn't reach the page."
		}
		if err := copyText(a, messageClipboardText(t)); err != nil {
			return "NVDA couldn't copy the selection: " + err.Error()
		}
		return "NVDA copied the selected text of its message window; the key didn't reach the page."
	}
	switch cursorManagerKey(a, m.doc, &m.caret, is) {
	case cursorMoved:
		messageCaretMoved(a, m)
		return "NVDA read its message window at its cursor; the key didn't reach the page."
	case cursorSelected:
		messageCaretMoved(a, m)
		return "NVDA changed its selection in its message window; the key didn't reach the page."
	}
	return "NVDA's message window: that key does nothing there, and it didn't reach the page."
}

// messageCaretMoved is review.handleCaretMove as message window m's caret
// moves (CursorManager._set_selection): with the review cursor following
// the caret (reviewCursor.followCaret), object review switches to document
// review, and the review cursor goes to the caret, the navigator object
// its document; in screen review nothing moves.
func messageCaretMoved(a *announcer, m *browseableMsg) { messageReviewFollows(a, m, true) }

// messageReviewFollows moves the review cursor to message window m's caret as
// messageCaretMoved does; switchMode says whether object review becomes document
// review (a caret key: review.handleCaretMove) or not (say all, which only
// calls api.setReviewPosition: the review position is in the document while
// the mode stays, winNavState.docMode).
func messageReviewFollows(a *announcer, m *browseableMsg, switchMode bool) {
	st := a.nvda
	if a.cdp == nil || st.message != m || m.focus != msgDocument || !nvdaSettingsOf(st).FollowCaret || reviewModeOf(st) == reviewScreen {
		return
	}
	t := focusedWindowTree(a, st)
	if t == nil || t.focus < 0 {
		return
	}
	winSync(a, st, t)
	if switchMode {
		st.reviewMode = reviewDocument
	}
	w := &st.winNav
	w.id, w.inPage = t.objs[t.focus].id, false
	w.docMode = ""
	if !switchMode {
		w.docMode = reviewModeOf(st)
	}
	l := messageCaretLine(m)
	w.line, w.offset = l, messageCaretPos(m)-messageLineStart(m, l)
}

// messageClipboardText is selected text t as NVDA copies it from a virtual
// buffer (_get_clipboardText): each paragraph without its line break, the
// paragraphs joined with "\r\n".
func messageClipboardText(t []rune) string {
	parts := strings.Split(strings.ReplaceAll(string(t), "\r", ""), "\n")
	for len(parts) > 0 && parts[0] == "" {
		parts = parts[1:]
	}
	for len(parts) > 0 && parts[len(parts)-1] == "" {
		parts = parts[:len(parts)-1]
	}
	return strings.Join(parts, "\r\n")
}
