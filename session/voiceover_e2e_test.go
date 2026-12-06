package session

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// rotorPage is a page with headings of two levels, links and a form control.
const rotorPage = `<!doctype html><title>Rotor</title>
<nav aria-label="Site"><a href="#home">Home</a> <a href="/about">About</a></nav>
<main>
<h1>Welcome</h1>
<p>Intro text.</p>
<h2>Products</h2>
<p>See the <a href="#shop">shop</a> now.</p>
<h2>Prices</h2>
<label for="q">Query</label> <input id="q">
<h3>Details</h3>
<p>The end.</p>
</main>
<script>window.keys = []; document.addEventListener('keydown', (e) => window.keys.push(e.key), true);</script>`

func rotorServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(rotorPage))
	}))
	t.Cleanup(srv.Close)
	return srv
}

// pageKeys are the keys the page has had (its keydown log).
func pageKeys(t *testing.T, b *Browser) []any {
	t.Helper()
	keys, err := b.active.Evaluate(`window.keys`)
	if err != nil {
		t.Fatal(err)
	}
	out, _ := keys.([]any)
	return out
}

// VO+U opens the rotor on its first list, Headings; ArrowRight goes round
// the lists, saying each name, back to Headings; ArrowDown says the next
// heading; Return jumps there, moving VoiceOver's cursor (a heading takes
// no focus), which VO+Command+ArrowDown then goes on from. All of it is
// VoiceOver's: NVDA says nothing, and no key reaches the page.
func TestE2EVoiceOverRotor(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, rotorServer(t), "/")
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"VO+U", []string{"Headings", "Welcome heading level 1"}},
		{"ArrowRight", []string{"Links", "Home link"}},
		{"ArrowRight", []string{"Form Controls", "Query edit text"}},
		{"ArrowRight", []string{"Tables"}},
		{"ArrowRight", []string{"Landmarks", "Site navigation"}},
		{"ArrowRight", []string{"Web Spots", "Site navigation"}},
		{"ArrowRight", []string{"Headings", "Welcome heading level 1"}},
		{"ArrowDown", []string{"Products heading level 2"}},
		{"Enter", []string{"Products heading level 2"}},
		{"VO+Command+ArrowDown", []string{"Prices heading level 2"}},
		{"VO+Command+ArrowUp", []string{"Products heading level 2"}},
	} {
		nvda, vo, _ := browseStep(t, b, press(c.key))
		if !reflect.DeepEqual(vo, c.want) || len(nvda) != 0 {
			t.Errorf("%s: VoiceOver %q (NVDA %q), want %q", c.key, vo, nvda, c.want)
		}
	}
	a := b.announcer
	a.mu.Lock()
	cursor, open := a.vo.cursor, a.vo.menu != nil
	a.mu.Unlock()
	buf, err := voBuf(a)
	if err != nil {
		t.Fatal(err)
	}
	if n, ok := buf.byBackend[cursor]; !ok || buf.nodes[n].field.Role != "heading" || buf.nodes[n].field.Name != "Products" {
		t.Errorf("VoiceOver's cursor is on node %d, want the Products heading", cursor)
	}
	if open {
		t.Error("the rotor is still open after Return")
	}
	if keys := pageKeys(t, b); len(keys) != 0 {
		t.Errorf("the page got keys %v", keys)
	}
}

// In the Headings list, a digit narrows it to headings of that level, typed
// letters to the items containing them; Delete shows all items again;
// Escape leaves without moving.
func TestE2EVoiceOverRotorFilter(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, rotorServer(t), "/")
	for _, c := range []struct {
		do     action.Action
		want   []string
		result string
	}{
		{press("VO+U"), []string{"Headings", "Welcome heading level 1"}, "4 items"},
		{press("2"), []string{"Products heading level 2"}, "2 items"},
		{press("ArrowDown"), []string{"Prices heading level 2"}, "item 2 of 2"},
		{press("ArrowDown"), nil, "no item that way"},
		{press("Backspace"), []string{"Welcome heading level 1"}, "4 items"},
		{typeKeys("det"), []string{"Products heading level 2", "Details heading level 3"}, "1 item"}, // "d", then "de",
		{press("x"), nil, "no item matches"},
		{press("Delete"), []string{"Welcome heading level 1"}, "4 items"},
		{press("ArrowRight"), []string{"Links", "Home link"}, "3 items"},
		{typeKeys("sh"), []string{"shop link"}, "1 item"}, // "s" and "sh" both select it,
		{press("Escape"), nil, "closed without moving"},
	} {
		nvda, vo, results := browseStep(t, b, c.do)
		if !sameSpeech(vo, c.want) || len(nvda) != 0 || len(results) == 0 || !strings.Contains(results[len(results)-1], c.result) {
			t.Errorf("%v %+v: VoiceOver %q (NVDA %q), results %q; want %q, %q", c.do.Type, c.do.Data, vo, nvda, results, c.want, c.result)
		}
	}
	a := b.announcer
	a.mu.Lock()
	cursor := a.vo.cursor
	a.mu.Unlock()
	if cursor != 0 {
		t.Errorf("Escape moved VoiceOver's cursor to %d", cursor)
	}
	if keys := pageKeys(t, b); len(keys) != 0 {
		t.Errorf("the page got keys %v", keys)
	}
	// Closed, keys reach the page again.
	do(t, b, press("x"))
	if keys := pageKeys(t, b); !reflect.DeepEqual(keys, []any{"x"}) {
		t.Errorf("after Escape the page got %v, want x", keys)
	}
}

// VO+Command+ArrowRight turns the rotor to Links, saying it;
// VO+Command+ArrowDown then jumps from link to link, focus following (its
// focus announcement is what both readers say); VO+Shift+U speaks the link's
// address.
func TestE2EVoiceOverRotorKeys(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, rotorServer(t), "/")
	srvURL := strings.TrimSuffix(b.active.URL(), "/")
	if nvda, vo, _ := browseStep(t, b, press("VO+Command+ArrowRight")); !reflect.DeepEqual(vo, []string{"Links"}) || len(nvda) != 0 {
		t.Errorf("VO+Command+ArrowRight: VoiceOver %q (NVDA %q)", vo, nvda)
	}
	if _, vo, _ := browseStep(t, b, press("VO+Command+ArrowDown")); !reflect.DeepEqual(vo, []string{"Site", "navigation", "Home", "link"}) {
		t.Errorf("first VO+Command+ArrowDown: VoiceOver %q", vo)
	}
	if _, vo, _ := browseStep(t, b, press("VO+Command+ArrowDown")); !reflect.DeepEqual(vo, []string{"About", "link"}) {
		t.Errorf("second VO+Command+ArrowDown: VoiceOver %q", vo)
	}
	if nvda, vo, _ := browseStep(t, b, press("VO+Shift+U")); !reflect.DeepEqual(vo, []string{srvURL + "/about"}) || len(nvda) != 0 {
		t.Errorf("VO+Shift+U: VoiceOver %q (NVDA %q)", vo, nvda)
	}
	if _, vo, _ := browseStep(t, b, press("VO+Command+ArrowDown")); !reflect.DeepEqual(vo, []string{"main", "shop", "link"}) {
		t.Errorf("third VO+Command+ArrowDown: VoiceOver %q", vo)
	}
	if _, vo, results := browseStep(t, b, press("VO+Command+ArrowDown")); len(vo) != 0 || !strings.Contains(results[0], "no next item") {
		t.Errorf("past the last link: VoiceOver %q, results %q", vo, results)
	}
	if _, vo, _ := browseStep(t, b, press("VO+Command+ArrowLeft")); !reflect.DeepEqual(vo, []string{"Headings"}) {
		t.Errorf("VO+Command+ArrowLeft: VoiceOver %q", vo)
	}
	// From the focused shop link, back to the heading before it.
	if _, vo, _ := browseStep(t, b, press("VO+Command+ArrowUp")); !reflect.DeepEqual(vo, []string{"Products heading level 2"}) {
		t.Errorf("VO+Command+ArrowUp: VoiceOver %q", vo)
	}
	if keys := pageKeys(t, b); len(keys) != 0 {
		t.Errorf("the page got keys %v", keys)
	}
}

// VO+I lists every item in the window, in order; typing narrows it, and
// Return goes to the item.
func TestE2EVoiceOverItemChooser(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, rotorServer(t), "/")
	nvda, vo, results := browseStep(t, b, press("VO+I"))
	if !reflect.DeepEqual(vo, []string{"Item Chooser", "Home link"}) || len(nvda) != 0 || !strings.Contains(results[0], "13 items") {
		t.Errorf("VO+I: VoiceOver %q (NVDA %q), results %q", vo, nvda, results)
	}
	a := b.announcer
	a.mu.Lock()
	var items []string
	for _, it := range a.vo.menu.lists[0].items {
		items = append(items, it.text)
	}
	a.mu.Unlock()
	want := []string{"Home link", "About link", "Welcome heading level 1", "Intro text.", "Products heading level 2",
		"See the", "shop link", "now.", "Prices heading level 2", "Query", "Query edit text", "Details heading level 3", "The end."}
	if !reflect.DeepEqual(items, want) {
		t.Errorf("items %q, want %q", items, want)
	}
	if _, vo, _ := browseStep(t, b, typeKeys("end")); !reflect.DeepEqual(vo, []string{"The end."}) {
		t.Errorf("typing: VoiceOver %q", vo)
	}
	if _, vo, _ := browseStep(t, b, press("Enter")); !reflect.DeepEqual(vo, []string{"The end."}) {
		t.Errorf("Return: VoiceOver %q", vo)
	}
	a.mu.Lock()
	open := a.vo.menu != nil
	a.mu.Unlock()
	if open {
		t.Error("the Item Chooser is still open after Return")
	}
}

// VoiceOver is off outside focus mode: a VO key does nothing, reaching
// neither NVDA nor the page, and NVDA's own keys go on as before.
func TestE2EVoiceOverKeysOff(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, rotorServer(t), "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	nvda, vo, results := browseStep(t, b, press("VO+U"))
	if len(nvda) != 0 || len(vo) != 0 || !strings.Contains(results[0], "VoiceOver is off") {
		t.Errorf("VO+U in browse mode: NVDA %q, VoiceOver %q, results %q", nvda, vo, results)
	}
	if nvda, _, _ := browseStep(t, b, press("h")); !reflect.DeepEqual(nvda, []string{"main landmark", "Welcome", "heading", "level 1"}) {
		t.Errorf("h after VO+U: NVDA %q", nvda)
	}
	if keys := pageKeys(t, b); len(keys) != 0 {
		t.Errorf("the page got keys %v", keys)
	}
}

// sameSpeech compares what was said with what is wanted, nil and empty
// alike.
func sameSpeech(got, want []string) bool {
	return len(got) == len(want) && (len(got) == 0 || reflect.DeepEqual(got, want))
}

// A space in a `type` action is filter text once text has been typed, as in
// VoiceOver's search field: it neither jumps nor leaves letters for the page.
func TestE2EVoiceOverRotorTypedSpace(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, rotorServer(t), "/")
	browseStep(t, b, press("VO+U"))
	_, _, results := browseStep(t, b, typeKeys("pr ice"))
	if len(results) == 0 || !strings.Contains(results[len(results)-1], "no item matches") {
		t.Errorf("results %q; want the filter to keep going past the space and match nothing", results)
	}
	if !voMenuOpen(b) {
		t.Error("the space closed the rotor")
	}
	if _, _, results := browseStep(t, b, press("Escape")); len(results) == 0 || !strings.Contains(results[len(results)-1], "closed without moving") {
		t.Errorf("Escape: results %q", results)
	}
	if keys := pageKeys(t, b); len(keys) != 0 {
		t.Errorf("the page got keys %v", keys)
	}
}

// voicePage fills /blank with a page for VoiceOver's keys, its key presses
// logged in window.keys.
const voicePage = `document.body.innerHTML = '<h1>Top</h1>'
	+ '<p>Intro <b>strong</b> words</p>'
	+ '<button>Save</button>'
	+ '<h2>Mid</h2>'
	+ '<ul><li>One</li><li>Two</li></ul>'
	+ '<a href="/x">Go there</a>'
	+ '<button>Cancel</button>'
	+ '<label for="f">Note</label><input id="f">'
	+ '<h2>End</h2>';
	window.keys = []; document.addEventListener('keydown', (e) => window.keys.push(e.key), true);`

// takePageKeys takes the keys the page got since it last looked.
func takePageKeys(t *testing.T, b *Browser) []string {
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

type voKeyStep struct {
	key  string
	want []string // what VoiceOver says
}

// voSteps presses each key and checks what VoiceOver alone said.
func voSteps(t *testing.T, b *Browser, steps []voKeyStep) {
	t.Helper()
	for _, c := range steps {
		nvda, vo, results := browseStep(t, b, press(c.key))
		if !(reflect.DeepEqual(vo, c.want) || len(vo) == 0 && len(c.want) == 0) || len(nvda) != 0 {
			t.Errorf("%s: VoiceOver %q, NVDA %q (%q), want VoiceOver %q", c.key, vo, nvda, results, c.want)
		}
	}
}

// VO+Command+letter finds the next item of a kind (with Shift, the
// previous one) from the VoiceOver cursor, said as VoiceOver words an item;
// nothing found is "(no more)". VO-F finds typed text, VO-G again. VO keys
// reach neither NVDA nor the page, and in browse mode VoiceOver is off.
func TestE2EVoiceOverFindCommands(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(voicePage))
	TakeAnnouncements(b)
	voSteps(t, b, []voKeyStep{
		{"VO+Command+H", []string{"Top", "heading level 1"}},
		{"VO+Command+H", []string{"Mid", "heading level 2"}},
		{"VO+Command+Shift+H", []string{"Top", "heading level 1"}},
		{"VO+Command+Shift+H", []string{"(no more)"}},
		{"VO+Command+B", []string{"strong"}},
		{"VO+Command+P", []string{"words"}},
		{"VO+Command+J", []string{"Save", "button"}},
		{"VO+Command+M", []string{"(no more)"}}, // not on a heading
		{"VO+Command+H", []string{"Mid", "heading level 2"}},
		{"VO+Command+M", []string{"End", "heading level 2"}},
		{"VO+Command+Shift+X", []string{"list"}},
		{"VO+Command+L", []string{"Go there", "link"}},
		{"VO+Command+S", []string{"(no more)"}}, // the only link
		{"VO+Command+D", []string{"Cancel", "button"}},
		{"VO+Command+Shift+S", []string{"Save", "button"}},
	})
	if _, vo, _ := browseStep(t, b, press("VO+F")); !reflect.DeepEqual(vo, []string{"Find"}) {
		t.Errorf("VO+F: VoiceOver %q", vo)
	}
	if _, vo, _ := browseStep(t, b, typeKeys("two"), press("Enter")); !reflect.DeepEqual(vo, []string{"Two"}) {
		t.Errorf("finding two: VoiceOver %q", vo)
	}
	voSteps(t, b, []voKeyStep{
		{"VO+G", []string{"(no more)"}},
		{"VO+Shift+G", []string{"(no more)"}}, // the one found is the cursor's
	})
	if got := takePageKeys(t, b); len(got) != 0 {
		t.Errorf("the page got %q, want nothing", got)
	}

	// In browse mode VoiceOver is off: its keys do nothing, NVDA's letters
	// are as they were.
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	nvda, vo, results := browseStep(t, b, press("VO+Command+H"))
	if len(nvda) != 0 || len(vo) != 0 || len(results) != 1 || !strings.Contains(results[0], "VoiceOver is off") {
		t.Errorf("VO+Command+H in browse mode: NVDA %q, VoiceOver %q, results %q", nvda, vo, results)
	}
	if nvda, _, _ := browseStep(t, b, press("h")); !reflect.DeepEqual(nvda, []string{"Mid", "heading", "level 2"}) {
		t.Errorf("h in browse mode: NVDA %q", nvda)
	}
}

// VO+Q turns single-key Quick Nav on: letters outside text fields jump
// ("b" the next button, "1" a level 1 heading; with Shift, back) and don't
// reach the page; in a text field they type. It changes nothing for NVDA's
// browse mode letters.
func TestE2EVoiceOverSingleKeyQuickNav(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(voicePage))
	TakeAnnouncements(b)
	voSteps(t, b, []voKeyStep{
		{"VO+Q", []string{"Single-Key Quick Nav on"}},
		{"b", []string{"Save", "button"}},
		{"b", []string{"Cancel", "button"}},
		{"b", []string{"(no more)"}},
		{"Shift+B", []string{"Save", "button"}},
		{"!", []string{"Top", "heading level 1"}},
		{"2", []string{"Mid", "heading level 2"}},
		{"l", []string{"Go there", "link"}},
		{"z", nil}, // no command, kept from the page
	})
	if _, vo, _ := browseStep(t, b, typeKeys("h")); !reflect.DeepEqual(vo, []string{"End", "heading level 2"}) {
		t.Errorf("typed h: VoiceOver %q", vo)
	}
	if got := takePageKeys(t, b); len(got) != 0 {
		t.Errorf("the page got %q, want nothing", got)
	}
	// In a text field letters type; the VoiceOver cursor follows focus.
	do(t, b, click("#f"))
	TakeAnnouncements(b)
	browseStep(t, b, press("b"))
	if got := takePageKeys(t, b); !reflect.DeepEqual(got, []string{"b"}) {
		t.Errorf("b in a text field: the page got %q", got)
	}
	do(t, b, js(`document.activeElement.blur()`))
	TakeAnnouncements(b)

	// Browse mode: NVDA's letters, whatever VoiceOver's Quick Nav is.
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	if nvda, vo, _ := browseStep(t, b, press("b")); !reflect.DeepEqual(nvda, []string{"Save", "button"}) || len(vo) != 0 {
		t.Errorf("b in browse mode: NVDA %q, VoiceOver %q", nvda, vo)
	}
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	voSteps(t, b, []voKeyStep{{"VO+Q", []string{"Single-Key Quick Nav off"}}})
	browseStep(t, b, press("b"))
	if got := takePageKeys(t, b); !reflect.DeepEqual(got, []string{"b"}) {
		t.Errorf("b with Quick Nav off: the page got %q", got)
	}
}

// VO+Shift+Q (or Left and Right arrows together) turns arrow-key Quick Nav
// on: Left / Right move the VoiceOver cursor, Up / Down move by the rotor
// (on Headings until it is turned) as VO+Command+ArrowDown / ArrowUp do,
// Left+Up / Right+Up turn it, Right+Down / Left+Down start and stop
// interacting, Up+Down presses; the arrows don't reach the page.
func TestE2EVoiceOverArrowQuickNav(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(voicePage))
	TakeAnnouncements(b)
	voSteps(t, b, []voKeyStep{
		{"VO+Shift+Q", []string{"Quick Nav on"}},
		{"ArrowRight", []string{"Top", "heading level 1"}},
		{"ArrowRight", []string{"Intro"}},
		{"ArrowRight", []string{"strong"}},
		{"ArrowLeft", []string{"Intro"}},
		{"ArrowDown", []string{"Mid heading level 2"}}, // the rotor's Headings, worded as its items are
		{"ArrowRight", []string{"list"}},
		{"ArrowRight+ArrowDown", []string{"One"}},
		{"ArrowRight", []string{"Two"}},
		{"ArrowRight", []string{"(no more)"}}, // the end of the list
		{"ArrowLeft+ArrowDown", []string{"list"}},
		{"ArrowRight+ArrowUp", []string{"Links"}},
		{"ArrowLeft+ArrowUp", []string{"Headings"}},
		{"ArrowLeft+ArrowUp", []string{"Web Spots"}}, // round to the last of the rotor's lists
	})
	if got := takePageKeys(t, b); len(got) != 0 {
		t.Errorf("the page got %q, want nothing", got)
	}
	// Up+Down presses the control at the cursor (the one after the list):
	// focus moves to it.
	browseStep(t, b, press("VO+Command+J"))
	if _, vo, _ := browseStep(t, b, press("ArrowUp+ArrowDown")); !reflect.DeepEqual(vo, []string{"Cancel", "button"}) {
		t.Errorf("Up+Down: VoiceOver %q, want the button focused", vo)
	}
	voSteps(t, b, []voKeyStep{{"ArrowLeft+ArrowRight", []string{"Quick Nav off"}}})
	browseStep(t, b, press("ArrowRight"))
	if got := takePageKeys(t, b); !reflect.DeepEqual(got, []string{"ArrowRight"}) {
		t.Errorf("ArrowRight with Quick Nav off: the page got %q", got)
	}
}

// A same-page link pressed doesn't start VoiceOver's cursor over at the top
// of the page (its URL's fragment changed, not its document): the cursor
// moves to the link's target, and goes on from there.
func TestE2EVoiceOverSamePageLink(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<a href="#main">Skip to content</a>'
		+ '<p>One</p><p>Two</p><p>Three</p>'
		+ '<h2 id="main">Content</h2><p>After the heading</p>'`))
	TakeAnnouncements(b)
	voSteps(t, b, []voKeyStep{
		{"VO+Shift+Q", []string{"Quick Nav on"}},
		{"ArrowRight", []string{"Skip to content", "link"}},
	})
	browseStep(t, b, press("ArrowUp+ArrowDown")) // pressed: the URL is …#main
	voSteps(t, b, []voKeyStep{{"ArrowRight", []string{"After the heading"}}})
}
