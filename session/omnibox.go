package session

import (
	"fmt"
	"net/url"
	"slices"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// Chrome's address bar (its omnibox) on Windows, which Control+L, Alt+D and
// F6 focus (see browserkeys.go), as NVDA meets it. It is one native text
// field outside the page, holding the active tab's address: a views
// Textfield, which reaches NVDA through AXPlatformNodeWin with
// IAccessibleText as the JavaScript prompt()'s field does (see jsdialog.go),
// so it is simulated with that field's machinery (jsFieldKey,
// jsFieldCaret). Chromium names it "Address and search bar", a text field
// (ui/accessibility/ax_node_position_unittest.cc), which NVDA reads
// "Address and search bar", "edit". Chrome selects all of it as it focuses
// it (OmniboxViewViews::SetFocus's SelectAll(true), the caret at its start;
// the chromium reference doesn't hold chrome/browser/ui, so medium
// confidence), and NVDA, focus landing on a field with its text selected,
// says "selected <url>" (speech.getPreselectedTextSpeech). The New Tab page
// (about:blank here) shows an empty field.
//
// The field isn't in the page's browse mode document: NVDA has no tree
// interceptor there, so its keys are focus mode's (no browse mode commands,
// no quick navigation), though the mode NVDA reports for the page stays
// what it was, as the document keeps it for focus coming back (and VoiceOver
// stays on or off with it). Typing,
// Backspace, Delete and the caret keys are echoed as NVDA echoes them in any
// field; NVDA's report commands report the field; its global commands that
// don't look at the page work as anywhere; others it doesn't simulate there.
// Enter goes to the address typed if it is an absolute http(s) address or
// about:blank (never relative to the page, as Chrome's omnibox has it; other
// text would be a search, not simulated, and focus stays): the new page's
// load is heard as goTo's. Escape restores the page's address, selected
// (OmniboxEditModel's revert); with nothing to restore, Escape, like F6 or
// Shift+F6 (the address bar and the page are the only panes simulated: no
// bookmarks bar; the toolbar's buttons are reached with F10, Alt or
// Shift+Alt+T, and from them Tab reaches the field, see chromeui.go), gives
// focus back to the page, which NVDA speaks as focus
// returning to its document (returnToDocument). Anything else that moves
// focus into the page or to another tab (a click, goTo, the tab actions,
// Chrome's tab and history keys) leaves the field silently, its own speech
// following. NVDA's own windows open over the field give focus back to it.
//
// VoiceOver runs on macOS, where Chrome's Mac keys Command+L and Command+T
// (browserkeys.go) focus the field as Control+L and Control+T do. The field
// reaches VoiceOver through ax_platform_node_cocoa.mm as the prompt()'s
// views Textfield does, so it speaks it as it does that field
// (sayChromeFieldVO): "Address and search bar", the address, "edit text",
// then its echo of the selection, the address and "selected" (medium-low
// confidence in the order). Typing, Backspace, Delete and the caret keys
// are echoed as in the prompt's field (jsFieldKey: voiceOverEdit,
// voiceOverEcho, with VoiceOver's typing echo, Deleting Text, capitals and
// punctuation settings). Focus back in the page (Escape, F6) is spoken as
// when a JavaScript dialog closes (voFocusBack), the load Enter sets off as
// any load. Focused from the page (Command+L, F6), VoiceOver's cursor
// commands do nothing there (voChromeFieldKey; the lock toggle, VO+N, VO+K
// and VO+H still work). Its cursor reaches the field through Chrome's window
// instead (vowindow.go): out of the web area (VO+Shift+ArrowUp at the page's
// top level, VO+Shift+Escape), into the toolbar (VO+Shift+ArrowDown), along
// it (VO+ArrowRight) to "Address and search bar", the address, "edit text",
// where VO+Space focuses the field as above; with the cursor there, its VO
// keys are the window's (VO+ArrowRight goes on to the next control). VoiceOver
// is on whatever NVDA's mode, as everywhere.

// omniboxKind is the address bar's jsDialog kind.
const omniboxKind = "omnibox"

// omniboxName is Chromium's name for the address bar's text field.
const omniboxName = "Address and search bar"

// omnibox is Chrome's address bar while it has focus.
type omnibox struct {
	field *jsDialog // its text and selection, kind omniboxKind
	url   string    // the address it shows for the page, which Escape restores
}

// omniboxText is what the address bar shows for page: its address, nothing
// on the New Tab page (about:blank here).
func omniboxText(url string) string {
	if url == "about:blank" {
		return ""
	}
	return url
}

// omniboxFocused reports whether Chrome's address bar has focus.
func omniboxFocused(b *Browser) bool {
	return b.nvda != nil && b.nvda.omnibox != nil
}

// omniboxLock is b's announcer locked, with NVDA's state set, and its
// unlock; without one (b doesn't announce) a silent stand-in, so the field
// still works.
func omniboxLock(b *Browser) (*announcer, func()) {
	if a := b.announcer; a != nil {
		a.mu.Lock()
		if a.nvda == nil {
			a.nvda = nvdaOf(b)
		}
		return a, a.mu.Unlock
	}
	return &announcer{nvda: nvdaOf(b)}, func() {}
}

// focusOmnibox puts focus in Chrome's address bar, all of it selected, and
// has NVDA say it, as a focus change (asleep, it says nothing); it says
// what happened, after Chrome's verb (e.g. "focused its address bar").
// Already there, the field is selected all again, which NVDA speaks as a
// selection change.
func focusOmnibox(b *Browser, verb string) string {
	closeChromeUI(b) // the find bar or the context menu: focus moves on (see chromeui.go)
	a, unlock := omniboxLock(b)
	defer unlock()
	st := a.nvda
	clearTabOff(st)
	text := omniboxText(b.active.URL())
	if ob := st.omnibox; ob != nil {
		jd := ob.field
		reselectChromeField(a, jd, true)
		return fmt.Sprintf("Chrome's address bar already had focus: Chrome selected all of it (%q).", string(jd.text))
	}
	jd := &jsDialog{kind: omniboxKind, text: []rune(text), focus: jsField}
	jsSelectAll(jd, true)
	st.omnibox = &omnibox{field: jd, url: text}
	st.math = nil // focus left the math NVDA was interacting with
	sayJSDialogControl(a, jd)
	sayChromeFieldVO(a, jd)
	shows := "empty (the New Tab page)"
	if text != "" {
		shows = fmt.Sprintf("holding %s, all selected", text)
	}
	return fmt.Sprintf("Chrome %s (%q, %s): type an address and press Enter to go there; Escape restores the page's address, and Escape again or F6 goes back to the page.", verb, omniboxName, shows)
}

// leaveOmnibox takes focus out of Chrome's address bar, if it has it. With
// speak, focus goes back to the page, which NVDA speaks as focus returning
// to its document; otherwise what moved focus is heard on its own. Chrome's
// find bar and context menu close silently too (see chromeui.go).
func leaveOmnibox(b *Browser, speak bool) {
	closeChromeUI(b)
	if !omniboxFocused(b) {
		a, unlock := omniboxLock(b)
		clearTabOff(a.nvda) // a browser command takes focus to the page or another tab
		unlock()
		return
	}
	a, unlock := omniboxLock(b)
	defer unlock()
	leaveOmniboxLocked(a, speak)
}

// leaveOmniboxLocked is leaveOmnibox with a.mu held. With speak, VoiceOver
// too speaks the page's focus again as focus comes back to it, as when a
// JavaScript dialog closes (voDescribeFocus).
func leaveOmniboxLocked(a *announcer, speak bool) {
	st := a.nvda
	clearTabOff(st)
	st.omnibox = nil
	st.toolbar = nil   // the toolbar's pane focus, if it was focused from there (chromeui.go)
	st.typedWord = nil // focus moved: the word being typed is forgotten
	if !speak || a.cdp == nil || modeOf(st) == action.NVDAModeSleep {
		return
	}
	processFromForeground(a)
	if buf, err := vbufFor(a); err == nil {
		returnToDocument(a, buf)
	}
	voFocusBack(a)
}

// voFocusBack has VoiceOver, whatever NVDA's mode, speak the page's focus as focus comes
// back to the page from Chrome's address bar or find bar (voDescribeFocus:
// the focused element, or the web area with nothing focused), as when a
// JavaScript dialog closes. Call it with a.mu held.
func voFocusBack(a *announcer) {
	if chromeFieldFocused(a.nvda) {
		return
	}
	voLeaveWindow(a) // its cursor follows focus back into the page (vowindow.go)
	if items, err := voDescribeFocus(a); err == nil {
		cutOffVO(a, a.batchFrom, len(a.said))
		sayVO(a, items...)
	}
}

// sayOmniboxAgain says the address bar as focus comes back to it from one
// of NVDA's own windows (returnToDocument).
func sayOmniboxAgain(a *announcer, ob *omnibox) {
	ob.field.last = nil
	sayJSDialogControl(a, ob.field)
}

// paneCommand runs F6 or Shift+F6 (IDC_FOCUS_NEXT_PANE / PREVIOUS_PANE):
// with the address bar and the page the only panes, either goes from one
// to the other. With Chrome's permission prompt open in the tab (see
// notifications.go) it is a pane too: F6 goes from the page to the prompt,
// from the prompt to the address bar, from the address bar to the page,
// and Shift+F6 the other way round (low confidence in the order). Chrome's
// download bubble open without focus (see downloads.go) takes focus first,
// from any of them (ActivateFirstInactiveBubbleForAccessibility); from it F6
// goes to the prompt or the address bar, Shift+F6 to the page, the bubble
// closing as it loses focus.
func paneCommand(b *Browser, c browserKeyCmd) string {
	key := "F6"
	back := c.cmd == cmdPrevPane
	if back {
		key = "Shift+F6"
	}
	prompt := permPromptShown(b)
	switch {
	// Chrome's download bubble (see downloads.go): open without focus, it
	// takes focus first, either way; with focus, F6 goes on as from the
	// page and Shift+F6 back to the page, the bubble closing.
	case downloadBubbleFocused(b.nvda) && back:
		leaveDownloadBubbleToPage(b)
		return fmt.Sprintf("Chrome closed its download bubble as focus left it, back to the page (%s), %s.", key, pageName(b.active))
	case downloadBubbleFocused(b.nvda) && prompt:
		closeChromeUI(b)
		return focusPermPromptPane(b, key)
	case downloadBubbleFocused(b.nvda):
		return focusOmnibox(b, fmt.Sprintf("closed its download bubble as focus left it, and focused its address bar (%s)", key))
	case downloadBubbleInactive(b.nvda):
		return focusDownloadBubblePane(b, key)
	case permPromptFocused(b.nvda) && back:
		leavePermPromptToPage(b)
		return fmt.Sprintf("Chrome moved focus from its permission prompt back to the page (%s), %s; the prompt is still open (F6 goes back to it).", key, pageName(b.active))
	case permPromptFocused(b.nvda):
		return focusOmnibox(b, fmt.Sprintf("moved focus from its permission prompt, still open, to its address bar (%s)", key))
	case omniboxFocused(b) && back && prompt:
		leaveOmnibox(b, false)
		return focusPermPromptPane(b, key)
	case omniboxFocused(b):
		leaveOmnibox(b, true)
		return fmt.Sprintf("Chrome moved focus from its address bar back to the page (%s), %s.", key, pageName(b.active))
	case !back && prompt:
		closeChromeUI(b)
		return focusPermPromptPane(b, key)
	}
	return focusOmnibox(b, fmt.Sprintf("focused its address bar (%s)", key))
}

// omniboxNVDAKey is NVDA's handling of key k (its layout's) while Chrome's
// address bar has focus, with a.mu held: decided is false for a key NVDA
// handles there as anywhere (its global commands that don't look at the
// page, input help, one-key pass-through, its settings dialogs, NVDA+T);
// otherwise handled and msg are nvdaKey's answer: NVDA's report commands
// report the field, NVDA+Space finds no browse mode document, NVDA's other
// commands aren't simulated there, an NVDA key with no command loses its
// NVDA key, and any other key goes on to the field (focus mode: no browse
// mode command, no quick navigation). It is chromeUINVDAKey (chromeui.go),
// which the find bar and the context menu share.
func omniboxNVDAKey(a *announcer, st *nvdaState, k key, repeats int) (decided, handled bool, msg *string) {
	return chromeUINVDAKey(k, "Chrome's address bar", "the field", func(cmd reportCommand) string {
		return jsDialogReport(a, st.omnibox.field, cmd, repeats)
	})
}

// omniboxKey handles key, which NVDA let through (result, nil for nothing
// to say), in Chrome's address bar, and says what happened.
func omniboxKey(b *Browser, key string, result *string) (*string, error) {
	report := func(msg string) (*string, error) {
		if result != nil {
			msg = *result + " " + msg
		}
		return &msg, nil
	}
	a, unlock := omniboxLock(b)
	st := a.nvda
	ob := st.omnibox
	if ob == nil {
		unlock()
		return report("Chrome's address bar no longer has focus: the key did nothing.")
	}
	jd := ob.field
	k := numLockKey(st, parseKey(key))
	// NVDA's typing echo (event_typedCharacter), as in the prompt's field.
	if modeOf(st) != action.NVDAModeSleep {
		if movesCaret(editKindOf(k)) {
			st.typedWord = nil
		}
		if r, ok := typedRune(k); ok {
			if k.isChar() && st.keys.capsLock {
				r = capsLockRune(r)
			}
			typedCharacterIn(a, r, true, false)
		}
	}
	bare := !k.ctrl && !k.alt && !k.nvda && !k.meta && !k.shift
	switch {
	case bare && k.base == "Escape":
		if string(jd.text) == ob.url {
			leaveOmniboxLocked(a, true)
			unlock()
			return report(fmt.Sprintf("Escape: Chrome gave focus back to the page, %s.", pageName(b.active)))
		}
		old := jsSel(jd)
		jd.text = []rune(ob.url)
		jsSelectAll(jd, true)
		if modeOf(st) != action.NVDAModeSleep {
			speakSelectionChange(a, jd.text, old, jsSel(jd), true)
		}
		jd.last = jsDialogElement(jd)
		unlock()
		return report(fmt.Sprintf("Escape: Chrome's address bar shows the page's address again (%q), all selected; Escape again goes back to the page.", ob.url))
	case bare && k.base == "Enter":
		text := strings.TrimSpace(string(jd.text))
		if text == "" {
			unlock()
			return report("Chrome's address bar is empty: Enter did nothing.")
		}
		// Chrome's omnibox never resolves text against the page's address:
		// it is an address (scheme or host) or a search.
		target, err := "", error(nil)
		if u, perr := url.Parse(text); perr != nil || !u.IsAbs() {
			err = fmt.Errorf("not an absolute address")
		} else {
			target, err = resolveGoTo(b.active.URL(), text)
		}
		if err != nil {
			unlock()
			return report(fmt.Sprintf("Chrome would search for %q or go to it as an address, which the simulation doesn't: Enter only goes to an absolute http(s) address or about:blank (%v). Nothing happened, and focus is still in the address bar.", text, err))
		}
		leaveOmniboxLocked(a, false)
		unlock()
		if _, err := b.active.Goto(target); err != nil {
			return nil, err
		}
		return report(fmt.Sprintf("Chrome went to %s from its address bar.", pageName(b.active)))
	case k.base == "Tab" && st.toolbar != nil && !k.ctrl && !k.alt && !k.nvda && !k.meta:
		// Focused from Chrome's toolbar (chromeui.go): Tab and Shift+Tab go
		// on to its buttons.
		dir := 1
		if k.shift {
			dir = -1
		}
		tb := st.toolbar
		msg := toolbarMoveLocked(a, b, tb, toolbarStep(st, tb, dir), key)
		unlock()
		return report(msg)
	case k.base == "Enter" || k.base == "Tab":
		unlock()
		return report(fmt.Sprintf("Chrome's address bar has focus: %s isn't simulated there (no suggestions, toolbar buttons or new windows; F10 or Shift+Alt+T reach the toolbar), so nothing happened.", key))
	case strings.EqualFold(k.base, "a") && k.ctrl != k.meta && !k.shift && !k.alt && !k.nvda:
		reselectChromeField(a, jd, false)
		unlock()
		return report("Chrome's address bar: its text is selected.")
	case !k.nvda && !k.meta:
		msg := jsFieldKey(a, jd, k)
		unlock()
		return report(msg)
	}
	unlock()
	return report("Chrome's address bar has focus: that key isn't simulated there, so nothing happened.")
}

// typeIntoOmnibox types text into Chrome's address bar, or its find bar or
// context menu (see chromeui.go), key by key as presses (NVDA's input help
// and the like still have them first); what comes after an Enter or Escape
// that left it goes on as usual.
func typeIntoOmnibox(b *Browser, t action.Type, text string) (*string, error) {
	var msgs []string
	add := func(m *string) {
		if m != nil && *m != "" && !slices.Contains(msgs, *m) {
			msgs = append(msgs, *m)
		}
	}
	join := func() *string {
		if len(msgs) == 0 {
			return nil
		}
		j := strings.Join(msgs, " ")
		return &j
	}
	for i, r := range text {
		if !chromeTakesKeys(b) {
			m, err := perform(b, action.Action{Type: t, Data: action.Typing{Text: text[i:]}})
			if err != nil {
				return nil, err
			}
			add(m)
			return join(), nil
		}
		ch := string(r)
		switch r {
		case '\n':
			ch = "Enter"
		case '\t':
			ch = "Tab"
		case ' ':
			ch = "Space"
		}
		m, err := perform(b, action.Action{Type: action.TypePress, Data: action.Press{Key: ch}})
		if err != nil {
			return nil, err
		}
		processAnnouncements(b.announcer)
		add(m)
	}
	return join(), nil
}

// leavesOmnibox reports whether action data d moves focus into the page or
// to another tab, out of Chrome's address bar.
func leavesOmnibox(d any) bool {
	switch d := d.(type) {
	case action.Click, action.DoubleClick, action.MouseDown, action.Fill, action.GoTo,
		action.TabOpen, action.TabSwitch, action.TabClose:
		return true
	case action.Typing:
		return d.Target != nil
	}
	return false
}

// chromeFieldFocused reports whether one of Chrome's own text fields, its
// address bar or its find bar's field, has focus: views Textfields that
// VoiceOver reads too (not the context menu).
func chromeFieldFocused(st *nvdaState) bool {
	return st != nil && (st.omnibox != nil || st.findBar != nil)
}

// sayChromeFieldVO says Chrome's address bar or find bar field jd as
// VoiceOver speaks focus landing on it, all it was still saying cut off, as
// it speaks the JavaScript prompt()'s views Textfield (sayJSDialogVO): its
// name, its text and its role ("Address and search bar", the address, "edit
// text"; "Find", the last search, "edit text"), then, its text all
// selected as Chrome selects it on focus, VoiceOver's echo of that
// selection ("<text>", "selected", voiceOverSelection). The order is of
// medium-low confidence: Apple prints no words, and it follows the
// prompt's field. Its pending hint for the page is dropped (focus left the
// page), and none is set: the field isn't in the web area.
func sayChromeFieldVO(a *announcer, jd *jsDialog) {
	cur := jsDialogElement(jd)
	defer func() { jd.voLast = cur }()
	a.hint = nil
	cutOffVO(a, a.batchFrom, len(a.said))
	sayVO(a, voAnnounce(a, cur, &preset.FocusedElement{})...)
	if s, e := selectionBounds(jsSel(jd)); s < e {
		none := fieldCaret{Text: string(jd.text), OK: true}
		sayVO(a, voiceOverSelection(voSpeechOf(a), none, jsFieldCaret(jd))...)
	}
}

// reselectChromeField selects all of Chrome's address bar or find bar field
// jd again (Command+L or Command+F, Control+L or Control+F, with it
// focused; reversed for the address bar), which NVDA speaks as a selection
// change (speakSelectionChange) and VoiceOver echoes as one
// (voiceOverSelection), when it changed.
func reselectChromeField(a *announcer, jd *jsDialog, reversed bool) {
	old, before := jsSel(jd), jsFieldCaret(jd)
	jsSelectAll(jd, reversed)
	if os, oe := selectionBounds(old); os == 0 && oe == len(jd.text) {
		return
	}
	if modeOf(a.nvda) != action.NVDAModeSleep {
		speakSelectionChange(a, jd.text, old, jsSel(jd), false)
	}
	sayVO(a, voiceOverSelection(voSpeechOf(a), before, jsFieldCaret(jd))...)
}

// voChromeFieldKey is VoiceOver's answer to a VO key while Chrome's address
// bar or find bar has focus (chromeFieldFocused) and its cursor isn't at
// the level of Chrome's window (vowindow.go, whose keys work there): its
// commands for the page aren't simulated in Chrome's own interface, so the
// key does nothing, reaching neither NVDA nor the field, as in Windows'
// Open dialog.
func voChromeFieldKey(st *nvdaState) string {
	return nativeUIName(st) + " has focus: VoiceOver's commands aren't simulated in Chrome's own interface, so the VO key did nothing, and it reached neither NVDA nor the field."
}
