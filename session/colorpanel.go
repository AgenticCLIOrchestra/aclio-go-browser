package session

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// The Mac's Colors panel, which an <input type="color"> opens in place of
// Windows' Color dialog (colorchooser.go) with Opts.MacColorPanel (the
// preset's VoiceOverMacColorPanel; off by default, when both readers keep
// the Windows dialog unchanged). On a Mac, Chrome shows AppKit's shared
// NSColorPanel (components/remote_cocoa/app_shim/color_panel_bridge.mm):
// showColorPanel seeds it with the input's colour (setColor:, a
// programmatic change its didChooseColor: skips), then [panel
// setShowsAlpha:NO], [panel setTarget:self], [panel
// setAction:@selector(didChooseColor:)] and [panel makeKeyAndOrderFront:nil].
// Every change the user makes calls didChooseColor:, which sends the colour,
// each part rounded to 0 to 255, at once (DidChooseColorInColorPanel): the
// input's value is set and input fires while the panel stays open (formPopupJS's
// pickColor). windowWillClose: ends the chooser (DidCloseColorPanel), and
// Blink fires change when the value changed (endColor); windowDidResignKey:
// closes the panel too, so focus going back to the page ends it. There is no
// OK and no Cancel: nothing is reverted. That much is high confidence.
//
// The panel is a jsDialog of kind colorChooserKind with jd.mac set, held in
// the dialog gate as the Windows dialog is: keys and typing go to it. It is
// "Colors", a window (colorPanelTitle, voWords["colorWindow"], jsVOTitle),
// as VoiceOver says it as it opens, then its focused control: the controls
// are those of AppKit's RGB Sliders mode, the Red, Green and Blue sliders (0
// to 255) and the "Hex Color #" field, focus starting on Red (its colour
// wheel, the other modes, the eyedropper and the swatches aren't
// simulated). Low confidence: the mode the panel opens in, the controls'
// names, their order and the first focus are AppKit UI strings and
// behaviour, and Apple prints no transcript of VoiceOver in the panel. Tab
// and Shift+Tab go round the controls; on a slider ArrowRight / ArrowUp
// raise it by 1 and ArrowLeft / ArrowDown lower it (NSSlider's keys, low
// confidence), both readers saying the new value; in the Hex Color # field
// (its text, six upper-case hex digits, selected as Tab reaches it) typing
// edits it, echoed as in a prompt's field (jsFieldKey), and Return, or
// focus leaving it, applies it (anything not six hex digits is put back).
// Each change gives the input its colour at once (applyColorLive), firing
// input. Escape or Command+W (low confidence: NSPanel's cancelOperation:
// and the window's Close) closes the panel, and a click in the page closes
// it before the click lands (windowDidResignKey:), firing change once if
// the colour changed; VoiceOver then speaks the page's focus again
// (voDescribeFocus), as after the Windows dialog.
//
// Page actions: the panel is non-modal on a Mac, but it is the key window,
// so the page gets no keys while it is open, and a click in the page makes
// the browser window key, which closes the panel. The session follows that:
// keys and typing go to the panel; a click, double click or mouse press on
// the page closes it first (colorPanelPageAction), then acts; every other
// page action (scrolling, hovering, filling, script, navigation, tabs,
// gestures) stays blocked until the panel closes, since on a Mac it would
// either close the panel first too or have no keyboard equivalent the
// simulation could follow faithfully.
//
// NVDA has no Mac version: with the mode on it hears the same panel and
// page in its own unchanged wording ("Colors", "dialog", "Red", "slider",
// "255", …), as with MacSelectKeys.

// AppKit's strings for its Colors panel in RGB Sliders mode, all in one
// place (low confidence: AppKit's English UI, no VoiceOver transcript).
const colorPanelHexLabel = "Hex Color #"

// colorPanelSliderLabels are the panel's sliders' names.
var colorPanelSliderLabels = [3]string{"Red", "Green", "Blue"}

// colorHex is the Colors panel's Hex Color # field, a jsControl of its own
// (its sliders are colorRed, colorGreen and colorBlue).
const colorHex = colorBlue + 1

// colorPanelControls are the Colors panel's simulated controls, in tab
// order.
var colorPanelControls = []jsControl{colorRed, colorGreen, colorBlue, colorHex}

// colorTextField reports whether jd's focused control is a Color dialog's
// text field: one of the Windows dialog's fields, or the Colors panel's Hex
// Color # field (its sliders take no text).
func colorTextField(jd *jsDialog) bool {
	if jd.kind != colorChooserKind {
		return false
	}
	if jd.mac {
		return jd.focus == colorHex
	}
	return colorField(jd.focus) >= 0
}

// colorPanelHexText is the Hex Color # field's text for the sliders' colour:
// six upper-case hex digits, no "#".
func colorPanelHexText(jd *jsDialog) string {
	return strings.ToUpper(strings.TrimPrefix(colorChooserHex(jd), "#"))
}

// colorPanelElement is the Colors panel's focused control as both readers
// see it: a slider, or the Hex Color # field (jsField while a key edits it),
// in the "Colors" window.
func colorPanelElement(jd *jsDialog) *preset.FocusedElement {
	str := func(s string) *string { return &s }
	dialog := []preset.ContextItem{{Role: "dialog", Name: colorPanelTitle}}
	if jd.focus == colorHex || jd.focus == jsField {
		fe := &preset.FocusedElement{Role: str("textbox"), Name: str(colorPanelHexLabel), Value: str(string(jd.text)), NodeID: 463, Context: dialog}
		fe.Editable = true
		return fe
	}
	i := max(colorField(jd.focus), 0) // the panel itself (jsOK, for its window) is Red's
	return &preset.FocusedElement{Role: str("slider"), Name: str(colorPanelSliderLabels[i]), Value: str(jd.colors[i]), NodeID: 460 + i, Context: dialog}
}

// colorPanelResult is what an action that opened the Colors panel reports.
func colorPanelResult(jd *jsDialog) string {
	return fmt.Sprintf("The colour input opened the Mac's Colors panel (AppKit's NSColorPanel, as Chrome on macOS shows it: red %s, green %s, blue %s, %s %s), which VoiceOver read as \"Colors\", \"window\", then its focused Red slider, and NVDA in its own words. It is open, and keys go to it until it closes. Tab goes round its Red, Green and Blue sliders (0 to 255: ArrowRight / ArrowUp raise the focused one by 1, ArrowLeft / ArrowDown lower it) and its %q field (six hex digits; Return applies them); these names are low confidence. There is no OK and no Cancel: each change gives the input its colour at once, firing input. Command+W or Escape closes the panel, and so does a click in the page; closing fires change if the colour changed. VO+ArrowRight / VO+ArrowLeft go over it.", jd.colors[0], jd.colors[1], jd.colors[2], colorPanelHexLabel, string(jd.text), colorPanelHexLabel)
}

// colorPanelFocus moves focus in the Colors panel to c, and NVDA speaks it
// (VoiceOver's sayJSDialogVO is the caller's). Leaving the Hex Color #
// field applies its text, as an NSTextField ends editing; reaching it
// selects its text, read as preselected text.
func colorPanelFocus(a *announcer, jd *jsDialog, c jsControl) {
	if jd.focus == colorHex && c != colorHex {
		colorPanelCommitHex(jd)
	}
	jd.focus = c
	if c != colorHex {
		sayJSDialogControl(a, jd)
		return
	}
	jsSelectAll(jd, false)
	jd.focus = jsField
	sayJSDialogControl(a, jd)
	jd.focus = c
}

// colorPanelCommitHex applies the Hex Color # field's text: six hex digits
// (a "#" before them allowed) set the sliders, the input to get the colour
// (jd.colorLive); anything else is put back. It reports whether it was a
// colour.
func colorPanelCommitHex(jd *jsDialog) bool {
	s := strings.TrimPrefix(strings.TrimSpace(string(jd.text)), "#")
	c, err := strconv.ParseUint(s, 16, 32)
	if err != nil || len(s) != 6 {
		jd.text = []rune(colorPanelHexText(jd))
		return false
	}
	old := colorChooserHex(jd)
	for i := range jd.colors {
		jd.colors[i] = strconv.Itoa(int(c >> (16 - 8*i) & 255))
	}
	jd.text = []rune(colorPanelHexText(jd))
	if hex := colorChooserHex(jd); hex != old {
		jd.colorLive = hex
	}
	return true
}

// colorPanelLiveNote says the colour input got a colour a focus change just
// applied (leaving the Hex Color # field), or nothing.
func colorPanelLiveNote(jd *jsDialog) string {
	if jd.colorLive == "" {
		return ""
	}
	return fmt.Sprintf(" The colour input got %s at once, firing input.", jd.colorLive)
}

// colorPanelClosed is what closing the Colors panel reports, after its key.
func colorPanelClosed(jd *jsDialog) string {
	if hex := colorChooserHex(jd); hex != jd.colorStart {
		return fmt.Sprintf(": the Colors panel closed, and the colour input fired change (its colour is %s, chosen while the panel was open).", hex)
	}
	return ": the Colors panel closed; the colour input kept its colour, so no change fired."
}

// isCloseWindowKey reports whether k is Command+W, a Mac's Close.
func isCloseWindowKey(k key) bool {
	return (k.cmd || k.meta) && !k.shift && !k.ctrl && !k.alt && !k.nvda && !k.vo && !k.fn && strings.EqualFold(k.base, "w")
}

// colorPanelKeyLocked handles k in the Colors panel jd with a.mu held (the
// report commands and NVDA's typing echo done): what to report back, and
// whether it closes the panel. A colour a key chooses is left in
// jd.colorLive for applyColorLive.
func colorPanelKeyLocked(a *announcer, jd *jsDialog, k key) (msg string, accept, closes bool) {
	bare := !k.ctrl && !k.alt && !k.nvda && !k.meta && !k.cmd && !k.vo && !k.fn
	switch {
	case bare && !k.shift && k.base == "Escape":
		return "Escape" + colorPanelClosed(jd), false, true
	case isCloseWindowKey(k):
		return "Command+W" + colorPanelClosed(jd), false, true
	case bare && k.base == "Tab":
		ctrls := colorPanelControls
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
		colorPanelFocus(a, jd, ctrls[i])
		sayJSDialogVO(a, jd)
		return "The Colors panel: focus moved." + colorPanelLiveNote(jd), false, false
	case jd.focus == colorHex && bare && !k.shift && k.base == "Enter":
		text := string(jd.text)
		if !colorPanelCommitHex(jd) {
			return fmt.Sprintf("The Colors panel: %q isn't six hex digits, so the %s field went back to %s and the colour stayed.", text, colorPanelHexLabel, string(jd.text)), false, false
		}
		jsSelectAll(jd, false)
		if jd.colorLive == "" {
			return fmt.Sprintf("The Colors panel: the colour is still %s.", colorChooserHex(jd)), false, false
		}
		return fmt.Sprintf("The Colors panel: the colour input got %s at once, firing input; the panel is still open.", jd.colorLive), false, false
	case colorField(jd.focus) >= 0 && bare && !k.shift && (k.base == "ArrowRight" || k.base == "ArrowUp" || k.base == "ArrowLeft" || k.base == "ArrowDown"):
		i := colorField(jd.focus)
		n, _ := strconv.Atoi(jd.colors[i])
		step := 1
		if k.base == "ArrowLeft" || k.base == "ArrowDown" {
			step = -1
		}
		m := min(max(n+step, 0), 255)
		if m == n {
			return fmt.Sprintf("The Colors panel's %s slider is at %d already: nothing changed.", colorPanelSliderLabels[i], n), false, false
		}
		jd.colors[i] = strconv.Itoa(m)
		jd.text = []rune(colorPanelHexText(jd))
		jd.colorLive = colorChooserHex(jd)
		// Both readers say the focused slider's new value.
		if modeOf(a.nvda) != action.NVDAModeSleep {
			sayNVDA(a, jd.colors[i])
		}
		sayVO(a, jd.colors[i])
		jd.last, jd.voLast = colorPanelElement(jd), jsDialogVOElement(jd)
		return fmt.Sprintf("The Colors panel's %s slider is %d: the colour input got %s at once, firing input; the panel is still open.", colorPanelSliderLabels[i], m, jd.colorLive), false, false
	case jd.focus == colorHex && (jsIsSelectAll(k) || (!k.nvda && !k.meta && !k.cmd && !k.vo)):
		jd.focus = jsField
		if jsIsSelectAll(k) {
			msg = jsSelectAllKey(a, jd, dialogWhat(jd))
		} else {
			msg = jsFieldKey(a, jd, k)
		}
		jd.focus = colorHex
		return msg, false, false
	case k.nvda || k.meta || k.cmd || k.ctrl || k.alt:
		return "The Colors panel is open: that key isn't simulated there, and it didn't reach the page.", false, false
	}
	return "The Colors panel: that key does nothing here, and it didn't reach the page.", false, false
}

// colorPanelVOSpace is VO+Space on control c of the Colors panel, with a.mu
// held: it focuses c (keyboard focus following VoiceOver's cursor) and
// reports what to do there.
func colorPanelVOSpace(a *announcer, jd *jsDialog, c jsControl) string {
	if jd.focus != c {
		colorPanelFocus(a, jd, c)
		sayJSDialogVO(a, jd)
	}
	if c == colorHex {
		return fmt.Sprintf("VoiceOver focused the Colors panel's %s field, its text selected: type six hex digits, then Return.", colorPanelHexLabel) + colorPanelLiveNote(jd)
	}
	return fmt.Sprintf("VoiceOver's cursor is on the Colors panel's %s slider, which has focus: ArrowRight / ArrowUp raise it, ArrowLeft / ArrowDown lower it.", colorPanelSliderLabels[max(colorField(c), 0)]) + colorPanelLiveNote(jd)
}

// applyColorLive gives the colour input the colour a key just chose in the
// Colors panel jd, at once, firing input (didChooseColor:): nothing when it
// chose none.
func applyColorLive(b *Browser, jd *jsDialog) error {
	if jd == nil || !jd.mac {
		return nil
	}
	a := b.announcer
	a.mu.Lock()
	v := jd.colorLive
	jd.colorLive = ""
	a.mu.Unlock()
	if v == "" {
		return nil
	}
	if _, err := b.active.Evaluate(`(v) => { const p = window[Symbol.for('aclio.formPopup')]; return p ? p.pickColor(v) : false; }`, v); err != nil {
		return fmt.Errorf("giving the colour input its colour: %w", err)
	}
	return nil
}

// colorPanelPageAction runs act, a page action, while the Colors panel jd
// is open: a click, double click or mouse press makes the browser window
// key, which closes the panel first (windowDidResignKey:, firing change if
// the colour changed), then acts on the page; anything else fails, the
// panel staying open.
func colorPanelPageAction(b *Browser, jd *jsDialog, act action.Action) (*string, error) {
	switch act.Data.(type) {
	case action.Click, action.DoubleClick, action.MouseDown:
	default:
		return nil, fmt.Errorf("the page's colour input opened the Mac's Colors panel, the key window, so %s can't act on the page: close it first (Command+W or Escape), or click in the page, which closes it", act.Type)
	}
	changed := colorChooserHex(jd) != jd.colorStart
	if err := closeColorChooser(b, jd, false); err != nil {
		return nil, err
	}
	msg := "The Colors panel closed as the click made the browser window key"
	if changed {
		msg += ", and the colour input fired change"
	}
	msg += "."
	r, err := performHeld(b, act)
	if err != nil {
		return nil, fmt.Errorf("%s Then: %w", msg, err)
	}
	if r != nil {
		msg += " " + *r
	}
	return &msg, nil
}

// colorPanelSeenFocus takes the page's focused element as it is now for the
// one both readers last heard, with a.mu held, as the Colors panel closes:
// the colour input's value changed while the panel was the key window, which
// neither reader heard as a change (VoiceOver's focus, and NVDA's, were in
// the panel); the page's focus, spoken again as the panel closes, carries
// the new value. Only when focus is still on the element last heard.
func colorPanelSeenFocus(a *announcer) {
	if a.cdp == nil || a.last == nil {
		return
	}
	id, _, _, err := deepFocus(a.cdp, reportGroup)
	if err != nil || id == "" {
		return
	}
	if now, err := focusedOf(a.cdp, id); err == nil && now != nil && now.NodeID == a.last.NodeID {
		a.last = now
	}
}

// colorPanelFocusStayed reports whether the page's queue, read as the Colors
// panel closed, left the readers' focus where it was (last, on the same
// element, perhaps read again with its new value) and said nothing past
// said: focus is then spoken again as after the Windows dialog.
func colorPanelFocusStayed(a *announcer, last *preset.FocusedElement, said int) bool {
	return last != nil && a.last != nil && a.last.NodeID == last.NodeID && len(a.said) == said
}
