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
// Asleep, NVDA says and does nothing for a menuStart.
//
// VoiceOver: Chromium on macOS posts menu-popup-start as
// kAXMenuOpenedNotification on the menu, and menu-popup-end as
// kAXMenuClosedNotification on the root document, as WebKit does
// (BrowserAccessibilityManagerMac::FireGeneratedEvent,
// https://raw.githubusercontent.com/chromium/chromium/main/ui/accessibility/platform/browser_accessibility_manager_mac.mm).
// Apple documents nothing of what VoiceOver does with them. A developer
// report with Safari, whose WebKit posts the same notification
// (AXObjectCache::handleMenuOpened), says "VoiceOver reacts by moving into
// the menu" ("You are currently in a menu",
// https://github.com/ramanacr/star-ng/pull/277), and Electron's fix for a
// menu created shown (https://github.com/electron/electron/pull/50377,
// Chromium issue 40794596) treats the notification as what screen readers
// rely on; nobody recorded it with Chrome. So, medium-low confidence on the
// cursor move, low on the wording (menuStartVO): on AXMenuOpened, under the
// rule NVDA's menuStart follows (no focus event of its batch went to a menu
// or menu item), VoiceOver's cursor moves onto the menu and says it as the
// cursor says a menu (its name, "menu"), cutting off what VoiceOver was
// still saying, as any item the cursor lands on, with the item's hint after
// the pause. Keyboard focus stays where it was, and VoiceOver's focus is the
// page's (voFocused), as it last heard of it (a.voLast); changes to that
// element while NVDA's focus is on the menu are VoiceOver's alone
// (voChangeHeld). It doesn't depend on NVDA (absent, asleep, or behind one
// of its windows). A menu behind the active aria-modal dialog is pruned from
// what Chromium on macOS gives VoiceOver (livemodal.go): nothing. On
// AXMenuClosed VoiceOver says nothing: the cursor keeps to its rules for
// content removed under it.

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
		// VoiceOver first: the focus of the batch (a.last) as NVDA's check
		// has it, before menuStartNVDA makes the menu NVDA's focus.
		menuStartVO(a, src, m)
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

// menuStartVO is VoiceOver's AXMenuOpened for menu m, shown: its cursor
// moves onto the menu and says it (see above; medium-low confidence).
func menuStartVO(a *announcer, src queueSource, m menuEntry) {
	if a.page == nil || a.cdp == nil {
		return
	}
	// Focus went to a menu or menu item in the batch: the same rule as
	// NVDA's (Chromium fires the event either way; VoiceOver is taken to
	// stay with the focus speech, as NVDA does).
	if m.Moved && a.last != nil && preset.NVDAMenuFocus(a.last) {
		return
	}
	obj := liveNodeObject(a, src, m.ID)
	if obj == "" {
		return
	}
	fe, err := focusedOf(a.cdp, obj)
	if err != nil || fe == nil || fe.NodeID == 0 || !preset.NVDAMenuPopup(fe) {
		return // gone, or hidden again, by now
	}
	t, err := buildVoTree(a) // pruned to the active aria-modal dialog
	if err != nil || t.root < 0 {
		return
	}
	voMenuOpened(a, t, fe.NodeID)
}

// voMenuOpened moves a's VoiceOver cursor onto the menu of backendDOMNodeId
// id in t and says it, as the cursor says an item it lands on, cutting off
// what VoiceOver was still saying in the batch, its hint waiting for the
// pause. Focus is left as it is. Nothing when the menu is no item of t
// (pruned around an aria-modal dialog, or inside an item read as one).
func voMenuOpened(a *announcer, t *voTree, id int) {
	n, ok := t.byBackend[id]
	if !ok {
		return
	}
	if item, _ := voLocate(t, n); item != n {
		return
	}
	cur := voCursorOf(a)
	cutOffVO(a, a.batchFrom, len(a.said)) // the cursor landing on another item
	cur.window = nil                      // back into the page from Chrome's window (vowindow.go)
	voLeaveAlert(a)                       // and from a notification alert (voalert.go)
	voSetItem(cur, t, n)
	cur.focus = 0 // the menu, not the element focus moved to earlier in the batch
	cur.cell = voCellPlace(a, t, n)
	voSayItem(a, t, n, voSpeak(a, t, n))
	noteItemHint(a, voInTree(t, n, voAncestorStates(a), voAsGroup(t, n, voElement(a, t, n))))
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
