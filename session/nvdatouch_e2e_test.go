package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// touchServer serves a page with text before its first heading, a link, a
// second heading and a button that writes what it did.
func touchServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Touch</title>
<p>Intro text.</p>
<h1>Welcome</h1>
<p>Read the <a href="#terms">terms</a> first.</p>
<h2>Search</h2>
<button id="go" onclick="document.getElementById('out').textContent = 'Pressed'">Go</button>
<p id="out"></p>
<script>window.keys = []; document.addEventListener('keydown', (e) => window.keys.push(e.key), true);</script>`)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func nvdaTouch(g action.NVDATouchGestureName, p *action.Point) action.Action {
	return action.Action{Type: action.TypeNVDATouch, Data: action.NVDATouch{Gesture: g, Point: p}}
}

// NVDA's touch interaction on a page, with a touch screen
// (NVDASettings.TouchScreen): in browse mode the touch mode is browse mode,
// and a 3-finger tap cycles text, object and browse mode, saying each;
// NVDA+Control+Alt+T toggles touch interaction. In browse touch mode a
// flick down selects headings ("headings"), and a flick right lands on the
// first heading, said as H says it, a flick left going back as Shift+H
// does. In object mode the flicks are NVDA+Numpad6 / 4 / 8 / 2. A tap reads
// what is under the finger, making it the navigator object, and a double
// tap activates it: the button. A sequential flick bound in Gestures
// (ts:flickRightThenLeft to nextHeading) runs its script as H does, an
// unbound one nothing; a right edge flick up bound to nextLink runs it only
// with edge gestures on, being the plain flick up with them off. VoiceOver
// hears none of the gestures, and no key reaches the page.
func TestE2ENVDATouchModes(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, touchServer(t), "/")
	s := preset.NVDADefaults()
	s.TouchScreen = true
	// NVDA binds none of these: the user's input gestures.
	s.Gestures = map[string]string{"ts:flickRightThenLeft": "nextHeading", "ts(browse):right_flickUp": "nextLink"}
	SetNVDASettings(b, &s)
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	touch := func(g action.NVDATouchGestureName, p *action.Point, want ...string) []string {
		t.Helper()
		nvda, vo, results := browseStep(t, b, nvdaTouch(g, p))
		if len(vo) != 0 {
			t.Errorf("%s: VoiceOver heard %q", g, vo)
		}
		if len(results) != 1 {
			t.Errorf("%s: results %q", g, results)
		}
		if want != nil && !reflect.DeepEqual(nvda, want) {
			t.Errorf("%s: NVDA %q (%q), want %q", g, nvda, results, want)
		}
		return nvda
	}
	key := func(k string) []string {
		t.Helper()
		nvda, _, _ := browseStep(t, b, press(k))
		return nvda
	}

	// Browse mode: the touch mode is browse mode; a 3-finger tap cycles.
	touch(action.NVDATouchThreeFingerTap, nil, "text mode")
	touch(action.NVDATouchThreeFingerTap, nil, "object mode")
	touch(action.NVDATouchThreeFingerTap, nil, "browse mode")

	// A flick down selects headings; a flick right lands on the first
	// heading as H does, again on the next, a flick left back as Shift+H.
	h1 := key("h")
	h2 := key("h")
	back := key("Shift+h")
	key("Control+Home")
	touch(action.NVDATouchFlickDown, nil, "headings")
	if got := touch(action.NVDATouchFlickRight, nil); len(got) == 0 || !reflect.DeepEqual(got, h1) || !slices.ContainsFunc(got, func(s string) bool { return strings.Contains(s, "Welcome") }) {
		t.Errorf("flick right: NVDA %q, want H's %q", got, h1)
	}
	if got := touch(action.NVDATouchFlickRight, nil); !reflect.DeepEqual(got, h2) {
		t.Errorf("flick right again: NVDA %q, want H's %q", got, h2)
	}
	if got := touch(action.NVDATouchFlickLeft, nil); !reflect.DeepEqual(got, back) {
		t.Errorf("flick left: NVDA %q, want Shift+H's %q", got, back)
	}
	touch(action.NVDATouchFlickUp, nil, "default")
	touch(action.NVDATouchFlickDown, nil, "headings")
	touch(action.NVDATouchFlickDown, nil, "tables")

	// NVDA 2026.3's gestures: a sequential flick bound in Gestures to
	// nextHeading runs it as H does; an unbound one does nothing.
	edgeTouch := func(g action.NVDATouchGestureName, edge action.NVDATouchEdge) ([]string, string) {
		t.Helper()
		nvda, vo, results := browseStep(t, b, action.Action{Type: action.TypeNVDATouch, Data: action.NVDATouch{Gesture: g, Edge: edge}})
		if len(vo) != 0 {
			t.Errorf("%s from %q: VoiceOver heard %q", g, edge, vo)
		}
		if len(results) != 1 {
			t.Fatalf("%s from %q: results %q", g, edge, results)
		}
		return nvda, results[0]
	}
	key("Control+Home")
	if got, res := edgeTouch(action.NVDATouchFlickRightThenLeft, ""); !reflect.DeepEqual(got, h1) || !strings.Contains(res, "nextHeading") {
		t.Errorf("bound flick right then left: NVDA %q (%q), want H's %q", got, res, h1)
	}
	if got, res := edgeTouch(action.NVDATouchFlickLeftThenRight, ""); len(got) != 0 || !strings.Contains(res, "binds nothing") {
		t.Errorf("unbound flick left then right: NVDA %q (%q), want nothing", got, res)
	}
	// Single letter navigation off: a character key goes to the page, but a
	// touch gesture is no character gesture, so it still runs nextHeading.
	key("NVDA+Shift+Space")
	key("Control+Home")
	if got, res := edgeTouch(action.NVDATouchFlickRightThenLeft, ""); !reflect.DeepEqual(got, h1) || !strings.Contains(res, "nextHeading") {
		t.Errorf("bound flick, single letter navigation off: NVDA %q (%q), want H's %q", got, res, h1)
	}
	key("NVDA+Shift+Space")
	// An edge gesture: with edge gestures off, the right edge's flick up is
	// the plain one (the previous element type); on, its binding (nextLink)
	// runs as K does.
	key("Control+Home")
	link := key("k")
	key("Control+Home")
	if got, res := edgeTouch(action.NVDATouchFlickUp, action.NVDATouchEdgeRight); !reflect.DeepEqual(got, []string{"headings"}) || !strings.Contains(res, "edge gestures are off") {
		t.Errorf("right edge flick up, edge gestures off: NVDA %q (%q), want the plain flick up's", got, res)
	}
	s = NVDASettings(b)
	s.EdgeGestures = true
	SetNVDASettings(b, &s)
	if got, res := edgeTouch(action.NVDATouchFlickUp, action.NVDATouchEdgeRight); !reflect.DeepEqual(got, link) || !strings.Contains(res, "nextLink") {
		t.Errorf("right edge flick up, edge gestures on: NVDA %q (%q), want K's %q", got, res, link)
	}
	// Another edge's flick up isn't bound, nor is the plain one's edge.
	if got, res := edgeTouch(action.NVDATouchFlickUp, action.NVDATouchEdgeLeft); len(got) != 0 || !strings.Contains(res, "binds nothing") {
		t.Errorf("left edge flick up: NVDA %q (%q), want nothing", got, res)
	}
	s.EdgeGestures = false
	SetNVDASettings(b, &s)
	touch(action.NVDATouchFlickDown, nil, "tables")

	// NVDA+Control+Alt+T: off, then on, a new handler in object mode.
	if nvda, vo, _ := browseStep(t, b, press("NVDA+Control+Alt+t")); !reflect.DeepEqual(nvda, []string{"Touch interaction disabled"}) || len(vo) != 0 {
		t.Errorf("NVDA+Control+Alt+T: NVDA %q, VoiceOver %q", nvda, vo)
	}
	if _, _, results := browseStep(t, b, nvdaTouch(action.NVDATouchThreeFingerTap, nil)); len(results) != 1 || !strings.Contains(results[0], "touch interaction is off") {
		t.Errorf("3 finger tap with touch off: %q", results)
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+Control+Alt+t")); !reflect.DeepEqual(nvda, []string{"Touch interaction enabled"}) {
		t.Errorf("NVDA+Control+Alt+T again: NVDA %q", nvda)
	}

	// Object mode: the flicks are object navigation's keys.
	touch(action.NVDATouchThreeFingerTap, nil, "browse mode")
	touch(action.NVDATouchThreeFingerTap, nil, "text mode")
	touch(action.NVDATouchThreeFingerTap, nil, "object mode")
	for _, c := range []struct {
		g, undo  action.NVDATouchGestureName
		k, kUndo string
	}{
		{action.NVDATouchTwoFingerFlickRight, action.NVDATouchTwoFingerFlickLeft, "NVDA+Numpad6", "NVDA+Numpad4"},
		{action.NVDATouchFlickUp, action.NVDATouchFlickDown, "NVDA+Numpad8", "NVDA+Numpad2"},
	} {
		want, wantUndo := key(c.k), key(c.kUndo)
		if len(want) == 0 {
			t.Errorf("%s said nothing", c.k)
		}
		if got := touch(c.g, nil); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: NVDA %q, want %s's %q", c.g, got, c.k, want)
		}
		if got := touch(c.undo, nil); !reflect.DeepEqual(got, wantUndo) {
			t.Errorf("%s: NVDA %q, want %s's %q", c.undo, got, c.kUndo, wantUndo)
		}
	}

	// A tap on the heading reads it; on the button, then a double tap,
	// presses it.
	at := func(sel string) *action.Point {
		t.Helper()
		v, err := b.active.Evaluate(`(s) => { const r = document.querySelector(s).getBoundingClientRect(); return [r.left + r.width / 2, r.top + r.height / 2]; }`, sel)
		xy, ok := v.([]any)
		if err != nil || !ok || len(xy) != 2 {
			t.Fatalf("%s: %v %v", sel, v, err)
		}
		num := func(x any) float64 {
			switch n := x.(type) {
			case float64:
				return n
			case int:
				return float64(n)
			}
			return 0
		}
		return &action.Point{X: num(xy[0]), Y: num(xy[1])}
	}
	if got := touch(action.NVDATouchTap, at("h1")); !slices.ContainsFunc(got, func(s string) bool { return strings.Contains(s, "Welcome") }) {
		t.Errorf("tap on the heading: NVDA %q", got)
	}
	if got := touch(action.NVDATouchTap, at("#go")); !slices.ContainsFunc(got, func(s string) bool { return strings.Contains(s, "Go") }) {
		t.Errorf("tap on the button: NVDA %q", got)
	}
	if nvda, _, results := browseStep(t, b, nvdaTouch(action.NVDATouchDoubleTap, nil)); len(results) != 1 {
		t.Errorf("double tap: NVDA %q, results %q", nvda, results)
	}
	if v, err := b.active.Evaluate(`() => document.getElementById('out').textContent`); err != nil || v != "Pressed" {
		t.Errorf("double tap on the button: the page has %v (%v), want it pressed", v, err)
	}
	if v, err := b.active.Evaluate(`() => window.keys.join(",")`); err != nil || v != "" {
		t.Errorf("the page got %v (%v), want no key", v, err)
	}
}
