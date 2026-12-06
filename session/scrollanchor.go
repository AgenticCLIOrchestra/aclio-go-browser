package session

import (
	"encoding/json"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// A same-page link followed, as NVDA's browse mode follows it in Chrome:
// Blink scrolls to the element the fragment names and fires
// kScrolledToAnchor on it, which Chromium raises on Windows as
// EVENT_SYSTEM_SCROLLINGSTART (BrowserAccessibilityManagerWin). NVDA's
// Chrome buffer handles it in event_scrollingStart (gecko_ia2's, run
// before the buffer is ready too) with browseMode's _handleScrollTo:
// unless the cursor already overlaps the target's first line, it reads
// that line as a caret move does (OutputReason.CARET: the containers it
// enters, as ArrowDown says them) and puts the cursor at its start, the
// selection collapsed there (_set_selection: Tab then goes on from the
// target, not from the focus, and the review cursor follows the caret).
//
// The event reaches the tree interceptor whatever its mode
// (eventHandler doesn't check passThrough), so it is read in focus mode
// too: a link activated in browse or focus mode, clicked, followed with
// VO-Space, or a script setting location.hash. Asleep, NVDA hears nothing;
// in on-demand speech mode the move is silent (caret speech isn't on
// demand). A focusable target takes focus too (Blink's fragment anchor),
// which NVDA speaks as any focus change, its cursor moving there: the
// scroll then overlaps it and says nothing more.
//
// Only the active tab's top document does this, when the preset allows
// browse mode (otherwise there is no browse mode document). The target
// must be in NVDA's buffer with content of its own. VoiceOver's cursor
// follows the fragment its own way (see voKey).

// scrolledToAnchor handles an anchor entry (its JSON: the URL the document
// was at and the one it went to).
func scrolledToAnchor(a *announcer, js string) {
	var e struct {
		From string `json:"from"`
		URL  string `json:"url"`
	}
	if json.Unmarshal([]byte(js), &e) != nil || a.nvda == nil || a.cdp == nil || a.page == nil {
		return
	}
	st := a.nvda
	if modeOf(st) == action.NVDAModeSleep || !modeAllowed(st, action.NVDAModeBrowse) {
		return
	}
	// The same fragment again scrolls to it again.
	was := e.From
	if was == e.URL {
		was, _, _ = strings.Cut(was, "#")
	}
	frag, ok := fragmentMove(was, e.URL)
	if !ok {
		return
	}
	buf, err := vbufFor(a)
	if err != nil {
		return
	}
	id := fragmentTarget(a, frag)
	if id == 0 {
		return
	}
	n, ok := buf.byBackend[id]
	if !ok {
		return
	}
	l, ok := buf.lineOf[n]
	if !ok || l == st.line {
		return // the cursor is on its first line already
	}
	speakLine(a, buf, l)
	st.sel = nil
	st.caretByFocus = false
	reviewFollow(st)
	if err := syncAppSelection(a, buf); err != nil {
		return
	}
	if modeOf(st) == action.NVDAModeBrowse && nvdaSettingsOf(st).AutoPassThroughOnCaretMove {
		_ = caretPassThrough(a, buf)
	}
}

// sameDocument reports whether url is the document at was, its fragment
// alone changed (or not): a same-page link or location.hash keeps the
// document, and NVDA's browse mode cursor in it. As HTML's fragment
// navigation has it, url has a fragment: one without loads a new document.
func sameDocument(was, url string) bool {
	wasBase, _, _ := strings.Cut(was, "#")
	base, _, hasFrag := strings.Cut(url, "#")
	return was != "" && hasFrag && base == wasBase
}
