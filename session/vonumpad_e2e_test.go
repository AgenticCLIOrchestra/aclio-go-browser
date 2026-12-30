package session

import (
	"fmt"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// VoiceOver's NumPad Commander: VO-Clear turns it on, and the keypad's keys
// then run VoiceOver's commands, said as the VO key of each says it. The
// keypad keys are pressed on one page and the VO keys on the same page in
// another browser, step by step, and VoiceOver and NVDA must hear the same
// for both: NVDA hears no keypad key (in browse or focus mode), and the page
// gets none. Off, the default, the keypad's keys are NVDA's as ever.
func TestE2EVoiceOverNumPadCommander(t *testing.T) {
	e2e(t)
	srv := liveServer(t)
	keys := openAnnouncing(t, srv, "/blank")
	pad := openAnnouncing(t, srv, "/blank")
	for _, b := range []*Browser{keys, pad} {
		do(t, b, js(trackpadPage)) // voicePage, Save counting its clicks, the page's keys kept (takePageKeys)
		TakeAnnouncements(b)
	}

	// Off: Numpad8 is NVDA's review key (it reads the review cursor's line),
	// VoiceOver says nothing.
	if nvda, vo, _ := browseStep(t, pad, press("Numpad8")); len(vo) != 0 || len(nvda) == 0 {
		t.Errorf("Numpad8 with NumPad Commander off: VoiceOver %q, NVDA %q; want NVDA's review key", vo, nvda)
	}
	takePageKeys(t, pad)
	if nvda, vo, results := browseStep(t, pad, press("VO+Clear")); !reflect.DeepEqual(vo, []string{"NumPad Commander on"}) || len(nvda) != 0 || len(results) != 1 || !strings.Contains(results[0], "turned NumPad Commander on") {
		t.Errorf("VO+Clear: VoiceOver %q, NVDA %q, results %q", vo, nvda, results)
	}

	// step presses keypad key np and key, and checks both are heard alike;
	// it returns what VoiceOver said.
	step := func(np, key string) []string {
		t.Helper()
		kNVDA, kVO, _ := browseStep(t, keys, press(key))
		pNVDA, pVO, results := browseStep(t, pad, press(np))
		if !sameSpeech(pVO, kVO) || !sameSpeech(pNVDA, kNVDA) {
			t.Errorf("%s: VoiceOver %q, NVDA %q (%q); %s: VoiceOver %q, NVDA %q", np, pVO, pNVDA, results, key, kVO, kNVDA)
		}
		if len(results) == 0 || !strings.HasPrefix(results[len(results)-1], "NumPad Commander, "+np+" (") {
			t.Errorf("%s: results %q, want them to name the key and its command", np, results)
		}
		if ks := takePageKeys(t, pad); len(ks) != 0 {
			t.Errorf("%s: the page got keydowns %v", np, ks)
		}
		return pVO
	}
	if vo := step("Numpad6", "VO+ArrowRight"); !reflect.DeepEqual(vo, []string{"Top", "heading level 1", onPage("heading level 1")}) {
		t.Errorf("Numpad6: VoiceOver %q, want the first heading", vo)
	}
	step("Numpad6", "VO+ArrowRight")
	if vo := step("Numpad4", "VO+ArrowLeft"); !reflect.DeepEqual(vo, []string{"Top", "heading level 1", onPage("heading level 1")}) {
		t.Errorf("Numpad4: VoiceOver %q, want the first heading again", vo)
	}
	// Keypad 0 held finds on the web: the next heading.
	if vo := step("Numpad0+Numpad5", "VO+Command+H"); len(vo) == 0 || vo[0] != "Mid" {
		t.Errorf("Numpad0+Numpad5: VoiceOver %q, want the next heading", vo)
	}
	step("Numpad0+Numpad4", "VO+Command+Shift+H")
	// To the Save button, and press it with Numpad5.
	for range 8 {
		if vo := step("Numpad6", "VO+ArrowRight"); slices.Contains(vo, "Save") {
			break
		}
	}
	step("Numpad5", "VO+Space")
	for _, b := range []*Browser{keys, pad} {
		if v, err := b.active.Evaluate(`() => window.clicks`); err != nil || v != 1 {
			t.Errorf("Save clicked %v times (%v), want once", v, err)
		}
	}
	// NVDA's focus mode doesn't take them either.
	for _, b := range []*Browser{keys, pad} {
		browseStep(t, b, press("NVDA+Space"))
	}
	step("Numpad4", "VO+ArrowLeft")
	for _, b := range []*Browser{keys, pad} {
		browseStep(t, b, press("NVDA+Space"))
	}
	// NumpadSubtract opens the VoiceOver Help menu, NumpadDecimal (Escape)
	// closes it; with nothing open, Escape does nothing.
	if vo := step("NumpadSubtract", "VO+H"); !reflect.DeepEqual(vo, []string{"Help", "Online Help"}) {
		t.Errorf("NumpadSubtract: VoiceOver %q, want the Help menu", vo)
	}
	if !voMenuOpen(pad) {
		t.Error("NumpadSubtract opened no menu")
	}
	if nvda, _, results := browseStep(t, pad, press("NumpadDecimal")); len(nvda) != 0 || voMenuOpen(pad) || len(results) == 0 || !strings.HasPrefix(results[0], "NumPad Commander, NumpadDecimal (Escape): ") {
		t.Errorf("NumpadDecimal in the Help menu: NVDA %q, results %q, menu open %v", nvda, results, voMenuOpen(pad))
	}
	browseStep(t, keys, press("Escape"))
	if ks := takePageKeys(t, pad); len(ks) != 0 {
		t.Errorf("NumpadDecimal in the Help menu: the page got keydowns %v", ks)
	}
	// With nothing open, Escape goes on to the page, VoiceOver and NVDA
	// saying nothing (the page does nothing with it here).
	if nvda, vo, results := browseStep(t, pad, press("NumpadDecimal")); len(nvda) != 0 || len(vo) != 0 || len(results) != 1 || !strings.Contains(results[0], "pressed Escape, which reached the page") {
		t.Errorf("NumpadDecimal with nothing open: VoiceOver %q, NVDA %q, results %q", vo, nvda, results)
	}
	if ks := takePageKeys(t, pad); !reflect.DeepEqual(ks, []string{"Escape"}) {
		t.Errorf("NumpadDecimal with nothing open: the page got keydowns %v, want Escape", ks)
	}
	// Unassigned keys, and a command the session lacks, do nothing and reach
	// no one: no digit is typed.
	for _, k := range []string{"Numpad3", "Numpad0", "NumpadEnter", "Shift+Numpad9", "Option+Numpad7", "Command+Shift+Numpad4"} {
		if nvda, vo, results := browseStep(t, pad, press(k)); len(nvda) != 0 || len(vo) != 0 || len(results) != 1 || !strings.Contains(results[0], "reached neither NVDA nor the page") {
			t.Errorf("%s: VoiceOver %q, NVDA %q, results %q; want nothing done", k, vo, nvda, results)
		}
	}
	if ks := takePageKeys(t, pad); len(ks) != 0 {
		t.Errorf("the page got keydowns %v", ks)
	}
	// The Commands menu runs an assignment as its key does.
	browseStep(t, pad, press("VO+H+H"))
	browseStep(t, pad, press("ArrowRight"))
	browseStep(t, pad, typeKeys("move right"))
	if nvda, vo, results := browseStep(t, pad, press("Enter")); len(nvda) != 0 || len(vo) == 0 || voMenuOpen(pad) || len(results) == 0 || !strings.Contains(results[len(results)-1], "ran Numpad6 (Move right)") {
		t.Errorf("Return on Move right: VoiceOver %q, NVDA %q, results %q", vo, nvda, results)
	}
	// NVDA+ keys stay NVDA's.
	if nvda, vo, _ := browseStep(t, pad, press("NVDA+Numpad5")); len(nvda) == 0 || len(vo) != 0 {
		t.Errorf("NVDA+Numpad5: VoiceOver %q, NVDA %q; want NVDA's object report", vo, nvda)
	}

	// Off again (VO+NumLock, the Clear key's code): the keypad is NVDA's.
	if nvda, vo, _ := browseStep(t, pad, press("VO+NumLock")); !reflect.DeepEqual(vo, []string{"NumPad Commander off"}) || len(nvda) != 0 {
		t.Errorf("VO+NumLock: VoiceOver %q, NVDA %q", vo, nvda)
	}
	if nvda, vo, _ := browseStep(t, pad, press("Numpad8")); len(vo) != 0 || len(nvda) == 0 {
		t.Errorf("Numpad8 with NumPad Commander off again: VoiceOver %q, NVDA %q; want NVDA's review key", vo, nvda)
	}

	// A page's modal dialog closing on Escape closes from keypad `.`.
	voEscapeDialogCase(t, srv, "VO+Clear", "NumpadDecimal", "NumPad Commander, NumpadDecimal (Escape): ")

	// Command+Numpad2 / Command+Numpad1 read the next / previous character
	// of the text field VoiceOver interacts with, as VO+C words it, whatever
	// the rotor is on, the boundary sound past either end. No VO key does
	// this; NVDA hears nothing (the caret doesn't move), nor does the page.
	b := openAnnouncing(t, pageServer(t, votextSelectPage), "/")
	SetVoiceOverTabInteract(b, false)
	browseStep(t, b, press("Tab"))
	if _, err := b.active.Evaluate(`() => document.getElementById('n').setSelectionRange(0, 0)`); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b, press("VO+Clear"))
	browseStep(t, b, press("VO+Shift+ArrowDown"))
	takePageKeys(t, b)
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"Command+Numpad2", []string{"(higher pitch)", "H"}},
		{"Command+Numpad2", []string{"i"}},
		{"Command+Numpad1", []string{"(higher pitch)", "H"}},
		{"Command+Numpad1", []string{voSoundBoundary}},
		{"VO+End", []string{"End"}},
		{"Command+Numpad2", []string{"n"}},
		{"Command+Numpad2", []string{"d"}},
		{"Command+Numpad2", []string{voSoundBoundary}},
		{"Command+Numpad1", []string{"n"}},
		// Not interacting (low confidence): a position of its own in the
		// item's text, from where VO+C reads (the focused field's caret).
		{"VO+Shift+ArrowUp", nil}, // unchecked
		{"Command+Numpad2", []string{"(higher pitch)", "H"}},
		{"Command+Numpad2", []string{"i"}},
		{"Command+Numpad1", []string{"(higher pitch)", "H"}},
	} {
		nvda, vo, results := browseStep(t, b, press(c.key))
		if c.want != nil && (!reflect.DeepEqual(vo, c.want) || len(nvda) != 0) {
			t.Errorf("%s in the text field: VoiceOver %q, NVDA %q, results %q; want VoiceOver %q", c.key, vo, nvda, results, c.want)
		}
		what := map[string]string{"Command+Numpad2": "Read next character", "Command+Numpad1": "Read previous character"}[c.key]
		if what != "" && (len(results) == 0 || !strings.HasPrefix(results[len(results)-1], "NumPad Commander, "+c.key+" ("+what+"): ")) {
			t.Errorf("%s: results %q, want them to name the key and its command", c.key, results)
		}
	}
	if ks := takePageKeys(t, b); len(ks) != 0 {
		t.Errorf("Command+Numpad1 / Command+Numpad2: the page got keydowns %v", ks)
	}
	if v, err := b.active.Evaluate(`() => document.getElementById('n').selectionStart`); err != nil || v != 0 {
		t.Errorf("Command+Numpad1 / Command+Numpad2 moved the caret to %v (%v), want it at 0", v, err)
	}
}

// braillePage is voicePage with a search form at its end, counting the
// field's input events and the form's submits.
const braillePage = voicePage + `
	document.body.insertAdjacentHTML('beforeend', '<form id="g"><label for="q">Search</label><input id="q"></form>');
	window.inputs = 0; window.submits = 0;
	document.getElementById('q').addEventListener('input', () => window.inputs++);
	document.getElementById('g').addEventListener('submit', (e) => { e.preventDefault(); window.submits++; });`

// VoiceOver's Braille Keyboard Input (macOS 26): VO+Y turns it on, and the
// home-row keys are then braille dots. In a text field a chord types a
// character of uncontracted English braille, VoiceOver echoing it, the
// field's input events firing, and a chord with Space runs VoiceOver's
// command, said as the VO key says it (pressed on the same page in another
// browser). NVDA hears none of the chords; browse mode still wins where it
// takes the keys. Off, the default, the keys are NVDA's and the page's.
func TestE2EVoiceOverBrailleKeyboardInput(t *testing.T) {
	e2e(t)
	srv := liveServer(t)
	keys := openAnnouncing(t, srv, "/blank")
	br := openAnnouncing(t, srv, "/blank")
	for _, b := range []*Browser{keys, br} {
		do(t, b, js(braillePage))
		TakeAnnouncements(b)
	}
	eval := func(expr string) any {
		t.Helper()
		v, err := br.active.Evaluate(`() => ` + expr)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}

	// Off (focus mode, nothing focused): f reaches the page, VoiceOver says
	// nothing.
	if _, vo, results := browseStep(t, br, press("f")); len(vo) != 0 || len(results) > 0 && strings.HasPrefix(results[0], "Braille keyboard input") {
		t.Errorf("f with Braille Keyboard Input off: VoiceOver %q, results %q", vo, results)
	}
	if ks := takePageKeys(t, br); !reflect.DeepEqual(ks, []string{"f"}) {
		t.Errorf("f with Braille Keyboard Input off: the page got keydowns %v", ks)
	}
	if nvda, vo, results := browseStep(t, br, press("VO+Y")); !reflect.DeepEqual(vo, []string{"Braille keyboard input on"}) || len(nvda) != 0 || len(results) != 1 || !strings.Contains(results[0], "turned Braille Keyboard Input on") {
		t.Errorf("VO+Y: VoiceOver %q, NVDA %q, results %q", vo, nvda, results)
	}
	// Outside a text field a character chord does nothing.
	if nvda, vo, results := browseStep(t, br, press("f+j")); len(nvda) != 0 || len(vo) != 0 || len(results) != 1 || !strings.Contains(results[0], "focus isn't in a text field") {
		t.Errorf("f+j outside a text field: VoiceOver %q, NVDA %q, results %q", vo, nvda, results)
	}
	if ks := takePageKeys(t, br); len(ks) != 0 {
		t.Errorf("f+j outside a text field: the page got keydowns %v", ks)
	}
	// Browse mode wins: f is still NVDA's (the next form field), as in the
	// other browser.
	for _, b := range []*Browser{keys, br} {
		browseStep(t, b, press("NVDA+Space"))
	}
	kNVDA, kVO, _ := browseStep(t, keys, press("f"))
	if nvda, vo, results := browseStep(t, br, press("f")); !sameSpeech(nvda, kNVDA) || !sameSpeech(vo, kVO) || len(nvda) == 0 || len(results) > 0 && strings.HasPrefix(results[len(results)-1], "Braille keyboard input") {
		t.Errorf("f in browse mode: VoiceOver %q, NVDA %q (%q); want NVDA's as with it off: %q", vo, nvda, results, kNVDA)
	}

	// In the search field (focus mode), chords type uncontracted braille.
	for _, b := range []*Browser{keys, br} {
		do(t, b, js(`document.getElementById('q').focus()`))
		TakeAnnouncements(b)
		if m := NVDAMode(b); m != action.NVDAModeFocus {
			t.Fatalf("NVDA's mode in the field: %v, want focus mode", m)
		}
	}
	takePageKeys(t, br)
	typed := func(act action.Action, wantVO []string, value, result string) {
		t.Helper()
		nvda, vo, results := browseStep(t, br, act)
		if len(nvda) != 0 || !sameSpeech(vo, wantVO) || len(results) == 0 || !strings.Contains(results[len(results)-1], result) {
			t.Errorf("%+v: NVDA %q, VoiceOver %q, results %q; want VoiceOver %q, %q", act.Data, nvda, vo, results, wantVO, result)
		}
		if got := eval(`document.getElementById('q').value`); got != value {
			t.Errorf("%+v: the field has %q, want %q", act.Data, got, value)
		}
	}
	typed(press("f"), []string{"a"}, "a", `typed "a"`)
	typed(press("f+d"), []string{"b"}, "ab", `typed "b"`)
	typed(press("f+j"), []string{"c"}, "abc", `typed "c"`)
	typed(press("Space"), []string{"abc"}, "abc ", `typed " "`)
	if ks := takePageKeys(t, br); len(ks) != 0 {
		t.Errorf("typing braille: the page got keydowns %v", ks)
	}
	// A type action's characters are each a key alone: f is dot 1.
	typed(typeKeys("ff"), []string{"a", "a"}, "abc aa", "took 2 of the typed characters")
	// Dot 7 is Delete and dots 1-4-5 + Space too; dot 8 is Return, dots
	// 1-5 + Space too: the keys reach the page.
	typed(press("a"), []string{"(lower pitch)", "a"}, "abc a", "pressed Backspace")
	typed(press("f+j+k+Space"), []string{"(lower pitch)", "a"}, "abc ", "pressed Backspace")
	if ks := takePageKeys(t, br); !reflect.DeepEqual(ks, []string{"Backspace", "Backspace"}) {
		t.Errorf("Delete: the page got keydowns %v", ks)
	}
	typed(press(";"), nil, "abc ", "pressed Enter")
	typed(press("f+k+Space"), nil, "abc ", "pressed Enter")
	if v := eval(`window.submits`); v != 2 {
		t.Errorf("the form was submitted %v times, want twice", v)
	}
	if v := eval(`window.inputs`); v != 8 {
		t.Errorf("the field had %v input events, want 8", v)
	}
	takePageKeys(t, br)

	// Commands, as the VO keys are heard, from the same empty field.
	// VoiceOver echoes the text the script deleted (voScriptEdit).
	if _, vo, _ := browseStep(t, br, js(`document.getElementById('q').value = ''`)); !reflect.DeepEqual(vo, []string{"(lower pitch)", "abc"}) {
		t.Errorf("the field cleared by script: VoiceOver %q, want the text deleted", vo)
	}
	step := func(chord, key string) []string {
		t.Helper()
		kNVDA, kVO, _ := browseStep(t, keys, press(key))
		bNVDA, bVO, results := browseStep(t, br, press(chord))
		if !sameSpeech(bVO, kVO) || !sameSpeech(bNVDA, kNVDA) {
			t.Errorf("%s: VoiceOver %q, NVDA %q (%q); %s: VoiceOver %q, NVDA %q", chord, bVO, bNVDA, results, key, kVO, kNVDA)
		}
		if len(results) == 0 || !strings.HasPrefix(results[len(results)-1], "Braille keyboard input, "+chord+" (") {
			t.Errorf("%s: results %q, want them to name the keys and their command", chord, results)
		}
		if ks := takePageKeys(t, br); len(ks) != 0 {
			t.Errorf("%s: the page got keydowns %v", chord, ks)
		}
		return bVO
	}
	if vo := step("f+Space", "VO+ArrowLeft"); len(vo) == 0 {
		t.Error("f+Space (Move to previous item) said nothing")
	}
	step("j+Space", "VO+ArrowRight")
	// Open Shortcut Menu, then Escape closes it.
	step("d+k+Space", "VO+Shift+M")
	if !voChromeMenuOpen(br) {
		t.Error("d+k+Space opened no shortcut menu")
	}
	step("f+d+Space", "Escape")
	if voChromeMenuOpen(br) {
		t.Error("f+d+Space left the shortcut menu open")
	}
	// Item Chooser: a character chord filters it as its letter, Escape
	// closes it.
	step("d+j+Space", "VO+I")
	if !voMenuOpen(br) {
		t.Fatal("d+j+Space opened no Item Chooser")
	}
	step("f+d+s", "l")
	step("f+d+Space", "Escape")
	if voMenuOpen(br) {
		t.Error("f+d+Space left the Item Chooser open")
	}
	// The rotor's next setting, and the first item.
	step("k+l+Space", "VO+Command+ArrowRight")
	step("f+d+s+Space", "VO+Home")
	// Out of the form (stop interacting), the first item is the page's.
	step("s+k+l+Space", "VO+Shift+ArrowUp")
	if vo := step("f+d+s+Space", "VO+Home"); len(vo) == 0 || vo[0] != "Top" {
		t.Errorf("f+d+s+Space out of the form: VoiceOver %q, want Top", vo)
	}
	// Find (VO+F): the chords after it type into the Find field, and Return
	// (Dots 1-5 + Space) finds the text.
	if vo := step("f+d+j+Space", "VO+F"); !reflect.DeepEqual(vo, []string{"Find"}) {
		t.Errorf("f+d+j+Space (Find): VoiceOver %q, want the Find field", vo)
	}
	step("d+s+j+k", "t")
	step("d+j+k+l", "w")
	step("f+s+k", "o")
	if vo := step("f+k+Space", "Enter"); !reflect.DeepEqual(vo, []string{"Two"}) {
		t.Errorf("f+k+Space in the Find field: VoiceOver %q, want it to find Two", vo)
	}
	// Read text attributes (VO+T) and the VoiceOver cursor's contents (VO+A).
	if vo := step("d+s+j+k+l+Space", "VO+T"); len(vo) == 0 {
		t.Error("d+s+j+k+l+Space (Read text attributes) said nothing")
	}
	if vo := step("f+d+s+k+Space", "VO+A"); len(vo) == 0 {
		t.Error("f+d+s+k+Space (Read contents of the VoiceOver Cursor) said nothing")
	}
	// The commands with no VO key are Trackpad Commander's gestures, made in
	// the other browser.
	browseStep(t, keys, voGesture(action.VOGestureVORotateClockwise))
	body := func(results []string) string {
		if len(results) == 0 {
			return ""
		}
		_, s, _ := strings.Cut(results[len(results)-1], "): ")
		return s
	}
	gesture := func(chord string, g action.VOGestureName) []string {
		t.Helper()
		kNVDA, kVO, kResults := browseStep(t, keys, voGesture(g))
		bNVDA, bVO, results := browseStep(t, br, press(chord))
		if !sameSpeech(bVO, kVO) || len(bNVDA) != 0 || len(kNVDA) != 0 {
			t.Errorf("%s: VoiceOver %q, NVDA %q (%q); %s: VoiceOver %q, NVDA %q", chord, bVO, bNVDA, results, g, kVO, kNVDA)
		}
		if len(results) != 1 || !strings.HasPrefix(results[0], "Braille keyboard input, "+chord+" (") || strings.Contains(results[0], "isn't simulated") {
			t.Errorf("%s: results %q, want them to name the keys and run the command", chord, results)
		}
		if g != action.VOGestureThreeFingerDoubleTap && body(results) != body(kResults) {
			t.Errorf("%s: %q; %s: %q, want the same", chord, body(results), g, body(kResults))
		}
		if ks := takePageKeys(t, br); len(ks) != 0 {
			t.Errorf("%s: the page got keydowns %v", chord, ks)
		}
		return bVO
	}
	// Toggle speech (Dots 1-3-4 + Space) mutes VoiceOver: the next move is
	// silent; Dots 1-3-4-7 + Space unmutes it.
	if vo := gesture("f+s+j+Space", action.VOGestureThreeFingerDoubleTap); len(vo) != 0 {
		t.Errorf("f+s+j+Space (Toggle speech): VoiceOver %q, want nothing said", vo)
	}
	if vo := step("j+Space", "VO+ArrowRight"); slices.ContainsFunc(vo, func(s string) bool { return !strings.HasPrefix(s, "(sound: ") }) {
		t.Errorf("j+Space muted: VoiceOver %q, want nothing said", vo)
	}
	gesture("f+s+j+a+Space", action.VOGestureThreeFingerDoubleTap)
	if vo := step("j+Space", "VO+ArrowRight"); len(vo) == 0 {
		t.Error("j+Space unmuted said nothing")
	}
	// Scroll down one page (Dots 1-4-5-6 + Space) on a page made tall, then
	// the page number (Dots 3-4 + Space), as the three-finger flick and tap;
	// up past the top, the boundary sound.
	num := func(expr string) int {
		t.Helper()
		switch n := eval(`Math.round(` + expr + `)`).(type) {
		case int:
			return n
		case float64:
			return int(n)
		}
		t.Fatalf("%s: not a number", expr)
		return 0
	}
	for _, b := range []*Browser{keys, br} {
		do(t, b, js(`const tall = document.createElement('div'); tall.style.height = '4000px'; document.body.append(tall); window.scrollTo(0, 0)`))
		TakeAnnouncements(b)
	}
	viewport := num(`document.documentElement.clientHeight`)
	pages := num(`Math.ceil(document.documentElement.scrollHeight / document.documentElement.clientHeight)`)
	if vo := gesture("f+j+k+l+Space", action.VOGestureThreeFingerFlickDown); len(vo) != 0 || num(`scrollY`) != viewport {
		t.Errorf("f+j+k+l+Space (Scroll down one page): VoiceOver %q, scrollY %d; want it scrolled by the viewport (%d)", vo, num(`scrollY`), viewport)
	}
	if vo := gesture("s+j+Space", action.VOGestureThreeFingerTap); !reflect.DeepEqual(vo, []string{fmt.Sprintf("Page 2 of %d", pages)}) {
		t.Errorf("s+j+Space (Speak page number): VoiceOver %q, want Page 2 of %d", vo, pages)
	}
	gesture("s+j+k+l+Space", action.VOGestureThreeFingerFlickUp)
	if vo := gesture("s+j+k+l+Space", action.VOGestureThreeFingerFlickUp); !reflect.DeepEqual(vo, []string{voSoundBoundary}) || num(`scrollY`) != 0 {
		t.Errorf("s+j+k+l+Space at the top: VoiceOver %q, scrollY %d; want the boundary sound", vo, num(`scrollY`))
	}
	// Panning has no display, and a chord Apple's list lacks does nothing.
	for k, want := range map[string]string{"d+Space": "no braille display to pan", "k+Space": "no braille display to pan", "f+d+s+j+k+l+a+Space": "have no command for these keys", "s+j+k+Space": "isn't simulated"} {
		if nvda, vo, results := browseStep(t, br, press(k)); len(nvda) != 0 || len(vo) != 0 || len(results) != 1 || !strings.Contains(results[0], want) {
			t.Errorf("%s: VoiceOver %q, NVDA %q, results %q; want %q", k, vo, nvda, results, want)
		}
	}

	// The announcement history (Dots 1-3-4-5 + Space) has no display to
	// show it on with braille output off. With it on, the live region's
	// updates are reviewed on the display alone, the most recent first: Dot
	// 3 + Space goes to the older one, Down Arrow back; the chord again
	// closes it. Neither reader says anything, and the page gets no key.
	if nvda, vo, results := browseStep(t, br, press("f+s+j+k+Space")); len(nvda) != 0 || len(vo) != 0 || len(results) != 1 || !strings.Contains(results[0], "no braille display to show the announcement history on") {
		t.Errorf("f+s+j+k+Space with braille output off: VoiceOver %q, NVDA %q, results %q", vo, nvda, results)
	}
	for _, b := range []*Browser{keys, br} {
		do(t, b, js(`document.body.insertAdjacentHTML('beforeend', '<div aria-live="polite" id="live"></div>')`))
		TakeAnnouncements(b)
	}
	for _, text := range []string{"First update", "Saved 3 items"} {
		browseStep(t, keys, js(`document.getElementById('live').textContent = '`+text+`'`))
		if _, vo, _ := browseStep(t, br, js(`document.getElementById('live').textContent = '`+text+`'`)); !slices.Contains(vo, text) {
			t.Errorf("the live region's %q: VoiceOver %q", text, vo)
		}
	}
	SetVoiceOverBraille(br, true)
	takePageKeys(t, br)
	history := func(key, shown, result string) {
		t.Helper()
		_, nvda, vo, braille, results := brailleStep(t, br, press(key))
		if len(nvda) != 0 || len(vo) != 0 || len(results) != 1 || !strings.Contains(results[0], result) {
			t.Errorf("%s: VoiceOver %q, NVDA %q, results %q; want %q", key, vo, nvda, results, result)
		}
		if shown != "" && (len(braille) != 1 || preset.VoiceOverBrailleCellsOf(braille[0]) != shown) {
			t.Errorf("%s: braille %q, want %q", key, braille, shown)
		}
		if ks := takePageKeys(t, br); len(ks) != 0 {
			t.Errorf("%s: the page got keydowns %v", key, ks)
		}
	}
	history("f+s+j+k+Space", "Saved 3 items", "announcement history, 1 of 2, the most recent")
	history("s+Space", "First update", "announcement 2 of 2")
	history("s+Space", "", "already shows the oldest announcement")
	history("ArrowDown", "Saved 3 items", "announcement 1 of 2")
	history("f+s+j+k+Space", "", "closed the announcement history")
	SetVoiceOverBraille(br, false)

	// Read page starting at the top (Dots 2-4-5-6 + Space): from the first
	// item to the end, as the two-finger flick up in the other browser.
	if vo := gesture("d+j+k+l+Space", action.VOGestureTwoFingerFlickUp); len(vo) == 0 || vo[0] != "Top" {
		t.Errorf("d+j+k+l+Space (Read page starting at the top): VoiceOver %q, want it to start at Top", vo)
	}

	// Select right (Dots 2-5-6 + Space) in the field: Shift+ArrowRight, as
	// pressed in the other browser, VoiceOver saying the character and
	// "selected"; NVDA hears that key, never the chord.
	for _, b := range []*Browser{keys, br} {
		do(t, b, js(`const q = document.getElementById('q'); q.focus(); q.value = 'abc'; q.setSelectionRange(0, 0)`))
		TakeAnnouncements(b)
	}
	takePageKeys(t, br)
	kNVDA, kVO, _ = browseStep(t, keys, press("Shift+ArrowRight"))
	if nvda, vo, results := browseStep(t, br, press("d+k+l+Space")); !sameSpeech(vo, kVO) || !sameSpeech(nvda, kNVDA) || !slices.Contains(vo, "a") || !slices.ContainsFunc(vo, func(s string) bool { return strings.Contains(s, "selected") }) ||
		len(results) != 1 || !strings.HasPrefix(results[0], "Braille keyboard input, d+k+l+Space (Dots 2-5-6 + Space, Select right): VoiceOver pressed Shift+ArrowRight") {
		t.Errorf("d+k+l+Space (Select right): VoiceOver %q, NVDA %q, results %q; Shift+ArrowRight: VoiceOver %q, NVDA %q", vo, nvda, results, kVO, kNVDA)
	}
	if got := eval(`[document.getElementById('q').selectionStart, document.getElementById('q').selectionEnd].join()`); got != "0,1" {
		t.Errorf("d+k+l+Space: the field's selection is %v, want 0,1", got)
	}
	if ks := takePageKeys(t, br); !reflect.DeepEqual(ks, []string{"Shift", "ArrowRight"}) {
		t.Errorf("d+k+l+Space: the page got keydowns %v, want Shift+ArrowRight's", ks)
	}
	// Map Braille key to Command (Dots 1-7 + Space), then Dot 1: Meta+a
	// reaches the page, as a press of it does.
	if nvda, vo, results := browseStep(t, br, press("f+a+Space")); len(nvda) != 0 || len(vo) != 0 || len(results) != 1 || !strings.Contains(results[0], "mapped Command to the next braille key") {
		t.Errorf("f+a+Space: VoiceOver %q, NVDA %q, results %q", vo, nvda, results)
	}
	kNVDA, _, _ = browseStep(t, keys, press("Meta+a"))
	if nvda, _, results := browseStep(t, br, press("f")); !sameSpeech(nvda, kNVDA) || len(results) != 1 || !strings.Contains(results[0], "VoiceOver pressed Meta+a") {
		t.Errorf("f after f+a+Space: NVDA %q, results %q; Meta+a: NVDA %q", nvda, results, kNVDA)
	}
	if ks := takePageKeys(t, br); !reflect.DeepEqual(ks, []string{"Meta", "a"}) {
		t.Errorf("f after f+a+Space: the page got keydowns %v, want Meta+a's", ks)
	}
	browseStep(t, br, press("ArrowLeft")) // the selection collapsed, as NVDA knows
	takePageKeys(t, br)

	// Off again: in the field f is typed as ever, NVDA echoing it.
	if nvda, vo, _ := browseStep(t, br, press("VO+Y")); !reflect.DeepEqual(vo, []string{"Braille keyboard input off"}) || len(nvda) != 0 {
		t.Errorf("VO+Y again: VoiceOver %q, NVDA %q", vo, nvda)
	}
	do(t, br, js(`document.getElementById('q').value = ''; document.getElementById('q').focus()`))
	TakeAnnouncements(br)
	takePageKeys(t, br)
	if nvda, vo, results := browseStep(t, br, press("f")); !reflect.DeepEqual(nvda, []string{"f"}) || len(results) > 0 && strings.HasPrefix(results[0], "Braille keyboard input") {
		t.Errorf("f with Braille Keyboard Input off: VoiceOver %q, NVDA %q, results %q; want NVDA's echo", vo, nvda, results)
	}
	if ks := takePageKeys(t, br); !reflect.DeepEqual(ks, []string{"f"}) || eval(`document.getElementById('q').value`) != "f" {
		t.Errorf("f with Braille Keyboard Input off: the page got keydowns %v", ks)
	}

	// A page's modal dialog closing on Escape closes from f+d+Space.
	voEscapeDialogCase(t, srv, "VO+Y", "f+d+Space", "Braille keyboard input, f+d+Space (")
}

// voEscapeDialogCase opens /modal's dialog in a fresh browser, turns on
// NumPad Commander or Braille Keyboard Input with key on, and presses esc,
// its Escape, with nothing of VoiceOver's open: the Escape reaches the page,
// which closes the dialog and returns focus to the button that opened it,
// heard as that focus change; VoiceOver says nothing of its own, and NVDA
// hears only the page's focus return, as for an Escape the page got some
// other way (here a keydown the page is sent by script), never the key.
func voEscapeDialogCase(t *testing.T, srv *httptest.Server, on, esc, prefix string) {
	t.Helper()
	b := openAnnouncing(t, srv, "/modal")
	ref := openAnnouncing(t, srv, "/modal")
	browseStep(t, b, press(on))
	const open = `document.getElementById('open').focus(); document.getElementById('open').click()`
	for _, x := range []*Browser{b, ref} {
		do(t, x, js(open))
		TakeAnnouncements(x)
	}
	state := func(x *Browser) (hidden, focus any) {
		t.Helper()
		v, err := x.active.Evaluate(`() => [document.getElementById('d').hidden, document.activeElement.id]`)
		if err != nil {
			t.Fatal(err)
		}
		return v.([]any)[0], v.([]any)[1]
	}
	if hidden, focus := state(b); hidden != false || focus == "open" {
		t.Fatalf("%s: the dialog didn't open (hidden %v, focus on %q)", esc, hidden, focus)
	}
	rNVDA, rVO, _ := browseStep(t, ref, js(`document.dispatchEvent(new KeyboardEvent('keydown', {key: 'Escape'}))`))
	nvda, vo, results := browseStep(t, b, press(esc))
	if hidden, focus := state(b); hidden != true || focus != "open" {
		t.Errorf("%s: the dialog hidden %v, focus on %q; want it closed, focus back on its button", esc, hidden, focus)
	}
	if len(results) != 1 || !strings.HasPrefix(results[0], prefix) || !strings.Contains(results[0], "pressed Escape, which reached the page") {
		t.Errorf("%s: results %q, want Escape sent on to the page", esc, results)
	}
	if len(vo) == 0 || !slices.ContainsFunc(vo, func(s string) bool { return strings.Contains(s, "Delete dashboard") }) || !sameSpeech(vo, rVO) {
		t.Errorf("%s: VoiceOver %q, want the focus return to the button, as %q", esc, vo, rVO)
	}
	if len(nvda) == 0 || !sameSpeech(nvda, rNVDA) || slices.Contains(nvda, "escape") {
		t.Errorf("%s: NVDA %q, want only the page's focus return, as %q", esc, nvda, rNVDA)
	}
}
