package session

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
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
	// The rotor: two-finger rotate turns it, a flick down moves by it.
	if vo := step(action.VOGestureRotateClockwise, "VO+Command+ArrowRight"); len(vo) != 1 {
		t.Errorf("twoFingerRotateClockwise: VoiceOver %q, want the rotor's list", vo)
	}
	if vo := step(action.VOGestureRotateCounterclockwise, "VO+Command+ArrowLeft"); !reflect.DeepEqual(vo, []string{"Headings"}) {
		t.Errorf("twoFingerRotateCounterclockwise: VoiceOver %q, want Headings", vo)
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

	// VoiceOver off (NVDA in browse mode): nobody hears the gesture.
	browseStep(t, gest, nvdaMode(action.NVDAModeBrowse))
	if nvda, vo, results := browseStep(t, gest, voGesture(action.VOGestureFlickLeft)); len(vo) != 0 || len(nvda) != 0 || len(results) != 1 || !strings.Contains(results[0], "VoiceOver is off") {
		t.Errorf("flickLeft with VoiceOver off: VoiceOver %q, NVDA %q, results %q", vo, nvda, results)
	}
	browseStep(t, gest, nvdaMode(action.NVDAModeFocus))
	if nvda, vo, _ := browseStep(t, gest, voGesture(action.VOGestureVORotateCounterclockwise)); !reflect.DeepEqual(vo, []string{"Trackpad Commander off"}) || len(nvda) != 0 {
		t.Errorf("VO + two-finger rotate counterclockwise: VoiceOver %q, NVDA %q", vo, nvda)
	}
	if _, vo, results := browseStep(t, gest, voGesture(action.VOGestureFlickLeft)); len(vo) != 0 || !strings.Contains(results[0], "Trackpad Commander is off") {
		t.Errorf("flickLeft after turning Trackpad Commander off: VoiceOver %q, results %q", vo, results)
	}
}
