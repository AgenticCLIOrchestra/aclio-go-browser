package session

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// Chrome's print preview (printpreview.go): NVDA's words as it opens on
// Print and as Tab and Shift+Tab go round Destination, Print and Cancel;
// Enter on Print or Cancel and Escape close it; VoiceOver reads it as a
// JavaScript dialog ("Print", "dialog", then the focused control), its VO
// keys going over it; Control+P, and the Mac's Command+P, are Chrome's
// IDC_PRINT, which the page may cancel.
func TestPrintPreview(t *testing.T) {
	newPreview := func() (*announcer, *jsDialog) {
		a := &announcer{nvda: nvdaOf(&Browser{}), gate: newDialogGate()}
		a.gate.print = true
		return a, openPrintPreview(a, false)
	}
	press := func(a *announcer, jd *jsDialog, k string) (msg string, accept, closes bool, nvda, vo []string) {
		t.Helper()
		from := len(a.said)
		msg, accept, closes = jsDialogKeyLocked(a, jd, parseKey(k), 0)
		return msg, accept, closes, preset.NVDASaid(a.said[from:]), preset.VoiceOverSaid(a.said[from:])
	}

	t.Run("opening", func(t *testing.T) {
		a, jd := newPreview()
		if got, want := preset.NVDASaid(a.said), []string{"Print", "dialog", "Print", "button"}; !reflect.DeepEqual(got, want) {
			t.Errorf("opening: NVDA %q, want %q", got, want)
		}
		// VoiceOver: the dialog's title and role word (no message), then
		// the focused Print button, its hint after the pause.
		if got, want := preset.VoiceOverSaid(a.said), []string{"Print", "dialog", "Print", "button"}; !reflect.DeepEqual(got, want) {
			t.Errorf("opening: VoiceOver %q, want %q", got, want)
		}
		if len(a.hint) == 0 || a.hint[0] != "You are currently on a button, inside of a dialog." {
			t.Errorf("opening: VoiceOver's hint %q", a.hint)
		}
		if jd.focus != jsOK || jd.title != "Print" || dialogWhat(jd) != "Chrome's print preview" {
			t.Errorf("opening: focus %d, title %q, %q", jd.focus, jd.title, dialogWhat(jd))
		}
		for _, how := range []string{"window.print()", "Control+P", "Command+P", printMenuItem} {
			msg := printPreviewResult(jd, how)
			for _, want := range []string{"print preview", `"Print" dialog`, "NVDA and VoiceOver read", "Printing itself isn't simulated", "Destination", "Cancel", "Escape", "VO+ArrowRight", "Cancel button comes before Print"} {
				if !strings.Contains(msg, want) {
					t.Errorf("result for %s lacks %q: %q", how, want, msg)
				}
			}
			if how != printMenuItem && !strings.Contains(msg, how) {
				t.Errorf("result for %s doesn't name it: %q", how, msg)
			}
		}
		// With Automatically speak text in dialog boxes off, the control
		// alone; NVDA is the same.
		a = &announcer{nvda: nvdaOf(&Browser{}), gate: newDialogGate()}
		a.voAnnounce.dialogTextOff = true
		openPrintPreview(a, false)
		if nvda, vo := preset.NVDASaid(a.said), preset.VoiceOverSaid(a.said); !reflect.DeepEqual(vo, []string{"Print", "button"}) || !reflect.DeepEqual(nvda, []string{"Print", "dialog", "Print", "button"}) {
			t.Errorf("dialog text off: NVDA %q, VoiceOver %q", nvda, vo)
		}
	})

	t.Run("tab order", func(t *testing.T) {
		a, jd := newPreview()
		// VoiceOver words the Destination <select> as a pop-up button, the
		// buttons as NVDA does.
		destVO := []string{"Microsoft Print to PDF", "Destination", "menu pop-up", "collapsed", "button"}
		for _, c := range []struct {
			key      string
			focus    jsControl
			nvda, vo []string
		}{
			{"Tab", jsCancel, []string{"Cancel", "button"}, []string{"Cancel", "button"}},
			{"Tab", printDestination, []string{"Destination", "combo box", "Microsoft Print to PDF", "collapsed"}, destVO},
			{"Tab", jsOK, []string{"Print", "button"}, []string{"Print", "button"}},
			{"Shift+Tab", printDestination, []string{"Destination", "combo box", "Microsoft Print to PDF", "collapsed"}, destVO},
			{"Shift+Tab", jsCancel, []string{"Cancel", "button"}, []string{"Cancel", "button"}},
			{"Shift+Tab", jsOK, []string{"Print", "button"}, []string{"Print", "button"}},
		} {
			msg, _, closes, nvda, vo := press(a, jd, c.key)
			if closes || jd.focus != c.focus || !reflect.DeepEqual(nvda, c.nvda) || !reflect.DeepEqual(vo, c.vo) || !strings.Contains(msg, "focus moved") {
				t.Errorf("%s: focus %d, NVDA %q, VoiceOver %q, %q (closes %v); want focus %d, NVDA %q, VoiceOver %q", c.key, jd.focus, nvda, vo, msg, closes, c.focus, c.nvda, c.vo)
			}
		}
		// NVDA's copy of the Destination box isn't a <select> to it.
		jd.focus = printDestination
		if jsDialogElement(jd).SelectElement || !jsDialogVOElement(jd).SelectElement {
			t.Error("Destination: SelectElement belongs on VoiceOver's copy alone")
		}
	})

	t.Run("closing", func(t *testing.T) {
		for _, c := range []struct {
			focus  jsControl
			key    string
			closes bool
			want   string
		}{
			{jsOK, "Enter", true, "Pressed Print"},
			{jsOK, "Space", true, "Pressed Print"},
			{jsCancel, "Enter", true, "Pressed Cancel"},
			{jsCancel, "Space", true, "Pressed Cancel"},
			{jsOK, "Escape", true, "Escape"},
			{jsCancel, "Escape", true, "Escape"},
			{printDestination, "Escape", true, "Escape"},
			{printDestination, "Enter", false, "does nothing"},
			{printDestination, "ArrowDown", false, "aren't simulated"},
			{jsOK, "a", false, "does nothing"},
			{jsOK, "Control+P", false, "isn't simulated"},
		} {
			a, jd := newPreview()
			jd.focus = c.focus
			msg, _, closes, nvda, vo := press(a, jd, c.key)
			if closes != c.closes || !strings.Contains(msg, c.want) || len(nvda) != 0 || len(vo) != 0 {
				t.Errorf("focus %d, %s: %q, closes %v, NVDA %q, VoiceOver %q; want %q, closes %v", c.focus, c.key, msg, closes, nvda, vo, c.want, c.closes)
			}
			if c.want == "Pressed Print" && !strings.Contains(msg, "isn't simulated") {
				t.Errorf("Print: %q doesn't say printing isn't simulated", msg)
			}
		}
	})

	t.Run("VoiceOver keys", func(t *testing.T) {
		a, jd := newPreview()
		// The cursor goes over the title and the controls in the shared tab
		// order (Windows' Print before Cancel); keyboard focus follows it onto
		// a control, which NVDA hears as a focus change.
		dest := []string{"Microsoft Print to PDF", "Destination", "menu pop-up", "collapsed", "button"}
		destNVDA := []string{"Destination", "combo box", "Microsoft Print to PDF", "collapsed"}
		for _, c := range []struct {
			key      string
			focus    jsControl
			vo, nvda []string
			want     string
		}{
			{"VO+ArrowLeft", printDestination, dest, destNVDA, "moved its cursor"},
			{"VO+ArrowLeft", printDestination, []string{"Print"}, nil, "moved its cursor"}, // the title
			{"VO+ArrowLeft", printDestination, []string{voSoundBoundary}, nil, "at the start"},
			{"VO+ArrowRight", printDestination, dest, nil, "moved its cursor"}, // focus is there already
			{"VO+ArrowRight", jsOK, []string{"Print", "button"}, []string{"Print", "button"}, "moved its cursor"},
			{"VO+ArrowRight", jsCancel, []string{"Cancel", "button"}, []string{"Cancel", "button"}, "moved its cursor"},
			{"VO+ArrowRight", jsCancel, []string{voSoundBoundary}, nil, "at the end"},
		} {
			from := len(a.said)
			msg, _, closes := jsDialogVOKey(a, jd, parseKey(c.key))
			vo, nvda := preset.VoiceOverSaid(a.said[from:]), preset.NVDASaid(a.said[from:])
			if closes || jd.focus != c.focus || !slices.Equal(vo, c.vo) || !slices.Equal(nvda, c.nvda) || !strings.Contains(msg, c.want) {
				t.Errorf("%s: focus %d, VoiceOver %q, NVDA %q, %q; want focus %d, VoiceOver %q, NVDA %q, %q", c.key, jd.focus, vo, nvda, msg, c.focus, c.vo, c.nvda, c.want)
			}
		}
		// VO+Space presses the control under the cursor.
		for _, c := range []struct {
			focus          jsControl
			accept, closes bool
			want           string
		}{
			{jsOK, true, true, "VoiceOver pressed Print"},
			{jsCancel, false, true, "VoiceOver pressed Cancel"},
			{printDestination, false, false, "pressed the print preview's Destination"},
		} {
			a, jd := newPreview()
			jd.focus = c.focus
			jd.voCursor = jsVOFocusItem(jd)
			msg, accept, closes := jsDialogVOKey(a, jd, parseKey("VO+Space"))
			if accept != c.accept || closes != c.closes || !strings.Contains(msg, c.want) {
				t.Errorf("VO+Space on %d: %q, accept %v, closes %v", c.focus, msg, accept, closes)
			}
		}
		// On the title, VO+Space does nothing.
		a, jd = newPreview()
		jd.voCursor = 0
		if msg, _, closes := jsDialogVOKey(a, jd, parseKey("VO+Space")); closes || !strings.Contains(msg, "no action") {
			t.Errorf("VO+Space on the title: %q, closes %v", msg, closes)
		}
	})

	t.Run("NVDA+B and object navigation", func(t *testing.T) {
		a, jd := newPreview()
		from := len(a.said)
		msg := jsDialogForeground(a, jd)
		want := []string{"Print", "dialog", "Destination", "combo box", "Microsoft Print to PDF", "collapsed", "Print", "button", "Cancel", "button"}
		if got := preset.NVDASaid(a.said[from:]); !reflect.DeepEqual(got, want) || !strings.Contains(msg, "print preview") || !strings.Contains(msg, "still open") {
			t.Errorf("NVDA+B: NVDA %q, want %q; result %q", got, want, msg)
		}
		if got := preset.VoiceOverSaid(a.said[from:]); len(got) != 0 {
			t.Errorf("NVDA+B: VoiceOver said %q", got)
		}
		// Object navigation, from Cancel (the last object NVDA+B read): the
		// dialog, its first child, then on to the last and past it.
		for _, c := range []struct {
			key  string
			want []string
		}{
			{"NVDA+Numpad8", []string{"Print", "dialog"}},
			{"NVDA+Numpad2", []string{"Destination", "combo box", "Microsoft Print to PDF", "collapsed"}},
			{"NVDA+Numpad6", []string{"Print", "button"}},
			{"NVDA+Numpad6", []string{"Cancel", "button"}},
			{"NVDA+Numpad6", []string{"No next"}},
		} {
			from = len(a.said)
			msg, _, closes := jsDialogReview(a, jd, reviewCommandOf(parseKey(c.key)), 0)
			if got := preset.NVDASaid(a.said[from:]); closes || !reflect.DeepEqual(got, c.want) || len(preset.VoiceOverSaid(a.said[from:])) != 0 {
				t.Errorf("%s: NVDA %q, want %q; result %q", c.key, got, c.want, msg)
			}
		}
		if jd.focus != jsOK {
			t.Errorf("object navigation moved focus to %d", jd.focus)
		}
		if got := jsDialogObjects(jd); len(got) != 4 {
			t.Errorf("objects: %d, want the dialog and its 3 controls", len(got))
		}
	})

	t.Run("Control+P", func(t *testing.T) {
		c, ok := browserKey("Control+P")
		if !ok || c.cmd != cmdPrint || c.reserved() || c.verb() != "open its print preview" {
			t.Errorf("browserKey(Control+P): %+v, %v", c, ok)
		}
		if c, ok := browserKey("Control+p"); !ok || c.cmd != cmdPrint {
			t.Errorf("browserKey(Control+p): %+v, %v", c, ok)
		}
		for _, k := range []string{"Control+Shift+P", "Alt+P", "p", "Command+Shift+P", "Command+Option+P", "Control+Command+P", "NVDA+Control+P", "VO+P"} {
			if c, ok := browserKey(k); ok && c.cmd == cmdPrint {
				t.Errorf("browserKey(%s) prints", k)
			}
		}
		// Without Chromium and a screen reader, nothing opens.
		b := &Browser{}
		if msg, err := runBrowserCommand(b, c); err != nil || !strings.Contains(msg, "nothing happened") || !strings.Contains(msg, "Control+P") || b.printAsked != "" {
			t.Errorf("no screen reader: %q, %v, asked %q", msg, err, b.printAsked)
		}
		if msg := printPreviewOpened(b); msg != nil {
			t.Errorf("no screen reader: opened %q", *msg)
		}
	})

	// Command+P is Chrome's macOS IDC_PRINT (⌘P): the same command, not
	// reserved, named Command+P in results.
	t.Run("Command+P", func(t *testing.T) {
		for _, k := range []string{"Meta+P", "Meta+p", "Command+P", "Cmd+p", "Meta+KeyP"} {
			c, ok := browserKey(k)
			if !ok || c.cmd != cmdPrint || c.reserved() {
				t.Errorf("browserKey(%s): %+v, %v", k, c, ok)
			}
		}
		b := &Browser{}
		if msg, err := runBrowserCommand(b, browserKeyCmd{cmd: cmdPrint, mac: true}); err != nil || !strings.Contains(msg, "Command+P") || !strings.Contains(msg, "nothing happened") {
			t.Errorf("Command+P, no screen reader: %q, %v", msg, err)
		}
		// With a screen reader, the key it came from is what results name.
		a := &announcer{nvda: nvdaOf(&Browser{}), gate: newDialogGate()}
		b = &Browser{announcer: a, printPreview: true}
		if msg := requestPrintPreview(b, "Command+P"); msg != "" || b.printAsked != "Command+P" {
			t.Errorf("Command+P: %q, asked %q", msg, b.printAsked)
		}
	})

	// Windows' app menu and page context menu: Print... asks for the print
	// preview as Control+P does, with no key reaching the page, focus
	// leaving the toolbar the app menu opened from. Opened, it is the same
	// dialog, said the same by both readers, the result naming the menu.
	t.Run("Windows menus", func(t *testing.T) {
		controlP := func() []preset.Announcement {
			a := &announcer{nvda: nvdaOf(&Browser{}), gate: newDialogGate()}
			openPrintPreview(a, false)
			return a.said
		}()
		for _, c := range []struct {
			what string
			open func(b *Browser)
			how  string
		}{
			{"the app menu, from the toolbar", func(b *Browser) {
				b.nvda.toolbar = &chromeToolbar{focus: tbAppMenu}
				openAppMenu(b, "Enter")
			}, "Chrome's app menu: chose Print..."},
			{"the page's context menu", func(b *Browser) {
				b.nvda.chromeMenu = newChromeMenu(contextMenuTarget{Kind: "page"}, false, false, false)
			}, "Chrome's context menu: chose Print..."},
		} {
			b := &Browser{printPreview: true}
			a := &announcer{nvda: nvdaOf(b), gate: newDialogGate(), vo: &voState{}}
			b.announcer = a
			c.open(b)
			a.said = nil
			if msg, err := chromeMenuKey(b, "p", nil); err != nil || *msg != "" || chromeMenuOpen(b) || nativeUIOpen(b.nvda) || b.printAsked != c.how {
				t.Errorf("%s: %v, %v, menu %v, Chrome's UI %v, asked %q", c.what, msg, err, chromeMenuOpen(b), nativeUIOpen(b.nvda), b.printAsked)
			}
			if len(a.said) != 0 {
				t.Errorf("%s: the menu closing said %v, want nothing before the dialog", c.what, a.said)
			}
			// printPreviewOpened opens it as for Control+P.
			a.gate.print = true
			jd := openPrintPreview(a, false)
			if !reflect.DeepEqual(a.said, controlP) {
				t.Errorf("%s: opening said %v, want Control+P's %v", c.what, a.said, controlP)
			}
			msg := printPreviewResult(jd, b.printAsked)
			if !strings.HasPrefix(msg, c.how+", and Chrome opened its print preview, a modal \"Print\" dialog") || !strings.Contains(msg, "Printing itself isn't simulated") {
				t.Errorf("%s: result %q", c.what, msg)
			}
			// Escape closes it, as after Control+P.
			if _, _, closes, nvda, vo := press(a, jd, "Escape"); !closes || len(nvda) != 0 || len(vo) != 0 {
				t.Errorf("%s: Escape closes %v, NVDA %q, VoiceOver %q", c.what, closes, nvda, vo)
			}
		}
	})

	// NVDA's feed in the dialog is unchanged by VoiceOver's: opening, Tab,
	// NVDA+T and the closing keys say what they said before.
	t.Run("NVDA's feed", func(t *testing.T) {
		a, jd := newPreview()
		var nvda []string
		nvda = append(nvda, preset.NVDASaid(a.said)...)
		for _, k := range []string{"Tab", "Tab", "Tab", "Shift+Tab", "NVDA+t"} {
			from := len(a.said)
			jsDialogKeyLocked(a, jd, parseKey(k), 0)
			nvda = append(nvda, preset.NVDASaid(a.said[from:])...)
		}
		want := []string{"Print", "dialog", "Print", "button", "Cancel", "button", "Destination", "combo box", "Microsoft Print to PDF", "collapsed", "Print", "button", "Destination", "combo box", "Microsoft Print to PDF", "collapsed", "Print"}
		if !slices.Equal(nvda, want) {
			t.Errorf("NVDA %q, want %q", nvda, want)
		}
	})

	// Opts.MacPrintPreview: the Mac's print preview, "Save as PDF" its
	// destination, so its action button is Save, where focus lands, and
	// Cancel before Save (button_strip.html.ts), in the tab order and
	// VoiceOver's walk alike. NVDA hears the same dialog in its own words.
	t.Run("Mac", func(t *testing.T) {
		newMac := func() (*announcer, *jsDialog) {
			a := &announcer{nvda: nvdaOf(&Browser{}), gate: newDialogGate()}
			a.gate.print = true
			return a, openPrintPreview(a, true)
		}
		destVO := []string{"Save as PDF", "Destination", "menu pop-up", "collapsed", "button"}
		destNVDA := []string{"Destination", "combo box", "Save as PDF", "collapsed"}

		a, jd := newMac()
		if got, want := preset.VoiceOverSaid(a.said), []string{"Print", "dialog", "Save", "button"}; !reflect.DeepEqual(got, want) {
			t.Errorf("opening: VoiceOver %q, want %q", got, want)
		}
		if got, want := preset.NVDASaid(a.said), []string{"Print", "dialog", "Save", "button"}; !reflect.DeepEqual(got, want) {
			t.Errorf("opening: NVDA %q, want %q", got, want)
		}
		if len(a.hint) == 0 || a.hint[0] != "You are currently on a button, inside of a dialog." {
			t.Errorf("opening: VoiceOver's hint %q", a.hint)
		}
		if jd.focus != jsOK || jd.title != "Print" || !jd.mac || dialogWhat(jd) != "Chrome's print preview" {
			t.Errorf("opening: focus %d, title %q, mac %v, %q", jd.focus, jd.title, jd.mac, dialogWhat(jd))
		}
		msg := printPreviewResult(jd, "Command+P")
		for _, want := range []string{"Command+P", "Focus is on its Save button", `("Save as PDF"), Cancel and Save buttons`, "Save writes no PDF", "the Mac's version", "Cancel before Save"} {
			if !strings.Contains(msg, want) {
				t.Errorf("result lacks %q: %q", want, msg)
			}
		}
		if strings.Contains(msg, "Microsoft") || strings.Contains(msg, "Windows") {
			t.Errorf("result names Windows: %q", msg)
		}

		// Tab order: Destination, Cancel, Save.
		for _, c := range []struct {
			key      string
			focus    jsControl
			nvda, vo []string
		}{
			{"Shift+Tab", jsCancel, []string{"Cancel", "button"}, []string{"Cancel", "button"}},
			{"Shift+Tab", printDestination, destNVDA, destVO},
			{"Shift+Tab", jsOK, []string{"Save", "button"}, []string{"Save", "button"}},
			{"Tab", printDestination, destNVDA, destVO},
			{"Tab", jsCancel, []string{"Cancel", "button"}, []string{"Cancel", "button"}},
			{"Tab", jsOK, []string{"Save", "button"}, []string{"Save", "button"}},
		} {
			msg, _, closes, nvda, vo := press(a, jd, c.key)
			if closes || jd.focus != c.focus || !reflect.DeepEqual(nvda, c.nvda) || !reflect.DeepEqual(vo, c.vo) || !strings.Contains(msg, "focus moved") {
				t.Errorf("%s: focus %d, NVDA %q, VoiceOver %q, %q (closes %v); want focus %d, NVDA %q, VoiceOver %q", c.key, jd.focus, nvda, vo, msg, closes, c.focus, c.nvda, c.vo)
			}
		}
		jd.focus = jsCancel
		if _, _, _, _, _ = press(a, jd, "Tab"); jd.focus != jsOK {
			t.Errorf("Tab from Cancel: focus %d, want Save", jd.focus)
		}
		if _, _, _, _, _ = press(a, jd, "Shift+Tab"); jd.focus != jsCancel {
			t.Errorf("Shift+Tab from Save: focus %d, want Cancel", jd.focus)
		}

		// VO+ArrowRight / VO+ArrowLeft: the title, Destination, Cancel, Save.
		a, jd = newMac()
		if got := jsVOItems(jd); len(got) != 4 || !got[0].isText || got[0].text != "Print" || got[1].control != printDestination || got[2].control != jsCancel || got[3].control != jsOK {
			t.Errorf("VoiceOver's items: %+v", got)
		}
		for _, c := range []struct {
			key      string
			focus    jsControl
			vo, nvda []string
			want     string
		}{
			{"VO+ArrowLeft", jsCancel, []string{"Cancel", "button"}, []string{"Cancel", "button"}, "moved its cursor"},
			{"VO+ArrowLeft", printDestination, destVO, destNVDA, "moved its cursor"},
			{"VO+ArrowLeft", printDestination, []string{"Print"}, nil, "moved its cursor"},
			{"VO+ArrowLeft", printDestination, []string{voSoundBoundary}, nil, "at the start"},
			{"VO+ArrowRight", printDestination, destVO, nil, "moved its cursor"},
			{"VO+ArrowRight", jsCancel, []string{"Cancel", "button"}, []string{"Cancel", "button"}, "moved its cursor"},
			{"VO+ArrowRight", jsOK, []string{"Save", "button"}, []string{"Save", "button"}, "moved its cursor"},
			{"VO+ArrowRight", jsOK, []string{voSoundBoundary}, nil, "at the end"},
		} {
			from := len(a.said)
			msg, _, closes := jsDialogVOKey(a, jd, parseKey(c.key))
			vo, nvda := preset.VoiceOverSaid(a.said[from:]), preset.NVDASaid(a.said[from:])
			if closes || jd.focus != c.focus || !slices.Equal(vo, c.vo) || !slices.Equal(nvda, c.nvda) || !strings.Contains(msg, c.want) {
				t.Errorf("%s: focus %d, VoiceOver %q, NVDA %q, %q; want focus %d, VoiceOver %q, NVDA %q, %q", c.key, jd.focus, vo, nvda, msg, c.focus, c.vo, c.nvda, c.want)
			}
		}
		// VoiceOver's copy of the Destination box is a <select>, NVDA's not.
		jd.focus = printDestination
		if fe := jsDialogVOElement(jd); jsDialogElement(jd).SelectElement || !fe.SelectElement || *fe.Value != "Save as PDF" {
			t.Error("Destination: SelectElement belongs on VoiceOver's copy alone, its value Save as PDF")
		}

		// Enter, Space or VO+Space on Save closes the dialog, accepted.
		for _, k := range []string{"Enter", "Space"} {
			a, jd := newMac()
			msg, accept, closes, nvda, vo := press(a, jd, k)
			if !accept || !closes || !strings.HasPrefix(msg, "Pressed Save:") || !strings.Contains(msg, "isn't simulated") || len(nvda) != 0 || len(vo) != 0 {
				t.Errorf("%s on Save: %q, accept %v, closes %v, NVDA %q, VoiceOver %q", k, msg, accept, closes, nvda, vo)
			}
		}
		a, jd = newMac()
		jd.voCursor = jsVOFocusItem(jd)
		if msg, accept, closes := jsDialogVOKey(a, jd, parseKey("VO+Space")); !accept || !closes || !strings.HasPrefix(msg, "VoiceOver pressed Save:") {
			t.Errorf("VO+Space on Save: %q, accept %v, closes %v", msg, accept, closes)
		}
		a, jd = newMac()
		jd.focus = jsCancel
		if msg, accept, closes, _, _ := press(a, jd, "Enter"); accept || !closes || !strings.Contains(msg, "Pressed Cancel") {
			t.Errorf("Enter on Cancel: %q, accept %v, closes %v", msg, accept, closes)
		}
		a, jd = newMac()
		jd.focus = printDestination
		if msg, _, closes, _, _ := press(a, jd, "ArrowDown"); closes || !strings.Contains(msg, `stays on "Save as PDF"`) || strings.Contains(msg, "(Save as PDF") {
			t.Errorf("ArrowDown on Destination: %q, closes %v", msg, closes)
		}

		// NVDA+B reads the Mac's controls in its own words, in their order.
		a, jd = newMac()
		from := len(a.said)
		msg = jsDialogForeground(a, jd)
		want := []string{"Print", "dialog", "Destination", "combo box", "Save as PDF", "collapsed", "Cancel", "button", "Save", "button"}
		if got := preset.NVDASaid(a.said[from:]); !reflect.DeepEqual(got, want) || !strings.Contains(msg, "(Destination, Cancel, Save)") {
			t.Errorf("NVDA+B: NVDA %q, want %q; result %q", got, want, msg)
		}
	})

	// With the option off (the default), the Windows dialog's results are
	// as before.
	t.Run("Windows results", func(t *testing.T) {
		a, jd := newPreview()
		if msg, _, _, _, _ := press(a, jd, "Enter"); msg != "Pressed Print: Chrome would print the page now, which isn't simulated (nothing was printed); its print preview closed, and focus went back to the page." {
			t.Errorf("Enter on Print: %q", msg)
		}
		a, jd = newPreview()
		jd.focus = printDestination
		if msg, _, _, _, _ := press(a, jd, "ArrowDown"); msg != `Chrome's print preview: the Destination combo box's other options (Save as PDF, See more…) aren't simulated, so it stays on "Microsoft Print to PDF"; the key didn't reach the page.` {
			t.Errorf("ArrowDown on Destination: %q", msg)
		}
		if msg := jsDialogForeground(a, jd); !strings.Contains(msg, "(Destination, Print, Cancel)") {
			t.Errorf("NVDA+B: %q", msg)
		}
	})
}
