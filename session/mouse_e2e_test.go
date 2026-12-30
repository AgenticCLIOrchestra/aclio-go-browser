package session

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

func hover(sel string) action.Action {
	return action.Action{Type: action.TypeHover, Data: action.Hover{Target: action.Target{Selector: &sel}}}
}

func hoverAt(x, y float64) action.Action {
	return action.Action{Type: action.TypeHover, Data: action.Hover{Target: action.Target{Point: &action.Point{X: x, Y: y}}}}
}

// mouseTextUnit: hovering speaks that unit of the text under the pointer,
// a word ("Read", then "the"), a character ("R"), not the paragraph.
func TestE2EMouseTextUnit(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/doc")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	at := func(from, to int) action.Action {
		v, err := b.active.Evaluate(fmt.Sprintf(`() => { const t = document.querySelector('p').firstChild; const r = document.createRange(); r.setStart(t, %d); r.setEnd(t, %d); const b = r.getBoundingClientRect(); return [b.x + b.width / 2, b.y + b.height / 2]; }`, from, to))
		if err != nil {
			t.Fatal(err)
		}
		pt := v.([]any)
		return hoverAt(toFloat(pt[0]), toFloat(pt[1]))
	}
	set := preset.NVDADefaults()
	set.MouseTextUnit = preset.NVDAMouseWord
	SetNVDASettings(b, &set)
	for _, s := range []struct {
		do   action.Action
		want []string
	}{
		{at(0, 4), []string{"Read"}},
		{at(5, 8), []string{"the"}},
		{at(5, 8), nil}, // the same word
	} {
		if nvda, _, _ := browseStep(t, b, s.do); len(nvda)+len(s.want) > 0 && !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("word: NVDA %q, want %q", nvda, s.want)
		}
	}
	set.MouseTextUnit = preset.NVDAMouseCharacter
	SetNVDASettings(b, &set)
	if nvda, _, _ := browseStep(t, b, at(0, 1)); !reflect.DeepEqual(nvda, []string{"R"}) {
		t.Errorf("character: NVDA %q", nvda)
	}
}

// followMouse: the review cursor follows the pointer, to the character
// under it; off (the default), it stays.
func TestE2EFollowMouse(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/doc")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	at := func(from, to int) action.Action {
		v, err := b.active.Evaluate(fmt.Sprintf(`() => { const t = document.querySelector('p').firstChild; const r = document.createRange(); r.setStart(t, %d); r.setEnd(t, %d); const b = r.getBoundingClientRect(); return [b.x + b.width / 2, b.y + b.height / 2]; }`, from, to))
		if err != nil {
			t.Fatal(err)
		}
		pt := v.([]any)
		return hoverAt(toFloat(pt[0]), toFloat(pt[1]))
	}
	browseStep(t, b, at(2, 3)) // the "a" of "Read"
	if nvda, _, _ := browseStep(t, b, press("Numpad2")); reflect.DeepEqual(nvda, []string{"a"}) {
		t.Errorf("followMouse off: the review cursor moved to the pointer")
	}
	set := preset.NVDADefaults()
	set.FollowMouse = true
	SetNVDASettings(b, &set)
	browseStep(t, b, at(0, 1), at(2, 3))
	if nvda, _, _ := browseStep(t, b, press("Numpad2")); !reflect.DeepEqual(nvda, []string{"a"}) {
		t.Errorf("followMouse on, Numpad2: NVDA %q, want the a under the pointer", nvda)
	}
}

// With mouse tracking on (NVDA's default), hovering speaks the text under
// the pointer, cut at the objects inside its object ("Read the" before the
// link, "terms" on it), only when that chunk changes; NVDA+M turns it off.
// Numpad Slash clicks where the pointer is ("Left click"); Shift+Numpad
// Slash holds the button down and lets it go.
func TestE2EMouseTracking(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/doc")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	// The middle of "Read" in "Read the terms first.".
	v, err := b.active.Evaluate(`() => { const t = document.querySelector('p').firstChild; const r = document.createRange(); r.setStart(t, 0); r.setEnd(t, 4); const b = r.getBoundingClientRect(); return [b.x + b.width / 2, b.y + b.height / 2]; }`)
	if err != nil {
		t.Fatal(err)
	}
	pt := v.([]any)
	x, y := toFloat(pt[0]), toFloat(pt[1])
	steps := []struct {
		do   action.Action
		want []string
	}{
		{hover("h1"), []string{"Welcome"}},
		{hoverAt(x, y), []string{"Read the"}},
		{hover("a"), []string{"terms"}},
		{hover("h2"), []string{"Search"}},
		{hover("h2"), nil}, // the same chunk: nothing
		{hover("#go"), []string{"Go"}},
	}
	for _, s := range steps {
		if nvda, _, _ := browseStep(t, b, s.do); len(nvda)+len(s.want) > 0 && !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("%+v: NVDA %q, want %q", s.do.Data, nvda, s.want)
		}
	}
	// Numpad Slash: a left click where the pointer is (on Go).
	if nvda, _, _ := browseStep(t, b, press("NumpadDivide")); len(nvda) == 0 || nvda[0] != "Left click" {
		t.Errorf("NumpadDivide: NVDA %q", nvda)
	}
	if out, _ := b.active.Evaluate(`() => document.getElementById('out').textContent`); !strings.HasPrefix(out.(string), "Searched") {
		t.Errorf("the click didn't reach Go: %q", out)
	}
	if nvda, _, _ := browseStep(t, b, press("Shift+NumpadDivide")); !reflect.DeepEqual(nvda, []string{"Left mouse button lock"}) {
		t.Errorf("Shift+NumpadDivide: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("Shift+NumpadDivide")); !reflect.DeepEqual(nvda, []string{"Left mouse button unlock"}) {
		t.Errorf("Shift+NumpadDivide again: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+m")); !reflect.DeepEqual(nvda, []string{"Mouse tracking off"}) {
		t.Errorf("NVDA+M: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, hover("h1")); len(nvda) != 0 {
		t.Errorf("tracking off: NVDA %q", nvda)
	}

	// Mouse audio coordinates (audioCoordinatesOnMouseMove): a beep before
	// the speech, in every speech mode, never cut off; nothing with tracking
	// off (internal_mouseEvent drops the move) or asleep.
	set := NVDASettings(b)
	set.AudioCoordinatesOnMouseMove = true
	SetNVDASettings(b, &set)
	if nvda, _, _ := browseStep(t, b, hover("#go")); len(nvda) != 0 {
		t.Errorf("audio coordinates with tracking off: NVDA %q", nvda)
	}
	browseStep(t, b, press("NVDA+m"))
	set.MouseTracking = true
	beep := audioCoordinatesAt(t, b, "h1", 1)
	Perform(b, []action.Action{hover("h1")})
	time.Sleep(200 * time.Millisecond)
	said := TakeAnnouncements(b)
	if got, want := preset.NVDASaid(said), []string{beep, "Welcome"}; !reflect.DeepEqual(got, want) {
		t.Errorf("audio coordinates on h1: NVDA %q, want %q", got, want)
	}
	if len(said) > 0 && said[0].NVDACutOff {
		t.Error("the speech after the beep cut it off")
	}
	if nvda, _, _ := browseStep(t, b, hover("h2")); !reflect.DeepEqual(nvda, []string{audioCoordinatesAt(t, b, "h2", 1), "Search"}) {
		t.Errorf("audio coordinates on h2: NVDA %q", nvda)
	}
	// The same chunk: the beep alone.
	if nvda, _, _ := browseStep(t, b, hover("h2")); !reflect.DeepEqual(nvda, []string{audioCoordinatesAt(t, b, "h2", 1)}) {
		t.Errorf("audio coordinates on h2 again: NVDA %q", nvda)
	}
	// With speech off the beep still plays (tones.beep isn't speech).
	browseStep(t, b, press("NVDA+s"), press("NVDA+s")) // on-demand, off
	if NVDASpeechMode(b) != preset.NVDASpeechOff {
		t.Fatalf("speech mode %q, want off", NVDASpeechMode(b))
	}
	if nvda, _, _ := browseStep(t, b, hover("h1")); !reflect.DeepEqual(nvda, []string{beep}) {
		t.Errorf("audio coordinates with speech off: NVDA %q, want %q", nvda, beep)
	}
	for i := 0; i < 4 && NVDASpeechMode(b) != preset.NVDASpeechTalk; i++ {
		browseStep(t, b, press("NVDA+s"))
	}
	// Brightness: the volume follows the grey of the pixel 3 up and left of
	// the pointer, a tenth on black.
	set.AudioCoordinatesDetectBrightness = true
	SetNVDASettings(b, &set)
	if _, err := b.active.Evaluate(`() => document.body.insertAdjacentHTML('beforeend', '<div id="dark" style="position:fixed;left:20px;top:150px;width:100px;height:100px;background:#000"></div>')`); err != nil {
		t.Fatal(err)
	}
	if nvda, _, _ := browseStep(t, b, hover("#dark")); len(nvda) == 0 || nvda[0] != audioCoordinatesAt(t, b, "#dark", 0.1) {
		t.Errorf("audio coordinates on black: NVDA %q, want %q first", nvda, audioCoordinatesAt(t, b, "#dark", 0.1))
	}
	// Taking the pixel leaves the page's screen as Playwright emulates it.
	if v, err := b.active.Evaluate(`() => [screen.width, screen.height].join('x')`); err != nil || v != "1280x720" {
		t.Errorf("after the brightness capture the screen is %v (%v), want 1280x720", v, err)
	}
	// Asleep, nothing.
	browseStep(t, b, nvdaMode(action.NVDAModeSleep))
	if nvda, _, _ := browseStep(t, b, hover("h1")); len(nvda) != 0 {
		t.Errorf("audio coordinates asleep: NVDA %q", nvda)
	}
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	// Off again: the speech alone.
	set.AudioCoordinatesOnMouseMove = false
	SetNVDASettings(b, &set)
	if nvda, _, _ := browseStep(t, b, hover("h2")); !reflect.DeepEqual(nvda, []string{"Search"}) {
		t.Errorf("audio coordinates off: NVDA %q", nvda)
	}

	// With reportObjectRoleOnMouseEnter, an object the pointer enters is
	// spoken with OutputReason.MOUSE: no "not selected" for a cell that can
	// take focus, "selected" kept on its table's only selected cell (the
	// rule dropping it is focus's alone), "not checked" still. VoiceOver's
	// words for the same hovers are as before.
	set.ReportObjectRoleOnMouseEnter = true
	SetNVDASettings(b, &set)
	if _, err := b.active.Evaluate(`() => document.body.insertAdjacentHTML('beforeend', '<div role="grid" aria-label="People"><div role="row">'
		+ '<div role="gridcell" id="mc" tabindex="-1" aria-selected="false">Cy</div><div role="gridcell" id="ms" tabindex="-1" aria-selected="true">Di</div></div></div>'
		+ '<div role="checkbox" id="mb" tabindex="0" aria-checked="false">Agree</div>')`); err != nil {
		t.Fatal(err)
	}
	time.Sleep(300 * time.Millisecond)
	TakeAnnouncements(b)
	for _, s := range []struct {
		sel      string
		nvda, vo []string
	}{
		{"#mc", []string{"cell", "Cy"}, []string{"Cy", "column 1 of 2"}},
		{"#ms", []string{"cell", "selected", "Di"}, []string{"Di", "selected", "column 2 of 2"}},
		{"#mb", []string{"check box", "not checked", "Agree"}, []string{"Agree", "unchecked", "checkbox"}},
	} {
		nvda, vo, _ := browseStep(t, b, hover(s.sel))
		if !reflect.DeepEqual(nvda, s.nvda) {
			t.Errorf("hover %s, role on mouse enter: NVDA %q, want %q", s.sel, nvda, s.nvda)
		}
		if !reflect.DeepEqual(vo, s.vo) {
			t.Errorf("hover %s: VoiceOver %q, want %q", s.sel, vo, s.vo)
		}
	}
}

// audioCoordinatesAt is NVDA's beep for the pointer at the middle of sel
// with brightness at volume (mouseHandler.playAudioCoordinates).
func audioCoordinatesAt(t *testing.T, b *Browser, sel string, volume float64) string {
	t.Helper()
	v, err := b.active.Evaluate(`(sel) => { const r = document.querySelector(sel).getBoundingClientRect(); return [r.x + r.width / 2, r.y + r.height / 2]; }`, sel)
	if err != nil {
		t.Fatal(err)
	}
	pt := v.([]any)
	return audioCoordinatesAtPoint(t, b, toFloat(pt[0]), toFloat(pt[1]), volume)
}

// audioCoordinatesAtPoint is NVDA's beep for the pointer at (x, y), the
// viewport's CSS pixels, with brightness at volume: the point in screen
// pixels, kept on the screen; its pitch from 220 Hz at the bottom to 880 Hz
// at the top; 85 between left and right by its place across.
func audioCoordinatesAtPoint(t *testing.T, b *Browser, x, y, volume float64) string {
	t.Helper()
	v, err := b.active.Evaluate(`([x, y, volume]) => {
	  const dpr = window.devicePixelRatio || 1;
	  const fx = Math.max(0, (outerWidth - innerWidth) / 2), fy = Math.max(0, outerHeight - innerHeight - fx);
	  const W = screen.width * dpr, H = screen.height * dpr;
	  const sx = Math.floor(Math.min(Math.max((screenX + fx) * dpr + x * dpr, 0), W));
	  const sy = Math.floor(Math.min(Math.max((screenY + fy) * dpr + y * dpr, 0), H));
	  return [220 + (880 - 220) * ((H - sy) / H), Math.trunc(85 * ((W - sx) / W) * volume), Math.trunc(85 * (sx / W) * volume)];

	}`, []any{x, y, volume})
	if err != nil {
		t.Fatal(err)
	}
	g := v.([]any)
	return fmt.Sprintf("(sound: audio coordinates %.0f Hz, left %d, right %d)", toFloat(g[0]), int(toFloat(g[1])), int(toFloat(g[2])))
}

// NVDA+Numpad Star makes the object under the pointer the navigator object
// and speaks it; NVDA+Numpad Slash moves the pointer to the review
// position, which mouse tracking hears. With reportObjectRoleOnMouseEnter
// on, an object the pointer enters says its role and states first (no
// name, no level), then its text under the pointer.
func TestE2EMouseNavigator(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/doc")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	steps := []struct {
		do   action.Action
		want []string
	}{
		{hover("h1"), []string{"Welcome"}},
		{press("NVDA+NumpadMultiply"), []string{"Move navigator object to mouse", "Welcome", "heading", "level 1"}},
		{press("NVDA+Numpad6"), []string{"Read the"}},
		{press("NVDA+NumpadDivide"), []string{"Read the"}},
		{press("NVDA+Numpad6"), []string{"terms", "link"}},
		// NVDA+Numpad5 asks for it (OutputReason.QUERY): linked, but not
		// focused, as the link isn't the focus.
		{press("NVDA+Numpad5"), []string{"terms", "link", "linked"}},
		{press("NVDA+NumpadDivide"), []string{"terms"}},
	}
	for _, s := range steps {
		if nvda, _, _ := browseStep(t, b, s.do); !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("%v %+v: NVDA %q, want %q", s.do.Type, s.do.Data, nvda, s.want)
		}
	}
	set := NVDASettings(b)
	set.ReportObjectRoleOnMouseEnter = true
	SetNVDASettings(b, &set)
	for _, s := range []struct {
		sel  string
		want []string
	}{
		{"h2", []string{"heading", "Search"}},
		{"#go", []string{"button", "Go"}},
		{"#q", []string{"edit"}},
	} {
		if nvda, _, _ := browseStep(t, b, hover(s.sel)); !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("hover %s: NVDA %q, want %q", s.sel, nvda, s.want)
		}
	}
	// Mouse audio coordinates: NVDA+Numpad Slash beeps at the review
	// position's top left before the mouse speech, and even with mouse
	// tracking off (the script runs executeMouseMoveEvent itself); NVDA+Numpad
	// Star and the clicks don't move the pointer, so they don't beep.
	set.ReportObjectRoleOnMouseEnter = false
	set.AudioCoordinatesOnMouseMove = true
	SetNVDASettings(b, &set)
	browseStep(t, b, press("Control+Home"))
	v, err := b.active.Evaluate(`() => { const r = document.querySelector('h1').getBoundingClientRect(); return [r.left + 1, r.top + 1]; }`)
	if err != nil {
		t.Fatal(err)
	}
	pt := v.([]any)
	beep := audioCoordinatesAtPoint(t, b, toFloat(pt[0]), toFloat(pt[1]), 1)
	if nvda, _, _ := browseStep(t, b, press("NVDA+NumpadDivide")); len(nvda) == 0 || nvda[0] != beep {
		t.Errorf("NVDA+NumpadDivide with audio coordinates: NVDA %q, want %q first", nvda, beep)
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+NumpadMultiply")); len(nvda) == 0 || strings.HasPrefix(nvda[0], audioCoordinatesSound) {
		t.Errorf("NVDA+NumpadMultiply with audio coordinates: NVDA %q, want no beep", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+m")); !reflect.DeepEqual(nvda, []string{"Mouse tracking off"}) {
		t.Errorf("NVDA+M: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+NumpadDivide")); len(nvda) == 0 || nvda[0] != beep {
		t.Errorf("NVDA+NumpadDivide with tracking off: NVDA %q, want %q first", nvda, beep)
	}
	if nvda, _, _ := browseStep(t, b, hover("h2")); len(nvda) != 0 {
		t.Errorf("hover with tracking off: NVDA %q, want nothing", nvda)
	}
}

// reportMouseShapeChanges: with it on, a pointer move onto another shape
// (the CSS cursor Chrome shows there) says "<name> cursor" after the mouse
// tracking speech, the name the Windows cursor object's ("Edit" for the
// I-beam over text, "Unknown" for the hand over a link, "Normal" for the
// arrow); the same shape again says nothing. Off (the default), nothing.
// It is said with mouse tracking off and asleep (nothing on NVDA's path
// checks them), not in on-demand speech mode (a timer's ui.message), as a
// beep in beeps mode. VoiceOver says none of it.
func TestE2EMouseShapeChanges(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/doc")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	// The middle of "Read" in "Read the terms first.".
	v, err := b.active.Evaluate(`() => { const t = document.querySelector('p').firstChild; const r = document.createRange(); r.setStart(t, 0); r.setEnd(t, 4); const b = r.getBoundingClientRect(); return [b.x + b.width / 2, b.y + b.height / 2]; }`)
	if err != nil {
		t.Fatal(err)
	}
	pt := v.([]any)
	text := hoverAt(toFloat(pt[0]), toFloat(pt[1]))
	type step struct {
		name string
		do   action.Action
		want []string
	}
	run := func(steps []step) {
		t.Helper()
		for _, s := range steps {
			nvda, vo, _ := browseStep(t, b, s.do)
			if len(nvda)+len(s.want) > 0 && !reflect.DeepEqual(nvda, s.want) {
				t.Errorf("%s: NVDA %q, want %q", s.name, nvda, s.want)
			}
			for _, l := range vo {
				if strings.HasSuffix(l, " cursor") {
					t.Errorf("%s: VoiceOver says %q", s.name, l)
				}
			}
		}
	}
	// Off, the default: the mouse tracking speech alone.
	run([]step{
		{"off, text", text, []string{"Read the"}},
		{"off, link", hover("a"), []string{"terms"}},
	})
	set := NVDASettings(b)
	set.ReportMouseShapeChanges = true
	SetNVDASettings(b, &set)
	run([]step{
		// The link's hand was heard with the setting off (curMouseShape):
		// the same shape again says nothing.
		{"on, the link again", hover("a"), nil},
		// The middle of the heading's line, past its text: the arrow.
		{"heading", hover("h2"), []string{"Search", "Normal cursor"}},
		{"text", text, []string{"Read the", "Edit cursor"}},
		{"text to link", hover("a"), []string{"terms", "Unknown cursor"}},
		{"link again", hover("a"), nil},
		{"field", hover("#q"), []string{"Edit cursor"}},
	})
	// Vertical text is Chrome's own vertical-text cursor ("Unknown"), and
	// cursor: none loads no cursor: nothing is said, the last shape stays.
	if _, err := b.active.Evaluate(`() => { const d = document.createElement('div'); d.innerHTML = '<p id="vt" style="writing-mode:vertical-rl;position:fixed;left:0;top:0;margin:0">Vertical words</p><p id="nc" style="cursor:none;position:fixed;right:0;top:0;margin:0">Hidden pointer</p>'; document.body.appendChild(d); }`); err != nil {
		t.Fatal(err)
	}
	cursors := func(do action.Action) []string {
		nvda, _, _ := browseStep(t, b, do)
		var out []string
		for _, l := range nvda {
			if strings.HasSuffix(l, " cursor") {
				out = append(out, l)
			}
		}
		return out
	}
	if got := cursors(hover("#vt")); !reflect.DeepEqual(got, []string{"Unknown cursor"}) {
		t.Errorf("vertical text: cursor lines %q, want Unknown cursor", got)
	}
	if got := cursors(hover("#nc")); len(got) != 0 {
		t.Errorf("cursor: none: cursor lines %q, want none", got)
	}
	run([]step{{"field again", hover("#q"), []string{"Edit cursor"}}})
	// Mouse tracking off, then asleep: the shape still.
	browseStep(t, b, press("NVDA+m"))
	run([]step{{"tracking off", hover("a"), []string{"Unknown cursor"}}})
	browseStep(t, b, press("NVDA+m"), nvdaMode(action.NVDAModeSleep))
	run([]step{{"asleep", text, []string{"Edit cursor"}}})
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	// On-demand speech mode drops it; beeps mode beeps.
	browseStep(t, b, press("NVDA+s"))
	if NVDASpeechMode(b) != preset.NVDASpeechOnDemand {
		t.Fatalf("speech mode %q, want on-demand", NVDASpeechMode(b))
	}
	run([]step{{"on-demand", hover("a"), nil}})
	browseStep(t, b, press("NVDA+s"), press("NVDA+s"))
	if NVDASpeechMode(b) != preset.NVDASpeechBeeps {
		t.Fatalf("speech mode %q, want beeps", NVDASpeechMode(b))
	}
	run([]step{{"beeps", hover("h2"), []string{"(beep)", "(beep)"}}}) // "Search", then the shape
}

func toFloat(v any) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case int:
		return float64(n)
	}
	return 0
}
