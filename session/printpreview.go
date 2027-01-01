package session

import (
	"fmt"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/engine"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
	"github.com/mxschmitt/playwright-go"
)

// Chrome's print preview on Windows, as NVDA hears it: a page's
// window.print() (a "Print invoice" button), or Control+P (IDC_PRINT, which
// NVDA binds in no mode: its only kb:control+p is a Papenmeier braille
// display's, so it reaches Chrome in browse and focus mode alike), opens the
// print preview, a tab-modal dialog (PrintPreviewDialogController's
// constrained web dialog) showing the WebUI page chrome://print over the tab.
// Headless Chromium shows none: printPreviewJS (installed with
// AddInitScript, as formPopupJS is) replaces window.print and notes the
// call, and Control+P, once the page's keydown didn't cancel it (Chrome
// doesn't reserve IDC_PRINT), notes it too (requestPrintPreview); once the
// action is done, the session opens the dialog (printPreviewOpened). It is
// held as the Color dialog is (colorchooser.go): a jsDialog of kind
// printPreviewKind in the dialog gate (g.print), the page left alone until
// it closes, all keys and typing going to it meanwhile (performInDialog,
// jsDialogKey). The page's script isn't blocked by the call (Chrome's
// scripted print waits for the dialog), and Chrome's beforeprint and
// afterprint events aren't fired.
//
// As focus lands in it, NVDA speaks the dialog as a focus ancestor, its
// accessible name (PrintPreviewDialogDelegate::GetAccessibleDialogTitle:
// IDS_PRINT_PREVIEW_TITLE, "Print"; its window title is empty) and
// "dialog", then the focused control: the Print button, which
// print-preview-button-strip focuses once the preview is ready on first load
// (button_strip.ts's updatePrintButtonEnabled_). Of its controls, the
// Destination combo box (destination_select's <select>, labelled by
// IDS_PRINT_PREVIEW_DESTINATION_LABEL, "Destination"), Print
// (IDS_PRINT_PREVIEW_PRINT_BUTTON) and Cancel (IDS_CANCEL) are simulated, in
// the sidebar's order (the settings, then the button strip, Print before
// Cancel on Windows: button_strip.html.ts): Tab and Shift+Tab go round
// them. Its other settings (Pages, Copies, Layout, Color, More settings, See
// more…), the preview itself and the Destination list's other options
// aren't simulated. Enter or Space on Print or Cancel, or Escape anywhere,
// closes it; Print prints nothing (printing isn't simulated). Closing it,
// NVDA speaks the page's focus again (returnToDocument), as after the Color
// dialog. NVDA+T says the dialog's name; NVDA's report, review and global
// commands, its object navigation (winreview.go) and NVDA+B (foreground.go)
// work in it as in the Color dialog, over the simulated controls.
//
// Confidence: the strings, the initial focus and the controls' order are
// Chromium's print preview resources (high: chrome/app/printing_strings.grdp,
// chrome/browser/ui/webui/print_preview/print_preview_ui.cc,
// chrome/browser/resources/print_preview/ui/, which the chromium reference
// doesn't hold). The destination shown, Windows' own "Microsoft Print to
// PDF" printer as the default printer, is low confidence (it is the user's
// default printer; "Save as PDF" would make the button "Save"). How NVDA
// groups the dialog's ancestors is medium-low confidence: the preview is a
// web document NVDA would give its own browse mode (its document,
// "Print preview dialog", IDS_PRINT_PREVIEW_DESCRIPTION, and a say all as it
// loads, depending on when Chrome focuses Print), which isn't simulated:
// NVDA reads the dialog and the focused control, as in a JavaScript dialog,
// and Tab onto the combo box says no "Focus mode".
//
// VoiceOver's feed is unchanged: this is Chrome's Windows print preview, and
// VoiceOver hears none of it, as it hears none of Chrome's Windows toolbar
// and app menu (chromeui.go). It says nothing as the dialog opens, moves or
// closes; its VO keys do nothing while it is open (the page is frozen).

// printPreviewKind is the print preview's jsDialog kind.
const printPreviewKind = "printpreview"

// printPreviewWords are Chrome's words for its print preview, all in one
// place (see the file comment for their sources and confidence).
var printPreviewWords = struct {
	// title is the dialog's accessible name (IDS_PRINT_PREVIEW_TITLE).
	title string
	// destination is the Destination combo box's label
	// (IDS_PRINT_PREVIEW_DESTINATION_LABEL), printer the destination it
	// shows (low confidence: the user's default printer).
	destination, printer string
	// print and cancel are the button strip's buttons
	// (IDS_PRINT_PREVIEW_PRINT_BUTTON, IDS_CANCEL).
	print, cancel string
}{
	title:       "Print",
	destination: "Destination",
	printer:     "Microsoft Print to PDF",
	print:       "Print",
	cancel:      "Cancel",
}

// printDestination is the print preview's Destination combo box, a
// jsControl of its own; its Print and Cancel buttons are jsOK and jsCancel.
const printDestination jsControl = 150

// printPreviewControls are the print preview's simulated controls, in tab
// order.
var printPreviewControls = []jsControl{printDestination, jsOK, jsCancel}

// The NodeIDs of the print preview's simulated controls.
const printPreviewNode = 490

// printPreviewElement is the print preview's focused control as NVDA sees it.
func printPreviewElement(jd *jsDialog) *preset.FocusedElement {
	str := func(s string) *string { return &s }
	dialog := []preset.ContextItem{{Role: "dialog", Name: printPreviewWords.title}}
	switch jd.focus {
	case printDestination:
		fe := &preset.FocusedElement{Role: str("combobox"), Name: str(printPreviewWords.destination), Value: str(printPreviewWords.printer), NodeID: printPreviewNode, Context: dialog}
		// A <select>: collapsed, with Chromium's menu popup (which NVDA
		// doesn't say on a combo box).
		collapsed, menu := false, "menu"
		fe.Expanded, fe.HasPopup = &collapsed, &menu
		return fe
	case jsCancel:
		return &preset.FocusedElement{Role: str("button"), Name: str(printPreviewWords.cancel), NodeID: printPreviewNode + 2, Context: dialog}
	}
	return &preset.FocusedElement{Role: str("button"), Name: str(printPreviewWords.print), NodeID: printPreviewNode + 1, Context: dialog}
}

// printPreviewJS replaces window.print in every frame of the page: a call
// notes that the page asked for the print preview (in a frame, in its top
// document when it can reach it), which printPreviewOpened takes once the
// action is done.
const printPreviewJS = `(() => {
  const KEY = Symbol.for('aclio.printPreview');
  if (window[KEY]) return;
  let asked = false;
  window[KEY] = {
    ask: () => { asked = true; },
    // take reports whether the page asked since last taken, and forgets it.
    take: () => { const a = asked; asked = false; return a; },
  };
  const print = function print() {
    try {
      if (window.top !== window && window.top[KEY]) {
        window.top[KEY].ask();
        return;
      }
    } catch (e) { /* a cross-origin top document */ }
    asked = true;
  };
  try {
    Object.defineProperty(window, 'print', { value: print, writable: true, configurable: true });
  } catch (e) {
    window.print = print;
  }
})()`

// installPrintPreview installs printPreviewJS on b's pages when b is
// Chromium.
func installPrintPreview(b *Browser) error {
	if b.engine != engine.Chromium {
		return nil
	}
	script := printPreviewJS
	if err := b.context.AddInitScript(playwright.Script{Content: &script}); err != nil {
		return err
	}
	b.printPreview = true
	return nil
}

// requestPrintPreview is IDC_PRINT (Control+P), the page having let the key
// through: the print preview opens once the action is done
// (printPreviewOpened). Focus leaves Chrome's address bar, find bar, menus or
// toolbar for it.
func requestPrintPreview(b *Browser) string {
	a := b.announcer
	if !b.printPreview || a == nil || a.gate == nil || a.nvda == nil {
		return "Chrome would open its print preview (Control+P), which is simulated only in Chromium with a screen reader listening: nothing happened."
	}
	leaveOmnibox(b, false)
	b.printAsked = "Control+P"
	return ""
}

// printPreviewOpened opens the print preview when the action just done
// asked for it (the page's window.print(), or Control+P), and reports it:
// nil when nothing asked, a dialog is open already or no screen reader
// listens.
func printPreviewOpened(b *Browser) *string {
	how := b.printAsked
	b.printAsked = ""
	a := b.announcer
	if a == nil || !b.printPreview || a.gate == nil || a.nvda == nil || b.active == nil || dialogOpen(a.gate) {
		return nil
	}
	if v, err := b.active.Evaluate(`(() => { const p = window[Symbol.for('aclio.printPreview')]; return p ? p.take() : false; })()`); err == nil && v == true && how == "" {
		how = "window.print()"
	}
	if how == "" {
		return nil
	}
	// What the page queued meanwhile is heard first.
	processAnnouncements(a)
	g := a.gate
	g.mu.Lock()
	if g.held() {
		g.mu.Unlock()
		return nil
	}
	g.print = true
	close(g.opened)
	g.mu.Unlock()
	a.mu.Lock()
	jd := openPrintPreview(a)
	a.mu.Unlock()
	msg := printPreviewResult(jd, how)
	return &msg
}

// openPrintPreview makes the print preview NVDA's to handle, focus on Print,
// and NVDA says it. VoiceOver says nothing.
func openPrintPreview(a *announcer) *jsDialog {
	jd := &jsDialog{kind: printPreviewKind, title: printPreviewWords.title, focus: jsOK}
	a.nvda.jsDialog = jd
	a.hint = nil // VoiceOver's pending hint is for the page, frozen now
	sayJSDialogControl(a, jd)
	return jd
}

// printPreviewResult is what an action that opened the print preview
// reports, how it was asked for ("window.print()", "Control+P"; "" for
// neither).
func printPreviewResult(jd *jsDialog, how string) string {
	by := "Chrome opened its print preview"
	switch how {
	case "window.print()":
		by = "The page called window.print(), and Chrome opened its print preview"
	case "Control+P":
		by = "Control+P: Chrome opened its print preview"
	}
	return fmt.Sprintf("%s, a modal %q dialog over the tab, which NVDA read: it is open, and keys go to it until it closes (the page gets none). Focus is on its %s button; Tab and Shift+Tab go round its %s combo box (%q), %s and %s buttons (its other settings and the preview aren't simulated). Enter or Space on %s or %s, or Escape, closes it. Printing itself isn't simulated: %s prints nothing. VoiceOver heard nothing of it (Chrome's Windows print preview isn't in VoiceOver's feed).",
		by, jd.title, printPreviewWords.print, printPreviewWords.destination, printPreviewWords.printer, printPreviewWords.print, printPreviewWords.cancel, printPreviewWords.print, printPreviewWords.cancel, printPreviewWords.print)
}

// printPreviewKeyLocked handles k in the print preview jd with a.mu held
// (the report commands done): what to report back, and whether it closes
// the dialog. VoiceOver hears nothing.
func printPreviewKeyLocked(a *announcer, jd *jsDialog, k key) (msg string, accept, closes bool) {
	bare := !k.ctrl && !k.alt && !k.nvda && !k.meta
	ctrls := printPreviewControls
	switch {
	case bare && k.base == "Escape":
		return "Escape: Chrome closed its print preview without printing, and focus went back to the page.", false, true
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
		jd.focus = ctrls[i]
		sayJSDialogControl(a, jd)
		return fmt.Sprintf("Chrome's print preview: focus moved to %s.", printPreviewControlName(jd.focus)), false, false
	case bare && (k.base == "Enter" || (k.base == "Space" && k.plain())) && jd.focus == jsCancel:
		return "Pressed Cancel: Chrome closed its print preview without printing, and focus went back to the page.", false, true
	case bare && (k.base == "Enter" || (k.base == "Space" && k.plain())) && jd.focus == jsOK:
		return "Pressed Print: Chrome would print the page now, which isn't simulated (nothing was printed); its print preview closed, and focus went back to the page.", true, true
	case jd.focus == printDestination && bare && (k.base == "ArrowDown" || k.base == "ArrowUp" || k.base == "Home" || k.base == "End" || k.base == "F4" || k.base == "PageDown" || k.base == "PageUp"),
		jd.focus == printDestination && k.alt && !k.ctrl && !k.nvda && !k.meta && (k.base == "ArrowDown" || k.base == "ArrowUp"):
		return fmt.Sprintf("Chrome's print preview: the %s combo box's other options (Save as PDF, See more…) aren't simulated, so it stays on %q; the key didn't reach the page.", printPreviewWords.destination, printPreviewWords.printer), false, false
	case k.nvda || k.meta || k.ctrl || k.alt:
		return "Chrome's print preview is open: that key isn't simulated there, and it didn't reach the page.", false, false
	}
	return "Chrome's print preview: that key does nothing here, and it didn't reach the page.", false, false
}

// printPreviewControlName names control c, for a result.
func printPreviewControlName(c jsControl) string {
	switch c {
	case printDestination:
		return fmt.Sprintf("the %s combo box", printPreviewWords.destination)
	case jsCancel:
		return fmt.Sprintf("the %s button", printPreviewWords.cancel)
	}
	return fmt.Sprintf("the %s button", printPreviewWords.print)
}

// closePrintPreview closes the print preview jd. Focus back in the page,
// NVDA speaks the page's focus again (returnToDocument), as after the Color
// dialog; VoiceOver, which heard nothing of the dialog, says nothing.
func closePrintPreview(b *Browser, jd *jsDialog) error {
	a := b.announcer
	if pending := releaseDialog(a.gate); pending != nil {
		select {
		case <-pending:
		case <-time.After(dialogWait):
		}
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.nvda.jsDialog = nil
	a.nvda.typedWord = nil // focus left the dialog: the word being typed is forgotten
	last := a.last
	// What the page queued while it was frozen is heard first, a focus
	// heard now as Chrome's coming back from the dialog.
	processFromForeground(a)
	syncClipboard(a)
	if a.cdp == nil || a.last != last || modeOf(a.nvda) == action.NVDAModeSleep {
		return nil
	}
	if buf, err := vbufFor(a); err == nil {
		returnToDocument(a, buf)
	}
	return nil
}
