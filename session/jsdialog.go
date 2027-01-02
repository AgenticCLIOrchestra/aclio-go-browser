package session

import (
	"errors"
	"fmt"
	"net/url"
	"runtime/debug"
	"slices"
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
// the default button), Escape is Cancel (alert's OK), and so is Alt+F4,
// Windows' close key (a views dialog closes cancelled on WM_CLOSE: Chrome
// dismisses alert, cancels confirm and prompt, and stays on the page for
// beforeunload). A prompt's field is a views Textfield, which reaches NVDA through AXPlatformNodeWin with
// IAccessibleText: NVDA treats it as any editable text, as a page's field
// (editing.go): typing is echoed as NVDA echoes typing (characters, words),
// the caret keys, Backspace and Delete speak as its editableText scripts do,
// and a change of the selection as its auto select detection does
// ("selection removed" for typing over it). NVDA's report commands report
// the focused control, the dialog's title as the window's ("<site> says"),
// and its global commands that don't look at the page (NVDA+X, the setting
// keys) work there. Their multi-press forms work as over any window: NVDA+T
// pressed three times and NVDA+Control+X copy ("Copied to clipboard: …"),
// NVDA writing the clipboard itself (writeClipboard: the session's
// clipboard at once, the page's once the dialog closes), and NVDA+X pressed
// twice and NVDA+Shift+Up arrow pressed four times open NVDA's message
// window over the dialog (browseable.go), which has the keys until it
// closes, focus back on the dialog's control, said as NVDA says focus
// returning (the dialog, then the control). Closing the dialog, NVDA speaks
// the page's focus again, as when its own dialogs close (returnToDocument).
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
// VoiceOver, on whatever NVDA's mode (it is a separate program), meets the same
// dialog on macOS: Chrome draws it with views there too, and
// ax_platform_node_cocoa.mm hands it to VoiceOver. VoiceOver Utility ›
// Verbosity › Announcements' "Automatically speak text in dialog boxes"
// ("Hear labels and other text in dialogs"; taken as on by default: low
// confidence; VoiceOverDialogTextOff turns it off) has it say, as the dialog opens, its title, its role word
// (voWords["jsDialog"]) and its message, then the focused control as its
// focus speech words it (name, then role: "OK", "button"; for prompt() the
// field, named with the message, "Name?", "Ann", "edit text"). Apple prints
// no words, so the order is of medium confidence. With the setting off
// (Preset's VoiceOverDialogTextOff, SetVoiceOverDialogText), VoiceOver
// still follows keyboard focus into the dialog and says the focused control
// as any focus change ("OK", "button"; a prompt()'s field as above), leaving
// out the title, the role word and the message; they stay in the
// accessibility tree, so VO+ArrowRight / VO+ArrowLeft still reach them.
// Apple prints no words for off either: medium-low confidence. NVDA's
// dialog speech (sayJSDialogControl) doesn't read it. Tab and Shift+Tab are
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
	// chooser is the open file chooser, nil for none (see filechooser.go);
	// unreported is set until an action has reported it.
	chooser playwright.FileChooser
	// color is set while the Color dialog is open (see colorchooser.go),
	// print while Chrome's print preview is (see printpreview.go).
	color      bool
	print      bool
	unreported bool
	opened     chan struct{} // closed when a dialog opens; a new one after it closes
	shown      chan struct{} // closed once NVDA has spoken the open dialog (or it was let go)
	// pending is closed once the action that opened the dialog has returned
	// (it waits for the dialog's answer); nil for none.
	pending chan struct{}
}

// held reports whether a dialog holds the page, with g.mu held.
func (g *dialogGate) held() bool {
	return g.dialog != nil || g.chooser != nil || g.color || g.print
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
	return g.held()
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
	g.dialog, g.chooser, g.color, g.print, g.unreported, g.pending, g.shown = nil, nil, false, false, false, nil, nil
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
	open, opened := g.held(), g.opened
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
	if g.page == nil || d.Page() != g.page || g.held() {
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
	d       playwright.Dialog
	kind    string // "alert", "confirm", "prompt" or "beforeunload"
	title   string
	message string
	text    []rune // prompt's field
	// anchor and caret are the field's selection, in characters of text:
	// from its anchor to its active end, where the caret is (Chromium's IA2
	// caret offset); equal for none.
	anchor, caret int
	focus         jsControl
	last          *preset.FocusedElement // the control NVDA spoke last, nil before any
	// voLast is the control VoiceOver spoke last as focus, nil before any;
	// voCursor is the VoiceOver cursor's item (an index into jsVOItems).
	voLast   *preset.FocusedElement
	voCursor int
	// The file chooser's (kind fileChooserKind, see filechooser.go): the
	// chooser, whether its input is multiple, the artifacts directory its
	// files are read from, the files Open picked, and the "File not found"
	// message box's text while it is open over it ("" for none).
	fc       playwright.FileChooser
	multiple bool
	dir      string
	files    []playwright.InputFile
	errorBox string
	// goTo is AppKit's "Go to the folder:" field open over the file chooser
	// (Command+Shift+G, VoiceOver's Mac way in: see filechooser.go), its
	// text jd.text meanwhile; goToSaved and goToFocus are File name's text
	// and the focused control it was opened from, given back by Escape.
	goTo      bool
	goToSaved []rune
	goToFocus jsControl
	// The Color dialog's (kind colorChooserKind, see colorchooser.go): its
	// Red:, Green: and Blue: fields' text, and which of them jd.text and its
	// selection are (0 red, 1 green, 2 blue).
	colors  [3]string
	colorAt int
	// mac makes the Color dialog the Mac's Colors panel (Opts.MacColorPanel,
	// see colorpanel.go): colors are its Red, Green and Blue sliders, text
	// its Hex Color # field's text, colorStart the colour it opened on, and
	// colorLive the colour a key just chose, given to the input once a.mu is
	// let go (applyColorLive), "" for none. In Chrome's print preview, mac
	// makes it the Mac's (Opts.MacPrintPreview, see printpreview.go): "Save
	// as PDF", Save, and Cancel before Save.
	mac        bool
	colorStart string
	colorLive  string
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
		// MessageBoxView selects the default text reversed as it is shown
		// (ViewHierarchyChanged's prompt_field_->SelectAll(true)): the
		// caret at its start.
		jsSelectAll(jd, true)
		jd.focus = jsField
	}
	return jd
}

// jsSelectAll selects all of jd's field's text, as views' Textfield's
// SelectAll does: the caret at its end, or with reversed at its start.
func jsSelectAll(jd *jsDialog, reversed bool) {
	jd.anchor, jd.caret = 0, len(jd.text)
	if reversed {
		jd.anchor, jd.caret = jd.caret, jd.anchor
	}
}

// jsSel is jd's field's selection.
func jsSel(jd *jsDialog) selection {
	return selection{jd.anchor, jd.caret}
}

// jsSelected is the text selected in jd's field, none when nothing is.
func jsSelected(jd *jsDialog) []rune {
	s, e := selectionBounds(jsSel(jd))
	return jd.text[s:e]
}

// jsFieldCaret is jd's field as a page's field is read (fieldCaret), for
// the editing speech of editing.go.
func jsFieldCaret(jd *jsDialog) fieldCaret {
	s, e := selectionBounds(jsSel(jd))
	return fieldCaret{Text: string(jd.text), Start: s, End: e, Backward: jd.caret < jd.anchor, OK: true}
}

// jsDialogControls are jd's controls in tab order: in the file chooser with
// its "File not found" message box open, the box's OK button alone.
func jsDialogControls(jd *jsDialog) []jsControl {
	if jd.kind == colorChooserKind && jd.mac {
		return colorPanelControls // see colorpanel.go
	}
	if jd.kind == colorChooserKind {
		return colorChooserControls // see colorchooser.go
	}
	if jd.kind == printPreviewKind {
		return printPreviewControls(jd) // see printpreview.go
	}
	if jd.kind == fileChooserKind && jd.errorBox != "" {
		return []jsControl{jsMessageOK}
	}
	switch jd.kind {
	case "alert":
		return []jsControl{jsOK}
	case "prompt", fileChooserKind:
		return []jsControl{jsField, jsOK, jsCancel}
	}
	return []jsControl{jsOK, jsCancel}
}

// jsDialogElement is jd's focused control as NVDA sees it: inside the
// dialog, its text the dialog's description.
func jsDialogElement(jd *jsDialog) *preset.FocusedElement {
	if jd.kind == fileChooserKind && jd.goTo {
		// NVDA's Windows dialog has no "Go to the folder:" field: it still
		// sees File name as it was, its text and focus saved.
		c := *jd
		c.goTo, c.text, c.focus = false, jd.goToSaved, jd.goToFocus
		jd = &c
	}
	str := func(s string) *string { return &s }
	if jd.kind == omniboxKind {
		// Chrome's address bar (see omnibox.go): a text field of its own,
		// outside the page, in no dialog.
		fe := &preset.FocusedElement{Role: str("textbox"), Name: str(omniboxName), Value: str(string(jd.text)), NodeID: 430}
		fe.Editable = true
		return fe
	}
	if jd.kind == fileChooserKind {
		return fileChooserElement(jd)
	}
	if jd.kind == colorChooserKind {
		return colorChooserElement(jd) // see colorchooser.go
	}
	if jd.kind == printPreviewKind {
		return printPreviewElement(jd) // see printpreview.go
	}
	if jd.kind == findBarKind {
		return findBarElement(jd) // Chrome's find bar (see chromeui.go)
	}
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
	if jd.last == nil || jd.last.NodeID != cur.NodeID {
		a.nvda.typedWord = nil // focus moved: the word being typed is forgotten (event_loseFocus)
	}
	if modeOf(a.nvda) == action.NVDAModeSleep {
		return
	}
	spoken := cur
	if jd.focus == jsField && len(jsSelected(jd)) > 0 && (jd.last == nil || jd.last.NodeID != cur.NodeID) {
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
		items = append(items, nvdalocale.TF(loc, "", "selected %s", string(jsSelected(jd))))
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
// the field's name; in the file chooser, the "File not found" message box's
// text while it is open), then the controls in tab order.
func jsVOItems(jd *jsDialog) []jsVOItem {
	if jd.kind == fileChooserKind && jd.goTo {
		// The "Go to the folder:" field, alone (its Go and Cancel buttons
		// aren't simulated).
		return []jsVOItem{{control: jsField}}
	}
	var items []jsVOItem
	if title, _ := jsVOTitle(jd); title != "" {
		items = append(items, jsVOItem{text: title, isText: true})
	}
	if msg := jsVOMessage(jd); strings.TrimSpace(msg) != "" {
		items = append(items, jsVOItem{text: msg, isText: true})
	}
	for _, c := range jsDialogControls(jd) {
		items = append(items, jsVOItem{control: c})
	}
	return items
}

// jsVOTitle is the title and role word VoiceOver says as focus enters jd
// (sayJSDialogVO), the title the first item of its cursor's walk
// (jsVOItems). A JavaScript dialog is its title and "dialog". On a Mac,
// Chrome shows AppKit's panels for the file and colour choosers: the file
// chooser is AppKit's open sheet (an NSOpenPanel run as a sheet on the
// browser window: select_file_dialog_bridge.mm's beginSheetModalForWindow:),
// which Chrome gives no title (an <input type=file> passes none, and a
// caller's would go to panel_.message), said by its role description alone,
// NSAccessibilitySheetRole's "sheet"; the Color dialog is AppKit's shared
// NSColorPanel (color_panel_bridge.mm), titled "Colors", a window
// (NSAccessibilityWindowRole, "window"). Low-medium confidence: AppKit's
// role descriptions and titles are the source, and Apple prints no
// transcript of VoiceOver in these panels. NVDA reads the Windows dialogs
// (jd.title, "dialog") as before.
func jsVOTitle(jd *jsDialog) (title, role string) {
	switch jd.kind {
	case fileChooserKind:
		return "", voWords["openSheet"]
	case colorChooserKind:
		return colorPanelTitle, voWords["colorWindow"]
	}
	return jd.title, voWords["jsDialog"]
}

// jsDialogVOElement is jd's focused control as VoiceOver sees it: as NVDA
// does (jsDialogElement), but for AppKit's "Go to the folder:" field open
// over the file chooser (fileChooserGoToElement), which NVDA's Windows
// dialog hasn't got, and the print preview's Destination box, a native
// <select> to VoiceOver.
func jsDialogVOElement(jd *jsDialog) *preset.FocusedElement {
	var fe *preset.FocusedElement
	if jd.kind == fileChooserKind && jd.goTo {
		fe = fileChooserGoToElement(jd)
	} else {
		fe = jsDialogElement(jd)
	}
	if jd.kind == printPreviewKind && jd.focus == printDestination {
		// Chrome's print preview (printpreview.go): its Destination box is a
		// native <select>, which VoiceOver words as a pop-up button. NVDA's
		// copy leaves the flag off, as NVDA reads it too.
		c := *fe
		c.SelectElement = true
		return &c
	}
	if jd.kind != fileChooserKind && jd.kind != colorChooserKind {
		return fe
	}
	// VoiceOver's container word for a hint is the sheet's or the window's
	// role word (the sheet unnamed), not a "dialog" named "Open".
	title, role := jsVOTitle(jd)
	c := *fe
	c.Context = []preset.ContextItem{{Role: "dialog", Name: title}}
	c.Context[0].State.RoleDescription = &role
	return &c
}

// jsVOMessage is the text VoiceOver reads in jd after its title: its message
// (none in a prompt, whose message is the field's name), or in the file
// chooser the "File not found" message box's text while it is open, its
// lines read as one.
func jsVOMessage(jd *jsDialog) string {
	switch jd.kind {
	case "prompt":
		return ""
	case fileChooserKind:
		return strings.Join(strings.Fields(jd.errorBox), " ")
	}
	return jd.message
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
// (Automatically speak text in dialog boxes; with it off, the focused
// control alone, voAnnounceSettings.dialogTextOff). The VoiceOver cursor follows
// focus, whatever NVDA's mode. The file chooser (see
// filechooser.go) is said so too, as AppKit's open sheet ("sheet", no
// title: jsVOTitle), its message box's text as its message, its "Go to the
// folder:" field as VoiceOver alone sees it (jsDialogVOElement); and so is
// the Color dialog (colorchooser.go), as AppKit's "Colors" window, once
// jd.focus is its control again (not jsField, which isn't among its
// jsVOItems). Chrome's print preview (printpreview.go) is said as a
// JavaScript dialog is: "Print", "dialog", then its focused control.
func sayJSDialogVO(a *announcer, jd *jsDialog) {
	cur := jsDialogVOElement(jd)
	if jd.voLast == nil || voiceOverTracks(a) {
		jd.voCursor = jsVOFocusItem(jd)
	}
	defer func() { jd.voLast = cur }()
	cutOffVO(a, a.batchFrom, len(a.said))
	prev := jd.voLast
	if prev == nil {
		if !a.voAnnounce.dialogTextOff {
			title, role := jsVOTitle(jd) // AppKit's sheet and window for the choosers
			sayVO(a, title, role, jsVOMessage(jd))
		}
		// The dialog is said, or left out with Automatically speak text in
		// dialog boxes off: only the focused control is spoken.
		prev = &preset.FocusedElement{Context: cur.Context}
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
	if jd.kind == fileChooserKind {
		return fileChooserResult(jd)
	}
	if jd.kind == colorChooserKind {
		return colorChooserResult(jd)
	}
	if jd.kind == printPreviewKind {
		return printPreviewResult(jd, "")
	}
	keys := "Enter or Space presses OK, Escape or Alt+F4 dismisses it"
	switch jd.kind {
	case "confirm":
		keys = "Enter or Space presses the focused button (OK, which has focus, or Cancel: Tab moves between them), Escape or Alt+F4 cancels"
	case "prompt":
		keys = "type the answer into its field (it starts with the default text, selected; the arrows, Home, End, Backspace and Delete edit it), Enter presses OK, Tab moves to the OK and Cancel buttons, Escape or Alt+F4 cancels"
	case "beforeunload":
		keys = "Enter or Space presses the focused button (Leave, which has focus, or Cancel: Tab moves between them), Escape or Alt+F4 cancels and keeps the page"
	}
	return fmt.Sprintf("The page opened a JavaScript %s dialog (%q), which NVDA read: it is open, the page waits for it, and keys go to it until it closes (%s).", jd.kind, jd.title, keys)
}

// performHeld runs action act as perform does, while a JavaScript dialog
// may open: when one does, it returns at once reporting it, the action
// waiting for the dialog's answer (see dialogGate). While one is open,
// the action goes to it (performInDialog). A panic in the action is its
// error (see performRecovered).
func performHeld(b *Browser, act action.Action) (*string, error) {
	g := gateOf(b)
	if g == nil {
		return performRecovered(b, act)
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
		result, err = performRecovered(b, act)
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
	g.mu.Lock()
	g.unreported = false // reported here (a file chooser, see filechooser.go)
	g.mu.Unlock()
	msg := jsDialogResult(jd)
	return &msg, nil
}

// performFunc is perform, replaced in tests.
var performFunc = perform

// performRecovered runs act as perform does, a panic in it becoming its
// error, with the panic's value and stack: the action fails (Perform
// reports it to the agent) instead of the process crashing, as it would
// from performHeld's goroutine.
func performRecovered(b *Browser, act action.Action) (result *string, err error) {
	defer func() {
		if r := recover(); r != nil {
			result, err = nil, fmt.Errorf("internal error in %s: %v\n%s", act.Type, r, debug.Stack())
		}
	}()
	return performFunc(b, act)
}

// performInDialog runs act while a JavaScript dialog is open: keys and
// typing go to the dialog, a wait waits, the artifacts work; anything else
// would act on the frozen page, and fails.
func performInDialog(b *Browser, act action.Action) (*string, error) {
	switch d := act.Data.(type) {
	case action.Press:
		return jsDialogKey(b, d.Key)
	case action.Typing:
		if d.Target != nil || len(d.Composition) > 0 {
			break // composing (ime.go) is the page's alone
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
	if jd := openDialogOf(b); jd != nil && jd.kind == colorChooserKind && jd.mac {
		return colorPanelPageAction(b, jd, act) // see colorpanel.go
	}
	if jd := openDialogOf(b); jd != nil && jd.kind == colorChooserKind {
		return nil, fmt.Errorf("the page's colour input opened Windows' Color dialog, and keys go to it, so %s can't act on the page: close the dialog first (Enter presses OK, choosing the colour, Escape or Alt+F4 cancels)", act.Type)
	}
	if jd := openDialogOf(b); jd != nil && jd.kind == printPreviewKind {
		return nil, fmt.Errorf("Chrome's print preview is open over the tab, and keys go to it, so %s can't act on the page: close it first (Escape, or Enter on its Cancel button)", act.Type)
	}
	if fileChooserShown(b) {
		return nil, fmt.Errorf("the page's file input opened Windows' Open dialog, and keys go to it, so %s can't act on the page: close the dialog first (type an artifact's name and press Enter to upload it, or Escape or Alt+F4 to cancel)", act.Type)
	}
	return nil, fmt.Errorf("a JavaScript dialog is open and the page waits for it, so %s can't act on the page: close the dialog first (Enter presses its focused button, Escape or Alt+F4 cancels it)", act.Type)
}

// jsDialogKey handles key while a JavaScript dialog is open, and returns
// what to report back.
func jsDialogKey(b *Browser, key string) (*string, error) {
	a := b.announcer
	handled := func(msg string) (*string, error) { return &msg, nil }
	k := parseKey(key)
	// A key during a say all over the dialog's objects (NVDA+B) in this
	// batch cancels its speech, as on the page (see foreground.go).
	a.mu.Lock()
	objSayAll := a.nvda != nil && a.nvda.objSayAllMark != nil && a.nvda.objSayAllMark.said >= a.batchFrom
	a.mu.Unlock()
	if objSayAll {
		cutOffForKey(b, key)
	}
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
		if err := applyColorLive(b, jd); err != nil {
			return nil, err
		}
		if closes {
			if err := closeJSDialog(b, jd, answer); err != nil {
				return nil, err
			}
		}
		return handled(msg)
	}
	pressed := numLockKey(st, k)
	if voCutsSpeech(pressed) {
		cutOffVO(a, a.batchFrom, len(a.said)) // its echo, or what it does, starts
	}
	voModifierKey(a, pressed) // VoiceOver names a lone modifier (vokeyannounce.go)
	if toggleKeys[pressed.base] {
		on := flipToggle(&st.keys, pressed.base)
		reportToggleKey(a, pressed.base, on)
		voToggleKey(a, pressed.base, on)
		a.mu.Unlock()
		return handled(fmt.Sprintf("The key toggled; %s is still open.", dialogWhat(jd)))
	}
	// In the laptop layout a laptop key is read as its desktop key (see
	// laptop.go).
	lk, unbound := layoutKey(st.layout, pressed)
	if pressed.nvda && !unbound {
		pressed = lk
	}
	// NVDA's global commands that don't look at the page or the cursor work
	// in the dialog as anywhere (as in its message windows, see
	// browseable.go): nvdaKey has them, counting their repeats. NVDA+X
	// pressed twice opens its message window over the dialog, and
	// NVDA+Control+X copies, the clipboard written without the frozen page
	// (writeClipboard).
	if jsDialogGlobal(pressed) {
		a.mu.Unlock()
		ok, msg, err := nvdaKey(b, key)
		switch {
		case err != nil:
			return nil, err
		case !ok || msg == nil:
			return handled(fmt.Sprintf("NVDA did nothing with the key; %s is still open, and the key didn't reach the page.", dialogWhat(jd)))
		}
		return msg, nil
	}
	// The same key as just before, in the same batch of actions, is a
	// repeated press (NVDA+T twice), as in nvdaKey.
	if gestureID(pressed) == st.lastKey {
		st.repeats++
	} else {
		st.repeats = 0
	}
	st.lastKey = gestureID(pressed)
	// NVDA names a command key before its script runs (NVDA+4), as nvdaKey
	// does for a page.
	if modeOf(st) != action.NVDAModeSleep {
		speakCommandKey(a, pressed)
	}
	// NVDA's message window (NVDA+X twice, NVDA+Shift+Up arrow four times),
	// open over the dialog, has the keys until it closes, as over the page.
	if st.message != nil {
		msg := jsDialogMessageKey(a, st, pressed, unbound, st.repeats)
		a.mu.Unlock()
		return handled(msg)
	}
	// NVDA+B (speakForeground) reads the dialog's objects (see
	// foreground.go).
	if _, bound := boundScript(st, pressed); !bound && gestureID(pressed) == gestureID(parseKey("NVDA+b")) {
		msg := jsDialogForeground(a, jd)
		a.mu.Unlock()
		return handled(msg)
	}
	var msg string
	var answer, closes bool
	if cmd := reviewCommandOf(pressed); cmd != reviewNone && !unbound && modeOf(st) != action.NVDAModeSleep {
		// The review cursor and object navigation, over the dialog's objects
		// (see winreview.go).
		msg, answer, closes = jsDialogReview(a, jd, cmd, st.repeats)
	} else {
		msg, answer, closes = jsDialogKeyLocked(a, jd, pressed, st.repeats)
	}
	a.mu.Unlock()
	// The Mac's Colors panel gives the input each colour at once (see
	// colorpanel.go).
	if err := applyColorLive(b, jd); err != nil {
		return nil, err
	}
	if !closes {
		return handled(msg)
	}
	if err := closeJSDialog(b, jd, answer); err != nil {
		return nil, err
	}
	return handled(msg)
}

// jsDialogGlobal reports whether k is one of NVDA's global commands that
// work in the JavaScript dialog as anywhere (windowGlobalKeys): repeating
// and copying the last speech, the status line, the time, the speech mode,
// the setting keys, the battery status, the program's name, the audio
// ducking and sound split modes, and saving and reverting the
// configuration. NVDA+C is a report command there (jsDialogReport).
func jsDialogGlobal(k key) bool {
	if gestureID(k) == gestureID(parseKey("NVDA+c")) {
		return false
	}
	return windowGlobal(k)
}

// jsDialogMessageKey handles key k (pressed repeats times before it) in
// NVDA's message window open over the dialog, with a.mu held, as nvdaKey
// does over the page: NVDA+B reads the window's objects, NVDA+C the
// clipboard, the review cursor and object navigation go over them (a
// control pressed with NVDA+NumpadEnter getting its key), and the window
// has the rest (browseableKey). Escape and Close give focus back to the
// dialog.
func jsDialogMessageKey(a *announcer, st *nvdaState, k key, unbound bool, repeats int) string {
	if _, bound := boundScript(st, k); !bound && gestureID(k) == gestureID(parseKey("NVDA+b")) {
		msg, err := speakForegroundKey(a, st)
		if err != nil {
			return fmt.Sprintf("NVDA's command failed in its message window: %v. Nothing changed.", err)
		}
		return msg
	}
	if reportCommandOf(k) == reportClipboard {
		// NVDA+C, a global command there as in any window (jsDialogGlobal
		// leaves it to jsDialogReport over the dialog).
		onDemand(st, func() { reportClipboardText(a, repeats) })
		return "NVDA reported the text on the clipboard; nothing changed, and the key didn't reach the page."
	}
	if !unbound {
		switch msg, press, ok, err := windowNVDAKey(a, st, k, repeats); {
		case err != nil:
			return fmt.Sprintf("NVDA's command failed in its message window: %v. Nothing changed.", err)
		case ok && press == "":
			return msg
		case ok:
			k = parseKey(press)
		}
	}
	return browseableKey(a, nil, k, repeats)
}

// jsDialogReport runs NVDA's report command cmd in jd, with a.mu held, at
// its focused control, as globalCommands do (spoken in on-demand speech
// mode too), and returns what to report back: NVDA+Up arrow the field's
// line (a button's name), NVDA+Shift+Up arrow the field's selection,
// "selected …", or "No selection", NVDA+Tab the focused control, NVDA+T the
// window's title, the dialog's ("<site> says"), NVDA+C the clipboard.
// Pressed again (repeats) they spell what they report, a third time with
// character descriptions. NVDA+T pressed three times or more copies the
// title ("Copied to clipboard: …", on the session's clipboard: see
// writeClipboard), NVDA+Shift+Up arrow pressed four times shows the
// selection in NVDA's message window ("NVDA Message"), over the dialog
// (see jsDialogMessageKey). Later presses of NVDA+Shift+Up arrow spell the
// selection again.
func jsDialogReport(a *announcer, jd *jsDialog, cmd reportCommand, repeats int) string {
	if jd.kind == fileChooserKind && jd.goTo {
		// NVDA doesn't see the Mac's "Go to the folder:" field: it reports
		// File name as it was.
		c := *jd
		c.goTo, c.text, c.focus = false, jd.goToSaved, jd.goToFocus
		jd = &c
	}
	what := dialogWhat(jd)
	if modeOf(a.nvda) == action.NVDAModeSleep {
		return fmt.Sprintf("NVDA is asleep: it reported nothing, and %s is still open.", what)
	}
	msg := fmt.Sprintf("NVDA reported this in %s; nothing changed, and the key didn't reach the page.", what)
	fe := jsDialogElement(jd)
	loc := localeOf(a)
	onDemand(a.nvda, func() {
		switch cmd {
		case reportLine:
			line := *fe.Name
			if jd.focus == jsField {
				line = string(jd.text)
			}
			if i := colorField(jd.focus); i >= 0 {
				line = jd.colors[i] // a Color dialog field's number (colorchooser.go), or a Colors panel slider's
			}
			if jd.focus == colorHex {
				line = string(jd.text) // the Colors panel's Hex Color # field (colorpanel.go)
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
			var text []rune
			if jd.focus == jsField {
				text = jsSelected(jd)
			}
			switch {
			case len(text) == 0:
				messageNVDA(a, tr(a, "No selection"))
			case repeats == 3:
				// ui.browseableMessage with its default title, over the dialog.
				openBrowseable(a, tr(a, "NVDA Message"), string(text))
				msg = browseableResult("the selection")
			case repeats > 0 && len(text) < maxSelectionLength(settingsOf(a)):
				saySpelling(a, string(text), repeats > 1)
			default:
				sayNVDA(a, selectedMessage(loc, settingsOf(a), text))
			}
		case reportFocus:
			if repeats > 0 {
				saySpelling(a, *fe.Name, repeats > 1)
				return
			}
			if jd.focus == jsField {
				// The field's text at its caret: its selection, else its line.
				fe.Caret = &preset.FieldCaret{Selected: string(jsSelected(jd)), Line: string(jd.text)}
			}
			sayNVDA(a, preset.NVDAReportFocus(loc, settingsOf(a), fe)...)
		case reportTitle:
			switch repeats {
			case 0:
				sayNVDA(a, jd.title)
			case 1:
				saySpelling(a, jd.title, false)
			default:
				// api.copyToClip(title, notify=True): NVDA writes the
				// clipboard itself, not through the frozen page.
				_ = copyText(a, jd.title) // it never fails: it says when it couldn't copy
				msg = fmt.Sprintf("NVDA copied the title of %s to the clipboard; the key didn't reach the page.", what)
			}
		case reportClipboard:
			reportClipboardText(a, repeats)
		default:
			msg = fmt.Sprintf("%s is open: that NVDA command isn't simulated there, and it didn't reach the page.", what)
		}
	})
	return msg
}

// jsDialogVOKey handles VO key k in jd with a.mu held, as VoiceOver does in
// the dialog: VO+ArrowRight / VO+ArrowLeft move its cursor over the title,
// the message and the controls (keyboard focus following it onto a
// control), playing its boundary sound at either end; VO+Space presses the
// button the cursor is on (on the field, focuses it). It reports what to
// say back, and when the key closes the dialog, whether it accepts it. In
// the file chooser, VO+Space on Open picks the files named in File name
// (fileChooserOpen), and on the "File not found" message box's OK closes
// the box. In the Color dialog (colorchooser.go), focus moving onto a field
// selects its number (colorFocus), VO+Space on a field focuses it, and OK
// chooses the colour its fields make. In Chrome's print preview
// (printpreview.go), VO+Space on Print or Cancel closes it, and on
// Destination would open its pop-up menu, which isn't simulated (nothing is said).
func jsDialogVOKey(a *announcer, jd *jsDialog, k key) (msg string, accept, closes bool) {
	what := "the JavaScript dialog"
	chooser := jd.kind == fileChooserKind
	color := jd.kind == colorChooserKind
	preview := jd.kind == printPreviewKind
	if chooser || color || preview {
		what = dialogWhat(jd)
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
			return fmt.Sprintf("VoiceOver's cursor is at the %s of %s: it stayed, and %s.", edge, what, voSoundPhrase(a, "VoiceOver played its boundary sound", "VoiceOver played nothing")), false, false
		}
		jd.voCursor = i
		it := items[i]
		switch {
		case it.isText:
			sayVO(a, it.text)
		case color && voiceOverTracks(a) && it.control != jd.focus:
			// A field gets its number selected, as Tab has it.
			colorFocus(a, jd, it.control)
			sayJSDialogVO(a, jd)
		case voiceOverTracks(a) && it.control != jd.focus:
			// Keyboard focus follows the VoiceOver cursor: both readers hear
			// the focus change, as on the page.
			jd.focus = it.control
			if jd.focus == jsField {
				jsSelectAll(jd, false)
			}
			sayJSDialogControl(a, jd)
			sayJSDialogVO(a, jd)
		default:
			fe := jsDialogVOElement(&jsDialog{kind: jd.kind, title: jd.title, message: jd.message, text: jd.text, errorBox: jd.errorBox, colors: jd.colors, colorAt: jd.colorAt, mac: jd.mac, goTo: jd.goTo, focus: it.control})
			sayVO(a, voAnnounce(a, fe, &preset.FocusedElement{Context: fe.Context})...)
			noteItemHint(a, fe)
		}
		note := ""
		if color && jd.mac {
			note = colorPanelLiveNote(jd)
		}
		return fmt.Sprintf("VoiceOver moved its cursor in %s; the key reached neither NVDA nor the page.", what) + note, false, false
	case plain && k.base == "Space":
		it := items[jd.voCursor]
		switch {
		case it.isText:
			return fmt.Sprintf("VoiceOver's cursor is on the text of %s, which has no action: nothing happened.", what), false, false
		case color && jd.mac:
			return colorPanelVOSpace(a, jd, it.control), false, false // see colorpanel.go
		case color && colorField(it.control) >= 0:
			if jd.focus != it.control {
				colorFocus(a, jd, it.control)
				sayJSDialogVO(a, jd)
			}
			return fmt.Sprintf("VoiceOver focused the Color dialog's %s field, its number selected: type a number from 0 to 255.", strings.TrimSuffix(colorFieldLabels[colorField(it.control)], ":")), false, false
		case color && it.control == jsCancel:
			return "VoiceOver pressed Cancel: the Color dialog closed, and the colour input kept its colour.", false, true
		case color:
			return fmt.Sprintf("VoiceOver pressed OK: the Color dialog closed, choosing %s.", colorChooserHex(jd)), true, true
		case preview && it.control == printDestination:
			if jd.focus != printDestination {
				jd.focus = printDestination
				sayJSDialogControl(a, jd)
				sayJSDialogVO(a, jd)
			}
			return fmt.Sprintf("VoiceOver pressed the print preview's %s pop-up button (%q), which opens its menu of printers; that menu isn't simulated, so nothing is said.", printPreviewWords(jd).destination, printPreviewWords(jd).printer), false, false
		case preview && it.control == jsCancel:
			return "VoiceOver pressed Cancel: Chrome closed its print preview " + printPreviewClosedWithout(jd) + ", and focus went back to the page.", false, true
		case preview:
			return "VoiceOver pressed " + printPreviewPressed(jd), true, true
		case chooser && jd.goTo:
			return "VoiceOver's cursor is on the \"Go to the folder:\" field, which has focus: type an artifact's name and press Return to go to it.", false, false
		case it.control == jsField:
			if jd.focus != jsField {
				jd.focus = jsField
				jsSelectAll(jd, false)
				sayJSDialogControl(a, jd)
				sayJSDialogVO(a, jd)
			}
			if chooser {
				return "VoiceOver focused the Open dialog's File name field: type an artifact's name.", false, false
			}
			return fmt.Sprintf("VoiceOver focused the field of %s: type the answer.", what), false, false
		case it.control == jsMessageOK:
			closeFileNotFound(a, jd)
			return "VoiceOver pressed OK: the \"File not found\" message box closed, and focus is back in the Open dialog's File name field, its text selected.", false, false
		case chooser && it.control == jsCancel:
			return "VoiceOver pressed Cancel: the Open dialog closed, and no file was chosen.", false, true
		case it.control == jsCancel:
			return fmt.Sprintf("VoiceOver pressed Cancel: %s closed, dismissed.", what), false, true
		case chooser:
			// Open: Windows reads the name; a missing one opens its message box.
			msg, accept, closes := fileChooserOpen(a, jd)
			if rest, ok := strings.CutPrefix(msg, "Pressed Open: "); ok {
				return "VoiceOver pressed Open: " + rest, accept, closes
			}
			return "VoiceOver pressed Open. " + msg, accept, closes
		}
		name := jsDialogElement(&jsDialog{kind: jd.kind, focus: jsOK}).Name
		return fmt.Sprintf("VoiceOver pressed %s: %s closed, accepted.", *name, what), true, true
	}
	return fmt.Sprintf("In %s, VO+ArrowRight / VO+ArrowLeft move VoiceOver's cursor and VO+Space presses the button it is on; its other commands aren't simulated there: the VO key did nothing, and the dialog is still open.", what), false, false
}

// jsDialogKeyLocked handles k in jd with a.mu held: what to report back, and
// when it closes the dialog, whether it accepts it. repeats counts the
// presses of the same key just before (for the report commands).
func jsDialogKeyLocked(a *announcer, jd *jsDialog, k key, repeats int) (msg string, accept, closes bool) {
	what := dialogWhat(jd)
	if cmd := reportCommandOf(k); cmd != reportNone {
		return jsDialogReport(a, jd, cmd, repeats), false, false
	}
	if jd.kind == printPreviewKind {
		return printPreviewKeyLocked(a, jd, k) // see printpreview.go
	}
	if jd.kind == fileChooserKind && jd.focus == jsMessageOK {
		return fileChooserKeyLocked(a, jd, k)
	}
	if jd.kind == fileChooserKind && !jd.goTo && isGoToKey(k) {
		// Command+Shift+G, a Mac key NVDA doesn't use (see filechooser.go).
		return openFileChooserGoTo(a, jd), false, false
	}
	// In the field, the character a key types reaches NVDA's typing echo
	// (event_typedCharacter: the word being typed, then the character),
	// after a caret key forgot the word, as in a page's field (editing.go).
	// NVDA doesn't see the Go to field (its focus is still File name's, see
	// filechooser.go), so it echoes nothing there.
	if st := a.nvda; (jd.focus == jsField || colorTextField(jd)) && !jd.goTo && modeOf(st) != action.NVDAModeSleep {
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
	if jd.kind == colorChooserKind {
		return colorChooserKeyLocked(a, jd, k) // see colorchooser.go
	}
	if jd.kind == fileChooserKind && jd.goTo {
		return fileChooserGoToKey(a, jd, k) // see filechooser.go
	}
	press := func(c jsControl) (string, bool, bool) {
		if c == jsCancel {
			if jd.kind == fileChooserKind {
				return "Pressed Cancel: the Open dialog closed, and no file was chosen.", false, true
			}
			return fmt.Sprintf("Pressed Cancel: %s closed, dismissed.", what), false, true
		}
		if jd.kind == fileChooserKind {
			return fileChooserOpen(a, jd)
		}
		name := jsDialogElement(&jsDialog{kind: jd.kind, focus: jsOK}).Name
		return fmt.Sprintf("Pressed %s: %s closed, accepted.", *name, what), true, true
	}
	ctrls := jsDialogControls(jd)
	switch {
	case k.base == "Escape" && !k.ctrl && !k.alt && !k.nvda && !k.meta:
		if jd.kind == fileChooserKind {
			return "Escape: the Open dialog closed, and no file was chosen.", false, true
		}
		return fmt.Sprintf("Escape: %s closed, dismissed.", what), false, true
	case k.altF4():
		// Windows' close key: Chrome's views dialog, and Windows' Open
		// dialog, close cancelled, as on Escape.
		if jd.kind == fileChooserKind {
			return "Alt+F4: the Open dialog closed, and no file was chosen.", false, true
		}
		return fmt.Sprintf("Alt+F4: %s closed, dismissed.", what), false, true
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
			if jd.focus == jsField {
				// Tabbing into a field selects its text
				// (Textfield::AboutToRequestFocusFromTabTraversal).
				jsSelectAll(jd, false)
			}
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
	case jd.focus == jsField && jsIsSelectAll(k):
		return jsSelectAllKey(a, jd, what), false, false
	case jd.focus == jsField && !k.nvda && !k.meta:
		return jsFieldKey(a, jd, k), false, false
	case k.nvda || k.meta || k.ctrl || k.alt:
		return fmt.Sprintf("%s is open: that key isn't simulated there, and it didn't reach the page.", what), false, false
	}
	return fmt.Sprintf("%s: that key does nothing here, and it didn't reach the page.", what), false, false
}

// jsIsSelectAll reports whether k is select all (Control+A, or Command+A as a
// Mac sends it).
func jsIsSelectAll(k key) bool {
	return strings.EqualFold(k.base, "a") && (k.ctrl || k.meta) && !k.shift && !k.alt && !k.nvda
}

// jsSelectAllKey selects all of the dialog field's text (jd.focus is jsField),
// speaks it as NVDA and VoiceOver do, and returns the result.
func jsSelectAllKey(a *announcer, jd *jsDialog, what string) string {
	// Select all (Control+A, or Command+A as a Mac sends it).
	if len(jd.text) == 0 {
		return fmt.Sprintf("The %s's field is empty.", strings.TrimPrefix(what, "the "))
	}
	// NVDA speaks the selection's change (speakSelectionChange) only
	// when it changed.
	old, before := jsSel(jd), jsFieldCaret(jd)
	jsSelectAll(jd, false)
	if os, oe := selectionBounds(old); os != 0 || oe != len(jd.text) {
		if modeOf(a.nvda) != action.NVDAModeSleep && !jd.goTo {
			speakSelectionChange(a, jd.text, old, jsSel(jd), false)
		}
		sayVO(a, voiceOverSelection(voSpeechOf(a), before, jsFieldCaret(jd))...)
	}
	w := dialogWhat(jd)
	return strings.ToUpper(w[:1]) + w[1:] + ": the field's text is selected."
}

// jsFieldKey handles k in a prompt's field, a views Textfield, as NVDA's
// editable text scripts speak it there (editableText.EditableText, with
// EditableTextWithAutoSelectDetection: what editing.go does in a page's
// field): a typed character replaces the selection or goes in at the caret
// (NVDA's typing echo is jsDialogKeyLocked's); Backspace and Delete take
// the selection, or the character before / at the caret, out (with Control
// the word, to prevWordStart / nextWordStart), Backspace speaking what it
// deleted, Delete the character (or word) now at the caret; the arrows,
// Home and End move the caret (a plain arrow collapsing a selection to its
// edge that way), speaking the character at it ("blank" at the end), with
// Control by word, speaking the word; with Shift they extend the selection
// instead. Then the selection's change is spoken (speakSelectionChange):
// "… selected" / "… unselected", or "selection removed" once the text
// changed under it. Up and Down arrow and Page Up / Down leave the caret
// (NVDA reads the line); the moves by sentence or paragraph aren't
// simulated there.
//
// VoiceOver echoes a change to the text as before (jsFieldEchoVO, through
// voiceOverEdit), and a move of the caret or the selection as in a page's
// field (voiceOverEcho; Chrome's views Textfield posts the same selected
// text change): the character or word the caret passed, the text Home or
// End passed, as its "When moving the cursor" setting has it; with Shift the
// text newly selected, then "selected", or the text that left the selection,
// then "unselected", as a plain arrow collapsing a selection has it too.
//
// Chrome's address bar and find bar are such fields too (kinds omniboxKind
// and findBarKind, see omnibox.go and chromeui.go): the same NVDA speech,
// their own wording in the result, and the same VoiceOver echo (macOS gets
// them through ax_platform_node_cocoa.mm as it does the prompt's field). So
// is the file chooser's File name field (filechooser.go), which VoiceOver
// echoes as a prompt's.
func jsFieldKey(a *announcer, jd *jsDialog, k key) string {
	what, field := "The JavaScript dialog", "its field"
	typed, empty := what+": typed into its field; Enter presses OK with that text.", what+"'s field is empty."
	if jd.kind == omniboxKind {
		what, field = "Chrome's address bar", "it"
		typed, empty = what+": typed into it.", what+" is empty."
	}
	silentVO := false
	if jd.kind == fileChooserKind {
		what, field = "The Open dialog", "its File name field"
		typed, empty = what+": typed into its File name field; Enter presses Open with that name.", what+"'s File name field is empty."
		if jd.goTo {
			field = "its \"Go to the folder:\" field"
			typed, empty = what+": typed into "+field+"; Return goes to that name, then Return again presses Open.", what+"'s \"Go to the folder:\" field is empty."
		}
	}
	if jd.kind == findBarKind {
		what, field = "Chrome's find bar", "it"
		typed, empty = what+": typed into it.", what+" is empty."
	}
	if jd.kind == colorChooserKind && jd.mac {
		// The Mac's Colors panel's "Hex Color #" field (colorpanel.go).
		what, field = "The Colors panel", "its "+colorPanelHexLabel+" field"
		typed, empty = what+": typed into "+field+"; Return gives the colour input that colour.", what+"'s "+colorPanelHexLabel+" field is empty."
	} else if jd.kind == colorChooserKind {
		what, field = "The Color dialog", "its "+strings.TrimSuffix(colorFieldLabels[jd.colorAt], ":")+" field"
		typed, empty = what+": typed into "+field+"; Enter presses OK with that colour.", what+"'s "+strings.TrimSuffix(colorFieldLabels[jd.colorAt], ":")+" field is empty."
	}
	kind := editKindOf(k)
	before, old, text := jsFieldCaret(jd), jsSel(jd), jd.text
	s, e := selectionBounds(old)
	selected := s < e
	// replace puts ins in place of text[from:to], the caret after it.
	replace := func(from, to int, ins ...rune) {
		jd.text = slices.Concat(text[:from], ins, text[to:])
		jd.anchor, jd.caret = from+len(ins), from+len(ins)
	}
	// moveTo moves the caret to pos, the anchor with it unless extend.
	moveTo := func(pos int, extend bool) {
		jd.caret = min(max(pos, 0), len(text))
		if !extend {
			jd.anchor = jd.caret
		}
	}
	msg := what + ": the caret moved in " + field + "."
	switch kind {
	case editChar:
		r, ok := typedRune(k)
		if !ok {
			return what + ": that key isn't simulated in " + field + ", and it didn't reach the page."
		}
		if k.isChar() && a.nvda.keys.capsLock {
			r = capsLockRune(r)
		}
		replace(s, e, r)
		msg = typed
	case editBackspace, editBackspaceWord, editDelete, editDeleteWord:
		if len(text) == 0 {
			return empty
		}
		back := kind == editBackspace || kind == editBackspaceWord
		switch {
		case selected:
			replace(s, e)
		case back && kind == editBackspaceWord:
			replace(prevWordStart(text, jd.caret), jd.caret)
		case back:
			replace(max(jd.caret-1, 0), jd.caret)
		case kind == editDeleteWord:
			replace(jd.caret, nextWordStart(text, jd.caret))
		default:
			replace(jd.caret, min(jd.caret+1, len(text)))
		}
		msg = what + ": deleted from " + field + "."
		if string(jd.text) == before.Text {
			msg = what + ": nothing to delete there, at the edge of " + field + "."
		}
	case editMoveChar:
		switch k.base {
		case "ArrowLeft":
			moveTo(jd.caret-1, false)
			if selected {
				moveTo(s, false)
			}
		case "ArrowRight":
			moveTo(jd.caret+1, false)
			if selected {
				moveTo(e, false)
			}
		case "Home":
			moveTo(0, false)
		default: // End
			moveTo(len(text), false)
		}
	case editMoveLine:
		// The field is one line: Control+Home / End move to its start / end
		// (Chromium's Textfield maps them as Home / End); Up / Down arrow
		// and Page Up / Down leave the caret, and NVDA reads the line anyway.
		switch k.base {
		case "Home":
			moveTo(0, false)
		case "End":
			moveTo(len(text), false)
		case "PageUp", "PageDown":
			if k.ctrl {
				// NVDA binds only the plain keys; Chromium scrolls.
				return what + ": that key does nothing in " + field + ", and it didn't reach the page."
			}
		}
	case editMoveWord:
		if k.base == "ArrowLeft" {
			moveTo(prevWordStart(text, jd.caret), false)
		} else {
			moveTo(nextWordStart(text, jd.caret), false)
		}
	case editSelect:
		switch {
		case k.ctrl && k.base == "ArrowLeft":
			moveTo(prevWordStart(text, jd.caret), true)
		case k.ctrl && k.base == "ArrowRight":
			moveTo(nextWordStart(text, jd.caret), true)
		case k.base == "ArrowLeft":
			moveTo(jd.caret-1, true)
		case k.base == "ArrowRight":
			moveTo(jd.caret+1, true)
		case k.base == "Home" || k.base == "ArrowUp":
			moveTo(0, true)
		case k.base == "End" || k.base == "ArrowDown":
			moveTo(len(text), true)
		default:
			return what + ": that key isn't simulated in " + field + ", and it didn't reach the page."
		}
		msg = what + ": the selection in " + field + " changed."
	default:
		return what + ": that key isn't simulated in " + field + ", and it didn't reach the page."
	}
	changed := string(jd.text) != before.Text
	if modeOf(a.nvda) != action.NVDAModeSleep && !jd.goTo { // NVDA doesn't see the Go to field
		if kind != editChar && kind != editSelect {
			speakEdit(a, kind, before, jsFieldCaret(jd))
		}
		// NVDA's auto select detection, after the key's own speech: with
		// generalize once the text changed.
		speakSelectionChange(a, jd.text, old, jsSel(jd), changed)
	}
	// Every field here is echoed by VoiceOver: the prompt's, the address bar's,
	// the find bar's, the file chooser's File name and the Color dialog's fields.
	if changed {
		if !silentVO {
			jsFieldEchoVO(a, before, jd)
		}
		jd.last = jsDialogElement(jd)
	} else if !silentVO && (kind == editMoveChar || kind == editMoveWord || kind == editMoveLine || kind == editSelect) {
		// The caret or the selection moved: VoiceOver echoes it as in a
		// page's field (voiceOverEnd): the text passed, the line arrived on
		// for a move by line (none here: the field is one line, and Control+
		// Home / End pass text), the selection's change; by word with no
		// phonetic word.
		v := voSpeechOf(a)
		if k.ctrl && (k.base == "ArrowLeft" || k.base == "ArrowRight") {
			v.text.phonetic = false
		}
		_, line := voiceOverKeyEchoes(k)
		after := jsFieldCaret(jd)
		sayVO(a, voEchoInText(a, voiceOverEcho(v, line, before, after), before.Text, after.Text)...)
	}
	return msg
}

// jsFieldEchoVO is VoiceOver's echo of the prompt field going from before to
// jd's, as it echoes any field's edit (voiceOverEdit): a typed character as
// its typing echo has it, deleted text as its Deleting Text setting has it.
// The field VoiceOver last heard of follows the text.
func jsFieldEchoVO(a *announcer, before fieldCaret, jd *jsDialog) {
	sayVO(a, voiceOverEdit(voSpeechOf(a), before, jsFieldCaret(jd))...)
	if jd.voLast != nil && jd.focus == jsField {
		jd.voLast = jsDialogVOElement(jd)
	}
}

// closeJSDialog answers jd (accepting it with its field's text, or
// dismissing it), waits for the action that opened it, and, focus back in
// the page, has NVDA speak the page's focus again (returnToDocument), and
// VoiceOver too, whatever NVDA's mode (voDescribeFocus: the focused element, or
// the web area with nothing focused). A beforeunload accepted leaves the
// page instead: the new one's load is heard as any.
func closeJSDialog(b *Browser, jd *jsDialog, accept bool) error {
	if jd.kind == fileChooserKind {
		return closeFileChooser(b, jd, accept) // see filechooser.go
	}
	if jd.kind == colorChooserKind {
		return closeColorChooser(b, jd, accept) // see colorchooser.go
	}
	if jd.kind == printPreviewKind {
		return closePrintPreview(b, jd) // see printpreview.go
	}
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
	a.nvda.typedWord = nil // focus left the dialog: the word being typed is forgotten
	if err != nil {
		return fmt.Errorf("answering the JavaScript dialog: %w", err)
	}
	last := a.last
	// A focus heard now is Chrome's coming back from the dialog: in focus
	// mode, after the root document (fromForeground), as returnToDocument.
	processFromForeground(a)
	syncClipboard(a)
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
	if items, err := voDescribeFocus(a); err == nil {
		sayVO(a, items...)
	}
	return nil
}

// syncClipboard gives the page's system clipboard what NVDA copied while a
// dialog froze it (see writeClipboard), with a.mu held, the dialog closed.
func syncClipboard(a *announcer) {
	st := a.nvda
	if st == nil || st.clipboardPending == nil {
		return
	}
	text := *st.clipboardPending
	st.clipboardPending = nil
	if a.cdp != nil {
		writeClipboard(a, text)
	}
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
