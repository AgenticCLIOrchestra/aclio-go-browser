package session

import (
	"encoding/json"
	"fmt"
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
// A new document starts with single letter navigation on and native
// selection mode off (each browse mode document has its own, cursorManager's
// _nativeAppSelectionMode). With nativeSelectionMode (off by default), it
// starts in native selection mode instead, before the above and silently:
// the page's selection cleared and NVDA's put into it
// (_initialize_nativeAppSelectionModeSupport).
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
	a.title = ""            // a new document: its title not spoken yet
	st.letterNavOff = false // a new document's browse mode starts with single letter navigation on
	st.native = false       // and native selection mode off (cursorManager's _nativeAppSelectionMode)
	// It hasn't had NVDA's first focus yet, whatever mode NVDA is in: loaded
	// while asleep (or reviewing), it has it at the first switch to browse
	// mode after (switchMode's docFirstFocus), as NVDA's tree interceptor
	// gains focus only once NVDA is awake.
	delete(st.focusedDocs, a.page)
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
	// Reloaded, the address is the same and the cursor already where it
	// was; a new address takes where the cursor was when it was last left.
	moved := a.page.URL() != st.url
	// A new document's first focus, before the focus event and the mode it
	// brings: native selection mode with the setting on.
	docFirstFocus(a, st)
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
	a.title = title // the load says it: a change to it queued meanwhile is part of the load (titleChangeNVDA)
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

// A page loading, as VoiceOver meets it in Chrome: Chromium posts
// load-complete (kAXLoadCompleteNotification) on the root web area when the
// top document finishes loading (BrowserAccessibilityManagerMac), and
// VoiceOver "responds to this notification by changing focus": its cursor
// goes to the web area, which it speaks as VO-Fn-F3 does with nothing
// focused, its name (the page's title) and Chromium's role description for
// it, "HTML content" (IDS_AX_ROLE_WEB_AREA; medium confidence on the
// wording). Then, as VoiceOver Utility › Web › General, "When loading a new
// webpage", has it (voLoadSettings):
//   - with "Speak webpage summary" on, a summary of the page's items, built
//     from the rotor's lists: "<N> headings, <M> links" (low confidence on
//     the wording: Apple's guide only gives "… has 14 headers 52 links…");
//   - with "Automatically speak the webpage" on, the page read from the top
//     as VO-A reads it, the cursor ending on the last item read.
// The load percentage VoiceOver speaks while a page loads isn't simulated:
// the page has loaded by the time an action ends.
//
// Only a top document that loads while the screen readers are announcing
// does this, in the active tab, when the page didn't put focus on an element
// (VoiceOver's cursor then follows focus there, the focus change saying the
// element). VoiceOver speaks only while it is on (NVDA in focus mode, after
// NVDA's own page load handling, whose browse mode turns it off); its cursor
// starts over at the web area either way. NVDA hears none of it.

// voLoadSettings are VoiceOver's "When loading a new webpage" options
// (preset.Preset's VoiceOverSpeakSummary and VoiceOverAutoSpeak), both off
// by default.
type voLoadSettings struct {
	summary, autoSpeak bool
}

// SetVoiceOverSpeakSummary turns VoiceOver's "Speak webpage summary" on or
// off for b (preset.Preset's VoiceOverSpeakSummary; see pageload.go).
func SetVoiceOverSpeakSummary(b *Browser, on bool) {
	if a := b.announcer; a != nil {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.voLoad.summary = on
	}
	b.voiceOverLoad.summary = on
}

// VoiceOverSpeakSummary reports whether b's VoiceOver speaks a summary of a
// page that loads.
func VoiceOverSpeakSummary(b *Browser) bool {
	return b != nil && b.voiceOverLoad.summary
}

// SetVoiceOverAutoSpeak turns VoiceOver's "Automatically speak the webpage"
// on or off for b (preset.Preset's VoiceOverAutoSpeak; see pageload.go).
func SetVoiceOverAutoSpeak(b *Browser, on bool) {
	if a := b.announcer; a != nil {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.voLoad.autoSpeak = on
	}
	b.voiceOverLoad.autoSpeak = on
}

// VoiceOverAutoSpeak reports whether b's VoiceOver reads a page that loads
// from the top.
func VoiceOverAutoSpeak(b *Browser) bool {
	return b != nil && b.voiceOverLoad.autoSpeak
}

// voPageLoad handles a load entry (its JSON: whether an element had focus)
// for VoiceOver, after pageLoad handled it for NVDA.
func voPageLoad(a *announcer, js string) {
	var e struct {
		Focused bool `json:"focused"`
	}
	if json.Unmarshal([]byte(js), &e) != nil || a.cdp == nil || a.page == nil {
		return
	}
	// A new document: the cursor starts over, at the web area, or follows
	// focus to the element the page focused; the menus and Find field close
	// with the old document.
	cur := voCursorOf(a)
	cur.item, cur.backend, cur.area, cur.url = "", 0, "", a.page.URL()
	voStopControl(cur)
	a.vo.menu, a.vo.findOpen = nil, false
	if e.Focused {
		return
	}
	cur.focus = 0
	if !voiceOverOn(a) {
		return
	}
	var title string
	if err := evalValue(a, `document.title`, &title); err != nil {
		return
	}
	sayVO(a, strings.Join(strings.Fields(title), " "), "HTML content")
	if a.voLoad.summary {
		if buf, err := voBuf(a); err == nil {
			sayVOOwn(a, voPageSummary(voRotor(a, buf)))
		}
	}
	if a.voLoad.autoSpeak {
		t, err := buildVoTree(a)
		if err != nil || t.root < 0 {
			return
		}
		all := voFlat(t, t.root, nil)
		for _, n := range all {
			sayVO(a, voSpeak(a, t, n)...)
		}
		if len(all) > 0 {
			voSetItem(cur, t, all[len(all)-1])
		}
	}
}

// voPageSummary is VoiceOver's summary of a page with the rotor's lists:
// its headings and links counted ("3 headings, 1 link").
func voPageSummary(lists []voList) string {
	return voListCount(lists, "Headings", "heading", "headings") + ", " + voListCount(lists, "Links", "link", "links")
}

// voPageStatistics is what VO-Shift-I says of a page with the rotor's lists:
// its headings, links, form controls, tables and landmarks counted ("3
// headings, 12 links, 2 form controls, 1 table, 4 landmarks"). Apple doesn't
// document the wording: low confidence, kept here alone.
func voPageStatistics(lists []voList) string {
	return strings.Join([]string{
		voListCount(lists, "Headings", "heading", "headings"),
		voListCount(lists, "Links", "link", "links"),
		voListCount(lists, "Form Controls", "form control", "form controls"),
		voListCount(lists, "Tables", "table", "tables"),
		voListCount(lists, "Landmarks", "landmark", "landmarks"),
	}, ", ")
}

// voListCount counts the items of the rotor's list name in lists, worded
// with one or many ("1 heading", "3 headings"; none: "0 headings").
func voListCount(lists []voList, name, one, many string) string {
	n := 0
	for _, l := range lists {
		if l.name == name {
			n = len(l.items)
		}
	}
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}
