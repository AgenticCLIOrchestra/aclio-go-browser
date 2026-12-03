package session

import (
	"encoding/json"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// A page loading, as NVDA's browse mode meets a new document the first time
// it gains focus (browseMode's event_treeInterceptor_gainFocus, after
// virtualBuffers' _loadBufferDone):
//   - Focus on a field or widget NVDA can't operate in browse mode: focus
//     mode, as for any focus change.
//   - Otherwise, with enableOnPageLoad (on by default), browse mode, its sound
//     played if the mode changed. The cursor goes to the focused element, or
//     where it was when this address was last left (a web page's remembered
//     caret position), else the top. With autoSayAllOnPageLoad (on by
//     default), NVDA says the document's name (its title) and reads from
//     the cursor to the end (say all); off, it says "<title> document" and
//     the cursor's line.
//   - With enableOnPageLoad off: focus mode, and "<title> document".
//
// Only a top document that loads while the screen readers are announcing
// does this, in the active tab (a tab that loaded in the background does it
// when it becomes active), when NVDA is in focus, browse or native
// selection mode and its modes include browse mode.

// pageLoad handles a load entry (its JSON: whether an element had focus).
func pageLoad(a *announcer, js string) {
	var e struct {
		Focused bool `json:"focused"`
	}
	if json.Unmarshal([]byte(js), &e) != nil || a.nvda == nil || a.cdp == nil {
		return
	}
	st := a.nvda
	st.letterNavOff = false // a new document's browse mode starts with single letter navigation on
	if !e.Focused {
		a.last = nil // focus is on the document
	}
	switch modeOf(st) {
	case action.NVDAModeFocus, action.NVDAModeBrowse, action.NVDAModeNativeSelection:
	default:
		return // asleep, reviewing, input help, a key passing through
	}
	if !modeAllowed(st, action.NVDAModeBrowse) {
		return
	}
	set := nvdaSettingsOf(st)
	if a.last != nil && set.AutoPassThroughOnFocusChange && preset.NVDAShouldPassThrough(a.last) {
		if modeOf(st) != action.NVDAModeFocus {
			switchMode(a, st, action.NVDAModeFocus, true)
		} else {
			st.auto = true
		}
		return
	}
	var title string
	if err := evalValue(a, `document.title`, &title); err != nil {
		return
	}
	title = strings.TrimSpace(title)
	document := nvdalocale.T(localeOf(a), "", "document")
	if !set.EnableOnPageLoad {
		switchMode(a, st, action.NVDAModeFocus, false)
		if a.last == nil {
			sayNVDA(a, title, document)
		}
		return
	}
	if modeOf(st) == action.NVDAModeFocus {
		switchMode(a, st, action.NVDAModeBrowse, false)
	}
	// Reloaded, the address is the same and the cursor already where it
	// was; a new address takes where the cursor was when it was last left.
	moved := a.page.URL() != st.url
	buf, err := vbufFor(a)
	if err != nil {
		return
	}
	st.stack, st.sel, st.format = nil, nil, formatCache{} // a new document: no containers read yet, nothing selected
	if pos, ok := st.caretAt[st.url]; ok && moved && a.last == nil && len(buf.lines) > 0 {
		setCursor(st, buf, max(0, min(pos[0], len(buf.lines)-1)), pos[1])
	}
	if a.last != nil {
		cursorToFocus(a)
	}
	if len(buf.lines) == 0 {
		sayNVDA(a, title, document)
		return
	}
	if set.AutoSayAllOnPageLoad {
		sayNVDA(a, title)
		sayAll(a, buf)
		return
	}
	sayNVDA(a, title, document)
	speakLine(a, buf, st.line)
}

// rememberCaret keeps where the reading cursor is in st's web document
// (http, https, ftp or file), as NVDA remembers it when the document goes
// (shouldRememberCaretPositionAcrossLoads).
func rememberCaret(st *nvdaState) {
	scheme, _, ok := strings.Cut(st.url, "://")
	if !ok {
		return
	}
	switch scheme {
	case "http", "https", "ftp", "ftps", "file":
	default:
		return
	}
	if st.caretAt == nil {
		st.caretAt = map[string][2]int{}
	}
	st.caretAt[st.url] = [2]int{st.line, st.offset}
}
