package session

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
	"github.com/mxschmitt/playwright-go"
)

// The file chooser an <input type="file"> opens when it is activated (Enter
// or Space on it in focus mode, Enter or Space in browse mode, a click), as
// Chrome opens it on Windows: the Windows common "Open" dialog. Chromium's
// part ends once the page asks for a chooser (FileChooser, which Playwright
// intercepts: headless Chromium shows no picker of its own); the dialog is
// Windows UI, which NVDA reads through its foreground and focus events, not
// through Chromium. It is held as a JavaScript dialog is (see jsdialog.go):
// Playwright's filechooser event, registered on each page the announcer
// attaches to (Playwright has no context-wide one), records it in the
// dialog gate, the page left alone until it closes, and the action that
// opened it reports it; all keys and typing go to it meanwhile
// (performInDialog, jsDialogKey). It is a jsDialog of kind fileChooserKind.
//
// As it opens, NVDA speaks the foreground window, the dialog ("Open",
// "dialog"), then its focus, the File name field, an editable combo box
// (preset.AnnounceNVDA's wording: "File name:", "combo box", "blank").
// Typing is echoed with NVDA's edit field rules, as in a prompt()'s field
// (jsFieldKey); Tab and Shift+Tab go round File name, the Open button and
// Cancel (the dialog's folder view, file type list and navigation panes
// aren't simulated). Enter in File name, or Open, picks the files named
// there: plain artifact names (action.ValidateFileName), read only through
// an os.Root on the artifacts directory, as the artifact actions read them,
// and handed to FileChooser.SetFiles; several, each in double quotes, when
// the input is multiple, as Windows takes them. A name that isn't there (or
// isn't a plain name: no folder can be browsed to) opens Windows' "File not
// found" message box over the dialog, read as any dialog with its text, its
// OK button focused; closing it puts focus back in File name, its text
// selected. Escape or Cancel closes the dialog choosing nothing (Chrome
// fires the input's cancel event). Closing it, NVDA speaks the page's focus
// again (returnToDocument), as after a JavaScript dialog; the page's change,
// input or cancel reaction is heard after it, as any page change is. NVDA+T
// says the dialog's title; NVDA's report commands report its focused
// control, its global commands work as anywhere, and input help, sleep mode
// and NVDA+F2 are as in a JavaScript dialog.
//
// VoiceOver says nothing of the dialog (it runs on macOS, whose sheet isn't
// simulated): its feed hears only the page's reaction once the dialog
// closes, as for any page change, and its VO keys do nothing there.
//
// Without a screen reader (no StartAnnouncing) no listener is registered:
// Playwright doesn't intercept the chooser, and nothing opens, as before.

// fileChooserKind is the file chooser's jsDialog kind.
const fileChooserKind = "filechooser"

// Windows' strings for its Open dialog and its "File not found" message box,
// all in one place. They are Windows UI text (comdlg32's resources), which
// neither the NVDA nor the Chromium reference holds: low confidence.
const (
	fileChooserTitle        = "Open"
	fileChooserNameLabel    = "File name:"
	fileChooserOpenButton   = "Open"
	fileChooserCancelButton = "Cancel"
	fileNotFoundText        = "%s\nFile not found.\nCheck the file name and try again."
	fileNotFoundOKButton    = "OK"
)

// jsMessageOK is the OK button of the "File not found" message box open over
// the file chooser.
const jsMessageOK jsControl = 100

// maxUpload caps the size of one file picked in the file chooser: what
// Playwright takes as a buffer (50 MB).
const maxUpload = 50 << 20

// registerFileChooser has a's file chooser handler hold p's choosers, once
// per page, with a.mu held. It does nothing for an announcer without a
// dialog gate.
func registerFileChooser(a *announcer, p playwright.Page) {
	if a.gate == nil || p == nil {
		return
	}
	if a.choosers == nil {
		a.choosers = map[playwright.Page]bool{}
	}
	if a.choosers[p] {
		return
	}
	a.choosers[p] = true
	p.OnFileChooser(func(fc playwright.FileChooser) { holdFileChooser(a, fc) })
}

// holdFileChooser is the Playwright file chooser handler, on Playwright's
// own goroutine: a chooser of the active tab is held open as the Open dialog
// and NVDA speaks it as soon as the announcer is free, on a goroutine of its
// own (the action that opened it may hold the announcer while it waits for
// Playwright). Another tab's, or one while a dialog is open, opens nothing,
// as before.
func holdFileChooser(a *announcer, fc playwright.FileChooser) {
	g := a.gate
	g.mu.Lock()
	if g.page == nil || fc.Page() != g.page || g.dialog != nil || g.chooser != nil {
		g.mu.Unlock()
		return
	}
	shown := make(chan struct{})
	g.chooser, g.shown, g.unreported = fc, shown, true
	close(g.opened)
	g.mu.Unlock()
	go func() {
		defer close(shown)
		if !lockWithin(&a.mu, dialogWait) {
			releaseDialog(g)
			return
		}
		defer a.mu.Unlock()
		openFileChooser(a, fc)
	}()
}

// openFileChooser makes fc NVDA's to handle, as the Open dialog with focus
// in its empty File name field, and says it.
func openFileChooser(a *announcer, fc playwright.FileChooser) {
	jd := &jsDialog{kind: fileChooserKind, title: fileChooserTitle, focus: jsField, fc: fc, multiple: fc.IsMultiple(), dir: a.artifactsDir}
	a.nvda.jsDialog = jd
	sayJSDialogControl(a, jd)
}

// fileChooserElement is the file chooser's focused control as NVDA sees it,
// inside the Open dialog, or the OK button of the message box over it.
func fileChooserElement(jd *jsDialog) *preset.FocusedElement {
	str := func(s string) *string { return &s }
	dialog := []preset.ContextItem{{Role: "dialog", Name: fileChooserTitle}}
	switch jd.focus {
	case jsField:
		fe := &preset.FocusedElement{Role: str("combobox"), Name: str(fileChooserNameLabel), Value: str(string(jd.text)), NodeID: 440, Context: dialog}
		fe.Editable = true
		return fe
	case jsOK:
		return &preset.FocusedElement{Role: str("button"), Name: str(fileChooserOpenButton), NodeID: 441, Context: dialog}
	case jsMessageOK:
		box := []preset.ContextItem{{Role: "dialog", Name: fileChooserTitle, Description: jd.errorBox}}
		return &preset.FocusedElement{Role: str("button"), Name: str(fileNotFoundOKButton), NodeID: 443, Context: box}
	}
	return &preset.FocusedElement{Role: str("button"), Name: str(fileChooserCancelButton), NodeID: 442, Context: dialog}
}

// quotedName is one name in double quotes in the File name field.
var quotedName = regexp.MustCompile(`"([^"]*)"`)

// fileChooserNames are the names in File name's text, as Windows reads
// them: each in double quotes when the input is multiple (with only
// whitespace between), else the text, its one pair of quotes taken off.
// None for an empty field.
func fileChooserNames(text string, multiple bool) []string {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	if !strings.Contains(text, `"`) || strings.TrimSpace(quotedName.ReplaceAllString(text, "")) != "" {
		return []string{text}
	}
	m := quotedName.FindAllStringSubmatch(text, -1)
	if len(m) > 1 && !multiple {
		return []string{text}
	}
	var names []string
	for _, s := range m {
		names = append(names, s[1])
	}
	return names
}

// errFileNotFound is readUpload's error for a name Windows wouldn't find.
var errFileNotFound = errors.New("file not found")

// readUpload reads the artifact name for the file chooser, only through an
// os.Root on dir. A name that isn't a plain name, isn't there or isn't a
// regular file is errFileNotFound.
func readUpload(dir, name string) (playwright.InputFile, error) {
	if action.ValidateFileName(name) != nil || dir == "" {
		return playwright.InputFile{}, errFileNotFound
	}
	root, err := os.OpenRoot(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return playwright.InputFile{}, errFileNotFound
	}
	if err != nil {
		return playwright.InputFile{}, fmt.Errorf("opening artifacts dir: %w", err)
	}
	defer root.Close()
	info, err := root.Stat(name)
	if errors.Is(err, fs.ErrNotExist) || (err == nil && !info.Mode().IsRegular()) {
		return playwright.InputFile{}, errFileNotFound
	}
	if err != nil {
		return playwright.InputFile{}, fmt.Errorf("reading artifact %q: %w", name, err)
	}
	if info.Size() > maxUpload {
		return playwright.InputFile{}, fmt.Errorf("artifact %q is %d bytes, more than the %d that can be uploaded", name, info.Size(), maxUpload)
	}
	data, err := root.ReadFile(name)
	if err != nil {
		return playwright.InputFile{}, fmt.Errorf("reading artifact %q: %w", name, err)
	}
	return playwright.InputFile{Name: name, Buffer: data}, nil
}

// fileChooserOpen presses Open in jd with a.mu held: the files named in File
// name are read, for closeJSDialog to set; a missing one opens the "File
// not found" message box instead.
func fileChooserOpen(a *announcer, jd *jsDialog) (msg string, accept, closes bool) {
	names := fileChooserNames(string(jd.text), jd.multiple)
	if len(names) == 0 {
		return "The Open dialog's File name field is empty: Open did nothing (type an artifact's name first).", false, false
	}
	var files []playwright.InputFile
	for _, name := range names {
		f, err := readUpload(jd.dir, name)
		if errors.Is(err, errFileNotFound) {
			showFileNotFound(a, jd, name)
			how := "a plain artifact name (no folders), one of listArtifacts'"
			if jd.multiple {
				how += "; several each in double quotes"
			}
			return fmt.Sprintf("Windows found no file %q: it opened its \"File not found\" message box over the Open dialog (Enter, Space or Escape closes it). The file must be %s.", name, how), false, false
		}
		if err != nil {
			return fmt.Sprintf("The Open dialog can't pick %q: %v. It is still open.", name, err), false, false
		}
		files = append(files, f)
	}
	jd.files = files
	return fmt.Sprintf("Pressed Open: the Open dialog closed, and the page's file input got %s.", strings.Join(quoteAll(names), ", ")), true, true
}

func quoteAll(names []string) []string {
	out := make([]string, len(names))
	for i, n := range names {
		out[i] = fmt.Sprintf("%q", n)
	}
	return out
}

// showFileNotFound opens Windows' "File not found" message box for name over
// jd, which NVDA speaks as a new foreground window: its title, "dialog", its
// text, then its OK button.
func showFileNotFound(a *announcer, jd *jsDialog, name string) {
	jd.errorBox = fmt.Sprintf(fileNotFoundText, name)
	jd.focus = jsMessageOK
	jd.last = nil
	sayJSDialogControl(a, jd)
}

// closeFileNotFound closes the message box: focus goes back to File name,
// its text selected, which NVDA speaks with the Open dialog, the foreground
// window again.
func closeFileNotFound(a *announcer, jd *jsDialog) {
	jd.errorBox = ""
	jd.focus = jsField
	jsSelectAll(jd, false)
	jd.last = nil
	sayJSDialogControl(a, jd)
}

// fileChooserKeyLocked handles k in the file chooser jd with a.mu held, as
// jsDialogKeyLocked does in a JavaScript dialog: what to report back, and
// when it closes the dialog, whether it picks the files (accept).
func fileChooserKeyLocked(a *announcer, jd *jsDialog, k key, repeats int) (msg string, accept, closes bool) {
	if cmd := reportCommandOf(k); cmd != reportNone {
		return jsDialogReport(a, jd, cmd, repeats), false, false
	}
	bare := !k.ctrl && !k.alt && !k.nvda && !k.meta
	if jd.focus == jsMessageOK {
		switch {
		case bare && (k.base == "Enter" || k.base == "Escape" || (k.base == "Space" && k.plain())):
			closeFileNotFound(a, jd)
			return "The \"File not found\" message box closed: focus is back in the Open dialog's File name field, its text selected.", false, false
		case bare && k.base == "Tab":
			return "The \"File not found\" message box has only its OK button: focus stayed.", false, false
		}
		return "The \"File not found\" message box is open over the Open dialog: that key does nothing there (Enter closes it), and it didn't reach the page.", false, false
	}
	// In File name, the character a key types reaches NVDA's typing echo,
	// as in a prompt()'s field.
	if st := a.nvda; jd.focus == jsField && modeOf(st) != action.NVDAModeSleep {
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
	const cancelled = "the Open dialog closed, and no file was chosen."
	switch {
	case bare && k.base == "Escape":
		return "Escape: " + cancelled, false, true
	case bare && k.base == "Tab":
		ctrls := []jsControl{jsField, jsOK, jsCancel}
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
		jd.focus = ctrls[i]
		if jd.focus == jsField {
			jsSelectAll(jd, false) // tabbing into an edit selects its text
		}
		sayJSDialogControl(a, jd)
		return "The Open dialog: focus moved.", false, false
	case (bare && k.base == "Enter") || (k.base == "Space" && k.plain() && jd.focus != jsField):
		if jd.focus == jsCancel {
			return "Pressed Cancel: " + cancelled, false, true
		}
		return fileChooserOpen(a, jd)
	case jd.focus == jsField && strings.EqualFold(k.base, "a") && k.ctrl && !k.shift && !k.alt && !k.nvda && !k.meta:
		if len(jd.text) == 0 {
			return "The Open dialog's File name field is empty.", false, false
		}
		old := jsSel(jd)
		jsSelectAll(jd, false)
		if s0, e0 := selectionBounds(old); (s0 != 0 || e0 != len(jd.text)) && modeOf(a.nvda) != action.NVDAModeSleep {
			speakSelectionChange(a, jd.text, old, jsSel(jd), false)
		}
		return "The Open dialog: the File name field's text is selected.", false, false
	case jd.focus == jsField && !k.nvda && !k.meta:
		return jsFieldKey(a, jd, k), false, false
	case k.nvda || k.meta || k.ctrl || k.alt:
		return "The Open dialog is open: that key isn't simulated there, and it didn't reach the page.", false, false
	}
	return "The Open dialog: that key does nothing here, and it didn't reach the page.", false, false
}

// closeFileChooser closes the file chooser jd, picking its files with accept
// (FileChooser.SetFiles), else cancelling it (Chrome fires the input's
// cancel event). Focus back in the page, NVDA speaks the page's focus again
// (returnToDocument), as after a JavaScript dialog; VoiceOver says nothing.
// The files are set after that, so the page's reaction is heard after it,
// as any page change.
func closeFileChooser(b *Browser, jd *jsDialog, accept bool) error {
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
	last := a.last
	processLocked(a)
	if a.cdp != nil && a.last == last && modeOf(a.nvda) != action.NVDAModeSleep {
		if buf, err := vbufFor(a); err == nil {
			returnToDocument(a, buf)
		}
	}
	a.mu.Unlock()
	if accept {
		if err := jd.fc.SetFiles(jd.files); err != nil {
			return fmt.Errorf("setting the chosen files on the page's file input: %w", err)
		}
		return nil
	}
	if el := jd.fc.Element(); el != nil {
		_ = el.DispatchEvent("cancel", map[string]any{"bubbles": true, "cancelable": false, "composed": false})
	}
	return nil
}

// fileChooserResult is what an action that opened the file chooser reports.
func fileChooserResult(jd *jsDialog) string {
	several := ""
	if jd.multiple {
		several = ", or several, each in double quotes"
	}
	return fmt.Sprintf("The page's file input opened Windows' %q dialog, which NVDA read: it is open, and keys go to it until it closes. Type an artifact's plain name into its File name field (listArtifacts lists them%s) and press Enter to upload it; Tab moves to the Open and Cancel buttons, Escape cancels.", fileChooserTitle, several)
}

// fileChooserOpened reports the file chooser an action opened after it
// returned (Playwright's event comes a little later than the action's
// answer), once NVDA has spoken it; nil for none, or one already reported.
func fileChooserOpened(b *Browser) *string {
	g := gateOf(b)
	if g == nil {
		return nil
	}
	g.mu.Lock()
	shown, unreported := g.shown, g.chooser != nil && g.unreported
	g.unreported = false
	g.mu.Unlock()
	if !unreported {
		return nil
	}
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
	if jd == nil || jd.kind != fileChooserKind {
		return nil
	}
	msg := fileChooserResult(jd)
	return &msg
}

// dialogWhat names jd, the dialog keys go to, for what an action reports.
func dialogWhat(jd *jsDialog) string {
	switch jd.kind {
	case omniboxKind:
		return "Chrome's address bar" // see omnibox.go
	case fileChooserKind:
		return "the Open dialog"
	}
	return "the JavaScript dialog"
}

// fileChooserShown reports whether the dialog b's keys go to is the file
// chooser.
func fileChooserShown(b *Browser) bool {
	g := gateOf(b)
	if g == nil {
		return false
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.chooser != nil
}
