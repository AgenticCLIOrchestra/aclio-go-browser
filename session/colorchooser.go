package session

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// The colour chooser an <input type="color"> opens when it is activated (a
// click, or Enter or Space on it: ColorInputType::HandleDOMActivateEvent),
// as Chrome opens it on Windows: the Windows common "Color" dialog
// (ChooseColor, opened fully: its colour matrix and its fields shown).
// Headless Chromium opens nothing; formPopupJS (formpopup.go) notices the
// activation the page didn't prevent, and once the action that activated
// the input is done, the session opens the dialog (colorChooserOpened). It
// is held as the file chooser is (filechooser.go): a jsDialog of kind
// colorChooserKind in the dialog gate, the page left alone until it closes,
// all keys and typing going to it meanwhile (performInDialog, jsDialogKey).
//
// As it opens, NVDA speaks the foreground window, the dialog ("Color",
// "dialog"), then its focus. Of its controls, OK, Cancel and the Red:,
// Green: and Blue: fields (0 to 255, the input's colour as it opened) are
// simulated, in Windows' tab order: Tab and Shift+Tab go round them, focus
// starting on OK (the basic and custom colour boxes before it, the colour
// matrix, the luminance bar, Color|Solid, the Hue:, Sat: and Lum: fields
// and Add to Custom Colors aren't simulated, nor is a basic colour box's
// initial focus). Tabbing into a field selects its number, read as NVDA
// reads preselected text ("Red:", "edit", "selected 255"); typing, the
// arrows, Backspace and Delete edit it as a page's field, with NVDA's
// typing echo. Enter (OK being the default button), or Space on OK, closes
// the dialog choosing the colour the fields make (a number over 255 is
// 255, anything else not a number 0): the input gets it, firing input then
// change when it changed (ColorInputType::DidChooseColor, then
// DidEndChooser's change); Escape, Alt+F4 (WM_CLOSE: a common dialog's
// Cancel), or Cancel, closes it leaving the input
// as it was. Closing it, NVDA speaks the page's focus again
// (returnToDocument), as after the Open dialog; the input's new value is
// then heard as any value change ("0% red 50% green 100% blue"). NVDA+T says
// the dialog's title; NVDA's report, review and global commands work in it
// as in the Open dialog. The dialog's strings are Windows UI text
// (comdlg32's resources, which neither reference holds): low confidence;
// Chrome's ChooseColor flags (CC_FULLOPEN) are medium confidence.
//
// VoiceOver, whatever NVDA's mode, reads the dialog as it reads the file
// chooser's open sheet (filechooser.go) and a JavaScript dialog (see
// jsdialog.go). On a Mac, Chrome opens AppKit's shared colour panel and
// makes it key ([[NSColorPanel sharedColorPanel] makeKeyAndOrderFront:nil],
// components/remote_cocoa/app_shim/color_panel_bridge.mm), so VoiceOver
// speaks there: a window (NSAccessibilityWindowRole, role description
// "window") titled "Colors". The dialogs share one model, NVDA's Windows one
// (the gate, the controls, the keys, the colour applied): VoiceOver says the
// panel's title and role, "Colors", "window" (colorPanelTitle,
// voWords["colorWindow"], jsVOTitle), as it opens and as the first stop of
// its cursor, and the shared controls in their Windows words (the panel's
// own colour wheel, sliders and swatches aren't simulated). Low-medium
// confidence: AppKit's title and role descriptions are the source, and
// Apple prints no transcript of VoiceOver in the panel. With "Automatically
// speak text in dialog boxes" taken as on, it says as the panel opens
// "Colors", "window", then the focused OK button in its focus wording
// (sayJSDialogVO, voAnnounce: "OK", "button", …); with it off
// (VoiceOverDialogTextOff), OK alone. Tab and Shift+Tab are spoken as
// any focus change, a field as its name, value and role ("Red:", "255",
// "edit text", …: VoiceOver's focus wording has no word for the number
// selected in it, as for the Open dialog's File name); typing, the deleting
// keys, the caret and selection keys are echoed as in a prompt's field
// (voiceOverEdit, voiceOverEcho). VO+ArrowRight / VO+ArrowLeft go over the
// title and the controls, focus following onto a control, and VO+Space
// presses the button the cursor is on, or focuses the field it is on
// (jsDialogVOKey, jsVOItems). Closing the dialog, VoiceOver speaks the
// page's focus again (voDescribeFocus), then hears the input's value change
// as any. NVDA's speech and keys are those of the Windows dialog alone.
//
// All that is the default. With Opts.MacColorPanel (the preset's
// VoiceOverMacColorPanel), the colour input opens a model of the Mac's
// Colors panel instead, for both readers (jd.mac: see colorpanel.go): no OK
// and no Cancel, the Red, Green and Blue sliders and the Hex Color # field,
// each change given to the input at once.

// colorChooserKind is the Color dialog's jsDialog kind.
const colorChooserKind = "colorchooser"

// Windows' strings for its Color dialog, all in one place (comdlg32's
// resources, low confidence).
const (
	colorChooserTitle  = "Color"
	colorChooserOK     = "OK"
	colorChooserCancel = "Cancel"
)

// colorPanelTitle is the title of AppKit's shared NSColorPanel, which Chrome
// shows for a colour input on a Mac, as VoiceOver says it (jsVOTitle).
// Low-medium confidence: AppKit's English title, no VoiceOver transcript.
const colorPanelTitle = "Colors"

// colorFieldLabels are the Color dialog's fields' labels: "&Red:", "&Green:"
// and "Bl&ue:", their access keys taken out as NVDA reads them.
var colorFieldLabels = [3]string{"Red:", "Green:", "Blue:"}

// The Color dialog's fields, as jsControls of their own.
const (
	colorRed jsControl = 110 + iota
	colorGreen
	colorBlue
)

// colorField is the index of field c (0 red, 1 green, 2 blue), -1 when c
// isn't one.
func colorField(c jsControl) int {
	if c >= colorRed && c <= colorBlue {
		return int(c - colorRed)
	}
	return -1
}

// colorChooserControls are the Color dialog's simulated controls, in tab
// order.
var colorChooserControls = []jsControl{jsOK, jsCancel, colorRed, colorGreen, colorBlue}

// colorChooserElement is the Color dialog's focused control as NVDA sees it.
// While a key edits a field, the field is jsField, its text jd.text.
func colorChooserElement(jd *jsDialog) *preset.FocusedElement {
	if jd.mac {
		return colorPanelElement(jd) // see colorpanel.go
	}
	str := func(s string) *string { return &s }
	dialog := []preset.ContextItem{{Role: "dialog", Name: colorChooserTitle}}
	i, text := colorField(jd.focus), ""
	switch {
	case jd.focus == jsField:
		i, text = jd.colorAt, string(jd.text)
	case i >= 0:
		text = jd.colors[i]
	case jd.focus == jsOK:
		return &preset.FocusedElement{Role: str("button"), Name: str(colorChooserOK), NodeID: 455, Context: dialog}
	default:
		return &preset.FocusedElement{Role: str("button"), Name: str(colorChooserCancel), NodeID: 456, Context: dialog}
	}
	fe := &preset.FocusedElement{Role: str("textbox"), Name: str(colorFieldLabels[i]), Value: str(text), NodeID: 450 + i, Context: dialog}
	fe.Editable = true
	return fe
}

// colorChooserOpened opens the Color dialog when the action just done
// activated a colour input (formPopupJS noticed it), and reports it: nil
// when none did, a dialog is open already or no screen reader listens.
func colorChooserOpened(b *Browser) *string {
	a := b.announcer
	if a == nil || !b.formPopups || a.gate == nil || a.nvda == nil || b.active == nil || dialogOpen(a.gate) {
		return nil
	}
	v, err := b.active.Evaluate(`(() => { const p = window[Symbol.for('aclio.formPopup')]; return p ? p.takeColor() : null; })()`)
	m, ok := v.(map[string]any)
	if err != nil || !ok {
		return nil
	}
	value, _ := m["value"].(string)
	// What the page queued meanwhile is heard first.
	processAnnouncements(a)
	g := a.gate
	g.mu.Lock()
	if g.dialog != nil || g.chooser != nil || g.color {
		g.mu.Unlock()
		return nil
	}
	g.color = true
	close(g.opened)
	g.mu.Unlock()
	a.mu.Lock()
	jd := openColorChooser(a, value, b.macColorPanel)
	a.mu.Unlock()
	msg := colorChooserResult(jd)
	return &msg
}

// openColorChooser makes the Color dialog NVDA's to handle, its fields
// holding value's red, green and blue, focus on OK, and NVDA says it, then
// VoiceOver.
func openColorChooser(a *announcer, value string, mac bool) *jsDialog {
	jd := &jsDialog{kind: colorChooserKind, title: colorChooserTitle, focus: jsOK}
	if mac {
		jd.mac, jd.title, jd.focus = true, colorPanelTitle, colorRed // see colorpanel.go
	}
	c, err := strconv.ParseUint(strings.TrimPrefix(value, "#"), 16, 32)
	if err != nil || len(value) != 7 {
		c = 0
	}
	for i := range jd.colors {
		jd.colors[i] = strconv.Itoa(int(c >> (16 - 8*i) & 255))
	}
	if mac {
		jd.colorStart = colorChooserHex(jd)
		jd.text = []rune(colorPanelHexText(jd))
	}
	a.nvda.jsDialog = jd
	a.hint = nil // VoiceOver's pending hint is for the page, frozen now
	sayJSDialogControl(a, jd)
	sayJSDialogVO(a, jd)
	return jd
}

// colorChooserResult is what an action that opened the Color dialog reports.
func colorChooserResult(jd *jsDialog) string {
	if jd.mac {
		return colorPanelResult(jd) // see colorpanel.go
	}
	return fmt.Sprintf("The colour input opened Windows' %q dialog (red %s, green %s, blue %s), which NVDA read: it is open, and keys go to it until it closes. Tab goes round OK, Cancel and its Red:, Green: and Blue: fields (0 to 255; tabbing into one selects its number, so typing replaces it); Enter presses OK, giving the input that colour, Escape or Alt+F4 cancels. VoiceOver read it too, as Chrome's colour panel on a Mac (AppKit's \"Colors\" window, its controls the same as NVDA's; worded with low-medium confidence); VO+ArrowRight / VO+ArrowLeft go over it, and VO+Space presses the button VoiceOver's cursor is on.", colorChooserTitle, jd.colors[0], jd.colors[1], jd.colors[2])
}

// colorChooserHex is the colour the Color dialog's fields make, "#rrggbb":
// a number over 255 is 255, anything else not a number 0.
func colorChooserHex(jd *jsDialog) string {
	var c [3]int
	for i, s := range jd.colors {
		n, err := strconv.Atoi(strings.TrimSpace(s))
		if err != nil || n < 0 {
			n = 0
		}
		c[i] = min(n, 255)
	}
	return fmt.Sprintf("#%02x%02x%02x", c[0], c[1], c[2])
}

// colorFocus moves focus in the Color dialog to c, and NVDA speaks it: a
// field gets its number selected (the dialog manager selects an edit's
// text as Tab reaches it), read as preselected text.
func colorFocus(a *announcer, jd *jsDialog, c jsControl) {
	if jd.mac {
		colorPanelFocus(a, jd, c) // see colorpanel.go
		return
	}
	jd.focus = c
	i := colorField(c)
	if i < 0 {
		sayJSDialogControl(a, jd)
		return
	}
	jd.colorAt, jd.text = i, []rune(jd.colors[i])
	jsSelectAll(jd, false)
	jd.focus = jsField
	sayJSDialogControl(a, jd)
	jd.focus = c
}

// colorChooserKeyLocked handles k in the Color dialog jd with a.mu held (the
// report commands and NVDA's typing echo done): what to report back, and
// when it closes the dialog, whether it chooses the colour. VoiceOver
// speaks a focus change, and echoes a field's editing (jsFieldKey).
func colorChooserKeyLocked(a *announcer, jd *jsDialog, k key) (msg string, accept, closes bool) {
	if jd.mac {
		return colorPanelKeyLocked(a, jd, k) // see colorpanel.go
	}
	bare := !k.ctrl && !k.alt && !k.nvda && !k.meta
	ctrls := colorChooserControls
	switch {
	case bare && k.base == "Escape":
		return "Escape: the Color dialog closed, and the colour input kept its colour.", false, true
	case k.altF4():
		return "Alt+F4: the Color dialog closed, and the colour input kept its colour.", false, true
	case bare && k.base == "Tab":
		i := 0
		for j, c := range ctrls {
			if c == jd.focus {
				i = j
			}
		}
		if k.shift {
			i = (i + len(ctrls) - 1) % len(ctrls)
		} else {
			i = (i + 1) % len(ctrls)
		}
		colorFocus(a, jd, ctrls[i])
		sayJSDialogVO(a, jd) // after colorFocus: jd.focus is the control again, not jsField
		return "The Color dialog: focus moved.", false, false
	case bare && (k.base == "Enter" || (k.base == "Space" && k.plain() && colorField(jd.focus) < 0)):
		if jd.focus == jsCancel {
			return "Pressed Cancel: the Color dialog closed, and the colour input kept its colour.", false, true
		}
		return fmt.Sprintf("Pressed OK: the Color dialog closed, choosing %s.", colorChooserHex(jd)), true, true
	case colorField(jd.focus) >= 0 && (jsIsSelectAll(k) || (!k.nvda && !k.meta)):
		i, c := colorField(jd.focus), jd.focus
		if jd.colorAt != i {
			jd.colorAt, jd.text = i, []rune(jd.colors[i])
			jsSelectAll(jd, false)
		}
		jd.focus = jsField
		var msg string
		if jsIsSelectAll(k) {
			msg = jsSelectAllKey(a, jd, "the Color dialog")
		} else {
			msg = jsFieldKey(a, jd, k)
		}
		jd.focus = c
		jd.colors[i] = string(jd.text)
		return msg, false, false
	case k.nvda || k.meta || k.ctrl || k.alt:
		return "The Color dialog is open: that key isn't simulated there, and it didn't reach the page.", false, false
	}
	return "The Color dialog: that key does nothing here, and it didn't reach the page.", false, false
}

// closeColorChooser closes the Color dialog jd, giving the colour input the
// colour its fields make with accept. Focus back in the page, NVDA speaks
// the page's focus again (returnToDocument), and VoiceOver too, whatever
// NVDA's mode (voDescribeFocus), as after the Open dialog. The colour is set
// after that, so the input's value change is heard after it, by both
// readers.
func closeColorChooser(b *Browser, jd *jsDialog, accept bool) error {
	a := b.announcer
	if pending := releaseDialog(a.gate); pending != nil {
		select {
		case <-pending:
		case <-time.After(dialogWait):
		}
	}
	a.mu.Lock()
	a.nvda.jsDialog = nil
	a.nvda.typedWord = nil // focus left the dialog: the word being typed is forgotten
	if jd.mac {
		colorPanelSeenFocus(a) // see colorpanel.go
	}
	last, said := a.last, len(a.said)
	if jd.mac {
		// The panel gave the input its colour as it was chosen: that value
		// change is not a focus move, and focus that stayed is spoken below.
		processLocked(a)
	} else {
		processFromForeground(a)
	}
	syncClipboard(a)
	if a.cdp != nil && (a.last == last || (jd.mac && colorPanelFocusStayed(a, last, said))) {
		if modeOf(a.nvda) != action.NVDAModeSleep {
			if buf, err := vbufFor(a); err == nil {
				returnToDocument(a, buf)
			}
		}
		if items, err := voDescribeFocus(a); err == nil {
			sayVO(a, items...)
		}
	}
	a.mu.Unlock()
	if jd.mac {
		// The Mac's Colors panel gave the input each colour as it was chosen:
		// closing ends the chooser (see colorpanel.go).
		if _, err := b.active.Evaluate(`() => { const p = window[Symbol.for('aclio.formPopup')]; return p ? p.endColor() : false; }`); err != nil {
			return fmt.Errorf("ending the colour input's chooser: %w", err)
		}
		return nil
	}
	var value any
	if accept {
		value = colorChooserHex(jd)
	}
	if _, err := b.active.Evaluate(`(v) => { const p = window[Symbol.for('aclio.formPopup')]; return p ? p.setColor(v) : false; }`, value); err != nil {
		return fmt.Errorf("giving the colour input its colour: %w", err)
	}
	return nil
}

// openDialogOf is the dialog b's keys go to, nil for none.
func openDialogOf(b *Browser) *jsDialog {
	a := b.announcer
	if a == nil {
		return nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.nvda == nil {
		return nil
	}
	return a.nvda.jsDialog
}
