package session

import (
	"fmt"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/engine"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
	"github.com/mxschmitt/playwright-go"
)

// Chrome's print preview on Windows, as NVDA hears it (and on a Mac, as
// VoiceOver hears it: see below): a page's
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
// VoiceOver meets the same dialog on macOS: Chrome on a Mac opens the same
// tab-modal print preview (PrintPreviewDialogController's constrained
// dialog showing chrome://print), which ax_platform_node_cocoa.mm hands to
// VoiceOver as it does the JavaScript dialogs (jsdialog.go). VoiceOver reads it
// as it reads them (sayJSDialogVO): as the dialog opens, with "Automatically speak
// text in dialog boxes" on, its title and role word ("Print", "dialog"; it
// has no message), then the focused control as VoiceOver's focus speech
// words it ("Print", "button"), its hint after the pause; with
// VoiceOverDialogTextOff, the control alone. Tab and Shift+Tab are spoken as
// any focus change, the Destination box as the native <select> it is
// ("Microsoft Print to PDF", "Destination", "menu pop-up", "collapsed",
// "button": jsDialogVOElement gives VoiceOver's copy SelectElement, which
// NVDA's copy doesn't have, as NVDA reads that flag too). VO+ArrowRight /
// VO+ArrowLeft go over the title and the controls (jsVOItems, keyboard focus
// following the cursor onto a control, the focus change heard by both
// readers, as in a JavaScript dialog), and VO+Space presses Print or Cancel
// (on Destination it would open the pop-up menu, which isn't simulated: nothing is said). Closing, VoiceOver speaks the page's focus
// again (voDescribeFocus), as after a JavaScript dialog or the Color dialog.
// Command+P, Chrome's macOS IDC_PRINT (⌘P, macBrowserKey in browserkeys.go),
// opens it as Control+P does, the page getting the keydown first; so does
// File > "Print…" in the VO+M menu bar (vomenubar.go), the page getting no
// key. Both readers share one dialog, so NVDA hears it opened either way too
// (after Command+P, where before NVDA heard nothing of the key).
//
// The dialog is shared with NVDA, so VoiceOver hears Windows' version of
// it: the destination ("Microsoft Print to PDF", Windows' own printer: low
// confidence on a Mac, where it would be the Mac's default printer or "Save
// as PDF") and the button strip's order, Print before Cancel, which is
// Windows' (button_strip.html.ts has Cancel before Print under
// <if expr="not is_win">). VoiceOver's VO+ArrowRight walk keeps the shared
// tab order rather than the Mac's, as keyboard focus (shared) follows it. That a Mac's
// order differs is high confidence; it is documented rather than
// simulated, as the Color dialog keeps Windows' controls. The exact
// utterance is low confidence (no recording of VoiceOver in Chrome's print
// preview exists); the strings are high confidence.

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

// printPreviewElement is the print preview's focused control as NVDA sees it
// (VoiceOver's copy, jsDialogVOElement's, has the Destination box a native
// <select>).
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

// requestPrintPreview is IDC_PRINT, asked for by how: "Control+P" or
// "Command+P" (the page having let the key through), or printMenuItem (the
// VO+M menu bar's File > Print…). The print preview opens once the action is
// done (printPreviewOpened). Focus leaves Chrome's address bar, find bar,
// menus or toolbar for it.
func requestPrintPreview(b *Browser, how string) string {
	a := b.announcer
	if !b.printPreview || a == nil || a.gate == nil || a.nvda == nil {
		return fmt.Sprintf("Chrome would open its print preview (%s), which is simulated only in Chromium with a screen reader listening: nothing happened.", how)
	}
	leaveOmnibox(b, false)
	b.printAsked = how
	return ""
}

// printMenuItem is how the menu bar's File > Print… asks for the print
// preview (requestPrintPreview).
const printMenuItem = "File > Print…"

// printPreviewOpened opens the print preview when the action just done
// asked for it (the page's window.print(), Control+P, Command+P or the menu
// bar's File > Print…), and reports it:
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
// and says it as focus lands in it: NVDA's speech, then VoiceOver's.
func openPrintPreview(a *announcer) *jsDialog {
	jd := &jsDialog{kind: printPreviewKind, title: printPreviewWords.title, focus: jsOK}
	a.nvda.jsDialog = jd
	a.hint = nil // VoiceOver's pending hint is for the page, frozen now
	sayJSDialogControl(a, jd)
	sayJSDialogVO(a, jd)
	return jd
}

// printPreviewResult is what an action that opened the print preview
// reports, how it was asked for ("window.print()", "Control+P",
// "Command+P", printMenuItem; "" for none of them).
func printPreviewResult(jd *jsDialog, how string) string {
	by := "Chrome opened its print preview"
	switch how {
	case "window.print()":
		by = "The page called window.print(), and Chrome opened its print preview"
	case "Control+P", "Command+P":
		by = how + ": Chrome opened its print preview"
	}
	return fmt.Sprintf("%s, a modal %q dialog over the tab, which NVDA and VoiceOver read: it is open, and keys go to it until it closes (the page gets none). Focus is on its %s button; Tab and Shift+Tab go round its %s combo box (%q), %s and %s buttons (its other settings and the preview aren't simulated). Enter or Space on %s or %s, or Escape, closes it; VO+ArrowRight / VO+ArrowLeft go over its title and controls, and VO+Space presses the button VoiceOver's cursor is on. Printing itself isn't simulated: %s prints nothing. Both readers hear Windows' version of the dialog (Print before Cancel, a Windows printer); on a Mac its Cancel button comes before Print.",
		by, jd.title, printPreviewWords.print, printPreviewWords.destination, printPreviewWords.printer, printPreviewWords.print, printPreviewWords.cancel, printPreviewWords.print, printPreviewWords.cancel, printPreviewWords.print)
}

// printPreviewKeyLocked handles k in the print preview jd with a.mu held
// (the report commands done): what to report back, and whether it closes
// the dialog. VoiceOver hears Tab's focus change as any (sayJSDialogVO).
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
		sayJSDialogVO(a, jd)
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
// NVDA speaks the page's focus again (returnToDocument), and VoiceOver too,
// whatever NVDA's mode (voDescribeFocus), as after the Color dialog.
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
	if a.cdp == nil || a.last != last {
		return nil
	}
	if modeOf(a.nvda) != action.NVDAModeSleep {
		if buf, err := vbufFor(a); err == nil {
			returnToDocument(a, buf)
		}
	}
	if items, err := voDescribeFocus(a); err == nil {
		sayVO(a, items...)
	}
	return nil
}
