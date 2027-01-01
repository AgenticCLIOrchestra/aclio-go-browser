package session

import (
	"fmt"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's own dialogs over the page, its Elements List, its Find dialog and
// "0 matches" message box, and its settings, speech dictionary, symbol
// pronunciation and Configuration Profiles dialogs (with the message boxes
// they open), are ordinary wx windows in NVDA's process: NVDA's global
// commands (globalCommands) run there as anywhere. Those that don't look at
// the page (windowGlobalKeys) go the normal way while one is open; the
// report commands answer at the window's focused control (nvdaWindowReport).
// The window has no tree interceptor: NVDA+Space and the browse mode keys do
// nothing there. The review cursor and object navigation work over the
// window's objects (winreview.go).

// nvdaWindowOpen reports whether one of NVDA's own dialogs (its Elements
// List, Find dialog, "0 matches" message box, settings dialog, menu, Exit
// dialog or "Factory Defaults Restored" message box) is open.
func nvdaWindowOpen(st *nvdaState) bool {
	return st.dialog != nil || st.settingsPanel != nil || st.find != nil || st.notFound != "" || nvdaGuiOpen(st)
}

// pageInBackground reports whether one of NVDA's own windows (nvdaWindowOpen,
// or a browseable message or the Log Viewer) is in front of Chrome, the
// page's events then not reaching NVDA: eventHandler.shouldAcceptEvent
// refuses an event from a window outside the foreground application that
// isn't top-most, Chrome_RenderWidgetHostHWND's alert, nameChange and
// gainFocus among them (valueChange gets through only with
// reportBackgroundProgressBars on); ia2LiveRegions.cpp's winEventProcHook
// ignores a live region outside the foreground window; UIA's
// event_UIA_notification drops a notification (ariaNotify) from an
// appModule other than the focus object's; ProgressBar.event_valueChange
// returns for a bar not isInForeground. NVDA drops these events, not
// queues them: nothing is said when the window closes. Chrome's own UI
// (the address bar, a JavaScript dialog) is the same application: the
// page's events are accepted there. VoiceOver has no such windows.
//
// The page's focus moving (gainFocus) and a state or name change of the
// focused element (stateChange, nameChange) are dropped too, and Chromium
// sends none of them anyway while its view hasn't the focus
// (BrowserAccessibilityManager::FireFocusEventsIfNeeded returns while
// AccessibilityViewHasFocus is false): backgroundFocusVO. When Chrome has
// the focus back, OnWindowFocused fires one focus event for the node then
// focused, which NVDA speaks as focus returning to the document
// (focusAgainNVDA): the intermediate states are never spoken.
func pageInBackground(st *nvdaState) bool {
	return st != nil && (nvdaWindowOpen(st) || st.message != nil)
}

// holdBackgroundFocus notes that NVDA misses the page's focus event coming
// now (pageInBackground): the first one keeps the focus NVDA last heard of,
// a.last, the one closing the window speaks the focus against (bgFocus).
func holdBackgroundFocus(a *announcer) {
	if st := a.nvda; st != nil && !st.bgHeld {
		st.bgHeld, st.bgFocus = true, a.last
	}
}

// releaseBackgroundFocus forgets the focus kept by holdBackgroundFocus,
// returning it and whether one was kept.
func releaseBackgroundFocus(st *nvdaState) (*preset.FocusedElement, bool) {
	if st == nil {
		return nil, false
	}
	held, ok := st.bgFocus, st.bgHeld
	st.bgFocus, st.bgHeld = nil, false
	return held, ok
}

// backgroundFocusVO is the page's focus moving to fe (moved), or fe, still
// focused, changing, while one of NVDA's own windows is in front
// (pageInBackground): NVDA hears nothing (eventHandler.shouldAcceptEvent
// drops gainFocus, stateChange and nameChange from a window outside the
// foreground application), its speech and state left as they were.
// VoiceOver, which has no such windows, hears it as with no window open: a
// change queued for NVDA alone (nvdaOnly) leaves VoiceOver to go on from the
// element it last heard of, as changeNVDA does; a change in place of a
// focus in an application is NVDA's alone (announceFocusWith's
// sayFocusNVDA); anything else is VoiceOver's share of the focus speech
// (sayFocusVO, the same items appendFocus gives it). The caller goes on
// with VoiceOver's bookkeeping and a.last.
func backgroundFocusVO(a *announcer, fe *preset.FocusedElement, nvdaOnly, moved bool) {
	holdBackgroundFocus(a)
	switch {
	case nvdaOnly && !moved:
		voSkipNVDAFocus(a, fe)
	case appChangeNVDA(a, fe):
	default:
		voMathFocus(a, fe)
		sayFocusVO(a, fe)
	}
}

// voSkipNVDAFocus is VoiceOver's side of a focus or change NVDA alone has
// (changeNVDA, focusNVDA) without NVDA's speech: VoiceOver goes on from the
// element it last heard of.
func voSkipNVDAFocus(a *announcer, fe *preset.FocusedElement) {
	if a.voFor == nil || a.voFor != a.last {
		a.voLast = a.last
	}
	a.voFor = fe
}

// appChangeNVDA reports whether fe, focused in an application with no
// browse mode document, is a change in place of the focus NVDA had
// (announceFocusWith speaks it with sayFocusNVDA, for NVDA alone), not
// changing NVDA's state as appFocus does.
func appChangeNVDA(a *announcer, fe *preset.FocusedElement) bool {
	st := a.nvda
	if st == nil || popupMoved(fe, a.last) || a.last == nil || nvdaNodeID(fe) == 0 || nvdaNodeID(fe) != nvdaNodeID(a.last) {
		return false
	}
	role, _ := innermostApp(fe, innerDocs(st))
	return role == "application" && !(st.inApp && st.appBrowse)
}

// backgroundShadowVO is VoiceOver's side of NVDA's focus moving inside a
// shadow tree or a popup Chrome draws (focusNVDA, shadowFocusNVDA,
// popupFocusNVDA, each followed by shadowVO) while one of NVDA's own
// windows is in front: NVDA hears nothing, VoiceOver's focus moves as with
// no window open.
func backgroundShadowVO(a *announcer, fe *preset.FocusedElement) {
	holdBackgroundFocus(a)
	voPrev := voHeard(a)
	voSkipNVDAFocus(a, fe)
	a.last = fe
	shadowVO(a, fe, voPrev)
}

// backgroundFocusMoved reports whether the focus now differs from held, the
// focus NVDA last heard of before one of its windows came in front:
// browseMode's event_gainFocus ignores a focus event, entering the document
// from outside, for the object it last had focus on (_lastFocusObj), and the
// document itself (nil) gaining focus says nothing more.
func backgroundFocusMoved(held, now *preset.FocusedElement) bool {
	return now != nil && (held == nil || nvdaNodeID(now) == 0 || nvdaNodeID(now) != nvdaNodeID(held))
}

// focusAgainNVDA is the one focus event Chromium fires for a.last, focused
// while one of NVDA's windows was in front, as Chrome gets the focus back
// (BrowserAccessibilityManager::OnWindowFocused): NVDA's gainFocus, entering
// the document from outside (no focus before it), with browse mode's
// pass-through decision (autoPassThroughOnFocusChange: a field switches to
// focus mode, reported after it; leaving a field auto focus mode entered,
// back to browse mode), for NVDA alone: VoiceOver heard the focus move as it
// happened.
func focusAgainNVDA(a *announcer) {
	fe := a.last
	if fe == nil {
		return
	}
	a.last = nil
	// Landing in focus mode, the root document is spoken first, a new
	// focus ancestor (fromForeground).
	if a.nvda != nil {
		a.nvda.fromForeground = true
	}
	announceFocusWith(a, fe, sayFocusNVDA, nil)
	a.last = fe
	initAutoSelect(a) // _postGainFocus
}

// nvdaWindow is the focused control of one of NVDA's own dialogs, as NVDA's
// report commands see it.
type nvdaWindow struct {
	what  string                 // the window, for the result ("NVDA's Find dialog")
	title string                 // its title, the foreground window's name (NVDA+T)
	fe    *preset.FocusedElement // the focused control
	// edit: the control is an edit, with text and its selected part (the
	// text at its caret).
	edit           bool
	text, selected string
}

// windowReportCommand is the report command k is in one of NVDA's own
// dialogs (NVDA+Up arrow, NVDA+Shift+Up arrow, NVDA+Tab, NVDA+T), reportNone
// for any other key.
func windowReportCommand(k key) reportCommand {
	switch cmd := reportCommandOf(k); cmd {
	case reportLine, reportSelection, reportFocus, reportTitle:
		return cmd
	}
	return reportNone
}

// firstLine is text's first line.
func firstLine(text string) string {
	return strings.SplitN(text, "\n", 2)[0]
}

// basicTextOf is fe's text as NVDA has it for an object without text of its
// own (NVDAObject.basicText): its name, value and description, those that
// aren't blank, joined by spaces.
func basicTextOf(fe *preset.FocusedElement) string {
	var parts []string
	for _, p := range []*string{fe.Name, fe.Value, fe.Description} {
		if p != nil && strings.TrimSpace(*p) != "" {
			parts = append(parts, *p)
		}
	}
	return strings.Join(parts, " ")
}

// nvdaWindowReport runs NVDA's report command cmd (a windowReportCommand)
// in w, as globalCommands do (spoken in on-demand speech mode too), and
// returns what to report back: NVDA+Up arrow the line at an edit's caret,
// or for another control the first line of its text
// (script_reportCurrentLine's POSITION_FIRST, basicText); NVDA+Shift+Up
// arrow an edit's selection, else "No selection"; NVDA+Tab the focused
// control (getObjectSpeech, reason QUERY); NVDA+T the window's title.
// Pressed again (repeats) they spell what they report, a third time with
// character descriptions; NVDA+T pressed three times copies the title.
// NVDA+Shift+Up arrow's fourth press (the selection in a window) isn't
// simulated: it changes nothing and says so in the result.
func nvdaWindowReport(a *announcer, w nvdaWindow, cmd reportCommand, repeats int) string {
	msg := fmt.Sprintf("NVDA reported this in %s; nothing changed, and the key didn't reach the page.", w.what)
	loc := localeOf(a)
	onDemand(a.nvda, func() {
		switch cmd {
		case reportLine:
			line := firstLine(basicTextOf(w.fe))
			if w.edit {
				line = firstLine(w.text)
			}
			switch {
			case repeats > 0:
				saySpelling(a, line, repeats > 1)
			case strings.TrimSpace(line) == "":
				sayNVDA(a, tr(a, "blank"))
			default:
				sayNVDA(a, line)
			}
		case reportSelection:
			text := []rune(w.selected)
			switch {
			case !w.edit || len(text) == 0:
				messageNVDA(a, tr(a, "No selection"))
			case repeats == 3:
				msg = fmt.Sprintf("NVDA+Shift+Up arrow pressed four times shows the selection in a window, which isn't simulated while %s is open: nothing happened.", w.what)
			case repeats > 0 && len(text) < maxSelectionLength(settingsOf(a)):
				saySpelling(a, w.selected, repeats > 1)
			default:
				sayNVDA(a, selectedMessage(loc, settingsOf(a), text))
			}
		case reportFocus:
			if repeats > 0 {
				name := ""
				if w.fe.Name != nil {
					name = *w.fe.Name
				}
				saySpelling(a, name, repeats > 1)
				return
			}
			fe := *w.fe
			if w.edit {
				// The edit's text at its caret: its selection, else its line.
				fe.Caret = &preset.FieldCaret{Selected: w.selected, Line: firstLine(w.text)}
			}
			// A tree item's level comes first when it differs from the last
			// one NVDA spoke, which it then is (getPropertiesSpeech's
			// oldTreeLevel, a query's too).
			fe.TrackTreeLevel, fe.LastTreeLevel = true, a.nvda.treeLevel
			sayNVDA(a, preset.NVDAReportFocus(loc, settingsOf(a), &fe)...)
			a.nvda.treeLevel = preset.NVDATreeLevelAfter(settingsOf(a), &fe, a.nvda.treeLevel)
		case reportTitle:
			switch repeats {
			case 0:
				sayNVDA(a, w.title)
			case 1:
				saySpelling(a, w.title, false)
			default:
				_ = copyText(a, w.title) // it never fails: it says when it couldn't copy
				msg = fmt.Sprintf("NVDA copied the title of %s to the clipboard; the key didn't reach the page.", w.what)
			}
		}
	})
	return msg
}

// elementsListWindow is d's focused control for NVDA's report commands.
func elementsListWindow(loc *nvdalocale.Locale, d *elementsList) nvdaWindow {
	w := nvdaWindow{what: "NVDA's Elements List", title: nvdalocale.T(loc, "", "Elements List"), fe: controlElement(loc, d)}
	if d.focus == ctlFilter {
		w.edit, w.text = true, string(d.filter)
	}
	return w
}

// findWindow is d's focused control for NVDA's report commands.
func findWindow(loc *nvdalocale.Locale, d *findDialog) nvdaWindow {
	w := nvdaWindow{what: "NVDA's Find dialog", title: nvdalocale.T(loc, "", "Find"), fe: findElement(loc, d)}
	if d.focus == findText {
		w.edit, w.text = true, string(d.text)
		if d.selected {
			w.selected = w.text
		}
	}
	return w
}

// notFoundWindow is NVDA's "0 matches" message box (its OK button focused)
// for NVDA's report commands: its title is "0 matches", not "Find".
func notFoundWindow(a *announcer) nvdaWindow {
	loc := localeOf(a)
	return nvdaWindow{what: `NVDA's "0 matches" message box`, title: nvdalocale.T(loc, "", "0 matches"), fe: notFoundElement(a)}
}

// settingsWindow is d's focused control for NVDA's report commands: in a
// message box it opened, that box's.
func settingsWindow(loc *nvdalocale.Locale, d *settingsPanel) nvdaWindow {
	fe := settingsControlElement(loc, d)
	if m := d.msg; m != nil {
		return nvdaWindow{what: "NVDA's \"" + m.title + "\" message box", title: m.title, fe: fe}
	}
	w := nvdaWindow{what: settingsPanelName(d) + " dialog", title: settingsDialogTitle(loc, d), fe: fe}
	if d.focus >= 0 {
		switch c := d.ctls[d.focus]; c.kind {
		case ctlText:
			w.edit, w.text = true, derefString(fe.Value)
		case ctlSpin:
			// A spin control's edit: its number selected until something is
			// typed (focus selects it).
			w.edit, w.text = true, derefString(fe.Value)
			if d.spinText == nil {
				w.selected = w.text
			}
		case ctlEdit:
			// An edit box: its text, all selected while tabbing into it
			// left it so.
			w.edit, w.text = true, d.texts[d.focus]
			if d.editSel {
				w.selected = w.text
			}
		}
	}
	return w
}
