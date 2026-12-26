package session

import (
	"reflect"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// NVDA+Shift+Space turns single letter navigation off: character keys
// (letters, punctuation, Space) then reach the page, while the other
// browse mode keys stay NVDA's; on again, letters jump. A new page starts
// with it on.
func TestE2ESingleLetterNavigation(t *testing.T) {
	e2e(t)
	srv := liveServer(t)
	b := openAnnouncing(t, srv, "/doc")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	keys := func() []string {
		t.Helper()
		v, err := b.active.Evaluate(`() => window.keys.splice(0)`)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, k := range v.([]any) {
			out = append(out, k.(string))
		}
		return out
	}
	keys()
	if nvda, _, _ := browseStep(t, b, press("NVDA+Shift+Space")); !reflect.DeepEqual(nvda, []string{"Single letter navigation off"}) {
		t.Errorf("NVDA+Shift+Space: NVDA %q", nvda)
	}
	if got := NVDAMode(b); got != action.NVDAModeBrowse {
		t.Errorf("mode = %q, want browse still", got)
	}
	keys()
	// z has no command: with letters off it reaches the page, unbeeped
	// (getAlternativeScript returns None before trapping).
	for _, k := range []string{"h", "Shift+H", ",", "Space", "z"} {
		if nvda, _, results := browseStep(t, b, press(k)); len(nvda) != 0 || len(results) != 0 {
			t.Errorf("%q with letters off: NVDA %q, results %q", k, nvda, results)
		}
	}
	if got, want := keys(), []string{"h", "Shift", "H", ",", " ", "z"}; !reflect.DeepEqual(got, want) {
		t.Errorf("the page got %q, want %q", got, want)
	}
	// NVDA hears what reaches the page (event_typedCharacter, which browse
	// mode doesn't handle): Caps Lock's lowercase beep whatever the echo,
	// and with "Always" the characters on the (read-only) document.
	browseStep(t, b, press("CapsLock"))
	if nvda, _, _ := browseStep(t, b, press("Shift+a")); !reflect.DeepEqual(nvda, []string{lowercaseCapsBeep}) {
		t.Errorf("Shift+a with Caps Lock, letters off: NVDA %q", nvda)
	}
	browseStep(t, b, press("CapsLock"))
	if nvda, _, _ := browseStep(t, b, press("NVDA+2")); !reflect.DeepEqual(nvda, []string{"Speak typed characters Always"}) {
		t.Fatalf("NVDA+2: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, action.Action{Type: action.TypeType, Data: action.Typing{Text: "ab"}}); !reflect.DeepEqual(nvda, []string{"a", "b"}) {
		t.Errorf("typing ab with letters off, echo always: NVDA %q", nvda)
	}
	browseStep(t, b, press("NVDA+2"), press("NVDA+2")) // back to "Only in edit controls"
	if got, want := keys(), []string{"CapsLock", "a", "CapsLock", "a", "b"}; !reflect.DeepEqual(got, want) {
		t.Errorf("the page got %q, want %q", got, want)
	}
	if nvda, _, _ := browseStep(t, b, press("ArrowDown")); len(nvda) == 0 {
		t.Error("ArrowDown didn't read a line with letters off")
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+Shift+Space")); !reflect.DeepEqual(nvda, []string{"Single letter navigation on"}) {
		t.Errorf("NVDA+Shift+Space again: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("h")); !reflect.DeepEqual(nvda, []string{"Search", "heading", "level 2"}) {
		t.Errorf("h with letters on: NVDA %q", nvda)
	}

	// Off again, then a new page: on.
	browseStep(t, b, press("NVDA+Shift+Space"))
	browseStep(t, b, goTo(srv.URL+"/doc"), press("Control+Home"))
	if nvda, _, _ := browseStep(t, b, press("h")); !reflect.DeepEqual(nvda, []string{"Search", "heading", "level 2"}) {
		t.Errorf("h on a new page: NVDA %q", nvda)
	}
}

// X and B find a switch (Chrome's IA2_ROLE_TOGGLE_BUTTON, an ARIA switch to
// gecko_ia2's checkBox search); F finds gecko_ia2's form fields in Chrome's
// buffer: a tab and a contenteditable editor too, not a slider, a check or
// radio menu item, a spin button that isn't editable or a read-only check
// box (a read-only text field still), and a number input as its editable
// spin button.
func TestE2EQuickNavFormFieldRoles(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<p>Start</p>'
		+ '<div role="tablist" aria-label="Views"><div role="tab" aria-selected="true">Grid</div></div>'
		+ '<div role="slider" aria-label="Volume" aria-valuenow="5" tabindex="0"></div>'
		+ '<div role="spinbutton" aria-label="Count" aria-valuenow="2" tabindex="0"></div>'
		+ '<div role="checkbox" aria-checked="false" aria-readonly="true" tabindex="0">Locked</div>'
		+ '<div role="menu" aria-label="View"><div role="menuitemcheckbox" aria-checked="false">Ruler</div>'
		+ '<div role="menuitemradio" aria-checked="true">Large</div></div>'
		+ '<div role="switch" aria-checked="false" tabindex="0">Dark</div>'
		+ '<div contenteditable="true" aria-label="Notes"><p>Hello</p></div>'
		+ '<input type="number" aria-label="Age" value="3">'
		+ '<input readonly aria-label="Code" value="x1">'
		+ '<p>End</p>'`))
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	walk := func(key string) [][]string {
		t.Helper()
		browseStep(t, b, press("Control+Home"))
		var got [][]string
		for i := 0; i < 10; i++ {
			nvda, _, _ := browseStep(t, b, press(key))
			got = append(got, nvda)
			if len(nvda) == 1 && strings.HasPrefix(nvda[0], "no next") {
				break
			}
		}
		return got
	}
	first := func(got [][]string) []string {
		var out []string
		for _, s := range got {
			if len(s) > 0 {
				out = append(out, s[0])
			}
		}
		return out
	}
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"x", []string{"Locked", "Dark", "no next check box"}}, // checkBox has no read-only rule
		{"b", []string{"Dark", "no next button"}},
		{"f", []string{"Grid", "Dark", "Notes", "Age", "Code", "no next form field"}},
	} {
		got := walk(c.key)
		if f := first(got); !reflect.DeepEqual(f, c.want) {
			t.Errorf("%s: %q, want first words %q", c.key, got, c.want)
		}
	}
}

// G finds a graphic (gecko_ia2's ROLE_SYSTEM_GRAPHIC), not an image with a
// map, whose role in Chrome's buffer is IA2_ROLE_IMAGE_MAP: layout to NVDA,
// its area links read alone, by line. A progress bar with no value reads as
// a busy indicator, its value a blank.
func TestE2EQuickNavGraphicImageMap(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<p>Start</p>'
		+ '<img alt="Floor plan" usemap="#m" width="100" height="100" src="data:image/gif;base64,R0lGODlhAQABAIAAAAAAAP///yH5BAEAAAAALAAAAAABAAEAAAIBRAA7">'
		+ '<map name="m"><area shape="rect" coords="0,0,50,50" href="#k" alt="Kitchen"></map>'
		+ '<p><img alt="Logo" width="10" height="10" src="data:image/gif;base64,R0lGODlhAQABAIAAAAAAAP///yH5BAEAAAAALAAAAAABAAEAAAIBRAA7"></p>'
		+ '<div role="img" aria-label="Chart"><span>bar</span></div>'
		+ '<div role="progressbar" aria-label="Loading"></div>'
		+ '<p>End</p>'`))
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	for _, want := range [][]string{{"Logo", "graphic"}, {"Chart", "graphic"}, {"no next graphic"}} {
		if nvda, _, _ := browseStep(t, b, press("g")); !reflect.DeepEqual(nvda, want) {
			t.Errorf("g: NVDA %q, want %q", nvda, want)
		}
	}
	browseStep(t, b, press("Control+Home"))
	for _, want := range [][]string{{"same page", "link", "Kitchen"}, {"graphic", "Logo"}, {"graphic", "Chart"}, {"Loading", "busy indicator"}, {"End"}} {
		if nvda, _, _ := browseStep(t, b, press("ArrowDown")); !reflect.DeepEqual(nvda, want) {
			t.Errorf("ArrowDown: NVDA %q, want %q", nvda, want)
		}
	}
}

// A graphics-symbol is Chromium's ROLE_SYSTEM_GRAPHIC on Windows
// (MSAARole's kGraphicsSymbol), a graphic in NVDA's buffer: G and Shift+G
// find it, its name read as its content by line, as an image's is.
func TestE2EQuickNavGraphicsSymbol(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<p>Start</p>'
		+ '<p><svg role="graphics-symbol" aria-label="Star" width="10" height="10"><path d="M0 0h10v10z"/></svg></p>'
		+ '<p>End</p>'`))
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"g", []string{"Star", "graphic"}},
		{"g", []string{"no next graphic"}},
		{"Control+Home", []string{"Start"}},
		{"ArrowDown", []string{"graphic", "Star"}},
		{"ArrowDown", []string{"End"}},
		{"Shift+g", []string{"Star", "graphic"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(c.key)); !reflect.DeepEqual(nvda, c.want) {
			t.Errorf("%s: NVDA %q, want %q", c.key, nvda, c.want)
		}
	}
}

// A named <canvas> without fallback content is a graphic in NVDA's buffer
// (Chromium's ROLE_SYSTEM_GRAPHIC: IA2_ROLE_CANVAS only with fallback
// content), read by line and found by G as an image is, and a graphic of
// its own inside a link; focused, it is a "graphic". A canvas with fallback
// content, white space alone among it, is a canvas: layout, its content
// read.
func TestE2EQuickNavGraphicCanvas(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<p>Start</p>'
		+ '<div><canvas aria-label="Chart" width="50" height="50" tabindex="0"></canvas></div>'
		+ '<div><canvas aria-label="Sales" width="50" height="50"><p>Fallback text</p></canvas></div>'
		+ '<div><canvas aria-label="Blank" width="50" height="50"> </canvas></div>'
		+ '<p><a href="#x"><canvas aria-label="Pie" width="10" height="10"></canvas> Pie chart</a></p>'
		+ '<p>End</p>'`))
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	for _, want := range [][]string{{"graphic", "Chart"}, {"Fallback text"}, {"same page", "link", "graphic", "Pie", "Pie chart"}, {"End"}} {
		if nvda, _, _ := browseStep(t, b, press("ArrowDown")); !reflect.DeepEqual(nvda, want) {
			t.Errorf("ArrowDown: NVDA %q, want %q", nvda, want)
		}
	}
	browseStep(t, b, press("Control+Home"))
	if nvda, _, _ := browseStep(t, b, press("g")); !reflect.DeepEqual(nvda, []string{"Chart", "graphic"}) {
		t.Errorf("g: NVDA %q, want \"Chart\", \"graphic\"", nvda)
	}
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	if err := b.active.Focus("canvas"); err != nil {
		t.Fatal(err)
	}
	if nvda, _, _ := browseStep(t, b); !reflect.DeepEqual(nvda, []string{"Chart", "graphic"}) {
		t.Errorf("focus: NVDA %q, want \"Chart\", \"graphic\"", nvda)
	}
}

// A <dl> (Chromium's DescriptionList, ROLE_SYSTEM_LIST on Windows, with no
// ARIA role) is a list to NVDA's buffer: L and Shift+L find it, entering it
// says "list with 4 items" (its <dt> and <dd>, _childcontrolcount), leaving
// it "out of list". A plain <div> around a pair is ignored by Chromium, so
// not in the buffer: its <dt> and <dd> are the items.
func TestE2EQuickNavDescriptionList(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<p>Start</p>'
		+ '<dl><dt>Apple</dt><dd>Red</dd><dt>Pear</dt><dd>Green</dd></dl>'
		+ '<p>Middle</p>'
		+ '<dl><div><dt>Plum</dt><dd>Purple</dd></div></dl>'
		+ '<dl><dt>A</dt><dd><img alt=pic></dd><dt>B</dt><dd></dd><dt>C</dt><dd><input aria-label=field></dd></dl>'
		+ '<dl><dt>N</dt><dd aria-label=named></dd><dt>D</dt><dd aria-description=desc></dd><dt>E</dt><dd></dd></dl>'
		+ '<p>End</p>'`))
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"l", []string{"list", "with 4 items", "Apple"}},
		{"l", []string{"list", "with 2 items", "Plum"}},
		{"l", []string{"list", "with 5 items", "A"}}, // the empty <dd> has no length
		{"l", []string{"list", "with 5 items", "N"}}, // named or described empty <dd>s count
		{"l", []string{"no next list"}},
		{"Shift+L", []string{"list", "with 5 items", "A"}},
		{"Shift+L", []string{"list", "with 2 items", "Plum"}},
		{"Shift+L", []string{"list", "with 4 items", "Apple"}},
		{"Shift+L", []string{"no previous list"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(c.key)); !reflect.DeepEqual(nvda, c.want) {
			t.Errorf("%s: NVDA %q, want %q", c.key, nvda, c.want)
		}
	}
	browseStep(t, b, press("Control+Home"))
	for _, want := range [][]string{{"list", "with 4 items", "Apple"}, {"Red"}, {"Pear"}, {"Green"}, {"out of list", "Middle"}} {
		if nvda, _, _ := browseStep(t, b, press("ArrowDown")); !reflect.DeepEqual(nvda, want) {
			t.Errorf("ArrowDown: NVDA %q, want %q", nvda, want)
		}
	}
}
