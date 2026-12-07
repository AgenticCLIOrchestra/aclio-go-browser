package session

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
	"github.com/mxschmitt/playwright-go"
)

// The page's JavaScript dialogs (alert, confirm, prompt, beforeunload), as
// Chrome shows them on Windows: a tab-modal dialog (views) of its own,
// titled "<site> says" ("Leave site?" for beforeunload), with its message as
// static text, an OK button (Leave for beforeunload), a Cancel button for
// all but alert, and for prompt a text field before them holding the default
// value, selected. Focus starts on the field in a prompt, on OK otherwise;
// Tab and Shift+Tab go round the field and the buttons in that order.
//
// Chrome's views UI reaches NVDA through AXPlatformNodeWin as IAccessible:
// the dialog is ROLE_SYSTEM_DIALOG, which NVDA gives its Dialog behaviour
// (NVDAObjects/IAccessible/__init__.py's _staticMap, (None,
// ROLE_SYSTEM_DIALOG): "Dialog"), so as focus lands in it NVDA says the
// dialog as a focus ancestor, its name, "dialog" and its text as its
// description (behaviors.Dialog.getDialogText: the static text among its
// children, looking into panes and groupings), then the focused control:
// "<site> says  dialog  Saved", "OK  button", as for NVDA's own message boxes
// (see find.go's sayNotFound). Keys go to the dialog while it is open:
// Enter or Space press the focused button (Enter in the field presses OK,
// the default button), Escape is Cancel (alert's OK); typing in a prompt's
// field is echoed as NVDA echoes typing. Closing it, NVDA speaks the page's
// focus again, as when its own dialogs close (returnToDocument).
//
// The page is frozen while the dialog is open: its script waits for the
// answer, so nothing reads the page then (every CDP call through the
// announcer's session, and every key or click NVDA sends, returns
// errDialogOpen at once, see dialogGate), and the action that opened it
// returns, reporting it, rather than waiting. Playwright's handler only
// records the dialog and lets the announcer speak it. Without a screen
// reader (no StartAnnouncing) no handler is registered and Playwright
// dismisses every dialog itself, as before (accepting beforeunload).
//
// VoiceOver, on while NVDA is in focus mode (voiceOverOn), meets the same
// dialog on macOS: Chrome draws it with views there too, and
// ax_platform_node_cocoa.mm hands it to VoiceOver. VoiceOver Utility ›
// Verbosity › Announcements' "Automatically speak text in dialog boxes"
// ("Hear labels and other text in dialogs"; taken as on by default: low
// confidence) has it say, as the dialog opens, its title, its role word
// (voWords["jsDialog"]) and its message, then the focused control as its
// focus speech words it (name, then role: "OK", "button"; for prompt() the
// field, named with the message, "Name?", "Ann", "edit text"). Apple prints
// no words, so the order is of medium confidence. Tab and Shift+Tab are
// spoken as any focus change; typing in a prompt is echoed as VoiceOver's
// typing echo has it (voiceover_editing.go). The VoiceOver cursor goes over
// the title, the message and the controls with VO+ArrowRight / VO+ArrowLeft
// (keyboard focus following it onto a control, the focus change heard by
// both readers, as on the page), and VO+Space presses the button it is on.
// Closing, VoiceOver speaks the page's focus again, as NVDA does. The
// page's reaction once the dialog closes is heard by both, as any page
// change is. "When system dialogs are displayed" (a tone every 30 seconds)
// isn't simulated: the dialog is the tab's own, not a system dialog.

// Chrome's strings for its JavaScript dialogs, all in one place. They come
// from Chromium's resource strings (components/javascript_dialogs_strings.grdp
// and ui/strings), which the chromium reference doesn't hold, so the
// confidence in them is medium: IDS_JAVASCRIPT_MESSAGEBOX_TITLE ("%s says",
// with the page's host, or "This page says" when it has none),
// IDS_BEFOREUNLOAD_MESSAGEBOX_TITLE and its message and Leave button (a
// reload's "Reload site?" / "Reload" variant isn't told apart: Playwright
// doesn't say), IDS_APP_OK and IDS_APP_CANCEL. The prompt's field is named
// with the message, as Chrome's MessageBoxView names its prompt field, which
// hides the message itself from assistive technology (SetIsLeaf): a prompt's
// dialog has no text, and NVDA says the message once, as the field's name.
const (
	jsDialogTitle             = "%s says"
	jsDialogTitleNoHost       = "This page says"
	jsBeforeUnloadTitle       = "Leave site?"
	jsBeforeUnloadMessage     = "Changes you made may not be saved."
	jsBeforeUnloadLeaveButton = "Leave"
	jsDialogOKButton          = "OK"
	jsDialogCancelButton      = "Cancel"
)

// errDialogOpen is what a page call returns while a JavaScript dialog is
// open, or when one opens while it waits.
var errDialogOpen = errors.New("a JavaScript dialog is open")

// dialogWait bounds how long the simulation waits for the announcer, or for
// the action that opened a dialog, before going on without it.
const dialogWait = 10 * time.Second

// dialogGate holds the active tab's JavaScript dialog while it is open.
type dialogGate struct {
	mu     sync.Mutex
	page   playwright.Page   // the active tab, whose dialogs are held
	dialog playwright.Dialog // the open dialog, nil for none
	opened chan struct{}     // closed when a dialog opens; a new one after it closes
	shown  chan struct{}     // closed once NVDA has spoken the open dialog (or it was let go)
	// pending is closed once the action that opened the dialog has returned
	// (it waits for the dialog's answer); nil for none.
	pending chan struct{}
}

func newDialogGate() *dialogGate {
	return &dialogGate{opened: make(chan struct{})}
}

// dialogOpen reports whether a dialog is open.
func dialogOpen(g *dialogGate) bool {
	if g == nil {
		return false
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.dialog != nil
}

// setDialogPage makes p the tab whose dialogs are held.
func setDialogPage(g *dialogGate, p playwright.Page) {
	if g == nil {
		return
	}
	g.mu.Lock()
	g.page = p
	g.mu.Unlock()
}

// releaseDialog forgets the open dialog, once it is answered, and returns the
// action that opened it (nil for none).
func releaseDialog(g *dialogGate) chan struct{} {
	g.mu.Lock()
	defer g.mu.Unlock()
	pending := g.pending
	g.dialog, g.pending, g.shown = nil, nil, nil
	g.opened = make(chan struct{})
	return pending
}

// gateCall runs f, a call on the page, unless a dialog is open; when one
// opens while f waits (the page's script blocked on it), it returns
// errDialogOpen at once, f left to finish once the dialog is answered.
func gateCall[T any](g *dialogGate, f func() (T, error)) (T, error) {
	var zero T
	if g == nil {
		return f()
	}
	g.mu.Lock()
	open, opened := g.dialog != nil, g.opened
	g.mu.Unlock()
	if open {
		return zero, errDialogOpen
	}
	type result struct {
		v   T
		err error
	}
	done := make(chan result, 1)
	go func() {
		v, err := f()
		done <- result{v, err}
	}()
	select {
	case r := <-done:
		return r.v, r.err
	case <-opened:
		return zero, errDialogOpen
	}
}

// gateRun is gateCall for a call with no result.
func gateRun(g *dialogGate, f func() error) error {
	_, err := gateCall(g, func() (struct{}, error) { return struct{}{}, f() })
	return err
}

// gatedCDP is the announcer's CDP session, through its dialog gate.
type gatedCDP struct {
	playwright.CDPSession
	gate *dialogGate
}

func (s gatedCDP) Send(method string, params map[string]any) (any, error) {
	return gateCall(s.gate, func() (any, error) { return s.CDPSession.Send(method, params) })
}

// gateOf is b's dialog gate, nil when b doesn't announce.
func gateOf(b *Browser) *dialogGate {
	if b == nil || b.announcer == nil {
		return nil
	}
	return b.announcer.gate
}

// letGo answers d as Playwright does with no handler: beforeunload is
// accepted, the others dismissed.
func letGo(d playwright.Dialog) {
	if d.Type() == "beforeunload" {
		_ = d.Accept()
		return
	}
	_ = d.Dismiss()
}

// lockWithin locks mu, giving up after d.
func lockWithin(mu *sync.Mutex, d time.Duration) bool {
	deadline := time.Now().Add(d)
	for !mu.TryLock() {
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(5 * time.Millisecond)
	}
	return true
}

// holdDialog is the Playwright dialog handler, on Playwright's own
// goroutine: a dialog of the active tab is held open and NVDA speaks it, as
// soon as the announcer is free (what was reading the page gives up at once,
// see gateCall). Another tab's is let go, as before.
func holdDialog(a *announcer, d playwright.Dialog) {
	g := a.gate
	g.mu.Lock()
	if g.page == nil || d.Page() != g.page || g.dialog != nil {
		g.mu.Unlock()
		letGo(d)
		return
	}
	shown := make(chan struct{})
	g.dialog, g.shown = d, shown
	close(g.opened)
	g.mu.Unlock()
	defer close(shown)
	if !lockWithin(&a.mu, dialogWait) {
		releaseDialog(g)
		letGo(d)
		return
	}
	defer a.mu.Unlock()
	openJSDialog(a, d)
}

// The JavaScript dialog's controls.
type jsControl int

const (
	jsField jsControl = iota // prompt's text field
	jsOK
	jsCancel
)

// jsDialog is the open JavaScript dialog, as NVDA's state.
type jsDialog struct {
	d        playwright.Dialog
	kind     string // "alert", "confirm", "prompt" or "beforeunload"
	title    string
	message  string
	text     []rune // prompt's field
	selected bool   // the field's text is all selected (typing replaces it)
	focus    jsControl
	last     *preset.FocusedElement // the control NVDA spoke last, nil before any
	// voLast is the control VoiceOver spoke last as focus, nil before any;
	// voCursor is the VoiceOver cursor's item (an index into jsVOItems).
	voLast   *preset.FocusedElement
	voCursor int
}

// jsDialogTitleFor is Chrome's title for a dialog from the page at pageURL:
// "<host> says" for a page with a host (its default port left out, as
// Chrome's FormatOriginForSecurityDisplay does), else "This page says".
func jsDialogTitleFor(pageURL string) string {
	u, err := url.Parse(pageURL)
	if err != nil || u.Hostname() == "" {
		return jsDialogTitleNoHost
	}
	host := u.Host
	if (u.Scheme == "http" && u.Port() == "80") || (u.Scheme == "https" && u.Port() == "443") {
		host = u.Hostname()
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		host = u.Scheme + "://" + host
	}
	return fmt.Sprintf(jsDialogTitle, host)
}

// newJSDialog is d as Chrome shows it, from the page at pageURL.
func newJSDialog(d playwright.Dialog, pageURL string) *jsDialog {
	jd := &jsDialog{d: d, kind: d.Type(), title: jsDialogTitleFor(pageURL), message: d.Message(), focus: jsOK}
	switch jd.kind {
	case "beforeunload":
		jd.title, jd.message = jsBeforeUnloadTitle, jsBeforeUnloadMessage
	case "prompt":
		jd.text = []rune(d.DefaultValue())
		jd.selected = len(jd.text) > 0
		jd.focus = jsField
	}
	return jd
}

// jsDialogControls are jd's controls in tab order.
func jsDialogControls(jd *jsDialog) []jsControl {
	switch jd.kind {
	case "alert":
		return []jsControl{jsOK}
	case "prompt":
		return []jsControl{jsField, jsOK, jsCancel}
	}
	return []jsControl{jsOK, jsCancel}
}

// jsDialogElement is jd's focused control as NVDA sees it: inside the
// dialog, its text the dialog's description.
func jsDialogElement(jd *jsDialog) *preset.FocusedElement {
	str := func(s string) *string { return &s }
	dialog := []preset.ContextItem{{Role: "dialog", Name: jd.title, Description: jd.message}}
	if jd.kind == "prompt" {
		// Chrome's MessageBoxView hides the message from assistive technology
		// in a prompt (the field is named with it instead): no dialog text.
		dialog[0].Description = ""
	}
	switch jd.focus {
	case jsField:
		fe := &preset.FocusedElement{Role: str("textbox"), Name: str(jd.message), Value: str(string(jd.text)), NodeID: 420, Context: dialog}
		fe.Editable = true
		return fe
	case jsOK:
		name := jsDialogOKButton
		if jd.kind == "beforeunload" {
			name = jsBeforeUnloadLeaveButton
		}
		return &preset.FocusedElement{Role: str("button"), Name: str(name), NodeID: 421, Context: dialog}
	}
	return &preset.FocusedElement{Role: str("button"), Name: str(jsDialogCancelButton), NodeID: 422, Context: dialog}
}

// sayJSDialogControl says jd's focused control, as NVDA speaks a focus
// change since the control it spoke last (the dialog itself first, as focus
// enters it). The field gaining focus with its text selected is read
// "selected <text>" (getPreselectedTextSpeech), as in NVDA's Find dialog.
// Asleep, NVDA says nothing.
func sayJSDialogControl(a *announcer, jd *jsDialog) {
	cur := jsDialogElement(jd)
	defer func() { jd.last = cur }()
	if modeOf(a.nvda) == action.NVDAModeSleep {
		return
	}
	spoken := cur
	if jd.focus == jsField && jd.selected && (jd.last == nil || jd.last.NodeID != cur.NodeID) {
		c := *cur
		c.Value = nil
		spoken = &c
	}
	loc := localeOf(a)
	items := preset.AnnounceNVDA(loc, settingsOf(a), spoken, jd.last)
	if spoken != cur {
		if i := len(items) - 1; i >= 0 && items[i] == nvdalocale.T(loc, "", "blank") {
			items = items[:i] // there is text: it's said selected
		}
		items = append(items, nvdalocale.TF(loc, "", "selected %s", string(jd.text)))
	}
	sayNVDA(a, items...)
}

// jsVOItem is one of the items the VoiceOver cursor stops on in a
// JavaScript dialog: a text (its title or message) or a control.
type jsVOItem struct {
	text    string
	control jsControl
	isText  bool
}

// jsVOItems are the items of jd the VoiceOver cursor goes over, in order:
// the title, the message (not in a prompt, whose message Chrome hides: it is
// the field's name), then the controls in tab order.
func jsVOItems(jd *jsDialog) []jsVOItem {
	items := []jsVOItem{{text: jd.title, isText: true}}
	if jd.kind != "prompt" && strings.TrimSpace(jd.message) != "" {
		items = append(items, jsVOItem{text: jd.message, isText: true})
	}
	for _, c := range jsDialogControls(jd) {
		items = append(items, jsVOItem{control: c})
	}
	return items
}

// jsVOFocusItem is the index of jd's focused control among jsVOItems.
func jsVOFocusItem(jd *jsDialog) int {
	for i, it := range jsVOItems(jd) {
		if !it.isText && it.control == jd.focus {
			return i
		}
	}
	return 0
}

// voiceOverTracks reports whether the VoiceOver cursor and keyboard focus
// follow each other (VO-Shift-Fn-F3 not pressed in the tab).
func voiceOverTracks(a *announcer) bool {
	return a.vo == nil || voTracking(a)
}

// sayJSDialogVO says jd's focused control as VoiceOver speaks a focus change
// since the control it spoke last, all it was still saying cut off: as
// focus enters the dialog, its title, role word and message first
// (Automatically speak text in dialog boxes). The VoiceOver cursor follows
// focus. It says nothing while VoiceOver is off.
func sayJSDialogVO(a *announcer, jd *jsDialog) {
	cur := jsDialogElement(jd)
	if jd.voLast == nil || voiceOverTracks(a) {
		jd.voCursor = jsVOFocusItem(jd)
	}
	if !voiceOverOn(a) {
		return
	}
	defer func() { jd.voLast = cur }()
	cutOffVO(a, a.batchFrom, len(a.said))
	prev := jd.voLast
	if prev == nil {
		sayVO(a, jd.title, voWords["jsDialog"])
		if jd.kind != "prompt" {
			sayVO(a, jd.message)
		}
		prev = &preset.FocusedElement{Context: cur.Context} // the dialog is said
	}
	sayVO(a, voAnnounce(a, cur, prev)...)
	noteHint(a, cur, prev)
}

// openJSDialog makes d NVDA's to handle, and says it as focus lands in it:
// NVDA's speech, then VoiceOver's.
func openJSDialog(a *announcer, d playwright.Dialog) {
	pageURL := ""
	if p := d.Page(); p != nil {
		pageURL = p.URL()
	}
	jd := newJSDialog(d, pageURL)
	a.nvda.jsDialog = jd
	a.hint = nil // VoiceOver's pending hint is for the page, frozen now
	sayJSDialogControl(a, jd)
	sayJSDialogVO(a, jd)
}

// jsDialogResult is what an action that opened a JavaScript dialog reports.
func jsDialogResult(jd *jsDialog) string {
	keys := "Enter or Space presses OK, Escape dismisses it"
	switch jd.kind {
	case "confirm":
		keys = "Enter or Space presses the focused button (OK, which has focus, or Cancel: Tab moves between them), Escape cancels"
	case "prompt":
		keys = "type the answer into its field (it starts with the default text, selected), Enter presses OK, Tab moves to the OK and Cancel buttons, Escape cancels"
	case "beforeunload":
		keys = "Enter or Space presses the focused button (Leave, which has focus, or Cancel: Tab moves between them), Escape cancels and keeps the page"
	}
	return fmt.Sprintf("The page opened a JavaScript %s dialog (%q), which NVDA read: it is open, the page waits for it, and keys go to it until it closes (%s).", jd.kind, jd.title, keys)
}

// performHeld runs action act as perform does, while a JavaScript dialog
// may open: when one does, it returns at once reporting it, the action
// waiting for the dialog's answer (see dialogGate). While one is open,
// the action goes to it (performInDialog).
func performHeld(b *Browser, act action.Action) (*string, error) {
	g := gateOf(b)
	if g == nil {
		return perform(b, act)
	}
	if dialogOpen(g) {
		return performInDialog(b, act)
	}
	g.mu.Lock()
	opened := g.opened
	g.mu.Unlock()
	done := make(chan struct{})
	var result *string
	var err error
	go func() {
		defer close(done)
		result, err = perform(b, act)
	}()
	select {
	case <-done:
		if !errors.Is(err, errDialogOpen) && !dialogOpen(g) {
			return result, err
		}
	case <-opened:
	}
	g.mu.Lock()
	shown := g.shown
	if g.dialog != nil {
		g.pending = done
	}
	g.mu.Unlock()
	if shown != nil {
		select {
		case <-shown:
		case <-time.After(dialogWait):
		}
	}
	a := b.announcer
	a.mu.Lock()
	jd := a.nvda.jsDialog
	a.mu.Unlock()
	if jd == nil || !dialogOpen(g) {
		// Let go (the announcer was never free): the action goes on.
		<-done
		if errors.Is(err, errDialogOpen) {
			err = nil
		}
		return result, err
	}
	msg := jsDialogResult(jd)
	return &msg, nil
}

// performInDialog runs act while a JavaScript dialog is open: keys and
// typing go to the dialog, a wait waits, the artifacts work; anything else
// would act on the frozen page, and fails.
func performInDialog(b *Browser, act action.Action) (*string, error) {
	switch d := act.Data.(type) {
	case action.Press:
		return jsDialogKey(b, d.Key)
	case action.Typing:
		if d.Target != nil {
			break
		}
		var msg *string
		for i, r := range d.Text {
			if !dialogOpen(gateOf(b)) {
				// It closed: the rest goes on as usual.
				return performHeld(b, action.Action{Type: act.Type, Data: action.Typing{Text: d.Text[i:]}})
			}
			ch := string(r)
			switch r {
			case '\n':
				ch = "Enter"
			case '\t':
				ch = "Tab"
			}
			m, err := jsDialogKey(b, ch)
			if err != nil {
				return nil, err
			}
			msg = m
		}
		return msg, nil
	case action.Wait:
		time.Sleep(time.Duration(d.Milliseconds) * time.Millisecond)
		return nil, nil
	case action.CreateArtifact, action.ReadArtifact, action.ListArtifacts:
		return perform(b, act)
	}
	return nil, fmt.Errorf("a JavaScript dialog is open and the page waits for it, so %s can't act on the page: close the dialog first (Enter presses its focused button, Escape cancels it)", act.Type)
}

// jsDialogKey handles key while a JavaScript dialog is open, and returns
// what to report back.
func jsDialogKey(b *Browser, key string) (*string, error) {
	a := b.announcer
	handled := func(msg string) (*string, error) { return &msg, nil }
	k := parseKey(key)
	a.mu.Lock()
	st := a.nvda
	jd := st.jsDialog
	if jd == nil {
		a.mu.Unlock()
		return handled("The JavaScript dialog is still opening: the key did nothing.")
	}
	if k.vo {
		msg, answer, closes := jsDialogVOKey(a, jd, k)
		a.mu.Unlock()
		if closes {
			if err := closeJSDialog(b, jd, answer); err != nil {
				return nil, err
			}
		}
		return handled(msg)
	}
	pressed := numLockKey(st, k)
	if voiceOverOn(a) && voCutsSpeech(pressed) {
		cutOffVO(a, a.batchFrom, len(a.said)) // its echo, or what it does, starts
	}
	voModifierKey(a, pressed) // VoiceOver names a lone modifier (vokeyannounce.go)
	if toggleKeys[pressed.base] {
		on := flipToggle(&st.keys, pressed.base)
		reportToggleKey(a, pressed.base, on)
		voToggleKey(a, pressed.base, on)
		a.mu.Unlock()
		return handled("The key toggled; the JavaScript dialog is still open.")
	}
	msg, answer, closes := jsDialogKeyLocked(a, jd, pressed)
	a.mu.Unlock()
	if !closes {
		return handled(msg)
	}
	if err := closeJSDialog(b, jd, answer); err != nil {
		return nil, err
	}
	return handled(msg)
}

// jsDialogVOKey handles VO key k in jd with a.mu held, as VoiceOver does in
// the dialog: VO+ArrowRight / VO+ArrowLeft move its cursor over the title,
// the message and the controls (keyboard focus following it onto a
// control), playing its boundary sound at either end; VO+Space presses the
// button the cursor is on (on the field, focuses it). It reports what to
// say back, and when the key closes the dialog, whether it accepts it.
func jsDialogVOKey(a *announcer, jd *jsDialog, k key) (msg string, accept, closes bool) {
	const what = "the JavaScript dialog"
	if !voiceOverOn(a) {
		return fmt.Sprintf("VoiceOver is off because NVDA's mode is %q, not \"Focus\": the VO key did nothing, and %s is still open.", modeOf(a.nvda), what), false, false
	}
	a.hint = nil
	cutOffVO(a, a.batchFrom, len(a.said)) // a key VoiceOver takes starts a new utterance
	plain := !k.shift && !k.ctrl && !k.alt && !k.meta && !k.cmd && !k.nvda && !k.fn
	items := jsVOItems(jd)
	jd.voCursor = min(max(jd.voCursor, 0), len(items)-1)
	switch {
	case plain && (k.base == "ArrowRight" || k.base == "ArrowLeft"):
		i := jd.voCursor + 1
		if k.base == "ArrowLeft" {
			i = jd.voCursor - 1
		}
		if i < 0 || i >= len(items) {
			sayVO(a, voSoundBoundary)
			edge := "start"
			if i >= len(items) {
				edge = "end"
			}
			return fmt.Sprintf("VoiceOver's cursor is at the %s of %s: it stayed, and VoiceOver played its boundary sound.", edge, what), false, false
		}
		jd.voCursor = i
		it := items[i]
		switch {
		case it.isText:
			sayVO(a, it.text)
		case voiceOverTracks(a) && it.control != jd.focus:
			// Keyboard focus follows the VoiceOver cursor: both readers hear
			// the focus change, as on the page.
			jd.focus = it.control
			jd.selected = jd.focus == jsField && len(jd.text) > 0
			sayJSDialogControl(a, jd)
			sayJSDialogVO(a, jd)
		default:
			fe := jsDialogElement(&jsDialog{kind: jd.kind, title: jd.title, message: jd.message, text: jd.text, focus: it.control})
			sayVO(a, voAnnounce(a, fe, &preset.FocusedElement{Context: fe.Context})...)
			noteItemHint(a, fe)
		}
		return fmt.Sprintf("VoiceOver moved its cursor in %s; the key reached neither NVDA nor the page.", what), false, false
	case plain && k.base == "Space":
		it := items[jd.voCursor]
		switch {
		case it.isText:
			return fmt.Sprintf("VoiceOver's cursor is on the text of %s, which has no action: nothing happened.", what), false, false
		case it.control == jsField:
			if jd.focus != jsField {
				jd.focus, jd.selected = jsField, len(jd.text) > 0
				sayJSDialogControl(a, jd)
				sayJSDialogVO(a, jd)
			}
			return fmt.Sprintf("VoiceOver focused the field of %s: type the answer.", what), false, false
		case it.control == jsCancel:
			return fmt.Sprintf("VoiceOver pressed Cancel: %s closed, dismissed.", what), false, true
		}
		name := jsDialogElement(&jsDialog{kind: jd.kind, focus: jsOK}).Name
		return fmt.Sprintf("VoiceOver pressed %s: %s closed, accepted.", *name, what), true, true
	}
	return fmt.Sprintf("In %s, VO+ArrowRight / VO+ArrowLeft move VoiceOver's cursor and VO+Space presses the button it is on; its other commands aren't simulated there: the VO key did nothing, and the dialog is still open.", what), false, false
}

// jsDialogKeyLocked handles k in jd with a.mu held: what to report back, and
// when it closes the dialog, whether it accepts it.
func jsDialogKeyLocked(a *announcer, jd *jsDialog, k key) (msg string, accept, closes bool) {
	const what = "the JavaScript dialog"
	press := func(c jsControl) (string, bool, bool) {
		if c == jsCancel {
			return fmt.Sprintf("Pressed Cancel: %s closed, dismissed.", what), false, true
		}
		name := jsDialogElement(&jsDialog{kind: jd.kind, focus: jsOK}).Name
		return fmt.Sprintf("Pressed %s: %s closed, accepted.", *name, what), true, true
	}
	ctrls := jsDialogControls(jd)
	switch {
	case k.base == "Escape" && !k.ctrl && !k.alt && !k.nvda && !k.meta:
		return fmt.Sprintf("Escape: %s closed, dismissed.", what), false, true
	case k.base == "Tab" && !k.ctrl && !k.alt && !k.nvda && !k.meta:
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
		if ctrls[i] != jd.focus {
			jd.focus = ctrls[i]
			jd.selected = jd.focus == jsField && len(jd.text) > 0 // tabbing into a field selects its text
			sayJSDialogControl(a, jd)
			sayJSDialogVO(a, jd)
		}
		return fmt.Sprintf("%s: focus moved.", what), false, false
	case k.base == "Enter" && !k.ctrl && !k.alt && !k.nvda && !k.meta:
		if jd.focus == jsField {
			return press(jsOK) // the default button
		}
		return press(jd.focus)
	case k.base == "Space" && k.plain() && jd.focus != jsField:
		return press(jd.focus)
	case jd.focus == jsField && strings.EqualFold(k.base, "a") && (k.ctrl || k.meta) && !k.shift && !k.alt && !k.nvda:
		// Select all (Control+A, or Command+A as a Mac sends it).
		if len(jd.text) == 0 {
			return "The JavaScript dialog's field is empty.", false, false
		}
		// NVDA speaks "<text> selected" only when the selection changed.
		if !jd.selected {
			jd.selected = true
			if modeOf(a.nvda) != action.NVDAModeSleep {
				sayNVDA(a, selectionMessage(localeOf(a), settingsOf(a), "%s selected", jd.text))
			}
			if voiceOverOn(a) {
				t, n := string(jd.text), len(jd.text)
				sayVO(a, voiceOverSelection(voSpeechOf(a), fieldCaret{Text: t, Start: n, End: n}, fieldCaret{Text: t, Start: 0, End: n})...)
			}
		}
		return "The JavaScript dialog: the field's text is selected.", false, false
	case k.nvda || k.meta || k.ctrl || k.alt:
		return fmt.Sprintf("%s is open: that key isn't simulated there, and it didn't reach the page.", what), false, false
	case jd.focus == jsField:
		return jsFieldKey(a, jd, k), false, false
	}
	return fmt.Sprintf("%s: that key does nothing here, and it didn't reach the page.", what), false, false
}

// jsFieldKey handles k in a prompt's field: a typed character is added
// (replacing the text while it is all selected; echoed as NVDA echoes
// typing), Backspace takes the last off (or all of a selected text). The
// caret keys (arrows, Home, End, Delete) aren't simulated there.
func jsFieldKey(a *announcer, jd *jsDialog, k key) string {
	st := a.nvda
	asleep := modeOf(st) == action.NVDAModeSleep
	switch {
	case k.base == "Backspace" && k.plain():
		if len(jd.text) == 0 {
			return "The JavaScript dialog's field is empty."
		}
		if !asleep {
			if jd.selected {
				sayNVDA(a, string(jd.text))
			} else {
				sayNVDA(a, spellChar(a, jd.text[len(jd.text)-1:], 0)...)
			}
		}
		before := string(jd.text)
		if jd.selected {
			jd.text, jd.selected = nil, false
		} else {
			jd.text = jd.text[:len(jd.text)-1]
		}
		jsFieldEchoVO(a, before, jd)
		jd.last = jsDialogElement(jd)
		return "The JavaScript dialog: deleted from its field."
	case (k.plain() || k.shift) && (singleChar(k) || k.base == "Space"):
		r, _ := typedRune(k)
		if k.isChar() && st.keys.capsLock {
			r = capsLockRune(r)
		}
		before := string(jd.text)
		if jd.selected {
			jd.text, jd.selected = nil, false
		}
		jd.text = append(jd.text, r)
		if !asleep && preset.NVDATypedCharactersOf(st.settings) != preset.NVDAEchoOff {
			sayNVDA(a, spellChar(a, []rune{r}, 0)...)
		}
		jsFieldEchoVO(a, before, jd)
		jd.last = jsDialogElement(jd)
		return "The JavaScript dialog: typed into its field; Enter presses OK with that text."
	}
	return "The JavaScript dialog: that key isn't simulated in its field, and it didn't reach the page."
}

// jsFieldEchoVO is VoiceOver's echo of the prompt field's text going from
// before to jd's, the caret at the end, as it echoes any field's edit
// (voiceOverEdit): a typed character as its typing echo has it, deleted
// text as its Deleting Text setting has it. The field VoiceOver last heard
// of follows the text.
func jsFieldEchoVO(a *announcer, before string, jd *jsDialog) {
	if voiceOverOn(a) {
		b, n := len([]rune(before)), len(jd.text)
		sayVO(a, voiceOverEdit(voSpeechOf(a), fieldCaret{Text: before, Start: b, End: b}, fieldCaret{Text: string(jd.text), Start: n, End: n})...)
	}
	if jd.voLast != nil && jd.focus == jsField {
		jd.voLast = jsDialogElement(jd)
	}
}

// closeJSDialog answers jd (accepting it with its field's text, or
// dismissing it), waits for the action that opened it, and, focus back in
// the page, has NVDA speak the page's focus again (returnToDocument), and
// VoiceOver too while it is on (voDescribeFocus: the focused element, or
// the web area with nothing focused). A beforeunload accepted leaves the
// page instead: the new one's load is heard as any.
func closeJSDialog(b *Browser, jd *jsDialog, accept bool) error {
	a := b.announcer
	g := a.gate
	var err error
	switch {
	case accept && jd.kind == "prompt":
		err = jd.d.Accept(string(jd.text))
	case accept:
		err = jd.d.Accept()
	default:
		err = jd.d.Dismiss()
	}
	if pending := releaseDialog(g); pending != nil {
		select {
		case <-pending:
		case <-time.After(dialogWait):
		}
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	// Till now the announcer left the page alone (processLocked); what the
	// page queued as the dialog opened is read first: a focus move the
	// dialog froze before it was heard (a button clicked focuses it, then
	// opens the dialog) is NVDA's speech of the focus it comes back to.
	a.nvda.jsDialog = nil
	if err != nil {
		return fmt.Errorf("answering the JavaScript dialog: %w", err)
	}
	last := a.last
	processLocked(a)
	if (accept && jd.kind == "beforeunload") || a.cdp == nil || a.last != last {
		return nil
	}
	if modeOf(a.nvda) != action.NVDAModeSleep {
		buf, err := vbufFor(a)
		if err != nil {
			return nil // the page went on elsewhere; its events are heard as usual
		}
		returnToDocument(a, buf)
	}
	if voiceOverOn(a) {
		if items, err := voDescribeFocus(a); err == nil {
			sayVO(a, items...)
		}
	}
	return nil
}

// gatedKeyboard is a page's keyboard through its dialog gate, for typing
// with the announcer's lock held.
type gatedKeyboard struct {
	playwright.Keyboard
	gate *dialogGate
}

func (k gatedKeyboard) Type(text string, options ...playwright.KeyboardTypeOptions) error {
	return gateRun(k.gate, func() error { return k.Keyboard.Type(text, options...) })
}

// gatedMouse is a page's mouse through its dialog gate, for the clicks NVDA
// and VoiceOver make with the announcer's lock held.
type gatedMouse struct {
	playwright.Mouse
	gate *dialogGate
}

func (m gatedMouse) Click(x, y float64, options ...playwright.MouseClickOptions) error {
	return gateRun(m.gate, func() error { return m.Mouse.Click(x, y, options...) })
}

func (m gatedMouse) Dblclick(x, y float64, options ...playwright.MouseDblclickOptions) error {
	return gateRun(m.gate, func() error { return m.Mouse.Dblclick(x, y, options...) })
}

func (m gatedMouse) Down(options ...playwright.MouseDownOptions) error {
	return gateRun(m.gate, func() error { return m.Mouse.Down(options...) })
}

func (m gatedMouse) Up(options ...playwright.MouseUpOptions) error {
	return gateRun(m.gate, func() error { return m.Mouse.Up(options...) })
}

// mouseOf is a's page's mouse, through its dialog gate.
func mouseOf(a *announcer) playwright.Mouse {
	return gatedMouse{Mouse: a.page.Mouse(), gate: a.gate}
}

// jsDialogFocused is the open JavaScript dialog's focused control, when one
// is open (Focused, for the snapshot: the page itself is frozen).
func jsDialogFocused(b *Browser) (*preset.FocusedElement, bool) {
	g := gateOf(b)
	if !dialogOpen(g) {
		return nil, false
	}
	a := b.announcer
	a.mu.Lock()
	defer a.mu.Unlock()
	if jd := a.nvda.jsDialog; jd != nil {
		return jsDialogElement(jd), true
	}
	return nil, true
}
