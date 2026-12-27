package session

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

func voGesture(g action.VOGestureName) action.Action {
	return action.Action{Type: action.TypeVOGesture, Data: action.VOGesture{Gesture: g}}
}

// trackpadPage is voicePage with its Save button counting its clicks.
const trackpadPage = voicePage + `
	window.clicks = 0; document.querySelector('button').addEventListener('click', () => window.clicks++);`

// VoiceOver's Trackpad Commander: most gestures are the command of a VO key,
// said as that key says it (touch, tap and drag speak the cursor's item, and
// twoFingerFlickUp reads from the top). The gestures are made on one page and the keys
// on the same page in another browser, step by step, and VoiceOver and NVDA
// must hear the same for both: NVDA hears no gesture (nor key), only the
// focus change one makes. Nothing reaches the page; the gestures do nothing
// until VO with a two-finger rotate turns Trackpad Commander on.
func TestE2EVoiceOverTrackpadCommander(t *testing.T) {
	e2e(t)
	srv := liveServer(t)
	keys := openAnnouncing(t, srv, "/blank")
	gest := openAnnouncing(t, srv, "/blank")
	for _, b := range []*Browser{keys, gest} {
		do(t, b, js(trackpadPage))
		TakeAnnouncements(b)
	}

	// Off until turned on: nothing said, nothing done.
	if nvda, vo, results := browseStep(t, gest, voGesture(action.VOGestureFlickRight)); len(vo) != 0 || len(nvda) != 0 || len(results) != 1 || !strings.Contains(results[0], "Trackpad Commander is off") {
		t.Errorf("flickRight with Trackpad Commander off: VoiceOver %q, NVDA %q, results %q", vo, nvda, results)
	}
	if nvda, vo, _ := browseStep(t, gest, voGesture(action.VOGestureVORotateClockwise)); !reflect.DeepEqual(vo, []string{"Trackpad Commander on"}) || len(nvda) != 0 {
		t.Errorf("VO + two-finger rotate clockwise: VoiceOver %q, NVDA %q", vo, nvda)
	}

	// A touch with no item in the VoiceOver cursor plays the blank-area sound.
	if nvda, vo, _ := browseStep(t, gest, voGesture(action.VOGestureTouch)); !reflect.DeepEqual(vo, []string{voSoundBlank}) || len(nvda) != 0 {
		t.Errorf("touch before any item: VoiceOver %q, NVDA %q, want the blank-area sound", vo, nvda)
	}

	// step makes gesture g and presses key, and checks both are heard
	// alike; it returns what VoiceOver said.
	step := func(g action.VOGestureName, key string) []string {
		t.Helper()
		kNVDA, kVO, _ := browseStep(t, keys, press(key))
		gNVDA, gVO, results := browseStep(t, gest, voGesture(g))
		if !sameSpeech(gVO, kVO) || !sameSpeech(gNVDA, kNVDA) {
			t.Errorf("%s: VoiceOver %q, NVDA %q (%q); %s: VoiceOver %q, NVDA %q", g, gVO, gNVDA, results, key, kVO, kNVDA)
		}
		return gVO
	}
	if vo := step(action.VOGestureFlickRight, "VO+ArrowRight"); !reflect.DeepEqual(vo, []string{"Top", "heading level 1", onPage("heading level 1")}) {
		t.Errorf("flickRight: VoiceOver %q, want the first heading", vo)
	}
	// A touch speaks the item in the cursor, as VO+Fn+F3 describes it.
	if vo := step(action.VOGestureTouch, "VO+Fn+F3"); !reflect.DeepEqual(vo, []string{"Top", "heading level 1"}) {
		t.Errorf("touch on the first heading: VoiceOver %q, want it described", vo)
	}
	// The two-finger tap pauses VoiceOver's speech in the batch, a second
	// resumes it unless VoiceOver said anything new; the three-finger
	// double-tap mutes it until a second. Neither says anything or reaches
	// NVDA. The cursor ends back on the first heading.
	// cuts is, for each of VoiceOver's spoken items in a batch (its sounds
	// left out), whether it is cut off; and the batch's results.
	cuts := func(as ...action.Action) (cut []bool, results []string) {
		t.Helper()
		for _, d := range Perform(gest, as) {
			if !d.Succeeded {
				t.Fatalf("%v failed: %s", d.Action.Type, *d.Reason)
			}
			if d.Result != nil {
				results = append(results, *d.Result)
			}
		}
		time.Sleep(200 * time.Millisecond)
		for _, s := range TakeAnnouncements(gest) {
			if s.NVDA {
				t.Errorf("NVDA heard %q from the gestures", s.Text)
			}
			if s.VoiceOver && !strings.HasPrefix(s.Text, "(sound: ") {
				cut = append(cut, s.VoiceOverCutOff)
			}
		}
		return cut, results
	}
	// cutThenWhole reports whether cut is some items cut off (cut > 0) or
	// none (cut == 0), then the rest heard whole (whole > 0) or none.
	cutThenWhole := func(cut []bool, nCut, nWhole bool) bool {
		i := 0
		for i < len(cut) && cut[i] {
			i++
		}
		return (i > 0) == nCut && (len(cut)-i > 0) == nWhole && !slices.Contains(cut[i:], true)
	}
	tap, right, left := voGesture(action.VOGestureTwoFingerTap), voGesture(action.VOGestureFlickRight), voGesture(action.VOGestureFlickLeft)
	if cut, results := cuts(right, tap, tap); !cutThenWhole(cut, false, true) || len(results) != 3 || !strings.Contains(results[1], "speech is paused") || !strings.Contains(results[2], "speech is resumed") {
		t.Errorf("flickRight, twoFingerTap, twoFingerTap: cut off %v, results %q; want the speech resumed, heard whole", cut, results)
	}
	if cut, results := cuts(left, tap, right, tap, tap); !cutThenWhole(cut, true, true) || len(results) != 5 || !strings.Contains(results[3], "speech is paused") || !strings.Contains(results[4], "speech is resumed") {
		t.Errorf("flickLeft, twoFingerTap, flickRight, twoFingerTap, twoFingerTap: cut off %v, results %q; want the first flick's speech dropped, the second's resumed", cut, results)
	}
	if cut, _ := cuts(left, tap, right); !cutThenWhole(cut, true, true) {
		t.Errorf("flickLeft, twoFingerTap, flickRight: cut off %v; want the paused speech dropped by the new", cut)
	}
	if cut, results := cuts(left, tap); !cutThenWhole(cut, true, false) || len(results) != 2 || !strings.Contains(results[1], "speech is paused") {
		t.Errorf("flickLeft, twoFingerTap: cut off %v, results %q; want it all unheard", cut, results)
	}
	mute := voGesture(action.VOGestureThreeFingerDoubleTap)
	if cut, results := cuts(mute); len(cut) != 0 || len(results) != 1 || !strings.Contains(results[0], "speech is muted") {
		t.Errorf("threeFingerDoubleTap: VoiceOver %v, results %q; want its speech muted, nothing said", cut, results)
	}
	for _, g := range []action.Action{right, left} {
		if cut, _ := cuts(g); len(cut) != 0 {
			t.Errorf("a flick while muted: VoiceOver spoke %d items, want none", len(cut))
		}
	}
	if cut, results := cuts(mute); len(cut) != 0 || len(results) != 1 || !strings.Contains(results[0], "speech is unmuted") {
		t.Errorf("threeFingerDoubleTap again: VoiceOver %v, results %q; want its speech unmuted, nothing said", cut, results)
	}
	for _, g := range []action.Action{right, left} {
		if cut, _ := cuts(g); !cutThenWhole(cut, false, true) {
			t.Errorf("a flick after unmuting: VoiceOver %v, want it speaking", cut)
		}
	}

	step(action.VOGestureFlickRight, "VO+ArrowRight")
	if vo := step(action.VOGestureFlickLeft, "VO+ArrowLeft"); !reflect.DeepEqual(vo, []string{"Top", "heading level 1", onPage("heading level 1")}) {
		t.Errorf("flickLeft: VoiceOver %q, want the first heading again", vo)
	}
	// To the Save button, and press it.
	for range 6 {
		if vo := step(action.VOGestureFlickRight, "VO+ArrowRight"); slices.Contains(vo, "Save") {
			break
		}
	}
	step(action.VOGestureDoubleTap, "VO+Space")
	for _, b := range []*Browser{keys, gest} {
		if v, err := b.active.Evaluate(`() => window.clicks`); err != nil || v != 1 {
			t.Errorf("Save clicked %v times (%v), want once", v, err)
		}
	}
	// The rotor: two-finger rotate turns it, a flick down moves by it. Each
	// turn plays the rotor's click before the list's name, as the keys
	// don't (Apple: "As you 'turn' the rotor, VoiceOver speaks each setting
	// and plays a clicking sound"); "Mute sound effects" silences it.
	rotate := func(g action.VOGestureName, key string, muted bool) []string {
		t.Helper()
		SetVoiceOverMuteSounds(gest, muted)
		defer SetVoiceOverMuteSounds(gest, false)
		kNVDA, kVO, _ := browseStep(t, keys, press(key))
		gNVDA, gVO, results := browseStep(t, gest, voGesture(g))
		want := kVO
		if !muted {
			want = append([]string{voSoundRotor}, kVO...)
		}
		if slices.Contains(kVO, voSoundRotor) || !reflect.DeepEqual(gVO, want) || !sameSpeech(gNVDA, kNVDA) {
			t.Errorf("%s (sounds muted %v): VoiceOver %q, NVDA %q (%q); %s: VoiceOver %q, NVDA %q", g, muted, gVO, gNVDA, results, key, kVO, kNVDA)
		}
		return gVO
	}
	if vo := rotate(action.VOGestureRotateClockwise, "VO+Command+ArrowRight", false); len(vo) != 2 || vo[0] != voSoundRotor {
		t.Errorf("twoFingerRotateClockwise: VoiceOver %q, want the rotor's click then its list", vo)
	}
	if vo := rotate(action.VOGestureRotateCounterclockwise, "VO+Command+ArrowLeft", false); !reflect.DeepEqual(vo, []string{voSoundRotor, "Headings"}) {
		t.Errorf("twoFingerRotateCounterclockwise: VoiceOver %q, want the rotor's click then Headings", vo)
	}
	if vo := rotate(action.VOGestureRotateClockwise, "VO+Command+ArrowRight", true); len(vo) != 1 || vo[0] == voSoundRotor {
		t.Errorf("twoFingerRotateClockwise with sounds muted: VoiceOver %q, want the rotor's list alone", vo)
	}
	if vo := rotate(action.VOGestureRotateCounterclockwise, "VO+Command+ArrowLeft", true); !reflect.DeepEqual(vo, []string{"Headings"}) {
		t.Errorf("twoFingerRotateCounterclockwise with sounds muted: VoiceOver %q, want Headings alone", vo)
	}
	if vo := step(action.VOGestureFlickDown, "VO+Command+ArrowDown"); !reflect.DeepEqual(vo, []string{"Mid heading level 2", onPage("heading level 2")}) {
		t.Errorf("flickDown: VoiceOver %q, want the next heading", vo)
	}
	// Interacting: two-finger flicks right and left.
	if vo := step(action.VOGestureFlickRight, "VO+ArrowRight"); !reflect.DeepEqual(vo, []string{"list", "2 items", onPage("list"), listHint}) {
		t.Errorf("flickRight onto the list: VoiceOver %q", vo)
	}
	if vo := step(action.VOGestureTwoFingerFlickRight, "VO+Shift+ArrowDown"); !reflect.DeepEqual(vo, []string{voSoundInteract, "bullet", "One", "1 of 2"}) {
		t.Errorf("twoFingerFlickRight: VoiceOver %q, want it interacting with the list", vo)
	}
	if vo := step(action.VOGestureTwoFingerFlickLeft, "VO+Shift+ArrowUp"); !reflect.DeepEqual(vo, []string{voSoundStopInteracting, "out of list"}) {
		t.Errorf("twoFingerFlickLeft: VoiceOver %q, want it out of the list", vo)
	}
	// Two-finger flick down reads to the end, as VO-A.
	if vo := step(action.VOGestureTwoFingerFlickDown, "VO+A"); len(vo) < 2 || vo[0] != "list" || !reflect.DeepEqual(vo[len(vo)-2:], []string{"End", "heading level 2"}) {
		t.Errorf("twoFingerFlickDown: VoiceOver %q, want it reading to the last heading", vo)
	}
	// A flick down past the rotor's last item: silent, as VO+Command+ArrowDown is.
	if _, vo, _ := browseStep(t, gest, voGesture(action.VOGestureFlickDown)); len(vo) != 0 {
		t.Errorf("flickDown past the last heading: VoiceOver %q, want nothing said", vo)
	}
	// Two-finger flick up reads the page from the top, as VO-A from before its
	// first item.
	if _, vo, _ := browseStep(t, gest, voGesture(action.VOGestureTwoFingerFlickUp)); len(vo) < 4 || !reflect.DeepEqual(vo[:4], []string{"Top", "heading level 1", "Intro", "strong"}) || !reflect.DeepEqual(vo[len(vo)-2:], []string{"End", "heading level 2"}) {
		t.Errorf("twoFingerFlickUp: VoiceOver %q, want the page read from the top", vo)
	}

	// Scrolling, on a page made tall: a three-finger flick down scrolls a
	// page (the viewport's height), a three-finger tap says the scroll page,
	// a flick up past the top plays the boundary sound. NVDA hears none of it.
	num := func(expr string) int {
		t.Helper()
		v, err := gest.active.Evaluate(`() => Math.round(` + expr + `)`)
		if err != nil {
			t.Fatal(err)
		}
		switch n := v.(type) {
		case int:
			return n
		case float64:
			return int(n)
		}
		t.Fatalf("%s: %v", expr, v)
		return 0
	}
	browseStep(t, gest, js(`const tall = document.createElement('div'); tall.style.height = '4000px'; document.body.append(tall); window.scrollTo(0, 0)`))
	viewport := num(`document.documentElement.clientHeight`)
	pages := num(`Math.ceil(document.documentElement.scrollHeight / document.documentElement.clientHeight)`)
	if nvda, vo, results := browseStep(t, gest, voGesture(action.VOGestureThreeFingerFlickDown)); len(vo) != 0 || len(nvda) != 0 || num(`scrollY`) != viewport || len(results) != 1 || strings.Contains(results[0], "isn't simulated") {
		t.Errorf("threeFingerFlickDown: VoiceOver %q, NVDA %q, results %q, scrollY %d; want it scrolled by the viewport (%d)", vo, nvda, results, num(`scrollY`), viewport)
	}
	if nvda, vo, _ := browseStep(t, gest, voGesture(action.VOGestureThreeFingerTap)); !reflect.DeepEqual(vo, []string{fmt.Sprintf("Page 2 of %d", pages)}) || len(nvda) != 0 {
		t.Errorf("threeFingerTap: VoiceOver %q, NVDA %q; want Page 2 of %d", vo, nvda, pages)
	}
	if _, vo, _ := browseStep(t, gest, voGesture(action.VOGestureThreeFingerFlickUp)); len(vo) != 0 || num(`scrollY`) != 0 {
		t.Errorf("threeFingerFlickUp: VoiceOver %q, scrollY %d; want it back at the top", vo, num(`scrollY`))
	}
	if nvda, vo, _ := browseStep(t, gest, voGesture(action.VOGestureThreeFingerFlickUp)); !reflect.DeepEqual(vo, []string{voSoundBoundary}) || len(nvda) != 0 {
		t.Errorf("threeFingerFlickUp at the top: VoiceOver %q, NVDA %q; want the boundary sound", vo, nvda)
	}
	if _, vo, _ := browseStep(t, gest, voGesture(action.VOGestureThreeFingerTap)); !reflect.DeepEqual(vo, []string{fmt.Sprintf("Page 1 of %d", pages)}) {
		t.Errorf("threeFingerTap at the top: VoiceOver %q", vo)
	}
	// Flicked down to the end, the tap says the last page: scrollTop stops
	// at scrollHeight - clientHeight, short of page N for N = M.
	for i := 0; i <= pages; i++ {
		browseStep(t, gest, voGesture(action.VOGestureThreeFingerFlickDown))
	}
	if _, vo, _ := browseStep(t, gest, voGesture(action.VOGestureThreeFingerTap)); !reflect.DeepEqual(vo, []string{fmt.Sprintf("Page %d of %d", pages, pages)}) {
		t.Errorf("threeFingerTap at the bottom: VoiceOver %q; want Page %d of %d", vo, pages, pages)
	}
	browseStep(t, gest, js(`window.scrollTo(0, 0)`))
	// VO+Shift+S: scroll mode. PageDown scrolls a page until it can't, then
	// the boundary sound; other keys do nothing; Escape stops. No key reaches
	// NVDA or the page.
	if nvda, vo, _ := browseStep(t, gest, press("VO+Shift+S")); !reflect.DeepEqual(vo, []string{voWords["scrollOn"]}) || len(nvda) != 0 {
		t.Errorf("VO+Shift+S: VoiceOver %q, NVDA %q", vo, nvda)
	}
	bounded := false
	for i := range pages + 1 {
		before := num(`scrollY`)
		nvda, vo, _ := browseStep(t, gest, press("PageDown"))
		if len(nvda) != 0 {
			t.Errorf("PageDown scrolling: NVDA %q", nvda)
		}
		if reflect.DeepEqual(vo, []string{voSoundBoundary}) {
			if num(`scrollY`) != before || num(`scrollY + innerHeight`) < num(`document.documentElement.scrollHeight`) {
				t.Errorf("PageDown %d: the boundary sound before the bottom (scrollY %d)", i, num(`scrollY`))
			}
			bounded = true
			break
		}
		if len(vo) != 0 || num(`scrollY`) <= before {
			t.Errorf("PageDown %d: VoiceOver %q, scrollY %d from %d; want it scrolled down silently", i, vo, num(`scrollY`), before)
		}
	}
	if !bounded {
		t.Error("PageDown never reached the boundary sound")
	}
	if _, vo, _ := browseStep(t, gest, press("ArrowUp")); len(vo) != 0 || num(`scrollY + innerHeight`) >= num(`document.documentElement.scrollHeight`) {
		t.Errorf("ArrowUp scrolling: VoiceOver %q, want it scrolled up a little", vo)
	}
	if _, vo, results := browseStep(t, gest, press("VO+ArrowRight")); len(vo) != 0 || !strings.Contains(results[0], "unavailable") {
		t.Errorf("VO+ArrowRight scrolling: VoiceOver %q, results %q; want it unavailable", vo, results)
	}
	if nvda, vo, results := browseStep(t, gest, press("Escape")); len(vo) != 0 || len(nvda) != 0 || !strings.Contains(results[0], "stopped scrolling") {
		t.Errorf("Escape scrolling: VoiceOver %q, NVDA %q, results %q", vo, nvda, results)
	}
	if got := takePageKeys(t, gest); len(got) != 0 {
		t.Errorf("the page got %q from the gestures and the scrolling keys, want nothing", got)
	}
	// Scrolling stopped, a key reaches the page again.
	browseStep(t, gest, press("ArrowDown"))
	if got := takePageKeys(t, gest); len(got) != 1 {
		t.Errorf("after scrolling: the page got %q, want ArrowDown", got)
	}

	// NVDA in browse mode: VoiceOver, a separate program, takes the gesture
	// as in focus mode; its cursor lands on the field, focusing it, and NVDA
	// hears that focus change as any (its auto focus mode in a field).
	browseStep(t, gest, nvdaMode(action.NVDAModeBrowse))
	if nvda, vo, results := browseStep(t, gest, voGesture(action.VOGestureFlickLeft)); !reflect.DeepEqual(vo, []string{"Note", "edit text", onPage("edit text"), fieldHint}) ||
		!reflect.DeepEqual(nvda, []string{"Note", "edit", "blank", "(sound: focus mode)"}) || len(results) != 1 || strings.Contains(results[0], "VoiceOver is off") {
		t.Errorf("flickLeft in browse mode: VoiceOver %q, NVDA %q, results %q", vo, nvda, results)
	}
	browseStep(t, gest, nvdaMode(action.NVDAModeFocus))

	// "Toggle Web Navigation DOM or Group", which Apple says you "can
	// assign" to a gesture (vo28035), on Command+flickDown: grouping items,
	// then DOM order again. NVDA hears neither.
	SetVoiceOverCommands(gest, []preset.VoiceOverCommandAssignment{
		{Command: preset.VoiceOverToggleWebNavigationCommand, Input: preset.VoiceOverInputTrackpad, Key: "Command+flickDown"},
	})
	toggle := action.Action{Type: action.TypeVOGesture, Data: action.VOGesture{Gesture: action.VOGestureFlickDown, Modifier: action.VOGestureModifierCommand}}
	for _, want := range []string{"Groups, web navigation", "DOM, web navigation"} {
		if nvda, vo, results := browseStep(t, gest, toggle); !reflect.DeepEqual(vo, []string{want}) || len(nvda) != 0 || len(results) != 1 || !strings.Contains(results[0], "Toggle Web Navigation DOM or Group") {
			t.Errorf("Command+flickDown (Toggle Web Navigation DOM or Group): VoiceOver %q, NVDA %q, results %q; want %q", vo, nvda, results, want)
		}
	}
	SetVoiceOverCommands(gest, nil)

	// VoiceOver's open menus take the flicks down / up as ArrowDown / ArrowUp
	// and the double-tap (and split-tap) as Return, said as the keys are
	// (AFB, macOS 27: the Actions menu by trackpad); the edge two-finger
	// double-taps are VO+M, VO+Fn+F2+F2, VO+Fn+F1+F1 and VO+D. Made on one
	// page and pressed on the same page in the other browser.
	for _, b := range []*Browser{keys, gest} {
		do(t, b, js(`document.body.innerHTML = '<h1>Menus</h1><input type="range" id="v" aria-label="Volume" min="0" max="10" value="5"><h2>Second</h2><a id="l" href="#done">Done</a>'`))
		TakeAnnouncements(b)
	}
	both := func(key string) []string {
		t.Helper()
		kNVDA, kVO, _ := browseStep(t, keys, press(key))
		gNVDA, gVO, _ := browseStep(t, gest, press(key))
		if !sameSpeech(gVO, kVO) || !sameSpeech(gNVDA, kNVDA) {
			t.Errorf("%s: VoiceOver %q / %q, NVDA %q / %q in the two browsers", key, gVO, kVO, gNVDA, kNVDA)
		}
		return gVO
	}
	focus := func(sel string) {
		t.Helper()
		for _, b := range []*Browser{keys, gest} {
			if err := b.active.Focus(sel); err != nil {
				t.Fatal(err)
			}
			browseStep(t, b, nvdaMode(action.NVDAModeFocus))
			TakeAnnouncements(b)
		}
	}
	// like makes gesture g and presses key, and checks both are heard alike,
	// VoiceOver says want (nil: anything) and the gesture's result has res.
	like := func(g action.VOGestureName, key string, want []string, res string) []string {
		t.Helper()
		kNVDA, kVO, _ := browseStep(t, keys, press(key))
		gNVDA, gVO, results := browseStep(t, gest, voGesture(g))
		if !sameSpeech(gVO, kVO) || !sameSpeech(gNVDA, kNVDA) || (want != nil && !reflect.DeepEqual(gVO, want)) || len(results) == 0 || !strings.Contains(results[len(results)-1], res) {
			t.Errorf("%s: VoiceOver %q, NVDA %q, results %q; %s: VoiceOver %q, NVDA %q; want VoiceOver %q, a result with %q", g, gVO, gNVDA, results, key, kVO, kNVDA, want, res)
		}
		return gVO
	}
	value := func() []any {
		t.Helper()
		var out []any
		for _, b := range []*Browser{keys, gest} {
			v, err := b.active.Evaluate(`() => document.getElementById('v').value`)
			if err != nil {
				t.Fatal(err)
			}
			out = append(out, v)
		}
		return out
	}
	focus("#v")
	if vo := both("VO+Command+Space"); !reflect.DeepEqual(vo, []string{"Actions", "Decrement"}) {
		t.Errorf("VO+Command+Space on the slider: VoiceOver %q", vo)
	}
	like(action.VOGestureFlickDown, "ArrowDown", []string{"Increment"}, "item 2 of 2")
	like(action.VOGestureFlickDown, "ArrowDown", []string{}, "no item that way")
	like(action.VOGestureFlickUp, "ArrowUp", []string{"Decrement"}, "item 1 of 2")
	like(action.VOGestureFlickDown, "ArrowDown", []string{"Increment"}, "item 2 of 2")
	like(action.VOGestureDoubleTap, "Enter", nil, `performed its "Increment" action`)
	if v := value(); !reflect.DeepEqual(v, []any{"6", "6"}) {
		t.Errorf("after doubleTap on Increment: values %v, want 6 in both", v)
	}
	both("VO+Command+Space")
	like(action.VOGestureSplitTap, "Enter", nil, `performed its "Decrement" action`)
	if v := value(); !reflect.DeepEqual(v, []any{"5", "5"}) {
		t.Errorf("after splitTap on Decrement: values %v, want 5 in both", v)
	}
	// A gesture that stands for no menu key is refused there; the scrub
	// closes it.
	both("VO+Command+Space")
	if nvda, vo, results := browseStep(t, gest, voGesture(action.VOGestureFlickRight)); len(vo) != 0 || len(nvda) != 0 || len(results) != 1 || !strings.Contains(results[0], "isn't simulated there") || !voMenuOpen(gest) {
		t.Errorf("flickRight in the Actions menu: VoiceOver %q, NVDA %q, results %q; want it refused, the menu open", vo, nvda, results)
	}
	like(action.VOGestureTwoFingerScrub, "Escape", []string{}, "closed without moving")
	// The link's Actions menu: Press, performed by a double-tap.
	focus("#l")
	if vo := both("VO+Command+Space"); !reflect.DeepEqual(vo, []string{"Actions", "Press"}) {
		t.Errorf("VO+Command+Space on the link: VoiceOver %q", vo)
	}
	like(action.VOGestureFlickDown, "ArrowDown", []string{}, "no item that way")
	like(action.VOGestureDoubleTap, "Enter", nil, `performed its "Press" action`)
	if u := gest.active.URL(); !strings.HasSuffix(u, "#done") || voMenuOpen(gest) {
		t.Errorf("after doubleTap on Press: URL %q, menu open %v; want the link followed", u, voMenuOpen(gest))
	}
	// The rotor menu: flicks move through its items, a double-tap jumps.
	if vo := both("VO+U"); len(vo) == 0 {
		t.Error("VO+U: VoiceOver said nothing")
	}
	if vo := like(action.VOGestureFlickDown, "ArrowDown", nil, "selected item 2"); len(vo) == 0 {
		t.Error("flickDown in the rotor menu: VoiceOver said nothing")
	}
	like(action.VOGestureFlickUp, "ArrowUp", nil, "selected item 1")
	like(action.VOGestureFlickDown, "ArrowDown", nil, "selected item 2")
	like(action.VOGestureDoubleTap, "Enter", nil, "cursor moved to the item")
	if voMenuOpen(gest) {
		t.Error("the rotor menu is still open after doubleTap")
	}
	// The edge double-taps.
	like(action.VOGestureTwoFingerDoubleTapTop, "VO+M", []string{"menu bar", "Apple", "menu bar item"}, "moved to the menu bar")
	// Chrome's menu bar takes the menu gestures as its keys.
	like(action.VOGestureFlickDown, "ArrowDown", nil, "ArrowDown in VoiceOver's menu")
	// A gesture that stands for no key is refused there, the menu still open.
	if nvda, vo, results := browseStep(t, gest, voGesture(action.VOGestureFlickRight)); len(vo) != 0 || len(nvda) != 0 || len(results) != 1 || !strings.Contains(results[0], "isn't simulated there") || !voChromeMenuOpen(gest) {
		t.Errorf("flickRight in the menu bar: VoiceOver %q, NVDA %q, results %q; want it refused, the menu open", vo, nvda, results)
	}
	like(action.VOGestureTwoFingerScrub, "Escape", nil, "Escape in VoiceOver's menu")
	like(action.VOGestureTwoFingerScrub, "Escape", nil, "Escape in VoiceOver's menu") // the first closed the Apple menu
	if voChromeMenuOpen(gest) {
		t.Error("the menu bar is still open after the scrub")
	}
	if vo := like(action.VOGestureTwoFingerDoubleTapRight, "VO+Fn+F2+F2", nil, "Window Chooser"); len(vo) == 0 || vo[0] != "Window Chooser" || !voMenuOpen(gest) {
		t.Errorf("twoFingerDoubleTapRight: VoiceOver %q, want the Window Chooser open", vo)
	}
	both("Escape")
	if vo := like(action.VOGestureTwoFingerDoubleTapLeft, "VO+Fn+F1+F1", nil, "Application Chooser"); len(vo) == 0 || vo[0] != "Application Chooser" || !voMenuOpen(gest) {
		t.Errorf("twoFingerDoubleTapLeft: VoiceOver %q, want the Application Chooser open", vo)
	}
	both("Escape")
	like(action.VOGestureTwoFingerDoubleTapBottom, "VO+D", []string{}, "to the Dock")
	// Command-drag, the granularity change, does nothing off a text field
	// or text element (here the cursor is in the Dock), and says so.
	cmdDrag := action.Action{Type: action.TypeVOGesture, Data: action.VOGesture{Gesture: action.VOGestureDrag, Modifier: action.VOGestureModifierCommand}}
	if nvda, vo, results := browseStep(t, gest, cmdDrag); len(vo) != 0 || len(nvda) != 0 || len(results) != 1 || !strings.Contains(results[0], "granularity") || !strings.Contains(results[0], "isn't on a text field or text element") {
		t.Errorf("Command+drag: VoiceOver %q, NVDA %q, results %q; want nothing said, the result saying the cursor isn't on a text field or text element", vo, nvda, results)
	}
	if got := takePageKeys(t, gest); len(got) != 0 {
		t.Errorf("the page got %q from the menu gestures, want nothing", got)
	}
	// In a text area VoiceOver interacts with, Command-drag steps the
	// granularity (word, line, sentence, paragraph, round again), saying
	// the unit's name; flickRight / flickLeft then read by it from
	// VoiceOver's position. NVDA hears none of it, the page gets no key.
	do(t, gest, js(`document.body.innerHTML = '<textarea id="n" aria-label="Notes" cols="40" rows="4">Hi there. Bye now.\nSecond line</textarea>'`))
	if err := gest.active.Focus("#n"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, gest)
	TakeAnnouncements(gest)
	for _, c := range []struct {
		act    action.Action
		want   []string
		result string
	}{
		{voGesture(action.VOGestureTwoFingerFlickRight), []string{voSoundInteract}, "interacting with the text field"},
		{cmdDrag, []string{"Line"}, "by line now"},
		{voGesture(action.VOGestureFlickRight), []string{"Hi there. Bye now."}, "next line"},
		{voGesture(action.VOGestureFlickRight), []string{"Second line"}, "next line"},
		{voGesture(action.VOGestureFlickRight), []string{voSoundBoundary}, "no next line"},
		{cmdDrag, []string{"Sentence"}, "by sentence now"},
		{voGesture(action.VOGestureFlickLeft), []string{"Bye now."}, "previous sentence"},
		{voGesture(action.VOGestureFlickLeft), []string{"Hi there."}, "previous sentence"},
		{voGesture(action.VOGestureFlickRight), []string{"Bye now."}, "next sentence"},
		{cmdDrag, []string{"Paragraph"}, "by paragraph now"},
		{voGesture(action.VOGestureFlickRight), []string{"Second line"}, "next paragraph"},
		{cmdDrag, []string{"Word"}, "by word now"},
		{voGesture(action.VOGestureFlickLeft), []string{"now"}, "previous word"},
		{cmdDrag, []string{"Line"}, "by line now"},
		{voGesture(action.VOGestureTwoFingerFlickLeft), []string{voSoundStopInteracting, "out of text entry area"}, "stopped interacting"},
		// Not interacting, the cursor still on the field: the granularity
		// stays the cursor's, Command-drag steps on, and the flicks read
		// the field's text from the caret (focused; at its start).
		{cmdDrag, []string{"Sentence"}, "by sentence now, without interacting"},
		{voGesture(action.VOGestureFlickRight), []string{"Hi there."}, "next sentence of the text field"},
		{voGesture(action.VOGestureFlickRight), []string{"Bye now."}, "next sentence of the text field"},
		{voGesture(action.VOGestureFlickLeft), []string{"Hi there."}, "previous sentence of the text field"},
		{voGesture(action.VOGestureFlickLeft), []string{voSoundBoundary}, "no previous sentence"},
		{cmdDrag, []string{"Paragraph"}, "by paragraph now, without interacting"},
		{voGesture(action.VOGestureFlickRight), []string{"Second line"}, "next paragraph of the text field"},
	} {
		nvda, vo, results := browseStep(t, gest, c.act)
		if len(nvda) != 0 || !sameSpeech(vo, c.want) || len(results) != 1 || !strings.Contains(results[0], c.result) {
			t.Errorf("text area %v: NVDA %q, VoiceOver %q, results %q; want VoiceOver %q, a result with %q", c.act.Data, nvda, vo, results, c.want, c.result)
		}
	}
	if got := takePageKeys(t, gest); len(got) != 0 {
		t.Errorf("the page got %q from the text field gestures, want nothing", got)
	}
	// On a paragraph's text under the cursor (no interacting), Command-drag
	// steps the granularity too, and the flicks read the paragraph's text
	// by it from the item's start, the cursor staying on the item; the
	// cursor leaving the item moves it by item again.
	do(t, gest, js(`document.body.innerHTML = '<p>Hi there. Bye now.<br>Second line</p><p>After</p>'`))
	browseStep(t, gest)
	TakeAnnouncements(gest)
	if nvda, vo, _ := browseStep(t, gest, press("VO+ArrowRight")); len(nvda) != 0 || len(vo) == 0 || vo[0] != "Hi there. Bye now." {
		t.Errorf("VO+ArrowRight onto the paragraph: VoiceOver %q, NVDA %q", vo, nvda)
	}
	for _, c := range []struct {
		act    action.Action
		want   []string
		result string
	}{
		{cmdDrag, []string{"Line"}, "text element (its paragraph's text) under its cursor by line now"},
		{voGesture(action.VOGestureFlickRight), []string{"Hi there. Bye now."}, "next line of the text"},
		{voGesture(action.VOGestureFlickRight), []string{"Second line"}, "next line of the text"},
		{voGesture(action.VOGestureFlickRight), []string{voSoundBoundary}, "no next line"},
		{cmdDrag, []string{"Sentence"}, "by sentence now"},
		{voGesture(action.VOGestureFlickLeft), []string{"Bye now."}, "previous sentence of the text"},
		{voGesture(action.VOGestureFlickLeft), []string{"Hi there."}, "previous sentence of the text"},
		{cmdDrag, []string{"Paragraph"}, "by paragraph now"},
		{voGesture(action.VOGestureFlickRight), []string{voSoundBoundary}, "no next paragraph"},
		{cmdDrag, []string{"Word"}, "by word now"},
		{voGesture(action.VOGestureFlickRight), []string{"Hi"}, "next word of the text"},
		{voGesture(action.VOGestureFlickRight), []string{"there"}, "next word of the text"},
		{cmdDrag, []string{"Line"}, "by line now"},
	} {
		nvda, vo, results := browseStep(t, gest, c.act)
		if len(nvda) != 0 || !sameSpeech(vo, c.want) || len(results) != 1 || !strings.Contains(results[0], c.result) {
			t.Errorf("paragraph %v: NVDA %q, VoiceOver %q, results %q; want VoiceOver %q, a result with %q", c.act.Data, nvda, vo, results, c.want, c.result)
		}
	}
	// Off the item (the text after the paragraph's line break is an item of
	// its own) and back, the flicks move by item again.
	if nvda, vo, _ := browseStep(t, gest, press("VO+ArrowRight")); len(nvda) != 0 || !sameSpeech(vo, []string{"Second line"}) {
		t.Errorf("VO+ArrowRight off the item: VoiceOver %q, NVDA %q", vo, nvda)
	}
	if nvda, vo, results := browseStep(t, gest, voGesture(action.VOGestureFlickLeft)); len(nvda) != 0 || len(vo) == 0 || vo[0] != "Hi there. Bye now." || len(results) != 1 || strings.Contains(results[0], "Command-drag") {
		t.Errorf("flickLeft back onto the item: VoiceOver %q, NVDA %q, results %q; want the cursor moved by item", vo, nvda, results)
	}
	if nvda, vo, results := browseStep(t, gest, voGesture(action.VOGestureFlickRight)); len(nvda) != 0 || !sameSpeech(vo, []string{"Second line"}) || len(results) != 1 || strings.Contains(results[0], "Command-drag") {
		t.Errorf("flickRight from the item: VoiceOver %q, NVDA %q, results %q; want the cursor moved by item", vo, nvda, results)
	}
	if got := takePageKeys(t, gest); len(got) != 0 {
		t.Errorf("the page got %q from the paragraph gestures, want nothing", got)
	}

	// VoiceOver Utility's Commands > Trackpad Options, on a tall page with a
	// list box whose options a click selects, in both browsers.
	for _, b := range []*Browser{keys, gest} {
		do(t, b, js(`document.body.innerHTML = '<h1>Options</h1><div role="listbox" id="lb" aria-label="Fruit"><div role="option" id="o1" tabindex="-1" aria-selected="false">Apple</div><div role="option" id="o2" tabindex="-1" aria-selected="false">Pear</div></div><div style="height: 4000px"></div>';
			document.getElementById('lb').addEventListener('click', e => {
				const o = e.target.closest('[role=option]');
				if (!o) return;
				for (const x of document.querySelectorAll('[role=option]')) x.setAttribute('aria-selected', String(x === o));
				o.focus();
			});
			window.scrollTo(0, 0)`))
		TakeAnnouncements(b)
	}
	selected := func(b *Browser) string {
		t.Helper()
		v, err := b.active.Evaluate(`() => [...document.querySelectorAll('[role=option][aria-selected=true]')].map(o => o.id).join(' ')`)
		if err != nil {
			t.Fatal(err)
		}
		return fmt.Sprint(v)
	}
	// "Scroll gesture moves content instead of scroll bar": off, a flick down
	// scrolls down; on, the content follows the finger, so a flick down at
	// the top can't scroll (the boundary sound) and a flick up scrolls down
	// a page. NVDA hears nothing either way.
	viewport = num(`document.documentElement.clientHeight`)
	SetVoiceOverTrackpadScrollContent(gest, true)
	if nvda, vo, results := browseStep(t, gest, voGesture(action.VOGestureThreeFingerFlickDown)); !reflect.DeepEqual(vo, []string{voSoundBoundary}) || len(nvda) != 0 || num(`scrollY`) != 0 || len(results) != 1 || !strings.Contains(results[0], "any farther up") {
		t.Errorf("threeFingerFlickDown at the top, moving content: VoiceOver %q, NVDA %q, results %q, scrollY %d; want the boundary sound, nothing scrolled", vo, nvda, results, num(`scrollY`))
	}
	if nvda, vo, results := browseStep(t, gest, voGesture(action.VOGestureThreeFingerFlickUp)); len(vo) != 0 || len(nvda) != 0 || num(`scrollY`) != viewport || len(results) != 1 || !strings.Contains(results[0], "scrolled the page down a page") {
		t.Errorf("threeFingerFlickUp, moving content: VoiceOver %q, NVDA %q, results %q, scrollY %d; want it scrolled down by the viewport (%d)", vo, nvda, results, num(`scrollY`), viewport)
	}
	if nvda, vo, _ := browseStep(t, gest, voGesture(action.VOGestureThreeFingerFlickDown)); len(vo) != 0 || len(nvda) != 0 || num(`scrollY`) != 0 {
		t.Errorf("threeFingerFlickDown, moving content: VoiceOver %q, NVDA %q, scrollY %d; want it back at the top", vo, nvda, num(`scrollY`))
	}
	SetVoiceOverTrackpadScrollContent(gest, false)
	if nvda, vo, _ := browseStep(t, gest, voGesture(action.VOGestureThreeFingerFlickDown)); len(vo) != 0 || len(nvda) != 0 || num(`scrollY`) != viewport {
		t.Errorf("threeFingerFlickDown, moving the scroll bar again: VoiceOver %q, NVDA %q, scrollY %d; want %d", vo, nvda, num(`scrollY`), viewport)
	}
	browseStep(t, gest, js(`window.scrollTo(0, 0)`))
	TakeAnnouncements(gest)

	// "Automatically select items in lists and tables": off, a touch on an
	// option says it and selects nothing; on, flicks still select nothing,
	// and a touch selects the option as the finger lifts, a click, which
	// NVDA hears exactly as it hears VO+Shift+Space's click on the same
	// option in the other browser.
	focus("#o2")
	if nvda, vo, results := browseStep(t, gest, voGesture(action.VOGestureTouch)); len(vo) == 0 || !slices.Contains(vo, "Pear") || len(nvda) != 0 || selected(gest) != "" || len(results) != 1 || strings.Contains(results[0], "Automatically select") {
		t.Errorf("touch on an option, auto-select off: VoiceOver %q, NVDA %q, results %q, selected %q; want it said, nothing selected", vo, nvda, results, selected(gest))
	}
	SetVoiceOverTrackpadAutoSelect(gest, true)
	for _, f := range []struct {
		g   action.VOGestureName
		key string
	}{{action.VOGestureFlickLeft, "VO+ArrowLeft"}, {action.VOGestureFlickRight, "VO+ArrowRight"}} {
		// NVDA hears the focus the flick moves, as for the VO key.
		if step(f.g, f.key); selected(gest) != "" {
			t.Errorf("%s with auto-select on: selected %q; want nothing selected", f.g, selected(gest))
		}
	}
	focus("#o2")
	kNVDA, _, _ := browseStep(t, keys, press("VO+Shift+Space"))
	gNVDA, gVO, results := browseStep(t, gest, voGesture(action.VOGestureTouch))
	if selected(gest) != "o2" || selected(keys) != "o2" || !sameSpeech(gNVDA, kNVDA) || len(gVO) == 0 || gVO[0] != "Pear" || len(results) != 1 || !strings.Contains(results[0], "With \"Automatically select items in lists and tables\" on, VoiceOver selected the item of the list box") {
		t.Errorf("touch on an option, auto-select on: selected %q (VO+Shift+Space: %q), VoiceOver %q, NVDA %q (VO+Shift+Space: %q), results %q; want it said, then selected", selected(gest), selected(keys), gVO, gNVDA, kNVDA, results)
	}
	// A control inside a grid cell: a touch on a link or a focusable span
	// selects nothing and leaves focus where it is.
	for _, ctl := range []string{`<a href="#x" id="ctl">Doc</a>`, `<span tabindex="0" id="ctl">Doc</span>`} {
		page := js(`document.body.innerHTML = '<div role="grid" aria-label="Files"><div role="row"><div role="gridcell" id="gc" style="width: 300px" tabindex="-1">` + ctl + `</div></div></div>';
			window.__clicks = 0;
			document.getElementById('gc').addEventListener("click", () => window.__clicks++)`)
		for _, b := range []*Browser{keys, gest} {
			do(t, b, page)
		}
		focus("#ctl")
		TakeAnnouncements(gest)
		nvda, _, results := browseStep(t, gest, voGesture(action.VOGestureTouch))
		v, err := gest.active.Evaluate(`() => document.activeElement.id + ' ' + window.__clicks`)
		if err != nil {
			t.Fatal(err)
		}
		if fmt.Sprint(v) != "ctl 0" || len(nvda) != 0 || len(results) != 1 || strings.Contains(results[0], "selected the item") {
			t.Errorf("touch on %s in a grid cell, auto-select on: active element and clicks %v, NVDA %q, results %q; want focus kept, nothing clicked", ctl, v, nvda, results)
		}
	}
	SetVoiceOverTrackpadAutoSelect(gest, false)
	if got := takePageKeys(t, gest); len(got) != 0 {
		t.Errorf("the page got %q from the Trackpad Options' gestures, want nothing", got)
	}

	// "Pause speech when not touching the trackpad": a drag's speech pauses
	// as its finger lifts, unheard unless a touch, a drag or a two-finger
	// tap resumes it before VoiceOver says anything new; a touch or tap
	// isn't paused. NVDA hears none of it (cuts fails on any NVDA speech).
	drag, touch := voGesture(action.VOGestureDrag), voGesture(action.VOGestureTouch)
	dragSaid, _ := cuts(drag)
	if !cutThenWhole(dragSaid, false, true) {
		t.Errorf("drag, pause off: cut off %v; want it heard whole", dragSaid)
	}
	SetVoiceOverTrackpadPauseSpeech(gest, true)
	if cut, results := cuts(drag); !cutThenWhole(cut, true, false) || len(results) != 1 || !strings.Contains(results[0], "paused as the finger lifted") {
		t.Errorf("drag, pause on: cut off %v, results %q; want its speech paused, unheard", cut, results)
	}
	if cut, results := cuts(drag, drag); !cutThenWhole(cut, true, false) || len(results) != 2 || !strings.Contains(results[1], "paused again") {
		t.Errorf("drag, drag: cut off %v, results %q; want the speech resumed, then paused again as the second drag lifts", cut, results)
	}
	for _, resume := range []action.Action{touch, tap} {
		if cut, results := cuts(drag, resume); !cutThenWhole(cut, false, true) || len(results) != 2 || !strings.Contains(results[1], "resumed") {
			t.Errorf("drag, %v: cut off %v, results %q; want the drag's speech resumed, heard whole", resume.Data, cut, results)
		}
	}
	if cut, _ := cuts(drag, touch); len(cut) != len(dragSaid) {
		t.Errorf("drag, touch: VoiceOver spoke %d items; want the drag's %d alone, the touch adding nothing", len(cut), len(dragSaid))
	}
	if cut, _ := cuts(drag, voGesture(action.VOGestureThreeFingerTap)); !cutThenWhole(cut, true, true) {
		t.Errorf("drag, threeFingerTap: cut off %v; want the paused speech dropped by the new (the scroll page)", cut)
	}
	for _, g := range []action.Action{touch, voGesture(action.VOGestureTap)} {
		if cut, _ := cuts(g); !cutThenWhole(cut, false, true) {
			t.Errorf("%v, pause on: cut off %v; want it heard whole, no drag lifting", g.Data, cut)
		}
	}
	SetVoiceOverTrackpadPauseSpeech(gest, false)

	if nvda, vo, _ := browseStep(t, gest, voGesture(action.VOGestureVORotateCounterclockwise)); !reflect.DeepEqual(vo, []string{"Trackpad Commander off"}) || len(nvda) != 0 {
		t.Errorf("VO + two-finger rotate counterclockwise: VoiceOver %q, NVDA %q", vo, nvda)
	}
	if _, vo, results := browseStep(t, gest, voGesture(action.VOGestureFlickLeft)); len(vo) != 0 || !strings.Contains(results[0], "Trackpad Commander is off") {
		t.Errorf("flickLeft after turning Trackpad Commander off: VoiceOver %q, results %q", vo, results)
	}
}
