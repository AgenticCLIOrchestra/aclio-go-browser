package session

import (
	"fmt"
	"slices"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// VoiceOver's cursor at the level of Chrome's window, above the page's web
// area. Apple: "To exit an area or group, press VO-Shift-Up Arrow", "press
// VO-Shift-Escape to jump to the top level of the app you're in"
// (support.apple.com/guide/voiceover/vo2681/mac), "Stop interacting with an
// item: VO-Shift-Up Arrow" (cpvokys07). VoiceOver with Chrome doesn't name
// the way out in a hint (preset/hints.go).
//
// VO+Shift+ArrowUp at the page's top level (interacting with no group), and
// VO+Shift+Escape from anywhere in the page (unwinding every level at once,
// a control or table VoiceOver interacts with too), play
// voSoundStopInteracting and say "out of web content" as VO+Shift+ArrowUp
// says "out of <role>" for a group, then the web area as the cursor's item
// (voWebAreaSpeech: "<title>", "web content"). The cursor is then on the web
// area among the window's children (voWindowParts: the tab strip, the
// toolbar and the web area, an order of low confidence). There VO+ArrowRight
// / VO+ArrowLeft (VO+Shift+ArrowRight / ArrowLeft too, arrow-key Quick Nav's
// Right / Left, the flickRight / flickLeft gestures) move among them, the
// boundary sound at either end (cursor wrapping as elsewhere).
// VO+Shift+ArrowDown on the tab strip or the toolbar interacts with it:
// Chromium (ui/accessibility/platform/ax_platform_node_cocoa.mm) gives a
// views tab list NSAccessibilityTabGroupRole ("tab group"), a tab
// NSAccessibilityRadioButtonRole with NSAccessibilityTabButtonSubrole
// ("tab") and the toolbar NSAccessibilityToolbarRole ("toolbar"). A tab is
// said as a tab of the page is, "<title>", "selected" for the active one,
// "tab", "N of M"; the toolbar's items are its controls (toolbarCtls, as
// NVDA's toolbar has them: Back, Forward, Reload, the address bar, Downloads
// once there are downloads, the app menu button), each said with its name
// and role in VoiceOver's wording (preset.AnnounceWith): "Back", "dimmed",
// "button" while there is no page to go back to, "Address and search bar",
// the address, "edit text", "Chrome", "menu pop-up", "button".
// VO+Shift+ArrowUp stops interacting ("out of toolbar", then the toolbar),
// VO+Shift+Escape too. VO+Shift+ArrowDown on the web area goes back into
// the page (voSoundInteract), its cursor where it was.
//
// VO+Space presses: a toolbar button runs as Enter on it does for NVDA
// (pressToolbarButton: Back, Forward and Reload run their commands, the page
// loading as it is heard; Downloads isn't simulated, nor is the app menu
// button, Chrome's menu on a Mac being an NSMenu the simulation doesn't
// have), a tab is activated (switchTab: heard as a tab switch), and the
// address bar is focused, all of it selected (sayChromeFieldVO). Keyboard
// focus follows the cursor: landing on an enabled toolbar button focuses it
// (Chrome's toolbar has focus, as F10 or Shift+Alt+T gives it on Windows,
// NVDA hearing nothing: these are VoiceOver's keys); focus going back to the
// page (Escape there, VO+Shift+ArrowDown into the web area, a click, a
// load) takes the cursor back into the page too.
//
// The hints (voWindowHint, preset.VoiceOverWindowHint) say "You are currently
// on a <role>, inside of <window>." (the window by its title; "inside of a
// toolbar" for its items), with no web area to exit. Other VO commands
// (the rotor, find, VO+A, …) answer as in Chrome's address bar
// (voChromeFieldKey): not simulated in Chrome's own interface. The words are
// in chromeUIWords and preset (low confidence beyond Chromium's roles and
// names). NVDA hears none of it, and its toolbar keys are as they were.

// voWinPart is one of the children of Chrome's window VoiceOver's cursor
// moves among.
type voWinPart int

const (
	voWinTabs voWinPart = iota
	voWinToolbar
	voWinWebArea
)

// voWindowParts are the window's children in the order VoiceOver's cursor
// goes through them (low confidence: kept in this one table).
var voWindowParts = []voWinPart{voWinTabs, voWinToolbar, voWinWebArea}

// voWindow is VoiceOver's cursor at the window level, in one tab
// (voCursor.window): the child it is on or interacting with (in), the tab
// (0-based, among the window's tabs) or toolbar control under it while it
// interacts, and whether Back and Forward are enabled (the tab's history
// as the cursor left the page).
type voWindow struct {
	part          voWinPart
	in            bool
	tab           int
	ctl           toolbarCtl
	back, forward bool
}

// voAtWindow reports whether VoiceOver's cursor in a's tab is at the
// window level, outside the web area.
func voAtWindow(a *announcer) bool {
	return a.page != nil && a.vo != nil && voCursorOf(a).window != nil
}

// voLeaveWindow takes VoiceOver's cursor in a's tab back into the page,
// where it was, as focus goes back there (cursor tracking on).
func voLeaveWindow(a *announcer) {
	if a.page == nil || a.vo == nil {
		return
	}
	if cur := voCursorOf(a); !cur.untracked {
		cur.window = nil
	}
}

// voPartWord is VoiceOver's word for part p of the window, its role, in
// a's language (English with no a, as in a hint).
func voPartWord(a *announcer, p voWinPart) string {
	switch p {
	case voWinTabs:
		return chromeUIWords.voTabGroup
	case voWinToolbar:
		return chromeUIWords.voToolbar
	}
	return preset.VoiceOverWebAreaIn(voLocaleOf(a))
}

// voExitWebArea takes VoiceOver's cursor out of the page to the window level
// (VO+Shift+ArrowUp at the page's top level; with all, VO+Shift+Escape,
// which stops interacting with a control or table too), on the web area, and
// says so. The cursor's item in the page is kept for VO+Shift+ArrowDown.
func voExitWebArea(a *announcer, cur *voCursor, all bool) (*string, error) {
	if all {
		voStopControl(cur)
		cur.table = ""
	}
	w := &voWindow{part: voWinWebArea}
	w.back, w.forward = voHistoryEnds(a)
	cur.window = w
	sayVO(a, voSoundStopInteracting)
	sayVOOwn(a, "out of "+preset.VoiceOverWebAreaIn(voLocaleOf(a)))
	if err := voWindowSay(a, w); err != nil {
		return nil, err
	}
	key := "VO+Shift+ArrowUp"
	if all {
		key = "VO+Shift+Escape"
	}
	s := fmt.Sprintf("VoiceOver stopped interacting with the web area (%s): its cursor is on the web area in Chrome's window. %s %s", key, voWindowHelp, voHandled)
	return &s, nil
}

// voWindowHelp is what a result says of the keys at the window level.
const voWindowHelp = "At this level VO+ArrowRight / VO+ArrowLeft move among the tab strip, the toolbar and the web area; VO+Shift+ArrowDown interacts with the tab strip or the toolbar, or goes back into the page on the web area; VO+Shift+ArrowUp stops interacting; VO+Space presses a tab or a toolbar button."

// voHistoryEnds reports whether the tab's history has a page to go back and
// forward to (CDP's Page.getNavigationHistory), as Back and Forward are
// enabled; both false when it can't be read.
func voHistoryEnds(a *announcer) (back, forward bool) {
	if a.cdp == nil {
		return false, false
	}
	var h struct {
		CurrentIndex int   `json:"currentIndex"`
		Entries      []any `json:"entries"`
	}
	if err := cdpSend(a.cdp, "Page.getNavigationHistory", nil, &h); err != nil {
		return false, false
	}
	return h.CurrentIndex > 0, h.CurrentIndex < len(h.Entries)-1
}

// voTabs are the window's tabs, in order, as VoiceOver's cursor reads them:
// each one's title (its address without one) and whether it is the active
// tab.
type voTab struct {
	title  string
	active bool
}

func voTabs(a *announcer) []voTab {
	pages := a.page.Context().Pages()
	tabs := make([]voTab, len(pages))
	for i, p := range pages {
		title, _ := p.Title()
		title = strings.Join(strings.Fields(title), " ")
		if title == "" {
			title = p.URL()
		}
		tabs[i] = voTab{title: title, active: p == a.page}
	}
	return tabs
}

// voWindowToolbar is the toolbar as the window's cursor reads it: Back and
// Forward enabled as w has them.
func voWindowToolbar(w *voWindow) *chromeToolbar {
	return &chromeToolbar{back: w.back, forward: w.forward, focus: w.ctl}
}

// voWindowElement is the item under VoiceOver's cursor at the window level as
// Chromium gives it to VoiceOver, nil for the web area (voWebAreaSpeech).
func voWindowElement(a *announcer, w *voWindow) *preset.FocusedElement {
	if !w.in {
		switch w.part {
		case voWinTabs:
			return &preset.FocusedElement{Role: strPtr("tablist"), Name: strPtr(""), VoiceOverGroup: true}
		case voWinToolbar:
			return &preset.FocusedElement{Role: strPtr("toolbar"), Name: strPtr(chromeUIWords.toolbarName), VoiceOverGroup: true}
		}
		return nil
	}
	if w.part == voWinTabs {
		tabs := voTabs(a)
		w.tab = min(max(w.tab, 0), len(tabs)-1)
		t := tabs[w.tab]
		fe := &preset.FocusedElement{Role: strPtr("tab"), Name: strPtr(t.title), PosInSet: intPtr(w.tab + 1), SetSize: intPtr(len(tabs))}
		if t.active {
			fe.Selected = &t.active
		}
		return fe
	}
	if w.ctl == tbLocation {
		if st := a.nvda; st != nil && st.omnibox != nil {
			return jsDialogElement(st.omnibox.field)
		}
		return jsDialogElement(&jsDialog{kind: omniboxKind, text: []rune(omniboxText(a.page.URL()))})
	}
	fe := *toolbarElement(a.nvda, voWindowToolbar(w), w.ctl)
	if fe.Description != nil {
		fe.AXState.DescriptionFrom = "other" // the tooltip: Chromium's AXHelp, VoiceOver's help tag
	}
	return &fe
}

func intPtr(i int) *int { return &i }

// voWindowSay says the item under VoiceOver's cursor at the window level, as
// the cursor lands on it, and makes its hint the one waiting for
// VoiceOver's pause.
func voWindowSay(a *announcer, w *voWindow) error {
	fe := voWindowElement(a, w)
	if fe == nil {
		items, err := voWebAreaSpeech(a, preset.VoiceOverWebAreaIn(voLocaleOf(a)))
		if err != nil {
			return err
		}
		sayVO(a, items...)
	} else {
		sayVO(a, voCursorAnnounce(a, fe, nil)...)
	}
	if h := voWindowHint(a, w, a.hintsOff, a.instructionsOff, a.helpTags); h != nil {
		a.hint = h
	}
	return nil
}

// voWindowHint is the hint of the item under VoiceOver's cursor at the
// window level (preset.VoiceOverWindowHint), with hints off nil, with
// instructions off its help tag alone.
func voWindowHint(a *announcer, w *voWindow, off, instructionsOff bool, tags preset.VoiceOverHelpTags) []string {
	if off {
		return nil
	}
	fe := voWindowElement(a, w)
	if fe == nil {
		fe = &preset.FocusedElement{Role: strPtr("RootWebArea"), Name: strPtr("")}
	}
	container, named := "", false
	if w.in {
		container = voPartWord(nil, w.part) // the hint, English (preset.VoiceOverWebArea)
	} else {
		var title string
		if err := evalValue(a, windowTitleJS, &title); err != nil {
			return nil
		}
		container, named = title, true
	}
	return preset.VoiceOverWindowHint(fe, container, named, tags, !instructionsOff)
}

// voWindowDesc names the item under the cursor at the window level, for a
// result.
func voWindowDesc(a *announcer, w *voWindow) string {
	if !w.in {
		switch w.part {
		case voWinTabs:
			return "the tab strip"
		case voWinToolbar:
			return "the toolbar"
		}
		return "the web area"
	}
	if w.part == voWinTabs {
		return fmt.Sprintf("tab %d, %q", w.tab+1, derefString(voWindowElement(a, w).Name))
	}
	return fmt.Sprintf("the toolbar's %s", toolbarCtlName(a.nvda, voWindowToolbar(w), w.ctl))
}

// voWindowKey handles VO key k with VoiceOver's cursor at the window level
// (voAtWindow), with a's lock held, and reports what happened. The keys
// the window has (moving, interacting, pressing, the hint) work; the
// others, the page's, do nothing, as in Chrome's address bar.
func voWindowKey(a *announcer, k key) (bool, *string, error) {
	handled := func(s string) (bool, *string, error) { return true, &s, nil }
	cur := voCursorOf(a)
	w := cur.window
	plain := !k.shift && !k.ctrl && !k.alt && !k.meta && !k.cmd && !k.fn && !k.nvda
	shift := k.shift && !k.ctrl && !k.alt && !k.meta && !k.cmd && !k.fn && !k.nvda
	switch {
	case (plain || shift) && (k.base == "ArrowRight" || k.base == "ArrowLeft"):
		s, err := voWindowStep(a, w, k.base == "ArrowRight")
		if err != nil {
			return true, nil, err
		}
		return handled(s)
	case shift && k.base == "ArrowDown":
		s, err := voWindowInteract(a, cur, w)
		if err != nil {
			return true, nil, err
		}
		return handled(s)
	case shift && (k.base == "ArrowUp" || k.base == "Escape"):
		if !w.in {
			if k.base == "Escape" {
				return handled("VoiceOver's cursor is at the top level of Chrome's window already, on " + voWindowDesc(a, w) + ": nothing happened. " + voHandled)
			}
			return handled("VoiceOver's cursor is on " + voWindowDesc(a, w) + ", a child of Chrome's window: going further out, to the app, isn't simulated, so nothing happened. " + voHandled)
		}
		w.in = false
		sayVO(a, voSoundStopInteracting)
		sayVOOwn(a, "out of "+voPartWord(a, w.part))
		if err := voWindowSay(a, w); err != nil {
			return true, nil, err
		}
		return handled(fmt.Sprintf("VoiceOver stopped interacting with %s: its cursor is on it, in Chrome's window. %s", voWindowDesc(a, w), voHandled))
	case plain && k.base == "Space":
		return handled(voWindowPress(a, cur, w))
	case shift && strings.EqualFold(k.base, "n"):
		said := voWindowHint(a, w, false, false, preset.VoiceOverHelpTagsSpeakHelp)
		if len(said) == 0 {
			return handled("The item in VoiceOver's cursor has no hint: VoiceOver said nothing.")
		}
		sayVOOwn(a, said...)
		return handled("VoiceOver read the item's hint; the key reached neither NVDA nor the page.")
	case shift && strings.EqualFold(k.base, "h"):
		if fe := voWindowElement(a, w); fe != nil {
			if h := preset.VoiceOverHelpTag(fe); h != "" {
				sayVO(a, h)
				return handled("VoiceOver read the item's help tag; the key reached neither NVDA nor the page.")
			}
		}
		return handled("The item in VoiceOver's cursor has no help tag: VoiceOver said nothing.")
	}
	if voCommandID(k) == voOutlineParentID && k.vo {
		s, _ := voOSKey(a, k) // no outline row out here: the Finder's parent folder
		return handled(s)
	}
	return handled(voWindowRefuse(a, w))
}

// voWindowQuickNav is Quick Nav's key k (chord two arrows together) with
// VoiceOver's cursor at the window level: arrow-key Quick Nav's Left / Right
// (Shift too), Right+Down / Left+Down and Up+Down are the window's VO keys,
// as voArrowKey has them; its rotor keys and single-key Quick Nav's letters
// are the page's, and do nothing there.
func voWindowQuickNav(a *announcer, k key, chord string) (bool, *string, error) {
	if a.vo.arrows && (chord != "" || voQuickNavArrow(k)) {
		switch chord {
		case "Down+Up":
			return voWindowKey(a, key{base: "Space", vo: true})
		case "Down+Right":
			return voWindowKey(a, key{base: "ArrowDown", shift: true, vo: true})
		case "Down+Left":
			return voWindowKey(a, key{base: "ArrowUp", shift: true, vo: true})
		case "":
			if k.base == "ArrowLeft" || k.base == "ArrowRight" {
				return voWindowKey(a, key{base: k.base, shift: k.shift, vo: true})
			}
		}
	} else if !a.vo.single || !k.isChar() || voTypesInField(a) {
		return false, nil, nil
	}
	s := voWindowRefuse(a, voCursorOf(a).window)
	return true, &s, nil
}

// voWindowRefuse is the answer to a VO key the window level doesn't have.
func voWindowRefuse(a *announcer, w *voWindow) string {
	return "VoiceOver's cursor is in Chrome's window, outside the web area (on " + voWindowDesc(a, w) + "): VoiceOver's commands aren't simulated in Chrome's own interface, so the key did nothing, and it reached neither NVDA nor the page. " + voWindowHelp
}

// voWindowStep moves VoiceOver's cursor at the window level to the next
// (forward) or previous item at its level: the window's children, a tab or
// a toolbar control; at either end the boundary sound plays (or, with
// cursor wrapping on, it wraps).
func voWindowStep(a *announcer, w *voWindow, forward bool) (string, error) {
	n, at := len(voWindowParts), slices.Index(voWindowParts, w.part)
	where := "Chrome's window"
	var ctls []toolbarCtl
	switch {
	case w.in && w.part == voWinTabs:
		n, at, where = len(voTabs(a)), w.tab, "the tab strip"
	case w.in:
		ctls = toolbarCtls(a.nvda)
		n, at, where = len(ctls), max(0, slices.Index(ctls, w.ctl)), "the toolbar"
	}
	next := at - 1
	if forward {
		next = at + 1
	}
	wrapped := ""
	if next < 0 || next >= n {
		edge := map[bool]string{true: "last", false: "first"}[forward]
		if next = voWrapTo(a, n, forward); next < 0 {
			sayVO(a, voSoundBoundary)
			return fmt.Sprintf("VoiceOver's cursor is on the %s item of %s: it didn't move (%s). %s", edge, where, voSoundPhrase(a, "VoiceOver plays its boundary sound", "VoiceOver says nothing"), voHandled), nil
		}
		wrapped = fmt.Sprintf("VoiceOver's cursor was on the %s item of %s: it wrapped around (cursor wrapping is on). ", edge, where)
	}
	switch {
	case w.in && w.part == voWinTabs:
		w.tab = next
	case w.in:
		w.ctl = ctls[next]
	default:
		w.part = voWindowParts[next]
	}
	focused := voWindowFocus(a, w)
	if err := voWindowSay(a, w); err != nil {
		return "", err
	}
	return fmt.Sprintf("%sVoiceOver's cursor moved to %s, in %s.%s %s", wrapped, voWindowDesc(a, w), where, focused, voHandled), nil
}

// voWindowFocus has keyboard focus follow VoiceOver's cursor onto the
// toolbar button or the address bar it is on, when it is enabled and focus is in the page, the
// address bar or the toolbar: Chrome's toolbar has focus, on that button
// (NVDA hears nothing: these are VoiceOver's keys). It says what happened,
// for a result: "" when focus stayed.
func voWindowFocus(a *announcer, w *voWindow) string {
	st := a.nvda
	if !w.in || w.part != voWinToolbar || st == nil || !voTracking(a) || (w.ctl != tbLocation && !toolbarEnabled(voWindowToolbar(w), w.ctl)) {
		return ""
	}
	if st.findBar != nil || st.chromeMenu != nil || permPromptFocused(st) || downloadBubbleFocused(st) {
		return ""
	}
	tb := st.toolbar
	if tb == nil {
		tb = &chromeToolbar{back: w.back, forward: w.forward}
		st.toolbar = tb
	} else if tb.focus == w.ctl && (w.ctl == tbLocation) == (st.omnibox != nil) {
		return ""
	}
	st.omnibox = nil
	if w.ctl == tbLocation {
		text := omniboxText(a.page.URL())
		jd := &jsDialog{kind: omniboxKind, text: []rune(text), focus: jsField}
		jsSelectAll(jd, true)
		jd.last = jsDialogElement(jd)
		st.omnibox = &omnibox{field: jd, url: text}
		tb.focus, tb.last = tbLocation, nil
		st.typedWord, st.math = nil, nil
		return " Keyboard focus followed it into the address bar."
	}
	st.typedWord, st.math = nil, nil
	tb.focus = w.ctl
	tb.last = toolbarElement(st, tb, w.ctl) // what NVDA's next focus speech goes on from
	return " Keyboard focus followed it onto the button."
}

// voWindowInteract is VO+Shift+ArrowDown at the window level: it interacts
// with the tab strip (on the active tab) or the toolbar (on its first
// control), or goes back into the page from the web area, the cursor where
// it was.
func voWindowInteract(a *announcer, cur *voCursor, w *voWindow) (string, error) {
	if w.in {
		return "The item under VoiceOver's cursor (" + voWindowDesc(a, w) + ") isn't a group VoiceOver interacts with: there is nothing to interact with. " + voHandled, nil
	}
	switch w.part {
	case voWinTabs:
		w.in = true
		w.tab = max(0, slices.IndexFunc(voTabs(a), func(t voTab) bool { return t.active }))
		sayVO(a, voSoundInteract)
		if err := voWindowSay(a, w); err != nil {
			return "", err
		}
		return "VoiceOver is interacting with the tab strip, on " + voWindowDesc(a, w) + ": VO+ArrowRight / VO+ArrowLeft move among the tabs, VO+Space activates one, VO+Shift+ArrowUp stops interacting. " + voHandled, nil
	case voWinToolbar:
		w.in = true
		w.ctl = toolbarCtls(a.nvda)[0]
		focused := voWindowFocus(a, w)
		sayVO(a, voSoundInteract)
		if err := voWindowSay(a, w); err != nil {
			return "", err
		}
		return "VoiceOver is interacting with the toolbar, on " + voWindowDesc(a, w) + "." + focused + " VO+ArrowRight / VO+ArrowLeft move among its controls (Back, Forward, Reload, the address bar, Downloads once there are downloads, Chrome), VO+Space presses one, VO+Shift+ArrowUp stops interacting. " + voHandled, nil
	}
	// Back into the page: focus, if Chrome's toolbar or address bar has it,
	// goes back there with the cursor.
	sayVO(a, voSoundInteract)
	cur.window = nil
	if st := a.nvda; st != nil && st.findBar == nil && st.chromeMenu == nil && (st.toolbar != nil || st.omnibox != nil) {
		st.toolbar, st.omnibox, st.typedWord = nil, nil, nil
	}
	t, n, err := voCursorItem(a)
	if err != nil {
		return "", err
	}
	if n < 0 {
		items, err := voWebAreaSpeech(a, preset.VoiceOverWebAreaIn(voLocaleOf(a)))
		if err != nil {
			return "", err
		}
		sayVO(a, items...)
		return "VoiceOver is interacting with the web area again, its cursor on the web area as before: VO+ArrowRight reads the page's first item. " + voHandled, nil
	}
	voSayItem(a, t, n, voSpeak(a, t, n))
	noteItemHint(a, voInTree(t, n, voAncestorStates(a), voAsGroup(t, n, voElement(a, t, n))))
	return "VoiceOver is interacting with the web area again, its cursor back on the item it was on. " + voHandled, nil
}

// voWindowPress is VO+Space at the window level: a tab is activated, a
// toolbar button pressed, the address bar focused. What needs Chrome to act
// runs once VoiceOver lets go of the key (voState.then).
func voWindowPress(a *announcer, cur *voCursor, w *voWindow) string {
	if !w.in {
		return "VoiceOver's cursor is on " + voWindowDesc(a, w) + ", which has no action: nothing happened (VO+Shift+ArrowDown interacts with it). " + voHandled
	}
	desc := voWindowDesc(a, w)
	if w.part == voWinTabs {
		tabs := voTabs(a)
		if tabs[w.tab].active {
			return "VoiceOver pressed " + desc + ", the active tab already: nothing changed. " + voHandled
		}
		i := w.tab
		a.vo.then = func(b *Browser) (string, error) {
			leaveOmnibox(b, false)
			if err := switchTab(b, i+1); err != nil {
				return "", err
			}
			return fmt.Sprintf("Chrome switched to tab %d, %s.", i+1, pageName(b.active)), nil
		}
		return "VoiceOver pressed " + desc + " (VO+Space)."
	}
	switch w.ctl {
	case tbBack, tbForward:
		if !toolbarEnabled(voWindowToolbar(w), w.ctl) {
			return "VoiceOver pressed " + desc + ", which is dimmed (the tab's history has no page that way): nothing happened. " + voHandled
		}
	case tbDownloads:
		return "Pressing " + desc + " (Chrome's full download bubble) isn't simulated: nothing happened. " + voHandled
	case tbAppMenu:
		return "Pressing " + desc + " would open Chrome's menu, an NSMenu on a Mac, which isn't simulated: nothing happened. " + voHandled
	case tbLocation:
		back, forward := w.back, w.forward
		a.vo.then = func(b *Browser) (string, error) { return voFocusLocation(b, back, forward), nil }
		return "VoiceOver pressed " + desc + " (VO+Space)."
	}
	cmd := map[toolbarCtl]browserCommand{tbBack: cmdBack, tbForward: cmdForward, tbReload: cmdReload}[w.ctl]
	// The page loads anew, focus going to it, and the cursor with it.
	cur.window = nil
	a.vo.then = func(b *Browser) (string, error) {
		return runBrowserCommand(b, browserKeyCmd{cmd: cmd})
	}
	return "VoiceOver pressed " + desc + " (VO+Space); the cursor goes back into the page with focus as it loads."
}

// voFocusLocation focuses Chrome's address bar from VoiceOver's cursor on it
// (VO+Space), all of it selected as Command+L has it, which VoiceOver says
// (sayChromeFieldVO); the toolbar's pane focus is on it (Back and Forward
// enabled as back and forward say). Already focused, it is selected all
// again. NVDA hears nothing. It says what happened.
func voFocusLocation(b *Browser, back, forward bool) string {
	closeChromeUIExceptToolbar(b)
	a, unlock := omniboxLock(b)
	defer unlock()
	st := a.nvda
	if ob := st.omnibox; ob != nil {
		reselectChromeField(a, ob.field, true)
		sayChromeFieldVO(a, ob.field)
		return fmt.Sprintf("Chrome's address bar already had focus: Chrome selected all of it (%q).", string(ob.field.text))
	}
	text := omniboxText(b.active.URL())
	jd := &jsDialog{kind: omniboxKind, text: []rune(text), focus: jsField}
	jsSelectAll(jd, true)
	jd.last = jsDialogElement(jd) // NVDA's next speech of the field goes on from it
	st.omnibox = &omnibox{field: jd, url: text}
	tb := st.toolbar
	if tb == nil {
		tb = &chromeToolbar{back: back, forward: forward}
		st.toolbar = tb
	}
	tb.focus, tb.last = tbLocation, nil
	st.typedWord, st.math = nil, nil
	sayChromeFieldVO(a, jd)
	shows := "empty (the New Tab page)"
	if text != "" {
		shows = fmt.Sprintf("holding %s, all selected", text)
	}
	return fmt.Sprintf("Chrome focused its address bar (%q, %s): type an address and press Enter to go there; Escape restores the page's address, and Escape again goes back to the page. VoiceOver's cursor stays on it, in the toolbar.", omniboxName, shows)
}

// closeChromeUIExceptToolbar closes Chrome's find bar, menus, permission
// prompt focus and focused download bubble, as closeChromeUI does, keeping
// the toolbar's pane focus.
func closeChromeUIExceptToolbar(b *Browser) {
	if b.nvda == nil {
		return
	}
	tb := b.nvda.toolbar
	closeChromeUI(b)
	if tb != nil {
		a, unlock := omniboxLock(b)
		a.nvda.toolbar = tb
		unlock()
	}
}

// voRunThen runs what a VoiceOver key left for Chrome to do once VoiceOver
// let go of it (voState.then), with a's lock released, and adds what it did
// to msg.
func voRunThen(b *Browser, msg *string, err error) (*string, error) {
	a := b.announcer
	if a == nil {
		return msg, err
	}
	a.mu.Lock()
	var then func(*Browser) (string, error)
	if a.vo != nil {
		then, a.vo.then = a.vo.then, nil
	}
	a.mu.Unlock()
	if then == nil || err != nil {
		return msg, err
	}
	s, err := then(b)
	if err != nil {
		return nil, err
	}
	if msg != nil {
		s = *msg + " " + s
	}
	return &s, nil
}
