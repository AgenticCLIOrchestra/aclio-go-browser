package session

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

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
// selection mode (or in input help turned on from one of them: it is had
// in that mode, input help staying on) and its modes include browse mode.
// One that loads while
// NVDA is asleep does it when NVDA wakes, after "Sleep mode off" (see
// leaveSleep), from the mode NVDA was in before sleeping. The page already
// loaded as announcing starts (Run's start page) does it when
// StartPageFirstFocus is called.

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
	// after (switchModeOnFocus's docFirstFocus).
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

// StartPageFirstFocus gives the page b's active tab shows, already loaded as
// announcing started, NVDA's first focus there, as a page that loads while
// announcing gets it (see pageload.go): browseMode's first
// event_treeInterceptor_gainFocus doesn't depend on the document having just
// loaded, so a document NVDA meets already open is put in browse mode and
// read the same way (with the modes, settings and busy or editable top
// document rules of a load). Call it once the modes and settings are set; Run
// and the MCP server call it last as they start the screen readers. The
// element focused when announcing started was spoken then (StartAnnouncing),
// so the fake gainFocus says nothing again: a field keeps NVDA in focus mode,
// silently. It does nothing when b isn't announcing, when that document had
// its first focus already (a switch to browse mode, an earlier call), while
// it is still loading (its load does it) or on a blank tab (Chrome's focus is
// in its address bar, not the page). VoiceOver, a separate program, is left
// as it is: only NVDA hears it.
func StartPageFirstFocus(b *Browser) {
	if b == nil || b.announcer == nil {
		return
	}
	a := b.announcer
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.nvda == nil {
		a.nvda = nvdaOf(b)
	}
	processLocked(a) // the focus queued as announcing started, spoken first
	st := a.nvda
	if a.cdp == nil || a.page == nil || st.focusedDocs[a.page] || st.sleepLoads[a.page] || nvdaExited(st) {
		return
	}
	if !firstFocusReady(a) {
		return
	}
	docLoaded(a, st, false) // nothing in sleep or review mode; in input help, in the mode under it
}

// firstFocusReady reports whether the active tab's document can have NVDA's
// first focus now: loaded (a load still to come gives it), and no blank tab
// (Chrome's focus is in its address bar, not the page).
func firstFocusReady(a *announcer) bool {
	var doc struct {
		Load  bool `json:"load"`
		Blank bool `json:"blank"`
	}
	const js = `(() => {
	  const an = window.__aclioAnnouncer;
	  return {
	    load: document.readyState !== 'complete' || !!(an && an.q.some((x) => x.kind === 'load')),
	    blank: location.href === 'about:blank' && document.title === '',
	  };
	})()`
	return evalValue(a, js, &doc) == nil && !doc.Load && !doc.Blank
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
		focus = func() { focusAnew(a) }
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
	// Input help catches keys alone: the document's first focus is had in
	// the mode under it (sound, title and say all, or focus mode on a
	// focused field), and input help stays on over the mode that leaves.
	if inInputHelpMode(st, func() { docFirstGainFocus(a, st, root, focus) }) {
		return
	}
	switch modeOf(st) {
	case action.NVDAModeFocus, action.NVDAModeBrowse, action.NVDAModeNativeSelection:
	default:
		return // asleep, reviewing, a key passing through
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
	// A busy root web area with "Load Chromium virtual buffer when document
	// busy." Disabled: no browse mode document yet (see busyDocLoaded).
	if root == nil && !preset.NVDALoadChromiumVBufOnBusy(set) {
		if title, ok := busyRootWebArea(a); ok {
			busyDocLoaded(a, st, title, focus)
			return
		}
	}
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
	st.braille.docFormat = preset.NVDABrailleFormatCache{}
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

// A busy document. NVDA's chromium.Document.treeInterceptorClass gives no
// ChromeVBuf to a document whose states include BUSY when
// virtualBuffers.loadChromiumVBufOnBusyState is Disabled (Default and
// Enabled load it anyway). Chromium exposes STATE_SYSTEM_BUSY on a platform
// document only while it has no children (ax_platform_node_win.cc's
// MSAAState, crbug 1292018: "if we have content, don't expose the busy
// state"), and Blink makes the root web area busy only while the document
// loads: aria-busy on <html> or <body> leaves the root web area as it is
// (checked in Chrome through CDP), and a root with content is never busy to
// NVDA. So only a top document still loading and still empty as its first
// focus comes is busy: NVDA creates no browse mode document for it and is in
// focus mode, silently (nothing reports pass-through outside a tree
// interceptor), speaking the document as a focus, "<title> document busy".
// The next focus once it isn't busy (api.setFocusObject's
// treeInterceptorHandler.update), or NVDA+Space, gives it its browse mode
// document; until then its first focus isn't had (docFirstFocus).

// busyRootWebArea reports whether the active tab's root web area is busy to
// NVDA: Chromium's busy state on it (CDP's "busy" property) with no child
// on Windows (no node of the page's tree but it that isn't ignored), with
// its name, the page's title.
func busyRootWebArea(a *announcer) (string, bool) {
	root, ok := rootWebAreaNode(a)
	if !ok || !axBusy(root) {
		return "", false
	}
	var tree struct {
		Nodes []cdpAXNode `json:"nodes"`
	}
	if cdpSend(a.cdp, "Accessibility.getFullAXTree", map[string]any{}, &tree) != nil {
		return "", false
	}
	for _, n := range tree.Nodes {
		if n.NodeID != root.NodeID && !n.Ignored {
			return "", false // a child: Chromium withholds the busy state
		}
	}
	title := ""
	if root.Name != nil {
		title = strings.TrimSpace(root.Name.Value)
	}
	return title, true
}

// axBusy reports whether CDP gives n Chromium's busy state (its "busy"
// property, the number 1 or true).
func axBusy(n cdpAXNode) bool {
	for _, p := range n.Properties {
		if p.Name == "busy" {
			switch v := p.Value.Value.(type) {
			case bool:
				return v
			case float64:
				return v != 0
			}
		}
	}
	return false
}

// busyDocLoaded is the first focus on a busy top document titled title with
// no browse mode document (see above): focus mode, silently; the focus, if
// focus isn't nil, spoken as the focus event speaks it, else, with focus on
// the document, "<title> document busy".
func busyDocLoaded(a *announcer, st *nvdaState, title string, focus func()) {
	st.mode, st.auto, st.native = action.NVDAModeFocus, false, false
	st.stack, st.sel, st.format = nil, nil, formatCache{}
	if focus != nil {
		focus()
	}
	if a.last != nil {
		return // the page focused an element: its focus was spoken
	}
	loc := localeOf(a)
	sayNVDA(a, title, nvdalocale.T(loc, "", "document"), nvdalocale.T(loc, "", "busy"))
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
// focused, its name (the page's title) and VoiceOver's word for it,
// preset.VoiceOverWebAreaIn ("web content", not Chromium's "HTML content";
// medium-high confidence). Then, as VoiceOver Utility › Web › General, "When
// loading a new webpage", has it (voLoadSettings):
//   - with "Speak webpage summary" on, a summary of the page's items, built
//     from the rotor's lists: "The <title> page has <N> headers <M> links
//     …" (voPageSummary; medium confidence on the wording);
//   - with "Automatically speak the webpage" on, the page read from the top
//     as VO-A reads it, the cursor ending on the last item read.
//
// While the page loads, before all that, VoiceOver Utility › Web › General,
// "While a webpage loads" (voLoadSettings' loading), has VoiceOver speak
// the load's progress, its default ("By default, VoiceOver speaks the
// percentage of the webpage that is loaded"), play a tone, or do nothing.
// Chromium hands it the progress on the root web area as AXLoadingProgress
// (0 to 1, the tree data's loading_progress) and AXLoaded
// (ax_platform_node_cocoa.mm). VoiceOver says "<N>% loaded" (users report
// "90% loaded"), "<N> percent loaded" in its feed (voWords; medium-low
// confidence); Play Tone plays "(sound: page loading tone)" (low confidence
// on the name). How often VoiceOver samples the progress isn't published:
// taken as once a second from the navigation's start (low confidence), so a
// load of a second or less says nothing. Each utterance is cut off by the
// next and by the load's own speech. Actions end only once the page has
// loaded, so the progress is rebuilt afterwards from the page's timing
// (loadTiming in announcerJS, voLoadProgressAt): an approximation of
// Blink's ProgressTracker, which loading_progress follows: 10% at the
// start, 10% more once the response commits, 10% once parsing is done
// (taken at DOMContentLoaded), 10% at the first contentful paint, and up to
// 50% for the tracked requests done of those started (Blink counts their
// bytes and tracks only high-priority requests that start before the page
// has parsed and painted, taken from Resource Timing as navigation, script,
// link, fetch and XHR requests (a fetch or XHR still pending at the load
// event is known from the start noted by wrappers in announcerJS, and
// counts as unfinished), CSS-initiated style sheets and fonts (by URL
// extension; CSS-loaded images are low priority) and render-blocking
// ones; requests are counted here), 90% at most until the page has parsed
// and painted with them done, then 100%. Only a load that started in the
// active tab (not one that went on in the background) and that VoiceOver
// was on for (NVDA in focus mode, before NVDA's page load handling) does
// this, and only when the page didn't put focus on an element (whose
// focus speech came before the load entry: its progress isn't simulated).
// A back or forward from the back/forward cache doesn't load, so it says
// none.
//
// Only a top document that loads while the screen readers are announcing
// does this, in the active tab, when the page didn't put focus on an element
// (VoiceOver's cursor then follows focus there, the focus change saying the
// element). VoiceOver speaks it whatever NVDA's mode, after NVDA's own page
// load handling (whose browse mode doesn't touch VoiceOver); its cursor
// starts over at the web area either way. NVDA hears none of it.

// voLoadSettings are VoiceOver's "When loading a new webpage" options
// (preset.Preset's VoiceOverSpeakSummary and VoiceOverAutoSpeak), both off
// by default, and its "While a webpage loads" (VoiceOverPageLoading),
// Speak Progress by default (the zero value).
type voLoadSettings struct {
	summary, autoSpeak bool
	loading            preset.VoiceOverPageLoading
}

// SetVoiceOverPageLoading sets VoiceOver's "While a webpage loads" for b
// (preset.Preset's VoiceOverPageLoading; see pageload.go): "" or
// preset.VoiceOverPageLoadingSpeakProgress speaks the load's progress,
// preset.VoiceOverPageLoadingPlayTone plays a tone,
// preset.VoiceOverPageLoadingDoNothing does neither.
func SetVoiceOverPageLoading(b *Browser, s preset.VoiceOverPageLoading) {
	if a := b.announcer; a != nil {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.voLoad.loading = s
	}
	b.voiceOverLoad.loading = s
}

// VoiceOverPageLoading reports b's VoiceOver "While a webpage loads"
// setting, "" for the default (Speak Progress).
func VoiceOverPageLoading(b *Browser) preset.VoiceOverPageLoading {
	if b == nil {
		return ""
	}
	return b.voiceOverLoad.loading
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

// voLoadTiming is a load's timing as the page side gives it (loadTiming in
// announcerJS): ms since the navigation started, at origin (epoch ms).
type voLoadTiming struct {
	Origin float64      `json:"origin"`
	Commit float64      `json:"commit"` // the response started
	DCL    float64      `json:"dcl"`    // DOMContentLoaded
	FCP    float64      `json:"fcp"`    // the first contentful paint, 0 for none
	End    float64      `json:"end"`    // the load event
	Reqs   [][3]float64 `json:"reqs"`   // each request's start, end and 1 if high priority, the document's first
}

// voProgressInterval is how often VoiceOver is taken to sample a loading
// page's progress (unpublished: low confidence).
const voProgressInterval = 1000.0

// voLoadProgressAt is the load's progress at t ms, in percent, as Blink's
// ProgressTracker would have it, approximated (see pageload.go): 10 at the
// start, 10 more once committed, 10 once parsed (DOMContentLoaded), 10 at
// the first contentful paint, and up to 50 for the tracked requests done
// among those started, never past 90 until the page has parsed and painted
// and the tracked requests are done: then 100. Tracked requests are the
// high-priority ones (a request's third value) that started before the page
// had both parsed and painted.
func voLoadProgressAt(tm voLoadTiming, t float64) int {
	parsed := tm.DCL > 0 && tm.DCL <= t
	painted := tm.FCP > 0 && tm.FCP <= t
	gate := 0.0 // when the page had both parsed and painted; 0 if it didn't
	if tm.DCL > 0 && tm.FCP > 0 {
		gate = max(tm.DCL, tm.FCP)
	}
	p := 0.1
	if tm.Commit > 0 && tm.Commit <= t {
		p += 0.1
	}
	if parsed {
		p += 0.1
	}
	if painted {
		p += 0.1
	}
	started, done := 0, 0
	for _, r := range tm.Reqs {
		if r[2] == 0 || r[0] > t || (gate > 0 && r[0] >= gate) {
			continue
		}
		started++
		if r[1] > 0 && r[1] <= t {
			done++
		}
	}
	if started > 0 {
		p += 0.5 * float64(done) / float64(started)
	}
	if parsed && painted && done == started {
		return 100
	}
	return min(int(p*100+1e-9), 90)
}

// voLoadProgressSamples are the percentages VoiceOver hears as the page
// loads, one a voProgressInterval from the navigation's start until the
// load event: none for a load of a second or less.
func voLoadProgressSamples(tm voLoadTiming) []int {
	var out []int
	for t := voProgressInterval; t < tm.End; t += voProgressInterval {
		out = append(out, voLoadProgressAt(tm, t))
	}
	return out
}

// voLoadProgress handles a load entry for VoiceOver's "While a webpage
// loads" (see pageload.go), before NVDA's page load handling: its progress
// as it loaded, each utterance cutting off the one before. It returns where
// the last utterance starts and ends in the feed, for the load's end to cut
// it off, or -1, -1 when nothing was spoken.
func voLoadProgress(a *announcer, js string) (from, to int) {
	var e struct {
		Focused bool          `json:"focused"`
		Timing  *voLoadTiming `json:"timing"`
	}
	if json.Unmarshal([]byte(js), &e) != nil || e.Focused || e.Timing == nil || a.page == nil {
		return -1, -1
	}
	if a.voLoad.loading == preset.VoiceOverPageLoadingDoNothing {
		return -1, -1
	}
	if time.UnixMilli(int64(e.Timing.Origin)).Before(a.pageSince) {
		return -1, -1 // it started loading in the background
	}
	last := -1
	for _, pct := range voLoadProgressSamples(*e.Timing) {
		if last >= 0 {
			cutOffVO(a, last, len(a.said))
		}
		last = len(a.said)
		if a.voLoad.loading == preset.VoiceOverPageLoadingPlayTone {
			sayVO(a, voWords["pageLoadingTone"])
		} else {
			sayVOOwn(a, strconv.Itoa(pct)+" "+voWords["percentLoaded"])
		}
	}
	return last, len(a.said)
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
	// A new document: its site's activity is used, one chosen by hand
	// (VO-X) ending with the old one (voactivity.go). A switch to the
	// site's activity says its name, here before the title and "HTML
	// content" (Apple gives no order: low confidence).
	voPageActivity(a)
	// A new document: the cursor starts over, at the web area, or follows
	// focus to the element the page focused; the menus, Find field and label field close
	// with the old document.
	cur := voCursorOf(a)
	cur.item, cur.backend, cur.area, cur.url = "", 0, "", a.page.URL()
	cur.window = nil // in the new document, out of Chrome's window (vowindow.go)
	voLeaveAlert(a)  // and off a notification alert, which stays shown (voalert.go)
	voStopControl(cur)
	voClearGran(cur)       // the granularity Command-drag set went with its item
	voClearCharPos(cur)    // and NumPad Commander's character position (vonumpad.go)
	voStopMultiSelect(cur) // its list went with the old document
	cur.mark = 0           // and the item marked for drag and drop (vodragdrop.go)
	a.vo.dropHotSpot = false
	a.vo.menu, a.vo.findOpen, a.vo.labelOpen, a.vo.scrolling = nil, false, false, false
	// A sweet spot set on the page (VO-Command-Shift-}-}) is found again
	// in the new document before anything counts its web spots (the
	// summary), a page that focuses an element keeping it too. The tree
	// is built once, here, for what follows.
	var t *voTree
	sweet := -1
	if _, id := voUserSpots(a); id != 0 {
		if bt, err := buildVoTree(a); err == nil && bt.root >= 0 {
			t = bt
			sweet = voSweetSpot(a, t)
		}
	}
	if e.Focused {
		return
	}
	cur.focus, cur.context = 0, nil // on the web area: no landmark (one focus moved to is kept)
	var title string
	if err := evalValue(a, `document.title`, &title); err != nil {
		return
	}
	sayVO(a, strings.Join(strings.Fields(title), " "), preset.VoiceOverWebAreaIn(voLocaleOf(a)))
	if a.voLoad.summary {
		if buf, err := voBuf(a); err == nil {
			// The title as spoken, else the address as VO-Fn-F2 says it.
			var name string
			if evalValue(a, windowTitleJS, &name) == nil {
				if s := voPageSummary(name, voRotor(a, buf)); s != "" {
					sayVOOwn(a, s)
				}
			}
		}
	}
	// The sweet spot: the cursor starts there, whatever Initial position
	// is, and automatic speaking reads from there (vosweet.go; medium
	// confidence).
	if voPageLoadSweet(a, cur, t, sweet) {
		return
	}
	if !a.voLoad.autoSpeak {
		// Initial position of VoiceOver cursor: First item in window
		// (vonav.go).
		if t == nil {
			voInitialFirstItem(a, cur)
		} else if voNavOf(a).initial == preset.VoiceOverInitialFirstItem {
			voInitialFirstItemIn(a, cur, t)
		}
		return
	}
	if t == nil {
		var err error
		if t, err = buildVoTree(a); err != nil || t.root < 0 {
			return
		}
	}
	all := voFlat(t, t.root, nil)
	scroll := voScrollReader(a, t)
	start := len(a.said)
	for _, n := range all {
		voSayItem(a, t, n, voSpeak(a, t, n))
		scroll(n) // the cursor moves onto each item as it reads it
	}
	voNoteReading(a, t, all, start) // fast forward and rewind go on from it (vosection.go)
	if len(all) > 0 {
		voSetItem(cur, t, all[len(all)-1])
		voReadingMoved(a, cur, t) // cut off in the batch, it goes back (vosection.go)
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
// then preset.VoiceOverWebAreaIn, its cursor on the web area. An element with
// focus is spoken by the focus change itself (attachAnnouncer's now()).

// voTabEntered handles the active tab's document gaining window focus for
// VoiceOver, after NVDA's tab-return handling, whatever NVDA's mode. A
// document still loading, or whose load entry is still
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
	cur.item, cur.backend, cur.area, cur.url, cur.context = "", 0, "", a.page.URL(), nil
	cur.focus = 0
	if said, err := voWebAreaSpeech(a, preset.VoiceOverWebAreaIn(voLocaleOf(a))); err == nil {
		sayVO(a, said...)
	}
	voInitialFirstItem(a, cur) // Initial position of VoiceOver cursor: First item in window (vonav.go)
}

// focusLostVO is what VoiceOver does when the top document's focus is lost
// (its focused element removed, hidden or blurred), whatever NVDA's mode:
// Chromium makes the root web area the focus
// (BrowserAccessibilityManager::GetFocusFromThisOrDescendantFrame), and
// BrowserAccessibilityManagerMac::FireFocusEvent posts
// NSAccessibilityFocusedUIElementChangedNotification for it, which
// VoiceOver speaks as any new focus: the page's title, then
// preset.VoiceOverWebAreaIn ("Case 47 — Screen reader comparison lab web
// content", recorded with real VoiceOver and Chrome on macOS 26.7.3 and
// 27.2.1; in a locale Chrome's word, as everywhere else); an
// untitled page's is the word alone (not measured). The cursor, when it
// was on the element that lost focus (lostID, its backendDOMNodeId:
// cur.backend, or cur.focus when focus moved there and no VO key has read
// it yet) and not while cursor tracking is off
// (VO-Shift-Fn-F3), follows focus to the web area, off the item, its next
// VO-Right going to the page's first item (not measured: low confidence); a
// cursor on any other item stays there. The landmark it was in stays its
// context, as the next focus into that landmark doesn't say it again
// (recorded, TestE2EVoiceOverLandmarkOnFocus). The caller has ruled out a
// loss in a frame, one a new focus follows at once (spoken as that focus
// alone) and one by Tab or Shift+Tab running off the page's end, which
// VoiceOver hears as the address bar gaining focus (tabOffVO).
func focusLostVO(a *announcer, lostID int) {
	if a.cdp == nil || a.page == nil {
		return
	}
	said, err := voWebAreaSpeech(a, preset.VoiceOverWebAreaIn(voLocaleOf(a)))
	if err != nil {
		return
	}
	sayVO(a, said...)
	cur := voCursorOf(a)
	if cur.untracked || lostID == 0 || (cur.backend != lostID && cur.focus != lostID) {
		return
	}
	cur.item, cur.backend, cur.area, cur.endOf, cur.focus = "", 0, "", "", 0
	cur.sortButton, cur.sortHeader, cur.sortFrom, cur.sortTable, cur.cell, cur.moved = 0, 0, 0, "", nil, false
	if cur.control != "" {
		voStopControl(cur) // moving the cursor off the control stops interacting
	}
	cur.window = nil // back into the page from Chrome's window (vowindow.go)
	voLeaveAlert(a)  // and from a notification alert (voalert.go)
}

// tabOffVO is VoiceOver on Tab (Shift+Tab) pressed on the page's last
// (first) element in tab order. Chromium hands focus to the browser's UI:
// ChromeWebContentsViewDelegateViews::TakeFocus returns
// ChromeWebContentsViewFocusHelper::TakeFocus, which calls the window's
// FocusManager::AdvanceFocus(reverse), moving focus to the next focusable
// view of Chrome's window. The tab strip and the toolbar buttons take focus
// only with keyboard accessibility on, and macOS's full keyboard access is
// off by default, so either way the view reached is the address bar, which
// always takes focus, all of it selected (OmniboxViewViews::SetFocus, as
// focusOmnibox has it). VoiceOver says it as Command+L's focus
// (sayChromeFieldVO): "Address and search bar", the address, "edit text",
// then the address and "selected". Read from Chromium's source, not
// recorded: medium confidence. The web area's speech (focusLostVO) isn't
// said; NVDA's side is tabOffNVDA. Only the speech is simulated: focus
// stays in the page (st.omnibox unset), so key routing stays as it was.
// Typing, Enter, Command+L and Escape after it still act on the page, and
// VoiceOver's cursor stays where it was (not moved into Chrome's window,
// vowindow.go); only the next Tab reaches the page's first element, as
// Chrome's Tab from the address bar does.
func tabOffVO(a *announcer) {
	if a.cdp == nil || a.page == nil {
		return
	}
	jd := &jsDialog{kind: omniboxKind, text: []rune(omniboxText(a.page.URL())), focus: jsField}
	jsSelectAll(jd, true)
	sayChromeFieldVO(a, jd) // a throwaway field: Chrome's address bar isn't focused in the simulation
}

// tabOffNVDA is NVDA on the same Tab (Shift+Tab) off the page's end
// (tabOffVO): on Windows too the view FocusManager::AdvanceFocus reaches is
// the address bar, the toolbar buttons taking focus only by Alt+Shift+T or
// F6, all of it selected. Its gainFocus leaves the browse mode document, so
// NVDA says the address bar as a focus change, in browse mode and in focus
// mode alike, as focusOmnibox has it (sayJSDialogControl): "Address and
// search bar", "edit", "selected <address>"; not the document
// (focusLostNVDA). Asleep it says nothing; awake, the focus event forgets
// the control Alt+ArrowDown expanded. Only the speech is simulated: focus
// stays in the page (st.omnibox unset), NVDA's mode unchanged, so the next
// Tab reaches the page's first element, as Chrome's Tab from the address
// bar does; NVDA hears it as focus coming back from outside the document
// (tabbedOff): in browse mode the document and the cursor's line first, in
// focus mode the root document, before the control.
func tabOffNVDA(a *announcer) {
	if a.nvda == nil || a.cdp == nil || a.page == nil {
		return
	}
	if modeOf(a.nvda) != action.NVDAModeSleep {
		a.nvda.expandedControl = 0
		// NVDA's focus is outside the document now: the next focus in the
		// page is heard as coming back (announceFocusWith).
		a.nvda.tabbedOff, a.nvda.tabbedFrom = true, 0
		if a.last != nil {
			a.nvda.tabbedFrom = nvdaNodeID(a.last)
		}
	}
	from := len(a.said)
	jd := &jsDialog{kind: omniboxKind, text: []rune(omniboxText(a.page.URL())), focus: jsField}
	jsSelectAll(jd, true)
	sayJSDialogControl(a, jd) // a throwaway field: Chrome's address bar isn't focused in the simulation
	if !a.batching || len(a.said) == from {
		return
	}
	cutExpiredFocusNVDA(a, nil) // every element focus left
	a.focusSpans = append(a.focusSpans, focusSpan{from: from, to: len(a.said), node: -1})
}

// voPageSummary is VoiceOver's webpage summary of the page titled title
// with the rotor's lists (voRotor), which VO-Shift-I ("Read webpage
// statistics", vo27972) says too: "The <title> page has" and each list's
// items counted, in the rotor's order, separated by spaces. Apple's example
// (Web › General, "Speak webpage summary", cpvouwebpageloading; the 10.9
// guide's "summary (statistics) of the items on a webpage", _1199): "The
// Apple - Accessibility page has 14 headers 52 links 8 window spots 1 form
// control". Apple: "the summary is based on the items selected in the Web
// Rotor tab" and "The items you include in the VoiceOver rotor determine the
// details VoiceOver speaks in the webpage summary", so every list the rotor
// includes is counted, and one it leaves out isn't. A list with no items is
// left out (Apple's example has no tables, which the default rotor includes:
// medium confidence). With lists none has items the sentence counts nothing
// ("The Shop page has"); with no lists it is "".
func voPageSummary(title string, lists []voList) string {
	if len(lists) == 0 {
		return ""
	}
	out := []string{"The " + title + " page has"}
	for _, l := range lists {
		n := len(l.items)
		if n == 0 {
			continue
		}
		one, many := voSummaryWord(l.name)
		if n == 1 {
			out = append(out, "1 "+one)
		} else {
			out = append(out, fmt.Sprintf("%d %s", n, many))
		}
	}
	return strings.Join(out, " ")
}

// voSummaryWords are the words the webpage summary counts each rotor list's
// items with, for one item and for many: its rotor name in lower case, but
// "header(s)" for Headings, Apple's word. Medium confidence: Apple prints
// one example ("14 headers 52 links 8 window spots 1 form control"), worded
// the same in two guides; the other lists' words follow it.
var voSummaryWords = map[preset.VoiceOverRotorList][2]string{
	preset.VoiceOverRotorHeadings:        {"header", "headers"},
	preset.VoiceOverRotorLinks:           {"link", "links"},
	preset.VoiceOverRotorFormControls:    {"form control", "form controls"},
	preset.VoiceOverRotorTables:          {"table", "tables"},
	preset.VoiceOverRotorLandmarks:       {"landmark", "landmarks"},
	preset.VoiceOverRotorWindowSpots:     {"window spot", "window spots"},
	preset.VoiceOverRotorWebSpots:        {"web spot", "web spots"},
	preset.VoiceOverRotorArticles:        {"article", "articles"},
	preset.VoiceOverRotorVisitedLinks:    {"visited link", "visited links"},
	preset.VoiceOverRotorImages:          {"image", "images"},
	preset.VoiceOverRotorFrames:          {"frame", "frames"},
	preset.VoiceOverRotorButtons:         {"button", "buttons"},
	preset.VoiceOverRotorTextFields:      {"text field", "text fields"},
	preset.VoiceOverRotorCheckboxes:      {"checkbox", "checkboxes"},
	preset.VoiceOverRotorRadioGroups:     {"radio group", "radio groups"},
	preset.VoiceOverRotorLists:           {"list", "lists"},
	preset.VoiceOverRotorStaticText:      {"static text", "static text"},
	preset.VoiceOverRotorLiveRegions:     {"live region", "live regions"},
	preset.VoiceOverRotorNonVisitedLinks: {"non-visited link", "non-visited links"},
	preset.VoiceOverRotorAutoWebSpots:    {"auto web spot", "auto web spots"},
	preset.VoiceOverRotorLines:           {"line", "lines"},
}

// voSummaryWord is voSummaryWords' words for the rotor list name, its name
// in lower case for a list without any.
func voSummaryWord(name string) (one, many string) {
	if w, ok := voSummaryWords[preset.VoiceOverRotorList(name)]; ok {
		return w[0], w[1]
	}
	return strings.ToLower(name), strings.ToLower(name)
}
