package session

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
	"github.com/mxschmitt/playwright-go"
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
//   - An editable top document (designMode="on": Chromium's root web area
//     editable) has no browse mode document at all: no sound, no say all,
//     the document spoken as focus in focus mode (see editabledoc.go).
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
// selection mode and its modes include browse mode. One that loads while
// NVDA is asleep does it when NVDA wakes, after "Sleep mode off" (see
// leaveSleep), from the mode NVDA was in before sleeping.

// pageLoad handles a load entry (its JSON: whether an element had focus).
func pageLoad(a *announcer, js string) {
	var e struct {
		Focused bool `json:"focused"`
	}
	if json.Unmarshal([]byte(js), &e) != nil || a.nvda == nil {
		return
	}
	st := a.nvda
	st.letterNavOff = false                                       // a new document's browse mode starts with single letter navigation on
	st.native = false                                             // and native selection mode off (cursorManager's _nativeAppSelectionMode)
	st.leftInner = false
	st.innerDoc, st.innerDocsFocused, st.innerModes = 0, nil, nil // focus is in none of its role="document"s yet
	// It hasn't had NVDA's first focus yet, whatever mode NVDA is in:
	// loaded while reviewing, it has it at the first switch to browse mode
	// after (switchMode's docFirstFocus).
	delete(st.focusedDocs, a.page)
	delete(st.sleepLoads, a.page)
	if !e.Focused {
		a.last = nil // focus is on the document
	}
	leaveNoDoc(a, st) // the editable document before, if it was one, is gone
	if modeOf(st) == action.NVDAModeSleep {
		// Loaded while asleep, it gets no browse mode document
		// (treeInterceptorHandler.update returns none in sleep mode): its
		// first focus comes on waking, with the gainFocus
		// toggleCurrentAppSleepMode fires (see leaveSleep).
		if st.sleepLoads == nil {
			st.sleepLoads = map[playwright.Page]bool{}
		}
		st.sleepLoads[a.page] = true
		return
	}
	docLoaded(a, st, false)
}

// docLoaded is NVDA's first focus on the active tab's new document
// (browseMode's first event_treeInterceptor_gainFocus): pageLoad runs it as
// the document loads, leaveSleep on waking (wake set) after it loaded while
// NVDA was asleep. Waking, the focus NVDA hadn't seen is spoken too, as the
// fake gainFocus that first treeInterceptor_gainFocus runs speaks it (the
// load's own focus event went unheard), before NVDA reads the document.
func docLoaded(a *announcer, st *nvdaState, wake bool) {
	var focus func()
	if wake {
		focus = func() { wakeFocus(a) }
	}
	docFirstGainFocus(a, st, nil, focus)
}

// docFirstGainFocus is browseMode's first event_treeInterceptor_gainFocus
// on a browse mode document: the active tab's top document (root nil, see
// docLoaded), or the document of a role="document" in an application,
// root, focus having just entered it (innerDocFocus). focus, if not nil,
// speaks the focus as the fake gainFocus it starts with does; a.last is
// the focus. The top document is spoken by its title, root by its own name
// and states.
func docFirstGainFocus(a *announcer, st *nvdaState, root *preset.FocusedElement, focus func()) {
	switch modeOf(st) {
	case action.NVDAModeFocus, action.NVDAModeBrowse, action.NVDAModeNativeSelection:
	default:
		return // asleep, reviewing, input help, a key passing through
	}
	if !modeAllowed(st, action.NVDAModeBrowse) {
		if focus != nil {
			focus()
		}
		return
	}
	// An editable root web area (designMode): no browse mode document, so
	// no sound and no say all; NVDA speaks the document as focus, in focus
	// mode (see editabledoc.go).
	if root == nil {
		if _, ok := editableRootWebArea(a); ok {
			enterNoDoc(a, st)
			return
		}
	}
	set := nvdaSettingsOf(st)
	// Reloaded, the address is the same and the cursor already where it
	// was; a new address takes where the cursor was when it was last left.
	moved := root == nil && a.page != nil && a.page.URL() != st.url
	// A new document's first focus, before the focus event and the mode it
	// brings: native selection mode with the setting on.
	if root == nil {
		docFirstFocus(a, st)
	}
	if a.last != nil && set.AutoPassThroughOnFocusChange && preset.NVDAShouldPassThrough(a.last) {
		if modeOf(st) != action.NVDAModeFocus {
			switchMode(a, st, action.NVDAModeFocus, true)
		} else {
			st.auto = true
		}
		if focus != nil {
			focus() // the field, spoken in focus mode (nextHandler)
		}
		return
	}
	document := nvdalocale.T(localeOf(a), "", "document")
	if !set.EnableOnPageLoad {
		switchMode(a, st, action.NVDAModeFocus, false)
		if focus != nil {
			focus()
		}
		if a.last == nil {
			title, ok := docTitle(a)
			if !ok {
				return
			}
			// The document as focus, with its text (doctext.go).
			sayNVDA(a, title, document)
			sayDocText(a, nil)
		}
		return
	}
	if focus != nil {
		focus() // the fake focus event, before the browse mode document reads
	}
	if modeOf(st) == action.NVDAModeFocus {
		switchMode(a, st, action.NVDAModeBrowse, false)
	}
	// What NVDA says for the document: its name and states before a say all
	// (speakObjectProperties), the object otherwise (speakObject).
	var named, object []string
	if root == nil {
		title, ok := docTitle(a)
		if !ok {
			return
		}
		named, object = []string{title}, []string{title, document}
	} else {
		named = preset.NVDANameAndStates(localeOf(a), settingsOf(a), root)
		object = preset.AnnounceNVDA(localeOf(a), settingsOf(a), root, nil)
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
		sayNVDA(a, object...)
		return
	}
	if set.AutoSayAllOnPageLoad {
		sayNVDA(a, named...)
		sayAll(a, buf, false) // readText(CURSOR.CARET): not startedFromScript
		return
	}
	sayNVDA(a, object...)
	speakLine(a, buf, st.line)
}

// docTitle is the active tab's document title, trimmed: the name of its
// root web area.
func docTitle(a *announcer) (string, bool) {
	if a.cdp == nil {
		return "", false
	}
	var title string
	if err := evalValue(a, `document.title`, &title); err != nil {
		return "", false
	}
	return strings.TrimSpace(title), true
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
// it, preset.VoiceOverWebArea (IDS_AX_ROLE_WEB_AREA; medium confidence on the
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
	// focus to the element the page focused; the menus, Find field and label field close
	// with the old document.
	cur := voCursorOf(a)
	cur.item, cur.backend, cur.area, cur.url = "", 0, "", a.page.URL()
	voStopControl(cur)
	voStopMultiSelect(cur) // its list went with the old document
	a.vo.menu, a.vo.findOpen, a.vo.labelOpen, a.vo.scrolling = nil, false, false, false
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
	sayVO(a, strings.Join(strings.Fields(title), " "), preset.VoiceOverWebArea)
	if a.voLoad.summary {
		if buf, err := voBuf(a); err == nil {
			if s := voPageSummary(voRotor(a, buf)); s != "" {
				sayVOOwn(a, s)
			}
		}
	}
	if !a.voLoad.autoSpeak {
		// Initial position of VoiceOver cursor: First item in window
		// (vonav.go).
		voInitialFirstItem(a, cur)
		return
	}
	t, err := buildVoTree(a)
	if err != nil || t.root < 0 {
		return
	}
	all := voFlat(t, t.root, nil)
	scroll := voScrollReader(a, t)
	for _, n := range all {
		sayVO(a, voSpeak(a, t, n)...)
		scroll(n) // the cursor moves onto each item as it reads it
	}
	if len(all) > 0 {
		voSetItem(cur, t, all[len(all)-1])
	}
}

// A tab entered (tabSwitch, or a tabClose activating its neighbour), as
// VoiceOver meets it in Chrome: the web contents gaining window focus fires
// a focus event on its focused node
// (BrowserAccessibilityManager::OnWindowFocused, FireFocusEventsIfNeeded,
// always again on return since OnWindowBlurred forgot the last focus), which
// Cocoa posts as NSAccessibilityFocusedUIElementChangedNotification. With
// nothing focused in the page, that node is the root web area ("In web
// content, if nothing is focused, then the top document has the focus"),
// which VoiceOver speaks as on a page load or VO-Fn-F3: the page's title,
// then preset.VoiceOverWebArea, its cursor on the web area. An element with
// focus is spoken by the focus change itself (attachAnnouncer's now()).

// voTabEntered handles the active tab's document gaining window focus for
// VoiceOver, after NVDA's tab-return handling (whose mode decides whether
// VoiceOver is on). A document still loading, or whose load entry is still
// queued (it loaded while hidden), is left to voPageLoad, the one utterance.
// A new blank tab (tabOpen) is silent: Chrome puts focus in its address bar,
// not the web contents, so the page gets no focus event.
func voTabEntered(a *announcer) {
	if a.cdp == nil || a.page == nil {
		return
	}
	var st struct {
		Focused bool `json:"focused"`
		Load    bool `json:"load"`
		Blank   bool `json:"blank"`
	}
	const js = `(() => {
	  const el = document.activeElement;
	  const an = window.__aclioAnnouncer;
	  return {
	    focused: !!el && el !== document.body && el !== document.documentElement,
	    load: document.readyState !== 'complete' || !!(an && an.q.some((x) => x.kind === 'load')),
	    blank: location.href === 'about:blank' && document.title === '',
	  };
	})()`
	if evalValue(a, js, &st) != nil || st.Focused || st.Load || st.Blank {
		return
	}
	cur := voCursorOf(a)
	cur.item, cur.backend, cur.area, cur.url = "", 0, "", a.page.URL()
	cur.focus = 0
	if !voiceOverOn(a) {
		return
	}
	if said, err := voWebAreaSpeech(a); err == nil {
		sayVO(a, said...)
	}
	voInitialFirstItem(a, cur) // Initial position of VoiceOver cursor: First item in window (vonav.go)
}

// voPageSummary is VoiceOver's summary of a page with the rotor's lists
// (voRotor): its headings and links counted ("3 headings, 1 link"). Apple:
// "The items you include in the VoiceOver rotor determine the details
// VoiceOver speaks in the webpage summary", so a list the rotor's Web Rotor
// setting leaves out isn't counted ("1 link" without Headings; "" with
// neither).
func voPageSummary(lists []voList) string {
	return voListCounts(lists, voSummaryCounts[:2])
}

// voPageStatistics is what VO-Shift-I says of a page with the rotor's lists
// (voRotor): its headings, links, form controls, tables and landmarks
// counted ("3 headings, 12 links, 2 form controls, 1 table, 4 landmarks"),
// each only when the rotor includes its list, as the webpage summary. Apple
// doesn't document the wording: low confidence, kept here alone.
func voPageStatistics(lists []voList) string {
	return voListCounts(lists, voSummaryCounts)
}

// voSummaryCounts are the rotor's lists the webpage summary and statistics
// count, in order, with the words for one item and for many.
var voSummaryCounts = []struct{ name, one, many string }{
	{"Headings", "heading", "headings"},
	{"Links", "link", "links"},
	{"Form Controls", "form control", "form controls"},
	{"Tables", "table", "tables"},
	{"Landmarks", "landmark", "landmarks"},
}

// voListCounts counts the items of each of counts' lists in lists, worded
// with one or many ("1 heading", "3 headings"; none: "0 headings"), joined
// with commas. A list not in lists (one the rotor leaves out) isn't said.
func voListCounts(lists []voList, counts []struct{ name, one, many string }) string {
	var out []string
	for _, c := range counts {
		i := slices.IndexFunc(lists, func(l voList) bool { return l.name == c.name })
		if i < 0 {
			continue
		}
		if n := len(lists[i].items); n == 1 {
			out = append(out, "1 "+c.one)
		} else {
			out = append(out, fmt.Sprintf("%d %s", n, c.many))
		}
	}
	return strings.Join(out, ", ")
}
