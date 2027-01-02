package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// browseStep performs as and returns what NVDA and VoiceOver said and the
// results the actions reported.
func browseStep(t *testing.T, b *Browser, as ...action.Action) (nvda, vo, results []string) {
	t.Helper()
	for _, d := range Perform(b, as) {
		if !d.Succeeded {
			t.Fatalf("%v failed: %s", d.Action.Type, *d.Reason)
		}
		if d.Result != nil {
			results = append(results, *d.Result)
		}
	}
	time.Sleep(200 * time.Millisecond)
	said := TakeAnnouncements(b)
	return preset.NVDASaid(said), preset.VoiceOverSaid(said), results
}

func nvdaMode(m action.NVDAMode) action.Action {
	return action.Action{Type: action.TypeNVDAChangeMode, Data: action.NVDAChangeMode{Mode: m}}
}

// In browse mode NVDA reads the page with its reading cursor, line by line,
// announcing the containers it enters and leaves; the quick navigation keys
// jump, content first; other character keys are kept from the page.
func TestE2EBrowseModeReading(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/doc")
	if nvda, _, _ := browseStep(t, b, nvdaMode(action.NVDAModeBrowse)); !reflect.DeepEqual(nvda, []string{"(sound: browse mode)"}) {
		t.Errorf("entering browse mode: NVDA %q", nvda)
	}
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"Control+Home", []string{"main landmark", "heading", "level 1", "Welcome"}},
		{"ArrowDown", []string{"Read the", "same page", "link", "terms", "first."}}, // href="#terms"
		{"ArrowDown", []string{"list", "with 2 items", "bullet", "Apples"}},
		{"ArrowDown", []string{"bullet", "Pears"}},
		{"ArrowDown", []string{"out of list", "heading", "level 2", "Search"}},
		{"ArrowDown", []string{"Query", "edit", "button", "Go"}},
		{"ArrowDown", []string{"Query", "edit", "button", "Go"}}, // the last line again
		{"Control+Home", []string{"heading", "level 1", "Welcome"}},
		{"h", []string{"Search", "heading", "level 2"}},
		{"h", []string{"no next heading"}},
		{"Shift+H", []string{"Welcome", "heading", "level 1"}},
		{"2", []string{"Search", "heading", "level 2"}},
		{"Shift+K", []string{"terms", "same page", "link"}},
		{"i", []string{"list", "with 2 items", "bullet", "Apples"}},
		{"ArrowRight", []string{"space"}},
		{"Control+ArrowRight", []string{"Apples"}},
		{"x", []string{"no next check box"}},
	} {
		nvda, vo, results := browseStep(t, b, press(c.key))
		if !reflect.DeepEqual(nvda, c.want) || len(vo) != 0 {
			t.Errorf("%s: NVDA %q (VoiceOver %q), want NVDA %q", c.key, nvda, vo, c.want)
		}
		if len(results) != 1 || !strings.Contains(results[0], "didn't reach the page") {
			t.Errorf("%s: results %q", c.key, results)
		}
	}
	// A key with no command is kept from the page too, with Windows'
	// default beep (script_trapNonCommandGesture's winsound.MessageBeep()):
	// a sound, not NVDA+X's last speech; VoiceOver says nothing for it.
	if nvda, vo, results := browseStep(t, b, press("z")); !reflect.DeepEqual(nvda, []string{"(sound: default beep)"}) || len(vo) != 0 || len(results) != 1 || !strings.Contains(results[0], "no command is bound") {
		t.Errorf("z: NVDA %q, VoiceOver %q, results %q", nvda, vo, results)
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+x")); !reflect.DeepEqual(nvda, []string{"no next check box"}) {
		t.Errorf("NVDA+X after the beep: NVDA %q, want the last speech kept", nvda)
	}
	// Shift only pauses NVDA's synth (speech.pauseSpeech); it can't pause
	// the Windows sound, so the beep isn't marked cut off.
	Perform(b, []action.Action{press("z"), press("Shift")})
	time.Sleep(200 * time.Millisecond)
	for _, a := range TakeAnnouncements(b) {
		if a.NVDA && a.NVDACutOff {
			t.Errorf("z, Shift: beep marked cut off: %+v", a)
		}
	}
	// type: one beep per trapped character.
	// Windows' sound can't be stopped by the next key's cancelSpeech, so
	// neither beep is marked cut off.
	Perform(b, []action.Action{{Type: action.TypeType, Data: action.Typing{Text: "zz"}}})
	time.Sleep(200 * time.Millisecond)
	said := TakeAnnouncements(b)
	if nvda, vo := preset.NVDASaid(said), preset.VoiceOverSaid(said); !reflect.DeepEqual(nvda, []string{"(sound: default beep)", "(sound: default beep)"}) || len(vo) != 0 {
		t.Errorf("typing zz: NVDA %q, VoiceOver %q, want two beeps", nvda, vo)
	}
	for _, a := range said {
		if a.NVDACutOff {
			t.Errorf("beep marked cut off: %+v", said)
		}
	}
	if got := NVDAMode(b); got != action.NVDAModeBrowse {
		t.Errorf("mode = %q", got)
	}
	// Since NVDA 2025.2, 1-9 each move by a heading level
	// (_addQuickNavHeading(range(1, 10))); aria-level 7-9 is Chromium's
	// hierarchical level, as for 1-6.
	do(t, b, js(`document.body.insertAdjacentHTML('beforeend',
		'<div role="heading" aria-level="9">Nine</div><div role="heading" aria-level="7">Seven</div>')`))
	TakeAnnouncements(b)
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"Control+Home", []string{"out of list", "heading", "level 1", "Welcome"}}, // from Apples
		{"7", []string{"Seven", "heading", "level 7"}},
		{"Shift+9", []string{"Nine", "heading", "level 9"}},
		{"8", []string{"No next heading at level 8"}},
	} {
		nvda, vo, results := browseStep(t, b, press(c.key))
		if !reflect.DeepEqual(nvda, c.want) || len(vo) != 0 {
			t.Errorf("%s: NVDA %q (VoiceOver %q), want NVDA %q", c.key, nvda, vo, c.want)
		}
		if len(results) != 1 || !strings.Contains(results[0], "didn't reach the page") {
			t.Errorf("%s: results %q", c.key, results)
		}
	}
	// In focus mode the digits reach the page.
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	if _, _, results := browseStep(t, b, press("7")); len(results) == 1 && strings.Contains(results[0], "didn't reach the page") {
		t.Errorf("7 in focus mode: results %q", results)
	}
}

// A same-page link followed: Chromium's scroll to its target
// (kScrolledToAnchor, EVENT_SYSTEM_SCROLLINGSTART) moves NVDA's cursor
// there and reads the target's line as ArrowDown would (browseMode's
// _handleScrollTo), the document and the cursor kept; the next ArrowDown
// reads on from it, and Tab goes on from it too. The same link again
// moves there again; in focus mode a script setting location.hash does
// it too. VoiceOver says nothing of the scroll; it hears the link taking
// focus as Enter is pressed (the focus comes first, then the click), as
// any focus change.
func TestE2EBrowseSamePageLink(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<a href="#main">Skip to content</a>'
		+ '<p id="one">One <a href="/menu">Menu</a></p>'
		+ '<h2 id="main">Content</h2><p>After</p><p><a href="/next">Next</a></p>'`))
	TakeAnnouncements(b)
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	heading := []string{"heading", "level 2", "Content"}
	linkFocus := []string{"visited", "link", "Skip to content", "Blank", "web content"} // VoiceOver hears the link take focus, then the target (not focusable) clear it: the page
	for _, c := range []struct {
		key  string
		want []string
		end  bool // want is what NVDA says last (after the link's focus)
		vo   []string
	}{
		{"Control+Home", []string{"same page", "link", "Skip to content"}, false, nil},
		{"Enter", heading, true, []string{"link", "Skip to content", "Blank", "web content"}}, // the unvisited link takes focus first, then the click follows it
		{"ArrowDown", []string{"After"}, false, nil},
		{"Control+Home", []string{"visited", "same page", "link", "Skip to content"}, false, nil},
		{"Enter", heading, true, linkFocus}, // the same fragment again
	} {
		nvda, vo, _ := browseStep(t, b, press(c.key))
		got := nvda
		if c.end && len(got) > len(c.want) {
			got = got[len(got)-len(c.want):]
		}
		if !reflect.DeepEqual(got, c.want) || !sameSpeech(vo, c.vo) {
			t.Errorf("%s: NVDA %q (VoiceOver %q), want NVDA %q, VoiceOver %q", c.key, nvda, vo, c.want, c.vo)
		}
	}
	if got := NVDAMode(b); got != action.NVDAModeBrowse {
		t.Errorf("mode = %q", got)
	}
	// Tab goes on from the target, not from the focused skip link.
	nvda, _, _ := browseStep(t, b, press("Tab"))
	if got := activeText(t, b); got != "Next" || !reflect.DeepEqual(nvda, []string{"Next", "link"}) {
		t.Errorf("Tab from the target: focus on %q, NVDA %q; want Next read", got, nvda)
	}
	// In focus mode, a script moving to a fragment: NVDA reads its line.
	// The target can't take focus, so Chrome clears it (from the Next link):
	// the document has focus, which NVDA says in focus mode.
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	nvda, vo, _ := browseStep(t, b, js(`location.hash = 'one'`))
	if want := []string{"One", "link", "Menu", "Blank", "document"}; !reflect.DeepEqual(nvda, want) || !sameSpeech(vo, []string{"Blank", "web content"}) {
		t.Errorf("location.hash in focus mode: NVDA %q (VoiceOver %q), want NVDA %q, VoiceOver the page", nvda, vo, want)
	}
	// history.pushState changes the URL without scrolling: nothing.
	if nvda, _, _ := browseStep(t, b, js(`history.pushState(null, '', '#main')`)); len(nvda) != 0 {
		t.Errorf("pushState: NVDA %q, want nothing", nvda)
	}
}

// Focus landing on a container spanning several lines (a skip link's
// target region, tabindex="-1") in browse mode: NVDA speaks the whole
// focused object (event_gainFocus: speakTextInfo over makeTextInfo(obj)),
// its fields along the way, and leaves the cursor at its start, so the
// next ArrowDown reads its second line; a key right after cuts the rest
// off. Focus on a one-line element, and quick navigation onto the heading
// (the heading is one line), read as before.
func TestE2EBrowseFocusMultiLineContainer(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<nav aria-label="Skip navigation"><a href="#c46-content">Skip to dashboard content</a></nav>'
		+ '<div role="region" aria-label="Dashboard content" id="c46-content" tabindex="-1">'
		+ '<h3>Accessibility audit 2027</h3><p>Time zone: Prague</p>'
		+ '<button type="button">Share dashboard</button><p>Net sales: 1,204,000</p></div>'
		+ '<p><a href="/next">Next</a></p>'`))
	TakeAnnouncements(b)
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	whole := []string{"Dashboard content", "region", "Accessibility audit 2027", "heading", "level 3",
		"Time zone: Prague", "Share dashboard", "button", "Net sales: 1,204,000"}
	browseStep(t, b, press("Control+Home"))
	nvda, _, _ := browseStep(t, b, press("Enter"))
	if len(nvda) < len(whole) || !reflect.DeepEqual(nvda[len(nvda)-len(whole):], whole) {
		t.Errorf("Enter on the skip link: NVDA %q, want it to end with %q", nvda, whole)
	}
	if nvda, _, _ := browseStep(t, b, press("ArrowDown")); !reflect.DeepEqual(nvda, []string{"Time zone: Prague"}) {
		t.Errorf("ArrowDown after the focus: NVDA %q, want the region's second line", nvda)
	}
	// A key right after the focus cuts the rest of it off.
	browseStep(t, b, press("Control+Home"))
	for _, d := range Perform(b, []action.Action{press("Enter"), press("ArrowDown")}) {
		if !d.Succeeded {
			t.Fatalf("%v failed: %s", d.Action.Type, *d.Reason)
		}
	}
	time.Sleep(200 * time.Millisecond)
	cut := false
	for _, it := range TakeAnnouncements(b) {
		if it.NVDA && it.Text == "Net sales: 1,204,000" {
			cut = it.NVDACutOff
		}
	}
	if !cut {
		t.Errorf("Enter, then ArrowDown: the rest of the region's focus speech not cut off")
	}
	// Quick navigation onto the heading reads its line only.
	browseStep(t, b, press("Control+Home"))
	if nvda, _, _ := browseStep(t, b, press("h")); !reflect.DeepEqual(nvda, []string{"Dashboard content", "region", "Accessibility audit 2027", "heading", "level 3"}) {
		t.Errorf("h: NVDA %q, want the heading's line", nvda)
	}
	// Focus on a one-line element: as before.
	if nvda, _, _ := browseStep(t, b, press("Tab")); !reflect.DeepEqual(nvda, []string{"Share dashboard", "button"}) {
		t.Errorf("Tab to the button: NVDA %q", nvda)
	}
}

// NVDA switches to focus mode by itself in a field (activating it, or focus
// landing on it), and back to browse mode when focus
// moves on to a button; typing in browse mode is quick navigation, not text.
func TestE2EBrowseModeSwitching(t *testing.T) {
	e2e(t)
	srv := liveServer(t)
	b := openAnnouncing(t, srv, "/doc")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))

	// Typing without focusing the field: letters are NVDA's keys.
	nvda, _, results := browseStep(t, b, action.Action{Type: action.TypeType, Data: action.Typing{Text: "e"}})
	if !reflect.DeepEqual(nvda, []string{"main landmark", "Query", "edit"}) || len(results) != 1 {
		t.Errorf("typing e in browse mode: NVDA %q, results %q", nvda, results)
	}
	if v, _ := b.active.Evaluate(`() => document.getElementById('q').value`); v != "" {
		t.Errorf("the field got %q", v)
	}

	nvda, vo, _ := browseStep(t, b, press("Enter"))
	if NVDAMode(b) != action.NVDAModeFocus || len(nvda) == 0 || len(vo) < 5 || nvda[0] != "(sound: focus mode)" || !reflect.DeepEqual(vo[len(vo)-5:], []string{"Query", "edit text", "main", onIn("edit text", "main"), fieldHint}) {
		t.Errorf("Enter on the field: mode %q, NVDA %q, VoiceOver %q", NVDAMode(b), nvda, vo)
	}
	browseStep(t, b, typeText("#q", "cats"))
	if v, _ := b.active.Evaluate(`() => document.getElementById('q').value`); v != "cats" {
		t.Errorf("in focus mode the field got %q, want cats", v)
	}
	nvda, vo, _ = browseStep(t, b, press("Tab"))
	if NVDAMode(b) != action.NVDAModeBrowse || !reflect.DeepEqual(nvda, []string{"Go", "button", "(sound: browse mode)"}) || !reflect.DeepEqual(vo, []string{"Go", "button", onIn("button", "main"), buttonHint}) {
		t.Errorf("Tab to the button: mode %q, NVDA %q, VoiceOver %q", NVDAMode(b), nvda, vo)
	}
	browseStep(t, b, press("Enter"))
	if v, _ := b.active.Evaluate(`() => document.getElementById('out').textContent`); v != "Searched cats" {
		t.Errorf("Enter on the button: out = %q", v)
	}

	// Escape leaves focus mode NVDA entered by itself; NVDA+Space toggles.
	browseStep(t, b, press("Shift+Tab"))
	if NVDAMode(b) != action.NVDAModeFocus {
		t.Fatalf("Shift+Tab to the field: mode %q", NVDAMode(b))
	}
	if nvda, _, _ := browseStep(t, b, press("Escape")); NVDAMode(b) != action.NVDAModeBrowse || !reflect.DeepEqual(nvda, []string{"(sound: browse mode)"}) {
		t.Errorf("Escape: mode %q, NVDA %q", NVDAMode(b), nvda)
	}
	// Enter on the field that already has focus switches to focus mode too
	// (NVDA's _activatePosition), with just the sound: focus doesn't move.
	if nvda, _, results := browseStep(t, b, press("Enter")); NVDAMode(b) != action.NVDAModeFocus || !reflect.DeepEqual(nvda, []string{"(sound: focus mode)"}) || len(results) != 1 || !strings.Contains(results[0], "switched to focus mode") {
		t.Errorf("Enter on the focused field: mode %q, NVDA %q, results %q", NVDAMode(b), nvda, results)
	}
	browseStep(t, b, press("Escape"))
	browseStep(t, b, press("NVDA+Space"))
	if NVDAMode(b) != action.NVDAModeFocus {
		t.Errorf("NVDA+Space: mode %q", NVDAMode(b))
	}
	// Focus mode set by hand stays: Escape goes to the page.
	if _, _, results := browseStep(t, b, press("Escape")); NVDAMode(b) != action.NVDAModeFocus || len(results) != 0 {
		t.Errorf("Escape in manual focus mode: mode %q, results %q", NVDAMode(b), results)
	}
	// Back in browse mode, say all reads to the end.
	nvda, _, results = browseStep(t, b, press("NVDA+Space"), press("Control+Home"), press("NVDA+ArrowDown"))
	if len(nvda) == 0 || !strings.Contains(strings.Join(nvda, "|"), "Read the|same page|link|terms|first.") || !strings.Contains(results[len(results)-1], "say all") {
		t.Errorf("say all: NVDA %q, results %q", nvda, results)
	}

	// NVDA+Space into focus mode focuses the element at the cursor
	// (_set_disableAutoPassThrough's _focusLastFocusableObject): the
	// sound, then the element's focus speech, and keys reach it.
	active := func() string {
		v, _ := b.active.Evaluate(`() => document.activeElement.id || document.activeElement.textContent`)
		s, _ := v.(string)
		return s
	}
	browseStep(t, b, press("Control+Home"))
	if nvda, _, _ := browseStep(t, b, press("b")); !reflect.DeepEqual(nvda, []string{"Go", "button"}) || active() == "go" {
		t.Fatalf("b to the button: NVDA %q, focus on %q", nvda, active())
	}
	// VoiceOver hears the focus move as any.
	nvda, vo, results = browseStep(t, b, press("NVDA+Space"))
	if NVDAMode(b) != action.NVDAModeFocus || active() != "go" || !reflect.DeepEqual(nvda, []string{"(sound: focus mode)", "Go", "button"}) || !reflect.DeepEqual(vo, []string{"Go", "button", onIn("button", "main"), "To click this button, press Control-Option-Space."}) || len(results) != 1 || !strings.Contains(results[0], "focused the element at its cursor") {
		t.Errorf("NVDA+Space on the button: mode %q, focus on %q, NVDA %q, VoiceOver %q, results %q", NVDAMode(b), active(), nvda, vo, results)
	}
	if _, err := b.active.Evaluate(`() => { document.getElementById('out').textContent = '' }`); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b, press("Enter"))
	if v, _ := b.active.Evaluate(`() => document.getElementById('out').textContent`); v != "Searched cats" {
		t.Errorf("Enter after NVDA+Space on the button: out = %q", v)
	}
	// A link.
	browseStep(t, b, press("NVDA+Space"), press("Control+Home"), press("k"))
	if nvda, _, _ := browseStep(t, b, press("NVDA+Space")); active() != "terms" || !reflect.DeepEqual(nvda, []string{"(sound: focus mode)", "terms", "link"}) {
		t.Errorf("NVDA+Space on the link: focus on %q, NVDA %q", active(), nvda)
	}
	// On the element already focused, and on plain text, focus stays: only
	// the sound.
	browseStep(t, b, press("NVDA+Space"))
	if nvda, _, _ := browseStep(t, b, press("NVDA+Space")); active() != "terms" || !reflect.DeepEqual(nvda, []string{"(sound: focus mode)"}) {
		t.Errorf("NVDA+Space on the focused link: focus on %q, NVDA %q", active(), nvda)
	}
	browseStep(t, b, press("NVDA+Space"), press("Control+Home"))
	nvda, _, results = browseStep(t, b, press("NVDA+Space"))
	if active() != "terms" || !reflect.DeepEqual(nvda, []string{"(sound: focus mode)"}) || len(results) != 1 || !strings.Contains(results[0], "switched to focus mode: keys reach the page") {
		t.Errorf("NVDA+Space on the heading: focus on %q, NVDA %q, results %q", active(), nvda, results)
	}
	// A focus handler that moves focus on: the element at the cursor
	// doesn't keep focus, so the result doesn't claim it did.
	browseStep(t, b, press("NVDA+Space"), goTo(srv.URL+"/redirect"), press("Control+Home"))
	nvda, _, results = browseStep(t, b, press("NVDA+Space"))
	if active() != "o" || !reflect.DeepEqual(nvda, []string{"(sound: focus mode)", "Other", "button"}) || len(results) != 1 || strings.Contains(results[0], "focused the element at its cursor") || !strings.Contains(results[0], "switched to focus mode: keys reach the page") {
		t.Errorf("NVDA+Space on the redirecting button: focus on %q, NVDA %q, results %q", active(), nvda, results)
	}

	// A list item is read-only by default in Chromium, so NVDA stays in
	// browse mode on it (VoiceOver speaking it in its own words), and Enter clicks it; unless its
	// list is focusable (#13221, NVDA's
	// test_focus_mode_on_focusable_read_only_lists).
	browseStep(t, b, goTo(srv.URL+"/plainlistitem"), nvdaMode(action.NVDAModeBrowse), press("Tab"))
	nvda, vo, _ = browseStep(t, b, press("Tab"))
	if NVDAMode(b) != action.NVDAModeBrowse || slices.Contains(nvda, "(sound: focus mode)") || !reflect.DeepEqual(vo, []string{"list", "1 item", "Inbox", "clickable", "1 of 1"}) || !slices.Contains(nvda, "Inbox") {
		t.Errorf("Tab to a plain list item: mode %q, NVDA %q, VoiceOver %q", NVDAMode(b), nvda, vo)
	}
	// Enter on its text (End: off the list marker, a pseudo-element the
	// session can't click).
	nvda, _, _ = browseStep(t, b, press("End"), press("Enter"))
	if v, _ := b.active.Evaluate(`() => String(window.clicks || 0)`); NVDAMode(b) != action.NVDAModeBrowse || slices.Contains(nvda, "(sound: focus mode)") || v != "1" {
		t.Errorf("Enter on a plain list item: mode %q, NVDA %q, clicks %v", NVDAMode(b), nvda, v)
	}
	browseStep(t, b, goTo(srv.URL+"/focusablelist"), nvdaMode(action.NVDAModeBrowse), press("Tab"))
	nvda, _, _ = browseStep(t, b, press("Tab"))
	if want := []string{"Messages", "list", "level 1", "Todd Kloots Hello all. At 1:30 PM", "1 of 1", "(sound: focus mode)"}; NVDAMode(b) != action.NVDAModeFocus || !reflect.DeepEqual(nvda, want) {
		t.Errorf("Tab to a focusable list's item: mode %q, NVDA %q, want %q", NVDAMode(b), nvda, want)
	}
}

// Enter in browse mode focuses the innermost focusable element at the
// cursor first (script_activatePosition's _focusLastFocusableObject), then
// activates the object at the cursor. NVDA set that focus itself, so its
// focus event overlaps the cursor: nothing is said and NVDA stays in browse
// mode, even on a focusable table row (event_gainFocus checks
// shouldPassThrough only when the focus doesn't overlap), and the cell,
// which can't take focus, is clicked. VoiceOver hears the focus move as any.
func TestE2EActivateFocusesFirstNVDA(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/doc")
	do(t, b, js(`document.body.innerHTML = '<h1>Top</h1>'
		+ '<table><tr><th>Name</th><th>Kind</th></tr><tr tabindex="0" id="row" onclick="window.rowClicks = (window.rowClicks || 0) + 1"><td>Alpha</td><td>Beta</td></tr></table>'
		+ '<div tabindex="0" id="card"><h2>Card title</h2><p>Card body</p></div><p>End</p>'`))
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	eval := func(code string) string {
		t.Helper()
		v, err := b.active.Evaluate(code)
		if err != nil {
			t.Fatal(err)
		}
		s, _ := v.(string)
		return s
	}
	active := func() string { return eval(`() => document.activeElement.id`) }

	browseStep(t, b, press("t"))
	if nvda, _, _ := browseStep(t, b, press("Control+Alt+ArrowDown")); len(nvda) == 0 || nvda[len(nvda)-1] != "Alpha" || active() == "row" {
		t.Fatalf("t to the table, Control+Alt+ArrowDown to the row's cell: NVDA %q, focus on %q", nvda, active())
	}
	nvda, vo, results := browseStep(t, b, press("Enter"))
	if NVDAMode(b) != action.NVDAModeBrowse || len(nvda) != 0 || active() != "row" || eval(`() => String(window.rowClicks)`) != "1" || len(results) != 1 || !strings.Contains(results[0], "moved the page's focus") || !strings.Contains(results[0], "then activated the element") {
		t.Errorf("Enter on a cell of a focusable row: mode %q, NVDA %q, focus on %q, clicks %s, results %q", NVDAMode(b), nvda, active(), eval(`() => String(window.rowClicks)`), results)
	}
	if want := []string{"table", "2 columns, 2 rows", "clickable"}; !reflect.DeepEqual(vo, want) {
		t.Errorf("Enter on a cell of a focusable row: VoiceOver %q, want %q", vo, want)
	}
	// Again: the row has focus already, so only the click.
	if nvda, vo, _ := browseStep(t, b, press("Enter")); len(nvda) != 0 || len(vo) != 0 || eval(`() => String(window.rowClicks)`) != "2" {
		t.Errorf("Enter again on the cell: NVDA %q, VoiceOver %q, clicks %s", nvda, vo, eval(`() => String(window.rowClicks)`))
	}

	// A heading inside a focusable card: the card gets focus, silently.
	if nvda, _, _ := browseStep(t, b, press("2")); !reflect.DeepEqual(nvda, []string{"Card title", "heading", "level 2"}) {
		t.Fatalf("2 to the card's heading: NVDA %q", nvda)
	}
	nvda, vo, _ = browseStep(t, b, press("Enter"))
	if NVDAMode(b) != action.NVDAModeBrowse || len(nvda) != 0 || active() != "card" {
		t.Errorf("Enter on the card's heading: mode %q, NVDA %q, focus on %q", NVDAMode(b), nvda, active())
	}
	if want := []string{"Card title Card body"}; !reflect.DeepEqual(vo, want) {
		t.Errorf("Enter on the card's heading: VoiceOver %q, want %q", vo, want)
	}
	// The next key starts from the card: Shift+Tab goes back to the row.
	if nvda, _, _ := browseStep(t, b, press("Shift+Tab")); active() != "row" || len(nvda) == 0 {
		t.Errorf("Shift+Tab from the card: NVDA %q, focus on %q", nvda, active())
	}

	// VoiceOver heard what it hears for any focus move to them.
	for _, c := range []struct {
		id   string
		want []string
	}{{"card", []string{"Card title Card body"}}, {"row", []string{"table", "2 columns, 2 rows", "clickable"}}} {
		browseStep(t, b, js(`document.activeElement.blur()`))
		if _, vo, _ := browseStep(t, b, js(`document.getElementById('`+c.id+`').focus()`)); !reflect.DeepEqual(vo, c.want) {
			t.Errorf("script focus on the %s: VoiceOver %q, want %q", c.id, vo, c.want)
		}
	}
}

// One-key pass-through (NVDA+F2, or nvdaChangeMode) lets exactly one key
// reach the page, then NVDA is back in its mode: in browse mode, the next
// letter reaches the page instead of jumping, and the one after it jumps.
func TestE2EOneKeyPassThrough(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/doc")
	keys := func() string {
		v, _ := b.active.Evaluate(`() => window.keys.join(",")`)
		s, _ := v.(string)
		return s
	}
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	nvda, vo, _ := browseStep(t, b, press("NVDA+F2"))
	if !reflect.DeepEqual(nvda, []string{"Pass next key through"}) || len(vo) != 0 || NVDAMode(b) != action.NVDAModeOneKeyPass {
		t.Errorf("NVDA+F2: NVDA %q, VoiceOver %q, mode %q", nvda, vo, NVDAMode(b))
	}
	nvda, _, results := browseStep(t, b, press("h"))
	if keys() != "h" || len(nvda) != 0 || NVDAMode(b) != action.NVDAModeBrowse || len(results) != 1 || !strings.Contains(results[0], "passed this key straight through") {
		t.Errorf("the passed h: page keys %q, NVDA %q, mode %q, results %q", keys(), nvda, NVDAMode(b), results)
	}
	if nvda, _, _ := browseStep(t, b, press("h")); keys() != "h" || !reflect.DeepEqual(nvda, []string{"Search", "heading", "level 2"}) {
		t.Errorf("the next h: page keys %q, NVDA %q", keys(), nvda)
	}
	// Set with nvdaChangeMode, and through type: the first character
	// reaches the page, the rest is NVDA's again.
	if nvda, _, _ := browseStep(t, b, nvdaMode(action.NVDAModeOneKeyPass)); !reflect.DeepEqual(nvda, []string{"Pass next key through"}) {
		t.Errorf("nvdaChangeMode: NVDA %q", nvda)
	}
	nvda, _, _ = browseStep(t, b, action.Action{Type: action.TypeType, Data: action.Typing{Text: "zk"}})
	if keys() != "h,z" || !reflect.DeepEqual(nvda, []string{"no next link"}) || NVDAMode(b) != action.NVDAModeBrowse {
		t.Errorf("typing zk: page keys %q, NVDA %q, mode %q", keys(), nvda, NVDAMode(b))
	}
	// NVDA+F2 then NVDA+h: the whole key is passed, so the page gets Insert
	// then h (not an unknown key), and the bare key is echoed.
	if err := b.active.Focus("#q"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	browseStep(t, b, press("NVDA+F2"))
	nvda, _, results = browseStep(t, b, press("NVDA+h"))
	if keys() != "h,z,Insert,h" || !reflect.DeepEqual(nvda, []string{"h"}) || NVDAMode(b) != action.NVDAModeFocus || len(results) != 1 || !strings.Contains(results[0], "passed this key straight through") {
		t.Errorf("NVDA+F2, NVDA+h: page keys %q, NVDA %q, mode %q, results %q", keys(), nvda, NVDAMode(b), results)
	}
	// From browse mode with the field still focused: NVDA is back in browse
	// mode before the key, and echoes it (event_typedCharacter on the
	// editable focus, which browse mode doesn't handle).
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	browseStep(t, b, press("NVDA+F2"))
	nvda, _, _ = browseStep(t, b, press("h"))
	if keys() != "h,z,Insert,h,h" || !reflect.DeepEqual(nvda, []string{"h"}) || NVDAMode(b) != action.NVDAModeBrowse {
		t.Errorf("NVDA+F2, h in browse mode on the field: page keys %q, NVDA %q, mode %q", keys(), nvda, NVDAMode(b))
	}
}

// The key NVDA passes through never reaches inputCore.executeGesture
// (keyboardHandler.internal_keyDownEvent returns first), so it leaves NVDA's
// speech alone: after a say all and NVDA+F2 in one batch, a passed letter
// reaches the page and cuts nothing off, and a passed Shift doesn't pause
// speech: "Pass next key through" is heard. NVDA+F2 itself cancels, as any
// command does, so it, not the passed key, stops say all (the cursor where
// say all started, as with Control).
func TestE2EOneKeyPassThroughSpeech(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/doc")
	keys := func() string {
		v, _ := b.active.Evaluate(`() => window.keys.join(",")`)
		s, _ := v.(string)
		return s
	}
	last := func(nvda []string) string {
		if len(nvda) == 0 {
			return ""
		}
		return nvda[len(nvda)-1]
	}
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	browseStep(t, b, press("NVDA+ArrowDown"), press("Control"))
	stopped, _, _ := browseStep(t, b, press("ArrowDown")) // where a stopped say all leaves the cursor
	for _, c := range []struct{ key, keys string }{{"z", "Control,z"}, {"Shift", "Control,z,Shift"}} {
		browseStep(t, b, press("Control+Home"))
		said := Perform(b, []action.Action{press("NVDA+ArrowDown"), press("NVDA+F2"), press(c.key)})
		for _, d := range said {
			if !d.Succeeded {
				t.Fatalf("%v failed: %s", d.Action.Type, *d.Reason)
			}
		}
		time.Sleep(200 * time.Millisecond)
		all := TakeAnnouncements(b)
		var heard, cutOff []string
		for _, a := range all {
			if !a.NVDA {
				continue
			}
			if a.NVDACutOff {
				cutOff = append(cutOff, a.Text)
			} else {
				heard = append(heard, a.Text)
			}
		}
		if !reflect.DeepEqual(heard, []string{"Pass next key through"}) || len(cutOff) == 0 {
			t.Errorf("say all, NVDA+F2, then %s: heard %q, cut off %q; want say all cut off by NVDA+F2, its message heard", c.key, heard, cutOff)
		}
		if keys() != c.keys || NVDAMode(b) != action.NVDAModeBrowse {
			t.Errorf("say all, NVDA+F2, then %s: page keys %q, mode %q", c.key, keys(), NVDAMode(b))
		}
		if nvda, _, _ := browseStep(t, b, press("ArrowDown")); last(nvda) != last(stopped) {
			t.Errorf("say all, NVDA+F2, then %s, then ArrowDown: %q, want %q (say all stopped by NVDA+F2)", c.key, nvda, stopped)
		}
	}
}

// Input help (NVDA+1) describes keys instead of performing them: nothing
// reaches the page and the reading cursor doesn't move, until NVDA+1 turns it
// off, back in browse mode.
func TestE2EInputHelp(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/doc")
	keys := func() string {
		v, _ := b.active.Evaluate(`() => window.keys.join(",")`)
		s, _ := v.(string)
		return s
	}
	// globalCommands' unbound scripts bound in Gestures: input help says
	// their descriptions, running none.
	s := preset.NVDADefaults()
	s.Gestures = map[string]string{
		"kb:nvda+alt+c": "reportCaretLanguage", "kb:nvda+alt+y": "review_currentSymbol",
		"kb:nvda+alt+s": "toggleSimpleReviewMode", "kb:nvda+alt+n": "reportLinkDestinationInWindow",
	}
	SetNVDASettings(b, &s)
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	nvda, vo, _ := browseStep(t, b, press("NVDA+1"))
	if !reflect.DeepEqual(nvda, []string{"input help on. Press NVDA plus 1 again to turn it off."}) || len(vo) != 0 {
		t.Errorf("NVDA+1: NVDA %q, VoiceOver %q", nvda, vo)
	}
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"h", []string{"h", "moves to the next heading"}},
		// Every character key has a script in browse mode, so no character
		// is said; the key's name is at symbol level all, a shifted symbol
		// named by its key.
		{"Shift+H", []string{"shift plus h", "moves to the previous heading"}},
		{"Shift+Z", []string{"shift plus z"}},
		{"<", []string{"shift plus comma,", "Moves to the start of the container element, such as a list or table"}},
		{"Tab", []string{"tab"}},
		{"ArrowDown", []string{"down arrow"}},
		{"NVDA+h", []string{"NVDA plus h"}}, // no command: kept from the page too
		{"NVDA+Alt+c", []string{"NVDA plus alt plus c", "Reports the language for the text under the caret. If pressed twice, presents the information in browse mode"}},
		{"NVDA+Alt+y", []string{"NVDA plus alt plus y", "Reports the symbol where the review cursor is positioned. Pressed twice, shows the symbol and the text used to speak it in browse mode"}},
		{"NVDA+Alt+s", []string{"NVDA plus alt plus s", "Toggles simple review mode on and off"}},
		{"NVDA+Alt+n", []string{"NVDA plus alt plus n", "Displays the destination URL of the link at the position of caret or focus in a window, instead of just speaking it. May be preferred by braille users."}},
		{"NVDA+F1", []string{"NVDA plus f 1", "Logs information about the current navigator object which is useful to developers and activates the log viewer so the information can be examined."}},
	} {
		if nvda, _, results := browseStep(t, b, press(c.key)); !reflect.DeepEqual(nvda, c.want) || len(results) != 1 || !strings.Contains(results[0], "described this key") {
			t.Errorf("%s: NVDA %q, results %q, want NVDA %q", c.key, nvda, results, c.want)
		}
	}
	nvda, _, _ = browseStep(t, b, action.Action{Type: action.TypeType, Data: action.Typing{Text: "k"}})
	if !reflect.DeepEqual(nvda, []string{"k", "moves to the next link"}) {
		t.Errorf("typing k: NVDA %q", nvda)
	}
	if keys() != "" {
		t.Errorf("keys reached the page: %q", keys())
	}
	if !NVDASettings(b).SimpleReviewMode || b.nvda.message != nil {
		t.Errorf("input help ran a bound script: simple review mode %v, message %+v", NVDASettings(b).SimpleReviewMode, b.nvda.message)
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+1")); !reflect.DeepEqual(nvda, []string{"NVDA plus 1", "input help off"}) || NVDAMode(b) != action.NVDAModeBrowse {
		t.Errorf("NVDA+1 again: NVDA %q, mode %q", nvda, NVDAMode(b))
	}
	// The cursor didn't move while input help was on: H still finds the
	// second heading next.
	if nvda, _, _ := browseStep(t, b, press("h")); !reflect.DeepEqual(nvda, []string{"Search", "heading", "level 2"}) {
		t.Errorf("h after input help: NVDA %q", nvda)
	}
	// From focus mode, a key with no command says the character it types,
	// a capital spelled, and "!" is named by its key.
	browseStep(t, b, nvdaMode(action.NVDAModeFocus), press("NVDA+1"))
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"Shift+H", []string{"shift plus h", "(higher pitch)", "H"}},
		{"!", []string{"shift plus 1", "bang"}},
		{",", []string{"comma,"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(c.key)); !reflect.DeepEqual(nvda, c.want) {
			t.Errorf("focus mode input help, %s: NVDA %q, want %q", c.key, nvda, c.want)
		}
	}
	// With NVDA's braille display on, each is brailled first, as a message
	// (_handleInputHelp's brailleItems), the speech unchanged; NVDA+1
	// brailles its name, then "input help off".
	SetNVDABraille(b, true)
	for _, c := range []struct {
		key         string
		said, shown []string
	}{
		{"!", []string{"shift plus 1", "bang"}, []string{"shift+1\t\t!"}},
		{"Shift+H", []string{"shift plus h", "(higher pitch)", "H"}, []string{"shift+h\t\tH"}},
		{"NVDA+1", []string{"NVDA plus 1", "input help off"}, []string{"NVDA+1", "input help off"}},
	} {
		if _, shown, _, nvda, _ := nvdaBrailleStep(t, b, press(c.key)); !reflect.DeepEqual(nvda, c.said) || !reflect.DeepEqual(shown, c.shown) {
			t.Errorf("focus mode input help with braille, %s: NVDA %q, braille %q; want %q, %q", c.key, nvda, shown, c.said, c.shown)
		}
	}
	SetNVDABraille(b, false)
	if keys() != "" {
		t.Errorf("keys reached the page: %q", keys())
	}

	// Windows Sticky Keys on (stickykeys.go): input help names the press
	// that latches NVDA's key, after its beep, and describes the latched
	// gesture (Insert, then T, is NVDA+T); the lock and release presses
	// never reach it, only their beeps are heard.
	SetNVDASettings(b, settingsWith(func(s *preset.NVDASettings) { s.StickyKeys = true }))
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("NVDA+1"))
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"Insert", []string{stickyNVDABeep, "NVDA"}},
		{"t", []string{"NVDA plus t", "Reports the title of the current application or foreground window. If pressed twice, spells the title. If pressed three times, copies the title to the clipboard"}},
		{"h", []string{"h", "moves to the next heading"}},
		{"Insert", []string{stickyNVDABeep, "NVDA"}},
		{"Insert", []string{stickyNVDABeep}},
		{"h", []string{"NVDA plus h"}},
		{"Insert", []string{stickyNVDAReleaseBeep}},
		{"h", []string{"h", "moves to the next heading"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(c.key)); !reflect.DeepEqual(nvda, c.want) {
			t.Errorf("Sticky Keys input help, %s: NVDA %q, want %q", c.key, nvda, c.want)
		}
	}
	browseStep(t, b, press("NVDA+1"))
	if NVDAMode(b) != action.NVDAModeBrowse || keys() != "" {
		t.Errorf("Sticky Keys input help off: mode %q, keys reached the page: %q", NVDAMode(b), keys())
	}
	SetNVDASettings(b, settingsWith(func(s *preset.NVDASettings) { s.StickyKeys = false }))

	// Input help catches keys alone (inputCore's isInputHelpActive): a
	// timer focusing a field is spoken in browse mode's words, then browse
	// mode switches to focus mode, as without input help, which stays on;
	// NVDA+1 then leaves NVDA in focus mode.
	wait := action.Action{Type: action.TypeWait, Data: action.Wait{Milliseconds: 300}}
	browseStep(t, b, press("Control+Home"), press("NVDA+1"))
	nvda, vo, _ = browseStep(t, b, js(`setTimeout(() => document.getElementById('q').focus(), 50)`), wait)
	if want := []string{"main landmark", "Query", "edit", "blank", "(sound: focus mode)"}; !reflect.DeepEqual(nvda, want) || len(vo) == 0 {
		t.Errorf("timer focus in input help: NVDA %q, want %q; VoiceOver %q", nvda, want, vo)
	}
	if NVDAMode(b) != action.NVDAModeInputHelp {
		t.Errorf("timer focus in input help: mode %q, want input help still", NVDAMode(b))
	}
	if nvda, _, results := browseStep(t, b, press("h")); len(nvda) == 0 || nvda[0] != "h" || len(results) != 1 || !strings.Contains(results[0], "described this key") {
		t.Errorf("h after the timer focus: NVDA %q, results %q, want it described", nvda, results)
	}
	if browseStep(t, b, press("NVDA+1")); NVDAMode(b) != action.NVDAModeFocus {
		t.Errorf("NVDA+1 after the timer focus: mode %q, want focus", NVDAMode(b))
	}

	// The same over review mode over browse mode: the field's focus switches
	// browse mode to focus mode under review, input help staying on.
	browseStep(t, b, js(`document.activeElement.blur()`), nvdaMode(action.NVDAModeBrowse), press("Control+Home"), nvdaMode(action.NVDAModeReview), press("NVDA+1"))
	nvda, _, _ = browseStep(t, b, js(`setTimeout(() => document.getElementById('q').focus(), 50)`), wait)
	if want := []string{"main landmark", "Query", "edit", "blank", "(sound: focus mode)"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("timer focus in input help over review: NVDA %q, want %q", nvda, want)
	}
	if NVDAMode(b) != action.NVDAModeInputHelp {
		t.Errorf("timer focus in input help over review: mode %q, want input help still", NVDAMode(b))
	}
	browseStep(t, b, press("NVDA+1"))
	if NVDAMode(b) != action.NVDAModeReview || b.nvda.before != action.NVDAModeFocus {
		t.Errorf("NVDA+1 after the focus over review: mode %q over %q, want review over focus", NVDAMode(b), b.nvda.before)
	}

	// A page navigating by itself while input help is on is read as a page
	// load: its sound, title and say all, input help staying on.
	browseStep(t, b, js(`document.activeElement.blur()`), nvdaMode(action.NVDAModeBrowse), press("NVDA+1"))
	nvda, _, _ = browseStep(t, b, js(`setTimeout(() => { location.href = '/spaces' }, 50)`), wait)
	want := []string{"Spaces", "Hello big world", "Alpha beta gamma delta epsilon zeta eta theta iota kappa lambda mu nu xi omicron pi rho sigma tau", "upsilon phi chi psi omega.", "End."}
	if !reflect.DeepEqual(nvda, want) {
		t.Errorf("page navigating in input help: NVDA %q, want %q", nvda, want)
	}
	if NVDAMode(b) != action.NVDAModeInputHelp || b.nvda.before != action.NVDAModeBrowse {
		t.Errorf("page navigating in input help: mode %q over %q, want input help over browse", NVDAMode(b), b.nvda.before)
	}
	if browseStep(t, b, press("NVDA+1")); NVDAMode(b) != action.NVDAModeBrowse {
		t.Errorf("NVDA+1 after the load: mode %q, want browse", NVDAMode(b))
	}

	// With speech on demand input help lets everything through too: the
	// page load's say all is read as well.
	b.nvda.speech = preset.NVDASpeechOnDemand
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("NVDA+1"))
	nvda, _, _ = browseStep(t, b, js(`setTimeout(() => { location.href = '/spaces' }, 50)`), wait)
	if !reflect.DeepEqual(nvda, want) {
		t.Errorf("on demand, page navigating in input help: NVDA %q, want %q", nvda, want)
	}
}

// Review mode reads with NVDA's review cursor and its numpad keys, without
// moving the browse mode cursor or reaching the page; at the edges NVDA says
// "Top", "Bottom", "Left" or "Right". Other keys act as in browse mode.
func TestE2EReviewMode(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/doc")
	keys := func() string {
		v, _ := b.active.Evaluate(`() => window.keys.join(",")`)
		s, _ := v.(string)
		return s
	}
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	if nvda, vo, _ := browseStep(t, b, nvdaMode(action.NVDAModeReview)); !reflect.DeepEqual(nvda, []string{"Document review"}) || len(vo) != 0 {
		t.Errorf("entering review: NVDA %q, VoiceOver %q", nvda, vo)
	}
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"Numpad8", []string{"heading", "level 1", "Welcome"}},
		{"Numpad7", []string{"Top", "heading", "level 1", "Welcome"}},
		{"Numpad9", []string{"Read the", "same page", "link", "terms", "first."}},
		{"Numpad6", []string{"the"}},
		{"Numpad5", []string{"the"}},
		{"Numpad1", []string{"space"}},
		{"Shift+Numpad1", []string{"(higher pitch)", "R"}},
		{"Numpad1", []string{"Left", "(higher pitch)", "R"}},
		{"Shift+Numpad9", []string{"Query", "edit", "button", "Go"}},
		{"Numpad9", []string{"Bottom", "Query", "edit", "button", "Go"}},
		{"NVDA+PageDown", []string{"Movement by page not supported"}},
	} {
		nvda, vo, results := browseStep(t, b, press(c.key))
		if !reflect.DeepEqual(nvda, c.want) || len(vo) != 0 {
			t.Errorf("%s: NVDA %q (VoiceOver %q), want %q", c.key, nvda, vo, c.want)
		}
		if len(results) != 1 || !strings.Contains(results[0], "review cursor") {
			t.Errorf("%s: results %q", c.key, results)
		}
	}
	if keys() != "" {
		t.Errorf("review keys reached the page: %q", keys())
	}
	// Sleep toggled in review mode keeps browse mode under it (sleep is the
	// app module's sleepMode, not a mode of the tree interceptor): NVDA
	// wakes in review mode, VoiceOver hearing nothing of it.
	if nvda, vo, _ := browseStep(t, b, press("NVDA+Shift+S")); !reflect.DeepEqual(nvda, []string{"Sleep mode on"}) || len(vo) != 0 || NVDAMode(b) != action.NVDAModeSleep {
		t.Errorf("sleep in review mode: NVDA %q, VoiceOver %q, mode %q", nvda, vo, NVDAMode(b))
	}
	if nvda, vo, _ := browseStep(t, b, press("NVDA+Shift+S")); len(nvda) == 0 || nvda[0] != "Sleep mode off" || len(vo) != 0 || NVDAMode(b) != action.NVDAModeReview {
		t.Errorf("waking in review mode: NVDA %q, VoiceOver %q, mode %q", nvda, vo, NVDAMode(b))
	}
	// The browse mode cursor stayed at the top: H, a browse mode key here,
	// finds the second heading next, and the review cursor follows it.
	if nvda, _, _ := browseStep(t, b, press("h")); !reflect.DeepEqual(nvda, []string{"Search", "heading", "level 2"}) || NVDAMode(b) != action.NVDAModeReview {
		t.Errorf("h in review mode: NVDA %q, mode %q", nvda, NVDAMode(b))
	}
	if nvda, _, _ := browseStep(t, b, press("Numpad8")); !reflect.DeepEqual(nvda, []string{"heading", "level 2", "Search"}) {
		t.Errorf("review after h: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, nvdaMode(action.NVDAModeBrowse)); NVDAMode(b) != action.NVDAModeBrowse || len(nvda) != 0 {
		t.Errorf("leaving review: mode %q, NVDA %q", NVDAMode(b), nvda)
	}
}

// Browse mode selects text with Shift and copies it with Control+C to the
// clipboard (NVDA's own copy); moving without Shift drops the selection. In
// native selection mode the selection is the page's, and Control+C reaches
// the page.
func TestE2ESelection(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/doc")
	keys := func() string {
		v, _ := b.active.Evaluate(`() => window.keys.join(",")`)
		s, _ := v.(string)
		return s
	}
	pageSelection := func() string {
		v, _ := b.active.Evaluate(`() => window.getSelection().toString()`)
		s, _ := v.(string)
		return s
	}
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"), press("ArrowDown"))
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"Shift+ArrowRight", []string{"R selected"}},
		{"Control+Shift+ArrowRight", []string{"ead selected"}},
		{"Control+c", []string{"Copied to clipboard: Read "}},
	} {
		if nvda, _, _ := browseStep(t, b, press(c.key)); !reflect.DeepEqual(nvda, c.want) {
			t.Errorf("%s: NVDA %q, want %q", c.key, nvda, c.want)
		}
	}
	if keys() != "" || pageSelection() != "" {
		t.Errorf("NVDA's own selection and copy reached the page: keys %q, selection %q", keys(), pageSelection())
	}
	if nvda, _, _ := browseStep(t, b, press("ArrowDown")); len(nvda) == 0 || nvda[len(nvda)-1] != "Read unselected" {
		t.Errorf("moving on: NVDA %q, want it to end with Read unselected", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("Control+c")); !reflect.DeepEqual(nvda, []string{"No selection"}) {
		t.Errorf("copying nothing: NVDA %q", nvda)
	}
	// The copied text is on the clipboard: paste it into the field.
	browseStep(t, b, typeText("#q", "x"), press("Backspace"), press("ControlOrMeta+v"))
	if v, _ := b.active.Evaluate(`() => document.getElementById('q').value`); v != "Read " {
		t.Errorf("pasted %q, want the copied Read ", v)
	}

	// Native selection mode: the page has the selection, and copies it.
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"), press("ArrowDown"))
	b.active.Evaluate(`() => { window.keys.length = 0 }`)
	if nvda, _, _ := browseStep(t, b, nvdaMode(action.NVDAModeNativeSelection)); !reflect.DeepEqual(nvda, []string{"Native app selection mode enabled"}) || NVDAMode(b) != action.NVDAModeNativeSelection {
		t.Errorf("native selection on: NVDA %q, mode %q", nvda, NVDAMode(b))
	}
	browseStep(t, b, press("Shift+ArrowRight"), press("Control+Shift+ArrowRight"))
	if got := pageSelection(); got != "Read " {
		t.Errorf("page selection = %q, want Read ", got)
	}
	if _, _, results := browseStep(t, b, press("Control+c")); keys() != "Control,c" || len(results) != 0 {
		t.Errorf("Control+C in native selection mode: page keys %q, results %q", keys(), results)
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+Shift+F10")); !reflect.DeepEqual(nvda, []string{"Native app selection mode disabled"}) || NVDAMode(b) != action.NVDAModeBrowse || pageSelection() != "" {
		t.Errorf("native selection off: NVDA %q, mode %q, page selection %q", nvda, NVDAMode(b), pageSelection())
	}
	// pageCaret is the page's selection: its range count, whether it is
	// collapsed, and its anchor's text and offset in it.
	pageCaret := func() string {
		v, _ := b.active.Evaluate(`() => {
  const s = window.getSelection();
  if (!s.anchorNode) return s.rangeCount + " " + s.isCollapsed;
  return s.rangeCount + " " + s.isCollapsed + " " + JSON.stringify(s.anchorNode.textContent) + "@" + s.anchorOffset;
}`)
		s, _ := v.(string)
		return s
	}
	// Turning it off leaves a caret at the start of NVDA's selection
	// (collapseAppSelection): the start of the field's pasted "Read ".
	if got, want := pageCaret(), `1 true "Read "@0`; got != want {
		t.Errorf("page selection after native selection off = %s, want %s", got, want)
	}
	// In native selection mode, moving without selecting clears the page's
	// selection; NVDA+Space puts a caret at the cursor (updateAppSelection),
	// or the selected range, before focus mode.
	browseStep(t, b, press("NVDA+Shift+F10"), press("Control+Home"), press("ArrowDown"), press("Control+ArrowRight"))
	if got := pageCaret(); got != "0 true" {
		t.Errorf("page selection after moving in native selection mode = %s, want none", got)
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+Space")); NVDAMode(b) != action.NVDAModeFocus || len(nvda) == 0 {
		t.Errorf("NVDA+Space in native selection mode: NVDA %q, mode %q", nvda, NVDAMode(b))
	}
	if got, want := pageCaret(), `1 true "Read the "@5`; got != want {
		t.Errorf("page selection after NVDA+Space = %s, want %s", got, want)
	}
	browseStep(t, b, press("NVDA+Space"), press("Control+Home"), press("ArrowDown"), press("Shift+ArrowRight"))
	browseStep(t, b, press("NVDA+Space"))
	if got := pageSelection(); NVDAMode(b) != action.NVDAModeFocus || got != "R" {
		t.Errorf("NVDA+Space with a selection in native selection mode: mode %q, page selection %q, want R", NVDAMode(b), got)
	}
	browseStep(t, b, press("NVDA+Space"), press("NVDA+Shift+F10"))
	if got, want := pageCaret(), `1 true "Read the "@0`; got != want {
		t.Errorf("page selection after native selection off = %s, want %s", got, want)
	}
	// In browse mode NVDA+Space leaves the page's selection alone.
	browseStep(t, b, press("ArrowDown"), press("NVDA+Space"))
	if got, want := pageCaret(), `1 true "Read the "@0`; got != want {
		t.Errorf("page selection after NVDA+Space in browse mode = %s, want %s", got, want)
	}
	browseStep(t, b, press("NVDA+Space"))

	// virtualBuffers.linesPerPage 2: Shift+Page Down selects two lines;
	// speech.maxSelectionReportingLength 5: from 5 characters on, NVDA says
	// how many, as NVDA+Shift+ArrowUp does (pressed twice too, which
	// spells a shorter one).
	do(t, b, js(`document.body.innerHTML = '<p>One</p><p>Two</p><p>Three</p><p>Four</p><p>Five</p>'`))
	for _, c := range []struct {
		label string
		set   func(*preset.NVDASettings)
		want  [][]string
	}{
		{"defaults", nil, [][]string{{"One Two Three Four Five selected"}, {"One Two Three Four Five selected"}}},
		{"2 lines, 5 characters", func(s *preset.NVDASettings) { s.LinesPerPage, s.MaxSelectionReportingLength = 2, 5 },
			[][]string{{"6 characters selected"}, {"6 characters selected"}, {"6 characters selected"}}},
		{"2 lines, 7 characters", func(s *preset.NVDASettings) { s.LinesPerPage, s.MaxSelectionReportingLength = 2, 7 },
			[][]string{{"One Two selected"}, {"One Two selected"}, {"(higher pitch)", "O", "n", "e", "(higher pitch)", "T", "w", "o"}}},
	} {
		s := preset.NVDADefaults()
		if c.set != nil {
			c.set(&s)
		}
		SetNVDASettings(b, &s)
		browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
		// The repeated NVDA+Shift+ArrowUp counts only within one batch.
		var as []action.Action
		for _, k := range []string{"Shift+PageDown", "NVDA+Shift+ArrowUp", "NVDA+Shift+ArrowUp"}[:len(c.want)] {
			as = append(as, press(k))
		}
		got, _, _ := browseStep(t, b, as...)
		var want []string
		for _, w := range c.want {
			want = append(want, w...)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: NVDA %q, want %q", c.label, got, want)
		}
		browseStep(t, b, press("ArrowDown"))
	}
	// A <br>'s line break is a character of NVDA's buffer (gecko_ia2 keeps
	// its "\n"); a paragraph's end is none. At 4 characters: "One" and the
	// break are 4, "Two" up to the next paragraph 3, and all of it 7.
	do(t, b, js(`document.body.innerHTML = '<p>One<br>Two</p><p>Three</p>'`))
	s := preset.NVDADefaults()
	s.MaxSelectionReportingLength = 4
	SetNVDASettings(b, &s)
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"Shift+ArrowDown", []string{"4 characters selected"}},
		{"Shift+ArrowDown", []string{"Two selected"}},
		{"NVDA+Shift+ArrowUp", []string{"7 characters selected"}},
		{"Shift+ArrowUp", []string{"Two unselected"}},
		{"ArrowUp", []string{"One", "4 characters unselected"}},
	} {
		if nvda, vo, _ := browseStep(t, b, press(c.key)); !reflect.DeepEqual(nvda, c.want) || len(vo) != 0 {
			t.Errorf("across a <br>, %s: NVDA %q, want %q; VoiceOver %q, want nothing", c.key, nvda, c.want, vo)
		}
	}
	// Document review's NVDA+F9 / NVDA+F10 count as the keys above do: the
	// start of "One", the next line's first character, is "One", the <br>'s
	// line feed and "T": 5 characters.
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"Control+Home", []string{"One"}},
		{"NVDA+F9", []string{"Start marked"}},
		{"Numpad9", []string{"Two"}},
		{"NVDA+F10", []string{"5 characters selected"}},
		{"NVDA+Shift+ArrowUp", []string{"5 characters selected"}},
	} {
		if nvda, vo, _ := browseStep(t, b, press(c.key)); !reflect.DeepEqual(nvda, c.want) || len(vo) != 0 {
			t.Errorf("review across a <br>, %s: NVDA %q, want %q; VoiceOver %q, want nothing", c.key, nvda, c.want, vo)
		}
	}
	SetNVDASettings(b, nil)
}

// Native selection mode belongs to each document, as NVDA's
// _nativeAppSelectionMode does: a page that loads starts with it off (Browse,
// Control+C copying NVDA's own selection), and each tab keeps its own.
func TestE2ESelectionPerDocument(t *testing.T) {
	e2e(t)
	srv := liveServer(t)
	b := openAnnouncing(t, srv, "/doc")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), nvdaMode(action.NVDAModeNativeSelection))
	if got := NVDAMode(b); got != action.NVDAModeNativeSelection {
		t.Fatalf("mode = %q, want native selection", got)
	}
	browseStep(t, b, goTo(srv.URL+"/spaces"))
	if got := NVDAMode(b); got != action.NVDAModeBrowse {
		t.Errorf("mode after loading /spaces = %q, want browse", got)
	}
	browseStep(t, b, press("Control+Home"), press("Shift+ArrowRight"))
	if nvda, _, _ := browseStep(t, b, press("Control+c")); !reflect.DeepEqual(nvda, []string{"Copied to clipboard: H"}) {
		t.Errorf("Control+C on the new page: NVDA %q, want NVDA's own copy", nvda)
	}

	// Each tab its own: on in the first, off in a new one, back on in the first.
	browseStep(t, b, nvdaMode(action.NVDAModeNativeSelection))
	browseStep(t, b, action.Action{Type: action.TypeTabOpen, Data: action.TabOpen{}})
	if got := NVDAMode(b); got != action.NVDAModeBrowse {
		t.Errorf("mode in a new tab = %q, want browse", got)
	}
	browseStep(t, b, action.Action{Type: action.TypeTabSwitch, Data: action.TabSwitch{Index: 1}})
	if got := NVDAMode(b); got != action.NVDAModeNativeSelection {
		t.Errorf("mode back in the first tab = %q, want native selection", got)
	}
	browseStep(t, b, action.Action{Type: action.TypeTabSwitch, Data: action.TabSwitch{Index: 2}})
	if got := NVDAMode(b); got != action.NVDAModeBrowse {
		t.Errorf("mode back in the second tab = %q, want browse", got)
	}
}

// Each tab is its own browse mode document to NVDA, keeping its mode and
// cursor: switching back says the mode's sound when it changed, "<title>
// document" and the line at the cursor, which reading goes on from
// (browseMode's event_treeInterceptor_gainFocus). In focus mode, with
// the document focused, the document's own first line follows "document".
// VoiceOver, a separate program, hears the web area gain focus in any of
// NVDA's modes: "<title>", "web content".
func TestE2ETabSwitchNVDA(t *testing.T) {
	e2e(t)
	srv := liveServer(t)
	b := openAnnouncing(t, srv, "/doc")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"), press("ArrowDown"), press("ArrowDown"))
	line, _, _ := browseStep(t, b, press("ArrowDown"))
	if !reflect.DeepEqual(line, []string{"bullet", "Pears"}) {
		t.Fatalf("the cursor's line: NVDA %q", line)
	}

	browseStep(t, b, action.Action{Type: action.TypeTabOpen, Data: action.TabOpen{}}, goTo(srv.URL+"/paras"), nvdaMode(action.NVDAModeFocus))
	if got := NVDAMode(b); got != action.NVDAModeFocus {
		t.Fatalf("mode in the second tab = %q, want focus", got)
	}
	// Text directly in its body: the root document's first line, read after
	// "document" when the document has focus in focus mode (doctext.go).
	browseStep(t, b, js(`document.body.prepend("Intro ")`))

	nvda, vo, _ := browseStep(t, b, action.Action{Type: action.TypeTabSwitch, Data: action.TabSwitch{Index: 1}})
	if want, wantVO := append([]string{"(sound: browse mode)", "Doc", "document"}, line...), []string{"Doc", "web content"}; !reflect.DeepEqual(nvda, want) || !reflect.DeepEqual(vo, wantVO) {
		t.Errorf("back in the first tab: NVDA %q, VoiceOver %q, want NVDA %q, VoiceOver %q", nvda, vo, want, wantVO)
	}
	if got := NVDAMode(b); got != action.NVDAModeBrowse {
		t.Errorf("mode back in the first tab = %q, want browse", got)
	}
	if nvda, _, _ := browseStep(t, b, press("ArrowDown")); !reflect.DeepEqual(nvda, []string{"out of list", "heading", "level 2", "Search"}) {
		t.Errorf("ArrowDown after the switch: NVDA %q, want the line after the cursor's", nvda)
	}

	// Single letter navigation is per document: turned off here, it stays off
	// here after a visit to the other tab.
	browseStep(t, b, press("NVDA+Shift+Space"))
	browseStep(t, b, action.Action{Type: action.TypeTabSwitch, Data: action.TabSwitch{Index: 2}})
	browseStep(t, b, action.Action{Type: action.TypeTabSwitch, Data: action.TabSwitch{Index: 1}})
	if nvda, _, _ := browseStep(t, b, press("h")); len(nvda) != 0 {
		t.Errorf("h after the switch, letter navigation off in this tab: NVDA %q, want nothing", nvda)
	}
	browseStep(t, b, press("NVDA+Shift+Space"))

	// VoiceOver hears the web area gain focus here too, the
	// document having it (Chromium's OnWindowFocused).
	nvda, vo, _ = browseStep(t, b, action.Action{Type: action.TypeTabSwitch, Data: action.TabSwitch{Index: 2}})
	if want, wantVO := []string{"(sound: focus mode)", "Paras", "document", "Intro"}, []string{"Paras", "web content"}; !reflect.DeepEqual(nvda, want) || !reflect.DeepEqual(vo, wantVO) {
		t.Errorf("back in the second tab: NVDA %q, VoiceOver %q, want NVDA %q, VoiceOver %q", nvda, vo, want, wantVO)
	}
	if got := NVDAMode(b); got != action.NVDAModeFocus {
		t.Errorf("mode back in the second tab = %q, want focus", got)
	}

	// The first tab reloaded while hidden is a new document: only its page
	// load is heard, not the old state.
	if _, err := b.context.Pages()[0].Reload(); err != nil {
		t.Fatal(err)
	}
	nvda, vo, _ = browseStep(t, b, action.Action{Type: action.TypeTabSwitch, Data: action.TabSwitch{Index: 1}})
	if len(nvda) < 4 || !reflect.DeepEqual(nvda[:3], []string{"(sound: browse mode)", "Doc", "main landmark"}) || !reflect.DeepEqual(vo, []string{"Doc", "web content"}) {
		t.Errorf("the first tab reloaded while hidden: NVDA %q, VoiceOver %q, want its page load, VoiceOver its title and \"web content\"", nvda, vo)
	}

	// Sound off: in focus mode the words come before the document.
	s := preset.NVDADefaults()
	s.PassThroughAudioIndication = false
	SetNVDASettings(b, &s)
	nvda, vo, _ = browseStep(t, b, action.Action{Type: action.TypeTabSwitch, Data: action.TabSwitch{Index: 2}})
	if want, wantVO := []string{"Focus mode", "Paras", "document", "Intro"}, []string{"Paras", "web content"}; !reflect.DeepEqual(nvda, want) || !reflect.DeepEqual(vo, wantVO) {
		t.Errorf("back in the second tab, sound off: NVDA %q, VoiceOver %q, want NVDA %q, VoiceOver %q", nvda, vo, want, wantVO)
	}
}

// Native selection mode puts exactly the selected text into the page's
// selection where the DOM's whitespace differs from what is read (runs
// collapsed, line-start whitespace dropped), and Shift+Control+ArrowDown /
// ArrowUp select by paragraph: a line without the 100-character wrapping.
func TestE2ESelectionWhitespaceAndParagraphs(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/spaces")
	pageSelection := func() string {
		v, _ := b.active.Evaluate(`() => window.getSelection().toString()`)
		s, _ := v.(string)
		return s
	}
	browseStep(t, b, nvdaMode(action.NVDAModeNativeSelection), press("Control+Home"), press("Control+ArrowRight"))
	browseStep(t, b, press("Shift+ArrowRight"), press("Shift+ArrowRight"), press("Shift+ArrowRight"))
	if got := pageSelection(); got != "big" {
		t.Errorf("page selection = %q, want big", got)
	}
	browseStep(t, b, press("Shift+Control+ArrowRight"))
	if got := pageSelection(); got != "big " {
		t.Errorf("page selection by word = %q, want %q", got, "big ")
	}

	const para = "Alpha beta gamma delta epsilon zeta eta theta iota kappa lambda mu nu xi omicron pi rho sigma tau upsilon phi chi psi omega."
	browseStep(t, b, press("ArrowDown"))
	if nvda, _, _ := browseStep(t, b, press("Shift+ArrowDown")); len(nvda) != 1 || strings.Contains(nvda[0], "omega") {
		t.Errorf("Shift+ArrowDown selects one line of the wrapped paragraph: NVDA %q", nvda)
	}
	browseStep(t, b, press("Shift+ArrowUp"))
	if nvda, _, _ := browseStep(t, b, press("Shift+Control+ArrowDown")); !reflect.DeepEqual(nvda, []string{para + " selected"}) {
		t.Errorf("Shift+Control+ArrowDown: NVDA %q, want the whole paragraph selected", nvda)
	}
	if got := strings.TrimSpace(pageSelection()); got != para {
		t.Errorf("page selection by paragraph = %q, want %q", got, para)
	}
	if nvda, _, _ := browseStep(t, b, press("Shift+Control+ArrowDown")); !reflect.DeepEqual(nvda, []string{"End. selected"}) {
		t.Errorf("the next paragraph: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("Shift+Control+ArrowUp")); !reflect.DeepEqual(nvda, []string{"End. unselected"}) {
		t.Errorf("Shift+Control+ArrowUp: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("Shift+Control+ArrowUp")); !reflect.DeepEqual(nvda, []string{para + " unselected"}) {
		t.Errorf("Shift+Control+ArrowUp again: NVDA %q", nvda)
	}
}

// NVDA+S cycles NVDA's speech mode in any NVDA mode. In on-demand, moving
// around is silent and say all speaks; in beeps, NVDA beeps instead of
// speaking; VoiceOver is unaffected. Where the speech mode drops say all's
// speech (off and beeps, and on-demand for a page load's), the cursor stays
// where say all started.
func TestE2ESpeechMode(t *testing.T) {
	e2e(t)
	srv := liveServer(t)
	b := openAnnouncing(t, srv, "/doc")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	if nvda, _, _ := browseStep(t, b, press("NVDA+s")); !reflect.DeepEqual(nvda, []string{"Speech mode on-demand"}) || NVDASpeechMode(b) != preset.NVDASpeechOnDemand || NVDAMode(b) != action.NVDAModeBrowse {
		t.Errorf("NVDA+S: NVDA %q, speech %q, mode %q", nvda, NVDASpeechMode(b), NVDAMode(b))
	}
	if nvda, _, _ := browseStep(t, b, press("ArrowDown")); len(nvda) != 0 {
		t.Errorf("on-demand, moving: NVDA %q, want silence", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+ArrowDown")); len(nvda) == 0 || nvda[0] != "Read the" {
		t.Errorf("on-demand, say all: NVDA %q, want it read", nvda)
	}
	// A trapped key's beep is a sound: it plays in on-demand too.
	if nvda, _, _ := browseStep(t, b, press("z")); !reflect.DeepEqual(nvda, []string{"(sound: default beep)"}) {
		t.Errorf("on-demand, a trapped key: NVDA %q, want the default beep", nvda)
	}
	browseStep(t, b, press("NVDA+s")) // off
	if nvda, _, _ := browseStep(t, b, press("NVDA+s")); !reflect.DeepEqual(nvda, []string{"Speech mode beeps"}) {
		t.Errorf("NVDA+S to beeps: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("Control+Home")); !reflect.DeepEqual(nvda, []string{"(beep)"}) {
		t.Errorf("beeps: NVDA %q, want one beep", nvda)
	}
	// Say all's speech never reaches the synthesizer in beeps mode, so its
	// callback that moves the caret never runs: one beep, the cursor stays
	// at the top, and ArrowDown goes on to the line after it.
	if nvda, _, results := browseStep(t, b, press("NVDA+ArrowDown")); !reflect.DeepEqual(nvda, []string{"(beep)"}) || b.nvda.line != 0 ||
		len(results) != 1 || !strings.Contains(results[0], "beeped once and read nothing") {
		t.Errorf("beeps, say all: NVDA %q, line %d, results %q; want one beep, the cursor at the top", nvda, b.nvda.line, results)
	}
	if nvda, _, _ := browseStep(t, b, press("ArrowDown")); !reflect.DeepEqual(nvda, []string{"(beep)"}) || b.nvda.line != 1 {
		t.Errorf("beeps, ArrowDown after say all: NVDA %q, line %d, want one beep and line 1", nvda, b.nvda.line)
	}
	browseStep(t, b, press("NVDA+s"), press("ArrowUp")) // talk, back at the top
	if nvda, _, _ := browseStep(t, b, press("ArrowDown")); len(nvda) == 0 || nvda[0] != "Read the" {
		t.Errorf("talk, ArrowDown from the top: NVDA %q", nvda)
	}
	browseStep(t, b, press("NVDA+s"), press("NVDA+s"), press("NVDA+s")) // beeps again
	// VoiceOver keeps talking in focus mode whatever NVDA's speech mode.
	nvda, vo, _ := browseStep(t, b, nvdaMode(action.NVDAModeFocus), press("Tab"))
	if len(vo) == 0 || !strings.Contains(strings.Join(nvda, "|"), "(beep)") || strings.Contains(strings.Join(nvda, "|"), "link") {
		t.Errorf("focus mode in beeps: VoiceOver %q, NVDA %q", vo, nvda)
	}
	browseStep(t, b, press("NVDA+s"))
	if NVDASpeechMode(b) != preset.NVDASpeechTalk {
		t.Errorf("back to talk: %q", NVDASpeechMode(b))
	}

	// A page load's say all isn't started from a script: in on-demand mode
	// NVDA drops the title and the say all, and the cursor stays at the top;
	// in beeps mode, one beep for each.
	b = openAnnouncing(t, srv, "/blank")
	browseStep(t, b, press("NVDA+s")) // on-demand
	nvda, _, _ = browseStep(t, b, goTo(srv.URL+"/doc"))
	if !reflect.DeepEqual(nvda, []string{"(sound: browse mode)"}) || b.nvda.line != 0 || NVDAMode(b) != action.NVDAModeBrowse {
		t.Errorf("on-demand, loading /doc: NVDA %q, line %d, mode %q; want the sound alone, the cursor at the top", nvda, b.nvda.line, NVDAMode(b))
	}
	browseStep(t, b, press("NVDA+s"), press("NVDA+s"), press("NVDA+s")) // off, beeps, talk
	// Nothing was read: the landmark is entered on the line after the top.
	if nvda, _, _ := browseStep(t, b, press("ArrowDown")); !reflect.DeepEqual(nvda, append([]string{"main landmark"}, docSayAll[4:9]...)) {
		t.Errorf("talk, ArrowDown after the load: NVDA %q, want the line after the top", nvda)
	}
	browseStep(t, b, press("NVDA+s"), press("NVDA+s"), press("NVDA+s")) // on-demand, off, beeps
	nvda, _, _ = browseStep(t, b, goTo(srv.URL+"/spaces"))
	if !reflect.DeepEqual(nvda, []string{"(beep)", "(beep)"}) || b.nvda.line != 0 {
		t.Errorf("beeps, loading /spaces: NVDA %q, line %d; want two beeps (the title, say all), the cursor at the top", nvda, b.nvda.line)
	}
}

// Sleep mode (NVDA+Shift+S, or nvdaChangeMode): NVDA says nothing about the
// page and every key reaches it, browse mode's included, until NVDA+Shift+S
// wakes NVDA, which announces focus again, back in its mode. Live regions
// are spoken asleep as awake (NVDA's in-process hook), unless dynamic
// content changes are off; ariaNotify and focus moves stay silent. Sleep
// silences NVDA alone: VoiceOver, a separate program, speaks all of it.
func TestE2ESleepMode(t *testing.T) {
	e2e(t)
	srv := liveServer(t)
	b := openAnnouncing(t, srv, "/doc")
	keys := func() string {
		v, _ := b.active.Evaluate(`() => window.keys.join(",")`)
		s, _ := v.(string)
		return s
	}
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	if nvda, vo, _ := browseStep(t, b, press("NVDA+Shift+S")); !reflect.DeepEqual(nvda, []string{"Sleep mode on"}) || len(vo) != 0 || NVDAMode(b) != action.NVDAModeSleep {
		t.Errorf("NVDA+Shift+S: NVDA %q, VoiceOver %q, mode %q", nvda, vo, NVDAMode(b))
	}
	nvda, vo, results := browseStep(t, b, press("h"), press("Tab"))
	if want := []string{"link", "terms", "main", onIn("link", "main"), linkHint}; len(nvda) != 0 || !reflect.DeepEqual(vo, want) || len(results) != 0 {
		t.Errorf("asleep: NVDA %q, VoiceOver %q, results %q, want NVDA silent, VoiceOver %q", nvda, vo, results, want)
	}
	if keys() != "h,Tab" {
		t.Errorf("asleep, the page got %q, want h,Tab", keys())
	}
	// Typing with type reaches the focused field asleep: VoiceOver echoes
	// each character, as for press.
	browseStep(t, b, press("Tab"))
	if nvda, vo, _ := browseStep(t, b, typeKeys("xy")); len(nvda) != 0 || !slices.Contains(vo, "x") || !slices.Contains(vo, "y") {
		t.Errorf("asleep, type xy: NVDA %q, VoiceOver %q, want NVDA silent, VoiceOver echoing x and y", nvda, vo)
	}
	// wakeItems wakes NVDA and returns NVDA's items, "~" marking one cut
	// off, and VoiceOver's words.
	wakeItems := func() (nvda, vo []string) {
		t.Helper()
		Perform(b, []action.Action{press("NVDA+Shift+S")})
		time.Sleep(200 * time.Millisecond)
		said := TakeAnnouncements(b)
		for _, it := range said {
			if it.NVDA && it.NVDACutOff {
				nvda = append(nvda, "~"+it.Text)
			} else if it.NVDA {
				nvda = append(nvda, it.Text)
			}
		}
		return nvda, preset.VoiceOverSaid(said)
	}
	// Focus moved to the field while asleep: NVDA's focus followed it
	// (doPreGainFocus), so waking's gainFocus enters no ancestor (no "main
	// landmark"), and browse mode switching to focus mode cancels speech
	// first, cutting "Sleep mode off" off: the field alone, then the focus
	// mode sound.
	nvda, vo = wakeItems()
	if len(vo) != 0 {
		t.Errorf("waking: VoiceOver %q, want silence (it heard the focus asleep)", vo)
	}
	if want := []string{"~Sleep mode off", "Query", "edit", "xy"}; !reflect.DeepEqual(nvda, append(want, "(sound: focus mode)")) || NVDAMode(b) != action.NVDAModeFocus {
		t.Errorf("waking in browse mode on the field: NVDA %q, mode %q; want %q, the focus mode sound, in focus mode", nvda, NVDAMode(b), want)
	}
	// Asleep in focus mode, focus moving to the button inside the main
	// landmark: waking speaks the button alone, no landmark.
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	browseStep(t, b, press("NVDA+Shift+S"))
	browseStep(t, b, press("Tab"))
	if nvda, vo := wakeItems(); !reflect.DeepEqual(nvda, []string{"Sleep mode off", "Go", "button"}) || len(vo) != 0 || NVDAMode(b) != action.NVDAModeFocus {
		t.Errorf("waking in focus mode on the button: NVDA %q, VoiceOver %q, mode %q; want Sleep mode off, Go, button in focus mode", nvda, vo, NVDAMode(b))
	}
	// Asleep in browse mode, focus moving back to the link inside the
	// main landmark: waking reads it as browse mode's text (speakTextInfo,
	// its containers against the cursor's, which is in the landmark
	// already), no mode change.
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	browseStep(t, b, press("NVDA+Shift+S"))
	browseStep(t, b, press("Shift+Tab"), press("Shift+Tab"))
	if nvda, vo := wakeItems(); !reflect.DeepEqual(nvda, []string{"Sleep mode off", "terms", "same page", "link"}) || len(vo) != 0 || NVDAMode(b) != action.NVDAModeBrowse {
		t.Errorf("waking in browse mode on the link: NVDA %q, VoiceOver %q, mode %q; want Sleep mode off, then the link, in browse mode", nvda, vo, NVDAMode(b))
	}

	// Live regions: NVDA's in-process hook speaks them asleep too, as awake
	// (the assertive one, Spri.NEXT, cutting in alike); VoiceOver speaks them
	// as awake. ariaNotify (a liveRegionChange event) and focus speech stay
	// silent for NVDA alone.
	sleep := func() {
		t.Helper()
		if nvda, _, _ := browseStep(t, b, press("NVDA+Shift+S")); !reflect.DeepEqual(nvda, []string{"Sleep mode on"}) {
			t.Fatalf("NVDA+Shift+S: NVDA %q", nvda)
		}
	}
	wake := func() {
		t.Helper()
		browseStep(t, b, press("NVDA+Shift+S"))
		if NVDAMode(b) == action.NVDAModeSleep {
			t.Fatal("still asleep")
		}
	}
	// live runs code and returns, after a while, NVDA's items and
	// VoiceOver's words.
	live := func(code string) (nvda []preset.Announcement, vo []string) {
		t.Helper()
		do(t, b, js(code))
		time.Sleep(700 * time.Millisecond)
		said := TakeAnnouncements(b)
		for _, a := range said {
			if a.NVDA {
				a.VoiceOver, a.VoiceOverCutOff = false, false
				nvda = append(nvda, a)
			}
		}
		return nvda, preset.VoiceOverSaid(said)
	}
	update := `document.getElementById('po').textContent = 'Saved'; document.getElementById('as').textContent = 'Error'`
	empty := `document.getElementById('po').replaceChildren(); document.getElementById('as').replaceChildren()`
	live(`document.querySelector('main').insertAdjacentHTML('beforeend', '<div aria-live="polite" id="po"></div><div aria-live="assertive" id="as"></div>')`)
	awake, _ := live(update)
	if got := preset.NVDASaid(awake); !slices.Contains(got, "Saved") || !slices.Contains(got, "Error") {
		t.Fatalf("awake: NVDA %q, want Saved and Error", got)
	}
	live(empty)
	sleep()
	if asleep, vo := live(update); !reflect.DeepEqual(asleep, awake) || !reflect.DeepEqual(vo, []string{"Saved", voSoundAlert, "Error"}) {
		t.Errorf("asleep, live regions: NVDA %+v, VoiceOver %q; want NVDA %+v as awake, VoiceOver Saved, the alert sound, Error", asleep, vo, awake)
	}
	live(empty)
	// With NVDA's braille display on, asleep the polite region's text is
	// brailled as it is spoken (reportLiveRegion's braille.handler.message,
	// which doesn't check sleep), while a focus move shows nothing.
	SetNVDABraille(b, true)
	brailled := func(code string) (braille, nvda []string) {
		t.Helper()
		do(t, b, js(code))
		time.Sleep(700 * time.Millisecond)
		said := TakeAnnouncements(b)
		for _, it := range said {
			if it.NVDABraille {
				braille = append(braille, it.Text)
			}
		}
		return braille, preset.NVDASaid(said)
	}
	if braille, nvda := brailled(`document.getElementById('po').textContent = 'Saved'`); !reflect.DeepEqual(braille, []string{"Saved"}) || !reflect.DeepEqual(nvda, []string{"Saved"}) {
		t.Errorf("asleep, braille on, polite live region: NVDA braille %q, NVDA %q; want Saved brailled and spoken", braille, nvda)
	}
	if braille, nvda := brailled(`document.querySelector('main button').focus()`); len(braille) != 0 || len(nvda) != 0 {
		t.Errorf("asleep, braille on, focus move: NVDA braille %q, NVDA %q; want nothing", braille, nvda)
	}
	SetNVDABraille(b, false)
	live(empty)
	if nvda, vo := live(`document.getElementById('q').focus(); if (document.ariaNotify) document.ariaNotify('Done', { priority: 'high' })`); len(nvda) != 0 || !reflect.DeepEqual(vo, []string{"Query", "xy", "edit text", "Done"}) {
		t.Errorf("asleep, focus and ariaNotify: NVDA %+v, VoiceOver %q; want NVDA silent, VoiceOver the field and Done", nvda, vo)
	}
	// With dynamic content changes off (NVDA+5, a command: awake), the live
	// regions are silent asleep too.
	wake()
	if nvda, _, _ := browseStep(t, b, press("NVDA+5")); !reflect.DeepEqual(nvda, []string{"report dynamic content changes off"}) {
		t.Errorf("NVDA+5: NVDA %q", nvda)
	}
	sleep()
	// VoiceOver doesn't read NVDA's settings: it still speaks them.
	if nvda, vo := live(update); len(nvda) != 0 || !reflect.DeepEqual(vo, []string{"Saved", voSoundAlert, "Error"}) {
		t.Errorf("asleep, dynamic content changes off: NVDA %+v, VoiceOver %q; want NVDA silent, VoiceOver Saved, the alert sound, Error", nvda, vo)
	}

	// A page that loads while asleep has NVDA's page load on waking, after
	// "Sleep mode off" (the gainFocus toggleCurrentAppSleepMode fires
	// creates its browse mode document): its title and say all, the cursor
	// left at the last chunk read. VoiceOver speaks its own page load as the
	// page loads, and nothing on waking.
	wake()
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"), goTo(srv.URL+"/spaces")) // /doc left with the cursor at its top
	sleep()
	if nvda, vo, _ := browseStep(t, b, goTo(srv.URL+"/doc")); len(nvda) != 0 || !reflect.DeepEqual(vo, []string{"Doc", "web content"}) {
		t.Errorf("asleep, loading /doc: NVDA %q, VoiceOver %q, want NVDA silent, VoiceOver Doc, web content", nvda, vo)
	}
	nvda, vo, _ = browseStep(t, b, press("NVDA+Shift+S"))
	if want := append([]string{"Sleep mode off", "Doc"}, docSayAll...); !reflect.DeepEqual(nvda, want) || len(vo) != 0 || NVDAMode(b) != action.NVDAModeBrowse {
		t.Errorf("waking after loading /doc: NVDA %q, VoiceOver %q, mode %q; want NVDA %q in browse mode", nvda, vo, NVDAMode(b), want)
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+ArrowUp")); !reflect.DeepEqual(nvda, []string{"Query", "edit", "button", "Go"}) {
		t.Errorf("after waking's say all, the cursor's line: NVDA %q", nvda)
	}
	// Asleep in focus mode, waking to the new page plays browse mode's
	// sound first.
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	sleep()
	browseStep(t, b, goTo(srv.URL+"/spaces"))
	if nvda, _, _ := browseStep(t, b, press("NVDA+Shift+S")); len(nvda) < 3 || !reflect.DeepEqual(nvda[:3], []string{"Sleep mode off", "(sound: browse mode)", "Spaces"}) || NVDAMode(b) != action.NVDAModeBrowse {
		t.Errorf("waking from focus mode after loading /spaces: NVDA %q, mode %q", nvda, NVDAMode(b))
	}
	// Woken by nvdaChangeMode into another mode than the load ends in: the
	// mode change cancels the say all, as NVDA+Space after NVDA+Shift+S
	// would, leaving the cursor where it started.
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	sleep()
	browseStep(t, b, goTo(srv.URL+"/doc"))
	nvda, _, _ = browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	if NVDAMode(b) != action.NVDAModeFocus || len(nvda) < 2 || nvda[0] != "Sleep mode off" || nvda[len(nvda)-1] != "(sound: focus mode)" {
		t.Errorf("nvdaChangeMode Focus waking after loading /doc: NVDA %q, mode %q", nvda, NVDAMode(b))
	}
	// The say all was stopped: the cursor is still at the top of /doc.
	if nvda, _, _ := browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("NVDA+ArrowUp")); len(nvda) < 5 || !reflect.DeepEqual(nvda[len(nvda)-5:], []string{"main landmark", "Query", "edit", "button", "Go"}) {
		t.Errorf("after nvdaChangeMode Focus waking, the cursor's line: NVDA %q, want the top of /doc", nvda)
	}
	// The page unchanged: waking is as before, nothing read again.
	sleep()
	if nvda, _, _ := browseStep(t, b, press("NVDA+Shift+S")); !reflect.DeepEqual(nvda, []string{"Sleep mode off"}) || NVDAMode(b) != action.NVDAModeBrowse {
		t.Errorf("waking, page unchanged: NVDA %q, mode %q", nvda, NVDAMode(b))
	}
	// A tab that loaded while asleep, entered awake after waking on another
	// tab: its first awake focus is a page load's (the title and say all),
	// not a return to the document as it was left.
	browseStep(t, b, action.Action{Type: action.TypeTabOpen, Data: action.TabOpen{}}, goTo(srv.URL+"/blank"))
	browseStep(t, b, action.Action{Type: action.TypeTabSwitch, Data: action.TabSwitch{Index: 1}})
	sleep()
	browseStep(t, b, goTo(srv.URL+"/spaces"))
	browseStep(t, b, action.Action{Type: action.TypeTabSwitch, Data: action.TabSwitch{Index: 2}})
	if nvda, _, _ := browseStep(t, b, press("NVDA+Shift+S")); !reflect.DeepEqual(nvda, []string{"Sleep mode off"}) {
		t.Errorf("waking on the other tab: NVDA %q", nvda)
	}
	nvda, _, _ = browseStep(t, b, action.Action{Type: action.TypeTabSwitch, Data: action.TabSwitch{Index: 1}})
	if len(nvda) < 2 || nvda[0] != "Spaces" || nvda[1] == "document" {
		t.Errorf("entering the tab loaded while asleep: NVDA %q, want its page load (title, say all)", nvda)
	}
}

// Escape in focus mode NVDA entered by itself reaches the page, NVDA staying
// in focus mode with no sound, on a menu item, a check or radio menu item
// or a grid cell (browseMode's IGNORE_DISABLE_PASS_THROUGH_WHEN_FOCUSED_ROLES:
// ARIA menus get Escape unconditionally); on a column header, as on a text
// field, it switches back to browse mode and is kept from the page.
func TestE2EBrowseModeEscapeMenuGrid(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<button id="file" aria-haspopup="menu" aria-expanded="true">File</button>'
		+ '<div role="menu" id="menu" aria-label="File">'
		+ '<div role="menuitem" tabindex="-1" id="open">Open</div>'
		+ '<div role="menuitemcheckbox" aria-checked="false" tabindex="-1" id="wrap">Wrap</div>'
		+ '<div role="menuitemradio" aria-checked="true" tabindex="-1" id="small">Small</div></div>'
		+ '<div role="grid" aria-label="People"><div role="row">'
		+ '<span role="columnheader" tabindex="-1" id="name">Name</span><span role="columnheader">Age</span></div>'
		+ '<div role="row"><span role="gridcell" tabindex="-1" id="ann">Ann</span><span role="gridcell">30</span></div></div>'
		+ '<input id="q" aria-label="Query">';
		window.escapes = [];
		document.addEventListener('keydown', e => {
			if (e.key !== 'Escape') return;
			window.escapes.push(document.activeElement.id);
			if (document.activeElement.closest('[role=menu]')) document.getElementById('file').setAttribute('aria-expanded', 'false');
		});`))
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	escapes := func() string {
		v, _ := b.active.Evaluate(`() => window.escapes.join(",")`)
		s, _ := v.(string)
		return s
	}
	page := ""
	for _, c := range []struct {
		id      string
		toPage  bool
		results int
	}{
		{"open", true, 0}, {"wrap", true, 0}, {"small", true, 0}, {"ann", true, 0},
		{"name", false, 1}, {"q", false, 1},
	} {
		browseStep(t, b, js(`document.getElementById('`+c.id+`').focus()`))
		if NVDAMode(b) != action.NVDAModeFocus {
			t.Fatalf("%s focused: mode %q, want focus", c.id, NVDAMode(b))
		}
		nvda, _, results := browseStep(t, b, press("Escape"))
		if c.toPage {
			page += "," + c.id
			if NVDAMode(b) != action.NVDAModeFocus || len(nvda) != 0 || len(results) != 0 || escapes() != page[1:] {
				t.Errorf("Escape on %s: mode %q, NVDA %q, results %q, page got Escape on %q", c.id, NVDAMode(b), nvda, results, escapes())
			}
			browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
			continue
		}
		if NVDAMode(b) != action.NVDAModeBrowse || !reflect.DeepEqual(nvda, []string{"(sound: browse mode)"}) || len(results) != c.results || escapes() != page[1:] {
			t.Errorf("Escape on %s: mode %q, NVDA %q, results %q, page got Escape on %q", c.id, NVDAMode(b), nvda, results, escapes())
		}
	}
	if v, _ := b.active.Evaluate(`() => document.getElementById('file').getAttribute('aria-expanded')`); v != "false" {
		t.Errorf("the menu's Escape handler didn't run: aria-expanded %v", v)
	}
}

// NVDA's browse mode cursor scrolls the page to where it lands on every
// collapsed caret move but a focus move (_set_selection: the object at the
// caret's start, scrollIntoView, IA2 scrollTo(IA2_SCROLL_TYPE_ANYWHERE)):
// moving by line or with quick navigation to a section below the fold
// brings it into view, so its IntersectionObserver fills a live region,
// heard, or loads an item, then in the buffer. Extending the selection
// doesn't scroll. VoiceOver hears nothing.
func TestE2EBrowseCursorScrollsIntoView(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, `<!doctype html><title>Feed</title>
<h1>Top</h1>
<div style="height:3000px"></div>
<h2 id="far">Far</h2>
<div id="live" aria-live="polite"></div>
<div style="height:3000px"></div>
<h2 id="feedhead">Feed</h2>
<ul id="feed"><li>Item 1</li></ul>
<div style="height:3000px"></div>
<script>
const once = (el, fn) => new IntersectionObserver((entries, obs) => {
  if (!entries.some((e) => e.isIntersecting)) return;
  obs.disconnect();
  fn();
}).observe(el);
once(document.getElementById('far'), () => { document.getElementById('live').textContent = 'Loaded more.'; });
once(document.getElementById('feed'), () => {
  const li = document.createElement('li');
  li.textContent = 'Item 2';
  document.getElementById('feed').append(li);
});
</script>`), "/")
	scrollY := func() float64 {
		t.Helper()
		v, err := b.active.Evaluate(`() => window.scrollY`)
		if err != nil {
			t.Fatal(err)
		}
		f, _ := v.(float64)
		if i, ok := v.(int); ok {
			f = float64(i)
		}
		return f
	}
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	if nvda, _, _ := browseStep(t, b, press("Control+Home")); !reflect.DeepEqual(nvda, []string{"heading", "level 1", "Top"}) {
		t.Fatalf("Control+Home: NVDA %q", nvda)
	}
	// A selection: the caret (its end) goes below the fold, the page stays.
	if nvda, _, _ := browseStep(t, b, press("Shift+ArrowDown")); len(nvda) == 0 || !strings.Contains(strings.Join(nvda, " "), "selected") {
		t.Errorf("Shift+ArrowDown: NVDA %q, want the selection", nvda)
	}
	if y := scrollY(); y != 0 {
		t.Errorf("scrollY %v after Shift+ArrowDown, want 0: a selection doesn't scroll", y)
	}
	if v, _ := b.active.Evaluate(`() => document.getElementById('live').textContent`); v != "" {
		t.Errorf("live region %q after Shift+ArrowDown, want it empty", v)
	}
	browseStep(t, b, press("Control+Home"))
	if y := scrollY(); y != 0 {
		t.Fatalf("scrollY %v at the top, want 0", y)
	}
	// By line: the heading below the fold comes into view, and its
	// observer's live region is heard.
	nvda, vo, _ := browseStep(t, b, press("ArrowDown"))
	if !reflect.DeepEqual(nvda, []string{"heading", "level 2", "Far"}) && !reflect.DeepEqual(nvda, []string{"heading", "level 2", "Far", "Loaded more."}) || len(vo) != 0 && !reflect.DeepEqual(vo, []string{"Loaded more."}) {
		t.Errorf("ArrowDown: NVDA %q, VoiceOver %q, want the heading", nvda, vo)
	}
	if y := scrollY(); y <= 0 {
		t.Errorf("scrollY %v after ArrowDown onto the heading, want it scrolled into view", y)
	}
	if v, _ := b.active.Evaluate(`() => document.activeElement === document.body`); v != true {
		t.Errorf("focus moved off the body: the scroll must not focus")
	}
	heard := nvda
	for i := 0; i < 20 && !slices.Contains(heard, "Loaded more."); i++ {
		more, _, _ := browseStep(t, b)
		heard = append(heard, more...)
	}
	if !slices.Contains(heard, "Loaded more.") {
		t.Errorf("after ArrowDown: NVDA %q, want the live region its observer filled", heard)
	}
	if nvda, _, _ := browseStep(t, b, press("ArrowDown")); !reflect.DeepEqual(nvda, []string{"Loaded more."}) {
		t.Errorf("ArrowDown after the heading: NVDA %q, want the live region's text in the buffer", nvda)
	}
	// Quick navigation: H to the list's heading below the fold, which
	// loads another item.
	before := scrollY()
	if nvda, _, _ := browseStep(t, b, press("h")); !reflect.DeepEqual(nvda, []string{"Feed", "heading", "level 2"}) {
		t.Errorf("H: NVDA %q, want the heading", nvda)
	}
	if y := scrollY(); y <= before {
		t.Errorf("scrollY %v after H, want it past %v: the heading scrolled into view", y, before)
	}
	browseStep(t, b, press("ArrowDown")) // Item 1
	if nvda, _, _ := browseStep(t, b, press("ArrowDown")); !reflect.DeepEqual(nvda, []string{"bullet", "Item 2"}) {
		t.Errorf("ArrowDown to the loaded item: NVDA %q, want it in the buffer", nvda)
	}
}

// The page removing the list item under NVDA's browse mode cursor leaves
// the cursor in the list, at the end of the item before (NVDA's
// replaceSubtrees keeps it in the deepest of its old fields still there):
// NVDA+ArrowUp reads that item, and ArrowDown leaves the list. A banner
// above removed with the item doesn't send the cursor to whatever took its
// old line number. VoiceOver hears nothing of it.
func TestE2EBrowseCursorContentRemoved(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, `<!doctype html><title>Cart</title>
<p id="banner">We use cookies</p>
<ul><li>Apples</li><li id="pears">Pears</li><li id="plums">Plums</li></ul>
<p>After</p>`), "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	type step struct {
		key  string
		want []string
	}
	steps := func(what string, cs []step) {
		t.Helper()
		for _, c := range cs {
			nvda, vo, _ := browseStep(t, b, press(c.key))
			if !reflect.DeepEqual(nvda, c.want) || len(vo) != 0 {
				t.Errorf("%s, %s: NVDA %q (VoiceOver %q), want NVDA %q", what, c.key, nvda, vo, c.want)
			}
		}
	}
	steps("arrowing", []step{
		{"Control+Home", []string{"We use cookies"}},
		{"ArrowDown", []string{"list", "with 3 items", "bullet", "Apples"}},
		{"ArrowDown", []string{"bullet", "Pears"}},
		{"ArrowDown", []string{"bullet", "Plums"}},
	})
	do(t, b, js(`document.getElementById('plums').remove()`))
	time.Sleep(200 * time.Millisecond)
	TakeAnnouncements(b)
	steps("the last item removed", []step{
		{"NVDA+ArrowUp", []string{"bullet", "Pears"}},
		{"ArrowDown", []string{"out of list", "After"}},
		{"ArrowUp", []string{"list", "with 2 items", "bullet", "Pears"}},
	})
	// The banner and the item under the cursor go together: the old line
	// number (2) would be "After".
	do(t, b, js(`document.getElementById('banner').remove(); document.getElementById('pears').remove()`))
	time.Sleep(200 * time.Millisecond)
	TakeAnnouncements(b)
	steps("the banner and the item removed", []step{
		{"NVDA+ArrowUp", []string{"bullet", "Apples"}},
		{"ArrowDown", []string{"out of list", "After"}},
	})
}

// Enter and Space on text right in <body> or <html> (whose object is the
// document root) do nothing, as in NVDA: no pass-through, no click, and no
// crash (focusedOf has no element there). A caret move over such text with
// autoPassThroughOnCaretMove on stays in browse mode, the body focusable
// or not.
func TestE2EBrowseBodyText(t *testing.T) {
	e2e(t)
	for _, body := range []string{`<body>`, `<body tabindex="0">`} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html")
			fmt.Fprint(w, `<!doctype html><title>Body</title>`+body+`
<p>First</p>
Body text
<p>Last</p>
<script>
document.documentElement.appendChild(document.createTextNode('Root text'));
window.clicks = 0;
document.addEventListener('click', () => window.clicks++, true);
</script>`)
		}))
		t.Cleanup(srv.Close)
		b := openAnnouncing(t, srv, "/")
		browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
		for _, c := range []struct{ move, line, key string }{
			{"ArrowDown", "Body text", "Enter"},
			{"ArrowDown", "Last", ""},
			{"ArrowDown", "Root text", "Space"},
		} {
			if nvda, _, _ := browseStep(t, b, press(c.move)); !slices.Contains(nvda, c.line) {
				t.Fatalf("%s %s: NVDA %q, want %q", body, c.move, nvda, c.line)
			}
			if c.key == "" {
				continue
			}
			nvda, _, results := browseStep(t, b, press(c.key))
			if len(results) != 1 || !strings.Contains(results[0], "nothing to activate") {
				t.Errorf("%s %s on %q: result %q, want nothing to activate", body, c.key, c.line, results)
			}
			if mode := NVDAMode(b); mode != action.NVDAModeBrowse || slices.Contains(nvda, "(sound: focus mode)") {
				t.Errorf("%s %s on %q: mode %q, NVDA %q", body, c.key, c.line, mode, nvda)
			}
			if clicks, err := b.active.Evaluate(`window.clicks`); err != nil || clicks != 0 {
				t.Errorf("%s %s on %q: %v clicks (%v), want none", body, c.key, c.line, clicks, err)
			}
		}

		set := preset.NVDADefaults()
		set.AutoPassThroughOnCaretMove = true
		SetNVDASettings(b, &set)
		browseStep(t, b, press("Control+Home"))
		for _, line := range []string{"Body text", "Last", "Root text"} {
			nvda, _, _ := browseStep(t, b, press("ArrowDown"))
			if !slices.Contains(nvda, line) || NVDAMode(b) != action.NVDAModeBrowse {
				t.Errorf("%s ArrowDown with auto pass-through onto %q: mode %q, NVDA %q", body, line, NVDAMode(b), nvda)
			}
		}
	}
}

// NVDA's words are ICU's (UAX #29, spaces kept with the word before):
// punctuation is a word of its own, and a word of one character is spelled.
// Control+ArrowRight, the review cursor's Numpad6 and Shift+Control+ArrowRight
// stop at the same places.
func TestE2EBrowseWordSegmentation(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, `<!doctype html><title>Words</title><p>Hello, world.</p><p>e-mail</p>`), "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	steps := []struct {
		key  string
		want []string
	}{
		{"Control+Home", []string{"Hello, world."}},
		{"Control+ArrowRight", []string{"comma"}},
		{"Control+ArrowRight", []string{"world"}},
		{"Control+ArrowRight", []string{"dot"}}, // symbols.dic's "." at level some, spelled
		{"Control+ArrowRight", []string{"e"}},
		{"Control+ArrowRight", []string{"dash"}},
		{"Control+ArrowRight", []string{"mail"}},
		{"Control+ArrowLeft", []string{"dash"}},
		{"Control+ArrowLeft", []string{"e"}},
		{"Control+ArrowLeft", []string{"dot"}},
		{"Control+Home", []string{"Hello, world."}},
		{"Numpad5", []string{"Hello"}},
		{"Numpad6", []string{"comma"}},
		{"Numpad6", []string{"world"}},
		{"Numpad6", []string{"dot"}},
		{"Numpad6", []string{"e"}},
		{"Numpad6", []string{"dash"}},
		{"Numpad4", []string{"e"}},
	}
	for _, c := range steps {
		if nvda, _, _ := browseStep(t, b, press(c.key)); !reflect.DeepEqual(nvda, c.want) {
			t.Errorf("%s: NVDA %q, want %q", c.key, nvda, c.want)
		}
	}
	browseStep(t, b, press("Control+Home"))
	for _, want := range []string{"Hello selected", ", selected", "world selected", "dot selected", "e selected", "dash selected"} {
		if nvda, _, _ := browseStep(t, b, press("Shift+Control+ArrowRight")); !reflect.DeepEqual(nvda, []string{want}) {
			t.Errorf("Shift+Control+ArrowRight: NVDA %q, want %q", nvda, want)
		}
	}

	// ICU's dictionaries: Thai and Chinese by dictionary word, not by
	// character. The Document Navigation panel saved with the Word
	// Segmentation Standard Chinese loads cppjieba, whose words Chinese
	// then takes for every line: "中国人" is "中国", "人", and a space is a
	// word of its own.
	b = openAnnouncing(t, pageServer(t, `<!doctype html><meta charset="utf-8"><title>Words</title><p>สวัสดีครับ คุณ</p><p>我们是中国人</p><p>Hello, world.</p>`), "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	run := func(label string, steps []struct {
		key  string
		want []string
	}) {
		t.Helper()
		for _, c := range steps {
			if nvda, _, _ := browseStep(t, b, press(c.key)); !reflect.DeepEqual(nvda, c.want) {
				t.Errorf("%s, %s: NVDA %q, want %q", label, c.key, nvda, c.want)
			}
		}
	}
	run("ICU", []struct {
		key  string
		want []string
	}{
		{"Control+Home", []string{"สวัสดีครับ คุณ"}},
		{"Control+ArrowRight", []string{"ครับ"}},
		{"Control+ArrowRight", []string{"คุณ"}},
		{"Control+ArrowRight", []string{"我们"}},
		{"Control+ArrowRight", []string{"是"}},
		{"Control+ArrowRight", []string{"中国人"}},
		{"Control+ArrowLeft", []string{"是"}},
		{"Numpad5", []string{"是"}},
		{"Numpad6", []string{"中国人"}},
		{"Numpad4", []string{"是"}},
	})
	browseStep(t, b, press("NVDA+Control+D"), press("Shift+Tab"), press("ArrowDown"), press("Tab"))
	if nvda, _, _ := browseStep(t, b, press("Tab")); !reflect.DeepEqual(nvda, []string{"Word Segmentation Standard:", "combo box", "Default (Automatic)", "collapsed", "Alt plus W"}) {
		t.Errorf("Tab to Word Segmentation Standard: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("ArrowDown"), press("ArrowDown")); !reflect.DeepEqual(nvda, []string{"Automatic", "Chinese"}) {
		t.Errorf("Word Segmentation Standard: NVDA %q", nvda)
	}
	browseStep(t, b, press("Enter"))
	run("Chinese", []struct {
		key  string
		want []string
	}{
		{"Control+Home", []string{"สวัสดีครับ คุณ"}},
		{"ArrowDown", []string{"我们是中国人"}},
		{"Control+ArrowRight", []string{"是"}},
		{"Control+ArrowRight", []string{"中国"}},
		{"Control+ArrowRight", []string{"人"}},
		{"Control+ArrowRight", []string{"Hello"}},
		{"Control+ArrowRight", []string{"comma"}},
		{"Control+ArrowRight", []string{"space"}},
		{"Control+ArrowRight", []string{"world"}},
	})
}

// An unnamed <form> is a container to NVDA in Chrome: Chromium gives every
// kForm node the xml-roles "form" (ax_platform_node_win.cc's IA2Role
// comment), which gecko_ia2 keeps as its landmark attribute though its role
// is IA2_ROLE_SECTION. By line it says "section" and "out of section", D
// stops on it, and the Elements List's Landmarks has it as "form"; with
// reportLandmarks off it is layout, D still finding it (quick navigation
// doesn't depend on the setting).
func TestE2EBrowseUnnamedForm(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<p>Top</p><form><label>Email <input></label></form><p>End</p>'`))
	TakeAnnouncements(b)
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	run := func(label string, steps []struct {
		key  string
		want []string
	}) {
		t.Helper()
		for _, c := range steps {
			if nvda, vo, _ := browseStep(t, b, press(c.key)); !reflect.DeepEqual(nvda, c.want) || len(vo) != 0 {
				t.Errorf("%s, %s: NVDA %q (VoiceOver %q), want %q", label, c.key, nvda, vo, c.want)
			}
		}
	}
	type step = struct {
		key  string
		want []string
	}
	run("defaults", []step{
		{"Control+Home", []string{"Top"}},
		{"ArrowDown", []string{"section", "Email", "edit"}},
		{"ArrowDown", []string{"out of section", "End"}},
		{"Control+Home", []string{"Top"}},
		{"d", []string{"section", "Email", "Email", "edit"}},
		{"NVDA+F7", []string{"Elements List", "dialog", "tree view"}},
		{"Alt+d", []string{"Type:", "grouping", "Landmarks", "radio button", "checked", "Alt plus D", "5 of 5"}},
		{"Tab", []string{"tree view", "level 1", "form", "1 of 1"}},
	})
	browseStep(t, b, press("Escape"))
	s := preset.NVDADefaults()
	s.ReportLandmarks = false
	SetNVDASettings(b, &s)
	run("landmarks off", []step{
		{"Control+Home", []string{"Top"}},
		{"ArrowDown", []string{"Email", "edit"}},
		{"ArrowDown", []string{"End"}},
		{"Control+Home", []string{"Top"}},
		{"d", []string{"Email", "Email", "edit"}},
	})
}

// <, and , treat an unnamed form as a container (getEnclosingContainerRange
// takes any field with a landmark attribute), with ReportLandmarks on or off.
func TestE2EBrowseUnnamedFormContainerKeys(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<p>Top</p><form><label>Email <input></label><p>Mid</p></form><p>End</p>'`))
	TakeAnnouncements(b)
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	type step = struct {
		key  string
		want []string
	}
	run := func(label string, steps []step) {
		t.Helper()
		for _, c := range steps {
			if nvda, vo, _ := browseStep(t, b, press(c.key)); !reflect.DeepEqual(nvda, c.want) || len(vo) != 0 {
				t.Errorf("%s, %s: NVDA %q (VoiceOver %q), want %q", label, c.key, nvda, vo, c.want)
			}
		}
	}
	run("defaults", []step{
		{"Control+Home", []string{"Top"}},
		{"ArrowDown", []string{"section", "Email", "edit"}},
		{"ArrowDown", []string{"Mid"}},
		{"<", []string{"Email", "Email", "edit"}},
		{"ArrowDown", []string{"Mid"}},
		{",", []string{"End"}},
	})
	s := preset.NVDADefaults()
	s.ReportLandmarks = false
	SetNVDASettings(b, &s)
	run("landmarks off", []step{
		{"Control+Home", []string{"Top"}},
		{"ArrowDown", []string{"Email", "edit"}},
		{"ArrowDown", []string{"Mid"}},
		{"<", []string{"Email", "Email", "edit"}},
		{"ArrowDown", []string{"Mid"}},
		{",", []string{"End"}},
	})
}

// A button with aria-haspopup="dialog" is a "button" (Chromium's kButton:
// ButtonRoleType leaves a dialog popup out of kPopUpButton), still "opens
// dialog"; one with a menu popup a "menu button". On Tab, by line and by
// quick navigation.
func TestE2EDialogPopupButtonNVDA(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, `<!doctype html><title>Popups</title>
<p>Top</p>
<p><button aria-haspopup="dialog" aria-expanded="false">More actions</button></p>
<p><button aria-haspopup="menu" aria-expanded="false">File</button></p>`), "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"Control+Home", []string{"Top"}},
		{"ArrowDown", []string{"button", "collapsed", "opens dialog", "More actions"}},
		{"ArrowDown", []string{"menu button", "collapsed", "sub Menu", "File"}},
		{"Control+Home", []string{"Top"}},
		{"b", []string{"More actions", "button", "collapsed", "opens dialog"}},
		{"b", []string{"File", "menu button", "collapsed", "sub Menu"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(c.key)); !reflect.DeepEqual(nvda, c.want) {
			t.Errorf("%s: NVDA %q, want %q", c.key, nvda, c.want)
		}
	}
	browseStep(t, b, nvdaMode(action.NVDAModeFocus), press("Control+Home"))
	browseStep(t, b, js(`document.activeElement.blur()`))
	if nvda, _, _ := browseStep(t, b, press("Tab")); !reflect.DeepEqual(nvda, []string{"More actions", "button", "collapsed", "opens dialog"}) {
		t.Errorf("Tab: NVDA %q, want More actions · button · collapsed · opens dialog", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("Tab")); !reflect.DeepEqual(nvda, []string{"File", "menu button", "collapsed", "sub Menu"}) {
		t.Errorf("Tab: NVDA %q, want File · menu button · collapsed · sub Menu", nvda)
	}
}

// nonHTMLButtonsPage has a chart's data point, an SVG <path role="button">
// whose click opens a menu and focuses its first item; a MathML
// <math role="button">, which Chromium only focuses; and an HTML <button>.
// Each records the pointer and mouse events it gets in window.events (the
// SVG one its click's constructor and detail too).
const nonHTMLButtonsPage = `<!doctype html><title>Chart</title>
<p>Top</p>
<svg width="100" height="40"><path id="pt" role="button" aria-haspopup="menu" aria-expanded="false" tabindex="0" aria-label="Date - Year: 2021, Total Sales: $642." d="M10 10 h20 v20 h-20 z"/></svg>
<p><math id="mi" role="button" tabindex="-1" aria-label="Formula"><mi>x</mi></math></p>
<p><button id="btn">Plain</button></p>
<div role="menu" id="menu" aria-label="Drill" hidden><div role="menuitem" tabindex="-1">Drill down</div><div role="menuitem" tabindex="-1">Explain</div></div>
<script>
window.events = [];
for (const id of ['pt', 'mi', 'btn']) {
  for (const type of ['pointerdown', 'mousedown', 'pointerup', 'mouseup', 'click']) {
    document.getElementById(id).addEventListener(type, e => events.push(id + ':' + type + (e.bubbles && e.composed ? '' : ':flat') + (id == 'pt' && type == 'click' ? ':' + e.constructor.name + e.detail : '')));
  }
}
document.getElementById('pt').addEventListener('click', () => {
  const menu = document.getElementById('menu');
  menu.hidden = false;
  document.getElementById('pt').setAttribute('aria-expanded', 'true');
  menu.firstElementChild.focus();
});
</script>`

// takeEvents returns and clears the mouse events nonHTMLButtonsPage's
// elements got.
func takeEvents(t *testing.T, b *Browser) string {
	t.Helper()
	v, err := b.active.Evaluate(`() => { const e = events.join(' '); events = []; return e; }`)
	if err != nil {
		t.Fatal(err)
	}
	s, _ := v.(string)
	return s
}

// Enter in browse mode on an SVG element with a role clicks it as NVDA's
// doAction does (Chromium's OnNativeClickAction: AccessKeyAction, a
// simulated pointerdown, mousedown, pointerup, mouseup and click on an SVG
// element, which has no
// click()): the page's click handler runs, opening the menu and focusing
// its first item, which NVDA speaks. The review cursor's activate
// (NVDA+NumpadEnter) likewise; a MathML element, with Space, is only focused
// (its AccessKeyAction does nothing), getting no event; an HTML
// button still gets its one click().
func TestE2EActivateSVGButtonNVDA(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, nonHTMLButtonsPage), "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	if nvda, _, _ := browseStep(t, b, press("Tab")); len(nvda) < 2 || !reflect.DeepEqual(nvda[:2], []string{"Date - Year: 2021, Total Sales: $642.", "menu button"}) {
		t.Errorf("Tab: NVDA %q, want the data point, a menu button", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("Enter")); !reflect.DeepEqual(nvda, []string{"Drill down", "1 of 2", "(sound: focus mode)"}) {
		t.Errorf("Enter on the SVG button: NVDA %q, want the menu's first item", nvda)
	}
	if got := takeEvents(t, b); got != "pt:pointerdown pt:mousedown pt:pointerup pt:mouseup pt:click:PointerEvent1" {
		t.Errorf("Enter on the SVG button: events %q, want its pointer and mouse events and click", got)
	}
	if got := activeText(t, b); got != "Drill down" {
		t.Errorf("Enter on the SVG button: focus on %q, want the menu's first item", got)
	}
	if hidden, err := b.active.Evaluate(`() => document.getElementById('menu').hidden`); err != nil || hidden != false {
		t.Errorf("Enter on the SVG button: menu hidden %v (%v), want shown", hidden, err)
	}
	closeMenu := js(`document.getElementById('menu').hidden = true; document.getElementById('pt').setAttribute('aria-expanded', 'false'); document.activeElement.blur()`)
	browseStep(t, b, closeMenu, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	if nvda, _, _ := browseStep(t, b, press("ArrowDown")); len(nvda) < 2 || !reflect.DeepEqual(nvda[:2], []string{"menu button", "collapsed"}) {
		t.Errorf("ArrowDown onto the SVG button: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+NumpadEnter")); len(nvda) == 0 || nvda[0] != "Activate" {
		t.Errorf("NVDA+NumpadEnter on the SVG button: NVDA %q, want Activate first", nvda)
	}
	if got := takeEvents(t, b); got != "pt:pointerdown pt:mousedown pt:pointerup pt:mouseup pt:click:PointerEvent1" {
		t.Errorf("NVDA+NumpadEnter on the SVG button: events %q, want its pointer and mouse events and click", got)
	}
	browseStep(t, b, closeMenu, nvdaMode(action.NVDAModeBrowse), press("Control+Home"), press("ArrowDown"))
	if nvda, _, _ := browseStep(t, b, press("ArrowDown")); !reflect.DeepEqual(nvda, []string{"button", "Formula"}) {
		t.Errorf("ArrowDown onto the MathML button: NVDA %q", nvda)
	}
	browseStep(t, b, press("Space"))
	if got := takeEvents(t, b); got != "" {
		t.Errorf("Space on the MathML button: events %q, want none", got)
	}
	if got := activeText(t, b); got != "x" {
		t.Errorf("Space on the MathML button: focus on %q, want the button", got)
	}
	if nvda, _, _ := browseStep(t, b, press("ArrowDown")); !reflect.DeepEqual(nvda, []string{"button", "Plain"}) {
		t.Errorf("ArrowDown onto the HTML button: NVDA %q", nvda)
	}
	browseStep(t, b, press("Enter"))
	if got := takeEvents(t, b); got != "btn:click" {
		t.Errorf("Enter on the HTML button: events %q, want its one click", got)
	}
}

// popupServer serves /opener, a page that opens tabs (a target=_blank link,
// window.open from a button, a target=_blank form), and the pages it opens.
func popupServer(t *testing.T) *httptest.Server {
	t.Helper()
	pages := map[string]string{
		"/opener": `<!doctype html><title>Opener</title><p>Top</p><p><a href="/new" target="_blank">New page</a></p>
<p><button id="w" onclick="window.open('/field')">Open window</button></p>
<form action="/new" target="_blank"><button id="f">Send</button></form>`,
		"/new":   `<!doctype html><title>New</title><h1>Fresh</h1><p>Body text</p><button id="c" onclick="window.close()">Close</button>`,
		"/field": `<!doctype html><title>Field</title><p>Intro</p><input aria-label="Name" autofocus>`,
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, ok := pages[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// activeTab is the number of b's active tab, and how many there are.
func activeTab(t *testing.T, b *Browser) (int, int) {
	t.Helper()
	tabs, err := Tabs(b)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for i, tab := range tabs {
		if tab.Active {
			n = i + 1
		}
	}
	return n, len(tabs)
}

// A tab the page opens comes to the front, as Chrome brings it
// (NavigationPolicyForCreateWindow): a target=_blank link pressed with Enter
// in browse mode and in focus mode, window.open from a button, a
// target=_blank form. NVDA hears its page load as after tabSwitch (the
// title and say all; a focused field in focus mode), and Tabs flags it
// active. Control+Enter, a passThrough key, leaves it in the background;
// window.close() goes back to the opener, its focus spoken as after
// tabClose. VoiceOver hears the opener's speech for the action, then enters
// the new tab as on tabSwitch (its title and "web content", or its focused
// field).
func TestE2EPageOpensTabNVDA(t *testing.T) {
	e2e(t)
	srv := popupServer(t)
	b := openAnnouncing(t, srv, "/opener")
	newSayAll := []string{"New", "heading", "level 1", "Fresh", "Body text", "button", "Close"}
	linkVO := []string{"link", "New page", "New", "web content"}
	check := func(name string, nvda, vo, res []string, wantNVDA, wantVO []string, wantTab, wantTabs int, wantRes string) {
		t.Helper()
		if !slices.Equal(nvda, wantNVDA) {
			t.Errorf("%s: NVDA %q, want %q", name, nvda, wantNVDA)
		}
		if !slices.Equal(vo, wantVO) {
			t.Errorf("%s: VoiceOver %q, want %q", name, vo, wantVO)
		}
		if n, m := activeTab(t, b); n != wantTab || m != wantTabs {
			t.Errorf("%s: active tab %d of %d, want %d of %d", name, n, m, wantTab, wantTabs)
		}
		if !strings.Contains(strings.Join(res, " "), wantRes) {
			t.Errorf("%s: results %q, want %q in them", name, res, wantRes)
		}
	}

	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"), press("k"))
	nvda, vo, res := browseStep(t, b, press("Enter"))
	check("Enter on the link in browse mode", nvda, vo, res, newSayAll, linkVO, 2, 2, "in a new tab, tab 2 of 2, which Chrome brought to the front: it is now the active tab")
	if got := NVDAMode(b); got != action.NVDAModeBrowse {
		t.Errorf("mode in the new tab = %q, want browse", got)
	}

	// The new page closes itself: back in the opener, as after tabClose.
	nvda, vo, res = browseStep(t, b, click("#c"))
	check("window.close()", nvda, vo, res, []string{"Opener", "document", "link", "New page"}, nil, 1, 1, "The page closed its tab (window.close()); tab 1 of 1")

	// Control+Enter: a background tab, the opener keeping the front.
	browseStep(t, b, press("Control+Home"), press("k"))
	nvda, vo, res = browseStep(t, b, press("Control+Enter"))
	check("Control+Enter on the link", nvda, vo, res, nil, nil, 1, 2, "in a new background tab, tab 2 of 2; the active tab stays the one it was")

	// Enter in focus mode: the new document's browse mode, with its sound.
	browseStep(t, b, nvdaMode(action.NVDAModeFocus), js(`document.querySelector('a').focus()`))
	nvda, vo, res = browseStep(t, b, press("Enter"))
	check("Enter on the link in focus mode", nvda, vo, res, append([]string{"(sound: browse mode)"}, newSayAll...), []string{"New", "web content"}, 3, 3, "tab 3 of 3, which Chrome brought to the front")

	// Each tab keeps its own document: the opener's focus mode comes back.
	nvda, _, _ = browseStep(t, b, action.Action{Type: action.TypeTabSwitch, Data: action.TabSwitch{Index: 1}})
	if want := []string{"(sound: focus mode)", "New page", "link"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("back in the opener: NVDA %q, want %q", nvda, want)
	}

	// window.open from a button: its autofocused field, in focus mode.
	nvda, vo, res = browseStep(t, b, click("#w"))
	check("window.open from a button", nvda, vo, res, []string{"Open window", "button", "Name", "edit", "blank"},
		[]string{"Open window", "button", "Name", "edit text", "You are currently on an edit text.", "To enter text in this field, type."}, 4, 4, "opened \"Field\"")
	if got := NVDAMode(b); got != action.NVDAModeFocus {
		t.Errorf("mode in the window.open tab = %q, want focus", got)
	}
}

// nvdaChromeDoc is the page NVDA's system tests wrap a chromeTests.py
// sample in (ChromeLib._writeTestFile): a marker paragraph and the load
// status before it, one after it, and no doctype.
func nvdaChromeDoc(sample string) string {
	return `<head><title>NVDA Browser Test Case</title></head>
<body lang="en">
<p>Before Test Case Marker</p>
<p id="loadStatus">Test page load complete</p>
` + sample + `
<p>After Test Case Marker</p>
</body>`
}

// openNVDAChrome serves sample as NVDA's test page at /, with the extra
// pages (an iframe's source) as they are, and opens it in browse mode with
// the cursor on "Test page load complete", where ChromeLib.prepareChrome
// leaves it.
func openNVDAChrome(t *testing.T, sample string, pages map[string]string) *Browser {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if p, ok := pages[r.URL.Path]; ok {
			fmt.Fprint(w, p)
			return
		}
		fmt.Fprint(w, nvdaChromeDoc(sample))
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	setNVDAChromeSettings(b, nil)
	if len(pages) > 0 {
		time.Sleep(500 * time.Millisecond) // the frames' documents
	}
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	if nvda, _, _ := browseStep(t, b, press("ArrowDown")); !reflect.DeepEqual(nvda, []string{"Test page load complete"}) {
		t.Fatalf("to the load status: NVDA %q", nvda)
	}
	return b
}

// setNVDAChromeSettings sets the settings NVDA's system tests run with
// (nvdaSettingsFiles/standard-dontShowWelcomeDialog.ini: no mode sounds,
// no link type, no Unicode normalization, no say all on page load, details
// reported), then change's.
func setNVDAChromeSettings(b *Browser, change func(*preset.NVDASettings)) {
	s := preset.NVDADefaults()
	s.PassThroughAudioIndication = false
	s.ReportLinkType = false
	s.UnicodeNormalization = false
	s.AutoSayAllOnPageLoad = false
	s.ReportDetails = true
	if change != nil {
		change(&s)
	}
	SetNVDASettings(b, &s)
}

// nvdaSpeech splits NVDA's system test speech, its items joined by two
// spaces (SPEECH_SEP) and its utterances by a new line (SPEECH_CALL_SEP),
// into the items announced one by one here. A blank item (the space
// between two links, "A    link  B") isn't announced here.
func nvdaSpeech(s string) []string {
	var items []string
	for _, it := range strings.Split(strings.ReplaceAll(s, "\n", "  "), "  ") {
		if it = strings.TrimSpace(it); it != "" {
			items = append(items, it)
		}
	}
	return items
}

// nvdaChromeStep is one getSpeechAfterKey of chromeTests.py: the key and
// the speech NVDA's test expects, as it writes it.
type nvdaChromeStep struct {
	key, want string
}

// runNVDAChrome presses each step's key and compares NVDA's speech with
// the test's, item by item.
func runNVDAChrome(t *testing.T, b *Browser, name string, steps []nvdaChromeStep) {
	t.Helper()
	for _, s := range steps {
		if nvda, _, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, nvdaSpeech(s.want)) {
			t.Errorf("%s, %s: NVDA %q, want %q", name, s.key, nvda, nvdaSpeech(s.want))
		}
	}
}

// NVDA's test_pr11606 (chromeTests.py): at the end of a link ending a list
// item in a contenteditable, the line read is that item's, not the next.
func TestE2ENVDAChrome_pr11606(t *testing.T) {
	e2e(t)
	b := openNVDAChrome(t, `
<div contenteditable="true">
	<ul>
		<li><a href="#">A</a> <a href="#">B</a></li>
		<li>C D</li>
	</ul>
</div>`, nil)
	runNVDAChrome(t, b, "pr11606", []nvdaChromeStep{
		{"NVDA+Space", "Focus mode"},
		{"Tab", "section  multi line  editable  list  bullet  link  A    link  B"},
		{"ArrowRight", "out of link\nspace"},
		{"End", "blank"},
		{"NVDA+ArrowUp", "bullet  link  A    link  B"},
	})
}

// nvdaChromeCheckboxExample is the W3C ARIA Authoring Practices' two state
// check box example (checkbox/examples/checkbox.html), which NVDA's
// test_ariaCheckbox_browseMode loads in a frame from its
// w3c-aria-practices submodule: its main heading, then a group of check
// boxes labelled by the heading before it.
const nvdaChromeCheckboxExample = `<!doctype html><html lang="en"><head><title>Checkbox Example (Two State)</title></head><body>
<main>
<h1>Checkbox Example (Two State)</h1>
<section>
<h2 id="ex_label">Example</h2>
<div id="ex1">
	<h3 id="id-group-label">Sandwich Condiments</h3>
	<div role="group" aria-labelledby="id-group-label">
		<ul class="checkboxes">
			<li><div role="checkbox" aria-checked="false" tabindex="0">Lettuce</div></li>
			<li><div role="checkbox" aria-checked="false" tabindex="0">Tomato</div></li>
			<li><div role="checkbox" aria-checked="false" tabindex="0">Mustard</div></li>
			<li><div role="checkbox" aria-checked="false" tabindex="0">Sprouts</div></li>
		</ul>
	</div>
</div>
</section>
</main>
</body></html>`

// NVDA's test_ariaCheckbox_browseMode (chromeTests.py): X from the
// example's heading to an ARIA check box in a labelled group's list.
func TestE2ENVDAChrome_ariaCheckbox_browseMode(t *testing.T) {
	e2e(t)
	b := openNVDAChrome(t, `<iframe src="/checkbox.html"></iframe>`, map[string]string{"/checkbox.html": nvdaChromeCheckboxExample})
	runNVDAChrome(t, b, "ariaCheckbox", []nvdaChromeStep{
		{"h", "frame  main landmark  Checkbox Example (Two State)  heading  level 1"},
		{"x", "Sandwich Condiments  grouping  list  with 4 items  Lettuce  check box  not checked"},
	})
}

// nvdaChromeSwitchExample is the W3C ARIA Authoring Practices' switch
// example (switch/examples/switch.html), which NVDA's test_ARIASwitchRole
// loads in a frame: a div with role="switch", toggled by click, Space or
// Enter, its on and off texts hidden.
const nvdaChromeSwitchExample = `<!doctype html><html lang="en"><head><title>Switch Example</title></head><body>
<main>
<h1>Switch Example</h1>
<section>
<h2 id="about">About This Example</h2>
<p>This example illustrates implementing the switch pattern with a div element.</p>
</section>
<section>
<h2 id="ex_label">Example</h2>
<div id="ex1">
	<div role="switch" aria-checked="false" tabindex="0">
		<span class="label">Notifications</span>
		<span class="switch"><span></span></span>
		<span class="on" aria-hidden="true">On</span>
		<span class="off" aria-hidden="true">Off</span>
	</div>
</div>
</section>
</main>
<script>
	const sw = document.querySelector('[role="switch"]');
	const toggle = () => sw.setAttribute('aria-checked', sw.getAttribute('aria-checked') === 'true' ? 'false' : 'true');
	sw.addEventListener('click', toggle);
	sw.addEventListener('keydown', e => {
		if (e.key === ' ' || e.key === 'Enter') {
			e.preventDefault();
			toggle();
		}
	});
</script>
</body></html>`

// NVDA's test_ARIASwitchRole (chromeTests.py): an ARIA switch's role and
// state by focus, by line and with NVDA+Tab, toggled on and off.
func TestE2ENVDAChrome_ARIASwitchRole(t *testing.T) {
	e2e(t)
	b := openNVDAChrome(t, `<iframe src="/switch.html"></iframe>`, map[string]string{"/switch.html": nvdaChromeSwitchExample})
	browseStep(t, b, press("2"))
	runNVDAChrome(t, b, "ARIASwitchRole", []nvdaChromeStep{
		{"2", "Example  heading  level 2"},
		{"Tab", "Notifications  switch  off"},
		{"Numpad8", "switch  off  Notifications"},
		{"NVDA+Tab", "Notifications  switch  focused  off"},
		{"Space", "on"},
		{"Numpad8", "switch  on  Notifications"},
		{"NVDA+Tab", "Notifications  switch  focused  on"},
		{"Space", "off"},
		{"Numpad8", "switch  off  Notifications"},
		{"NVDA+Tab", "Notifications  switch  focused  off"},
	})
}

// NVDA's test_nativeSelectionMode_focusModeCaretMovement (chromeTests.py,
// #19075): with native selection mode on, the caret moves in focus mode,
// each line read with its fields.
func TestE2ENVDAChrome_nativeSelectionMode_focusModeCaretMovement(t *testing.T) {
	e2e(t)
	b := openNVDAChrome(t, `
<div contenteditable="true">
	<p>before</p>
	<ul>
		<li>frogs</li>
		<li>birds</li>
	</ul>
	<p>after</p>
</div>`, nil)
	runNVDAChrome(t, b, "nativeSelectionMode", []nvdaChromeStep{
		{"NVDA+Shift+F10", "Native app selection mode enabled"},
		{"NVDA+Space", "Focus mode"},
		{"Tab", "section  multi line  editable  before"},
		{"ArrowDown", "list  bullet  frogs"},
		{"ArrowDown", "bullet  birds"},
		{"ArrowDown", "out of list  after"},
	})
}
