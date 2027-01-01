package session

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/mxschmitt/playwright-go"
)

// Perform applies actions to b in order and reports the outcome of each.
// Every action is checked with action.Validate before it runs. It does not
// check what an agent was allowed to do: run preset.Check on each action
// first.
//
// The first failure stops the run: that action carries the Reason, and the
// ones after it stay Attempted=false. Failures are reported in the result,
// not as an error, so they can go straight back to the agent. After each
// action that touches the page, Perform waits for the page's load event and
// then ActionDelay (at least two animation frames), so the screen readers,
// the next action and the next Snapshot see a settled page.
func Perform(b *Browser, actions []action.Action) []action.Performed {
	performed := make([]action.Performed, len(actions))
	for i, a := range actions {
		performed[i].Action = a
	}
	if err := checkOpen(b); err != nil {
		if len(performed) > 0 {
			performed[0].Attempted = true
			setReason(&performed[0], err)
		}
		return performed
	}

	// What the screen reader said before this batch is heard first, in full;
	// then, after each action, what it set off, before the next action can
	// move on (and cut NVDA off, interrupt.go).
	processAnnouncements(b.announcer)
	startBatch(b.announcer)
	defer endBatch(b.announcer)
	// NVDA counts a press as repeated only when the same script runs again
	// within multiPressTimeout (scriptHandler.executeScript), half a second
	// by default: the agent's turns are seconds apart, so a key pressed in
	// an earlier batch isn't pressed again. VoiceOver's repeats are its own
	// (resetVORepeats) and stay as they were.
	resetRepeats(b)
	for i := range performed {
		p := &performed[i]
		p.Attempted = true

		if err := action.Validate(p.Action); err != nil {
			setReason(p, err)
			break
		}
		// A JavaScript dialog the action opens returns it at once, the page
		// frozen until the dialog closes: nothing waits on the page then
		// (see jsdialog.go).
		// The tabs the page opens during the action, and its window.close(),
		// change the active tab as in Chrome (see popups.go).
		opener := b.active
		startPopupWatch(b)
		result, err := performHeld(b, p.Action)
		if err != nil && b.active == opener && pageClosedItself(b, err) {
			err = nil // the page closed its own tab as the action ran
		}
		if err == nil && touchesPage(p.Type) && !dialogOpen(gateOf(b)) && !b.active.IsClosed() {
			err = waitForLoad(b)
			if err != nil && b.active == opener && pageClosedItself(b, err) {
				err = nil
			} else if err == nil && p.Type != action.TypeWait {
				settle(b, ActionDelay)
			}
		}
		if err == nil && !dialogOpen(gateOf(b)) {
			if msg := pageTabsChanged(b, p.Action, opener); msg != nil {
				if result != nil && *result != "" {
					joined := *result + " " + *msg
					msg = &joined
				}
				result = msg
			}
		}
		// A file chooser the action opened (Playwright's event comes a little
		// after the action's answer) is reported once NVDA spoke it (see
		// filechooser.go).
		if err == nil {
			if msg := fileChooserOpened(b); msg != nil {
				if result != nil && *result != "" {
					joined := *result + " " + *msg
					msg = &joined
				}
				result = msg
			}
		}
		// So is the Color dialog a colour input asked for (see colorchooser.go).
		if err == nil {
			if msg := colorChooserOpened(b); msg != nil {
				if result != nil && *result != "" {
					joined := *result + " " + *msg
					msg = &joined
				}
				result = msg
			}
		}
		// So is Chrome's print preview, asked for by the page's
		// window.print() or by Control+P (see printpreview.go).
		if err == nil {
			if msg := printPreviewOpened(b); msg != nil {
				if result != nil && *result != "" {
					joined := *result + " " + *msg
					msg = &joined
				}
				result = msg
			}
		}
		// A permission prompt the action opened has Chrome's keys now: say so
		// (see notifications.go).
		if err == nil {
			if msg := permPromptOpened(b); msg != nil {
				if result != nil && *result != "" {
					joined := *result + " " + *msg
					msg = &joined
				}
				result = msg
			}
		}
		// A notification alert that came during the action has VoiceOver's
		// cursor now: say so (see voalert.go).
		if err == nil {
			if msg := voAlertOpened(b); msg != nil {
				if result != nil && *result != "" {
					joined := *result + " " + *msg
					msg = &joined
				}
				result = msg
			}
		}
		// A download the action started, and Chrome's download bubble (see
		// downloads.go).
		if err == nil {
			if msg := downloadsReported(b); msg != nil {
				if result != nil && *result != "" {
					joined := *result + " " + *msg
					msg = &joined
				}
				result = msg
			}
		}
		processAnnouncements(b.announcer)
		// Announcements VoiceOver dropped, speaking (see interrupt.go's
		// voDrop): nothing signals the drop, so the result says so.
		if err == nil {
			if msg := voDroppedReported(b); msg != nil {
				if result != nil && *result != "" {
					joined := *result + " " + *msg
					msg = &joined
				}
				result = msg
			}
		}
		// NVDA's content recognition result, automatically refreshed,
		// recognised again as the action's time goes by (see recog.go).
		recogAutoRefresh(b.announcer)
		if p.Type == action.TypeWait {
			startBatch(b.announcer) // time to finish speaking
		}
		if err != nil {
			setReason(p, err)
			break
		}
		p.Succeeded = true
		p.Result = result
	}
	return performed
}

func setReason(p *action.Performed, err error) {
	msg := err.Error()
	p.Reason = &msg
}

// touchesPage reports whether t acts on the page, so Perform should wait for
// it to settle afterwards. The artifact actions only touch the disk
// (screenshot reads the page but doesn't change it).
func touchesPage(t action.Type) bool {
	if t == action.TypeNVDAChangeMode {
		return false // only the simulated screen reader changes
	}
	return !action.IsArtifact(t)
}

// ActionDelay is how long Perform gives the page after each action that
// touches it (except wait, which is a pause already) before the screen
// readers announce what happened and the next action runs. A person can't
// press Tab twice within a frame; without the pause, keys sent back to back
// can arrive before the page has reacted to the last one (e.g. a focus guard
// that passes focus on in the next animation frame). Set it to 0 to send
// actions back to back; raise it for slow apps.
var ActionDelay = 150 * time.Millisecond

// settle waits until at least two animation frames have run in the active
// page and d has passed since it was called. The frame wait is cut short
// after d, and failing to run it (a page mid-navigation) only leaves the
// plain pause.
func settle(b *Browser, d time.Duration) {
	if d <= 0 {
		return
	}
	start := time.Now()
	_, _ = b.active.Evaluate(`(ms) => Promise.race([
  new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r))),
  new Promise((r) => setTimeout(r, ms)),
])`, d.Milliseconds())
	if rest := d - time.Since(start); rest > 0 {
		time.Sleep(rest)
	}
}

// waitForLoad waits for the "load" event. Not "networkidle": apps with
// analytics or websockets never go network-idle, so that wait would time out.
// On an in-page (SPA) update without navigation it returns at once.
func waitForLoad(b *Browser) error {
	if err := b.active.WaitForLoadState(playwright.PageWaitForLoadStateOptions{
		State: playwright.LoadStateLoad,
	}); err != nil {
		return fmt.Errorf("waiting for page load: %w", err)
	}
	return nil
}

// perform runs one validated action. A non-nil string is data returned to the
// agent in Performed.Result.
func perform(b *Browser, a action.Action) (*string, error) {
	page := b.active
	mouse := page.Mouse()
	keyboard := page.Keyboard()
	press, isPress := a.Data.(action.Press)
	if isPress {
		// With Caps Lock one of VoiceOver's modifier keys, CapsLock+<key>
		// is VO+<key> from here on (see vokeyannounce.go).
		if k := capsLockAsVO(b, press.Key); k != press.Key {
			press.Key = k
			a.Data = press
		}
	}
	if !isPress || !loneCapsLock(press.Key) {
		b.voCapsPresses = 0 // another action came between VoiceOver's Caps Lock presses
	}
	if !isPress {
		resetRepeats(b) // a repeated press is the same key with nothing else between
	}
	if !isPress || !parseKey(press.Key).vo {
		resetVORepeats(b) // likewise VoiceOver's (VO-W-W)
	}
	// Another action lets go of VO-Command-Shift (vospeech.go); a press does in
	// voiceOverKey, which knows the key VoiceOver takes.
	if !isPress {
		voSpeechAction(b)
	}
	tabKey := isPress && parseKey(press.Key).base == "Tab"
	tabOff := tabKey && tabLeavesPage(b, parseKey(press.Key).shift)
	noteTabKey(b, tabKey, tabOff) // VoiceOver's Tab auto-interact, and Tab off the page's end (vonav.go)
	// Focus moving into the page or to another tab leaves Chrome's address bar
	// (see omnibox.go).
	if leavesOmnibox(a.Data) {
		leaveOmnibox(b, false)
	}
	// A mouse press in Chrome's window closes its download bubble shown
	// without focus (see downloads.go).
	if pressesMouse(a.Data) {
		closeInactiveDownloadBubble(b)
	}

	switch d := a.Data.(type) {
	case action.Click:
		if d.Target.Selector != nil {
			return nil, page.Locator(*d.Target.Selector).Click()
		}
		return nil, mouse.Click(d.Target.Point.X, d.Target.Point.Y)
	case action.DoubleClick:
		if d.Target.Selector != nil {
			return nil, page.Locator(*d.Target.Selector).Dblclick()
		}
		return nil, mouse.Dblclick(d.Target.Point.X, d.Target.Point.Y)
	case action.Hover:
		return nil, hoverTo(b, page, d.Target) // NVDA's mouse tracking hears it (see mouse.go)
	case action.MouseDown:
		if d.Target != nil {
			if err := moveTo(page, *d.Target); err != nil {
				return nil, err
			}
		}
		return nil, mouse.Down()
	case action.MouseUp:
		if d.Target != nil {
			if err := moveTo(page, *d.Target); err != nil {
				return nil, err
			}
		}
		return nil, mouse.Up()
	case action.Scroll:
		return nil, mouse.Wheel(d.DeltaX, d.DeltaY)
	case action.Typing:
		if d.Target != nil {
			if err := focus(page, *d.Target); err != nil {
				return nil, err
			}
			// Focusing a field in browse mode switches NVDA to focus mode
			// before the first key.
			processAnnouncements(b.announcer)
		}
		if len(d.Composition) > 0 {
			return composeText(b, d) // through an input method (ime.go)
		}
		text := d.Text
		if voChromeMenuOpen(b) {
			// Chrome's menu VO+Shift+M opened takes the typing (type-select,
			// chromeui.go), until it closes; the rest goes on as usual.
			rest, result, err := typeIntoVOChromeMenu(b, text)
			if err != nil || rest == "" {
				return result, err
			}
			text = rest
		}
		if voMenuOpen(b) {
			// VoiceOver's rotor or Item Chooser takes the typing, until
			// it closes; the rest goes on as usual.
			rest, result, err := typeThroughVoiceOver(b, text)
			if err != nil || rest == "" {
				return result, err
			}
			text = rest
		}
		if voTakesTyping(b) {
			return typeThroughVoiceOverKeys(b, text) // VoiceOver's Find or label field, or single-key Quick Nav
		}
		// NVDA's key latched by Sticky Keys: NVDA gets the characters as
		// keys with it (NVDA+t) while it lasts (see stickykeys.go).
		rest, stickyResult, pressedSticky, err := typeSticky(b, text, func(ch string) (*string, error) {
			return perform(b, action.Action{Data: action.Press{Key: ch}})
		})
		if pressedSticky && (err != nil || rest == "") {
			return stickyResult, err
		}
		text = rest
		if chromeTakesKeys(b) {
			// Chrome's address bar, find bar or context menu has the keys
			// (omnibox.go, chromeui.go).
			return typeIntoOmnibox(b, a.Type, text)
		}
		if !nvdaTakesKeys(b) {
			return nil, typeInField(b, text)
		}
		return typeThroughNVDA(b, text)
	case action.Fill:
		if d.Target.Selector != nil {
			return nil, page.Locator(*d.Target.Selector).Fill(d.Value)
		}
		el, err := elementAt(page, *d.Target.Point)
		if err != nil {
			return nil, err
		}
		return nil, el.Fill(d.Value)
	case action.Press:
		// NVDA's braille display's keys ("braille:scrollForward",
		// "braille:routing3", "braille:dots1+2"): no keyboard key, so
		// neither VoiceOver nor the page gets them (see nvdabraillekeys.go).
		if handled, result, err := nvdaBrailleKey(b, d.Key); handled {
			return result, err
		}
		// Caps Lock alone, VoiceOver's modifier key: nothing, but every
		// second press in a row, which toggles Caps Lock as below (see
		// vokeyannounce.go).
		if kept, result := voCapsLockAlone(b, d.Key); kept {
			return result, nil
		}
		// Chrome's context menu VO+Shift+M opened (the Mac's) has every key:
		// it reaches neither VoiceOver's other commands, NVDA nor the page
		// (see chromeui.go). A braille chord (Braille Keyboard Input,
		// vobraille.go) is the key it stands for there.
		if handled, result, err := voBrailleChromeMenuKey(b, d.Key, typingTimed); handled {
			return result, err
		}
		if handled, result, err := voChromeMenuKey(b, d.Key, typingTimed); handled {
			return result, err
		}
		// Chrome's permission prompt, with focus, has every VO key: VoiceOver
		// reads it as a dialog, and none reaches the page (see
		// notifications.go).
		if handled, result, err := permPromptVOFirst(b, d.Key); handled {
			return result, err
		}
		// So has Chrome's download bubble (see downloads.go).
		if handled, result, err := downloadBubbleVOFirst(b, d.Key); handled {
			return result, err
		}
		// A VO key VoiceOver lets through (after VO-Tab, or with no screen
		// reader listening) reaches the page as the keys it is.
		if pass, result, ok := voPassKey(b, d.Key); ok {
			return result, keyboard.Press(optionAsAlt(commandAsMeta(pass)))
		}
		// VoiceOver's keys first (VO+…, every key while its menus, Find
		// or label field are open, and its Quick Nav while on): what it takes reaches
		// neither NVDA nor the page, and NVDA doesn't hear it (see
		// voiceover.go, and hints.go for VO+Shift+N and VO+Shift+H).
		if handled, result, err := voiceOverKey(b, d.Key); handled {
			return result, err
		}
		// CapsLock+ with Caps Lock no NVDA key (NVDA's default) nor
		// VoiceOver's (which made it VO+ above): Caps Lock pressed, then the
		// key (see togglekeys.go).
		if rest, ok := splitCapsLock(d.Key); ok && !capsLockNVDAKey(b) {
			if _, err := perform(b, action.Action{Data: action.Press{Key: "CapsLock"}}); err != nil {
				return nil, err
			}
			return perform(b, action.Action{Data: action.Press{Key: rest}})
		}
		// So are Insert+ and Numpad0+ with that key no NVDA key
		// (NVDASettings' InsertNVDAKey, NumpadInsertNVDAKey; Numpad0 with
		// Num Lock on is no Insert); Numpad0+ with the numpad's Insert one
		// is NVDA+ (see nvdaModifierKey).
		if first, rest, ok := splitPlainModifier(b, d.Key); ok {
			if _, err := perform(b, action.Action{Data: action.Press{Key: first}}); err != nil {
				return nil, err
			}
			return perform(b, action.Action{Data: action.Press{Key: rest}})
		}
		d.Key = numpadInsertAsNVDA(b, d.Key)
		// Windows Sticky Keys on, NVDA latches its key: the NVDA key alone
		// latches, locks or releases it (its lock and release presses go no
		// further), and a key after it is an NVDA+ gesture, "t" NVDA+t (see
		// stickykeys.go). VoiceOver still hears the key as pressed.
		heard := d.Key
		nvdaGets, stickyResult, swallowed := stickyKeysPress(b, d.Key)
		if swallowed {
			return stickyResult, nil
		}
		d.Key = nvdaGets
		cutOffForStickyKey(b, heard, d.Key)
		// With NVDA exited, no NVDA keeps its key either (nvdaexit.go).
		passing := NVDAMode(b) == action.NVDAModeOneKeyPass || NVDAExited(b)
		// NVDA hears the Mac's Command as the Windows key it stands for.
		handled, result, err := nvdaKey(b, commandAsMeta(d.Key))
		if handled {
			return result, err
		}
		// A key NVDA doesn't keep reaches the page without the NVDA key,
		// which NVDA keeps (an unbound NVDA+ key, or one pressed in sleep
		// mode), but when NVDA passes the whole key through (NVDA+F2).
		key := d.Key
		echoKey := key
		pressed := ""
		if b.announcer != nil && !passing {
			// The NVDA key alone, pressed twice: Insert (insertForNVDAKey).
			// Num Lock turns a written numpad key into its digit, but not
			// the NVDA key passed on (VK_INSERT, never a digit).
			written := withoutNVDAKey(key)
			key = insertForNVDAKey(b.nvda, written)
			echoKey = key
			if key == "Numpad0" && written != "Numpad0" {
				// The NVDA key passed on is never echoed as a digit.
				echoKey = "Insert"
			}
			pressed = insertForNVDAKey(b.nvda, numLockPress(b, capsLockPress(b, withoutNVDAKey(d.Key))))
		} else if passing {
			// Windows gets Insert+h, but NVDA's keyboardHandler still
			// echoes the typed "h" (ToUnicodeEx in its finally block).
			echoKey = withoutNVDAKey(key)
			key = insertForNVDAKey(b.nvda, key)
			pressed = insertForNVDAKey(b.nvda, numLockPress(b, capsLockPress(b, d.Key)))
		}
		// result: e.g. NVDA passed it through. In an editable field NVDA
		// speaks for the key (see editing.go). Caps Lock on, a letter key
		// types its other case; Num Lock on, a numpad key its digit (see
		// togglekeys.go).
		if pressed == "" {
			pressed = numLockPress(b, capsLockPress(b, key))
		}
		// Chrome's own keys (back, forward, reload, the tab keys), which
		// NVDA lets through to Chrome (see browserkeys.go), the Mac's
		// Command keys too, pressed on the page as Meta.
		pressed, echoKey = commandAsMeta(pressed), commandAsMeta(echoKey)
		// Chrome's open context menu has every key, its accelerators
		// included (see chromeui.go).
		if chromeMenuOpen(b) {
			return chromeMenuKey(b, echoKey, result)
		}
		// So has Chrome's permission prompt, with focus: F6 and Shift+F6
		// go round the panes from it (see notifications.go).
		if permPromptFocused(b.nvda) {
			return permPromptKey(b, echoKey, result)
		}
		// So has Chrome's download bubble, with focus; without, Alt+Shift+A
		// focuses it, not reaching the page (the Mac's Command+Shift+Option+A
		// goes to the page first: pressBrowserKey), and Escape closes it, going
		// on to the page (see downloads.go).
		if downloadBubbleFocused(b.nvda) {
			return downloadBubbleKey(b, echoKey, result)
		}
		if downloadBubbleInactive(b.nvda) {
			if isFocusInactivePopupKey(echoKey) {
				msg := focusDownloadBubblePane(b, "Alt+Shift+A")
				if result != nil {
					msg = *result + " " + msg
				}
				return &msg, nil
			}
		}
		// So has Chrome's toolbar, one of its buttons focused (F10, Alt,
		// Shift+Alt+T: see chromeui.go).
		if toolbarFocused(b.nvda) {
			return toolbarKey(b, pressed, echoKey, result)
		}
		if parseKey(echoKey).base == "Escape" {
			closeInactiveDownloadBubble(b)
		}
		if c, ok := browserKey(pressed); ok {
			return pressBrowserKey(b, c, pressed, echoKey, result)
		}
		// Chrome's address bar or find bar, focused, has the other keys (see
		// omnibox.go, chromeui.go).
		if findBarFocused(b) {
			return findBarKey(b, echoKey, result)
		}
		if omniboxFocused(b) {
			return omniboxKey(b, echoKey, result)
		}
		// Enter on a date or time input's picker button opens its picker (see
		// formpopup.go).
		armPickerButton(b, echoKey)
		return result, pressInField(b, echoKey, func() error { return pressOnPage(page, pressed) })
	case action.Wait:
		page.WaitForTimeout(float64(d.Milliseconds))
		return nil, nil
	case action.GoTo:
		target, err := resolveGoTo(page.URL(), d.URL)
		if err != nil {
			return nil, err
		}
		_, err = page.Goto(target)
		return nil, err
	case action.TabOpen:
		return nil, openTab(b)
	case action.TabSwitch:
		return nil, switchTab(b, d.Index)
	case action.TabClose:
		return nil, closeTab(b, d.Index)
	case action.Javascript:
		return evaluate(page, d.Code)
	case action.Screenshot:
		png, err := screenshot(page, d)
		if err != nil {
			return nil, err
		}
		return nil, createArtifact(b.artifactsDir, action.ScreenshotFileName(d), png)
	case action.CreateArtifact:
		return nil, createArtifact(b.artifactsDir, d.Name, []byte(d.Content))
	case action.ReadArtifact:
		content, err := readArtifact(b.artifactsDir, d.Name)
		if err != nil {
			return nil, err
		}
		return &content, nil
	case action.NVDAChangeMode:
		return nil, changeNVDAMode(b, d.Mode)
	case action.VOGesture:
		if d.Modifier != "" {
			return voiceOverUserGesture(b, d.Gesture, d.Modifier) // a User command set's (vocommands.go)
		}
		return voiceOverGesture(b, d.Gesture) // VoiceOver's alone, as a VO key (votrackpad.go)
	case action.NVDATouch:
		return nvdaTouchGesture(b, d.Gesture, d.Point, d.Edge) // NVDA's alone, its touch screen (nvdatouch.go)
	case action.ListArtifacts:
		names, err := listArtifacts(b.artifactsDir)
		if err != nil {
			return nil, err
		}
		return &names, nil
	default:
		return nil, fmt.Errorf("unsupported action data %T", a.Data)
	}
}

// moveTo puts the pointer over target: hovering a selector, or moving to a
// point.
func moveTo(page playwright.Page, t action.Target) error {
	if t.Selector != nil {
		return page.Locator(*t.Selector).Hover()
	}
	return page.Mouse().Move(t.Point.X, t.Point.Y)
}

// focus gives target keyboard focus: focusing a selector, or clicking a point
// (the only way to focus whatever sits there).
func focus(page playwright.Page, t action.Target) error {
	if t.Selector != nil {
		return page.Locator(*t.Selector).Focus()
	}
	return page.Mouse().Click(t.Point.X, t.Point.Y)
}

// elementAt is the element a click at p would hit.
func elementAt(page playwright.Page, p action.Point) (playwright.ElementHandle, error) {
	handle, err := page.EvaluateHandle("([x, y]) => document.elementFromPoint(x, y)", []any{p.X, p.Y})
	if err != nil {
		return nil, fmt.Errorf("finding the element at (%v, %v): %w", p.X, p.Y, err)
	}
	el := handle.AsElement()
	if el == nil {
		return nil, fmt.Errorf("no element at (%v, %v); the point may be outside the viewport", p.X, p.Y)
	}
	return el, nil
}

// screenshot captures the PNG a Screenshot action asks for: one element, the
// whole page, or the viewport.
func screenshot(page playwright.Page, s action.Screenshot) ([]byte, error) {
	switch {
	case s.Target != nil && s.Target.Selector != nil:
		return page.Locator(*s.Target.Selector).Screenshot()
	case s.Target != nil:
		el, err := elementAt(page, *s.Target.Point)
		if err != nil {
			return nil, err
		}
		return el.Screenshot()
	default:
		return page.Screenshot(playwright.PageScreenshotOptions{FullPage: playwright.Bool(s.FullPage)})
	}
}

// maxScriptResult caps the JSON returned from a javascript action.
const maxScriptResult = 64 << 10

// evaluate runs code in the page and returns its result as JSON (nil when the
// script returns nothing), truncated to maxScriptResult.
func evaluate(page playwright.Page, code string) (*string, error) {
	v, err := page.Evaluate(code)
	if err != nil {
		return nil, err
	}
	if v == nil {
		return nil, nil
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, errors.New("the script's result can't be returned as JSON")
	}
	s := string(raw)
	if len(s) > maxScriptResult {
		s = s[:maxScriptResult] + "…(truncated)"
	}
	return &s, nil
}

// changeNVDAMode is nvdaChangeMode: it cancels speech as the keys that change
// the mode (NVDA+Space) would, then sets the mode. It isn't a key NVDA passes
// on to the page, so it ends one-key pass-through first, which would
// otherwise keep the cancel from happening.
func changeNVDAMode(b *Browser, m action.NVDAMode) error {
	endOneKeyPass(b)
	cutOffForKey(b, "NVDA+Space")
	return setNVDAMode(b, m)
}

// endOneKeyPass ends one-key pass-through, under the announcer's lock as the
// other writers of the NVDA state hold it. The lock is released on return,
// before the callers' cut-off and mode change take it themselves.
func endOneKeyPass(b *Browser) {
	st := nvdaOf(b)
	if a := b.announcer; a != nil {
		a.mu.Lock()
		defer a.mu.Unlock()
	}
	if modeOf(st) == action.NVDAModeOneKeyPass {
		passThroughDone(st)
	}
}
