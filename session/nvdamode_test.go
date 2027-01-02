package session

import (
	"reflect"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// VoiceOver is a separate program: NVDA's mode doesn't turn it off, so in
// browse mode both readers' items are kept as they are. Switching between
// browse and focus mode plays NVDA's mode sound, NVDA's alone.
func TestNVDAModeKeepsVoiceOverOn(t *testing.T) {
	b := &Browser{}
	b.announcer = &announcer{nvda: nvdaOf(b)}
	if got := NVDAMode(b); got != action.NVDAModeFocus {
		t.Errorf("initial mode = %q", got)
	}
	both := preset.Announcement{Text: "Save", VoiceOver: true, NVDA: true}
	voOnly := preset.Announcement{Text: "unchecked", VoiceOver: true}
	nvdaOnly := preset.Announcement{Text: "not checked", NVDA: true}

	appendSaid(b.announcer, both)
	if err := setNVDAMode(b, action.NVDAModeBrowse); err != nil {
		t.Fatal(err)
	}
	appendSaid(b.announcer, both, voOnly, nvdaOnly)
	if err := setNVDAMode(b, ""); err != nil { // the zero value is Focus
		t.Fatal(err)
	}
	appendSaid(b.announcer, voOnly)
	want := []preset.Announcement{
		both, {Text: "(sound: browse mode)", NVDA: true}, both, voOnly, nvdaOnly,
		{Text: "(sound: focus mode)", NVDA: true}, voOnly,
	}
	if got := b.announcer.said; !reflect.DeepEqual(got, want) {
		t.Errorf("said = %+v\nwant %+v", got, want)
	}
	if got := NVDAMode(b); got != action.NVDAModeFocus {
		t.Errorf("mode = %q, want Focus", got)
	}
	if err := setNVDAMode(b, "browse"); err == nil {
		t.Error("an unknown mode should be refused")
	}
	if got := NVDAMode(nil); got != action.NVDAModeFocus {
		t.Errorf("NVDAMode(nil) = %q", got)
	}
}

// One-key pass-through lasts one key: NVDA says "Pass next key through",
// the key isn't handled by NVDA (it reaches the page), and NVDA is back in
// the mode it was in. NVDA+F2 starts it in any mode.
func TestOneKeyPassThrough(t *testing.T) {
	b := &Browser{}
	b.announcer = &announcer{nvda: nvdaOf(b)}
	if err := setNVDAMode(b, action.NVDAModeBrowse); err != nil {
		t.Fatal(err)
	}
	b.announcer.said = nil
	if err := setNVDAMode(b, action.NVDAModeOneKeyPass); err != nil {
		t.Fatal(err)
	}
	if got := NVDAMode(b); got != action.NVDAModeOneKeyPass {
		t.Errorf("mode = %q", got)
	}
	handled, result, err := nvdaKey(b, "h")
	if err != nil || handled || result == nil || !strings.Contains(*result, `back in "Browse" mode`) {
		t.Errorf("the passed key: handled %v, result %v, err %v", handled, result, err)
	}
	if got := NVDAMode(b); got != action.NVDAModeBrowse {
		t.Errorf("after the key, mode = %q, want Browse", got)
	}
	// NVDA+F2 from focus mode, back to focus mode after one key.
	if err := setNVDAMode(b, action.NVDAModeFocus); err != nil {
		t.Fatal(err)
	}
	b.announcer.said = nil
	if handled, _, _ := nvdaKey(b, "NVDA+F2"); !handled || NVDAMode(b) != action.NVDAModeOneKeyPass {
		t.Errorf("NVDA+F2: handled %v, mode %q", handled, NVDAMode(b))
	}
	if want := []preset.Announcement{{Text: "Pass next key through", NVDA: true}}; !reflect.DeepEqual(b.announcer.said, want) {
		t.Errorf("said = %+v, want %+v", b.announcer.said, want)
	}
	if handled, _, _ := nvdaKey(b, "Tab"); handled || NVDAMode(b) != action.NVDAModeFocus {
		t.Errorf("after the key: handled %v, mode %q, want Focus", handled, NVDAMode(b))
	}
	// Chrome's address bar, new tab, home, new window, find bar and context
	// menu keys are passed on to Chrome as its other keys (perform presses
	// them, browserkeys.go), and so is a key typed in the address bar
	// (omnibox.go).
	for _, k := range []string{"Control+l", "Alt+d", "F6", "Shift+F6", "Control+t", "Control+Shift+t", "Alt+Home", "Control+n", "Control+Shift+n",
		"Control+f", "F3", "Shift+F3", "Control+g", "Control+Shift+g", "Shift+F10", "ContextMenu"} {
		if err := setNVDAMode(b, action.NVDAModeOneKeyPass); err != nil {
			t.Fatal(err)
		}
		handled, result, err := nvdaKey(b, k)
		if err != nil || handled || result == nil || !strings.Contains(*result, "passed this key") || NVDAMode(b) != action.NVDAModeFocus {
			t.Errorf("%s passed through: handled %v, result %v, err %v, mode %q", k, handled, result, err, NVDAMode(b))
		}
		if _, ok := browserKey(k); !ok {
			t.Errorf("%s passed through isn't one of Chrome's keys", k)
		}
	}
	b.nvda.omnibox = &omnibox{field: &jsDialog{kind: omniboxKind}}
	for _, k := range []string{"NVDA+F2", "h"} {
		if handled, _, _ := nvdaKey(b, k); handled != (k == "NVDA+F2") {
			t.Errorf("%s in the address bar: handled %v", k, handled)
		}
	}
	if NVDAMode(b) != action.NVDAModeFocus {
		t.Errorf("after the key typed in the address bar: mode %q, want Focus", NVDAMode(b))
	}
	b.nvda.omnibox = nil
	// Without the screen readers, it still lasts one key.
	quiet := &Browser{}
	if err := setNVDAMode(quiet, action.NVDAModeOneKeyPass); err != nil {
		t.Fatal(err)
	}
	if handled, _, _ := nvdaKey(quiet, "h"); handled || NVDAMode(quiet) != action.NVDAModeFocus {
		t.Errorf("not announcing: handled %v, mode %q", handled, NVDAMode(quiet))
	}
}

// The key NVDA passes through leaves its speech alone: it never reaches
// inputCore.executeGesture (keyboardHandler.internal_keyDownEvent returns
// first while passKeyThroughCount >= 0), so it doesn't cut off what NVDA
// said in the batch, doesn't stop a say all running (the cursor stays where
// say all took it) and, Shift, doesn't pause speech. The next key cancels
// again.
func TestOneKeyPassThroughSpeech(t *testing.T) {
	for _, k := range []string{"h", "Shift", "Control", "NVDA+h", "Enter"} {
		b := &Browser{}
		b.announcer = &announcer{nvda: nvdaOf(b)}
		a, st := b.announcer, b.announcer.nvda
		if err := setNVDAMode(b, action.NVDAModeBrowse); err != nil {
			t.Fatal(err)
		}
		startBatch(a)
		// A say all running from line 1, which it took the cursor past.
		st.line = 1
		st.sayAllMark = &sayAllMark{said: len(a.said), line: st.line}
		a.said = appendSaid(a, preset.Announcement{Text: "Line 2", NVDA: true}, preset.Announcement{Text: "Line 3", NVDA: true})
		st.line = 3
		if err := setNVDAMode(b, action.NVDAModeOneKeyPass); err != nil {
			t.Fatal(err)
		}
		st.fieldSayAllCut = true // a field say all the key before cut off
		cutOffForKey(b, k)
		for _, s := range a.said {
			if s.NVDACutOff {
				t.Errorf("%s passed: %q cut off", k, s.Text)
			}
		}
		if st.sayAllMark == nil || st.sayAllCut || st.line != 3 || st.paused != nil || !st.fieldSayAllCut {
			t.Errorf("%s passed: say all mark %v, cut %v, line %d, paused %v, field say all cut %v; want say all running on line 3, not paused",
				k, st.sayAllMark, st.sayAllCut, st.line, st.paused, st.fieldSayAllCut)
		}
		if handled, _, _ := nvdaKey(b, k); handled || NVDAMode(b) != action.NVDAModeBrowse {
			t.Fatalf("%s passed: handled %v, mode %q", k, handled, NVDAMode(b))
		}
		// Back in browse mode, a key cancels: all of it cut off, say all
		// stopped where it started.
		cutOffForKey(b, "Control")
		for _, s := range a.said[a.batchFrom:] {
			if s.NVDA && !s.NVDACutOff {
				t.Errorf("Control after %s: %q not cut off", k, s.Text)
			}
		}
		if st.sayAllMark != nil || !st.sayAllCut || st.line != 1 {
			t.Errorf("Control after %s: say all mark %v, cut %v, line %d; want say all stopped on line 1", k, st.sayAllMark, st.sayAllCut, st.line)
		}
		endBatch(a)
	}
}

// A mode change during one-key pass-through isn't a passed key: it cancels
// as NVDA+Space would.
func TestOneKeyPassThroughModeChangeCancels(t *testing.T) {
	b := &Browser{}
	b.announcer = &announcer{nvda: nvdaOf(b)}
	a := b.announcer
	if err := setNVDAMode(b, action.NVDAModeBrowse); err != nil {
		t.Fatal(err)
	}
	startBatch(a)
	a.said = appendSaid(a, preset.Announcement{Text: "Line 2", NVDA: true})
	if err := setNVDAMode(b, action.NVDAModeOneKeyPass); err != nil {
		t.Fatal(err)
	}
	a.said = appendSaid(a, preset.Announcement{Text: "after", NVDA: true})
	if err := changeNVDAMode(b, action.NVDAModeFocus); err != nil {
		t.Fatal(err)
	}
	for _, s := range a.said[a.batchFrom:] {
		if strings.HasPrefix(s.Text, "(sound") {
			continue // the new mode's sound comes after the cancel
		}
		if s.NVDA && !s.NVDACutOff {
			t.Errorf("%q not cut off by the mode change", s.Text)
		}
	}
	if NVDAMode(b) != action.NVDAModeFocus {
		t.Errorf("mode %q, want focus", NVDAMode(b))
	}
	endBatch(a)
}

// Input help says a key's name, the character it would type when that's
// different, and its command's description in the mode NVDA was in, instead
// of doing anything; NVDA+1 turns it on and off, back in the mode NVDA was in.
func TestInputHelp(t *testing.T) {
	b := &Browser{}
	b.announcer = &announcer{nvda: nvdaOf(b)}
	if err := setNVDAMode(b, action.NVDAModeBrowse); err != nil {
		t.Fatal(err)
	}
	b.announcer.said = nil
	if handled, _, _ := nvdaKey(b, "NVDA+1"); !handled || NVDAMode(b) != action.NVDAModeInputHelp {
		t.Fatalf("NVDA+1: handled %v, mode %q", handled, NVDAMode(b))
	}
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"h", []string{"h", "moves to the next heading"}},
		// Key names are spoken through NVDA's symbol processing at level all
		// (_INPUT_HELP_SPEECH_SYMBOL_LEVEL), so "NVDA+t" is said "NVDA plus
		// t", and "<", named by its key, "shift plus comma" (the comma kept,
		// as symbols.dic preserves it). A key with a script says no
		// character (_get_inputHelpCharacter): in browse mode every
		// character key has one, a quick navigation key's or, with
		// TrapNonCommandGestures on, script_trapNonCommandGesture.
		{"Shift+H", []string{"shift plus h", "moves to the previous heading"}},
		{"Shift+Z", []string{"shift plus z"}},
		{"[", []string{"left bracket"}},
		{"2", []string{"2", "Moves to the next heading at level 2"}},
		// NVDA 2025.2 and later: 1-9 (_addQuickNavHeading(range(1, 10))).
		{"9", []string{"9", "Moves to the next heading at level 9"}},
		{"Enter", []string{"enter", "Activates the current object in the document"}},
		{"ArrowDown", []string{"down arrow"}}, // no description in NVDA's source
		{"Control+Home", []string{"ctrl plus home"}},
		{"Tab", []string{"tab"}},
		{"z", []string{"z"}},
		{"NVDA+Space", []string{"NVDA plus space", nvdaGlobalCommandDocs["NVDA+space"]}},
		{"NVDA+F2", []string{"NVDA plus f 2", nvdaGlobalCommandDocs["NVDA+f2"]}},
		{"NVDA+ArrowDown", []string{"NVDA plus down arrow", nvdaGlobalCommandDocs["NVDA+downArrow"]}},
		// NVDA's commands the simulation doesn't perform are described too.
		{"NVDA+F7", []string{"NVDA plus f 7", "Lists various types of elements in this document"}},
		{"NVDA+Control+f", []string{"NVDA plus ctrl plus f", "find a text string from the current cursor position"}},
		// NVDA+F1 is described, its Log Viewer not opened.
		{"NVDA+F1", []string{"NVDA plus f 1", nvdaGlobalCommandDocs["NVDA+f1"]}},
		{"NVDA+Control+Shift+F1", []string{"NVDA plus ctrl plus shift plus f 1", nvdaGlobalCommandDocs["NVDA+control+shift+f1"]}},
		// NVDA+Control+Escape is described, the screen curtain not toggled.
		{"NVDA+Control+Escape", []string{"NVDA plus ctrl plus escape", nvdaGlobalCommandDocs["NVDA+control+escape"]}},
		// The settings panel keys are described as before, not opened.
		{"NVDA+Control+V", []string{"NVDA plus ctrl plus v", "Shows NVDA's speech settings"}},
		{"NVDA+Control+K", []string{"NVDA plus ctrl plus k", "Shows NVDA's keyboard settings"}},
		{"NVDA+Control+M", []string{"NVDA plus ctrl plus m", "Shows NVDA's mouse settings"}},
		{"<", []string{"shift plus comma,", "Moves to the start of the container element, such as a list or table"}},
		{"NVDA+Tab", []string{"NVDA plus tab", "Reports the object with focus. If pressed twice, spells the information. Pressing three times spells it using character descriptions."}},
		{"Shift+Numpad7", []string{"shift plus numpad 7", "Moves the review cursor to the top line of the current navigator object and speaks it"}},
		{"NumpadAdd", []string{"numpad plus", "Reads from the review cursor up to the end of the current text, moving the review cursor as it goes"}},
		{"NVDA+Shift+Z", []string{"NVDA plus shift plus z"}}, // the laptop layout's sleep key: nothing in the desktop layout
		// A key NVDA doesn't bind: its name only, and it doesn't reach the
		// page either, as input help keeps every key.
		{"NVDA+h", []string{"NVDA plus h"}},
		// Chrome's own keys, which NVDA binds nowhere (browserkeys.go):
		// named only, and Chrome doesn't act on them either.
		{"Alt+ArrowLeft", []string{"alt plus left arrow"}},
		{"F5", []string{"f 5"}},
		{"Control+Tab", []string{"ctrl plus tab"}},
		{"Control+w", []string{"ctrl plus w"}},
		// So are the address bar, new tab, home and new window keys.
		{"Control+l", []string{"ctrl plus l"}},
		{"Alt+d", []string{"alt plus d"}},
		{"F6", []string{"f 6"}},
		{"Shift+F6", []string{"shift plus f 6"}},
		{"Control+t", []string{"ctrl plus t"}},
		{"Control+Shift+t", []string{"ctrl plus shift plus t"}},
		{"Alt+Home", []string{"alt plus home"}},
		{"Control+n", []string{"ctrl plus n"}},
		{"Control+Shift+n", []string{"ctrl plus shift plus n"}},
		// And the find bar keys (chromeui.go).
		{"Control+f", []string{"ctrl plus f"}},
		{"F3", []string{"f 3"}},
		{"Shift+F3", []string{"shift plus f 3"}},
		{"Control+g", []string{"ctrl plus g"}},
		{"Control+Shift+g", []string{"ctrl plus shift plus g"}},
		// The NVDA key alone is "NVDA" too (mainKeyName).
		{"Insert", []string{"NVDA"}},
		// Pressed again right after, it is passed: named by its own key.
		{"NVDA", []string{"insert"}},
	} {
		b.announcer.said = nil
		handled, result, err := nvdaKey(b, c.key)
		if err != nil || !handled || result == nil || !strings.Contains(*result, "described this key") {
			t.Errorf("%s: handled %v, result %v, err %v", c.key, handled, result, err)
		}
		if got := preset.NVDASaid(b.announcer.said); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: NVDA said %q, want %q", c.key, got, c.want)
		}
		if NVDAMode(b) != action.NVDAModeInputHelp {
			t.Errorf("%s: mode %q, want input help still", c.key, NVDAMode(b))
		}
	}
	// Caps Lock as an NVDA key, alone: "NVDA", and it doesn't toggle.
	b.nvda.settings.CapsLockNVDAKey = true
	b.announcer.said = nil
	if handled, _, _ := nvdaKey(b, "CapsLock"); !handled || NVDAMode(b) != action.NVDAModeInputHelp || b.nvda.keys.capsLock {
		t.Errorf("CapsLock: handled %v, mode %q, caps lock %v", handled, NVDAMode(b), b.nvda.keys.capsLock)
	}
	if got, want := preset.NVDASaid(b.announcer.said), []string{"NVDA"}; !reflect.DeepEqual(got, want) {
		t.Errorf("CapsLock as an NVDA key: NVDA said %q, want %q", got, want)
	}
	// With another modifier, NVDA joins it with the key's name.
	b.announcer.said = nil
	if handled, _, _ := nvdaKey(b, "Shift+CapsLock"); !handled || b.nvda.keys.capsLock {
		t.Errorf("Shift+CapsLock: handled %v, caps lock %v", handled, b.nvda.keys.capsLock)
	}
	if got, want := preset.NVDASaid(b.announcer.said), []string{"shift plus NVDA"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Shift+CapsLock as an NVDA key: NVDA said %q, want %q", got, want)
	}
	// In Chrome's address bar (omnibox.go), outside the browse mode
	// document, a quick navigation key has no command to describe, and the
	// address bar's keys are named, focus staying there.
	b.nvda.omnibox = &omnibox{field: &jsDialog{kind: omniboxKind, text: []rune("http://example.com/")}, url: "http://example.com/"}
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"h", []string{"h"}},
		{"Enter", []string{"enter"}},
		{"Escape", []string{"escape"}},
		{"F6", []string{"f 6"}},
		{"Control+l", []string{"ctrl plus l"}},
	} {
		b.announcer.said = nil
		handled, result, err := nvdaKey(b, c.key)
		if err != nil || !handled || result == nil || !strings.Contains(*result, "described this key") || b.nvda.omnibox == nil {
			t.Errorf("%s in the address bar: handled %v, result %v, err %v, address bar %v", c.key, handled, result, err, b.nvda.omnibox)
		}
		if got := preset.NVDASaid(b.announcer.said); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s in the address bar: NVDA said %q, want %q", c.key, got, c.want)
		}
	}
	b.nvda.omnibox = nil
	b.nvda.settings.CapsLockNVDAKey = false
	b.announcer.said = nil
	if handled, _, _ := nvdaKey(b, "NVDA+1"); !handled || NVDAMode(b) != action.NVDAModeBrowse {
		t.Errorf("NVDA+1 again: handled %v, mode %q, want Browse", handled, NVDAMode(b))
	}
	if got, want := preset.NVDASaid(b.announcer.said), []string{"NVDA plus 1", "input help off"}; !reflect.DeepEqual(got, want) {
		t.Errorf("turning it off: NVDA said %q, want %q", got, want)
	}
	// From focus mode, a browse mode key has no command to describe.
	if err := setNVDAMode(b, action.NVDAModeFocus); err != nil {
		t.Fatal(err)
	}
	if err := setNVDAMode(b, action.NVDAModeInputHelp); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"h", []string{"h"}},
		{"Enter", []string{"enter"}},
		{"NVDA+F3", []string{"NVDA plus f 3"}},
		// The elements list works in focus mode too, and global commands do.
		{"NVDA+F7", []string{"NVDA plus f 7", "Lists various types of elements in this document"}},
		{"Numpad8", []string{"numpad 8", nvdaGlobalCommandDocs["numpad8"]}},
		// With no command, the character it types, when it sounds
		// different from the key's name, at symbol level all; a capital
		// spelled (speakSpelling), at a higher pitch.
		{"Shift+H", []string{"shift plus h", "(higher pitch)", "H"}},
		{"Shift+z", []string{"shift plus z", "(higher pitch)", "Z"}},
		{"Shift+Space", []string{"shift plus space", "space"}},
		{",", []string{"comma,"}},
		{"Shift+1", []string{"shift plus 1", "bang"}},
		{"!", []string{"shift plus 1", "bang"}},
		{"Shift+/", []string{"shift plus slash", "question"}},
		{"'", []string{"tick"}},
		{"[", []string{"left bracket"}},
	} {
		b.announcer.said = nil
		nvdaKey(b, c.key)
		if got := preset.NVDASaid(b.announcer.said); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s from focus mode: NVDA said %q, want %q", c.key, got, c.want)
		}
	}
	// A capital is spelled as NVDASettings has it: "cap H", or a beep first.
	b.nvda.settings.SayCapForCapitals = true
	b.announcer.said = nil
	nvdaKey(b, "Shift+H")
	if got, want := preset.NVDASaid(b.announcer.said), []string{"shift plus h", "(higher pitch)", "cap", "H"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Shift+H with SayCapForCapitals: NVDA said %q, want %q", got, want)
	}
	b.nvda.settings.SayCapForCapitals, b.nvda.settings.BeepForCapitals = false, true
	b.announcer.said = nil
	nvdaKey(b, "Shift+H")
	if got, want := preset.NVDASaid(b.announcer.said), []string{"shift plus h", "(higher pitch)", "(sound: capital beep)", "H"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Shift+H with BeepForCapitals: NVDA said %q, want %q", got, want)
	}
	b.nvda.settings.BeepForCapitals = false
	// The key's name and character are at level all whatever the symbol
	// level; the description keeps it.
	b.nvda.settings.SymbolLevel = preset.NVDASymbolNone
	b.announcer.said = nil
	nvdaKey(b, "Shift+1")
	if got, want := preset.NVDASaid(b.announcer.said), []string{"shift plus 1", "bang"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Shift+1 at symbol level none: NVDA said %q, want %q", got, want)
	}
	b.nvda.settings.SymbolLevel = ""
	// In on-demand speech mode NVDA speaks while input help is on
	// (speech.speak's isInputHelpActive): its own speech, and anything else
	// that comes meanwhile, such as a focus change.
	b.nvda.speech = preset.NVDASpeechOnDemand
	b.announcer.said = nil
	nvdaKey(b, "Shift+H")
	appendSaid(b.announcer, preset.Announcement{Text: "Save button", NVDA: true})
	if got, want := preset.NVDASaid(b.announcer.said), []string{"shift plus h", "(higher pitch)", "H", "Save button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("on-demand speech in input help: NVDA said %q, want %q", got, want)
	}
	b.nvda.speech = ""
	// A globalCommands script bound in Gestures: its description, over
	// NVDA's own command for the key, and nothing changes.
	b.nvda.settings.Gestures = map[string]string{
		"kb:j": "toggleReportLinks", "kb:nvda+t": "cycleParagraphStyle", "kb:nvda+alt+h": "toggleReportTableHeaders",
		"kb:nvda+alt+s": "toggleSimpleReviewMode", "kb:nvda+alt+c": "reportCaretLanguage", "kb:nvda+alt+y": "review_currentSymbol",
		"kb:nvda+alt+p": "reportActiveConfigurationProfile", "kb:nvda+alt+r": "activateReviewCursorDialog", "kb:nvda+alt+o": "reportFocusObjectLocation",
		"kb:nvda+alt+w": "mouseScrollDown", "kb:nvda+alt+b": "activateBrailleSettingsDialog", "kb:nvda+alt+i": "activateInputCompositionDialog",
		"kb:nvda+alt+d": "readLineStartToCaret", "kb:nvda+alt+e": "readCaretToLineEnd",
		"kb:nvda+alt+f": "review_readFromLineStart", "kb:nvda+alt+g": "review_readToLineEnd",
	}
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"j", []string{"j", "Toggles on and off the reporting of links"}},
		{"NVDA+t", []string{"NVDA plus t", "Cycles through paragraph navigation styles"}},
		{"NVDA+Alt+h", []string{"NVDA plus alt plus h", "Cycle through the possible modes to report table row and column headers"}},
		{"NVDA+Alt+s", []string{"NVDA plus alt plus s", "Toggles simple review mode on and off"}},
		{"NVDA+Alt+c", []string{"NVDA plus alt plus c", "Reports the language for the text under the caret. If pressed twice, presents the information in browse mode"}},
		{"NVDA+Alt+y", []string{"NVDA plus alt plus y", "Reports the symbol where the review cursor is positioned. Pressed twice, shows the symbol and the text used to speak it in browse mode"}},
		{"NVDA+Alt+p", []string{"NVDA plus alt plus p", "Reports the name of the current NVDA configuration profile"}},
		{"NVDA+Alt+r", []string{"NVDA plus alt plus r", "Shows NVDA's review cursor settings"}},
		{"NVDA+Alt+o", []string{"NVDA plus alt plus o", "Reports information about the location of the currently focused object."}},
		{"NVDA+Alt+w", []string{"NVDA plus alt plus w", "Scroll down at the mouse position"}},
		{"NVDA+Alt+b", []string{"NVDA plus alt plus b", "Shows NVDA's braille settings"}},
		{"NVDA+Alt+i", []string{"NVDA plus alt plus i", "Shows NVDA's input composition settings"}},
		{"NVDA+Alt+d", []string{"NVDA plus alt plus d", "Reads text from the beginning of the line up to the caret position. Pressing this key twice spells this text. Pressing three times spells this text using character descriptions."}},
		{"NVDA+Alt+e", []string{"NVDA plus alt plus e", "Reads text from the caret position to the end of the line. Pressing this key twice spells this text. Pressing three times spells this text using character descriptions."}},
		{"NVDA+Alt+f", []string{"NVDA plus alt plus f", "Reads the text from the beginning of the line up to the review cursor. Pressing twice spells this text. Pressing three times spells this text using character descriptions."}},
		{"NVDA+Alt+g", []string{"NVDA plus alt plus g", "Reads the text from the review cursor to the end of the line. Pressing twice spells this text. Pressing three times spells this text using character descriptions."}},
	} {
		b.announcer.said = nil
		nvdaKey(b, c.key)
		if got := preset.NVDASaid(b.announcer.said); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s bound to a global script: NVDA said %q, want %q", c.key, got, c.want)
		}
	}
	if s := b.nvda.settings; !s.ReportLinks || s.ParagraphStyle != preset.NVDAParagraphApplication || s.ReportTableHeaders != preset.NVDATableHeadersRowsAndColumns || !s.SimpleReviewMode || b.nvda.settingsPanel != nil {
		t.Errorf("input help changed settings: %+v", s)
	}
	b.nvda.settings.Gestures = nil
	// With the braille display on, each key is brailled first as a message
	// (_handleInputHelp's brailleItems): its raw display name, the
	// character when it is spoken, the description, joined with two tabs;
	// the speech is unchanged. NVDA+1 brailles its name, which "input help
	// off" replaces.
	SetNVDABraille(b, true)
	for _, c := range []struct {
		key         string
		said, shown []string
	}{
		{"Shift+1", []string{"shift plus 1", "bang"}, []string{"shift+1\t\t!"}},
		{"Shift+H", []string{"shift plus h", "(higher pitch)", "H"}, []string{"shift+h\t\tH"}},
		{"[", []string{"left bracket"}, []string{"["}}, // the character sounds as the name: not brailled either
		{"NVDA+F7", []string{"NVDA plus f 7", "Lists various types of elements in this document"}, []string{"NVDA+f7\t\tLists various types of elements"}},
		{"NVDA+1", []string{"NVDA plus 1", "input help off"}, []string{"NVDA+1", "input help off"}},
	} {
		b.announcer.said = nil
		b.nvda.keyCount++
		nvdaKey(b, c.key)
		if got := preset.NVDASaid(b.announcer.said); !reflect.DeepEqual(got, c.said) {
			t.Errorf("%s with braille: NVDA said %q, want %q", c.key, got, c.said)
		}
		if got := nvdaBrailleShownNow(b.announcer); !reflect.DeepEqual(got, c.shown) {
			t.Errorf("%s with braille: shown %q, want %q", c.key, got, c.shown)
		}
	}
	if err := setNVDAMode(b, action.NVDAModeBrowse); err != nil {
		t.Fatal(err)
	}
	nvdaKey(b, "NVDA+1")
	b.announcer.said = nil
	nvdaKey(b, "h")
	if got, want := nvdaBrailleShownNow(b.announcer), []string{"h\t\tmoves to the next heading"}; !reflect.DeepEqual(got, want) {
		t.Errorf("h with braille: shown %q, want %q", got, want)
	}
	SetNVDABraille(b, false)
	// Setting another mode turns it off.
	b.announcer.said = nil
	if err := setNVDAMode(b, action.NVDAModeBrowse); err != nil || NVDAMode(b) != action.NVDAModeBrowse {
		t.Errorf("nvdaChangeMode Browse: mode %q, err %v", NVDAMode(b), err)
	}
	if got := preset.NVDASaid(b.announcer.said); len(got) == 0 || got[0] != "input help off" {
		t.Errorf("leaving by nvdaChangeMode: NVDA said %q", got)
	}
}

// Input help catches keys alone (inputCore's isInputHelpActive): a focus
// change the page makes is handled in the mode under it, spoken as it would
// be without input help, both readers' speech the same, and input help
// stays on over the mode that leaves (a field switches browse mode to focus
// mode, so NVDA+1 then leaves NVDA in focus mode).
func TestInputHelpFocus(t *testing.T) {
	button := &preset.FocusedElement{Role: ptr("button"), Name: ptr("Save"), NodeID: 7}
	field := &preset.FocusedElement{Role: ptr("textbox"), Name: ptr("Email"), NodeID: 9}
	for _, c := range []struct {
		name         string
		from         action.NVDAMode
		fe           *preset.FocusedElement
		under, after action.NVDAMode
	}{
		{"browse, field", action.NVDAModeBrowse, field, action.NVDAModeFocus, action.NVDAModeFocus},
		{"browse, button", action.NVDAModeBrowse, button, action.NVDAModeBrowse, action.NVDAModeBrowse},
		{"focus, button", action.NVDAModeFocus, button, action.NVDAModeFocus, action.NVDAModeFocus},
	} {
		plain := &Browser{}
		plain.announcer = &announcer{nvda: nvdaOf(plain)}
		if err := setNVDAMode(plain, c.from); err != nil {
			t.Fatal(err)
		}
		plain.announcer.said = nil
		announceFocus(plain.announcer, c.fe)
		want := plain.announcer.said
		if c.from == action.NVDAModeBrowse && c.fe == field && !strings.Contains(strings.Join(preset.NVDASaid(want), " "), "(sound: focus mode)") {
			t.Fatalf("%s: without input help, NVDA said %q, want the focus mode sound", c.name, preset.NVDASaid(want))
		}

		b := &Browser{}
		b.announcer = &announcer{nvda: nvdaOf(b)}
		if err := setNVDAMode(b, c.from); err != nil {
			t.Fatal(err)
		}
		if handled, _, _ := nvdaKey(b, "NVDA+1"); !handled || NVDAMode(b) != action.NVDAModeInputHelp {
			t.Fatalf("%s: NVDA+1: handled %v, mode %q", c.name, handled, NVDAMode(b))
		}
		b.announcer.said = nil
		announceFocus(b.announcer, c.fe)
		if got := b.announcer.said; !reflect.DeepEqual(got, want) {
			t.Errorf("%s: in input help, said %+v\nwant %+v", c.name, got, want)
		}
		if NVDAMode(b) != action.NVDAModeInputHelp || b.nvda.before != c.under {
			t.Errorf("%s: mode %q over %q, want input help over %q", c.name, NVDAMode(b), b.nvda.before, c.under)
		}
		// A key then is described, and brailled, in the mode under input
		// help: h is a quick navigation key in browse mode alone.
		SetNVDABraille(b, true)
		b.announcer.said = nil
		nvdaKey(b, "h")
		wantShown := []string{"h"}
		if c.under == action.NVDAModeBrowse {
			wantShown = []string{"h\t\tmoves to the next heading"}
		}
		if got := nvdaBrailleShownNow(b.announcer); !reflect.DeepEqual(got, wantShown) {
			t.Errorf("%s: h in input help: shown %q, want %q", c.name, got, wantShown)
		}
		SetNVDABraille(b, false)
		if handled, _, _ := nvdaKey(b, "NVDA+1"); !handled || NVDAMode(b) != c.after {
			t.Errorf("%s: NVDA+1 again: handled %v, mode %q, want %q", c.name, handled, NVDAMode(b), c.after)
		}
	}
}

func TestQuickNavWording(t *testing.T) {
	for _, c := range []struct {
		key     string
		forward bool
		err     string
		doc     string
	}{
		{"h", true, "no next heading", "moves to the next heading"},
		{"k", false, "no previous link", "moves to the previous link"},
		{"3", true, "No next heading at level 3", "Moves to the next heading at level 3"},
		{"3", false, "No previous heading at level 3", "Moves to the previous heading at level 3"},
		{"8", true, "No next heading at level 8", "Moves to the next heading at level 8"},
		{"9", false, "No previous heading at level 9", "Moves to the previous heading at level 9"},
		{"e", true, "no next edit field", "moves to the next edit field"},
	} {
		if got := quickNavError(nil, c.key, c.forward); got != c.err {
			t.Errorf("error %s %v = %q, want %q", c.key, c.forward, got, c.err)
		}
		if got := quickNavDoc(nil, c.key, c.forward); got != c.doc {
			t.Errorf("doc %s %v = %q, want %q", c.key, c.forward, got, c.doc)
		}
	}
}

// NVDA's review commands on its desktop layout: the numpad, Shift for top /
// bottom and line ends, NVDA+Page Up / Down for pages, NumpadAdd for say all.
func TestReviewCommands(t *testing.T) {
	for in, want := range map[string]reviewCommand{
		"Numpad7": reviewPreviousLine, "Numpad8": reviewCurrentLine, "Numpad9": reviewNextLine,
		"Numpad4": reviewPreviousWord, "Numpad5": reviewCurrentWord, "Numpad6": reviewNextWord,
		"Numpad1": reviewPreviousCharacter, "Numpad2": reviewCurrentCharacter, "Numpad3": reviewNextCharacter,
		"Shift+Numpad7": reviewTop, "Shift+Numpad9": reviewBottom,
		"Shift+Numpad1": reviewStartOfLine, "Shift+Numpad3": reviewEndOfLine,
		"NVDA+PageUp": reviewPreviousPage, "NVDA+PageDown": reviewNextPage, "NumpadAdd": reviewSayAll,
		"NVDA+Numpad7": reviewModeNext, "NVDA+Numpad1": reviewModePrevious,
		"ArrowDown": reviewNone, "h": reviewNone, "Control+Numpad7": reviewNone, "PageDown": reviewNone,
		// A message window's and the Log Viewer's caret keys are their own.
		"Shift+ArrowRight": reviewNone, "Control+a": reviewNone, "Control+c": reviewNone, "Control+ArrowLeft": reviewNone,
	} {
		if got := reviewCommandOf(parseKey(in)); got != want {
			t.Errorf("%s: %v, want %v", in, got, want)
		}
	}
}

// Review mode remembers the mode NVDA was in, leaves VoiceOver on (also while
// its other keys act as in that mode), and setting another mode leaves it.
func TestReviewMode(t *testing.T) {
	b := &Browser{}
	b.announcer = &announcer{nvda: nvdaOf(b)}
	if err := setNVDAMode(b, action.NVDAModeReview); err != nil {
		t.Fatal(err)
	}
	st := b.nvda
	if NVDAMode(b) != action.NVDAModeReview || st.before != action.NVDAModeFocus || !st.inReview {
		t.Errorf("entering: mode %q, before %q, inReview %v", NVDAMode(b), st.before, st.inReview)
	}
	if got := preset.NVDASaid(b.announcer.said); !reflect.DeepEqual(got, []string{"Document review"}) {
		t.Errorf("entering: NVDA said %q", got)
	}
	st.mode = st.before // as while its other keys are handled
	b.announcer.said = nil
	appendSaid(b.announcer, preset.Announcement{Text: "Save", VoiceOver: true, NVDA: true})
	if got := b.announcer.said; len(got) != 1 || !got[0].VoiceOver || !got[0].NVDA {
		t.Errorf("VoiceOver should stay on in review mode: %+v", got)
	}
	st.mode = action.NVDAModeReview
	if err := setNVDAMode(b, action.NVDAModeBrowse); err != nil {
		t.Fatal(err)
	}
	if NVDAMode(b) != action.NVDAModeBrowse || st.inReview {
		t.Errorf("leaving: mode %q, inReview %v", NVDAMode(b), st.inReview)
	}
}

// NVDA+S cycles NVDA's speech mode in NVDA's order, from talk to on-demand,
// off, beeps and talk again, announcing each in talk mode, without changing
// NVDA's mode; a preset's cycle skips the modes it leaves out.
func TestSpeechModeCycle(t *testing.T) {
	b := &Browser{}
	b.announcer = &announcer{nvda: nvdaOf(b)}
	if err := setNVDAMode(b, action.NVDAModeBrowse); err != nil {
		t.Fatal(err)
	}
	for _, want := range []preset.NVDASpeechMode{preset.NVDASpeechOnDemand, preset.NVDASpeechOff, preset.NVDASpeechBeeps, preset.NVDASpeechTalk} {
		b.announcer.said = nil
		if handled, _, _ := nvdaKey(b, "NVDA+s"); !handled {
			t.Fatal("NVDA+S not handled")
		}
		if got := NVDASpeechMode(b); got != want {
			t.Errorf("speech mode = %q, want %q", got, want)
		}
		if got := preset.NVDASaid(b.announcer.said); !reflect.DeepEqual(got, []string{"Speech mode " + string(want)}) {
			t.Errorf("announced %q", got)
		}
		if NVDAMode(b) != action.NVDAModeBrowse {
			t.Errorf("NVDA's mode changed to %q", NVDAMode(b))
		}
	}
	SetNVDASpeechModes(b, []preset.NVDASpeechMode{preset.NVDASpeechTalk, preset.NVDASpeechOnDemand})
	nvdaKey(b, "NVDA+s")
	nvdaKey(b, "NVDA+s")
	if got := NVDASpeechMode(b); got != preset.NVDASpeechTalk {
		t.Errorf("Blind's cycle: after two presses %q, want talk", got)
	}
}

// The speech mode changes only what NVDA says: off drops it, beeps beeps
// once per utterance, on-demand drops it unless a reporting command speaks;
// VoiceOver's share and NVDA's mode sounds stay.
func TestSpeechFilter(t *testing.T) {
	both := preset.Announcement{Text: "Save", VoiceOver: true, NVDA: true}
	nvda := preset.Announcement{Text: "not checked", NVDA: true}
	sound := preset.Announcement{Text: "(sound: focus mode)", NVDA: true}
	for _, c := range []struct {
		mode     preset.NVDASpeechMode
		onDemand bool
		want     []preset.Announcement
	}{
		{preset.NVDASpeechTalk, false, []preset.Announcement{both, nvda, sound}},
		{preset.NVDASpeechOff, false, []preset.Announcement{{Text: "Save", VoiceOver: true}, sound}},
		{preset.NVDASpeechBeeps, false, []preset.Announcement{{Text: "Save", VoiceOver: true}, sound, {Text: "(beep)", NVDA: true}}},
		{preset.NVDASpeechOnDemand, false, []preset.Announcement{{Text: "Save", VoiceOver: true}, sound}},
		{preset.NVDASpeechOnDemand, true, []preset.Announcement{both, nvda, sound}},
	} {
		st := &nvdaState{speech: c.mode, onDemand: c.onDemand}
		if got := speechFilter(st, []preset.Announcement{both, nvda, sound}, 1); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s (on demand %v): %+v, want %+v", c.mode, c.onDemand, got, c.want)
		}
	}
	// In on-demand mode, everything is spoken while input help is on, as for
	// a speakOnDemand script (speech.speak's isInputHelpActive).
	help := &nvdaState{speech: preset.NVDASpeechOnDemand, mode: action.NVDAModeInputHelp}
	if got, want := speechFilter(help, []preset.Announcement{both, nvda, sound}, 1), []preset.Announcement{both, nvda, sound}; !reflect.DeepEqual(got, want) {
		t.Errorf("on-demand in input help: %+v, want %+v", got, want)
	}
	// In beeps, one beep per speak call: a focus change into a landmark and
	// a form is three utterances (two ancestors entered, then the element).
	st := &nvdaState{speech: preset.NVDASpeechBeeps}
	got := speechFilter(st, []preset.Announcement{nvda}, 3)
	if want := []preset.Announcement{{Text: "(beep)", NVDA: true}, {Text: "(beep)", NVDA: true}, {Text: "(beep)", NVDA: true}}; !reflect.DeepEqual(got, want) {
		t.Errorf("three utterances in beeps: %+v", got)
	}
}

// Say all's speech never reaches the synthesizer in off and beeps mode, nor
// in on-demand mode unless started from a script (speech.speak), so the
// CallbackCommand that moves the cursor never runs: the cursor stays, beeps
// mode beeps once, and say all waits until the next key, which stops it (a
// skim reading key resumes it).
func TestSayAllSpeechMode(t *testing.T) {
	for _, c := range []struct {
		mode       preset.NVDASpeechMode
		fromScript bool
		want       bool
	}{
		{preset.NVDASpeechTalk, false, false},
		{preset.NVDASpeechTalk, true, false},
		{preset.NVDASpeechOff, true, true},
		{preset.NVDASpeechBeeps, true, true},
		{preset.NVDASpeechOnDemand, true, false}, // NVDA+Down arrow, Numpad plus
		{preset.NVDASpeechOnDemand, false, true}, // a page load's
		{preset.NVDASpeechBeeps, false, true},
	} {
		if got := sayAllDropped(&nvdaState{speech: c.mode}, c.fromScript); got != c.want {
			t.Errorf("sayAllDropped(%s, from script %v) = %v", c.mode, c.fromScript, got)
		}
	}
	buf := &vbuf{lines: []vbufLine{
		{segs: []vbufSeg{{text: "One."}}},
		{segs: []vbufSeg{{text: "Two."}}},
		{segs: []vbufSeg{{text: "Three."}}},
	}}
	for _, c := range []struct {
		mode       preset.NVDASpeechMode
		fromScript bool
		want       []preset.Announcement
	}{
		{preset.NVDASpeechBeeps, true, []preset.Announcement{{Text: "(beep)", NVDA: true}}},
		{preset.NVDASpeechOff, true, nil},
		{preset.NVDASpeechOnDemand, false, nil},
	} {
		b := &Browser{}
		b.announcer = &announcer{nvda: nvdaOf(b)}
		if err := setNVDAMode(b, action.NVDAModeBrowse); err != nil {
			t.Fatal(err)
		}
		a, st := b.announcer, b.nvda
		st.speech, st.line = c.mode, 1
		a.said = nil
		if n := sayAll(a, buf, c.fromScript); n != 0 {
			t.Errorf("%s: read %d chunks", c.mode, n)
		}
		if !reflect.DeepEqual(a.said, c.want) {
			t.Errorf("%s: said %+v, want %+v", c.mode, a.said, c.want)
		}
		if st.line != 1 || st.offset != 0 || st.sayAllMark == nil || st.sayAllMark.line != 1 {
			t.Errorf("%s: cursor at %d:%d, mark %+v; want it where say all started", c.mode, st.line, st.offset, st.sayAllMark)
		}
		if st.sayAllWaiting != sayAllDocWaiting {
			t.Errorf("%s: say all isn't waiting", c.mode)
		}
		// The next key, in a later batch too, stops it, and came during it.
		st.sayAllMark = nil
		cutOffForKey(b, "ArrowDown")
		if st.sayAllWaiting != sayAllNotWaiting || !st.sayAllCut {
			t.Errorf("%s: after a key, waiting %v, sayAllCut %v", c.mode, st.sayAllWaiting, st.sayAllCut)
		}
	}
	// A profile triggered by say all (SayAllProfileTrigger) applies while it
	// reads, and is left as it stops: its symbol level, all, for say all,
	// the normal configuration's, some, by line.
	b := &Browser{}
	b.announcer = &announcer{nvda: nvdaOf(b)}
	if err := setNVDAMode(b, action.NVDAModeBrowse); err != nil {
		t.Fatal(err)
	}
	s := preset.NVDADefaults()
	p := preset.NVDAProfile{Name: "Say all", Override: []string{"SymbolLevel"}, Triggers: []preset.NVDAProfileTrigger{preset.NVDATriggerSayAll}}
	p.Settings.SymbolLevel = preset.NVDASymbolAll
	s.Profiles = []preset.NVDAProfile{p}
	SetNVDASettings(b, &s)
	a, st := b.announcer, b.nvda
	punctNodes := []cdpAXNode{axn("1", "", "RootWebArea", true, "", "2"), axn("2", "1", "StaticText", true, "Hi, you.")}
	for i := range punctNodes {
		punctNodes[i].BackendNodeID = i + 1
	}
	punct := vbufFromNodes(punctNodes, pageDOM{}, &st.settings)
	a.said = nil
	if n := sayAll(a, punct, true); n != 1 {
		t.Errorf("say all with its profile: read %d chunks", n)
	}
	if got, want := preset.NVDASaid(a.said), []string{"Hi comma, you dot."}; !reflect.DeepEqual(got, want) {
		t.Errorf("say all with its profile said %q, want %q", got, want)
	}
	if got := NVDASettings(b).SymbolLevel; got != preset.NVDASymbolSome || editedProfile(st) != nil {
		t.Errorf("after say all: symbol level %q, profile %v active", got, editedProfile(st))
	}
	a.said = nil
	speakLine(a, punct, 0)
	if got, want := preset.NVDASaid(a.said), []string{"Hi, you."}; !reflect.DeepEqual(got, want) {
		t.Errorf("by line, the normal configuration's symbol level: said %q, want %q", got, want)
	}
}

// NVDA speaks a focus change as separate utterances, as its focusEntered
// and gainFocus events do: one per ancestor focus enters, the element, and
// its active descendant.
func TestNVDAUtterances(t *testing.T) {
	field := &preset.FocusedElement{Role: strPtr("textbox"), Name: strPtr("First"), NodeID: 1,
		Context: []preset.ContextItem{{Role: "main"}, {Role: "form", Name: "Prefs"}}}
	if got := preset.NVDAUtterances(nil, field, nil); got != 3 {
		t.Errorf("into main and a form = %d, want 3", got)
	}
	next := &preset.FocusedElement{Role: strPtr("textbox"), Name: strPtr("Second"), NodeID: 2, Context: field.Context}
	if got := preset.NVDAUtterances(nil, next, field); got != 1 {
		t.Errorf("within the form = %d, want 1", got)
	}
	if got := preset.NVDAUtterances(nil, next, next); got != 0 {
		t.Errorf("unchanged = %d, want 0", got)
	}
}

// Sleep mode: "Sleep mode on", then nothing is said and every key but
// NVDA+Shift+S reaches the page; NVDA+Shift+S wakes NVDA into the mode it
// was in, "Sleep mode off".
func TestSleepMode(t *testing.T) {
	b := &Browser{}
	b.announcer = &announcer{nvda: nvdaOf(b)}
	if err := setNVDAMode(b, action.NVDAModeBrowse); err != nil {
		t.Fatal(err)
	}
	b.announcer.said = nil
	if handled, _, _ := nvdaKey(b, "NVDA+Shift+S"); !handled || NVDAMode(b) != action.NVDAModeSleep {
		t.Fatalf("NVDA+Shift+S: handled %v, mode %q", handled, NVDAMode(b))
	}
	if got := preset.NVDASaid(b.announcer.said); !reflect.DeepEqual(got, []string{"Sleep mode on"}) {
		t.Errorf("falling asleep: %q", got)
	}
	b.announcer.said = nil
	for _, k := range []string{"h", "ArrowDown", "NVDA+Space", "NVDA+s", "NVDA+1"} {
		if handled, _, _ := nvdaKey(b, k); handled {
			t.Errorf("asleep, %s was handled by NVDA", k)
		}
	}
	// Asleep NVDA says nothing and keeps no last speech; VoiceOver, which
	// sleep mode doesn't touch, says its share.
	last := b.nvda.lastSpeech
	appendSaid(b.announcer, preset.Announcement{Text: "Save", VoiceOver: true, NVDA: true}, preset.Announcement{Text: "not checked", NVDA: true})
	if want := []preset.Announcement{{Text: "Save", VoiceOver: true}}; !reflect.DeepEqual(b.announcer.said, want) || NVDAMode(b) != action.NVDAModeSleep || !reflect.DeepEqual(b.nvda.lastSpeech, last) {
		t.Errorf("asleep: said %+v, mode %q, last speech %q", b.announcer.said, NVDAMode(b), b.nvda.lastSpeech)
	}
	b.announcer.said = nil
	// A live region is spoken asleep too (NVDA's in-process hook), VoiceOver
	// on as always, and kept for NVDA+X (speakText); the speech mode still applies.
	appendLiveSaid(b.announcer, preset.Announcement{Text: "Saved", VoiceOver: true, NVDA: true})
	if want := []preset.Announcement{{Text: "Saved", VoiceOver: true, NVDA: true}}; !reflect.DeepEqual(b.announcer.said, want) || !reflect.DeepEqual(b.nvda.lastSpeech, []string{"Saved"}) {
		t.Errorf("asleep, live region: said %+v, last speech %q", b.announcer.said, b.nvda.lastSpeech)
	}
	b.nvda.speech = preset.NVDASpeechOff
	appendLiveSaid(b.announcer, preset.Announcement{Text: "Error", NVDA: true})
	if len(b.announcer.said) != 1 {
		t.Errorf("asleep, speech off, live region: said %+v", b.announcer.said)
	}
	b.nvda.speech = ""
	// With NVDA's braille display on, asleep a live region's text is
	// brailled as a message too (reportLiveRegion returns early only for
	// SLEEP_FULL; braille.handler.message doesn't check sleep), while focus
	// shows nothing (eventHandler drops gainFocus).
	SetNVDABraille(b, true)
	b.announcer.said = nil
	btnRole, btnName := "button", "Save"
	nvdaBrailleFocus(b.announcer, &preset.FocusedElement{Role: &btnRole, Name: &btnName})
	if got := nvdaBrailleShownNow(b.announcer); got != nil {
		t.Errorf("asleep, focus brailled %q", got)
	}
	nvdaBrailleLive(b.announcer, "Saved")
	if got := nvdaBrailleShownNow(b.announcer); !reflect.DeepEqual(got, []string{"Saved"}) {
		t.Errorf("asleep, live region brailled %q, want [Saved]", got)
	}
	SetNVDABraille(b, false)
	b.announcer.said = nil
	if handled, _, _ := nvdaKey(b, "NVDA+Shift+S"); !handled || NVDAMode(b) != action.NVDAModeBrowse {
		t.Errorf("waking: handled %v, mode %q, want Browse", handled, NVDAMode(b))
	}
	if got := preset.NVDASaid(b.announcer.said); !reflect.DeepEqual(got, []string{"Sleep mode off"}) {
		t.Errorf("waking: %q", got)
	}
	// NVDA+S, written with a capital as NVDA writes it, is speech mode, not
	// sleep.
	b.announcer.said = nil
	if handled, _, _ := nvdaKey(b, "NVDA+S"); !handled || NVDAMode(b) != action.NVDAModeBrowse || NVDASpeechMode(b) != preset.NVDASpeechOnDemand {
		t.Errorf("NVDA+S: handled %v, mode %q, speech %q", handled, NVDAMode(b), NVDASpeechMode(b))
	}
	b.nvda.speech = ""
	// NVDA+Shift+Z is the laptop layout's key for it; in the desktop layout
	// it's no command.
	b.announcer.said = nil
	if handled, _, _ := nvdaKey(b, "NVDA+Shift+Z"); handled || NVDAMode(b) != action.NVDAModeBrowse {
		t.Errorf("desktop NVDA+Shift+Z: handled %v, mode %q", handled, NVDAMode(b))
	}
	SetNVDAKeyboardLayout(b, preset.NVDAKeyboardLaptop)
	defer SetNVDAKeyboardLayout(b, preset.NVDAKeyboardDesktop)
	if handled, _, _ := nvdaKey(b, "Insert+Shift+Z"); !handled || NVDAMode(b) != action.NVDAModeSleep {
		t.Errorf("Insert+Shift+Z: handled %v, mode %q, want Sleep", handled, NVDAMode(b))
	}
	if handled, _, _ := nvdaKey(b, "NVDA+Shift+z"); !handled || NVDAMode(b) != action.NVDAModeBrowse {
		t.Errorf("NVDA+Shift+z waking: handled %v, mode %q, want Browse", handled, NVDAMode(b))
	}
	if got := preset.NVDASaid(b.announcer.said); !reflect.DeepEqual(got, []string{"Sleep mode on", "Sleep mode off"}) {
		t.Errorf("NVDA+Shift+Z: %q", got)
	}
	// nvdaChangeMode puts it to sleep and wakes it too.
	if err := setNVDAMode(b, action.NVDAModeSleep); err != nil || NVDAMode(b) != action.NVDAModeSleep {
		t.Errorf("nvdaChangeMode Sleep: mode %q, err %v", NVDAMode(b), err)
	}
	if err := setNVDAMode(b, action.NVDAModeFocus); err != nil || NVDAMode(b) != action.NVDAModeFocus {
		t.Errorf("nvdaChangeMode Focus: mode %q, err %v", NVDAMode(b), err)
	}
	// A page that loads while asleep gets NVDA's page load on waking, after
	// "Sleep mode off": asleep in focus mode, browse mode and its sound
	// (the title and say all need a page, see TestE2ESleepMode).
	SetNVDAKeyboardLayout(b, preset.NVDAKeyboardDesktop)
	nvdaKey(b, "NVDA+Shift+S")
	pageLoad(b.announcer, `{"focused":false}`)
	b.announcer.said = nil
	if handled, _, _ := nvdaKey(b, "NVDA+Shift+S"); !handled || NVDAMode(b) != action.NVDAModeBrowse {
		t.Errorf("waking after a load: handled %v, mode %q, want Browse", handled, NVDAMode(b))
	}
	if got := preset.NVDASaid(b.announcer.said); !reflect.DeepEqual(got, []string{"Sleep mode off", "(sound: browse mode)"}) {
		t.Errorf("waking after a load: %q", got)
	}
	// Once: the page unchanged, waking is as before.
	setNVDAMode(b, action.NVDAModeFocus)
	nvdaKey(b, "NVDA+Shift+S")
	b.announcer.said = nil
	if handled, _, _ := nvdaKey(b, "NVDA+Shift+S"); !handled || NVDAMode(b) != action.NVDAModeFocus {
		t.Errorf("waking, page unchanged: handled %v, mode %q, want Focus", handled, NVDAMode(b))
	}
	if got := preset.NVDASaid(b.announcer.said); !reflect.DeepEqual(got, []string{"Sleep mode off"}) {
		t.Errorf("waking, page unchanged: %q", got)
	}
}

// A preset that leaves out Sleep (Blind) can't reach it with the key either:
// NVDA+Shift+S does nothing, says nothing and doesn't reach the page.
func TestSleepKeyNotAllowed(t *testing.T) {
	b := &Browser{}
	b.announcer = &announcer{nvda: nvdaOf(b)}
	SetNVDAModes(b, preset.AllowedNVDAModes(preset.Blind()))
	for layout, k := range map[preset.NVDAKeyboardLayout]string{preset.NVDAKeyboardDesktop: "NVDA+Shift+S", preset.NVDAKeyboardLaptop: "NVDA+Shift+Z"} {
		SetNVDAKeyboardLayout(b, layout)
		handled, result, _ := nvdaKey(b, k)
		if !handled || NVDAMode(b) != action.NVDAModeFocus || result == nil || !strings.Contains(*result, "isn't available") {
			t.Errorf("%s (%s): handled %v, mode %q, result %v", k, layout, handled, NVDAMode(b), result)
		}
	}
	if len(b.announcer.said) != 0 {
		t.Errorf("said %+v", b.announcer.said)
	}
}

// Sleep, input help and one-key pass-through entered from review mode, or
// sleep set over input help or one-key pass-through, keep the browse mode
// NVDA was in: in NVDA none of them is a mode, and none changes the tree
// interceptor's passThrough. NVDA is back in review mode over browse mode
// (or in browse mode), and its keys, h's quick navigation with them, are
// browse mode's again. NVDA's words and the mode NVDAMode reports are as
// before.
func TestStackedModesKeepBrowseMode(t *testing.T) {
	for _, c := range []struct {
		name string
		run  func(t *testing.T, b *Browser)
		mode action.NVDAMode // reported at the end
		said []string
	}{
		{"review, sleep, wake", func(t *testing.T, b *Browser) {
			setNVDAMode(b, action.NVDAModeReview)
			b.announcer.said = nil
			if handled, _, _ := nvdaKey(b, "NVDA+Shift+S"); !handled || NVDAMode(b) != action.NVDAModeSleep {
				t.Fatalf("NVDA+Shift+S: handled %v, mode %q", handled, NVDAMode(b))
			}
			if handled, _, _ := nvdaKey(b, "NVDA+Shift+S"); !handled {
				t.Fatal("waking: not handled")
			}
		}, action.NVDAModeReview, []string{"Sleep mode on", "Sleep mode off"}},
		{"review, NVDA+1, NVDA+1", func(t *testing.T, b *Browser) {
			setNVDAMode(b, action.NVDAModeReview)
			b.announcer.said = nil
			if handled, _, _ := nvdaKey(b, "NVDA+1"); !handled || NVDAMode(b) != action.NVDAModeInputHelp {
				t.Fatalf("NVDA+1: handled %v, mode %q", handled, NVDAMode(b))
			}
			if handled, _, _ := nvdaKey(b, "NVDA+1"); !handled {
				t.Fatal("NVDA+1 again: not handled")
			}
		}, action.NVDAModeReview, []string{"input help on. Press NVDA plus 1 again to turn it off.", "NVDA plus 1", "input help off"}},
		{"review, NVDA+F2, a key", func(t *testing.T, b *Browser) {
			setNVDAMode(b, action.NVDAModeReview)
			b.announcer.said = nil
			if handled, _, _ := nvdaKey(b, "NVDA+F2"); !handled || NVDAMode(b) != action.NVDAModeOneKeyPass {
				t.Fatalf("NVDA+F2: handled %v, mode %q", handled, NVDAMode(b))
			}
			if handled, _, _ := nvdaKey(b, "Tab"); handled {
				t.Fatal("the passed key was handled")
			}
		}, action.NVDAModeReview, []string{"Pass next key through"}},
		{"input help, nvdaChangeMode Sleep, wake", func(t *testing.T, b *Browser) {
			b.announcer.said = nil
			nvdaKey(b, "NVDA+1")
			if err := setNVDAMode(b, action.NVDAModeSleep); err != nil || NVDAMode(b) != action.NVDAModeSleep {
				t.Fatalf("nvdaChangeMode Sleep: mode %q, err %v", NVDAMode(b), err)
			}
			if handled, _, _ := nvdaKey(b, "NVDA+Shift+S"); !handled {
				t.Fatal("waking: not handled")
			}
		}, action.NVDAModeBrowse, []string{"input help on. Press NVDA plus 1 again to turn it off.", "Sleep mode on", "Sleep mode off"}},
		{"pass-through, nvdaChangeMode Sleep, wake", func(t *testing.T, b *Browser) {
			b.announcer.said = nil
			nvdaKey(b, "NVDA+F2")
			if err := setNVDAMode(b, action.NVDAModeSleep); err != nil || NVDAMode(b) != action.NVDAModeSleep {
				t.Fatalf("nvdaChangeMode Sleep: mode %q, err %v", NVDAMode(b), err)
			}
			if handled, _, _ := nvdaKey(b, "NVDA+Shift+S"); !handled {
				t.Fatal("waking: not handled")
			}
		}, action.NVDAModeBrowse, []string{"Pass next key through", "Sleep mode on", "Sleep mode off"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			b := &Browser{}
			b.announcer = &announcer{nvda: nvdaOf(b)}
			if err := setNVDAMode(b, action.NVDAModeBrowse); err != nil {
				t.Fatal(err)
			}
			c.run(t, b)
			st := b.nvda
			if NVDAMode(b) != c.mode || baseMode(st) != action.NVDAModeBrowse || st.reviewBase != "" {
				t.Errorf("mode %q, base %q, review base %q: want %q over Browse", NVDAMode(b), baseMode(st), st.reviewBase, c.mode)
			}
			if got := preset.NVDASaid(b.announcer.said); !reflect.DeepEqual(got, c.said) {
				t.Errorf("NVDA said %q, want %q", got, c.said)
			}
			// h is browse mode's quick navigation key: NVDA takes it
			// (nvdaModeTakesKeys), and with a page it moves to the next
			// heading (TestE2EReviewMode).
			if !nvdaModeTakesKeys(st) {
				t.Error("h would reach the page, as in focus mode")
			}
			if c.mode == action.NVDAModeReview {
				// Leaving review mode lands in browse mode.
				if err := setNVDAMode(b, action.NVDAModeReview); err != nil {
					t.Fatal(err)
				}
				leaveReview(st)
				if NVDAMode(b) != action.NVDAModeBrowse || st.inReview {
					t.Errorf("leaving review: mode %q, inReview %v", NVDAMode(b), st.inReview)
				}
			}
		})
	}
	// From focus mode, review mode goes back over focus mode.
	b := &Browser{}
	b.announcer = &announcer{nvda: nvdaOf(b)}
	setNVDAMode(b, action.NVDAModeReview)
	nvdaKey(b, "NVDA+Shift+S")
	nvdaKey(b, "NVDA+Shift+S")
	if st := b.nvda; NVDAMode(b) != action.NVDAModeReview || baseMode(st) != action.NVDAModeFocus || nvdaModeTakesKeys(st) {
		t.Errorf("focus mode: mode %q, base %q", NVDAMode(b), baseMode(st))
	}
}

// The X, B and F searches match gecko_ia2's checkBox, button and formField
// in Chrome's buffer.
func TestQuickNavRoleSets(t *testing.T) {
	ro := preset.AXState{ReadOnly: true}
	pressed, menu := "false", "menu"
	for _, c := range []struct {
		key  string
		f    preset.BrowseField
		want bool
	}{
		{"g", preset.BrowseField{Role: "graphics-symbol", Name: "Star"}, true}, // Chromium's ROLE_SYSTEM_GRAPHIC
		{"g", preset.BrowseField{Role: "graphics-document"}, false},
		{"x", preset.BrowseField{Role: "checkbox"}, true},
		{"x", preset.BrowseField{Role: "switch"}, true},
		{"x", preset.BrowseField{Role: "menuitemcheckbox"}, false},
		{"b", preset.BrowseField{Role: "button"}, true},
		{"b", preset.BrowseField{Role: "switch"}, true},
		{"b", preset.BrowseField{Role: "checkbox"}, false},
		{"b", preset.BrowseField{Role: "button", AXState: preset.AXState{Pressed: &pressed}}, true},
		{"b", preset.BrowseField{Role: "button", AXState: preset.AXState{HasPopup: &menu}}, true},
		{"b", preset.BrowseField{Role: "button", ChromeRole: "DisclosureTriangle"}, true}, // a <summary>
		{"b", preset.BrowseField{Role: "button", ChromeRole: "ColorWell"}, false},
		{"f", preset.BrowseField{Role: "button"}, true},
		{"f", preset.BrowseField{Role: "checkbox"}, true},
		{"f", preset.BrowseField{Role: "radio"}, true},
		{"f", preset.BrowseField{Role: "switch"}, true},
		{"f", preset.BrowseField{Role: "tab"}, true},
		{"f", preset.BrowseField{Role: "listbox"}, true},
		{"f", preset.BrowseField{Role: "tree"}, true},
		{"f", preset.BrowseField{Role: "combobox"}, true},
		{"f", preset.BrowseField{Role: "textbox"}, true},
		{"f", preset.BrowseField{Role: "searchbox"}, true},
		{"f", preset.BrowseField{Role: "generic", Editable: true}, true}, // a contenteditable editor
		{"f", preset.BrowseField{Role: "spinbutton", Editable: true}, true},
		{"f", preset.BrowseField{Role: "spinbutton"}, false},
		{"f", preset.BrowseField{Role: "slider"}, false},
		{"f", preset.BrowseField{Role: "menuitemcheckbox"}, false},
		{"f", preset.BrowseField{Role: "menuitemradio"}, false},
		{"f", preset.BrowseField{Role: "treegrid"}, false},
		{"f", preset.BrowseField{Role: "link"}, false},
		{"f", preset.BrowseField{Role: "checkbox", AXState: ro}, false},
		{"f", preset.BrowseField{Role: "button", AXState: ro}, false},
		{"f", preset.BrowseField{Role: "button", ChromeRole: "ColorWell"}, false},
		{"f", preset.BrowseField{Role: "textbox", ChromeRole: "Date"}, false},
		{"f", preset.BrowseField{Role: "textbox", ChromeRole: "InputTime"}, false},
		{"f", preset.BrowseField{Role: "textbox", AXState: ro}, true},
		{"f", preset.BrowseField{Role: "combobox", AXState: ro}, true},
	} {
		if got := quickNavKeys[c.key].match(c.f); got != c.want {
			t.Errorf("%s on %s (read only %v, editable %v): %v, want %v", c.key, c.f.Role, c.f.ReadOnly, c.f.Editable, got, c.want)
		}
	}
}

// A focus change under input help is spoken with speech on demand too: input
// help is on (speech.py's isInputHelpActive), though it runs in the mode under.
func TestInputHelpFocusOnDemand(t *testing.T) {
	button := &preset.FocusedElement{Role: ptr("button"), Name: ptr("Save"), NodeID: 7}
	b := &Browser{}
	b.announcer = &announcer{nvda: nvdaOf(b)}
	if err := setNVDAMode(b, action.NVDAModeBrowse); err != nil {
		t.Fatal(err)
	}
	if handled, _, _ := nvdaKey(b, "NVDA+1"); !handled {
		t.Fatal("NVDA+1 not handled")
	}
	b.nvda.speech = preset.NVDASpeechOnDemand
	b.announcer.said = nil
	announceFocus(b.announcer, button)
	if len(preset.NVDASaid(b.announcer.said)) == 0 {
		t.Errorf("on demand, in input help, NVDA said nothing for a focus change")
	}
	if b.nvda.underInputHelp || NVDAMode(b) != action.NVDAModeInputHelp {
		t.Errorf("mode %q, underInputHelp %v", NVDAMode(b), b.nvda.underInputHelp)
	}
	// Speech on demand doesn't keep input help's braille message off the
	// display, nor its speech.
	SetNVDABraille(b, true)
	b.announcer.said = nil
	nvdaKey(b, "h")
	if got, want := preset.NVDASaid(b.announcer.said), []string{"h", "moves to the next heading"}; !reflect.DeepEqual(got, want) {
		t.Errorf("on demand, h in input help: NVDA said %q, want %q", got, want)
	}
	if got, want := nvdaBrailleShownNow(b.announcer), []string{"h\t\tmoves to the next heading"}; !reflect.DeepEqual(got, want) {
		t.Errorf("on demand, h in input help: shown %q, want %q", got, want)
	}
}
