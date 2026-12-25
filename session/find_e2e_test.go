package session

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA+Control+F opens NVDA's Find dialog; typing and Enter search from the
// cursor, reading from the match to the end of its line; NVDA+F3 and
// NVDA+Shift+F3 search again, saying "No next occurrence" / "No previous
// occurrence" when nothing is found; not found from the dialog, NVDA's "0
// matches" message box opens. The dialog opens again on the last text,
// selected, with the search history in its drop down.
func TestE2EFind(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/doc")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	// The dialog, its field's text after it: "blank" while empty.
	dialog := []string{"Find", "dialog", "Type the text you wish to find", "combo box", "Type the text you wish to find", "edit"}
	if nvda, _, _ := browseStep(t, b, press("NVDA+Control+F")); !reflect.DeepEqual(nvda, append(slices.Clone(dialog), "blank")) {
		t.Errorf("NVDA+Control+F: NVDA %q", nvda)
	}
	if got := NVDAMode(b); got != action.NVDAModeBrowse {
		t.Errorf("mode = %q", got)
	}
	if nvda, _, _ := browseStep(t, b, typeKeys("the")); !reflect.DeepEqual(nvda, []string{"t", "h", "e"}) {
		t.Errorf("typing: NVDA %q", nvda)
	}
	// "the" first after the cursor: "Read the terms first."
	if nvda, _, _ := browseStep(t, b, press("Enter")); !reflect.DeepEqual(nvda, []string{"the", "same page", "link", "terms", "first."}) {
		t.Errorf("Enter: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("ArrowRight")); !reflect.DeepEqual(nvda, []string{"h"}) {
		t.Errorf("ArrowRight after the match: NVDA %q", nvda)
	}
	// No "the" further on: NVDA+F3 says so and opens no window (NVDA 2027.2,
	// #7422); the cursor and the mode stay, NVDA+T reports the page's title
	// and the next key reaches the document.
	if nvda, _, results := browseStep(t, b, press("NVDA+F3")); !reflect.DeepEqual(nvda, []string{"No next occurrence"}) ||
		len(results) != 1 || !strings.Contains(results[0], "stayed") {
		t.Errorf("NVDA+F3: NVDA %q, results %q", nvda, results)
	}
	if got := NVDAMode(b); got != action.NVDAModeBrowse {
		t.Errorf("mode after NVDA+F3 = %q", got)
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+t")); !reflect.DeepEqual(nvda, []string{"Doc - Google Chrome"}) {
		t.Errorf("NVDA+T after NVDA+F3: NVDA %q, want the page's title", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("ArrowLeft")); !reflect.DeepEqual(nvda, []string{"t"}) {
		t.Errorf("ArrowLeft after NVDA+F3: NVDA %q", nvda)
	}
	browseStep(t, b, press("ArrowRight"))
	// The Find dialog's Enter still opens the message box (its quotes are
	// below the symbol level), closed by Enter.
	if nvda, _, _ := browseStep(t, b, press("NVDA+Control+F"), press("Enter")); !reflect.DeepEqual(last(nvda, 5), []string{"0 matches", "dialog", "text the not found", "OK", "button"}) {
		t.Errorf("the dialog's Enter: NVDA %q", nvda)
	}
	// NVDA's global commands run in the message box (see nvdawindow.go): its
	// title is "0 matches", its OK button has focus.
	checkNVDAWindowGlobals(t, b, "0 matches", []string{"OK", "button", "focused"})
	if nvda, vo, _ := browseStep(t, b, press("NVDA+ArrowUp")); !reflect.DeepEqual(nvda, []string{"OK"}) || len(vo) != 0 {
		t.Errorf("NVDA+ArrowUp in the message box: NVDA %q (VoiceOver %q)", nvda, vo)
	}
	if nvda, _, _ := browseStep(t, b, press("Tab")); len(nvda) != 0 {
		t.Errorf("Tab in the message box: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("Enter")); !reflect.DeepEqual(nvda, []string{"Doc", "document", "Read the", "same page", "link", "terms", "first."}) {
		t.Errorf("Enter on the message box: NVDA %q", nvda)
	}

	// The dialog again: the last text, selected; typing replaces it. A match
	// inside a link reads the link from there.
	if nvda, _, _ := browseStep(t, b, press("NVDA+Control+F")); !reflect.DeepEqual(nvda, append(dialog, "selected the")) {
		t.Errorf("NVDA+Control+F again: NVDA %q", nvda)
	}
	// NVDA's global commands run in the dialog (see nvdawindow.go), the
	// report commands at its field, its text selected; they change nothing.
	checkNVDAWindowGlobals(t, b, "Find", []string{"Type the text you wish to find", "edit", "focused", "selected the"})
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"NVDA+ArrowUp", []string{"the"}},
		{"NVDA+Shift+ArrowUp", []string{"the selected"}},
	} {
		if nvda, vo, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) || len(vo) != 0 {
			t.Errorf("%s in the Find dialog: NVDA %q (VoiceOver %q), want %q", s.key, nvda, vo, s.want)
		}
	}
	if nvda, _, _ := browseStep(t, b, typeKeys("s"), press("Enter")); !reflect.DeepEqual(nvda, []string{"s", "same page", "link", "s", "first."}) {
		t.Errorf("s: NVDA %q", nvda)
	}
	// Backwards, a match must end before the cursor: none.
	if nvda, vo, _ := browseStep(t, b, press("NVDA+Shift+F3")); !reflect.DeepEqual(nvda, []string{"No previous occurrence"}) || len(vo) != 0 {
		t.Errorf("NVDA+Shift+F3: NVDA %q (VoiceOver %q)", nvda, vo)
	}
	// Not speakOnDemand: silent in on-demand mode; one beep in beeps mode.
	browseStep(t, b, press("NVDA+s")) // on-demand
	if nvda, _, _ := browseStep(t, b, press("NVDA+Shift+F3")); len(nvda) != 0 {
		t.Errorf("NVDA+Shift+F3, on-demand: NVDA %q, want silence", nvda)
	}
	browseStep(t, b, press("NVDA+s"), press("NVDA+s")) // off, beeps
	if nvda, _, _ := browseStep(t, b, press("NVDA+Shift+F3")); !reflect.DeepEqual(nvda, []string{"(beep)"}) {
		t.Errorf("NVDA+Shift+F3, beeps: NVDA %q, want one beep", nvda)
	}
	browseStep(t, b, press("NVDA+s")) // talk
	// Case ignored, "E" finds the "e" of "Apples", read from there.
	if nvda, _, _ := browseStep(t, b, press("NVDA+Control+F"), typeKeys("E"), press("Enter")); !reflect.DeepEqual(nvda, append(append(dialog, "selected s"), "(higher pitch)", "E", "list", "with 2 items", "es")) {
		t.Errorf("E: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+Shift+F3")); !reflect.DeepEqual(nvda, []string{"out of list", "same page", "link", "erms", "first."}) {
		t.Errorf("NVDA+Shift+F3 for e: NVDA %q", nvda)
	}

	// The history, most recent first; Case sensitive (Alt+S) makes "e" miss
	// "E"… and Escape leaves the document as it was.
	browseStep(t, b, press("NVDA+Control+F"))
	if nvda, _, _ := browseStep(t, b, press("ArrowDown")); !reflect.DeepEqual(nvda, []string{"s"}) {
		t.Errorf("ArrowDown in the field: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("ArrowDown")); !reflect.DeepEqual(nvda, []string{"the"}) {
		t.Errorf("ArrowDown again: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("Alt+S")); !reflect.DeepEqual(nvda, []string{"Case sensitive", "check box", "checked", "Alt plus S"}) {
		t.Errorf("Alt+S: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("Shift+Tab"), typeKeys("WELCOME"), press("Enter")); !reflect.DeepEqual(last(nvda, 5), []string{"0 matches", "dialog", "text WELCOME not found", "OK", "button"}) {
		t.Errorf("WELCOME, case sensitive: NVDA %q", nvda)
	}
	browseStep(t, b, press("Escape"))
	if nvda, _, _ := browseStep(t, b, press("NVDA+Control+F"), press("Escape")); !reflect.DeepEqual(nvda, append(append(dialog, "selected WELCOME"), "Doc", "document", "Read the", "same page", "link", "terms", "first.")) {
		t.Errorf("Escape: NVDA %q", nvda)
	}

	// Keep search history Disabled (virtualBuffers.findHistory): the field
	// is a plain edit (wx.TextCtrl), still on the last text; the arrows
	// recall nothing, and a search isn't added to the history, which keeps
	// what it had for when the setting is back on.
	s := preset.NVDADefaults()
	preset.SetNVDAFindHistory(&s, preset.NVDABoolFlagDisabled)
	SetNVDASettings(b, &s)
	plain := []string{"Find", "dialog", "Type the text you wish to find", "edit"}
	if nvda, _, _ := browseStep(t, b, press("NVDA+Control+F")); !reflect.DeepEqual(nvda, append(slices.Clone(plain), "selected WELCOME")) {
		t.Errorf("NVDA+Control+F, history off: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("ArrowDown")); !reflect.DeepEqual(nvda, []string{"WELCOME"}) {
		t.Errorf("ArrowDown, history off: NVDA %q, want the field's text", nvda)
	}
	// No "terms" after the cursor: the message box, closed by Escape.
	if nvda, _, _ := browseStep(t, b, typeKeys("terms"), press("Enter")); !slices.Contains(nvda, "text terms not found") {
		t.Errorf("terms, history off: NVDA %q", nvda)
	}
	browseStep(t, b, press("Escape"))
	SetNVDASettings(b, nil)
	browseStep(t, b, press("NVDA+Control+F"))
	if nvda, _, _ := browseStep(t, b, press("ArrowDown")); !reflect.DeepEqual(nvda, []string{"WELCOME"}) {
		t.Errorf("ArrowDown, history back on: NVDA %q, want WELCOME (terms not added)", nvda)
	}
	browseStep(t, b, press("Escape"))

	// Alt+F4 (WM_CLOSE) closes the "0 matches" box and the Find dialog as
	// Escape does (the box's fallback action, the dialog's Cancel), NVDA
	// saying the same, back in the document; the page gets none of the keys.
	// (A first run puts "zzz" last in the history, so each run opens on it.)
	closeWith := func(key string) ([]string, []string) {
		nvda, _, results := browseStep(t, b, press("NVDA+Control+F"), typeKeys("zzz"), press("Enter"), press(key), press("NVDA+Control+F"), press(key))
		return nvda, results
	}
	closeWith("Escape")
	b.active.Evaluate(`() => window.keys.splice(0)`)
	escNVDA, escResults := closeWith("Escape")
	nvda, results := closeWith("Alt+F4")
	if !reflect.DeepEqual(nvda, escNVDA) || !slices.Contains(nvda, "text zzz not found") || !reflect.DeepEqual(results, escResults) {
		t.Errorf("Alt+F4 in the Find dialog and its box: NVDA %q, results %q; after Escape NVDA %q, results %q", nvda, results, escNVDA, escResults)
	}
	if st := b.nvda; st == nil || st.find != nil || st.notFound != "" {
		t.Error("Alt+F4 left the Find dialog or its box open")
	}
	if v, err := b.active.Evaluate(`() => window.keys.length`); err != nil || v != 0 {
		t.Errorf("the page got keys: %v (%v)", v, err)
	}
}

// The find keys are browse mode's: in focus mode NVDA has no command for
// them, so the page gets them without the NVDA key (NVDA+Control+F is
// Control+F), which then opens Chrome's find bar (chromeui.go), as NVDA says;
// Escape closes it. The dialog takes no keys of the page's while it is open.
func TestE2EFindFocusMode(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/doc")
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	b.active.Evaluate(`() => window.keys.splice(0)`)
	if nvda, _, results := browseStep(t, b, press("NVDA+Control+F")); strings.Join(nvda, "|") != "Find|edit|blank" || len(results) != 1 ||
		!strings.HasPrefix(results[0], nvdaUnbound+" Chrome opened its find bar") || !findBarFocused(b) {
		t.Errorf("NVDA+Control+F in focus mode: NVDA %q, results %q", nvda, results)
	}
	browseStep(t, b, press("Escape"))
	if v, err := b.active.Evaluate(`() => window.keys.join(",")`); err != nil || !strings.EqualFold(fmt.Sprint(v), "Control,f") {
		t.Errorf("NVDA+Control+F in focus mode: the page got %v (%v), want Control+F", v, err)
	}
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	b.active.Evaluate(`() => window.keys.splice(0)`)
	browseStep(t, b, press("NVDA+Control+F"), typeKeys("x"), press("Escape"))
	if v, err := b.active.Evaluate(`() => window.keys.length`); err != nil || v != 0 {
		t.Errorf("the page got keys: %v (%v)", v, err)
	}
}
