package session

import (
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
// is open: the arrows read its lines, Tab moves to the buttons, Alt+C
// copies the message ("Copied to clipboard"), Escape closes it, back in
// the page.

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
	line  int // the browse mode cursor's line in the message
	focus messageControl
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
	st.message = m
	sayNVDA(a, title, tr(a, "dialog"))
	sayNVDA(a, title) // the document's name, then say all
	for i, l := range m.lines {
		sayNVDA(a, l)
		m.line = i
	}
}

// browseableResult is what an action that opened a message window reports.
func browseableResult(what string) string {
	return "NVDA showed " + what + " in a window of its own (a browseable message) and read it: keys go to it (arrows read its lines, Tab reaches its Copy and Close buttons, Alt+C copies, Escape closes it)."
}

// browseableKey handles key k while a message window is open, and returns
// what to report back.
func browseableKey(a *announcer, buf *vbuf, k key) string {
	st := a.nvda
	m := st.message
	loc := localeOf(a)
	closeIt := func() string {
		st.message = nil
		returnToDocument(a, buf)
		return "NVDA closed its message window, back in the page."
	}
	copyIt := func() string {
		if !writeClipboard(a, m.text) {
			sayNVDA(a, tr(a, "Unable to copy"))
			return "NVDA couldn't copy the message."
		}
		sayNVDA(a, tr(a, "Copied to clipboard"))
		return "NVDA copied the message to the clipboard."
	}
	switch {
	case k.base == "Escape" && !k.ctrl && !k.alt && !k.nvda:
		return closeIt()
	case k.alt && !k.ctrl && !k.nvda && strings.EqualFold(k.base, "c"):
		return copyIt()
	case k.base == "Tab" && !k.ctrl && !k.alt && !k.nvda:
		step := 1
		if k.shift {
			step = 2
		}
		m.focus = (m.focus + messageControl(step)) % 3
		str := func(s string) *string { return &s }
		dialog := []preset.ContextItem{{Role: "dialog", Name: m.title}}
		switch m.focus {
		case msgCopy:
			label := nvdalocale.T(loc, "", "&Copy")
			name, _ := stripAccel(label)
			fe := &preset.FocusedElement{Role: str("button"), Name: str(name), NodeID: 501, Context: dialog}
			fe.KeyShortcuts = accelOf(label)
			sayNVDA(a, preset.AnnounceNVDA(loc, settingsOf(a), fe, &preset.FocusedElement{Context: dialog})...)
		case msgClose:
			fe := &preset.FocusedElement{Role: str("button"), Name: str(nvdalocale.T(loc, "", "Close")), NodeID: 502, Context: dialog}
			sayNVDA(a, preset.AnnounceNVDA(loc, settingsOf(a), fe, &preset.FocusedElement{Context: dialog})...)
		default:
			// Back in the document: its name and role, then its line.
			sayNVDA(a, m.title, tr(a, "document"))
			if len(m.lines) > 0 {
				sayNVDA(a, m.lines[m.line])
			}
		}
		return "NVDA's message window: focus moved."
	case (k.base == "Enter" || k.base == "Space") && k.plain() && m.focus != msgDocument:
		if m.focus == msgCopy {
			return copyIt()
		}
		return closeIt()
	case k.nvda || k.meta || m.focus != msgDocument:
		return "NVDA's message window is open: that key isn't simulated there, and it didn't reach the page."
	}
	// The document, in browse mode.
	if len(m.lines) == 0 {
		sayNVDA(a, tr(a, "blank"))
		return "NVDA's message window is empty."
	}
	last := len(m.lines) - 1
	switch {
	case k.base == "ArrowDown" && !k.ctrl && !k.alt && !k.shift:
		m.line = min(m.line+1, last)
	case k.base == "ArrowUp" && !k.ctrl && !k.alt && !k.shift:
		m.line = max(m.line-1, 0)
	case k.base == "Home" && k.ctrl && !k.alt && !k.shift:
		m.line = 0
	case k.base == "End" && k.ctrl && !k.alt && !k.shift:
		m.line = last
	default:
		return "NVDA's message window: that key does nothing there, and it didn't reach the page."
	}
	sayNVDA(a, m.lines[m.line])
	return "NVDA read a line of its message window."
}
