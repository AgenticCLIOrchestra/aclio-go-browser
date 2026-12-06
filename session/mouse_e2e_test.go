package session

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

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
