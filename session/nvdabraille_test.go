package session

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// nvdaBrailleTestBrowser is a browser with no page whose NVDA has its
// braille display on.
func nvdaBrailleTestBrowser() (*Browser, *announcer) {
	b := &Browser{}
	a := &announcer{nvda: nvdaOf(b)}
	b.announcer = a
	SetNVDABraille(b, true)
	return b, a
}

// nvdaBrailleShownNow is what NVDA's braille display showed in a.said.
func nvdaBrailleShownNow(a *announcer) []string {
	var out []string
	for _, it := range a.said {
		if it.NVDABraille {
			out = append(out, it.Text)
		}
	}
	return out
}

// NVDA's braille display is 40 cells wide: a long line shows its first
// window, braille:scrollForward the rest, braille:scrollBack the first
// again; at either end the last region has no line to move to. A message
// up is scrolled instead; a routing key dismisses it. Asleep the keys do
// nothing; in input help they are described, the scroll keys still
// scrolling. With the display off a display key says there is none.
func TestNVDABrailleWindowKeys(t *testing.T) {
	b, a := nvdaBrailleTestBrowser()
	line := "lnk " + strings.TrimSpace(strings.Repeat("abcdefg ", 7)) + " end of it" // 69 cells
	nvdaShowBraille(a, line)
	if got := nvdaBrailleShownNow(a); !reflect.DeepEqual(got, []string{line[:35]}) {
		t.Fatalf("shown %q, want the first 40 cells' window %q", got, line[:35])
	}
	press := func(key string) string {
		t.Helper()
		a.said = nil
		handled, res, err := nvdaBrailleKey(b, key)
		if !handled || err != nil || res == nil {
			t.Fatalf("%s: handled %v, err %v", key, handled, err)
		}
		return *res
	}
	if res := press("braille:scrollForward"); !strings.Contains(res, "scrolled forward to cells 37-69 of the 69") || !reflect.DeepEqual(nvdaBrailleShownNow(a), []string{line[36:]}) {
		t.Errorf("scrollForward: %q, shown %q", res, nvdaBrailleShownNow(a))
	}
	if len(preset.NVDASaid(a.said)) != 0 {
		t.Errorf("scrollForward said %q", preset.NVDASaid(a.said))
	}
	if res := press("braille:scrollForward"); !strings.Contains(res, "has no region with lines") || nvdaBrailleShownNow(a) != nil {
		t.Errorf("scrollForward at the end: %q, shown %q", res, nvdaBrailleShownNow(a))
	}
	if res := press("Braille:ScrollBack"); !strings.Contains(res, "scrolled back to cells 1-36") || !reflect.DeepEqual(nvdaBrailleShownNow(a), []string{line[:35]}) {
		t.Errorf("scrollBack: %q, shown %q", res, nvdaBrailleShownNow(a))
	}
	if res := press("braille:scrollBack"); !strings.Contains(res, "previous line") {
		t.Errorf("scrollBack at the start: %q", res)
	}
	// A wider display shows it whole.
	SetNVDABrailleCells(b, 80)
	a.said = nil
	nvdaShowBraille(a, line+" ")
	if got := nvdaBrailleShownNow(a); !reflect.DeepEqual(got, []string{line}) {
		t.Errorf("80 cells: %q", got)
	}
	SetNVDABrailleCells(b, 0)

	// braille.textWrap: the first window, braille:scrollForward's and
	// braille:scrollBack's (_nextWindow at the window's end,
	// _set_windowEndPos), and the cell routing key 40 lands on
	// (windowPosToBufferPos: the window's last cell at most) follow the
	// window's edges.
	for _, c := range []struct {
		wrap           preset.NVDABrailleTextWrap
		first, forward string
		next, back     string
		routed         int
	}{
		{"", line[:35], "cells 37-69", line[36:], "cells 1-36", 35},
		{preset.NVDABrailleTextWrapWordBoundaries, line[:35], "cells 37-69", line[36:], "cells 1-36", 35},
		// At word or syllable boundaries: "abcdefg" split where Pyphen's
		// English (the region's default language, "en") hyphenates it,
		// "ab-", the mark after it.
		{preset.NVDABrailleTextWrapSyllableBoundaries, line[:38] + "⣀", "cells 39-69", line[38:], "cells 1-38", 37},
		// Off: all 40 cells, "abcdefg" cut with no mark.
		{preset.NVDABrailleTextWrapNone, line[:40], "cells 41-69", line[40:], "cells 1-40", 39},
		// Show mark when words are cut: 39 cells and the mark.
		{preset.NVDABrailleTextWrapMarkWordCuts, line[:39] + "⣀", "cells 40-69", line[39:], "cells 1-39", 38},
	} {
		a.nvda.settings.BrailleTextWrap = c.wrap
		a.said = nil
		nvdaShowWrite(a, nvdaBrailleWrite{text: line, cursor: -1, sel: -1, regions: []nvdaBrailleRegion{{start: 0, end: 70, kind: nvdaRegionObject}}})
		if got := nvdaBrailleShownNow(a); !reflect.DeepEqual(got, []string{c.first}) {
			t.Errorf("%q: shown %q, want %q", c.wrap, got, c.first)
		}
		if _, pos, ok := nvdaBrailleCellRegion(a, 39); !ok || pos != c.routed {
			t.Errorf("%q: routing key 40 on cell %d (%v), want %d", c.wrap, pos, ok, c.routed)
		}
		if res := press("braille:scrollForward"); !strings.Contains(res, "scrolled forward to "+c.forward+" of the 69") || !reflect.DeepEqual(nvdaBrailleShownNow(a), []string{c.next}) {
			t.Errorf("%q: scrollForward: %q, shown %q, want %s showing %q", c.wrap, res, nvdaBrailleShownNow(a), c.forward, c.next)
		}
		if res := press("braille:scrollBack"); !strings.Contains(res, "scrolled back to "+c.back+" ") || !reflect.DeepEqual(nvdaBrailleShownNow(a), []string{c.first}) {
			t.Errorf("%q: scrollBack: %q, shown %q, want %s", c.wrap, res, nvdaBrailleShownNow(a), c.back)
		}
	}
	// Scrolling back a display's width exactly with Off and Show mark when
	// words are cut, after the first blank cells with the others: back
	// from the window at cell 50 (preset.NVDABrailleWindowBack).
	for wrap, want := range map[preset.NVDABrailleTextWrap]string{"": "cells 13-", preset.NVDABrailleTextWrapNone: "cells 11-",
		preset.NVDABrailleTextWrapMarkWordCuts: "cells 11-"} {
		a.nvda.settings.BrailleTextWrap = wrap
		nvdaShowBraille(a, line)
		a.nvda.braille.pan = 50
		if res := press("braille:scrollBack"); !strings.Contains(res, "scrolled back to "+want) {
			t.Errorf("%q: scrollBack from cell 51: %q, want %s", wrap, res, want)
		}
	}
	// A message wraps as the main buffer does.
	a.nvda.settings.BrailleTextWrap = preset.NVDABrailleTextWrapNone
	a.said = nil
	messageNVDA(a, line)
	if got := nvdaBrailleShownNow(a); !reflect.DeepEqual(got, []string{line[:40]}) {
		t.Errorf("Off, a message: shown %q, want %q", got, line[:40])
	}
	a.nvda.braille.msg = false

	// At word or syllable boundaries with a real word: "cellular" (cells
	// 35-42) crosses the edge; Pyphen's English splits it cel-lu-lar, so
	// the window ends after "cel" with the mark, routing key 40 lands on
	// its last cell, and scrolling forward goes on at "lular". The language
	// is the text's at the word's start (a text region's langs: a German
	// word there has no dictionary here, so it wraps at the word), and the
	// word needs a blank cell after it in the buffer: a text region's
	// (blankAfter) for the line's last word, none for an object region's.
	a.nvda.settings.BrailleTextWrap = preset.NVDABrailleTextWrapSyllableBoundaries
	const words = "lnk Read about refreshable braille cellular and dot pins."
	en := slices.Repeat([]string{"en_US"}, 59)
	de := slices.Clone(en)
	for i := 35; i < 43; i++ {
		de[i] = "de"
	}
	for _, c := range []struct {
		name   string
		text   string
		region nvdaBrailleRegion
		first  string
		routed int
	}{
		{"object region", words, nvdaBrailleRegion{start: 0, end: 58, kind: nvdaRegionObject}, words[:38] + "⣀", 37},
		{"English text", words, nvdaBrailleRegion{start: 0, end: 58, kind: nvdaRegionBrowse, langs: en, blankAfter: true}, words[:38] + "⣀", 37},
		{"German word", words, nvdaBrailleRegion{start: 0, end: 58, kind: nvdaRegionBrowse, langs: de, blankAfter: true}, words[:34], 34},
		{"last word of a text region", words[:43], nvdaBrailleRegion{start: 0, end: 44, kind: nvdaRegionBrowse, langs: en, blankAfter: true}, words[:38] + "⣀", 37},
		{"last word of an object region", words[:43], nvdaBrailleRegion{start: 0, end: 44, kind: nvdaRegionObject}, words[:34], 34},
	} {
		a.said = nil
		nvdaShowWrite(a, nvdaBrailleWrite{text: c.text, cursor: -1, sel: -1, regions: []nvdaBrailleRegion{c.region}})
		if got := nvdaBrailleShownNow(a); !reflect.DeepEqual(got, []string{c.first}) {
			t.Errorf("syllables, %s: shown %q, want %q", c.name, got, c.first)
		}
		if _, pos, ok := nvdaBrailleCellRegion(a, 39); !ok || pos != c.routed {
			t.Errorf("syllables, %s: routing key 40 on cell %d (%v), want %d", c.name, pos, ok, c.routed)
		}
		next := c.routed + 1 // the window's end
		if res := press("braille:scrollForward"); !strings.Contains(res, fmt.Sprintf("scrolled forward to cells %d-", next+1)) || !reflect.DeepEqual(nvdaBrailleShownNow(a), []string{c.text[next:]}) {
			t.Errorf("syllables, %s: scrollForward: %q, shown %q, want %q", c.name, res, nvdaBrailleShownNow(a), c.text[next:])
		}
	}
	// A message, a TextRegion in the default language: hyphenated too.
	a.said = nil
	messageNVDA(a, words)
	if got, want := nvdaBrailleShownNow(a), []string{words[:38] + "⣀"}; !reflect.DeepEqual(got, want) {
		t.Errorf("syllables, a message: shown %q, want %q", got, want)
	}
	a.nvda.braille.msg = false
	a.nvda.settings.BrailleTextWrap = ""

	// An object region with no node routes nowhere.
	nvdaShowWrite(a, nvdaBrailleWrite{text: "Main lmk navi Home lnk", cursor: -1, sel: -1, regions: []nvdaBrailleRegion{
		{start: 0, end: 14, kind: nvdaRegionObject},
		{start: 14, end: 23, kind: nvdaRegionObject},
	}})
	if res := press("braille:routing3"); !strings.Contains(res, "no default action") {
		t.Errorf("routing on a landmark: %q", res)
	}
	if res := press("braille:routing41"); !strings.Contains(res, "has 40 cells") {
		t.Errorf("routing41: %q", res)
	}
	// braille_reportFormatting and braille_selectRange on an object's
	// region: no text there (getTextInfoForWindowPos gives none).
	said := func() []string { return preset.NVDASaid(a.said) }
	if res := press("braille:reportFormatting3"); !strings.Contains(res, "No formatting information") || !reflect.DeepEqual(said(), []string{"No formatting information"}) {
		t.Errorf("reportFormatting on a landmark: %q, NVDA %q", res, said())
	}
	if !a.nvda.braille.msg {
		t.Error("No formatting information isn't shown as a braille message (ui.message)")
	}
	a.nvda.braille.msg = false
	if res := press("braille:routing3+routing9"); !strings.Contains(res, "Neither") || !reflect.DeepEqual(said(), []string{"No selectable text under routing keys"}) {
		t.Errorf("selectRange on objects: %q, NVDA %q", res, said())
	}
	a.nvda.braille.msg = false
	for _, key := range []string{"braille:routing3+routing41", "braille:reportFormatting41"} {
		if res := press(key); !strings.Contains(res, "has 40 cells") || len(said()) != 0 {
			t.Errorf("%s: %q, NVDA %q", key, res, said())
		}
	}
	for _, key := range []string{"braille:routing3+routing3", "braille:routing3+9", "braille:reportFormatting0", "braille:reportFormatting"} {
		if res := press(key); !strings.Contains(res, "isn't a") || !strings.Contains(res, "braille:reportFormatting1 to braille:reportFormatting40") {
			t.Errorf("%s: %q", key, res)
		}
	}
	// An object's region, then the review cursor's text (object review):
	// one cell on text, then text NVDA can't select.
	nvdaShowWrite(a, nvdaBrailleWrite{text: "Main lmk abc", cursor: -1, sel: -1, regions: []nvdaBrailleRegion{
		{start: 0, end: 9, kind: nvdaRegionObject},
		{start: 9, end: 13, kind: nvdaRegionReview, offs: []int{0, 1, 2, 3}, buf: &vbuf{}},
	}})
	if res := press("braille:routing11+routing2"); !strings.Contains(res, "Only one") || !reflect.DeepEqual(said(), []string{"Selection must start and end in text"}) {
		t.Errorf("selectRange half on text: %q, NVDA %q", res, said())
	}
	a.nvda.braille.msg = false
	a.nvda.reviewMode = reviewScreen
	if res := press("braille:routing10+routing12+routing11"); !reflect.DeepEqual(said(), []string{"Unable to select text in this control"}) {
		a.nvda.reviewMode = reviewObject
		t.Errorf("selectRange in screen review: %q, NVDA %q", res, said())
	}
	a.nvda.braille.msg = false
	// The braille keyboard's modifier toggles: each said as it is held,
	// "… released" as it is let go of.
	in := &a.nvda.braille.input
	for _, c := range []struct {
		key  string
		said []string
		mods []string
	}{
		{"braille:toggleControlShift", []string{"ctrl", "shift"}, []string{"control", "shift"}},
		{"braille:toggleShift", []string{"shift released"}, []string{"control"}},
		{"braille:toggleNVDAKey", []string{"nvda"}, []string{"control", "NVDA"}},
		{"braille:toggleWindowsShift", []string{"left windows", "shift"}, []string{"control", "NVDA", "leftWindows", "shift"}},
		{"braille:toggleControlAltShift", []string{"alt", "ctrl released", "shift released"}, []string{"NVDA", "leftWindows", "alt"}},
	} {
		if res := press(c.key); !reflect.DeepEqual(said(), c.said) || !reflect.DeepEqual(in.mods, c.mods) || !strings.Contains(res, "holds") {
			t.Errorf("%s: %q, NVDA %q, held %q", c.key, res, said(), in.mods)
		}
	}
	if got := nvdaBrailleModifiedKey(in.mods, "a"); got != "NVDA+Meta+Alt+a" {
		t.Errorf("modified key %q", got)
	}
	// The next character goes with them (emulateKey), and lets go of them.
	in.cells, in.start, in.cursor, in.text = []int{1}, 0, 1, ""
	if text, ok := in.translate(false, true); text != "a" || !ok || in.mods != nil || len(in.cells) != 0 {
		t.Errorf("a with modifiers: %q %v, held %q, cells %v", text, ok, in.mods, in.cells)
	}
	// More than one character at once can't be emulated.
	in.mods = []string{"control"}
	in.cells, in.start, in.cursor, in.text = []int{0x3c, 1, 3}, 0, 3, ""
	if text, _ := in.translate(false, true); text != "" {
		t.Errorf("two characters with modifiers: %q", text)
	}
	// Text pending ends its word first, letting go of what was held.
	in.mods = []string{"control"}
	in.cells, in.start, in.cursor, in.text, in.focus = []int{1}, 1, 0, "a", focusNodeOf(a)
	if press("braille:toggleAlt"); !reflect.DeepEqual(in.mods, []string{"alt"}) || !reflect.DeepEqual(said(), []string{"alt"}) {
		t.Errorf("toggle with text pending: held %q, NVDA %q", in.mods, said())
	}
	in.flush()
	if in.mods != nil {
		t.Errorf("flushBuffer kept %q", in.mods)
	}
	nvdaShowWrite(a, nvdaBrailleWrite{text: "Main lmk navi Home lnk", cursor: -1, sel: -1, regions: []nvdaBrailleRegion{
		{start: 0, end: 14, kind: nvdaRegionObject},
		{start: 14, end: 23, kind: nvdaRegionObject},
	}})
	// A message up: scrolled, and dismissed by a routing key.
	messageNVDA(a, strings.Repeat("message ", 7))
	if res := press("braille:scrollForward"); !strings.Contains(res, "through the message") || !reflect.DeepEqual(nvdaBrailleShownNow(a), []string{"message message"}) {
		t.Errorf("scrolling a message: %q, shown %q", res, nvdaBrailleShownNow(a))
	}
	if res := press("braille:routing1"); !strings.Contains(res, "dismissed the braille message") || !reflect.DeepEqual(nvdaBrailleShownNow(a), []string{"Main lmk navi Home lnk"}) || a.nvda.braille.msg {
		t.Errorf("routing with a message up: %q, shown %q", res, nvdaBrailleShownNow(a))
	}
	// Unknown keys say what the keys are.
	if res := press("braille:wiggle"); !strings.Contains(res, "isn't one of the braille display's keys") || !strings.Contains(res, "braille:routing40") {
		t.Errorf("unknown key: %q", res)
	}
	// Each key cancels NVDA's speech first (executeGesture), as a keyboard
	// key does; the scroll keys don't with interruptSpeechWhileScrolling
	// disabled. A key the display doesn't have isn't a gesture.
	cuts := func(key string) bool {
		t.Helper()
		a.batching, a.batchFrom = true, 0
		defer func() { a.batching = false }()
		a.said = []preset.Announcement{{Text: "speaking", NVDA: true}}
		if _, _, err := nvdaBrailleKey(b, key); err != nil {
			t.Fatalf("%s: %v", key, err)
		}
		return a.said[0].NVDACutOff
	}
	for key, want := range map[string]bool{"braille:scrollForward": true, "braille:scrollBack": true, "braille:toFocus": true,
		"braille:routing2": true, "braille:routing41": false, "braille:wiggle": false,
		"braille:reportFormatting2": true, "braille:routing2+routing5": true, "braille:routing2+routing41": false,
		"braille:toggleShift": true} {
		if got := cuts(key); got != want {
			t.Errorf("%s cut speech off: %v, want %v", key, got, want)
		}
	}
	set := NVDASettings(b)
	set.BrailleInterruptSpeechWhileScrolling = preset.NVDABoolFlagDisabled
	SetNVDASettings(b, &set)
	for key, want := range map[string]bool{"braille:scrollForward": false, "braille:scrollBack": false, "braille:toFocus": true} {
		if got := cuts(key); got != want {
			t.Errorf("interruptSpeechWhileScrolling disabled: %s cut speech off: %v, want %v", key, got, want)
		}
	}
	// In input help too (the speech effect comes before input help).
	nvdaKey(b, "NVDA+1")
	if cuts("braille:scrollForward") || !cuts("braille:routing2") {
		t.Error("input help, interruptSpeechWhileScrolling disabled: scrollForward cut speech, or routing2 didn't")
	}
	nvdaKey(b, "NVDA+1")
	set.BrailleInterruptSpeechWhileScrolling = ""
	SetNVDASettings(b, &set)
	if !cuts("braille:scrollForward") {
		t.Error("interruptSpeechWhileScrolling default: scrollForward didn't cut speech off")
	}
	// Input help: described, the scroll keys still scrolling.
	nvdaKey(b, "NVDA+1")
	// Each is brailled as a message first (_handleInputHelp): the
	// gesture's displayName (BrailleDisplayGesture's id and cells, a
	// braille keyboard gesture's dots), two tabs, the description.
	if res := press("braille:routing2"); !strings.Contains(res, "described") || !reflect.DeepEqual(preset.NVDASaid(a.said), []string{"Routes the cursor to or activates the object under this braille cell"}) {
		t.Errorf("input help, routing: %q, NVDA %q", res, preset.NVDASaid(a.said))
	}
	if got, want := nvdaBrailleShownNow(a), []string{"routing2\t\tRoutes the cursor to or"}; !reflect.DeepEqual(got, want) {
		t.Errorf("input help, routing: shown %q, want %q", got, want)
	}
	if press("braille:dots1+2"); !reflect.DeepEqual(preset.NVDASaid(a.said), []string{"dot 1 2", "Inputs braille dots via the braille keyboard"}) {
		t.Errorf("input help, dots: NVDA %q", preset.NVDASaid(a.said))
	}
	if got, want := nvdaBrailleShownNow(a), []string{"dot 1 2\t\tInputs braille dots via the"}; !reflect.DeepEqual(got, want) {
		t.Errorf("input help, dots: shown %q, want %q", got, want)
	}
	// The simulation's stand-ins for bk:dot7, bk:dot8 and both, and a
	// zero-padded cell number, are named as NVDA names them.
	for key, prefix := range map[string]string{
		"braille:enter":                "dot 8\t\t",
		"braille:eraseLastCell":        "dot 7\t\t",
		"braille:translate":            "dot 7 8\t\t",
		"braille:routing02+routing005": "multiRouting2+5\t\t",
	} {
		press(key)
		if got := nvdaBrailleShownNow(a); len(got) != 1 || !strings.HasPrefix(got[0], prefix) {
			t.Errorf("input help, %s: shown %q, want prefix %q", key, got, prefix)
		}
	}
	if res := press("braille:scrollBack"); strings.Contains(res, "described") {
		t.Errorf("input help, scrollBack (bypassInputHelp): %q", res)
	}
	for key, want := range map[string][2]string{
		"braille:reportFormatting2": {"Reports formatting info for the text under this braille cell", "reportFormatting2\t\tReports formatting"},
		"braille:routing2+routing5": {"Selects the text from the first up to the last braille cell", "multiRouting2+5\t\tSelects the text from"},
		"braille:nextLine":          {"Moves the braille display to the next line", "nextLine\t\tMoves the braille display to"},
	} {
		if res := press(key); !strings.Contains(res, "described") || !reflect.DeepEqual(preset.NVDASaid(a.said), []string{want[0]}) {
			t.Errorf("input help, %s: %q, NVDA %q", key, res, preset.NVDASaid(a.said))
		}
		if got := nvdaBrailleShownNow(a); !reflect.DeepEqual(got, []string{want[1]}) {
			t.Errorf("input help, %s: shown %q, want %q", key, got, []string{want[1]})
		}
	}
	// The toggles still run (bypassInputHelp).
	a.nvda.braille.input.mods = nil
	if res := press("braille:toggleControl"); !strings.Contains(res, "input help too") || !reflect.DeepEqual(preset.NVDASaid(a.said), []string{"ctrl"}) {
		t.Errorf("input help, toggleControl: %q, NVDA %q", res, preset.NVDASaid(a.said))
	}
	nvdaKey(b, "NVDA+1")
	// Asleep: nothing.
	if err := setNVDAMode(b, action.NVDAModeSleep); err != nil {
		t.Fatal(err)
	}
	if res := press("braille:scrollForward"); !strings.Contains(res, "asleep") || len(a.said) != 0 {
		t.Errorf("asleep: %q, %+v", res, a.said)
	}
	if cuts("braille:scrollForward") {
		t.Error("asleep, scrollForward cut speech off")
	}
	for _, key := range []string{"braille:toggleShift", "braille:reportFormatting2", "braille:routing2+routing5"} {
		held := slices.Clone(a.nvda.braille.input.mods)
		if res := press(key); !strings.Contains(res, "asleep") || len(a.said) != 0 || !reflect.DeepEqual(a.nvda.braille.input.mods, held) {
			t.Errorf("asleep, %s: %q, %+v", key, res, a.said)
		}
	}
	// Asleep a live region's text is still a braille message
	// (reportLiveRegion stops only for SLEEP_FULL), but not an alert,
	// ariaNotify or a script's ui.message (Chrome's sleeping appModule's),
	// nor with the braille mode on speech output, Show messages Disabled or
	// NVDA exited.
	a.said = nil
	alertRole, alertName := "alert", "Saved"
	nvdaBrailleAlert(a, &preset.FocusedElement{Role: &alertRole, Name: &alertName})
	nvdaBrailleMessage(a, "Saved")
	if got := nvdaBrailleShownNow(a); got != nil {
		t.Errorf("asleep, alert and message brailled %q", got)
	}
	nvdaBrailleLive(a, "Saved")
	if got := nvdaBrailleShownNow(a); !reflect.DeepEqual(got, []string{"Saved"}) {
		t.Errorf("asleep, live region brailled %q, want [Saved]", got)
	}
	show := a.nvda.settings.BrailleShowMessages
	for name, set := range map[string]func(on bool){
		"speech output": func(on bool) { a.nvda.brailleConf.speechOutput = on },
		"messages disabled": func(on bool) {
			a.nvda.settings.BrailleShowMessages = show
			if on {
				a.nvda.settings.BrailleShowMessages = preset.NVDABrailleMessagesDisabled
			}
		},
		"exited": func(on bool) { a.nvda.exited = on },
	} {
		set(true)
		a.said = nil
		nvdaBrailleLive(a, "Error")
		if got := nvdaBrailleShownNow(a); got != nil {
			t.Errorf("asleep, %s: live region brailled %q", name, got)
		}
		set(false)
	}
	a.said = nil
	setNVDAMode(b, action.NVDAModeFocus)
	// The braille mode on speech output: nothing.
	a.nvda.brailleConf.speechOutput = true
	for _, key := range []string{"braille:toggleShift", "braille:reportFormatting2", "braille:routing2+routing5"} {
		if res := press(key); !strings.Contains(res, "speech output") || len(preset.NVDASaid(a.said)) != 0 {
			t.Errorf("speech output, %s: %q, NVDA %q", key, res, preset.NVDASaid(a.said))
		}
	}
	a.nvda.brailleConf.speechOutput = false
	// The display off: none.
	SetNVDABraille(b, false)
	if res := press("braille:scrollForward"); !strings.Contains(res, "There is no braille display") {
		t.Errorf("display off: %q", res)
	}
	for _, key := range []string{"braille:toggleShift", "braille:reportFormatting2", "braille:routing2+routing5"} {
		if res := press(key); !strings.Contains(res, "There is no braille display") || len(a.said) != 0 {
			t.Errorf("display off, %s: %q", key, res)
		}
	}
	// Not a display key: not handled.
	if handled, _, _ := nvdaBrailleKey(b, "ArrowDown"); handled {
		t.Error("ArrowDown handled as a braille display key")
	}
}

// Formatting display Tags (getFormatFieldBraille's _getFormattingTags):
// browse mode's line has each run's formatting tags before it where its
// formatting changes from the run before, bold's and a spelling error's,
// mapped to the run's start; Liblouis, the default, shows none. The
// document's format field cache is kept across lines and renderings: a line
// whose last run is bold, shown again, starts with bold's end tag.
func TestNVDABrailleFormattingTags(t *testing.T) {
	_, a := nvdaBrailleTestBrowser()
	nodes := []cdpAXNode{
		axn("1", "", "RootWebArea", true, "", "2", "6"),
		axn("2", "1", "paragraph", false, "", "3", "4", "5"),
		axn("3", "2", "StaticText", true, "Some"),
		axn("4", "2", "StaticText", true, "bold"),
		axn("5", "2", "StaticText", true, "text"),
		axn("6", "1", "paragraph", false, "", "7"),
		axn("7", "6", "StaticText", true, "teh cat"),
	}
	for i := range nodes {
		nodes[i].BackendNodeID = i + 1
	}
	dom := pageDOM{
		display: map[int]string{2: "block", 6: "block"},
		formats: map[int]preset.TextFormat{3: {}, 4: {Bold: true}, 5: {}, 7: {}},
		marks:   map[int]markedText{7: {text: "teh cat", runs: []markRun{{start: 0, end: 3, marks: textMarks{spelling: true}}}}},
	}
	def := preset.NVDADefaults()
	if buf := vbufFromNodes(nodes, dom, &def); nvdaBrailleLineText(a, buf, 0) != "Some bold text" || nvdaBrailleLineText(a, buf, 1) != "teh cat" {
		t.Errorf("Liblouis: %q, %q", nvdaBrailleLineText(a, buf, 0), nvdaBrailleLineText(a, buf, 1))
	}
	set := preset.NVDADefaults()
	set.BrailleFontFormattingDisplay = preset.NVDAFontFormattingTags
	preset.SetNVDAFontAttributeReporting(&set, 3) // speech and braille
	preset.SetNVDASpellingErrorFlags(&set, 5)
	buf := vbufFromNodes(nodes, dom, &set)
	text, offs, content := nvdaBrailleLineCells(a, buf, 0, nil)
	if want := "Some ⣋⠃⣙ bold ⣋⡃⣙ text"; text != want {
		t.Errorf("bold: %q, want %q", text, want)
	}
	// "Some" 0-3; bold's tag and the blank cells around it map to "bold"
	// (5), its end tag's to "text" (10); none of them is content.
	wantOffs := []int{0, 1, 2, 3, 5, 5, 5, 5, 5, 5, 6, 7, 8, 10, 10, 10, 10, 10, 10, 11, 12, 13}
	if !reflect.DeepEqual(offs, wantOffs) || content[4] || content[6] || !content[9] || content[16] || !content[18] {
		t.Errorf("bold's offsets %v (content %v), want %v", offs, content, wantOffs)
	}
	if got, want := nvdaBrailleLineText(a, buf, 1), "⣋⠑⣙ teh ⣋⡑⣙ cat"; got != want {
		t.Errorf("misspelt word: %q, want %q", got, want)
	}
	// The document's cache: "text" isn't bold, so the next line has no end
	// tag; a line ending in bold, then shown again, starts with its end.
	var fc preset.NVDABrailleFormatCache
	if got, _, _ := nvdaBrailleLineCells(a, buf, 0, &fc); got != "Some ⣋⠃⣙ bold ⣋⡃⣙ text" {
		t.Errorf("first rendering: %q", got)
	}
	if got, _, _ := nvdaBrailleLineCells(a, buf, 1, &fc); got != "⣋⠑⣙ teh ⣋⡑⣙ cat" {
		t.Errorf("next line: %q", got)
	}
	fc = preset.NVDABrailleFormatCache{Last: preset.TextFormat{Bold: true}, Seen: true}
	if got, want := nvdaBrailleLineText(a, buf, 1), "⣋⠑⣙ teh ⣋⡑⣙ cat"; got != want {
		t.Errorf("a line alone: %q, want %q", got, want)
	}
	if got, want := func() string { s, _, _ := nvdaBrailleLineCells(a, buf, 1, &fc); return s }(), "⣋⡃⠑⣙ teh ⣋⡑⣙ cat"; got != want {
		t.Errorf("after a bold run: %q, want %q", got, want)
	}
	// Browse mode's display keeps the document's cache.
	a.nvda.braille.docFormat = preset.NVDABrailleFormatCache{}
	nvdaBrailleLine(a, buf, 0, 0, false)
	nvdaBrailleLine(a, buf, 0, 0, false)
	if got := preset.NVDABrailleCellsOf(a.nvda.braille.raw); got != "Some ⣋⠃⣙ bold ⣋⡃⣙ text" {
		t.Errorf("shown again: %q", got)
	}
}

// A link's own text is a format field like any text: bold ending before
// the link's text puts the end tag after the link's field text, and a bold
// link has its tags around its text.
func TestNVDABrailleFormattingTagsLink(t *testing.T) {
	_, a := nvdaBrailleTestBrowser()
	nodes := []cdpAXNode{
		axn("1", "", "RootWebArea", true, "", "2"),
		axn("2", "1", "paragraph", false, "", "3", "4", "6"),
		axn("3", "2", "StaticText", true, "Bold"),
		axn("4", "2", "link", false, "link", "5"),
		axn("5", "4", "StaticText", true, "link"),
		axn("6", "2", "StaticText", true, "tail"),
	}
	for i := range nodes {
		nodes[i].BackendNodeID = i + 1
	}
	dom := pageDOM{
		display: map[int]string{2: "block"},
		formats: map[int]preset.TextFormat{3: {Bold: true}, 5: {}, 6: {}},
	}
	set := preset.NVDADefaults()
	set.BrailleFontFormattingDisplay = preset.NVDAFontFormattingTags
	preset.SetNVDAFontAttributeReporting(&set, 3)
	buf := vbufFromNodes(nodes, dom, &set)
	got := nvdaBrailleLineText(a, buf, 0)
	if !strings.Contains(got, "⣋⡃⣙ link") || strings.Index(got, "⣋⡃⣙") < strings.Index(got, "lnk") {
		t.Errorf("bold then link: %q, want the end tag after the link's field text, before \"link\"", got)
	}
	dom.formats[3], dom.formats[5] = preset.TextFormat{}, preset.TextFormat{Bold: true}
	buf = vbufFromNodes(nodes, dom, &set)
	got = nvdaBrailleLineText(a, buf, 0)
	if strings.Count(got, "⣋⠃⣙") != 1 || strings.Index(got, "⣋⠃⣙") < strings.Index(got, "lnk") {
		t.Errorf("bold link: %q, want a start tag after the link's field text", got)
	}
	// Mixed formatting inside a link: a run per text node.
	nodes = []cdpAXNode{
		axn("1", "", "RootWebArea", true, "", "2"),
		axn("2", "1", "paragraph", false, "", "3", "4"),
		axn("3", "2", "StaticText", true, "z"),
		axn("4", "2", "link", false, "plain strong", "5", "6"),
		axn("5", "4", "StaticText", true, "plain"),
		axn("6", "4", "StaticText", true, "strong"),
	}
	for i := range nodes {
		nodes[i].BackendNodeID = i + 1
	}
	dom = pageDOM{
		display: map[int]string{2: "block"},
		formats: map[int]preset.TextFormat{3: {}, 5: {}, 6: {Bold: true}},
	}
	buf = vbufFromNodes(nodes, dom, &set)
	got = nvdaBrailleLineText(a, buf, 0)
	if !strings.Contains(got, "plain ⣋⠃⣙ strong") {
		t.Errorf("mixed link: %q, want the bold start tag between plain and strong", got)
	}
}

// The review cursor's line: marked with cursorShapeReview (dot 8) under
// its cell, each field's text before its content; a routing key on a
// character moves the review cursor there, nothing said; on the cursor's
// cell again it would activate. The browse mode caret's line is marked
// with cursorShapeFocus (dots 7-8).
func TestNVDABrailleReviewRouting(t *testing.T) {
	b, a := nvdaBrailleTestBrowser()
	nodes := []cdpAXNode{
		axn("1", "", "RootWebArea", true, "", "2"),
		axn("2", "1", "paragraph", false, "", "3", "4", "6"),
		axn("3", "2", "StaticText", true, "Go"),
		axn("4", "2", "link", false, "Home", "5"),
		axn("5", "4", "StaticText", true, "Home"),
		axn("6", "2", "StaticText", true, "now"),
	}
	for i := range nodes {
		nodes[i].BackendNodeID = i + 1
	}
	buf := vbufFromNodes(nodes, pageDOM{}, nil)
	if len(buf.lines) == 0 {
		t.Fatal("no lines")
	}
	text, offs, content := nvdaBrailleLineCells(a, buf, 0, nil)
	if text != "Go lnk Home now" {
		t.Fatalf("line %q", text)
	}
	// "Go" 0-1, its space 2 (content), "lnk" maps to Home's start (3),
	// "Home" 3-6, "now" 8-10.
	wantOffs := []int{0, 1, 3, 3, 3, 3, 3, 3, 4, 5, 6, 7, 8, 9, 10}
	if !reflect.DeepEqual(offs, wantOffs) || content[3] || !content[0] || !content[7] {
		t.Errorf("offsets %v (content %v), want %v", offs, content, wantOffs)
	}
	st := a.nvda
	// Browse mode's caret on "Home": dots 7-8 under its first cell.
	nvdaBrailleLine(a, buf, 0, 3, false)
	if got := nvdaBrailleShownNow(a); !reflect.DeepEqual(got, []string{"Go lnk Home now\n       ⣀"}) {
		t.Errorf("browse mode caret: %q", got)
	}
	// The review cursor at its start: dot 8.
	a.said = nil
	withReview(st, func() {
		setCursor(st, buf, 0, 0)
		nvdaBrailleLine(a, buf, 0, 0, false)
	})
	if got := nvdaBrailleShownNow(a); !reflect.DeepEqual(got, []string{"Go lnk Home now\n⢀"}) {
		t.Errorf("review cursor: %q", got)
	}
	// Routing key 13 is on "n" of "now" (cell 12, offset 8 of "Go Home now").
	a.said = nil
	handled, res, err := nvdaBrailleKey(b, "braille:routing13")
	if !handled || err != nil || res == nil || !strings.Contains(*res, "routed its review cursor") || !strings.Contains(*res, "Nothing was said") {
		t.Fatalf("routing13: %v %v %v", handled, res, err)
	}
	if got := nvdaBrailleShownNow(a); !reflect.DeepEqual(got, []string{"Go lnk Home now\n            ⢀"}) || len(preset.NVDASaid(a.said)) != 0 {
		t.Errorf("after routing: %q, NVDA %q", got, preset.NVDASaid(a.said))
	}
	if st.review.offset != 8 || st.braille.reviewing {
		t.Errorf("review cursor at %d (reviewing %v), want 8", st.review.offset, st.braille.reviewing)
	}
	// The review cursor's text is a TextInfoRegion's: both routing keys on
	// it, in screen review (DisplayModelTextInfo can't updateSelection),
	// "Unable to select text in this control", whichever order they come in.
	objectReview := st.reviewMode
	st.reviewMode = reviewScreen
	for _, key := range []string{"braille:routing13+routing1", "braille:routing1+routing40"} {
		a.said = nil
		handled, res, err = nvdaBrailleKey(b, key)
		if !handled || err != nil || res == nil || !reflect.DeepEqual(preset.NVDASaid(a.said), []string{"Unable to select text in this control"}) {
			t.Errorf("%s in screen review: %v %v, NVDA %q", key, res, err, preset.NVDASaid(a.said))
		}
		st.braille.msg = false
		if st.review.offset != 8 || st.sel != nil {
			t.Errorf("%s moved the review cursor (%d) or selected %+v", key, st.review.offset, st.sel)
		}
	}
	// Object review: the navigator object's text can be selected, with no
	// page here nothing happens, and nothing is said.
	st.reviewMode = objectReview
	a.said = nil
	if _, res, err = nvdaBrailleKey(b, "braille:routing13+routing1"); err != nil || len(preset.NVDASaid(a.said)) != 0 {
		t.Errorf("routing keys in object review: %v %v, NVDA %q", res, err, preset.NVDASaid(a.said))
	}
	st.braille.msg = false
	// Its formatting (with no page to ask, none).
	a.said = nil
	if _, res, err = nvdaBrailleKey(b, "braille:reportFormatting4"); err != nil || !reflect.DeepEqual(preset.NVDASaid(a.said), []string{"No formatting information"}) {
		t.Errorf("reportFormatting on the review cursor's text: %v %v, NVDA %q", res, err, preset.NVDASaid(a.said))
	}
	st.braille.msg = false
	// speakOnNavigatingByUnit: speech cancelled, then the line read as
	// moving by line reads it (speakLine).
	a.batching, a.batchFrom = true, 0
	a.said = nil
	sayNVDA(a, "speaking")
	nvdaBrailleCancelSpeech(a) // the key does it before the cursor moves
	withReview(st, func() { nvdaBrailleSpeakLine(a, buf, nil) })
	a.batching = false
	if !a.said[0].NVDACutOff || a.said[1].NVDACutOff {
		t.Errorf("speakOnNavigatingByUnit: the speech before not cut off, or the line cut off: %+v", a.said)
	}
	spoken := a.said[1:]
	a.said = nil
	withReview(st, func() {
		st.stack = nil
		speakLine(a, buf, 0)
	})
	if got, want := preset.NVDASaid(spoken), preset.NVDASaid(a.said); !reflect.DeepEqual(got, want) || len(want) == 0 {
		t.Errorf("speakOnNavigatingByUnit said %q, want the line %q", got, want)
	}
}

// Braille keyboard input's back-translation (en-ueb-g1): letters,
// capital and number signs, a space ending the number.
func TestNVDABrailleBackTranslate(t *testing.T) {
	cells := func(ds ...string) []int {
		var out []int
		for _, d := range ds {
			out = append(out, int(voBrailleChordFor(d, false).dots))
		}
		return out
	}
	for _, c := range []struct {
		in   []int
		want string
	}{
		{cells("125", "15", "123", "123", "135"), "hello"},
		{cells("6", "1", "12"), "Ab"},
		{append(cells("3456", "1", "12"), append([]int{0}, cells("1")...)...), "12 a"},
		{cells("3456"), ""},
		{cells("1", "78"), "a⣀"},
	} {
		if got := nvdaBrailleBackTranslate(c.in); got != c.want {
			t.Errorf("%v: %q, want %q", c.in, got, c.want)
		}
	}
	// The number sign makes no text: kept untranslated, spoken as its dots.
	_, a := nvdaBrailleTestBrowser()
	in := &a.nvda.braille.input
	in.cells = cells("3456")
	in.cursor = 1
	if text, ok := in.translate(false, true); text != "" || ok {
		t.Errorf("number sign: %q %v", text, ok)
	}
	in.cells = append(in.cells, cells("1")...)
	in.cursor = 2
	if text, ok := in.translate(false, true); text != "1" || !ok || in.start != 2 || in.cursor != 0 {
		t.Errorf("then a: %q %v (start %d, cursor %d)", text, ok, in.start, in.cursor)
	}
	if got := nvdaBrailleUntranslated(a); got != "" {
		t.Errorf("untranslated after the digit: %q", got)
	}
}

// restoreWindow finds the window's start again in the region it was in: a
// multiline field's second line shown alone (hidePreviousRegions), its
// window at its start, is at the text region's start again when the
// first line brings its properties back.
func TestNVDABrailleRestoreWindow(t *testing.T) {
	field := nvdaBrailleRegion{start: 0, end: 4, kind: nvdaRegionField, node: 7}
	st := &nvdaBrailleState{shown: "two", pan: 0, regions: []nvdaBrailleRegion{field}}
	back := []nvdaBrailleRegion{{start: 0, end: 14, kind: nvdaRegionObject, node: 7}, {start: 14, end: 18, kind: nvdaRegionField, node: 7}}
	if got := nvdaBrailleRestoreWindow(st, back, "Notes mln edt one", 14); got != 14 {
		t.Errorf("restored at %d, want 14", got)
	}
	// A position the region no longer has: its start.
	st.pan = 3
	short := []nvdaBrailleRegion{{start: 5, end: 7, kind: nvdaRegionField, node: 7}}
	if got := nvdaBrailleRestoreWindow(st, short, "abcd x", 5); got != 5 {
		t.Errorf("restored at %d, want 5", got)
	}
	// A region gone: the last region's start.
	if got := nvdaBrailleRestoreWindow(st, []nvdaBrailleRegion{{start: 2, end: 9, kind: nvdaRegionObject, node: 8}}, "ab cdefg", 2); got != 2 {
		t.Errorf("restored at %d, want 2", got)
	}
}

// A focused rich text editor's line in focus mode has its control fields'
// braille in it, as browse mode's line has (TextInfoRegion.
// _addTextWithFields over Chromium's compound text), only the fields inside
// the editor (the editor itself none): a heading's "h2", a link's "lnk", a
// list's "lst" and "lst end". The cursor stays under the caret's
// character, its cell mapped to the caret's offset, and field text maps to
// its content's start.
func TestNVDABrailleReviewRoutingRichEditor(t *testing.T) {
	_, a := nvdaBrailleTestBrowser()
	nodes := []cdpAXNode{
		axn("1", "", "RootWebArea", true, "", "2"),
		axn("2", "1", "textbox", false, "Body", "3", "5", "10"),
		axn("3", "2", "heading", false, "Notes", "4"),
		axn("4", "3", "StaticText", true, "Notes"),
		axn("5", "2", "paragraph", false, "", "6", "7", "9"),
		axn("6", "5", "StaticText", true, "See"),
		axn("7", "5", "link", false, "the docs", "8"),
		axn("8", "7", "StaticText", true, "the docs"),
		axn("9", "5", "StaticText", true, "now"),
		axn("10", "2", "list", false, "", "11"),
		axn("11", "10", "listitem", false, "", "12"),
		axn("12", "11", "StaticText", true, "One"),
	}
	for i := range nodes {
		nodes[i].BackendNodeID = i + 1
	}
	if err := json.Unmarshal([]byte(`[{"name":"multiline","value":{"type":"boolean","value":true}},{"name":"editable","value":{"type":"token","value":"richtext"}}]`), &nodes[1].Properties); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(`[{"name":"level","value":{"type":"integer","value":2}}]`), &nodes[2].Properties); err != nil {
		t.Fatal(err)
	}
	display := map[int]string{2: "block", 3: "block", 5: "block", 10: "block", 11: "list-item"}
	buf := vbufFromNodes(nodes, pageDOM{display: display}, nil)
	ed := buf.byBackend[2]
	textbox, name := "textbox", "Body"
	fe := &preset.FocusedElement{Role: &textbox, Name: &name, NodeID: 2, AXState: preset.AXState{Multiline: true}}
	a.last = fe
	// The editor's text as richTextIn reads it, a line break after each line.
	rt := richText{lineStart: map[int]int{}, buf: buf}
	var lines []string
	for l, ln := range buf.lines {
		if !slices.ContainsFunc(ln.segs, func(s vbufSeg) bool { return buf.isInside(s.node, ed) }) {
			continue
		}
		rt.lineStart[l] = len(rt.text)
		start := len(rt.text)
		rt.text = append(rt.text, []rune(lineText(ln))...)
		rt.lines = append(rt.lines, fieldLine{start: start, end: len(rt.text), brk: true})
		rt.bufLines = append(rt.bufLines, l)
		rt.text = append(rt.text, '\n')
		t0, _, _ := nvdaBrailleLineCellsIn(a, buf, l, ed, nil)
		lines = append(lines, t0)
	}
	// Browse mode's line has the editor's field too; the editor's, not.
	if got := nvdaBrailleLineText(a, buf, 0); !strings.HasPrefix(got, "mln edt h2 Notes") {
		t.Errorf("browse mode's first line %q", got)
	}
	if want := []string{"h2 Notes", "See lnk the docs now", "lst1 One lst end"}; !reflect.DeepEqual(lines, want) {
		t.Fatalf("the editor's lines %q, want %q", lines, want)
	}
	caret := func(off int) fieldCaret {
		return fieldCaret{Text: string(rt.text), Start: off, End: off, OK: true, Rich: true}
	}
	for _, c := range []struct {
		name string
		at   int
		want string
		off  int // the cursor cell's offset in the editor's text
	}{
		// The first line: the heading's "h2", the cursor on "N" (field text
		// skipped); the editor's properties before it, left of the window
		// (focusToHardLeft).
		{"heading", 0, "h2 Notes\n   ⣀", 0},
		// "See the docs now" starts at 6; the link's "t" at 10.
		{"before link", 7, "See lnk the docs now\n ⣀", 7},
		{"link start", 10, "See lnk the docs now\n        ⣀", 10},
		{"in link", 12, "See lnk the docs now\n          ⣀", 12},
		{"line end", 22, "See lnk the docs now\n                    ⣀", 22},
		// The list's line ends in field text: the cursor on its last cell.
		{"list", 23, "lst1 One lst end\n     ⣀", 23},
		{"list end", 26, "lst1 One lst end\n               ⣀", 25},
	} {
		a.said = nil
		a.nvda.braille = nvdaBrailleState{cursor: -1}
		nvdaBrailleShowField(a, fe, caret(c.at), &rt, false)
		if got := nvdaBrailleShownNow(a); !reflect.DeepEqual(got, []string{c.want}) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
			continue
		}
		st := a.nvda.braille
		r := st.regions[len(st.regions)-1]
		if c.at == 0 && !strings.HasPrefix(st.shown, "Body mln edt h2 Notes\n") {
			t.Errorf("%s: the buffer %q, want the editor's properties first", c.name, st.shown)
		}
		if r.kind != nvdaRegionField || st.cursor < r.start || r.offs[st.cursor-r.start] != c.off {
			t.Errorf("%s: cursor cell %d of region %+v, want it mapped to %d", c.name, st.cursor, r, c.off)
		}
	}
	// "lnk" and the blank cell after it map to the link's start, the blank before it to the space.
	a.nvda.braille = nvdaBrailleState{cursor: -1}
	nvdaBrailleShowField(a, fe, caret(10), &rt, false)
	r := a.nvda.braille.regions[0]
	if want := []int{6, 7, 8, 9, 10, 10, 10, 10, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22}; !reflect.DeepEqual(r.offs, want) {
		t.Errorf("offsets %v, want %v", r.offs, want)
	}
	// A selection over the link: its content selected, "lnk" not.
	a.said = nil
	a.nvda.braille = nvdaBrailleState{cursor: -1}
	sel := caret(10)
	sel.End = 18
	nvdaBrailleShowField(a, fe, sel, &rt, false)
	if got, want := nvdaBrailleShownNow(a), []string{"See lnk the docs now\n        ⣀⣀⣀⣀⣀⣀⣀⣀"}; !reflect.DeepEqual(got, want) {
		t.Errorf("selection: %q, want %q", got, want)
	}
	// Without the buffer (rt nil), the plain line, as before.
	a.said = nil
	a.nvda.braille = nvdaBrailleState{cursor: -1}
	nvdaBrailleShowField(a, fe, caret(10), nil, false)
	if got, want := nvdaBrailleShownNow(a), []string{"See the docs now\n    ⣀"}; !reflect.DeepEqual(got, want) {
		t.Errorf("plain: %q, want %q", got, want)
	}
}

// Untranslated braille before a field: the blank cell after the input
// belongs to the field text, so it maps to the field's content with the
// cells after it, and the region covers every cell.
func TestNVDABrailleRichUntranslatedOffsets(t *testing.T) {
	_, a := nvdaBrailleTestBrowser()
	nodes := []cdpAXNode{
		axn("1", "", "RootWebArea", true, "", "2"),
		axn("2", "1", "textbox", false, "Body", "3"),
		axn("3", "2", "paragraph", false, "", "4", "5"),
		axn("4", "3", "StaticText", true, "See "),
		axn("5", "3", "link", false, "the docs", "6"),
		axn("6", "5", "StaticText", true, "the docs"),
	}
	for i := range nodes {
		nodes[i].BackendNodeID = i + 1
	}
	if err := json.Unmarshal([]byte(`[{"name":"multiline","value":{"type":"boolean","value":true}},{"name":"editable","value":{"type":"token","value":"richtext"}}]`), &nodes[1].Properties); err != nil {
		t.Fatal(err)
	}
	buf := vbufFromNodes(nodes, pageDOM{display: map[int]string{2: "block", 3: "block"}}, nil)
	ed := buf.byBackend[2]
	textbox, name := "textbox", "Body"
	fe := &preset.FocusedElement{Role: &textbox, Name: &name, NodeID: 2, AXState: preset.AXState{Multiline: true}}
	a.last = fe
	rt := richText{lineStart: map[int]int{}, buf: buf}
	for l, ln := range buf.lines {
		if !slices.ContainsFunc(ln.segs, func(s vbufSeg) bool { return buf.isInside(s.node, ed) }) {
			continue
		}
		rt.lineStart[l] = len(rt.text)
		start := len(rt.text)
		rt.text = append(rt.text, []rune(lineText(ln))...)
		rt.lines = append(rt.lines, fieldLine{start: start, end: len(rt.text), brk: true})
		rt.bufLines = append(rt.bufLines, l)
		rt.text = append(rt.text, '\n')
	}
	in := &a.nvda.braille.input
	in.focus = focusNodeOf(a)
	in.cells = []int{1}
	in.cursor = 1
	a.nvda.braille = nvdaBrailleState{cursor: -1, input: *in}
	nvdaBrailleShowField(a, fe, fieldCaret{Text: string(rt.text), Start: 3, End: 3, OK: true, Rich: true}, &rt, false)
	st := a.nvda.braille
	r := st.regions[len(st.regions)-1]
	// "See", the input (4 cells) and the blank after it at the field's
	// content (offset 3), "lnk" and its blank, then "the docs" from 4.
	if want := []int{0, 1, 2, 3, 3, 3, 3, 3, 4, 4, 4, 4, 4, 5, 6, 7, 8, 9, 10, 11, 12}; !reflect.DeepEqual(r.offs[len(r.offs)-21:], want) {
		t.Errorf("offsets %v for %q, want %v", r.offs, st.shown, want)
	}
}

// NVDA+Alt+K's automatic scroll (BrailleHandler.autoScroll): once its call
// has run, the display scrolls forward every displaySize / autoScrollRate
// seconds (_calculateAutoScrollTimeout), caught up on before the next
// action; an object's region has no next line, so at its end it stays. A
// manual scroll restarts the countdown (_resetAutoScroll); a braille
// message (NVDA+Alt+L's "Scroll rate"), NVDA+Alt+K again and a new object
// (_doNewObject) stop it; with messages disabled a rate change leaves the
// running scroll's interval as it was.
func TestNVDABrailleWindowKeysAutoScroll(t *testing.T) {
	now := time.Date(2026, 12, 23, 9, 0, 0, 0, time.Local)
	saved := clock
	clock = func() time.Time { return now }
	t.Cleanup(func() { clock = saved })
	b, a := nvdaBrailleTestBrowser()
	st := a.nvda
	line := "lnk " + strings.TrimSpace(strings.Repeat("abcdefg ", 14)) // 115 cells
	show := func() {
		nvdaShowWrite(a, nvdaBrailleWrite{text: line, cursor: -1, sel: -1, regions: []nvdaBrailleRegion{{start: 0, end: len(line) + 1, kind: nvdaRegionObject}}})
	}
	show()
	key := func(k string) string {
		t.Helper()
		a.said = nil
		var res *string
		if strings.HasPrefix(k, "braille:") {
			_, res, _ = nvdaBrailleKey(b, k)
		} else {
			_, res, _ = nvdaKey(b, k)
		}
		if res == nil {
			t.Fatalf("%s: no result", k)
		}
		return *res
	}
	wait := func(d time.Duration) []string {
		t.Helper()
		now = now.Add(d)
		a.said = nil
		processLocked(a)
		return nvdaBrailleShownNow(a)
	}
	if res := key("NVDA+Alt+k"); !strings.Contains(res, "once started, its braille display scrolls forward every 4 seconds (its 40 cells at 10 cells a second)") {
		t.Errorf("NVDA+Alt+K: %q", res)
	}
	// The call runs after the message timeout (4 seconds), the first
	// scroll 4 seconds later.
	if got := wait(4 * time.Second); got != nil || st.braille.pan != 0 || !nvdaBrailleScrolling(st, now) {
		t.Fatalf("at the start: shown %q, pan %d, scrolling %v", got, st.braille.pan, nvdaBrailleScrolling(st, now))
	}
	if got := wait(3999 * time.Millisecond); got != nil {
		t.Errorf("before the first interval ended: shown %q", got)
	}
	got := wait(time.Millisecond)
	p1 := st.braille.pan
	if p1 == 0 || !reflect.DeepEqual(got, []string{nvdaBrailleWindowText(a)}) || st.brailleScrollEvery != 4*time.Second {
		t.Fatalf("after 4 seconds: shown %q, pan %d, every %v", got, p1, st.brailleScrollEvery)
	}
	// A minute on: each window in turn to the end, where it stays (the
	// object's region has no next line), still scrolling.
	got = wait(time.Minute)
	end := st.braille.pan
	if len(got) < 1 || end <= p1 || !strings.HasSuffix(got[len(got)-1], "abcdefg") || !nvdaBrailleScrolling(st, now) {
		t.Errorf("a minute on: shown %q, pan %d, scrolling %v", got, end, nvdaBrailleScrolling(st, now))
	}
	if got := wait(time.Minute); got != nil || st.braille.pan != end {
		t.Errorf("at the end, a minute on: shown %q, pan %d", got, st.braille.pan)
	}
	// braille:scrollBack restarts the countdown.
	now = st.brailleScrollNext.Add(-time.Second)
	key("braille:scrollBack")
	back := st.braille.pan
	if got := wait(3 * time.Second); got != nil || st.braille.pan != back {
		t.Errorf("3 seconds after braille:scrollBack: shown %q", got)
	}
	if got := wait(time.Second); len(got) != 1 || st.braille.pan != end {
		t.Errorf("4 seconds after braille:scrollBack: shown %q, pan %d, want %d", got, st.braille.pan, end)
	}
	// NVDA+Alt+L's "Scroll rate 50", a braille message, stops it.
	if res := key("NVDA+Alt+l"); !strings.Contains(res, "stopped the automatic scrolling that was running") || nvdaBrailleScrolling(st, now) {
		t.Errorf("NVDA+Alt+L while scrolling: %q", res)
	}
	show()
	key("NVDA+Alt+k")
	wait(4 * time.Second)
	if got := wait(3809 * time.Millisecond); len(got) != 1 || st.brailleScrollEvery != 3809*time.Millisecond {
		t.Errorf("at 10.5 cells a second: shown %q, every %v", got, st.brailleScrollEvery)
	}
	// NVDA+Alt+K again stops it at once.
	if res := key("NVDA+Alt+k"); !strings.Contains(res, "stopped braille's automatic scrolling") || nvdaBrailleScrolling(st, now) {
		t.Errorf("NVDA+Alt+K again: %q", res)
	}
	if got := wait(time.Minute); got != nil {
		t.Errorf("stopped, a minute on: shown %q", got)
	}
	// Messages disabled: it starts at once, and a rate change leaves its
	// interval; a new object stops it.
	st.settings.BrailleShowMessages = preset.NVDABrailleMessagesDisabled
	show()
	key("NVDA+Alt+k")
	if got := wait(3809 * time.Millisecond); len(got) != 1 {
		t.Errorf("messages disabled, after an interval: shown %q", got)
	}
	if res := key("NVDA+Alt+j"); !strings.Contains(res, "keeps the interval fixed when it started (every 3.809 seconds)") || !strings.Contains(res, "every 4 seconds (its 40 cells at 10 cells a second)") || st.brailleScrollEvery != 3809*time.Millisecond {
		t.Errorf("NVDA+Alt+J while scrolling, messages disabled: %q, every %v", res, st.brailleScrollEvery)
	}
	show()
	if nvdaBrailleScrolling(st, now) {
		t.Error("a new object left the scrolling running")
	}
	if got := wait(time.Minute); got != nil {
		t.Errorf("after a new object, a minute on: shown %q", got)
	}
}

// nvdaBrailleTextLangs is TextInfoRegion._languageIndexes: field text in
// NVDA's language, the language before it back after it; content in its
// text's language, or in the one before it when it has none.
func TestNVDABrailleTextLangs(t *testing.T) {
	content := []bool{false, false, true, true, false, true, true, true}
	texts := []string{"", "", "de", "de", "", "", "fr", ""}
	got := nvdaBrailleTextLangs("en", "en_US", content, func(i int) string { return texts[i] })
	want := []string{"en_US", "en_US", "de", "de", "en_US", "de", "fr", "fr"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("langs %q, want %q", got, want)
	}
	if got := nvdaBrailleTextLangs("en", "en_US", []bool{true}, func(int) string { return "" }); !reflect.DeepEqual(got, []string{"en"}) {
		t.Errorf("no language: %q, want the default", got)
	}
}

// NVDA's ui.message brailles what it says as a message, whatever the
// tether: input help's toggles, profile triggers' toggle and the like; a
// copy (ui.reportTextCopiedToClipboard) says "Copied to clipboard: …" but
// shows "Copied: …" with the whole text. ui.reviewMessage shows it only
// while braille isn't tethered to focus; "Move to focus"
// (speech.speakMessage) and object speech aren't messages. With the
// display off NVDA only says them.
func TestNVDABrailleUIMessages(t *testing.T) {
	_, a := nvdaBrailleTestBrowser()
	st := a.nvda
	check := func(what string, run func(), said, shown []string) {
		t.Helper()
		a.said = nil
		st.keyCount++ // each after a key, dismissing the message before
		run()
		if got := preset.NVDASaid(a.said); !reflect.DeepEqual(got, said) {
			t.Errorf("%s: NVDA said %q, want %q", what, got, said)
		}
		if got := nvdaBrailleShownNow(a); !reflect.DeepEqual(got, shown) {
			t.Errorf("%s: NVDA braille %q, want %q", what, got, shown)
		}
	}
	check("input help on", func() { enterInputHelp(a, st) },
		// Spoken with speech's "plus"; the display's first window.
		[]string{"input help on. Press NVDA plus 1 again to turn it off."}, []string{"input help on. Press NVDA+1 again to"})
	// Input help's key descriptions (_handleInputHelp): the display name,
	// the character when it is reported and the description, joined with
	// two tabs, brailled before the speech.
	st.before, st.noDoc = action.NVDAModeBrowse, false
	check("input help, h", func() { inputHelpKey(a, st, key{base: "h"}, key{base: "h"}, false, false) },
		[]string{"h", "moves to the next heading"}, []string{"h\t\tmoves to the next heading"})
	st.before = action.NVDAModeFocus
	check("input help, shift+1", func() { inputHelpKey(a, st, key{base: "!"}, key{base: "!"}, false, false) },
		[]string{"shift plus 1", "bang"}, []string{"shift+1\t\t!"}) // braille has the raw texts
	check("input help, NVDA+1", func() { inputHelpKey(a, st, key{base: "1", nvda: true}, key{base: "1", nvda: true}, false, false) },
		[]string{"NVDA plus 1", "input help off"}, []string{"NVDA+1", "input help off"}) // the key name, then the script's message replacing it
	check("input help off", func() { leaveInputHelp(a, st) }, []string{"input help off"}, []string{"input help off"})
	check("triggers disabled", func() { toggleProfileTriggers(a, st) },
		[]string{"Configuration profile triggers disabled"}, []string{"Configuration profile triggers disabled"})
	a.gate = newDialogGate()
	a.gate.color = true // a dialog freezes the page: NVDA writes the clipboard itself
	check("copied", func() { copyText(a, "Hello") }, []string{"Copied to clipboard: Hello"}, []string{"Copied: Hello"})
	long := strings.Repeat("a", 1100)
	check("copied, long", func() { copyText(a, long) },
		[]string{"Copied to clipboard: 1100 characters"}, []string{"Copied:"}) // word wrap: the first window ends at the space
	for _, tc := range []struct {
		tether brailleTether
		shown  []string
	}{{tetherAuto, []string{"Top"}}, {tetherReview, []string{"Top"}}, {tetherFocus, nil}} {
		st.brailleConf.tether = tc.tether
		check(fmt.Sprintf("review message, tether %d", tc.tether), func() { reviewMessageNVDA(a, "Top") }, []string{"Top"}, tc.shown)
		check(fmt.Sprintf("message, tether %d", tc.tether), func() { messageNVDA(a, "No caret") }, []string{"No caret"}, []string{"No caret"})
	}
	st.brailleConf.tether = tetherAuto
	check("speech alone", func() { sayNVDA(a, "Move to focus") }, []string{"Move to focus"}, nil)
	a.nvdaBrailleOut = false
	check("display off", func() { leaveInputHelp(a, st) }, []string{"input help off"}, nil)
	check("display off, copy", func() { messageBrailleNVDA(a, "Copied to clipboard: abc", "Copied: abc") }, []string{"Copied to clipboard: abc"}, nil)
	check("display off, review", func() { reviewMessageNVDA(a, "Bottom") }, []string{"Bottom"}, nil)
	st.before = action.NVDAModeBrowse
	check("display off, input help", func() { inputHelpKey(a, st, key{base: "h"}, key{base: "h"}, false, false) },
		[]string{"h", "moves to the next heading"}, nil)
}

// Input help brails a touch gesture as it does a key (_handleInputHelp):
// the gesture's displayName, two tabs, its script's description, before
// the speech, which is unchanged. A hover is only logged: nothing shown.
func TestNVDABrailleInputHelpTouch(t *testing.T) {
	b, a := nvdaBrailleTestBrowser()
	a.nvda.settings.TouchScreen, a.nvda.settings.TouchEnabled = true, true
	if err := setNVDAMode(b, action.NVDAModeFocus); err != nil {
		t.Fatal(err)
	}
	if handled, _, _ := nvdaKey(b, "NVDA+1"); !handled || NVDAMode(b) != action.NVDAModeInputHelp {
		t.Fatalf("NVDA+1: handled %v, mode %q", handled, NVDAMode(b))
	}
	a.said = nil
	res, err := nvdaTouchGesture(b, action.NVDATouchFlickRight, nil, "")
	if err != nil || res == nil || !strings.Contains(*res, "described this touch gesture") {
		t.Fatalf("flick right: %v, %v", res, err)
	}
	if got, want := preset.NVDASaid(a.said), []string{"flick right", "Moves to the next object in a flattened view of the object navigation hierarchy"}; !reflect.DeepEqual(got, want) {
		t.Errorf("flick right: NVDA said %q, want %q", got, want)
	}
	if got, want := nvdaBrailleShownNow(a), []string{"flick right\t\tMoves to the next object in"}; !reflect.DeepEqual(got, want) {
		t.Errorf("flick right: shown %q, want %q", got, want)
	}
	a.said = nil
	if res, err := nvdaTouchGesture(b, action.NVDATouchHover, &action.Point{X: 1, Y: 1}, ""); err != nil || res == nil {
		t.Fatalf("hover: %v, %v", res, err)
	}
	if len(a.said) != 0 {
		t.Errorf("hover: said %+v, want nothing", a.said)
	}
}
