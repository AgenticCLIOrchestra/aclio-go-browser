package session

import (
	"fmt"
	"net/url"
	"slices"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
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
// what it was, as the document keeps it for focus coming back (and VoiceOver,
// which hears nothing of the field, stays on or off with it). Typing,
// Backspace, Delete and the caret keys are echoed as NVDA echoes them in any
// field; NVDA's report commands report the field; its global commands that
// don't look at the page work as anywhere; others it doesn't simulate there.
// Enter goes to the address typed if it is an absolute http(s) address or
// about:blank (never relative to the page, as Chrome's omnibox has it; other
// text would be a search, not simulated, and focus stays): the new page's
// load is heard as goTo's. Escape restores the page's address, selected
// (OmniboxEditModel's revert); with nothing to restore, Escape, like F6 or
// Shift+F6 (the address bar and the page are the only panes simulated: no
// bookmarks bar), gives focus back to the page, which NVDA speaks as focus
// returning to its document (returnToDocument). Anything else that moves
// focus into the page or to another tab (a click, goTo, the tab actions,
// Chrome's tab and history keys) leaves the field silently, its own speech
// following. NVDA's own windows open over the field give focus back to it.
//
// VoiceOver runs on macOS, with Chrome's Mac keys, which don't focus the
// field here: it hears nothing of it, only the page load Enter sets off.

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
	a, unlock := omniboxLock(b)
	defer unlock()
	st := a.nvda
	text := omniboxText(b.active.URL())
	if ob := st.omnibox; ob != nil {
		jd := ob.field
		old := jsSel(jd)
		jsSelectAll(jd, true)
		if os, oe := selectionBounds(old); (os != 0 || oe != len(jd.text)) && modeOf(st) != action.NVDAModeSleep {
			speakSelectionChange(a, jd.text, old, jsSel(jd), false)
		}
		return fmt.Sprintf("Chrome's address bar already had focus: Chrome selected all of it (%q).", string(jd.text))
	}
	jd := &jsDialog{kind: omniboxKind, text: []rune(text), focus: jsField}
	jsSelectAll(jd, true)
	st.omnibox = &omnibox{field: jd, url: text}
	st.math = nil // focus left the math NVDA was interacting with
	sayJSDialogControl(a, jd)
	shows := "empty (the New Tab page)"
	if text != "" {
		shows = fmt.Sprintf("holding %s, all selected", text)
	}
	return fmt.Sprintf("Chrome %s (%q, %s): type an address and press Enter to go there; Escape restores the page's address, and Escape again or F6 goes back to the page.", verb, omniboxName, shows)
}

// leaveOmnibox takes focus out of Chrome's address bar, if it has it. With
// speak, focus goes back to the page, which NVDA speaks as focus returning
// to its document; otherwise what moved focus is heard on its own.
func leaveOmnibox(b *Browser, speak bool) {
	if !omniboxFocused(b) {
		return
	}
	a, unlock := omniboxLock(b)
	defer unlock()
	leaveOmniboxLocked(a, speak)
}

// leaveOmniboxLocked is leaveOmnibox with a.mu held.
func leaveOmniboxLocked(a *announcer, speak bool) {
	st := a.nvda
	st.omnibox = nil
	st.typedWord = nil // focus moved: the word being typed is forgotten
	if !speak || a.cdp == nil || modeOf(st) == action.NVDAModeSleep {
		return
	}
	processLocked(a)
	if buf, err := vbufFor(a); err == nil {
		returnToDocument(a, buf)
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
// to the other.
func paneCommand(b *Browser, c browserKeyCmd) string {
	key := "F6"
	if c.cmd == cmdPrevPane {
		key = "Shift+F6"
	}
	if omniboxFocused(b) {
		leaveOmnibox(b, true)
		return fmt.Sprintf("Chrome moved focus from its address bar back to the page (%s), %s.", key, pageName(b.active))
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
// mode command, no quick navigation).
func omniboxNVDAKey(a *announcer, st *nvdaState, k key, repeats int) (decided, handled bool, msg *string) {
	say := func(s string) (bool, bool, *string) { return true, true, &s }
	if _, settings := settingsPanelKey(k); settings || jsDialogGlobal(k) {
		return false, false, nil
	}
	if k.nvda && !k.shift && !k.ctrl && !k.alt && !k.meta {
		switch k.base {
		case "1", "F2":
			return false, false, nil
		case "Space":
			return say("NVDA found no browse mode document: focus is in Chrome's address bar, outside the page, so NVDA+Space did nothing, and the key didn't reach the field.")
		}
	}
	if gestureID(k) == gestureID(parseKey("NVDA+control+s")) {
		return false, false, nil
	}
	switch cmd := reportCommandOf(k); cmd {
	case reportNone:
	case reportTitle:
		return false, false, nil // the window's title, the page's as in the document
	case reportLine, reportSelection, reportFocus, reportClipboard:
		return say(jsDialogReport(a, st.omnibox.field, cmd, repeats))
	default:
		return say("Chrome's address bar has focus: that NVDA command isn't simulated there. Nothing happened, and the key didn't reach the field.")
	}
	numpad := strings.HasPrefix(strings.ToLower(k.base), "numpad") && !k.numLock
	if (k.nvda || numpad) && nvdaBinds(k, false) {
		return say("Chrome's address bar has focus: that NVDA command isn't simulated there. Nothing happened, and the key didn't reach the field.")
	}
	if k.nvda {
		s := nvdaUnbound
		return true, false, &s
	}
	return true, false, nil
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
	case k.base == "Enter" || k.base == "Tab":
		unlock()
		return report(fmt.Sprintf("Chrome's address bar has focus: %s isn't simulated there (no suggestions, toolbar buttons or new windows), so nothing happened.", key))
	case strings.EqualFold(k.base, "a") && k.ctrl && !k.shift && !k.alt && !k.nvda && !k.meta:
		old := jsSel(jd)
		jsSelectAll(jd, false)
		if os, oe := selectionBounds(old); (os != 0 || oe != len(jd.text)) && modeOf(st) != action.NVDAModeSleep {
			speakSelectionChange(a, jd.text, old, jsSel(jd), false)
		}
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

// typeIntoOmnibox types text into Chrome's address bar, key by key as
// presses (NVDA's input help and the like still have them first); what
// comes after an Enter that left it goes on as usual.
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
		if !omniboxFocused(b) {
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
