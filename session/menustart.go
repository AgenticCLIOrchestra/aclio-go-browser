package session

import (
	"encoding/json"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's focus on a menu shown while the page's focus stays elsewhere.
//
// Chromium fires its menu-popup-start event when a role="menu" element goes
// from ignored to shown in its tree, and menu-popup-end when it goes back
// (ax_event_generator.cc, OnIgnoredChanged); not when a menu is created
// ("Do not fire MENU_POPUP_START merely because a menu is created").
// Chrome's tree keeps an element hidden by visibility:hidden, aria-hidden,
// display:none or the hidden attribute as an ignored node (checked with
// CDP: the same AX node, ignored or not), so each of those revealing a
// menu again is such a change (see announcerJS's menu entries). On Windows
// these are EVENT_SYSTEM_MENUPOPUPSTART and EVENT_SYSTEM_MENUPOPUPEND
// (browser_accessibility_manager_win.cc), NVDA's menuStart and menuEnd.
//
// menuStart: IAccessibleHandler.processMenuStartWinEvent moves NVDA's focus
// to the menu (processFocusNVDAEvent(obj, force=True)), after the focus
// events of its batch, unless one of those went to a menu or menu item. NVDA
// speaks the menu as focus (the focus ancestors it enters, its name,
// "menu"), and browse mode switches to focus mode, a menu being in
// ALWAYS_SWITCH_TO_PASS_THROUGH_ROLES even unfocusable ("Menus sometimes get
// focus due to menuStart events"). NVDA's focus object (a.last: NVDA+Tab,
// the navigator) is the menu; the page's focus is where it was.
//
// menuEnd, with no focus event in its batch: processFakeFocusWinEvent looks
// for the real focus 50 ms later (_fakeFocus) and, NVDA's focus not having
// moved since, gives it a focus event without force: dropped as a duplicate
// when NVDA's focus is on it already, otherwise spoken as any focus change,
// browse mode switching as for any. So hiding a menu brings the trigger
// button back while NVDA's focus is still on the menu, and says nothing
// otherwise.
//
// Asleep, NVDA says and does nothing for a menuStart. VoiceOver hears none
// of it: its focus stays the page's (voFocused), as it last heard of it
// (a.voLast), and changes to that element while NVDA's focus is on the
// menu are VoiceOver's alone (voChangeHeld).

// menuEntry is a menu entry from the page (announcerJS): the menu (its id
// in the page's batches) shown or hidden, whether focus moved in the same
// batch, and, for a menu hidden, the element focused 50 ms later (0 for
// none).
type menuEntry struct {
	ID    int  `json:"id"`
	Shown bool `json:"shown"`
	Moved bool `json:"moved"`
	Focus int  `json:"focus"`
}

// menuHeld reports whether NVDA's focus is on the menu a menuStart gave it,
// the page's focus being elsewhere.
func menuHeld(a *announcer) bool {
	return a.nvdaMenu != nil && a.last == a.nvdaMenu
}

// voFocused is the focused element as VoiceOver has it: a.last, but while
// NVDA's focus is on a menu menuStart gave it, the element the page's focus
// is on, as VoiceOver last heard of it; likewise while NVDA's focus is the
// editable top document NVDA alone was given (docHeld, editabledoc.go).
// With a date, time or media element focused, it is the object Chromium's
// focus is on inside it (preset.VoiceOverFocus: a spin button, a media
// control), which VoiceOver follows (shadowfocus.go).
func voFocused(a *announcer) *preset.FocusedElement {
	return preset.VoiceOverFocus(voPageFocus(a))
}

// voPageFocus is the element the page's focus is on as VoiceOver last heard of
// it: a.last, or a.voLast while a menu or the editable document is held.
func voPageFocus(a *announcer) *preset.FocusedElement {
	if menuHeld(a) || docHeld(a) {
		return a.voLast
	}
	return a.last
}

// menuChanged handles the page's menu entry data, from src's document;
// inFrame adds the frame's context to an element of it.
func menuChanged(a *announcer, src queueSource, data string, inFrame func(*preset.FocusedElement)) {
	var m menuEntry
	if json.Unmarshal([]byte(data), &m) != nil {
		return
	}
	if m.Shown {
		menuStartNVDA(a, src, m, inFrame)
	} else {
		menuEndNVDA(a, src, m, inFrame)
	}
}

// menuStartNVDA is processMenuStartWinEvent for menu m, shown.
func menuStartNVDA(a *announcer, src queueSource, m menuEntry, inFrame func(*preset.FocusedElement)) {
	if a.nvda == nil || modeOf(a.nvda) == action.NVDAModeSleep {
		return
	}
	// shouldAcceptEvent drops menuStart from a background window.
	if pageInBackground(a.nvda) {
		return
	}
	// Focus went to a menu or menu item in the batch (lastQueuedFocusObject
	// is the focus processed last).
	if m.Moved && a.last != nil && preset.NVDAMenuFocus(a.last) {
		return
	}
	obj := liveNodeObject(a, src, m.ID)
	if obj == "" {
		return
	}
	fe, err := focusedOf(a.cdp, obj)
	if err != nil || fe == nil || !preset.NVDAMenuPopup(fe) {
		return // gone, or hidden again, by now
	}
	fe.ActiveDescendant = nil // the menu's own focus event
	inFrame(fe)
	focusNVDA(a, fe)
	a.nvdaMenu = fe
}

// menuEndNVDA is processFakeFocusWinEvent and _fakeFocus for a menu hidden:
// the real focus (m.Focus) as NVDA's, if NVDA's focus is still on the menu
// menuStart gave it.
func menuEndNVDA(a *announcer, src queueSource, m menuEntry, inFrame func(*preset.FocusedElement)) {
	if m.Moved || !menuHeld(a) {
		return
	}
	if m.Focus == 0 {
		// Nothing focused: the document has the focus (focusLostNVDA).
		if src.frame != nil {
			return
		}
		focusLostNVDA(a)
		a.last, a.nvdaMenu, a.voLast, a.voFor, a.hint = nil, nil, nil, nil, nil
		a.nvda.autoSel = nil
		a.nvda.enterFocus = 0
		return
	}
	obj := liveNodeObject(a, src, m.Focus)
	if obj == "" {
		return
	}
	fe, err := focusedOf(a.cdp, obj)
	if err != nil || fe == nil {
		return
	}
	inFrame(fe)
	focusNVDA(a, fe)
	a.nvdaMenu = nil
}

// focusNVDA moves NVDA's focus to fe and speaks it, as focus moving there,
// with NVDA's mode switching (announceFocusWith), for NVDA alone: VoiceOver
// goes on from the element it last heard of (a.voLast, as changeNVDA has
// it).
func focusNVDA(a *announcer, fe *preset.FocusedElement) {
	if a.voFor == nil || a.voFor != a.last {
		a.voLast = a.last
	}
	from := len(a.said)
	announceFocusWith(a, fe, sayFocusNVDA, nil)
	noteFocusSpeechNVDA(a, fe.NodeID, from)
	a.voFor, a.last = fe, fe
	initAutoSelect(a) // _postGainFocus
}

// voChangeHeld is a change the page queued for the element its focus is on
// (fe), while NVDA's focus is on a menu menuStart gave it: VoiceOver hears
// it, as a change to its focus; NVDA, whose focus it isn't, says nothing.
func voChangeHeld(a *announcer, fe *preset.FocusedElement) {
	sayVO(a, voAnnounce(a, fe, a.voLast)...)
	noteHint(a, fe, a.voLast)
	a.voLast = fe
}

// freshFocus reports whether the focus entry src's queue handed over last is
// a focusin's: focus moving to the element (Chromium's focus event), even
// one the page's focus was on already, blurred and focused again.
func freshFocus(a *announcer, src queueSource) bool {
	var fresh struct {
		Result struct {
			Value bool `json:"value"`
		} `json:"result"`
	}
	return callQueue(a, src, "fresh", announcerGroup, &fresh) == nil && fresh.Result.Value
}
