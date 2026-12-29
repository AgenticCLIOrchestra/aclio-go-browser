package session

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/engine"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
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

// voCursorAt is the backendDOMNodeId VoiceOver's cursor is on in a's tab
// (where focus or the rotor last took it, else its item), 0 for none; a's
// lock held.
func voCursorAt(a *announcer) int {
	cur := voCursorOf(a)
	if cur.focus != 0 {
		return cur.focus
	}
	return cur.backend
}

// VO+U opens the rotor on its first list, Headings; ArrowRight goes round
// the lists, saying each as "<Name> menu" and its selected item ("No items
// in", "<Name> menu" when empty), back to Headings; ArrowDown says the next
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
		{"VO+U", []string{"Headings menu", "Welcome heading level 1"}},
		{"ArrowRight", []string{"Links menu", "Home link"}},
		{"ArrowRight", []string{"Window Spots menu", "Site navigation"}},
		{"ArrowRight", []string{"Form Controls menu", "Query edit text"}},
		{"ArrowRight", []string{"No items in", "Tables menu"}},
		{"ArrowRight", []string{"Landmarks menu", "Site navigation"}},
		{"ArrowRight", []string{"No items in", "Frames menu"}},
		{"ArrowRight", []string{"Web Spots menu", "Site navigation"}},
		{"ArrowRight", []string{"No items in", "Articles menu"}},
		{"ArrowRight", []string{"Headings menu", "Welcome heading level 1"}},
		{"ArrowDown", []string{"Products heading level 2"}},
		{"Enter", []string{"Products heading level 2", onIn("heading level 2", "main")}},
		{"VO+Command+ArrowDown", []string{"Prices heading level 2", onIn("heading level 2", "main")}},
		{"VO+Command+ArrowUp", []string{"Products heading level 2", onIn("heading level 2", "main")}},
	} {
		nvda, vo, _ := browseStep(t, b, press(c.key))
		if !reflect.DeepEqual(vo, c.want) || len(nvda) != 0 {
			t.Errorf("%s: VoiceOver %q (NVDA %q), want %q", c.key, vo, nvda, c.want)
		}
	}
	a := b.announcer
	a.mu.Lock()
	cursor, open := voCursorAt(a), a.vo.menu != nil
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
	// VO+Command+N / Shift+N move by the auto web spots (the rotor's Web
	// Spots, headings and landmarks) from the cursor, whatever list the
	// rotor is on; voSoundNotFound past the last. VO+Shift+I reads the page's
	// statistics.
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"VO+Command+N", []string{"Prices heading level 2", onIn("heading level 2", "main")}},
		{"VO+Command+Shift+N", []string{"Products heading level 2", onIn("heading level 2", "main")}},
		{"VO+Command+N", []string{"Prices heading level 2", onIn("heading level 2", "main")}},
		{"VO+Command+N", []string{"Details heading level 3", onIn("heading level 3", "main")}},
		{"VO+Command+N", []string{voSoundNotFound}},
		{"VO+Shift+I", []string{"The Rotor page has 4 headers 3 links 6 window spots 1 form control 2 landmarks 6 web spots"}},
		{"VO+Command+F", []string{voSoundNotFound}}, // no frames
		// Hot spots: VO+Shift+number sets one on the cursor's item (or
		// removes it, on it), VO+number jumps there, VO+Command+number
		// describes it without moving, VO+} / VO+{ move between them in the
		// page's order; with none, voSoundNotFound.
		{"VO+}", []string{voSoundNotFound}},
		{"VO+1", []string{voSoundNotFound}},
		{"VO+Command+1", []string{voSoundNotFound}},
		{"VO+Shift+X", []string{voSoundNotFound}},
		{"VO+Shift+1", []string{"Hot spot 1 set"}}, // on Details
		{"VO+Command+Shift+N", []string{"Prices heading level 2", onIn("heading level 2", "main")}},
		{"VO+Shift+2", []string{"Hot spot 2 set"}},
		{"VO+Command+1", []string{"Details heading level 3"}}, // the cursor stays on Prices
		{"VO+{", []string{voSoundNotFound}},
		{"VO+}", []string{"Details heading level 3", onIn("heading level 3", "main")}},
		{"VO+}", []string{voSoundNotFound}},
		{"VO+{", []string{"Prices heading level 2", onIn("heading level 2", "main")}},
		{"VO+1", []string{"Details heading level 3", onIn("heading level 3", "main")}},
		{"VO+Shift+1", []string{"Hot spot 1 removed"}},
		{"VO+1", []string{voSoundNotFound}},
		{"VO+2", []string{"Prices heading level 2", onIn("heading level 2", "main")}},
		// Window spots: VO+] / VO+[ move over all of them, the web spots set
		// (the end paragraph) and the auto web spots (headings, landmarks);
		// VO+Command+] / [ over the web spots alone.
		{"VO+Command+Shift+}", []string{"Web spot created"}}, // on Prices
		{"VO+Command+N", []string{"Details heading level 3", onIn("heading level 3", "main")}},
		{"VO+ArrowRight", []string{"The end."}},
		// The rotor on Headings past the last one, the cursor on no
		// heading: "Heading not found", and the cursor stays.
		{"VO+Command+ArrowDown", []string{"Heading not found"}},
		{"VO+ArrowDown", []string{"Heading not found"}},
		{"VO+Command+Shift+}", []string{"Web spot created"}},
		{"VO+[", []string{"Details heading level 3", onIn("heading level 3", "main")}},
		{"VO+[", []string{"Prices heading level 2", onIn("heading level 2", "main")}},
		{"VO+[", []string{"Products heading level 2", onIn("heading level 2", "main")}},
		{"VO+]", []string{"Prices heading level 2", onIn("heading level 2", "main")}},
		{"VO+Command+]", []string{"The end."}},
		{"VO+]", []string{voSoundNotFound}},
		{"VO+Command+[", []string{"Prices heading level 2", onIn("heading level 2", "main")}},
	} {
		nvda, vo, results := browseStep(t, b, press(c.key))
		if !reflect.DeepEqual(vo, c.want) || len(nvda) != 0 || len(results) != 1 || !strings.Contains(results[0], "reach") {
			t.Errorf("%s: VoiceOver %q (NVDA %q), results %q, want %q", c.key, vo, nvda, results, c.want)
		}
	}
	// The rotor's Window Spots list holds the items VO+] / VO+[ walk, in the
	// page's order; its Web Spots list starts with the web spots set (Prices,
	// The end.), then the auto web spots. VO+Command+} twice makes The end.
	// the sweet spot, at the very top of Web Spots; removing it puts Prices
	// first again.
	menuItems := func(name string) []string {
		t.Helper()
		a.mu.Lock()
		defer a.mu.Unlock()
		var out []string
		if a.vo.menu == nil {
			return nil
		}
		for _, l := range a.vo.menu.lists {
			if l.name == name {
				for _, it := range l.items {
					out = append(out, it.text)
				}
			}
		}
		return out
	}
	const mainSpot = "Welcome Intro text. Products See the shop now. Prices Query Details The end. main"
	windowSpots := []string{"Site navigation", mainSpot, "Welcome heading level 1", "Products heading level 2",
		"Prices heading level 2", "Details heading level 3", "The end."}
	webSpots := []string{"Prices heading level 2", "The end.", "Site navigation", mainSpot, "Welcome heading level 1",
		"Products heading level 2", "Details heading level 3"}
	for _, c := range []struct {
		key  string
		want []string
		list string   // the open rotor's list to compare
		all  []string // its items
	}{
		{"VO+U", []string{"Headings menu", "Welcome heading level 1"}, "Window Spots", windowSpots},
		{"ArrowLeft", []string{"No items in", "Articles menu"}, "", nil},
		{"ArrowLeft", []string{"Web Spots menu", "Prices heading level 2"}, "Web Spots", webSpots},
		{"Escape", nil, "", nil},
		{"VO+Command+]", []string{"The end."}, "", nil},
		{"VO+Command+Shift+}", []string{"Web spot created"}, "", nil},
		{"VO+Command+Shift+}", []string{"Sweet spot set"}, "", nil},
		{"VO+Command+Shift+}", []string{"Sweet spot set"}, "", nil}, // a third press keeps it the sweet spot
		{"VO+U", []string{"Web Spots menu", "The end."}, "Web Spots", append([]string{"The end.", "Prices heading level 2"}, webSpots[2:]...)},
		{"ArrowDown", []string{"Prices heading level 2"}, "", nil},
		{"ArrowDown", []string{"Site navigation"}, "", nil},
		{"Escape", nil, "", nil},
		{"VO+Command+Shift+{", []string{"Web spot removed"}, "", nil},
		{"VO+U", []string{"Web Spots menu", "Prices heading level 2"}, "Web Spots", append([]string{"Prices heading level 2"}, webSpots[2:]...)},
		{"Escape", nil, "", nil},
	} {
		nvda, vo, _ := browseStep(t, b, press(c.key))
		if !sameSpeech(vo, c.want) || len(nvda) != 0 {
			t.Errorf("%s: VoiceOver %q (NVDA %q), want %q", c.key, vo, nvda, c.want)
		}
		if c.list != "" {
			if got := menuItems(c.list); !reflect.DeepEqual(got, c.all) {
				t.Errorf("%s: the rotor's %s %q, want %q", c.key, c.list, got, c.all)
			}
		}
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
		{press("VO+U"), []string{"Headings menu", "Welcome heading level 1"}, "4 items"},
		{press("2"), []string{"Products heading level 2"}, "2 items"},
		{press("ArrowDown"), []string{"Prices heading level 2"}, "item 2 of 2"},
		{press("ArrowDown"), nil, "no item that way"},
		{press("Backspace"), []string{"Welcome heading level 1"}, "4 items"},
		{typeKeys("det"), []string{"Products heading level 2", "Details heading level 3"}, "1 item"}, // "d", then "de",
		{press("x"), nil, "no item matches"},
		{press("Delete"), []string{"Welcome heading level 1"}, "4 items"},
		{press("ArrowRight"), []string{"Links menu", "Home link"}, "3 items"},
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
	cursor := voCursorAt(a)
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
	if _, vo, _ := browseStep(t, b, press("VO+Command+ArrowDown")); !reflect.DeepEqual(vo, []string{"Home", "link", "Site", "navigation", onIn("link", "navigation"), linkHint}) {
		t.Errorf("first VO+Command+ArrowDown: VoiceOver %q", vo)
	}
	// VO-Command-Space opens the Actions menu on the link: Press, its one
	// action. Keys go to it; Escape closes it, Return performs the action
	// (following the same-page link).
	for _, c := range []struct {
		key    string
		want   []string
		result string
	}{
		{"VO+Command+Space", []string{"Actions", "Press"}, "opened its Actions menu"},
		{"ArrowDown", nil, "no item that way"},
		{"ArrowRight", nil, "does nothing there"},
		{"Escape", nil, "closed without moving"},
		{"VO+Command+Space", []string{"Actions", "Press"}, "1 item"},
		{"Enter", nil, `performed its "Press" action`},
	} {
		nvda, vo, results := browseStep(t, b, press(c.key))
		if len(nvda) != 0 || !sameSpeech(vo, c.want) || len(results) == 0 || !strings.Contains(results[len(results)-1], c.result) {
			t.Errorf("%s: NVDA %q, VoiceOver %q, results %q; want VoiceOver %q, %q", c.key, nvda, vo, results, c.want, c.result)
		}
	}
	if voMenuOpen(b) {
		t.Error("the Actions menu is still open after Return")
	}
	if u := b.active.URL(); !strings.HasSuffix(u, "#home") {
		t.Errorf("after Press: URL %q, want the link followed", u)
	}
	if _, vo, _ := browseStep(t, b, press("VO+Command+ArrowDown")); !reflect.DeepEqual(vo, []string{"About", "link", onIn("link", "navigation"), linkHint}) {
		t.Errorf("second VO+Command+ArrowDown: VoiceOver %q", vo)
	}
	if nvda, vo, _ := browseStep(t, b, press("VO+Shift+U")); !reflect.DeepEqual(vo, []string{"http: slash slash " + strings.TrimPrefix(srvURL, "http://") + " slash about"}) || len(nvda) != 0 {
		t.Errorf("VO+Shift+U: VoiceOver %q (NVDA %q)", vo, nvda)
	}
	if _, vo, _ := browseStep(t, b, press("VO+Command+ArrowDown")); !reflect.DeepEqual(vo, []string{"shop", "link", "main", onIn("link", "main"), linkHint}) {
		t.Errorf("third VO+Command+ArrowDown: VoiceOver %q", vo)
	}
	if _, vo, results := browseStep(t, b, press("VO+Command+ArrowDown")); len(vo) != 0 || !strings.Contains(results[0], "no next item") {
		t.Errorf("past the last link: VoiceOver %q, results %q", vo, results)
	}
	if _, vo, _ := browseStep(t, b, press("VO+Command+ArrowLeft")); !reflect.DeepEqual(vo, []string{"Headings"}) {
		t.Errorf("VO+Command+ArrowLeft: VoiceOver %q", vo)
	}
	// From the focused shop link, back to the heading before it.
	if _, vo, _ := browseStep(t, b, press("VO+Command+ArrowUp")); !reflect.DeepEqual(vo, []string{"Products heading level 2", onIn("heading level 2", "main")}) {
		t.Errorf("VO+Command+ArrowUp: VoiceOver %q", vo)
	}
	if keys := pageKeys(t, b); len(keys) != 0 {
		t.Errorf("the page got keys %v", keys)
	}

	// An unnamed icon button labelled "Close" with VO+Slash is listed by its
	// label in the rotor's Form Controls.
	labelUnnamedButton(t, b, "Close")
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"VO+U", []string{"Headings menu", "Welcome heading level 1"}},
		{"ArrowRight", []string{"Links menu", "Home link"}},
		{"ArrowRight", []string{"Window Spots menu", "Site navigation"}},
		{"ArrowRight", []string{"Form Controls menu", "Query edit text"}},
		{"ArrowDown", []string{"Close button"}},
	} {
		if nvda, vo, _ := browseStep(t, b, press(c.key)); !reflect.DeepEqual(vo, c.want) || len(nvda) != 0 {
			t.Errorf("rotor with the labelled button, %s: VoiceOver %q (NVDA %q), want %q", c.key, vo, nvda, c.want)
		}
	}
	browseStep(t, b, press("Escape"))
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

	// VO+Shift+X opens the Hot Spot Chooser, the page's hot spots by number
	// (1 to 9, then 0), as the Item Chooser works: typing filters it, Return
	// goes to the item, Escape closes. With none, voSoundNotFound.
	for _, c := range []struct {
		key    string
		want   []string
		result string
	}{
		{"VO+Shift+X", []string{voSoundNotFound}, "no hot spots"},
		{"VO+Shift+0", []string{"Hot spot 0 set"}, "set hot spot 0"}, // on The end.
		{"VO+Command+ArrowUp", []string{"Details heading level 3", onIn("heading level 3", "main")}, "previous item"},
		{"VO+Shift+3", []string{"Hot spot 3 set"}, "set hot spot 3"},
		{"VO+Command+ArrowUp", []string{"Prices heading level 2", onIn("heading level 2", "main")}, "previous item"},
		{"VO+Shift+X", []string{"Hot Spot Chooser", "Details heading level 3"}, "2 items"},
		{"ArrowDown", []string{"The end."}, "item 2 of 2"},
		{"Escape", nil, "Hot Spot Chooser closed without moving"},
		{"VO+Shift+X", []string{"Hot Spot Chooser", "Details heading level 3"}, "2 items"},
		{"e", nil, "2 items"},
		{"n", []string{"The end."}, "1 item"},
		{"Enter", []string{"The end."}, "Hot Spot Chooser closed and VoiceOver's cursor moved"},
	} {
		nvda, vo, results := browseStep(t, b, press(c.key))
		if !sameSpeech(vo, c.want) || len(nvda) != 0 || len(results) == 0 || !strings.Contains(results[len(results)-1], c.result) {
			t.Errorf("%s: VoiceOver %q (NVDA %q), results %q; want %q, %q", c.key, vo, nvda, results, c.want, c.result)
		}
	}
	if voMenuOpen(b) {
		t.Error("the Hot Spot Chooser is still open after Return")
	}
	if _, vo, _ := browseStep(t, b, press("VO+3")); !reflect.DeepEqual(vo, []string{"Details heading level 3", onIn("heading level 3", "main")}) {
		t.Errorf("VO+3 after the Hot Spot Chooser: VoiceOver %q", vo)
	}

	// An unnamed icon button labelled "Close" with VO+Slash is listed by its
	// label, and typing the label finds it.
	labelUnnamedButton(t, b, "Close")
	browseStep(t, b, press("VO+I"))
	a.mu.Lock()
	items = nil
	if a.vo.menu != nil {
		for _, it := range a.vo.menu.lists[0].items {
			items = append(items, it.text)
		}
	}
	a.mu.Unlock()
	if !slices.Contains(items, "Close button") {
		t.Errorf("Item Chooser with the labelled button: items %q, want \"Close button\" among them", items)
	}
	if nvda, vo, _ := browseStep(t, b, typeKeys("close")); len(vo) == 0 || vo[len(vo)-1] != "Close button" || len(nvda) != 0 {
		t.Errorf("typing the label in the Item Chooser: VoiceOver %q (NVDA %q)", vo, nvda)
	}
	browseStep(t, b, press("Escape"))
}

// labelUnnamedButton adds an unnamed icon button (an aria-hidden SVG in
// it) to the end of b's page, focuses it, and labels it with VO+Slash,
// typing label and pressing Return. VoiceOver says the label on focus,
// NVDA still says the button unnamed.
func labelUnnamedButton(t *testing.T, b *Browser, label string) {
	t.Helper()
	do(t, b, js(`(() => { const x = document.createElement('button'); x.id = 'unnamed'; x.innerHTML = '<svg aria-hidden="true" width="10" height="10"></svg>'; document.body.appendChild(x); x.focus(); })()`))
	browseStep(t, b)
	if _, vo, _ := browseStep(t, b, press("VO+Slash")); !reflect.DeepEqual(vo, []string{"Label"}) {
		t.Fatalf("VO+Slash on the unnamed button: VoiceOver %q", vo)
	}
	if nvda, vo, res := browseStep(t, b, typeKeys(label), press("Enter")); len(nvda) != 0 || len(vo) != 0 || len(res) == 0 || !strings.Contains(res[len(res)-1], "saved the custom label") {
		t.Fatalf("typing the label and Return: NVDA %q, VoiceOver %q, results %q", nvda, vo, res)
	}
	do(t, b, js(`document.activeElement.blur()`))
	browseStep(t, b)
	nvda, vo, _ := browseStep(t, b, js(`document.getElementById('unnamed').focus()`))
	if len(vo) < 2 || !reflect.DeepEqual(vo[:2], []string{label, "button"}) || slices.Contains(nvda, label) || !slices.Contains(nvda, "button") {
		t.Errorf("focus on the labelled button: VoiceOver %q, NVDA %q; want VoiceOver %q, \"button\", NVDA the button unnamed", vo, nvda, label)
	}
}

// VoiceOver is a separate program: in NVDA's browse mode its keys work as in
// focus mode, reaching neither NVDA nor the page. Its open menus and
// keyboard help take their keys first; once closed, NVDA's own keys go on as
// before, its browse cursor where it was.
func TestE2EVoiceOverKeysInBrowseMode(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, rotorServer(t), "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	nvda, vo, results := browseStep(t, b, press("VO+U"))
	if len(nvda) != 0 || len(vo) == 0 || !voMenuOpen(b) || slices.ContainsFunc(results, func(r string) bool { return strings.Contains(r, "VoiceOver is off") }) {
		t.Errorf("VO+U in browse mode: NVDA %q, VoiceOver %q, results %q, rotor open %v", nvda, vo, results, voMenuOpen(b))
	}
	// The rotor has the keys, in browse mode too: ArrowDown moves in it, not
	// NVDA's cursor; Escape closes it.
	if nvda, vo, _ := browseStep(t, b, press("ArrowDown")); len(nvda) != 0 || len(vo) == 0 {
		t.Errorf("ArrowDown in the rotor: NVDA %q, VoiceOver %q", nvda, vo)
	}
	if nvda, _, _ := browseStep(t, b, press("Escape")); len(nvda) != 0 || voMenuOpen(b) {
		t.Errorf("Escape in the rotor: NVDA %q, rotor open %v", nvda, voMenuOpen(b))
	}
	// Keyboard help takes every key first, in any mode.
	if nvda, vo, _ := browseStep(t, b, press("VO+K")); len(nvda) != 0 || len(vo) == 0 {
		t.Errorf("VO+K in browse mode: NVDA %q, VoiceOver %q", nvda, vo)
	}
	if nvda, _, _ := browseStep(t, b, press("h"), press("Escape")); len(nvda) != 0 {
		t.Errorf("h in keyboard help: NVDA %q", nvda)
	}
	// The VoiceOver cursor moves and speaks over items that take no focus,
	// NVDA saying nothing.
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"VO+Command+H", []string{"Welcome", "heading level 1", onIn("heading level 1", "main")}},
		{"VO+ArrowRight", []string{"Intro text."}},
		{"VO+ArrowRight", []string{"Products", "heading level 2", onIn("heading level 2", "main")}},
		{"VO+ArrowLeft", []string{"Intro text."}},
	} {
		if nvda, vo, results := browseStep(t, b, press(s.key)); len(nvda) != 0 || !reflect.DeepEqual(vo, s.want) || slices.ContainsFunc(results, func(r string) bool { return strings.Contains(r, "VoiceOver is off") }) {
			t.Errorf("%s in browse mode: NVDA %q, VoiceOver %q (want %q), results %q", s.key, nvda, vo, s.want, results)
		}
	}
	// NVDA's browse cursor stayed at the top: h finds the first heading.
	if nvda, _, _ := browseStep(t, b, press("h")); !reflect.DeepEqual(nvda, []string{"main landmark", "Welcome", "heading", "level 1"}) {
		t.Errorf("h after the VO keys: NVDA %q", nvda)
	}
	if got := NVDAMode(b); got != action.NVDAModeBrowse {
		t.Errorf("mode = %q, want Browse", got)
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

// voSteps presses each key and checks what VoiceOver said. NVDA hears none
// of VoiceOver's keys, only a focus change one makes (focus following the
// VoiceOver cursor), which both readers announce alike, but for the hint
// VoiceOver adds after its pause (see hints.go).
func voSteps(t *testing.T, b *Browser, steps []voKeyStep) {
	t.Helper()
	for _, c := range steps {
		nvda, vo, results := browseStep(t, b, press(c.key))
		if !(reflect.DeepEqual(vo, c.want) || len(vo) == 0 && len(c.want) == 0) || len(nvda) != 0 && !reflect.DeepEqual(nvda, withoutVOHint(vo)) {
			t.Errorf("%s: VoiceOver %q, NVDA %q (%q), want VoiceOver %q", c.key, vo, nvda, results, c.want)
		}
	}
}

// withoutVOHint is what VoiceOver said without the hint it ends with, if
// any (where the item is, then its instructions): what NVDA says for the
// same focus change.
func withoutVOHint(vo []string) []string {
	if n := len(vo); n > 0 && slices.Contains([]string{linkHint, buttonHint, fieldHint}, vo[n-1]) {
		vo = vo[:n-1]
	}
	if n := len(vo); n > 0 && strings.HasPrefix(vo[n-1], "You are currently on ") {
		vo = vo[:n-1]
	}
	return vo
}

// VO+Command+letter finds the next item of a kind (with Shift, the
// previous one) from the VoiceOver cursor, said as VoiceOver words an item;
// nothing found is voSoundNotFound, but forward from the last link or
// heading "Last link" or "Last heading" and that item again. VO-F finds typed
// text (echoed as typed), VO-G again; in the Find field ArrowUp (or
// VO-ArrowUp) recalls a past search. VO keys reach neither NVDA nor the page, and work in browse mode
// too.
func TestE2EVoiceOverFindCommands(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(voicePage))
	// Text after the last heading, for "Heading not found".
	do(t, b, js(`document.body.insertAdjacentHTML('beforeend', '<p>Tail text</p>')`))
	TakeAnnouncements(b)
	voSteps(t, b, []voKeyStep{
		{"VO+Command+H", []string{"Top", "heading level 1", onPage("heading level 1")}},
		{"VO+Command+H", []string{"Mid", "heading level 2", onPage("heading level 2")}},
		{"VO+Command+Shift+H", []string{"Top", "heading level 1", onPage("heading level 1")}},
		{"VO+Command+Shift+H", []string{voSoundNotFound}},
		{"VO+Command+B", []string{"strong"}},
		{"VO+Command+P", []string{"words"}},
		{"VO+Command+J", []string{"Save", "button", onPage("button"), buttonHint}},
		{"VO+Command+M", []string{voSoundNotFound}}, // not on a heading
		{"VO+Command+H", []string{"Mid", "heading level 2", onPage("heading level 2")}},
		{"VO+Command+M", []string{"End", "heading level 2", onPage("heading level 2")}},
		// On the last heading, VO+Command+H says "Last heading" and reads it
		// again, as real VoiceOver does; the cursor stays.
		{"VO+Command+H", []string{"Last heading", "heading level 2", "End"}},
		// On text after it, "Heading not found" in place of the sound (as
		// Mozilla bug 1790435 quotes VoiceOver); the cursor stays there.
		{"VO+Command+P", []string{"Tail text"}},
		{"VO+Command+H", []string{"Heading not found"}},
		{"VO+Command+Shift+H", []string{"End", "heading level 2", onPage("heading level 2")}},
		{"VO+Command+Shift+X", []string{"list", onPage("list"), listHint}},
		{"VO+Command+L", []string{"Go there", "link", onPage("link"), linkHint}},
		// On the last link, "Last link" and the link, name first.
		{"VO+Command+L", []string{"Last link", "Go there", "link"}},
		{"VO+Command+S", []string{voSoundNotFound}}, // the only link
		{"VO+Command+D", []string{"Cancel", "button", onPage("button"), buttonHint}},
		{"VO+Command+Shift+S", []string{"Save", "button", onPage("button"), buttonHint}},
		// Web spots: VO+Command+Shift+} sets one on the cursor's item,
		// VO+Command+Shift+{ removes it, VO+Command+] / [ move between them.
		{"VO+Command+[", []string{voSoundNotFound}}, // none yet
		{"VO+Command+Shift+}", []string{"Web spot created"}},
		{"VO+Command+H", []string{"Mid", "heading level 2", onPage("heading level 2")}},
		{"VO+Command+Shift+}", []string{"Web spot created"}},
		{"VO+Command+[", []string{"Save button", onPage("button"), buttonHint}}, // focused already: VoiceOver says it
		{"VO+Command+]", []string{"Mid heading level 2", onPage("heading level 2")}},
		{"VO+Command+]", []string{voSoundNotFound}},
		{"VO+Command+Shift+{", []string{"Web spot removed"}},
		{"VO+Command+Shift+{", nil}, // none here now
		{"VO+Command+[", []string{"Save button", onPage("button"), buttonHint}},
		{"VO+Command+]", []string{voSoundNotFound}},
	})
	if _, vo, _ := browseStep(t, b, press("VO+F")); !reflect.DeepEqual(vo, []string{"Find"}) {
		t.Errorf("VO+F: VoiceOver %q", vo)
	}
	// The field echoes typing as any text field does (characters and words
	// by default), Backspace the deleted character.
	if _, vo, _ := browseStep(t, b, typeKeys("twx"), press("Backspace"), typeKeys("o")); !reflect.DeepEqual(vo, []string{"t", "w", "x", "(lower pitch)", "x", "o"}) {
		t.Errorf("typing two: VoiceOver %q", vo)
	}
	if _, vo, _ := browseStep(t, b, press("Enter")); !reflect.DeepEqual(vo, []string{"Two"}) {
		t.Errorf("finding two: VoiceOver %q", vo)
	}
	voSteps(t, b, []voKeyStep{
		{"VO+G", []string{voSoundNotFound}},
		{"VO+Shift+G", []string{voSoundNotFound}}, // the one found is the cursor's
		// Escape keeps the last search: VO+G still has it.
		{"VO+F", []string{"Find"}},
		{"Escape", nil},
		{"VO+G", []string{voSoundNotFound}},
	})
	// Past searches: ArrowUp recalls the previous one, Return finds it again.
	do(t, b, press("VO+Command+Shift+H"))
	TakeAnnouncements(b)
	voSteps(t, b, []voKeyStep{
		{"VO+F", []string{"Find"}},
		{"ArrowDown", []string{voSoundBoundary}},
		{"ArrowUp", []string{"two"}},
		{"ArrowUp", []string{voSoundBoundary}},
		{"Return", []string{"Two"}},
		// VO+ArrowUp / ArrowDown step through them too (Apple's "While
		// finding text, cycle through search item history"), leaving the
		// VoiceOver cursor where it was: still on Top, so VO+Command+Shift+H
		// finds no heading before it.
		{"VO+Command+Shift+H", []string{"Mid", "heading level 2", onPage("heading level 2")}},
		{"VO+Command+Shift+H", []string{"Top", "heading level 1", onPage("heading level 1")}},
		{"VO+F", []string{"Find"}},
		{"VO+ArrowDown", []string{voSoundBoundary}},
		{"VO+ArrowUp", []string{"two"}},
		{"VO+ArrowUp", []string{voSoundBoundary}},
		{"Escape", nil},
		{"VO+Command+Shift+H", []string{voSoundNotFound}},
	})
	if got := takePageKeys(t, b); len(got) != 0 {
		t.Errorf("the page got %q, want nothing", got)
	}

	// In browse mode VoiceOver's keys work as in focus mode, NVDA saying
	// nothing for them, and NVDA's letters are as they were.
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	nvda, vo, results := browseStep(t, b, press("VO+Command+H"))
	if len(nvda) != 0 || len(vo) == 0 || vo[0] != "Mid" || len(results) != 1 || strings.Contains(results[0], "VoiceOver is off") {
		t.Errorf("VO+Command+H in browse mode: NVDA %q, VoiceOver %q, results %q", nvda, vo, results)
	}
	if nvda, _, _ := browseStep(t, b, press("h")); !reflect.DeepEqual(nvda, []string{"Mid", "heading", "level 2"}) {
		t.Errorf("h in browse mode: NVDA %q", nvda)
	}

	// The find commands match what Chrome hands VoiceOver for each search
	// key (PredicateForSearchKey, browser_accessibility_cocoa.mm): G is
	// IsImageOrVideo (a video, a named canvas), X IsList (a <dl>, a
	// listbox), J the control predicate (IsControl, or any focusable node
	// but a link: a <div tabindex=0>, a <summary>, a switch), L IsLink (a
	// doc-noteref), W any blockquote, M only from a heading itself; P, E, C,
	// K and O have no predicate, so they move to the next item of any kind.
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	// The video has a source (silent audio), so Chrome names it and gives it
	// a line, as a page's video would.
	wav := "data:audio/wav;base64," + base64.StdEncoding.EncodeToString(silenceWAV())
	do(t, b, js(`document.body.innerHTML = '<h2>Alpha</h2>'
		+ '<p>Lead <a href="#q" role="doc-noteref">1</a> text</p>'
		+ '<video controls aria-label="Clip" src="`+wav+`" width="100" height="50"></video>'
		+ '<canvas aria-label="Chart" width="10" height="10"></canvas>'
		+ '<dl><dt>Term</dt><dd>Meaning</dd></dl>'
		+ '<div role="listbox" aria-label="Fruits"><div role="option">Apple</div></div>'
		+ '<div tabindex="0">Card</div>'
		+ '<details><summary>More</summary><p>Hidden</p></details>'
		+ '<button role="switch" aria-checked="false">Wifi</button>'
		+ '<blockquote id="q"><p>Quoted</p></blockquote>'
		+ '<h2>Beta</h2><p>Last words</p>'`))
	if _, err := b.active.Evaluate(`() => new Promise((ok) => { const v = document.querySelector('video'); if (v.readyState >= 1) ok(); else v.addEventListener('loadedmetadata', ok, { once: true }); })`); err != nil {
		t.Fatal(err)
	}
	TakeAnnouncements(b)
	// Focus follows the cursor onto the link, the video and the controls;
	// NVDA words the focus change its own way, so only VoiceOver is checked.
	summary := []string{"More", "collapsed", "summary", "group", "You are currently on a summary, inside of a group.", "To expand or collapse this disclosure triangle, press Control-Option-Space."}
	wifi := []string{"Wifi", "off", "switch", onPage("switch"), checkboxHint}
	for _, c := range []voKeyStep{
		{"VO+Command+H", []string{"Alpha", "heading level 2", onPage("heading level 2")}},
		// M from a heading: the next heading of its level.
		{"VO+Command+M", []string{"Beta", "heading level 2", onPage("heading level 2")}},
		{"VO+Command+Shift+H", []string{"Alpha", "heading level 2", onPage("heading level 2")}},
		// L: a doc-noteref link is a link (IsLink).
		{"VO+Command+L", []string{"1", "note reference", onPage("note reference")}},
		// M off a heading (the cursor's item is the link): nothing to match.
		{"VO+Command+M", []string{voSoundNotFound}},
		// G: the video, then the named canvas.
		{"VO+Command+G", []string{"Clip", "group", onPage("group")}},
		{"VO+Command+G", []string{"Chart"}},
		{"VO+Command+Shift+G", []string{"Clip"}},
		// X: the <dl>, then the listbox.
		{"VO+Command+X", []string{"Term Meaning"}},
		{"VO+Command+X", []string{"Fruits", "list box", onPage("list box"), "To enter this list box, press Control-Option-Shift-Down Arrow."}},
		// J: the focusable <div>, the <summary>, the switch.
		{"VO+Command+J", []string{"Card"}},
		{"VO+Command+J", summary},
		{"VO+Command+J", wifi},
		{"VO+Command+Shift+J", summary},
		// Single-key b: the switch (Chromium's button predicate), not the
		// <summary>, which is a "button" to NVDA.
		{"VO+Q", []string{"Single-Key Quick Nav on"}},
		{"b", wifi},
		{"VO+Q", []string{"Single-Key Quick Nav off"}},
		// W from outside any blockquote: the next blockquote.
		{"VO+Command+W", []string{"Quoted"}},
		// P, E, C, K, O: the next (previous) item of any kind, into the
		// blockquote first.
		{"VO+Command+P", []string{"Quoted"}},
		{"VO+Command+E", []string{"Beta", "heading level 2", onPage("heading level 2")}},
		{"VO+Command+C", []string{"Last words"}},
		{"VO+Command+K", []string{voSoundNotFound}},
		{"VO+Command+Shift+O", []string{"Beta", "heading level 2", onPage("heading level 2")}},
		{"VO+Command+Shift+W", []string{"Quoted"}},
	} {
		if _, vo, _ := browseStep(t, b, press(c.key)); !reflect.DeepEqual(vo, c.want) {
			t.Errorf("%s: VoiceOver %q, want %q", c.key, vo, c.want)
		}
	}
	if got := takePageKeys(t, b); len(got) != 0 {
		t.Errorf("the page got %q, want nothing", got)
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
	// A link, landmarks, an image and more controls, after the last heading.
	do(t, b, js(`document.body.insertAdjacentHTML('beforeend', '<a href="/y">Read more</a><nav aria-label="Site"><p>Menu text</p></nav>'
		+ '<img alt="Acme Logo" width="1" height="1" src="data:image/gif;base64,R0lGODlhAQABAAAAACw="><canvas>Chart fallback</canvas>'
		+ '<input type="checkbox" aria-label="Agree"><input type="search" aria-label="Find">'
		+ '<footer><p>Small print</p></footer>')`))
	TakeAnnouncements(b)
	voSteps(t, b, []voKeyStep{
		{"VO+Q", []string{"Single-Key Quick Nav on"}},
		{"b", []string{"Save", "button", onPage("button"), buttonHint}},
		{"b", []string{"Cancel", "button", onPage("button"), buttonHint}},
		{"b", []string{voSoundNotFound}},
		{"Shift+B", []string{"Save", "button", onPage("button"), buttonHint}},
		{"!", []string{"Top", "heading level 1", onPage("heading level 1")}},
		{"2", []string{"Mid", "heading level 2", onPage("heading level 2")}},
		{"l", []string{"Go there", "link", onPage("link"), linkHint}},
		// m: the next item of the cursor's kind, a link, past Cancel, Note and the
		// End heading; Shift+M back. VO+Command+M stays heading of the same level.
		{"m", []string{"Read more", "link", onPage("link"), linkHint}},
		{"Shift+M", []string{"Go there", "link", onPage("link"), linkHint}},
		{"z", nil}, // no command, kept from the page
		{"7", nil}, // VoiceOver's heading levels stop at 6 (NVDA's browse mode goes to 9)
	})
	if _, vo, _ := browseStep(t, b, typeKeys("h")); !reflect.DeepEqual(vo, []string{"End", "heading level 2", onPage("heading level 2")}) {
		t.Errorf("typed h: VoiceOver %q", vo)
	}
	// Single-key Quick Nav's own letters: w landmark, s static text, i image,
	// c form control, r text field (not the find commands' blockquote,
	// item of the same type, italic text and style change). A landmark's hint
	// has VoiceOver in it already (inLandmark).
	voSteps(t, b, []voKeyStep{
		{"w", []string{"Site", "navigation", inLandmark("navigation")}},
		{"s", []string{"Menu text"}},
		// Past the last heading, off one: h says "Heading not found", and
		// the cursor stays; a heading level keeps the not-found sound.
		{"h", []string{"Heading not found"}},
		{"2", []string{voSoundNotFound}},
		{"w", []string{"content information", inLandmark("content information")}},
		{"w", []string{voSoundNotFound}},
		{"Shift+W", []string{"Site", "navigation", inLandmark("navigation")}},
		{"i", []string{"Acme Logo", "image", onPage("image")}},
		{"i", []string{"Chart fallback"}}, // the canvas with fallback content, as the rotor's Images lists it, read as its text
	})
	// Focus follows the cursor onto the controls; NVDA words the focus
	// change its own way.
	for _, c := range []voKeyStep{
		{"c", []string{"Agree", "unchecked", "checkbox", onPage("checkbox"), checkboxHint}},
		{"r", []string{"Find", "search text field", onPage("search text field"), fieldHint}},
	} {
		if _, vo, _ := browseStep(t, b, press(c.key)); !reflect.DeepEqual(vo, c.want) {
			t.Errorf("%s: VoiceOver %q, want %q", c.key, vo, c.want)
		}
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
	// With "Always allow typing in text fields" off, single-key Quick Nav
	// takes a text field's letters too: h moves to the next heading and the
	// page gets nothing, and the type action goes through VoiceOver key by
	// key. Once VoiceOver interacts with the field (VO+Shift+ArrowDown),
	// letters type again.
	SetVoiceOverQuickNavTyping(b, false)
	refocus := func() {
		do(t, b, js(`document.activeElement.blur()`))
		do(t, b, click("#f"))
		TakeAnnouncements(b)
		takePageKeys(t, b)
	}
	refocus()
	if _, vo, _ := browseStep(t, b, press("h")); !reflect.DeepEqual(vo, []string{"End", "heading level 2", onPage("heading level 2")}) {
		t.Errorf("h in a text field, typing not always allowed: VoiceOver %q", vo)
	}
	if got := takePageKeys(t, b); len(got) != 0 {
		t.Errorf("h in a text field, typing not always allowed: the page got %q, want nothing", got)
	}
	refocus()
	if _, _, res := browseStep(t, b, typeKeys("h")); len(res) != 1 || !strings.HasPrefix(res[0], "VoiceOver took 1 of the typed characters") {
		t.Errorf("typing h in a text field, typing not always allowed: results %q", res)
	}
	if got := takePageKeys(t, b); len(got) != 0 {
		t.Errorf("typing h in a text field, typing not always allowed: the page got %q, want nothing", got)
	}
	refocus()
	if _, vo, _ := browseStep(t, b, press("VO+Shift+ArrowDown")); len(vo) == 0 || vo[0] != voSoundInteract {
		t.Errorf("VO+Shift+ArrowDown on the text field: VoiceOver %q", vo)
	}
	browseStep(t, b, press("b"))
	if _, _, res := browseStep(t, b, typeKeys("h")); len(res) != 0 {
		t.Errorf("typing h while interacting with the field: results %q", res)
	}
	if got := takePageKeys(t, b); !reflect.DeepEqual(got, []string{"b", "h"}) {
		t.Errorf("b and h typed while interacting with the field: the page got %q", got)
	}
	browseStep(t, b, press("VO+Shift+ArrowUp"))
	SetVoiceOverQuickNavTyping(b, true)
	takePageKeys(t, b)
	// In a role="application" the page handles its own keys: with "Always
	// allow keyboard commands to navigate websites" off (the default) Quick
	// Nav leaves letters to it; with it on, Quick Nav takes them.
	do(t, b, js(`document.body.insertAdjacentHTML('beforeend', '<div role="application" aria-label="Editor"><button id="tool">Tool</button></div>');
		document.getElementById('tool').focus()`))
	TakeAnnouncements(b)
	if _, vo, _ := browseStep(t, b, press("b")); len(vo) != 0 {
		t.Errorf("b in an application: VoiceOver %q, want nothing", vo)
	}
	if got := takePageKeys(t, b); !reflect.DeepEqual(got, []string{"b"}) {
		t.Errorf("b in an application: the page got %q", got)
	}
	SetVoiceOverAlwaysAllowKeyboardNav(b, true)
	browseStep(t, b, press("b"))
	if got := takePageKeys(t, b); len(got) != 0 {
		t.Errorf("b in an application with the setting on: the page got %q, want nothing", got)
	}
	// Typed characters follow the same rule.
	SetVoiceOverAlwaysAllowKeyboardNav(b, false)
	takePageKeys(t, b)
	if _, vo, res := browseStep(t, b, typeKeys("hb")); len(vo) != 0 || len(res) != 0 {
		t.Errorf("typing hb in an application: VoiceOver %q, results %q, want nothing", vo, res)
	}
	if got := takePageKeys(t, b); !reflect.DeepEqual(got, []string{"h", "b"}) {
		t.Errorf("typing hb in an application: the page got %q", got)
	}
	SetVoiceOverAlwaysAllowKeyboardNav(b, true)
	if _, _, res := browseStep(t, b, typeKeys("hb")); len(res) != 1 || !strings.HasPrefix(res[0], "VoiceOver took 2 of the typed characters") {
		t.Errorf("typing hb in an application with the setting on: results %q", res)
	}
	if got := takePageKeys(t, b); len(got) != 0 {
		t.Errorf("typing hb in an application with the setting on: the page got %q, want nothing", got)
	}
	SetVoiceOverAlwaysAllowKeyboardNav(b, false)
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

	// b follows Chromium's button predicate, which has the switch; g its
	// graphic predicate (IsImageOrVideo), which has the video.
	wav := "data:audio/wav;base64," + base64.StdEncoding.EncodeToString(silenceWAV())
	do(t, b, js(`document.querySelector('h1').insertAdjacentHTML('afterend', '<button role="switch" aria-checked="true">Dark mode</button>'
		+ '<video controls aria-label="Trailer" src="`+wav+`" width="100" height="50"></video>')`))
	if _, err := b.active.Evaluate(`() => new Promise((ok) => { const v = document.querySelector('video'); if (v.readyState >= 1) ok(); else v.addEventListener('loadedmetadata', ok, { once: true }); })`); err != nil {
		t.Fatal(err)
	}
	TakeAnnouncements(b)
	for _, c := range []voKeyStep{
		{"VO+Q", []string{"Single-Key Quick Nav on"}},
		{"VO+Home", nil},
		{"b", []string{"Dark mode", "on", "switch", onPage("switch"), checkboxHint}},
		{"g", []string{"Trailer", "group", onPage("group")}},
		{"VO+Q", []string{"Single-Key Quick Nav off"}},
	} {
		if _, vo, _ := browseStep(t, b, press(c.key)); c.want != nil && !reflect.DeepEqual(vo, c.want) {
			t.Errorf("%s: VoiceOver %q, want %q", c.key, vo, c.want)
		}
	}
}

// VO+Shift+Q (or Left and Right arrows together) turns arrow-key Quick Nav
// on: Left / Right are VO-Left / VO-Right (into a group as they come to
// it), Shift+Left / Shift+Right VO-Shift-Left / Right, Right+Down / Left+Down
// VO-Shift-Down / VO-Shift-Up, Up+Down VO-Space; Up / Down move by the
// rotor (on Headings until it is turned) as VO+Command+ArrowDown / ArrowUp
// do, Left+Up / Right+Up turn it; the arrows don't reach the page.
func TestE2EVoiceOverArrowQuickNav(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(voicePage))
	TakeAnnouncements(b)
	voSteps(t, b, []voKeyStep{
		{"VO+Shift+Q", []string{"Quick Nav on"}},
		{"ArrowRight", []string{"Top", "heading level 1", onPage("heading level 1")}},
		{"ArrowRight", []string{"Intro"}},
		{"ArrowRight", []string{"strong"}},
		{"ArrowLeft", []string{"Intro"}},
		{"ArrowDown", []string{"Mid heading level 2", onPage("heading level 2")}}, // the rotor's Headings, worded as its items are
		{"ArrowRight", []string{"list", "2 items", onPage("list"), listHint}},
		{"ArrowRight", []string{"bullet", "One", "1 of 2"}}, // into the list: VoiceOver interacts with it automatically
		{"ArrowRight", []string{"bullet", "Two", "2 of 2"}},
		{"ArrowLeft+ArrowDown", []string{voSoundStopInteracting, "out of list"}}, // VO-Shift-Up
		{"Shift+ArrowLeft", []string{"Mid", "heading level 2", onPage("heading level 2")}},
		{"Shift+ArrowRight", []string{"list", "2 items", onPage("list"), listHint}},    // VO-Shift-Right: onto the list, not into it
		{"ArrowRight+ArrowDown", []string{voSoundInteract, "bullet", "One", "1 of 2"}}, // VO-Shift-Down: interacting with the list
		{"ArrowLeft+ArrowDown", []string{voSoundStopInteracting, "out of list"}},
		{"ArrowRight+ArrowUp", []string{"Links"}},
		{"ArrowLeft+ArrowUp", []string{"Headings"}},
		{"ArrowLeft+ArrowUp", []string{"Articles"}}, // round to the last of the rotor's lists, empty here
		// The control after the list: focus follows the cursor onto it.
		{"VO+Command+J", []string{"Cancel", "button", onPage("button"), buttonHint}},
		{"ArrowUp+ArrowDown", nil}, // VO-Space presses it
	})
	if got := takePageKeys(t, b); len(got) != 0 {
		t.Errorf("the page got %q, want nothing", got)
	}
	if got := activeText(t, b); got != "Cancel" {
		t.Errorf("focus on %q, want the Cancel button", got)
	}
	// A list box handles its own arrows: with "Always allow keyboard
	// commands to navigate websites" off (the default) Quick Nav leaves
	// ArrowDown to it, and both readers hear the new option as with Quick
	// Nav off.
	do(t, b, js(`document.body.insertAdjacentHTML('beforeend', '<div role="listbox" id="lb" tabindex="0" aria-label="Fruit" aria-activedescendant="o1">'
		+ '<div role="option" id="o1" aria-selected="true">Apple</div><div role="option" id="o2" aria-selected="false">Banana</div></div>');
		const lb = document.getElementById('lb');
		lb.addEventListener('keydown', (e) => {
			const opts = Array.from(lb.children);
			const i = opts.findIndex((o) => o.id === lb.getAttribute('aria-activedescendant'));
			const j = e.key === 'ArrowDown' ? Math.min(i + 1, opts.length - 1) : e.key === 'ArrowUp' ? Math.max(i - 1, 0) : -1;
			if (j < 0) return;
			opts.forEach((o, k) => o.setAttribute('aria-selected', String(k === j)));
			lb.setAttribute('aria-activedescendant', opts[j].id);
			e.preventDefault();
		});
		lb.focus();`))
	TakeAnnouncements(b)
	takePageKeys(t, b)
	nvda, vo, _ := browseStep(t, b, press("ArrowDown"))
	if !slices.Contains(nvda, "Banana") || !slices.Contains(vo, "Banana") {
		t.Errorf("ArrowDown in the list box: NVDA %q, VoiceOver %q; want both to say Banana", nvda, vo)
	}
	if got := takePageKeys(t, b); !reflect.DeepEqual(got, []string{"ArrowDown"}) {
		t.Errorf("ArrowDown in the list box: the page got %q", got)
	}
	// With the setting on, Quick Nav takes it: Up moves by the rotor, here
	// back on Headings.
	SetVoiceOverAlwaysAllowKeyboardNav(b, true)
	voSteps(t, b, []voKeyStep{
		{"ArrowRight+ArrowUp", []string{"Headings"}},
		{"ArrowUp", []string{"End heading level 2", onPage("heading level 2")}},
	})
	if got := takePageKeys(t, b); len(got) != 0 {
		t.Errorf("ArrowUp with the setting on: the page got %q, want nothing", got)
	}
	voSteps(t, b, []voKeyStep{{"ArrowLeft+ArrowRight", []string{"Quick Nav off"}}})
	browseStep(t, b, press("ArrowRight"))
	if got := takePageKeys(t, b); !reflect.DeepEqual(got, []string{"ArrowRight"}) {
		t.Errorf("ArrowRight with Quick Nav off: the page got %q", got)
	}
	// "Left and right arrow keys": single-key Quick Nav, both, or nothing.
	SetVoiceOverQuickNavLeftRight(b, preset.VoiceOverLeftRightSingle)
	voSteps(t, b, []voKeyStep{
		{"ArrowLeft+ArrowRight", []string{"Single-Key Quick Nav on"}},
		{"ArrowLeft+ArrowRight", []string{"Single-Key Quick Nav off"}},
	})
	SetVoiceOverQuickNavLeftRight(b, preset.VoiceOverLeftRightBoth)
	voSteps(t, b, []voKeyStep{{"ArrowLeft+ArrowRight", []string{"Quick Nav on"}}})
	takePageKeys(t, b)
	if _, vo, _ := browseStep(t, b, press("h")); len(vo) == 0 || len(takePageKeys(t, b)) != 0 {
		t.Errorf("h with both Quick Navs on: VoiceOver %q, or the page got it", vo)
	}
	voSteps(t, b, []voKeyStep{{"ArrowLeft+ArrowRight", []string{"Quick Nav off"}}})
	takePageKeys(t, b)
	browseStep(t, b, press("h"))
	if got := takePageKeys(t, b); !reflect.DeepEqual(got, []string{"h"}) {
		t.Errorf("h with both Quick Navs off: the page got %q", got)
	}
	SetVoiceOverQuickNavLeftRight(b, preset.VoiceOverLeftRightNothing)
	if _, vo, _ := browseStep(t, b, press("ArrowLeft+ArrowRight")); len(vo) != 0 {
		t.Errorf("Left+Right doing nothing: VoiceOver %q", vo)
	}
	if got := takePageKeys(t, b); len(got) == 0 {
		t.Error("Left+Right doing nothing, Quick Nav off: the page got nothing")
	}
	voSteps(t, b, []voKeyStep{
		{"VO+Shift+Q", []string{"Quick Nav on"}},
		{"ArrowLeft+ArrowRight", nil},
	})
	if got := takePageKeys(t, b); len(got) != 0 {
		t.Errorf("Left+Right doing nothing, arrow-key Quick Nav on: the page got %q", got)
	}
	// "When toggling Quick Nav" at Play Tone: tones, not words, which "Mute
	// sound effects" mutes.
	SetVoiceOverQuickNavLeftRight(b, "")
	SetVoiceOverQuickNavToggleTone(b, true)
	voSteps(t, b, []voKeyStep{
		{"VO+Shift+Q", []string{"(sound: quick nav off)"}},
		{"VO+Q", []string{"(sound: quick nav on)"}},
		{"VO+Q", []string{"(sound: quick nav off)"}},
		{"ArrowLeft+ArrowRight", []string{"(sound: quick nav on)"}},
	})
	SetVoiceOverMuteSounds(b, true)
	if _, vo, res := browseStep(t, b, press("ArrowLeft+ArrowRight")); len(vo) != 0 || len(res) != 1 || !strings.Contains(res[0], "arrow-key Quick Nav off") {
		t.Errorf("Left+Right with the tone muted: VoiceOver %q, results %q", vo, res)
	}
	SetVoiceOverMuteSounds(b, false)
	SetVoiceOverQuickNavToggleTone(b, false)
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
		{"ArrowRight", []string{"Skip to content", "link", onPage("link"), linkHint}},
	})
	browseStep(t, b, press("ArrowUp+ArrowDown")) // pressed: the URL is …#main
	voSteps(t, b, []voKeyStep{{"ArrowRight", []string{"After the heading"}}})
}

// Likewise with the VoiceOver cursor's own keys: VO-Space follows a skip
// link, and the next VO-Right reads on from its target. VoiceOver says
// nothing as it follows it; NVDA, in focus mode, reads the target's line
// (Chromium's scroll to it, see scrollanchor.go).
func TestE2EVoiceOverCursorSamePageLink(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<a href="#main">Skip to content</a>'
		+ '<p>One</p><p>Two</p><p>Three</p>'
		+ '<h2 id="main">Content</h2><p>After the heading</p>'`))
	TakeAnnouncements(b)
	voSteps(t, b, []voKeyStep{{"VO+ArrowRight", []string{"Skip to content", "link", onPage("link"), linkHint}}})
	// Follows the link: the URL is …#main. The heading can't take focus, so
	// Chrome clears it (from the link clicked): NVDA says the document.
	if nvda, vo, _ := browseStep(t, b, press("VO+Space")); !sameSpeech(vo, []string{"Blank", "web content"}) || !reflect.DeepEqual(nvda, []string{"heading", "level 2", "Content", "Blank", "document"}) {
		t.Errorf("VO+Space: VoiceOver %q, NVDA %q; want VoiceOver the page (focus cleared), NVDA the heading's line and the document", vo, nvda)
	}
	voSteps(t, b, []voKeyStep{{"VO+ArrowRight", []string{"After the heading"}}})
}

// voPage's images are 10x10, below Chrome's 16x16 for an image it annotates
// (voimage.go). The one without alt text is skipped by the VoiceOver cursor
// under Navigate Images' default, and alt="Logo", a name made of Chrome's
// image stopwords, stays an "image" (TestE2EVoiceOverUnlabeledImage has
// bigger ones).
const voPage = `<!doctype html><title>Shop</title>
<h1>Welcome</h1>
<p>Fresh fruit daily. Order today.</p>
<img alt="Logo" src="data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='10' height='10'/%3E">
<ul><li>Apples</li><li>Pears</li></ul>
<img src="data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='10' height='10'/%3E">
<a href="#top">Top</a>
<button onclick="document.title = 'Clicked'" onpointerup="window.pointerUps = (window.pointerUps || 0) + 1" ondblclick="window.dblclicked = true">Go</button>`

func voServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(voPage))
	}))
	t.Cleanup(srv.Close)
	return srv
}

// activeText is the text of the page's focused element, "" for none.
func activeText(t *testing.T, b *Browser) string {
	t.Helper()
	v, err := b.active.Evaluate(`() => document.activeElement && document.activeElement !== document.body ? document.activeElement.textContent : ''`)
	if err != nil {
		t.Fatal(err)
	}
	s, _ := v.(string)
	return s
}

// The VoiceOver cursor reads the page item by item in DOM order (VO-Right,
// VO-Left), text and images included; interacts with a list
// (VO-Shift-Down / Up); moves focus to a focusable item it lands on; and
// VO-Space clicks. NVDA hears none of the VO keys, and none reach the page.
func TestE2EVoiceOverCursor(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, voServer(t), "/")
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"VO+ArrowRight", []string{"Welcome", "heading level 1", onPage("heading level 1")}},
		{"VO+ArrowRight", []string{"Fresh fruit daily. Order today."}},
		{"VO+ArrowRight", []string{"Logo", "image", onPage("image")}},
		{"VO+ArrowRight", []string{"list", "2 items", onPage("list"), listHint}},
		{"VO+ArrowRight", []string{"bullet", "Apples", "1 of 2"}}, // into the list: VoiceOver interacts automatically
		{"VO+ArrowRight", []string{"bullet", "Pears", "2 of 2"}},
		{"VO+ArrowLeft", []string{"bullet", "Apples", "1 of 2"}},
		{"VO+ArrowLeft", []string{"list", "2 items", onPage("list"), listHint}},
		{"VO+ArrowLeft", []string{"Logo", "image", onPage("image")}},
		{"VO+Shift+ArrowRight", []string{"list", "2 items", onPage("list"), listHint}}, // onto the list, not into it
		{"VO+Shift+ArrowDown", []string{voSoundInteract, "bullet", "Apples", "1 of 2"}},
		{"VO+Shift+ArrowRight", []string{"bullet", "Pears", "2 of 2"}},
		{"VO+Shift+ArrowRight", []string{voSoundBoundary}}, // the last item in the list: VO-Shift-Right doesn't leave it
		{"VO+Shift+ArrowUp", []string{voSoundStopInteracting, "out of list"}},
		{"VO+Shift+ArrowLeft", []string{"Logo", "image", onPage("image")}},
		{"VO+ArrowRight", []string{"list", "2 items", onPage("list"), listHint}},
	} {
		nvda, vo, results := browseStep(t, b, press(c.key))
		if len(nvda) != 0 {
			t.Errorf("%s: NVDA said %q, want nothing", c.key, nvda)
		}
		if !reflect.DeepEqual(vo, c.want) && !(len(vo) == 0 && len(c.want) == 0) {
			t.Errorf("%s: VoiceOver %q, want %q", c.key, vo, c.want)
		}
		if len(results) != 1 || !strings.Contains(results[0], "didn't reach the page") {
			t.Errorf("%s: result %q", c.key, results)
		}
	}
	// Keyboard focus follows the VoiceOver cursor: the link is focused, and
	// the focus change is announced by both readers, as the rotor's are,
	// VoiceOver adding the link's hint after its pause. VO-Shift-Right steps
	// over the list, and the image with no alt text isn't an item.
	nvda, vo, _ := browseStep(t, b, press("VO+Shift+ArrowRight"))
	if !reflect.DeepEqual(nvda, []string{"Top", "link"}) || !reflect.DeepEqual(vo, []string{"Top", "link", onPage("link"), linkHint}) {
		t.Errorf("onto the link: NVDA %q, VoiceOver %q, want \"Top\", \"link\", VoiceOver then the hint", nvda, vo)
	}
	if got := activeText(t, b); got != "Top" {
		t.Errorf("focus on %q, want the link", got)
	}
	// VO-Left goes back into the list at its last item, over the image.
	if nvda, vo, _ := browseStep(t, b, press("VO+ArrowLeft")); len(nvda) != 0 || !reflect.DeepEqual(vo, []string{"bullet", "Pears", "2 of 2"}) {
		t.Errorf("VO+ArrowLeft from the link: NVDA %q, VoiceOver %q, want \"Pears\", \"2 of 2\"", nvda, vo)
	}
	// Out of the list after its last item, over the image, onto the link.
	if nvda, vo, _ := browseStep(t, b, press("VO+ArrowRight")); len(nvda) != 0 || !reflect.DeepEqual(vo, []string{"Top", "link", onPage("link"), linkHint}) {
		t.Errorf("VO+ArrowRight from the list's last item: NVDA %q, VoiceOver %q, want \"Top\", \"link\", the hint", nvda, vo)
	}
	// The VoiceOver cursor follows keyboard focus: Tab moves focus to the
	// button, VO-Space clicks it.
	browseStep(t, b, press("Tab"))
	if nvda, vo, _ := browseStep(t, b, press("VO+Space")); len(nvda) != 0 || len(vo) != 0 {
		t.Errorf("VO+Space: NVDA %q, VoiceOver %q", nvda, vo)
	}
	if title, _ := b.active.Title(); title != "Clicked" {
		t.Errorf("VO+Space: title %q, want the button clicked", title)
	}
	if nvda, vo, _ := browseStep(t, b, press("VO+ArrowLeft")); !reflect.DeepEqual(nvda, []string{"Top", "link"}) || !reflect.DeepEqual(vo, []string{"Top", "link", onPage("link"), linkHint}) {
		t.Errorf("VO+ArrowLeft from the button: NVDA %q, VoiceOver %q, want \"Top\", \"link\", VoiceOver then the hint", nvda, vo)
	}
	// VO+B reads from the top of the page to the cursor, which stays there:
	// VO+ArrowRight goes on from the link.
	want := []string{"Welcome", "heading level 1", "Fresh fruit daily. Order today.", "Logo", "image", "list", "2 items", "bullet", "Apples", "1 of 2", "bullet", "Pears", "2 of 2", "Top", "link"}
	if nvda, vo, _ := browseStep(t, b, press("VO+B")); len(nvda) != 0 || !reflect.DeepEqual(vo, want) {
		t.Errorf("VO+B: NVDA %q, VoiceOver %q, want %q", nvda, vo, want)
	}
	// The item the cursor lands on says its aria-keyshortcuts last, before
	// the hint, its "+" said by the punctuation level.
	if _, err := b.active.Evaluate(`() => document.querySelector('button').setAttribute('aria-keyshortcuts', 'Alt+G')`); err != nil {
		t.Fatal(err)
	}
	if _, vo, _ := browseStep(t, b, press("VO+ArrowRight")); !reflect.DeepEqual(vo, []string{"Go", "button", "Alt plus G", onPage("button"), buttonHint}) {
		t.Errorf("VO+ArrowRight after VO+B: VoiceOver %q, want the button after the link, with its shortcut", vo)
	}
	if _, err := b.active.Evaluate(`() => document.querySelector('button').removeAttribute('aria-keyshortcuts')`); err != nil {
		t.Fatal(err)
	}
	// Off a table and a control VoiceOver interacts with, VO-Up / VO-Down
	// move by the rotor's current list in DOM order ("Moving up and down in
	// DOM mode is based on items included in the VoiceOver rotor"), as
	// VO-Command-Up / Down do: before any list is chosen, Headings. Up from
	// the button to the heading; with none that way VoiceOver plays its
	// not-found sound. NVDA hears none of it.
	for _, c := range []struct {
		key    string
		want   []string
		result string
	}{
		{"VO+ArrowUp", []string{"Welcome heading level 1", onPage("heading level 1")}, "previous item of its Headings list"},
		{"VO+ArrowUp", []string{voSoundNotFound}, "no previous item"},
		{"VO+ArrowDown", []string{voSoundNotFound}, "no next item"},
	} {
		nvda, vo, results := browseStep(t, b, press(c.key))
		if len(nvda) != 0 || !sameSpeech(vo, c.want) || len(results) != 1 || !strings.Contains(results[0], c.result) || !strings.Contains(results[0], "didn't reach the page") {
			t.Errorf("%s: NVDA %q, VoiceOver %q, results %q; want VoiceOver %q, %q", c.key, nvda, vo, results, c.want, c.result)
		}
	}
	// With the rotor on Links, VO-Down goes to the next link, focused as a
	// rotor jump focuses it; past the last link the not-found sound.
	if _, vo, _ := browseStep(t, b, press("VO+Command+ArrowRight")); !reflect.DeepEqual(vo, []string{"Links"}) {
		t.Errorf("VO+Command+ArrowRight: VoiceOver %q, want Links", vo)
	}
	if nvda, vo, _ := browseStep(t, b, press("VO+ArrowDown")); !reflect.DeepEqual(nvda, []string{"Top", "link"}) || !reflect.DeepEqual(vo, []string{"Top", "link", onPage("link"), linkHint}) {
		t.Errorf("VO+ArrowDown from the heading: NVDA %q, VoiceOver %q, want the link focused", nvda, vo)
	}
	if nvda, vo, results := browseStep(t, b, press("VO+ArrowDown")); len(nvda) != 0 || !reflect.DeepEqual(vo, []string{voSoundNotFound}) || len(results) != 1 || !strings.Contains(results[0], "no next item") {
		t.Errorf("VO+ArrowDown past the last link: NVDA %q, VoiceOver %q, results %q", nvda, vo, results)
	}
	// On the link, neither a group nor a control: VO+Shift+ArrowDown has
	// nothing to interact with.
	if nvda, vo, results := browseStep(t, b, press("VO+Shift+ArrowDown")); len(nvda) != 0 || len(vo) != 0 || len(results) != 1 || !strings.Contains(results[0], "isn't a group or a control") {
		t.Errorf("VO+Shift+ArrowDown on the link: NVDA %q, VoiceOver %q, results %q", nvda, vo, results)
	}
	// Apple's Fn spellings "on some keyboards" (cpvokys04): VO-Fn-Right
	// Arrow is VO-End, VO-Shift-Fn-Left Arrow VO-Shift-Home, VO-Command-Fn
	// Right / Left Arrow VO-Command-End / Home: handled, not "not simulated".
	for _, c := range []struct {
		key        string
		nvda, want []string
	}{
		{"VO+Fn+ArrowRight", []string{"Go", "button"}, []string{"Go", "button", onPage("button"), buttonHint}}, // focus moved
		{"VO+Shift+Fn+ArrowLeft", nil, []string{"Welcome", "heading level 1", onPage("heading level 1")}},
		{"VO+Command+Fn+ArrowRight", nil, []string{"Go", "button", onPage("button"), buttonHint}}, // focused already
		{"VO+Command+Fn+ArrowLeft", nil, []string{"Welcome", "heading level 1", onPage("heading level 1")}},
	} {
		nvda, vo, results := browseStep(t, b, press(c.key))
		if !reflect.DeepEqual(nvda, c.nvda) && !(len(nvda) == 0 && len(c.nvda) == 0) || !reflect.DeepEqual(vo, c.want) {
			t.Errorf("%s: NVDA %q, VoiceOver %q, want NVDA %q, VoiceOver %q", c.key, nvda, vo, c.nvda, c.want)
		}
		if len(results) != 1 || !strings.Contains(results[0], "didn't reach the page") || strings.Contains(results[0], "not simulated") {
			t.Errorf("%s: result %q, want it handled", c.key, results)
		}
	}

	// A deletion, an insertion, a highlight, a suggestion and a comment in
	// running text are items of their own, each its word before its text
	// (Chromium's AXGroup with AXDeleteStyleGroup / AXInsertStyleGroup, its
	// text annotations). As TetraLogical heard VoiceOver with Chrome: a
	// blockquote's content is read as normal text, no word, no group; a
	// named <output> is its value then "status", an unnamed one its value
	// alone; a titled <abbr> its title, "group", its text. NVDA hears none
	// of the VO keys.
	clickableCursor(t)

	runs := openAnnouncing(t, pageServer(t, `<!doctype html><title>Runs</title>
<p>Price <del>$10</del> <ins>$8</ins></p>
<p>Sale <mark>today</mark> <span role="suggestion"><span role="insertion">soon</span></span> <span role="comment">Nice</span></p>
<blockquote><p>Quoted</p></blockquote>
<p>After</p>
<p><label for="sum">Total</label> <output id="sum">42</output> <output>7</output></p>
<p>The <abbr title="World Health Organization">WHO</abbr> said</p>`), "/")
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"VO+ArrowRight", []string{"Price"}},
		{"VO+ArrowRight", []string{"deletion", "dollar sign 10"}}, // "$" by VoiceOver's punctuation level
		{"VO+ArrowRight", []string{"insertion", "dollar sign 8"}},
		{"VO+ArrowRight", []string{"Sale"}},
		{"VO+ArrowRight", []string{"highlighted", "today"}},
		{"VO+ArrowRight", []string{"suggestion", "insertion soon"}},
		{"VO+ArrowRight", []string{"comment", "Nice"}},
		{"VO+ArrowRight", []string{"Quoted"}},
		{"VO+ArrowRight", []string{"After"}},
		{"VO+ArrowLeft", []string{"Quoted"}},
		{"VO+ArrowLeft", []string{"comment", "Nice"}},
		{"VO+ArrowRight", []string{"Quoted"}},
		{"VO+ArrowRight", []string{"After"}},
		{"VO+ArrowRight", []string{"Total"}},
		{"VO+ArrowRight", []string{"42", "status", onPage("status")}},
		{"VO+ArrowRight", []string{"7"}},
		{"VO+ArrowRight", []string{"The"}},
		{"VO+ArrowRight", []string{"World Health Organization", "group", "WHO", onPage("group")}},
		{"VO+ArrowRight", []string{"said"}},
	} {
		nvda, vo, _ := browseStep(t, runs, press(c.key))
		if len(nvda) != 0 || !reflect.DeepEqual(vo, c.want) {
			t.Errorf("runs %s: NVDA %q, VoiceOver %q, want VoiceOver %q", c.key, nvda, vo, c.want)
		}
	}
	// VO-Command-Q / Shift-Q still find the blockquote, said as its text.
	if nvda, vo, _ := browseStep(t, runs, press("VO+Command+Shift+Q")); len(nvda) != 0 || !reflect.DeepEqual(vo, []string{"Quoted"}) {
		t.Errorf("runs VO+Command+Shift+Q: NVDA %q, VoiceOver %q, want VoiceOver [\"Quoted\"]", nvda, vo)
	}
	voCursorNbsp(t)
	// A list box's <optgroup> labelled by aria-label is said as its label,
	// "dimmed" (TetraLogical), with no hint; one labelled by its label
	// attribute stays a group.
	opts := openAnnouncing(t, pageServer(t, `<!doctype html><title>Options</title>
<select size="4" aria-label="Food"><optgroup aria-label="Fruit"><option>Apple</option></optgroup><optgroup label="Veg"><option>Leek</option></optgroup></select>`), "/")
	for _, want := range [][]string{
		{"Food", "list box", onPage("list box")},
		{"Fruit", "dimmed"},
		{"Apple", "1 of 1"},
		{"Veg", "group", onIn("group", "list box"), "To enter this group, press Control-Option-Shift-Down Arrow."},
	} {
		if _, vo, _ := browseStep(t, opts, press("VO+ArrowRight")); !reflect.DeepEqual(vo, want) {
			t.Errorf("options VO+ArrowRight: VoiceOver %q, want %q", vo, want)
		}
	}
	// A named <video> is its name, "group", then its controls; an unnamed
	// one is ignored, its controls read one by one (TetraLogical).
	wav := silenceWAV()
	media := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/silence.wav" {
			w.Header().Set("Content-Type", "audio/wav")
			w.Write(wav) //nolint:errcheck // the test page's media
			return
		}
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Videos</title>
<p>Before</p>
<video controls aria-label="Intro" src="/silence.wav" width="300" height="150"></video>
<p>Between</p>
<video controls src="/silence.wav" width="300" height="150"></video>`)
	}))
	t.Cleanup(media.Close)
	vids := openAnnouncing(t, media, "/")
	if _, err := vids.active.Evaluate(`() => Promise.all([...document.querySelectorAll('video')].map((v) => new Promise((ok) => { if (v.readyState >= 1) ok(); else v.addEventListener('loadedmetadata', ok, { once: true }); })))`); err != nil {
		t.Fatal(err)
	}
	browseStep(t, vids, press("VO+ArrowRight")) // Before
	if _, vo, _ := browseStep(t, vids, press("VO+ArrowRight")); len(vo) < 2 || !reflect.DeepEqual(vo[:2], []string{"Intro", "group"}) {
		t.Errorf("onto the named video: VoiceOver %q, want it to start \"Intro\", \"group\"", vo)
	}
	if _, vo, _ := browseStep(t, vids, press("VO+ArrowRight")); len(vo) < 2 || !reflect.DeepEqual(vo[:2], []string{"play", "button"}) {
		t.Errorf("into the named video: VoiceOver %q, want its play button", vo)
	}
	var heard [][]string
	for i := 0; i < 8; i++ {
		_, vo, _ := browseStep(t, vids, press("VO+ArrowRight"))
		heard = append(heard, vo)
	}
	between := slices.IndexFunc(heard, func(vo []string) bool { return slices.Equal(vo, []string{"Between"}) })
	if between < 0 || between+1 >= len(heard) || len(heard[between+1]) < 2 || !slices.Equal(heard[between+1][:2], []string{"play", "button"}) {
		t.Errorf("past the named video: VoiceOver %q, want \"Between\", then the unnamed video's play button", heard)
	}
	// As TetraLogical heard VoiceOver with Chrome: a named <audio> is its
	// name, "audio", then its controls; an <embed> and an <object> are each
	// a "frame", which VO-Command-F reaches; a named <canvas> is its name,
	// "image", an unnamed one's fallback content read in its place.
	md := openAnnouncing(t, mediaServer(t), "/")
	if _, err := md.active.Evaluate(`() => new Promise((ok) => { const a = document.querySelector('audio'); if (a.readyState >= 1) ok(); else a.addEventListener('loadedmetadata', ok, { once: true }); })`); err != nil {
		t.Fatal(err)
	}
	browseStep(t, md, press("VO+ArrowRight")) // Before
	if _, vo, _ := browseStep(t, md, press("VO+ArrowRight")); len(vo) < 2 || !reflect.DeepEqual(vo[:2], []string{"Podcast", "audio"}) {
		t.Errorf("onto the named audio: VoiceOver %q, want it to start \"Podcast\", \"audio\"", vo)
	}
	if _, vo, _ := browseStep(t, md, press("VO+ArrowRight")); len(vo) < 3 || !reflect.DeepEqual(vo[:3], []string{"play", "button", onIn("button", "audio")}) {
		t.Errorf("into the named audio: VoiceOver %q, want its play button, inside of an audio", vo)
	}
	heard = nil
	for i := 0; i < 12; i++ {
		_, vo, _ := browseStep(t, md, press("VO+ArrowRight"))
		heard = append(heard, vo)
	}
	starts := func(want ...string) bool {
		return slices.ContainsFunc(heard, func(vo []string) bool { return len(vo) >= len(want) && slices.Equal(vo[:len(want)], want) })
	}
	for _, want := range [][]string{{"Player", "frame"}, {"Movie", "frame"}, {"Chart", "image", onPage("image")}, {"Fallback text"}} {
		if !starts(want...) {
			t.Errorf("past the audio: VoiceOver %q, want an item starting %q", heard, want)
		}
	}
	if slices.ContainsFunc(heard, func(vo []string) bool { return slices.Contains(vo, "embedded object") || slices.Contains(vo, "canvas") }) {
		t.Errorf("past the audio: VoiceOver %q, want none of NVDA's words", heard)
	}
	browseStep(t, md, press("VO+Command+Home"))
	for _, want := range [][]string{{"Player frame"}, {"Movie frame"}, {voSoundNotFound}} {
		if nvda, vo, _ := browseStep(t, md, press("VO+Command+F")); len(nvda) != 0 || len(vo) < 1 || vo[0] != want[0] {
			t.Errorf("media VO+Command+F: NVDA %q, VoiceOver %q, want it to start %q", nvda, vo, want)
		}
	}
	// A date input is said once: focus speech says it, the cursor doesn't
	// say it again though VoiceOver's focus is its month spin button.
	dates := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Date</title><p>Before</p><input type="date" aria-label="Born"><p>After</p>`)
	}))
	t.Cleanup(dates.Close)
	dp := openAnnouncing(t, dates, "/")
	browseStep(t, dp, press("VO+ArrowRight")) // Before
	if _, vo, _ := browseStep(t, dp, press("VO+ArrowRight")); len(vo) < 2 || !reflect.DeepEqual(vo[:2], []string{"Born", "date picker"}) || slices.Index(vo[2:], "Born") >= 0 {
		t.Errorf("onto the date input: VoiceOver %q, want \"Born\", \"date picker\" once, then hints", vo)
	}
	// VO-L and VO-P say the same word before the run's text.
	browseStep(t, runs, press("VO+Home"), press("VO+ArrowRight"))
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"VO+L", []string{"deletion dollar sign 10"}},
		{"VO+P", []string{"Price deletion dollar sign 10 insertion dollar sign 8"}},
	} {
		nvda, vo, _ := browseStep(t, runs, press(c.key))
		if len(nvda) != 0 || !reflect.DeepEqual(vo, c.want) {
			t.Errorf("runs %s on the deletion: NVDA %q, VoiceOver %q, want VoiceOver %q", c.key, nvda, vo, c.want)
		}
	}

	// An ARIA slider and stepper: VO+Shift+ArrowDown interacts, the VO arrows
	// send them the arrow key Chromium synthesizes for its Increment /
	// Decrement action, and the new value is said as focus speech's value
	// change, heard by NVDA too; VO+Shift+ArrowUp stops interacting,
	// the cursor staying on the control. Moving the cursor off it stops
	// interacting too.
	b = openAnnouncing(t, pageServer(t, `<!doctype html><title>Controls</title>
<p>Before</p>
<div id="s" role="slider" tabindex="0" aria-label="Level" aria-valuemin="0" aria-valuemax="10" aria-valuenow="4"></div>
<div id="p" role="spinbutton" tabindex="0" aria-label="Seats" aria-valuemin="1" aria-valuemax="9" aria-valuenow="2"></div>
<script>
for (const el of document.querySelectorAll('[aria-valuenow]')) {
  el.addEventListener('keydown', (e) => {
    const step = { ArrowRight: 1, ArrowUp: 1, ArrowLeft: -1, ArrowDown: -1 }[e.key];
    if (!step) return;
    const v = Math.min(+el.getAttribute('aria-valuemax'), Math.max(+el.getAttribute('aria-valuemin'), +el.getAttribute('aria-valuenow') + step));
    el.setAttribute('aria-valuenow', String(v));
  });
}
</script>`), "/")
	browseStep(t, b, press("VO+ArrowRight"), press("VO+ArrowRight")) // Before, then the slider (focused)
	for _, c := range []struct {
		key    string
		want   []string
		result string
	}{
		{"VO+Shift+ArrowDown", []string{voSoundInteract}, "interacting with the control"},
		{"VO+ArrowUp", []string{"5"}, "increased"},
		{"VO+ArrowLeft", []string{"4"}, "decreased"},
		{"VO+Shift+ArrowUp", []string{voSoundStopInteracting, "out of slider"}, "stopped interacting"},
		{"VO+Shift+ArrowDown", []string{voSoundInteract}, "interacting with the control"},
		{"VO+Shift+ArrowRight", nil, ""},                // onto the stepper: no longer interacting with the slider
		{"VO+ArrowRight", nil, "didn't reach the page"}, // VO+ArrowRight moves the cursor again: the page's end
		{"VO+Shift+ArrowDown", []string{voSoundInteract}, "interacting with the control"},
		{"VO+ArrowDown", []string{"1"}, "decreased"},
		{"VO+ArrowDown", []string{}, "decreased"}, // at its minimum: no change, nothing said
		{"VO+Shift+ArrowUp", []string{voSoundStopInteracting, "out of stepper"}, "stopped interacting"},
	} {
		nvda, vo, results := browseStep(t, b, press(c.key))
		stepped := strings.HasPrefix(c.result, "increased") || strings.HasPrefix(c.result, "decreased")
		if stepped && !sameSpeech(nvda, c.want) || !stepped && len(nvda) != 0 && c.key != "VO+Shift+ArrowRight" {
			t.Errorf("controls %s: NVDA said %q, want %q for a step (the same), else nothing", c.key, nvda, c.want)
		}
		if c.want != nil && !sameSpeech(vo, c.want) || len(results) != 1 || !strings.Contains(results[0], c.result) {
			t.Errorf("controls %s: VoiceOver %q, results %q; want VoiceOver %q, %q", c.key, vo, results, c.want, c.result)
		}
	}
	if v, _ := b.active.Evaluate(`() => document.getElementById('s').getAttribute('aria-valuenow') + ',' + document.getElementById('p').getAttribute('aria-valuenow')`); v != "4,1" {
		t.Errorf("after interacting: values %v, want 4,1", v)
	}

	// A figure with no name (no aria-label, aria-labelledby or figcaption)
	// isn't said as one: its image is the item in its place (TetraLogical's
	// VoiceOver with Chrome). One named, or with a figcaption (a direct child
	// only, not through a wrapper), is a group, said "figure" (the caption isn't
	// its name), the container its items' hints name.
	figureHint := "To enter this figure, press Control-Option-Shift-Down Arrow."
	b = openAnnouncing(t, pageServer(t, `<!doctype html><title>Figures</title>
<p>Before</p>
<figure><img alt="Cat" src="c.png"></figure>
<figure><img alt="Dog" src="d.png"><figcaption>My cat</figcaption></figure>
<figure><a href="#go">Go</a></figure>
<figure><a href="#run">Run</a><figcaption>Steps</figcaption></figure>
<figure><div><figcaption>Wrapped</figcaption></div><a href="#wrap">Wrap</a></figure>`), "/")
	browseStep(t, b, press("VO+ArrowRight")) // Before
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"VO+ArrowRight", []string{"Cat", "image", onPage("image")}},
		{"VO+ArrowRight", []string{"figure", onPage("figure"), figureHint}},
		{"VO+ArrowRight", []string{"Dog", "image", onIn("image", "figure")}},
		{"VO+ArrowRight", []string{"My cat"}},
		{"VO+ArrowRight", []string{"Go", "link", onPage("link"), linkHint}},
		{"VO+ArrowRight", []string{"figure", onPage("figure"), figureHint}},
		{"VO+ArrowRight", []string{"figure", "Run", "link", onIn("link", "figure"), linkHint}},
		{"VO+ArrowRight", []string{"Steps"}},
		{"VO+ArrowRight", []string{"Wrapped"}},
		{"VO+ArrowRight", []string{"Wrap", "link", onPage("link"), linkHint}},
	} {
		nvda, vo, _ := browseStep(t, b, press(c.key))
		if !reflect.DeepEqual(vo, c.want) {
			t.Errorf("figures %s: NVDA %q, VoiceOver %q, want VoiceOver %q", c.key, nvda, vo, c.want)
		}
	}
	// Focus entering an unnamed figure says nothing for it; entering one
	// with a figcaption says "figure"; a wrapped figcaption doesn't count.
	for _, c := range []struct {
		sel  string
		want []string
	}{
		{`a[href="#go"]`, []string{"link", "Go"}},
		{`a[href="#run"]`, []string{"figure", "link", "Run"}},
		{`a[href="#wrap"]`, []string{"link", "Wrap"}},
	} {
		if err := b.active.Focus(c.sel); err != nil {
			t.Fatal(err)
		}
		_, vo, _ := browseStep(t, b)
		if len(vo) < len(c.want) || !reflect.DeepEqual(vo[:len(c.want)], c.want) {
			t.Errorf("focus %s: VoiceOver %q, want it to start %q", c.sel, vo, c.want)
		}
	}
}

// The VoiceOver cursor scrolls each item it lands on into view, focusable or
// not, as VoiceOver asks Chrome to (AXScrollToVisible): a paragraph far below
// the fold comes into view, its IntersectionObserver loads more text, which
// is a VoiceOver cursor item, and VO-Shift-W reads what is in view there,
// not the top of the page. The speech for the move doesn't change, and NVDA
// hears nothing.
func TestE2EVoiceOverCursorScrollsIntoView(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, `<!doctype html><title>Feed</title>
<h1>Top</h1>
<div style="height:3000px"></div>
<p id="far">Far below the fold.</p>
<div style="height:3000px"></div>
<script>
new IntersectionObserver((entries, obs) => {
  if (!entries.some((e) => e.isIntersecting)) return;
  obs.disconnect();
  const p = document.createElement('p');
  p.textContent = 'Loaded more.';
  document.getElementById('far').after(p);
}).observe(document.getElementById('far'));
</script>`), "/")
	if _, vo, _ := browseStep(t, b, press("VO+ArrowRight")); len(vo) == 0 || vo[0] != "Top" {
		t.Fatalf("VO+ArrowRight: VoiceOver %q, want the heading", vo)
	}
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
	if y := scrollY(); y != 0 {
		t.Fatalf("scrollY %v before the move, want 0", y)
	}
	nvda, vo, _ := browseStep(t, b, press("VO+ArrowRight"))
	if len(nvda) != 0 || !reflect.DeepEqual(vo, []string{"Far below the fold."}) {
		t.Errorf("VO+ArrowRight onto the paragraph: NVDA %q, VoiceOver %q, want the paragraph", nvda, vo)
	}
	if y := scrollY(); y <= 0 {
		t.Errorf("scrollY %v after VO+ArrowRight onto the paragraph, want it scrolled into view", y)
	}
	if v, _ := b.active.Evaluate(`() => document.activeElement === document.body`); v != true {
		t.Errorf("focus moved off the body: the scroll must not focus")
	}
	if nvda, vo, _ := browseStep(t, b, press("VO+ArrowRight")); len(nvda) != 0 || !reflect.DeepEqual(vo, []string{"Loaded more."}) {
		t.Errorf("VO+ArrowRight after the paragraph: NVDA %q, VoiceOver %q, want the text its observer loaded", nvda, vo)
	}
	nvda, vo, _ = browseStep(t, b, press("VO+Shift+W"))
	if len(nvda) != 0 || !reflect.DeepEqual(vo, []string{"Far below the fold.", "Loaded more."}) {
		t.Errorf("VO+Shift+W: NVDA %q, VoiceOver %q, want what is in view around the paragraph, not the top", nvda, vo)
	}
}

// VO+A moves the cursor onto each item as it reads it, so each is scrolled
// into view on its way, not only the last one.
func TestE2EVoiceOverReadAllScrollsEachItem(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, `<!doctype html><title>Feed</title>
<p id="a">First.</p>
<div style="height:3000px"></div>
<p id="b">Second.</p>
<div style="height:3000px"></div>
<p id="c">Third.</p>
<div style="height:3000px"></div>
<p>End.</p>
<script>
window.seen = [];
const o = new IntersectionObserver((es) => es.forEach((e) => { if (e.isIntersecting) window.seen.push(e.target.id); }));
for (const id of ['a', 'b', 'c']) o.observe(document.getElementById(id));
</script>`), "/")
	if _, vo, _ := browseStep(t, b, press("VO+A")); len(vo) != 4 || vo[3] != "End." {
		t.Fatalf("VO+A: VoiceOver %q, want the four paragraphs", vo)
	}
	v, err := b.active.Evaluate(`() => window.seen.join(',')`)
	if err != nil {
		t.Fatal(err)
	}
	if v != "a,b,c" {
		t.Errorf("paragraphs scrolled into view while VO+A read them: %v, want a,b,c", v)
	}
	// VO+A and VO+Shift+W say a text run of no-break spaces alone "space",
	// as VO+ArrowRight does (NHS.UK Frontend issue #2270); ordinary spaces
	// between inline elements are no item. NVDA hears none of it.
	nb := openAnnouncing(t, pageServer(t, voNbspPage), "/")
	for _, k := range []string{"VO+A", "VO+Shift+W"} {
		if nvda, vo, _ := browseStep(t, nb, press(k)); len(nvda) != 0 || !reflect.DeepEqual(vo, voNbspSaid) {
			t.Errorf("%s: NVDA %q, VoiceOver %q, want VoiceOver %q", k, nvda, vo, voNbspSaid)
		}
	}
}

// An iframe is an item of its own for the VoiceOver cursor, a group: its
// title then "frame" (an untitled one "frame" and its number among the
// frames the cursor stops at), said before VO-Right goes in to its first item.
// VO-Shift-Right steps over it, VO-Shift-Down interacts with it, and
// VO-Command-F lands on it. NVDA hears none of it.
func TestE2EVoiceOverFrames(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		switch r.URL.Path {
		case "/pay":
			_, _ = w.Write([]byte(`<!doctype html><title>Pay</title><h2>Card details</h2>`))
		case "/video":
			_, _ = w.Write([]byte(`<!doctype html><title>Video</title><p>Play video</p>`))
		case "/empty":
			_, _ = w.Write([]byte(`<!doctype html><title>Empty</title>`))
		default:
			_, _ = w.Write([]byte(`<!doctype html><title>Frames</title><h1>Shop</h1>
<iframe src="/empty"></iframe>
<iframe title="Checkout" src="/pay"></iframe>
<iframe src="/video"></iframe>
<p>After</p>`))
		}
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	const frameHint = "To enter this frame, press Control-Option-Shift-Down Arrow."
	checkout := []string{"Checkout", "frame", onPage("frame"), frameHint}
	untitled := []string{"frame 2", onPage("frame"), frameHint}
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"VO+ArrowRight", []string{"Shop", "heading level 1", onPage("heading level 1")}},
		{"VO+ArrowRight", checkout},
		{"VO+ArrowRight", []string{"Card details", "heading level 2", onPage("heading level 2")}}, // into the frame
		{"VO+ArrowRight", untitled},
		{"VO+ArrowRight", []string{"Play video"}},
		{"VO+ArrowRight", []string{"After"}},
		{"VO+ArrowLeft", []string{"Play video"}},
		{"VO+ArrowLeft", untitled},
		{"VO+ArrowLeft", []string{"Card details", "heading level 2", onPage("heading level 2")}},
		{"VO+ArrowLeft", checkout},
		{"VO+Shift+ArrowRight", untitled}, // over the Checkout frame, onto the next
		{"VO+Shift+ArrowRight", []string{"After"}},
		{"VO+Shift+ArrowLeft", untitled},
		{"VO+Shift+ArrowDown", []string{voSoundInteract, "Play video"}},
		{"VO+Shift+ArrowUp", []string{voSoundStopInteracting, "out of frame"}},
		{"VO+Home", []string{"Shop", "heading level 1", onPage("heading level 1")}},
		{"VO+Command+F", []string{"Checkout frame", onPage("frame"), frameHint}},
		{"VO+ArrowRight", []string{"Card details", "heading level 2", onPage("heading level 2")}},
		{"VO+Command+F", []string{"Play video frame", onPage("frame"), frameHint}}, // the rotor's wording, by its text
		{"VO+ArrowRight", []string{"Play video"}},
	} {
		nvda, vo, _ := browseStep(t, b, press(c.key))
		if len(nvda) != 0 {
			t.Errorf("%s: NVDA said %q, want nothing", c.key, nvda)
		}
		if !reflect.DeepEqual(vo, c.want) {
			t.Errorf("%s: VoiceOver %q, want %q", c.key, vo, c.want)
		}
	}
}

// VO+Space on a button the VoiceOver cursor moved to clicks it; VO-Home and
// VO-End go to the first and last items; an unknown VO key does nothing.
func TestE2EVoiceOverActivate(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, voServer(t), "/")
	if nvda, vo, _ := browseStep(t, b, press("VO+End")); !reflect.DeepEqual(nvda, []string{"Go", "button"}) || !reflect.DeepEqual(vo, []string{"Go", "button", onPage("button"), buttonHint}) {
		t.Errorf("VO+End: NVDA %q, VoiceOver %q, want \"Go\", \"button\" (focus moved), VoiceOver then the hint", nvda, vo)
	}
	if nvda, vo, _ := browseStep(t, b, press("VO+Space")); len(nvda) != 0 || len(vo) != 0 {
		t.Errorf("VO+Space: NVDA %q, VoiceOver %q", nvda, vo)
	}
	if title, _ := b.active.Title(); title != "Clicked" {
		t.Errorf("VO+Space: title %q, want the button clicked", title)
	}
	if nvda, vo, _ := browseStep(t, b, press("VO+Home")); len(nvda) != 0 || !reflect.DeepEqual(vo, []string{"Welcome", "heading level 1", onPage("heading level 1")}) {
		t.Errorf("VO+Home: NVDA %q, VoiceOver %q", nvda, vo)
	}
	// VO-Shift-End / VO-Shift-Home: the last and first items of the web
	// page, from inside the list too.
	browseStep(t, b, press("VO+ArrowRight"), press("VO+ArrowRight"), press("VO+ArrowRight"), press("VO+ArrowRight"))
	if nvda, vo, _ := browseStep(t, b, press("VO+Shift+Home")); len(nvda) != 0 || !reflect.DeepEqual(vo, []string{"Welcome", "heading level 1", onPage("heading level 1")}) {
		t.Errorf("VO+Shift+Home in the list: NVDA %q, VoiceOver %q", nvda, vo)
	}
	if nvda, vo, _ := browseStep(t, b, press("VO+Shift+End")); len(nvda) != 0 || !reflect.DeepEqual(vo, []string{"Go", "button", onPage("button"), buttonHint}) {
		t.Errorf("VO+Shift+End: NVDA %q, VoiceOver %q, want the button (focused already)", nvda, vo)
	}
	// VO-Command-Home / VO-Command-End (the top / the lower-right of a
	// window) are the same in a web page, from inside the list too.
	browseStep(t, b, press("VO+Shift+Home"), press("VO+ArrowRight"), press("VO+ArrowRight"), press("VO+ArrowRight"), press("VO+ArrowRight"))
	if nvda, vo, _ := browseStep(t, b, press("VO+Command+Home")); len(nvda) != 0 || !reflect.DeepEqual(vo, []string{"Welcome", "heading level 1", onPage("heading level 1")}) {
		t.Errorf("VO+Command+Home in the list: NVDA %q, VoiceOver %q", nvda, vo)
	}
	if nvda, vo, _ := browseStep(t, b, press("VO+Command+End")); len(nvda) != 0 || !reflect.DeepEqual(vo, []string{"Go", "button", onPage("button"), buttonHint}) {
		t.Errorf("VO+Command+End: NVDA %q, VoiceOver %q, want the button (focused already)", nvda, vo)
	}
	// VO-Shift-Space clicks the mouse there, with pointer events; pressed
	// again right after, a double-click. Neither says anything.
	pointer := func() string { // pointer ups, and whether a double-click came
		t.Helper()
		v, err := b.active.Evaluate("() => `${window.pointerUps || 0} ${!!window.dblclicked}`")
		if err != nil {
			t.Fatal(err)
		}
		return v.(string)
	}
	if got := pointer(); got != "0 false" {
		t.Errorf("VO+Space: pointer %q, want no pointer events (an accessibility press)", got)
	}
	if nvda, vo, results := browseStep(t, b, press("VO+Shift+Space")); len(nvda) != 0 || len(vo) != 0 || !strings.Contains(results[0], "clicked the mouse") {
		t.Errorf("VO+Shift+Space: NVDA %q, VoiceOver %q, results %q", nvda, vo, results)
	}
	if got := pointer(); got != "1 false" {
		t.Errorf("VO+Shift+Space: pointer %q, want a click", got)
	}
	if nvda, vo, results := browseStep(t, b, press("VO+Shift+Space")); len(nvda) != 0 || len(vo) != 0 || !strings.Contains(results[0], "double-clicked") {
		t.Errorf("VO+Shift+Space again: NVDA %q, VoiceOver %q, results %q", nvda, vo, results)
	}
	if got := pointer(); got != "2 true" {
		t.Errorf("VO+Shift+Space-Space: pointer %q, want a double-click", got)
	}
	// VO-Shift-Escape jumps to the top level: out of the web area, to
	// Chrome's window, on the web area (vowindow.go); VO-Shift-Down there
	// goes back in, the cursor where it was. VO-Return on the heading (no
	// menu or list item) selects nothing.
	if nvda, vo, _ := browseStep(t, b, press("VO+Shift+Escape")); len(nvda) != 0 || !reflect.DeepEqual(vo, []string{voSoundStopInteracting, "out of web content", "Clicked", "web content", webAreaHint("Clicked"), enterWebAreaHint}) {
		t.Errorf("VO+Shift+Escape: NVDA %q, VoiceOver %q", nvda, vo)
	}
	if nvda, vo, _ := browseStep(t, b, press("VO+Shift+ArrowDown")); len(nvda) != 0 || !reflect.DeepEqual(vo, []string{voSoundInteract, "Go", "button", onPage("button"), buttonHint}) {
		t.Errorf("VO+Shift+ArrowDown on the web area: NVDA %q, VoiceOver %q, want the button again", nvda, vo)
	}
	browseStep(t, b, press("VO+Shift+Home"))
	for _, c := range []struct {
		key    string
		want   []string
		result string
	}{
		{"VO+Return", nil, "isn't a menu or list item"},
		{"VO+Shift+L", nil, "isn't an image"},
		{"VO+ArrowRight", []string{"Fresh fruit daily. Order today."}, ""},
		{"VO+ArrowRight", []string{"Logo", "image", onPage("image")}, ""},
		// VO-Shift-L describes the image by its name, the result saying
		// real VoiceOver describes the image with Apple Intelligence; it has
		// no actions and no more content.
		{"VO+Shift+L", []string{"Logo"}, "Real VoiceOver describes the image with Apple Intelligence"},
		{"VO+Command+Space", nil, "has no actions"},
		{"VO+Command+Slash", nil, "no more content"},
		{"VO+Backslash", nil, "isn't a disclosure triangle"},
		// VO-Return selects (clicks) a list item.
		{"VO+ArrowRight", []string{"list", "2 items", onPage("list"), listHint}, ""},
		{"VO+ArrowRight", []string{"bullet", "Apples", "1 of 2"}, ""},
		{"VO+Return", nil, "selected (clicked) the menu or list item"},
	} {
		nvda, vo, results := browseStep(t, b, press(c.key))
		if len(nvda) != 0 || !sameSpeech(vo, c.want) || len(results) != 1 || !strings.Contains(results[0], c.result) {
			t.Errorf("%s: NVDA %q, VoiceOver %q, results %q; want VoiceOver %q, %q", c.key, nvda, vo, results, c.want, c.result)
		}
	}
	// VO-X opens the Activity Chooser: with no activities, VoiceOver's own
	// settings alone ("Default"); Escape closes it.
	nvda, vo, results := browseStep(t, b, press("VO+X"))
	if len(nvda) != 0 || !reflect.DeepEqual(vo, []string{"Activity Chooser", "Default"}) || len(results) != 1 || !strings.Contains(results[0], "opened its Activity Chooser (1 item") {
		t.Errorf("VO+X: NVDA %q, VoiceOver %q, result %q", nvda, vo, results)
	}
	if nvda, vo, results = browseStep(t, b, press("Escape")); len(nvda) != 0 || len(vo) != 0 || len(results) != 1 || !strings.Contains(results[0], "Activity Chooser closed") {
		t.Errorf("Escape in the Activity Chooser: NVDA %q, VoiceOver %q, result %q", nvda, vo, results)
	}

	// VO-J jumps to the first of Chromium's linked elements: an
	// aria-controls target (into the panel it names), an in-page link's
	// target, a radio button's group (its first radio, focused); with none,
	// the not-found sound. VO-Shift-M fires a contextmenu event at the item,
	// saying nothing; VO-Shift-W reads what is in view, the cursor staying.
	do(t, b, js(`document.body.innerHTML = '<button aria-controls="panel">Menu</button>'
		+ '<div id="panel"><p>Panel text</p></div>'
		+ '<a href="#sec">Skip</a><h2 id="sec">Section</h2>'
		+ '<input type="radio" name="r" aria-label="Red"><input type="radio" name="r" aria-label="Blue">'
		+ '<p oncontextmenu="document.title = \'menu \' + event.button; event.preventDefault()">Right-click me</p>'`))
	TakeAnnouncements(b)
	first := func(key string) (nvda, vo, results []string) {
		t.Helper()
		nvda, vo, results = browseStep(t, b, press(key))
		if len(results) != 1 || !strings.Contains(results[0], "didn't reach the page") {
			t.Errorf("%s: results %q", key, results)
		}
		return nvda, vo, results
	}
	if _, vo, _ := first("VO+Shift+Home"); len(vo) == 0 || vo[0] != "Menu" {
		t.Errorf("VO+Shift+Home: VoiceOver %q, want the button", vo)
	}
	for _, c := range []struct {
		key    string
		want   []string
		result string
	}{
		{"VO+J", []string{"Panel text"}, "linked item"},
		{"VO+J", []string{voSoundNotFound}, "no linked item"},
	} {
		if nvda, vo, results := first(c.key); len(nvda) != 0 || !reflect.DeepEqual(vo, c.want) || !strings.Contains(results[0], c.result) {
			t.Errorf("%s: NVDA %q, VoiceOver %q, results %q; want VoiceOver %q, %q", c.key, nvda, vo, results, c.want, c.result)
		}
	}
	if _, vo, _ := first("VO+ArrowRight"); len(vo) == 0 || vo[0] != "Skip" {
		t.Fatalf("VO+ArrowRight: VoiceOver %q, want the link", vo)
	}
	if nvda, vo, _ := first("VO+J"); len(nvda) != 0 || !reflect.DeepEqual(vo, []string{"Section", "heading level 2", onPage("heading level 2")}) {
		t.Errorf("VO+J on the link: NVDA %q, VoiceOver %q, want its target", nvda, vo)
	}
	first("VO+ArrowRight") // Red
	if _, vo, _ := first("VO+ArrowRight"); len(vo) == 0 || vo[0] != "Blue" {
		t.Fatalf("VO+ArrowRight: VoiceOver %q, want the second radio", vo)
	}
	if _, vo, _ := first("VO+J"); len(vo) == 0 || vo[0] != "Red" {
		t.Errorf("VO+J on a radio: VoiceOver %q, want its group's first radio", vo)
	}
	if v, _ := b.active.Evaluate(`() => document.activeElement.getAttribute('aria-label')`); v != "Red" {
		t.Errorf("VO+J on a radio: focus on %v, want Red", v)
	}
	if _, vo, _ := first("VO+ArrowRight"); len(vo) == 0 || vo[0] != "Blue" {
		t.Fatalf("VO+ArrowRight: VoiceOver %q, want the second radio", vo)
	}
	if _, vo, _ := first("VO+ArrowRight"); !reflect.DeepEqual(vo, []string{"Right-click me"}) {
		t.Fatalf("VO+ArrowRight: VoiceOver %q, want the paragraph", vo)
	}
	if nvda, vo, results := first("VO+Shift+M"); len(nvda) != 0 || len(vo) != 0 || !strings.Contains(results[0], "shortcut menu") {
		t.Errorf("VO+Shift+M: NVDA %q, VoiceOver %q, results %q", nvda, vo, results)
	}
	if title, _ := b.active.Title(); title != "menu 2" {
		t.Errorf("VO+Shift+M: title %q, want the paragraph's contextmenu handler run (right button)", title)
	}
	nvda, vo, _ = first("VO+Shift+W")
	if len(nvda) != 0 || len(vo) < 2 || vo[0] != "Menu" || vo[len(vo)-1] != "Right-click me" {
		t.Errorf("VO+Shift+W: NVDA %q, VoiceOver %q, want the page in view, from its top", nvda, vo)
	}
	if _, vo, _ := first("VO+Fn+F3"); !reflect.DeepEqual(vo, []string{"Right-click me"}) {
		t.Errorf("VO+Fn+F3 after VO+Shift+W: VoiceOver %q, want the cursor where it was", vo)
	}

	// VO-Fn-Command-F5 moves the mouse pointer to the VoiceOver cursor's
	// item, without a click: a menu that opens on mouseover opens, and
	// neither reader says anything for the move.
	do(t, b, js(`document.body.innerHTML = '<p style="display:inline-block" onmouseover="document.getElementById(\'sub\').hidden = false" onclick="document.title = \'clicked\'">Products</p>'
		+ '<ul id="sub" hidden><li>Laptops</li></ul>'`))
	TakeAnnouncements(b)
	if _, vo, _ := first("VO+Shift+Home"); !reflect.DeepEqual(vo, []string{"Products"}) {
		t.Fatalf("VO+Shift+Home: VoiceOver %q, want the menu's paragraph", vo)
	}
	if nvda, vo, results := first("VO+Fn+Command+F5"); len(nvda) != 0 || len(vo) != 0 || !strings.Contains(results[0], "moved the mouse pointer") {
		t.Errorf("VO+Fn+Command+F5: NVDA %q, VoiceOver %q, results %q", nvda, vo, results)
	}
	if v, _ := b.active.Evaluate(`() => [document.getElementById('sub').hidden, document.title].join(' ')`); v != "false menu 2" {
		t.Errorf("VO+Fn+Command+F5: hidden and title %v, want the menu opened by mouseover, no click", v)
	}
	// The pointer is there: VO-Fn-F5 describes the item under it.
	if _, vo, _ := first("VO+Fn+F5"); !reflect.DeepEqual(vo, []string{"Products"}) {
		t.Errorf("VO+Fn+F5 after VO+Fn+Command+F5: VoiceOver %q, want the item under the pointer", vo)
	}

	// VO-Command-Shift-Space twice: a sticky mouse down at the cursor's
	// item, then up at the item it moved to, drags the one onto the other.
	do(t, b, js(`(() => { document.body.innerHTML = '<ul id="dl"><li draggable="true">One</li><li draggable="true">Two</li><li draggable="true">Three</li></ul>';
		let dragged = null;
		const ul = document.getElementById('dl');
		ul.addEventListener('dragstart', (e) => { dragged = e.target; e.dataTransfer.setData('text/plain', e.target.textContent); });
		ul.addEventListener('dragover', (e) => e.preventDefault());
		ul.addEventListener('drop', (e) => { e.preventDefault(); const li = e.target.closest('li'); if (li && dragged && li !== dragged) li.after(dragged); });
		return 1; })()`))
	TakeAnnouncements(b)
	first("VO+Shift+Home") // the list
	if _, vo, _ := first("VO+ArrowRight"); len(vo) < 2 || vo[0] != "bullet" || vo[1] != "One" {
		t.Fatalf("VO+ArrowRight: VoiceOver %q, want One", vo)
	}
	if nvda, vo, results := first("VO+Command+Shift+Space"); len(nvda) != 0 || len(vo) != 0 || !strings.Contains(results[0], "sticky mouse down") {
		t.Errorf("VO+Command+Shift+Space: NVDA %q, VoiceOver %q, results %q", nvda, vo, results)
	}
	first("VO+ArrowRight")
	if _, vo, _ := first("VO+ArrowRight"); len(vo) < 2 || vo[0] != "bullet" || vo[1] != "Three" {
		t.Fatalf("VO+ArrowRight: VoiceOver %q, want Three", vo)
	}
	if nvda, vo, results := first("VO+Command+Shift+Space"); len(nvda) != 0 || len(vo) != 0 || !strings.Contains(results[0], "sticky mouse up") {
		t.Errorf("VO+Command+Shift+Space again: NVDA %q, VoiceOver %q, results %q", nvda, vo, results)
	}
	if v, _ := b.active.Evaluate(`() => [...document.querySelectorAll('#dl li')].map((li) => li.textContent).join(' ')`); v != "Two Three One" {
		t.Errorf("sticky mouse drag: list %v, want One dropped after Three", v)
	}
}

// The VoiceOver cursor reads a list item's marker first, as VoiceOver with
// Chrome does (TetraLogical, macOS 15.5, Chrome 139): "bullet" in a <ul>,
// the number ("1.") in an <ol>, then the text and the position. An <hr> is
// a "horizontal splitter", a separator with aria-orientation="vertical" a
// "vertical splitter". VO-P reads the marker with the item's text. NVDA
// hears none of it.
func TestE2EVoiceOverListMarkers(t *testing.T) {
	const dlHint = "To enter this definition list, press Control-Option-Shift-Down Arrow."
	e2e(t)
	b := openAnnouncing(t, pageServer(t, `<!doctype html><title>Lists</title>
<ul><li>Apples</li><li>Pears</li></ul>
<hr>
<ol><li>Wash</li><li>Peel</li></ol>
<div role="separator" aria-orientation="vertical"></div>
<p>End</p>
<dl><dt>Apple</dt><dd>Red</dd><dt>Pear</dt><dd>Green</dd></dl>`), "/")
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"VO+ArrowRight", []string{"list", "2 items", onPage("list"), listHint}},
		{"VO+ArrowRight", []string{"bullet", "Apples", "1 of 2"}},
		{"VO+P", []string{"bullet Apples"}},
		{"VO+ArrowRight", []string{"bullet", "Pears", "2 of 2"}},
		{"VO+ArrowRight", []string{"horizontal splitter", onPage("horizontal splitter")}},
		{"VO+ArrowRight", []string{"list", "2 items", onPage("list"), listHint}},
		{"VO+ArrowRight", []string{"1.", "Wash", "1 of 2"}},
		{"VO+ArrowRight", []string{"2.", "Peel", "2 of 2"}},
		{"VO+ArrowRight", []string{"vertical splitter", onPage("vertical splitter")}},
		{"VO+ArrowRight", []string{"End"}},
		// A <dl>'s terms say their number among its terms (TetraLogical:
		// "the current dt list item number out of the overall number of dt
		// elements is also announced"); its definitions don't.
		{"VO+ArrowRight", []string{"definition list", onPage("definition list"), dlHint}},
		{"VO+Shift+ArrowDown", []string{"(sound: interact)", "Apple", "term", "1 of 2", onIn("term", "definition list")}},
		{"VO+ArrowRight", []string{"Red", "definition", onIn("definition", "definition list")}},
		{"VO+ArrowRight", []string{"Pear", "term", "2 of 2", onIn("term", "definition list")}},
		{"VO+ArrowRight", []string{"Green", "definition", onIn("definition", "definition list")}},
	} {
		nvda, vo, _ := browseStep(t, b, press(c.key))
		if len(nvda) != 0 || !reflect.DeepEqual(vo, c.want) {
			t.Errorf("%s: NVDA %q, VoiceOver %q, want %q", c.key, nvda, vo, c.want)
		}
	}
	// The Item Chooser lists each marker with its item's text.
	browseStep(t, b, press("VO+I"))
	a := b.announcer
	a.mu.Lock()
	var items []string
	for _, it := range a.vo.menu.lists[0].items {
		items = append(items, it.text)
	}
	a.mu.Unlock()
	if want := []string{"bullet Apples", "bullet Pears", "1. Wash", "2. Peel", "End", "Apple", "Red", "Pear", "Green"}; !reflect.DeepEqual(items, want) {
		t.Errorf("Item Chooser %q, want %q", items, want)
	}
}

// The text commands read the line, paragraph, sentence, word and character
// at the VoiceOver cursor; VO-W-W spells the word, VO-C-C reads the
// character phonetically; VO-A reads from the cursor to the end. The Text
// settings of votext.go mark misspelled words and say numbers and repeated
// punctuation as set.
func TestE2EVoiceOverTextCommands(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, voServer(t), "/")
	browseStep(t, b, press("VO+ArrowRight"), press("VO+ArrowRight"))
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"VO+L", []string{"Fresh fruit daily. Order today."}},
		{"VO+P", []string{"Fresh fruit daily. Order today."}},
		{"VO+S", []string{"Fresh fruit daily."}},
		{"VO+W", []string{"Fresh"}},
		{"VO+W", []string{"(higher pitch)", "F", "r", "e", "s", "h"}},
		{"VO+W", []string{"(higher pitch)", "foxtrot", "romeo", "echo", "sierra", "hotel"}},
		{"VO+C", []string{"(higher pitch)", "F"}},
		{"VO+C", []string{"(higher pitch)", "foxtrot"}},
	} {
		nvda, vo, _ := browseStep(t, b, press(c.key))
		if len(nvda) != 0 || !reflect.DeepEqual(vo, c.want) {
			t.Errorf("%s: NVDA %q, VoiceOver %q, want %q", c.key, nvda, vo, c.want)
		}
	}
	// Verbosity > Hints > "Append phonetic pronunciation to single
	// characters": a character said alone is followed by its phonetic word;
	// one already said phonetically isn't repeated.
	SetVoiceOverPhoneticCharacters(b, true)
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"VO+W", []string{"Fresh"}},
		{"VO+W", []string{"(higher pitch)", "F foxtrot", "r romeo", "e echo", "s sierra", "h hotel"}},
		{"VO+W", []string{"(higher pitch)", "foxtrot", "romeo", "echo", "sierra", "hotel"}},
		{"VO+C", []string{"(higher pitch)", "F foxtrot"}},
		{"VO+C", []string{"(higher pitch)", "foxtrot"}},
	} {
		nvda, vo, _ := browseStep(t, b, press(c.key))
		if len(nvda) != 0 || !reflect.DeepEqual(vo, c.want) {
			t.Errorf("phonetic characters, %s: NVDA %q, VoiceOver %q, want %q", c.key, nvda, vo, c.want)
		}
	}
	SetVoiceOverPhoneticCharacters(b, false)
	nvda, vo, _ := browseStep(t, b, press("VO+A"))
	want := []string{"Fresh fruit daily. Order today.", "Logo", "image", "list", "2 items", "bullet", "Apples", "1 of 2", "bullet", "Pears", "2 of 2", "Top", "link", "Go", "button"}
	if len(nvda) != 0 || !reflect.DeepEqual(vo, want) {
		t.Errorf("VO+A: NVDA %q, VoiceOver %q, want %q", nvda, vo, want)
	}
	// VO+B reads from the top to the cursor, which stays; VO+Command+PageDown
	// / PageUp read the next / previous sentence, on past the paragraph into
	// the next item outside it, voSoundNotFound at the top.
	browseStep(t, b, press("VO+Shift+Home"), press("VO+ArrowRight"))
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"VO+B", []string{"Welcome", "heading level 1", "Fresh fruit daily. Order today."}},
		{"VO+S", []string{"Fresh fruit daily."}}, // the cursor didn't move
		{"VO+Command+PageDown", []string{"Order today."}},
		{"VO+Command+Fn+ArrowDown", []string{"Logo"}}, // Fn-Down Arrow is Page Down
		{"VO+Command+PageUp", []string{"Order today."}},
		{"VO+Command+Fn+ArrowUp", []string{"Fresh fruit daily."}},
		{"VO+Command+PageUp", []string{"Welcome"}},
		{"VO+Command+PageUp", []string{voSoundNotFound}},
		{"VO+S", []string{"Welcome"}}, // the cursor moved with the sentences
		// VO+Shift+PageDown / PageUp read the next / previous paragraph as
		// VO+P does, the cursor on its first item; voSoundBoundary at the
		// ends, the cursor staying.
		{"VO+Shift+PageUp", []string{voSoundBoundary}},
		{"VO+Shift+PageDown", []string{"Fresh fruit daily. Order today."}},
		{"VO+Shift+Fn+ArrowDown", []string{"Logo"}}, // Fn-Down Arrow is Page Down
		{"VO+Shift+Fn+ArrowDown", []string{"bullet Apples"}},
		{"VO+Shift+Fn+ArrowUp", []string{"Logo"}},
		{"VO+Shift+PageDown", []string{"bullet Apples"}},
		{"VO+Shift+PageDown", []string{"bullet Pears"}},
		{"VO+Shift+PageDown", []string{"link Top"}},
		{"VO+Shift+PageDown", []string{"Go"}},
		{"VO+Shift+PageDown", []string{voSoundBoundary}},
		{"VO+Shift+PageUp", []string{"link Top"}},
		{"VO+Shift+PageUp", []string{"bullet Pears"}},
		{"VO+Shift+PageUp", []string{"bullet Apples"}},
		{"VO+Shift+PageUp", []string{"Logo"}},
		{"VO+Shift+PageUp", []string{"Fresh fruit daily. Order today."}},
		{"VO+S", []string{"Fresh fruit daily."}}, // the cursor moved with the paragraphs
		// VO+Shift+A selects the cursor's text in the page, echoed as a
		// selection.
		{"VO+Shift+A", []string{"Fresh fruit daily. Order today.", "selected"}},
		{"VO+Shift+PageUp", []string{"Welcome"}},
	} {
		nvda, vo, _ := browseStep(t, b, press(c.key))
		if len(nvda) != 0 || !reflect.DeepEqual(vo, c.want) {
			t.Errorf("%s: NVDA %q, VoiceOver %q, want %q", c.key, nvda, vo, c.want)
		}
		if c.key == "VO+Shift+A" {
			if v, err := b.active.Evaluate(`() => window.getSelection().toString().trim()`); err != nil || v != "Fresh fruit daily. Order today." {
				t.Errorf("VO+Shift+A: the page's selection is %q, %v", v, err)
			}
		}
	}
	// A link in a paragraph: VO+L, VO+P and VO+S say "link" before its text
	// (Verbosity > Text, "When encountering a link": Speak); VO+W and VO+C
	// don't.
	b = openAnnouncing(t, pageServer(t, `<!doctype html><title>Terms</title>
<p>Read the <a href="#terms">terms</a> before you sign. Then send it.</p>`), "/")
	browseStep(t, b, press("VO+ArrowRight"))
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"VO+P", []string{"Read the link terms before you sign. Then send it."}},
		{"VO+S", []string{"Read the link terms before you sign."}},
		{"VO+Command+PageDown", []string{"Then send it."}},
		{"VO+ArrowRight", nil}, // onto the link; its speech isn't checked
		{"VO+L", []string{"link terms"}},
		{"VO+P", []string{"Read the link terms before you sign. Then send it."}},
		{"VO+S", []string{"Read the link terms before you sign."}},
		{"VO+W", []string{"terms"}},
		{"VO+C", []string{"t"}},
	} {
		nvda, vo, _ := browseStep(t, b, press(c.key))
		if c.want == nil {
			continue
		}
		if len(nvda) != 0 || !reflect.DeepEqual(vo, c.want) {
			t.Errorf("link paragraph %s: NVDA %q, VoiceOver %q, want %q", c.key, nvda, vo, c.want)
		}
	}
	// Symbols: VoiceOver says them at its punctuation level, Some by default
	// ("plus", "at"), All naming the full stop too and None dropping them.
	// VO+Z repeats the processed text.
	b = openAnnouncing(t, pageServer(t, `<!doctype html><title>Mail</title>
<p>Mail me at a+b@x.com</p>`), "/")
	browseStep(t, b, press("VO+ArrowRight"))
	for _, c := range []struct {
		level preset.VoiceOverPunctuation
		key   string
		want  []string
	}{
		{"", "VO+L", []string{"Mail me at a plus b at x.com"}},
		{"", "VO+Z", []string{"Mail me at a plus b at x.com"}},
		{"", "VO+C", []string{"(higher pitch)", "M"}},
		{preset.VoiceOverPunctuationAll, "VO+L", []string{"Mail me at a plus b at x period com"}},
		{preset.VoiceOverPunctuationNone, "VO+L", []string{"Mail me at a b x.com"}},
		{preset.VoiceOverPunctuationSome, "VO+L", []string{"Mail me at a plus b at x.com"}},
	} {
		SetVoiceOverPunctuation(b, c.level)
		nvda, vo, _ := browseStep(t, b, press(c.key))
		if len(nvda) != 0 || !reflect.DeepEqual(vo, c.want) {
			t.Errorf("symbols %q %s: NVDA %q, VoiceOver %q, want %q", c.level, c.key, nvda, vo, c.want)
		}
	}
	// The rest of the Text settings (votext.go) in the text commands and
	// VO+A: "misspelled" (or its tone) before a word under a spelling-error
	// highlight, numbers as digits, repeated punctuation counted or cut to 3.
	// The defaults read the text as it is.
	b = openAnnouncing(t, pageServer(t, `<!doctype html><title>Spelling</title>
<p id="p">teh room 42 is free!!!!! Come in.</p>
<script>
const r = new Range(); r.setStart(document.getElementById('p').firstChild, 0); r.setEnd(document.getElementById('p').firstChild, 3);
const h = new Highlight(r); h.type = 'spelling-error'; CSS.highlights.set('spelling', h);
</script>`), "/")
	browseStep(t, b, press("VO+ArrowRight"))
	for _, c := range []struct {
		set  func()
		key  string
		want []string
	}{
		{func() {}, "VO+L", []string{"teh room 42 is free!!!!! Come in."}},
		// Change Pitch ("Lower the pitch"): "(lower pitch)" just before the
		// misspelled word, an item of its own that VO+Z doesn't repeat.
		{func() { SetVoiceOverMisspelled(b, preset.VoiceOverMisspelledChangePitch) }, "VO+L", []string{"(lower pitch)", "teh room 42 is free!!!!! Come in."}},
		{func() {}, "VO+Z", []string{"teh room 42 is free!!!!! Come in."}},
		{func() {}, "VO+W", []string{"(lower pitch)", "teh"}},
		{func() { SetVoiceOverPunctuation(b, preset.VoiceOverPunctuationAll) }, "VO+S", []string{"(lower pitch)", "teh room 42 is free exclamation point exclamation point exclamation point exclamation point exclamation point"}},
		{func() { SetVoiceOverPunctuation(b, "") }, "VO+P", []string{"(lower pitch)", "teh room 42 is free!!!!! Come in."}},
		{func() { SetVoiceOverMisspelled(b, preset.VoiceOverMisspelledSpeak) }, "VO+L", []string{"misspelled teh room 42 is free!!!!! Come in."}},
		{func() {}, "VO+P", []string{"misspelled teh room 42 is free!!!!! Come in."}},
		{func() {}, "VO+S", []string{"misspelled teh room 42 is free!!!!!"}},
		{func() {}, "VO+W", []string{"misspelled", "teh"}},
		{func() {}, "VO+W", []string{"t", "e", "h"}}, // spelled: no mark
		{func() { SetVoiceOverMisspelled(b, preset.VoiceOverMisspelledPlayTone) }, "VO+L", []string{voMisspelledTone, "teh room 42 is free!!!!! Come in."}},
		{func() {
			SetVoiceOverMisspelled(b, "")
			SetVoiceOverNumbers(b, preset.VoiceOverNumbersDigits)
			SetVoiceOverRepeatedPunctuation(b, preset.VoiceOverRepeatedPunctuationCount)
		}, "VO+L", []string{"teh room 4 2 is free 5 exclamation points Come in."}},
		{func() { SetVoiceOverRepeatedPunctuation(b, preset.VoiceOverRepeatedPunctuationTimes) }, "VO+S", []string{"teh room 4 2 is free!!!"}},
		{func() { SetVoiceOverMisspelled(b, preset.VoiceOverMisspelledSpeak) }, "VO+A", []string{"misspelled teh room 4 2 is free!!! Come in."}},
	} {
		c.set()
		nvda, vo, _ := browseStep(t, b, press(c.key))
		if len(nvda) != 0 || !reflect.DeepEqual(vo, c.want) {
			t.Errorf("text settings %s: NVDA %q, VoiceOver %q, want %q", c.key, nvda, vo, c.want)
		}
	}
	// Chrome's own spell checker's markers (spellcheck.go), which Chromium
	// on a Mac hands VoiceOver as misspelled text: in a focused <textarea>
	// holding "teh cat", once the caret has left "teh", VO+T says
	// "misspelled" and VO+L marks it; with the emulation off
	// (preset.Preset's BrowserSpellcheckOff), neither.
	for _, on := range []bool{true, false} {
		b = openAnnouncing(t, pageServer(t, `<!doctype html><title>Notes</title>
<p>Top</p>
<textarea id="t" aria-label="Notes"></textarea>`), "/")
		SetBrowserSpellcheck(b, on)
		if err := b.active.Focus("#t"); err != nil {
			t.Fatal(err)
		}
		browseStep(t, b, typeText("#t", "teh cat"))
		notes := []string{"Notes", "teh cat", "text entry area", onPage("text entry area"), fieldHint}
		for _, c := range []struct {
			set  func()
			key  string
			want []string
			off  []string
		}{
			{func() {}, "VO+T", []string{"13.3333 point, misspelled"}, []string{"13.3333 point"}},
			{func() {}, "VO+L", []string{"teh cat"}, []string{"teh cat"}}, // Do Nothing: as it is
			{func() { SetVoiceOverMisspelled(b, preset.VoiceOverMisspelledSpeak) }, "VO+L", []string{"misspelled teh cat"}, []string{"teh cat"}},
			{func() {}, "VO+W", []string{"cat"}, []string{"cat"}},
			{func() { SetVoiceOverMisspelled(b, preset.VoiceOverMisspelledPlayTone) }, "VO+P", []string{voMisspelledTone, "teh cat"}, []string{"teh cat"}},
			{func() { SetVoiceOverMisspelled(b, "") }, "VO+Shift+Home", []string{"Top"}, []string{"Top"}},
			// VO+Command+E: Chrome gives the misspelled-word key no predicate,
			// so it moves to the next item, the field, markers or not.
			{func() {}, "VO+Command+E", notes, notes},
		} {
			c.set()
			want := c.want
			if !on {
				want = c.off
			}
			nvda, vo, _ := browseStep(t, b, press(c.key))
			if len(nvda) != 0 || !reflect.DeepEqual(vo, want) {
				t.Errorf("Chrome's spell checker (on %v) %s: NVDA %q, VoiceOver %q, want %q", on, c.key, nvda, vo, want)
			}
		}
	}
	// VO+Shift+A in a focused text field selects all its text, echoed as a
	// selection. The key doesn't reach NVDA, but the field's selection
	// changing is a page change its auto select detection hears, as a
	// script's select() (autoselect.go).
	b = openAnnouncing(t, pageServer(t, `<!doctype html><title>Name</title>
<label>Name <input id="n" value="Ann Lee"></label>`), "/")
	browseStep(t, b, press("Tab"))
	browseStep(t, b, press("End")) // Tab selected the field's text: the caret at its end
	nvda, vo, _ = browseStep(t, b, press("VO+Shift+A"))
	if !reflect.DeepEqual(nvda, []string{"Ann Lee selected"}) || !reflect.DeepEqual(vo, []string{"Ann Lee", "selected"}) {
		t.Errorf("field VO+Shift+A: NVDA %q, VoiceOver %q", nvda, vo)
	}
	if v, err := b.active.Evaluate(`() => { const n = document.getElementById('n'); return n.selectionStart + ',' + n.selectionEnd; }`); err != nil || v != "0,7" {
		t.Errorf("field VO+Shift+A selection: %v, %v", v, err)
	}
	// With the VoiceOver cursor off the field (focus still in it), the
	// command selects the cursor's item, not the field's text.
	b = openAnnouncing(t, pageServer(t, `<!doctype html><title>Name</title>
<p>Between.</p><input id="n" value="Ann Lee">`), "/")
	SetVoiceOverTabInteract(b, false) // Tab only focuses the field: VO+ArrowLeft leaves it
	browseStep(t, b, press("Tab"))
	browseStep(t, b, press("End"))
	_, vo, _ = browseStep(t, b, press("VO+ArrowLeft"))
	if !reflect.DeepEqual(vo, []string{"Between."}) {
		t.Errorf("VO+ArrowLeft off the field: VoiceOver %q", vo)
	}
	_, vo, _ = browseStep(t, b, press("VO+Shift+A"))
	if !reflect.DeepEqual(vo, []string{"Between.", "selected"}) {
		t.Errorf("VO+Shift+A off the field: VoiceOver %q", vo)
	}
	if v, err := b.active.Evaluate(`() => window.getSelection().toString().trim()`); err != nil || v != "Between." {
		t.Errorf("VO+Shift+A off the field: the page's selection is %q, %v", v, err)
	}
	// VO+T speaks the attributes of the text at the cursor: its size, bold,
	// italic, underline, strikethrough, a colour other than black and a
	// spelling marker; no font name, which Chromium doesn't give VoiceOver.
	// The cursor stays, and NVDA hears nothing.
	b = openAnnouncing(t, pageServer(t, `<!doctype html><title>Styles</title>
<h1>Title</h1><p>Plain text.</p><p><b>Bold text.</b></p><p><i><u>Slanted</u></i></p>
<p><s style="color: rgb(255, 0, 0)">Gone</s></p><p style="font-weight: 600">Semi</p><p style="font-weight: 900">Heavy</p>`), "/")
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"VO+ArrowRight", nil},
		{"VO+T", []string{"32 point, bold"}},
		{"VO+ArrowRight", nil},
		{"VO+T", []string{"16 point"}},
		{"VO+L", []string{"Plain text."}}, // the cursor stayed
		{"VO+ArrowRight", nil},
		{"VO+T", []string{"16 point, bold"}},
		{"VO+ArrowRight", nil},
		{"VO+T", []string{"16 point, italic, underline"}},
		{"VO+ArrowRight", nil},
		{"VO+T", []string{"16 point, strikethrough, bright red text color"}},
		{"VO+ArrowRight", nil},
		{"VO+T", []string{"16 point"}}, // 600 isn't bold to Chromium
		{"VO+ArrowRight", nil},
		{"VO+T", []string{"16 point"}}, // nor is 900
	} {
		nvda, vo, _ := browseStep(t, b, press(c.key))
		if c.want == nil {
			continue
		}
		if len(nvda) != 0 || !reflect.DeepEqual(vo, c.want) {
			t.Errorf("attributes %s: NVDA %q, VoiceOver %q, want %q", c.key, nvda, vo, c.want)
		}
	}
	// Interacting with a text area (VO+Shift+ArrowDown): VO+ArrowRight /
	// VO+ArrowLeft read its next / previous word, VO+ArrowDown / VO+ArrowUp
	// its next / previous line, from VoiceOver's own position (the caret
	// doesn't move), with the boundary sound past either end; VO+Return
	// starts a VoiceOver text selection and, pressed again, selects the text
	// read in the page. VO+Shift+ArrowUp stops
	// interacting. NVDA hears no key (only the selection change, in focus
	// mode), and no key reaches the page.
	b = openAnnouncing(t, pageServer(t, `<!doctype html><title>Notes</title>
<textarea id="n" aria-label="Notes" cols="40" rows="4">Hi there
Second line

End</textarea>
<script>window.keys = []; document.addEventListener('keydown', (e) => window.keys.push(e.key), true);</script>`), "/")
	SetVoiceOverTabInteract(b, false) // Tab only focuses the field, for the caret's reading
	browseStep(t, b, press("Tab"))
	if _, err := b.active.Evaluate(`() => document.getElementById('n').setSelectionRange(3, 3)`); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	for _, c := range []struct {
		key    string
		want   []string
		result string
	}{
		// Focused, not interacting: VO+L / P / S / W / C read the text at
		// the caret ("Hi |there"), not the field's label.
		{"VO+L", []string{"Hi there"}, "at the caret"},
		{"VO+P", []string{"Hi there"}, "at the caret"},
		{"VO+S", []string{"Hi there"}, "at the caret"},
		{"VO+W", []string{"there"}, "at the caret"},
		{"VO+C", []string{"t"}, "at the caret"},
		{"VO+Shift+ArrowDown", []string{voSoundInteract}, "interacting with the text field"},
		{"VO+ArrowLeft", []string{voSoundBoundary}, "no previous word"},
		{"VO+ArrowRight", []string{"Hi"}, "next word"},
		{"VO+W", []string{"Hi"}, "VoiceOver's own position"},
		{"VO+C", []string{"(higher pitch)", "H"}, "VoiceOver's own position"},
		{"VO+ArrowRight", []string{"there"}, "next word"},
		{"VO+ArrowRight", []string{"Second"}, "next word"},
		{"VO+ArrowLeft", []string{"there"}, "previous word"},
		{"VO+ArrowDown", []string{"Second line"}, "next line"},
		{"VO+L", []string{"Second line"}, "VoiceOver's own position"},
		{"VO+W", []string{"Second"}, "VoiceOver's own position"},
		{"VO+ArrowRight", []string{"Second"}, "next word"}, // the line's own first word
		{"VO+ArrowUp", []string{"Hi there"}, "previous line"},
		{"VO+ArrowUp", []string{voSoundBoundary}, "no previous line"},
		{"VO+Return", []string{"Start text selection"}, "started a text selection"},
		{"VO+ArrowDown", []string{"Second line"}, "next line"},
		{"VO+Return", []string{"Hi there\nSecond line", "selected"}, "stopped its text selection"},
		{"VO+ArrowDown", []string{"blank"}, "next line"},
		{"VO+ArrowDown", []string{"End"}, "next line"},
		{"VO+ArrowDown", []string{voSoundBoundary}, "no next line"},
		{"VO+ArrowRight", []string{"End"}, "next word"},
		{"VO+ArrowRight", []string{voSoundBoundary}, "no next word"},
		// VO+Home / VO+End: the first / last word of the text; with Shift
		// the first / last visible one (all four lines show).
		{"VO+Home", []string{"Hi"}, "first word of its text"},
		{"VO+ArrowRight", []string{"there"}, "next word"},
		{"VO+End", []string{"End"}, "last word of its text"},
		{"VO+Shift+Home", []string{"Hi"}, "first visible word"},
		{"VO+Shift+End", []string{"End"}, "last visible word"},
		{"VO+W", []string{"End"}, "VoiceOver's own position"},
		// Apple's Fn spellings of them ("on some keyboards"): Fn with an
		// arrow is Home / End.
		{"VO+Fn+ArrowLeft", []string{"Hi"}, "first word of its text"},
		{"VO+Fn+ArrowRight", []string{"End"}, "last word of its text"},
		{"VO+Shift+Fn+ArrowLeft", []string{"Hi"}, "first visible word"},
		{"VO+Shift+Fn+ArrowRight", []string{"End"}, "last visible word"},
		{"VO+Shift+ArrowUp", []string{voSoundStopInteracting, "out of text entry area"}, "stopped interacting"},
	} {
		nvda, vo, results := browseStep(t, b, press(c.key))
		var wantNVDA []string
		if c.result == "stopped its text selection" {
			// VO+Return selected the text read in the page: NVDA's auto
			// select detection, in focus mode, hears the selection change as
			// a script's setSelectionRange.
			wantNVDA = []string{"Hi there Second line selected"}
			if v, err := b.active.Evaluate(`() => { const n = document.getElementById('n'); return n.selectionStart + ',' + n.selectionEnd; }`); err != nil || v != "0,20" {
				t.Errorf("text area VO+Return: the page's selection is %v (%v), want 0,20, the lines read", v, err)
			}
		}
		if !slices.Equal(nvda, wantNVDA) || !reflect.DeepEqual(vo, c.want) || len(results) != 1 || !strings.Contains(results[0], c.result) {
			t.Errorf("text area %s: NVDA %q, VoiceOver %q, results %q; want NVDA %q, VoiceOver %q, %q", c.key, nvda, vo, results, wantNVDA, c.want, c.result)
		}
	}
	if v, err := b.active.Evaluate(`() => { const n = document.getElementById('n'); return n.selectionStart + ',' + n.selectionEnd; }`); err != nil || v != "0,20" {
		t.Errorf("text area: the selection is %v (%v), want VO+Return's, 0,20 (the VO keys after it don't move it)", v, err)
	}
	if keys := pageKeys(t, b); len(keys) != 1 || keys[0] != "Tab" {
		t.Errorf("text area: the page got keys %v, want only Tab", keys)
	}
	// A contenteditable's lines are its rich text editor's (a paragraph's
	// margin isn't a blank line).
	b = openAnnouncing(t, pageServer(t, `<!doctype html><title>Draft</title>
<div contenteditable="true" aria-label="Draft"><p>One two</p><p>Three</p></div>`), "/")
	SetVoiceOverTabInteract(b, false) // Tab only focuses the editor, for the caret's reading
	browseStep(t, b, press("Tab"))
	if _, err := b.active.Evaluate(`() => { const t = document.querySelectorAll('p')[1].firstChild; getSelection().collapse(t, 2); }`); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	for _, c := range []struct {
		key  string
		want []string
	}{
		// Focused: at the caret ("Th|ree"), in the editor's lines.
		{"VO+L", []string{"Three"}},
		{"VO+W", []string{"Three"}},
		{"VO+C", []string{"r"}},
		{"VO+Shift+ArrowDown", []string{voSoundInteract}},
		{"VO+ArrowDown", []string{"One two"}},
		{"VO+ArrowDown", []string{"Three"}},
		{"VO+ArrowDown", []string{voSoundBoundary}},
		{"VO+ArrowLeft", []string{"two"}},
		{"VO+ArrowRight", []string{"Three"}},
		{"VO+Home", []string{"One"}},
		{"VO+L", []string{"One two"}},
	} {
		nvda, vo, results := browseStep(t, b, press(c.key))
		if len(nvda) != 0 || !reflect.DeepEqual(vo, c.want) {
			t.Errorf("contenteditable %s: NVDA %q, VoiceOver %q, results %q; want VoiceOver %q", c.key, nvda, vo, results, c.want)
		}
	}
	// Two editors with the same text: the second reads at its own caret, not
	// from the first's cached lines.
	b = openAnnouncing(t, pageServer(t, `<!doctype html><title>Two</title>
<div contenteditable="true" aria-label="A"><p>One two</p><p>Three</p></div>
<div contenteditable="true" aria-label="B"><p>One two</p><p>Three</p></div>`), "/")
	SetVoiceOverTabInteract(b, false) // Tab only focuses each editor, for the caret's reading
	browseStep(t, b, press("Tab"))
	browseStep(t, b, press("VO+L"))
	browseStep(t, b, press("Tab"))
	if _, err := b.active.Evaluate(`() => { const t = document.querySelectorAll('[aria-label=B] p')[1].firstChild; getSelection().collapse(t, 2); }`); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"VO+L", []string{"Three"}},
		{"VO+C", []string{"r"}},
	} {
		nvda, vo, results := browseStep(t, b, press(c.key))
		if len(nvda) != 0 || !reflect.DeepEqual(vo, c.want) {
			t.Errorf("second editor %s: NVDA %q, VoiceOver %q, results %q; want VoiceOver %q", c.key, nvda, vo, results, c.want)
		}
	}
	// VO+L at the caret on a text area's second line; interacting, VO+W
	// reads the word read last and VO+End moves to the last word. A text
	// area scrolled by a line: VO+Shift+Home / VO+Shift+End the first / last
	// word of the lines it shows. A field the VoiceOver cursor is on without
	// focus reads from its start; a password field says nothing. The caret
	// doesn't move, and no key reaches the page.
	b = openAnnouncing(t, pageServer(t, `<!doctype html><title>Lines</title>
<textarea id="a" aria-label="Lines" cols="20" rows="3">one
two</textarea>
<textarea id="v" aria-label="Scrolled" cols="20" rows="2" style="line-height: 20px; padding: 0; border: 0; overflow: hidden">a1
b2
c3
d4</textarea>
<input aria-label="Message" value="Hello world">
<input type="password" aria-label="Pin" value="secret">
<script>window.keys = []; document.addEventListener('keydown', (e) => window.keys.push(e.key), true);</script>`), "/")
	SetVoiceOverTabInteract(b, false) // Tab only focuses the text area, for the caret's reading
	browseStep(t, b, press("Tab"))
	if _, err := b.active.Evaluate(`() => { document.getElementById('a').setSelectionRange(7, 7); }`); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	for _, c := range []struct {
		key   string
		want  []string
		setup string // JS run before the key
	}{
		{"VO+L", []string{"two"}, ""},
		{"VO+W", []string{"two"}, ""}, // the caret is just after it
		{"VO+C", []string{"blank"}, ""},
		{"VO+Shift+ArrowDown", []string{voSoundInteract}, ""},
		{"VO+ArrowRight", []string{"one"}, ""},
		{"VO+W", []string{"one"}, ""},
		{"VO+End", []string{"two"}, ""},
		{"VO+W", []string{"two"}, ""},
		{"VO+W", []string{"t", "w", "o"}, ""},
		{"VO+Shift+ArrowUp", []string{voSoundStopInteracting, "out of text entry area"}, ""},
		{"VO+ArrowRight", nil, ""}, // onto the scrolled text area
		{"VO+Shift+ArrowDown", []string{voSoundInteract}, `() => { document.getElementById('v').scrollTop = 20; }`}, // the text area scrolled by a line first
		{"VO+Shift+Home", []string{"b2"}, ""},
		{"VO+Shift+End", []string{"c3"}, ""},
		{"VO+End", []string{"d4"}, ""},
		{"VO+Home", []string{"a1"}, ""},
		{"VO+Shift+ArrowUp", []string{voSoundStopInteracting, "out of text entry area"}, ""},
		{"VO+ArrowRight", nil, ""}, // onto the Message field
		{"VO+W", []string{"Hello"}, ""},
		{"VO+L", []string{"Hello world"}, ""},
		{"VO+ArrowRight", nil, ""}, // onto the password field
		{"VO+L", []string{}, ""},
		{"VO+W", []string{}, ""},
		{"VO+Shift+ArrowDown", []string{voSoundInteract}, ""},
		{"VO+Home", []string{}, ""},
		{"VO+Shift+End", []string{}, ""},
		{"VO+End", []string{}, ""},
		{"VO+Shift+Home", []string{}, ""},
	} {
		if c.setup != "" {
			if _, err := b.active.Evaluate(c.setup); err != nil {
				t.Fatal(err)
			}
			browseStep(t, b)
		}
		nvda, vo, results := browseStep(t, b, press(c.key))
		if c.want == nil {
			continue
		}
		if len(nvda) != 0 || len(vo) != len(c.want) || len(c.want) > 0 && !reflect.DeepEqual(vo, c.want) {
			t.Errorf("text field reading %s: NVDA %q, VoiceOver %q, results %q; want VoiceOver %q", c.key, nvda, vo, results, c.want)
		}
	}
	if v, err := b.active.Evaluate(`() => { const n = document.getElementById('a'); return n.selectionStart + ',' + n.selectionEnd; }`); err != nil || v != "7,7" {
		t.Errorf("text field reading: the caret is at %v (%v), want it where it was, 7,7", v, err)
	}
	if keys := pageKeys(t, b); len(keys) != 1 || keys[0] != "Tab" {
		t.Errorf("text field reading: the page got keys %v, want only Tab", keys)
	}
	// On a text run of no-break spaces alone (NHS.UK Frontend issue #2270)
	// the line is "space", as the cursor said it, not the raw spaces; the
	// sentence and paragraph are its paragraph's text. NVDA hears none of it.
	nb := openAnnouncing(t, pageServer(t, voNbspPage), "/")
	if _, vo, _ := browseStep(t, nb, press("VO+ArrowRight"), press("VO+ArrowRight")); !reflect.DeepEqual(vo, []string{"Call", "space"}) {
		t.Fatalf("onto the no-break space: VoiceOver %q", vo)
	}
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"VO+L", []string{"space"}},
		{"VO+S", []string{"Call now"}},
		{"VO+P", []string{"Call now"}},
	} {
		if nvda, vo, _ := browseStep(t, nb, press(c.key)); len(nvda) != 0 || !reflect.DeepEqual(vo, c.want) {
			t.Errorf("no-break spaces %s: NVDA %q, VoiceOver %q, want %q", c.key, nvda, vo, c.want)
		}
	}
}

// VoiceOver is a separate program: in NVDA's browse mode VO+ArrowRight moves
// and speaks VoiceOver's cursor as in focus mode, NVDA saying nothing, and
// the key reaches neither the page nor NVDA's browse mode cursor.
func TestE2EVoiceOverOnInBrowseMode(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, voServer(t), "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	nvda, vo, results := browseStep(t, b, press("VO+ArrowRight"))
	if want := []string{"Welcome", "heading level 1", onPage("heading level 1")}; len(nvda) != 0 || !reflect.DeepEqual(vo, want) || len(results) != 1 || strings.Contains(results[0], "VoiceOver is off") {
		t.Errorf("browse mode VO+ArrowRight: NVDA %q, VoiceOver %q (want %q), result %q", nvda, vo, want, results)
	}
	if nvda, vo, _ := browseStep(t, b, press("VO+ArrowRight")); len(nvda) != 0 || !reflect.DeepEqual(vo, []string{"Fresh fruit daily. Order today."}) {
		t.Errorf("browse mode VO+ArrowRight again: NVDA %q, VoiceOver %q", nvda, vo)
	}
	// NVDA's cursor didn't move: ArrowDown reads the second line, and
	// VoiceOver says nothing for NVDA's key.
	if nvda, vo, _ := browseStep(t, b, press("ArrowDown")); !reflect.DeepEqual(nvda, []string{"Fresh fruit daily. Order today."}) || len(vo) != 0 {
		t.Errorf("ArrowDown after VO keys: NVDA %q, VoiceOver %q", nvda, vo)
	}
	if got := NVDAMode(b); got != action.NVDAModeBrowse {
		t.Errorf("mode = %q, want Browse", got)
	}
}

const voKeysPage = `<!doctype html><title>VO Keys</title>
<main><h1>Settings</h1>
<p><input type="checkbox" id="c"> <label for="c">Agree</label></p>
<p><label for="t">Notes</label> <textarea id="t"></textarea></p>
</main>
<script>window.keys = []; document.addEventListener('keydown', (e) => window.keys.push((e.ctrlKey ? 'Control+' : '') + (e.altKey ? 'Alt+' : '') + e.key), true);</script>`

// voLenJS defines voLen(pt, units) in a page's script: a length of pt CSS
// pixels as VoiceOver says it in "Speak size and position in" units
// ("inches" when none: 72 points to the inch; "millimeters": 25.4 to the
// inch; "points"): inches to two decimals, millimeters one, points whole, singular for 1, as voLength words it.
const voLenJS = `
	const voLen = (pt, u) => {
		const d = u === "points" ? 0 : u === "millimeters" ? 1 : 2, k = 10 ** d, v = u === "points" ? pt : u === "millimeters" ? pt / 72 * 25.4 : pt / 72;
		const n = Math.round(v * k) / k;
		const w = { points: ['point', 'points'], millimeters: ['millimeter', 'millimeters'] }[u] || ['inch', 'inches'];
		return n + ' ' + w[n === 1 ? 0 : 1];
	};`

// VoiceOver's report commands: VO-Z repeats its last phrase, VO-Shift-C
// copies it (NVDA+C reads it), VO-Fn-F3 / F4 describe the focused item in
// full, VO-Fn-F4-F4 the insertion point, VO-Fn-F2 the window's title (no
// " - Google Chrome" on a Mac), VO-Fn-F7 the date and time, and VO-Tab lets
// the next key through. Their speech is VoiceOver's alone, and no VO key
// reaches the page or NVDA.
func TestE2EVoiceOverReportCommands(t *testing.T) {
	e2e(t)
	saved := clock
	clock = func() time.Time { return time.Date(2026, 12, 6, 15, 45, 30, 0, time.Local) }
	t.Cleanup(func() { clock = saved })
	b := openAnnouncing(t, pageServer(t, voKeysPage), "/")
	SetVoiceOverTabInteract(b, false) // Tab only focuses the text area, as the cursor tracking test needs
	step := func(key string) (nvda, vo, results []string) {
		t.Helper()
		return browseStep(t, b, press(key))
	}
	voOnly := func(key string, want []string) {
		t.Helper()
		if nvda, vo, _ := step(key); len(nvda) != 0 || (len(vo) != 0 || len(want) != 0) && !reflect.DeepEqual(vo, want) {
			t.Errorf("%s: VoiceOver %q, NVDA %q; want VoiceOver %q, NVDA nothing", key, vo, nvda, want)
		}
	}

	if _, _, res := step("VO+z"); len(res) != 1 || !strings.Contains(res[0], "nothing to repeat") {
		t.Errorf("VO+Z with nothing said: results %q", res)
	}
	// Focus on the checkbox, then its hint after VoiceOver's pause (see
	// hints.go).
	_, focusVO, _ := step("Tab")
	if len(focusVO) < 6 || !reflect.DeepEqual(focusVO[len(focusVO)-6:], []string{"Agree", "unchecked", "checkbox", "main", onIn("checkbox", "main"), checkboxHint}) {
		t.Fatalf("Tab: VoiceOver %q", focusVO)
	}
	nvdaLast, _, _ := step("NVDA+x")
	do(t, b, js(`1`)) // so the next NVDA+X is no repeated press

	// VO+Z repeats VoiceOver's last utterance, the hint it spoke last, and
	// NVDA's last speech stays NVDA's.
	voOnly("VO+z", []string{onIn("checkbox", "main"), checkboxHint})
	voOnly("VO+Z", []string{onIn("checkbox", "main"), checkboxHint})
	if nvda, vo, _ := step("NVDA+x"); !reflect.DeepEqual(nvda, nvdaLast) || len(vo) != 0 {
		t.Errorf("NVDA+X after VO+Z: NVDA %q, VoiceOver %q; want NVDA %q", nvda, vo, nvdaLast)
	}

	// VO+Fn+F4 (and F3, the VoiceOver cursor following focus) reads the
	// focused checkbox in full, as it is now.
	voOnly("VO+Fn+F4", []string{"Agree", "unchecked", "checkbox"})
	if _, vo, _ := step("Space"); !reflect.DeepEqual(vo, []string{"checked", "Agree", "checkbox"}) {
		t.Errorf("Space: VoiceOver %q", vo)
	}
	voOnly("VO+Fn+F3", []string{"Agree", "checked", "checkbox"})
	voOnly("VO+Fn+3", []string{"Agree", "checked", "checkbox"})
	voOnly("VO+z", []string{"Agree", "checked", "checkbox"})

	// VO+Shift+C copies it silently, and NVDA+C reads it.
	if nvda, vo, res := step("VO+Shift+c"); len(nvda) != 0 || len(vo) != 0 || len(res) != 1 || !strings.Contains(res[0], "copied") {
		t.Errorf("VO+Shift+C: NVDA %q, VoiceOver %q, results %q", nvda, vo, res)
	}
	if nvda, _, _ := step("NVDA+c"); !reflect.DeepEqual(nvda, []string{"Agree, checked, checkbox"}) {
		t.Errorf("NVDA+C after VO+Shift+C: NVDA %q", nvda)
	}

	takePageKeys(t, b)
	voOnly("VO+Fn+F2", []string{"VO Keys"})
	// VO+Fn+F2 again: the Window Chooser, the one window by that title; typing
	// filters it, Return keeps the window.
	if nvda, vo, res := step("VO+Fn+F2"); len(nvda) != 0 || !reflect.DeepEqual(vo, []string{"Window Chooser", "VO Keys"}) || len(res) != 1 || !strings.Contains(res[0], "Window Chooser (1 item") {
		t.Errorf("VO+Fn+F2 twice: NVDA %q, VoiceOver %q, results %q", nvda, vo, res)
	}
	if nvda, vo, res := browseStep(t, b, typeKeys("zz")); len(nvda) != 0 || len(vo) != 0 || len(res) == 0 || !strings.Contains(res[len(res)-1], "no item matches") {
		t.Errorf("typing in the Window Chooser: NVDA %q, VoiceOver %q, results %q", nvda, vo, res)
	}
	voOnly("Backspace", []string{"VO Keys"})
	if nvda, vo, res := step("Enter"); len(nvda) != 0 || len(vo) != 0 || len(res) != 1 || !strings.Contains(res[0], "active one already") || voMenuOpen(b) {
		t.Errorf("Return in the Window Chooser: NVDA %q, VoiceOver %q, results %q", nvda, vo, res)
	}
	voOnly("VO+Fn+F2+F2", []string{"Window Chooser", "VO Keys"}) // written as one key
	step("Escape")
	// VO+Fn+F1: the app and its windows; again the Application Chooser.
	voOnly("VO+Fn+F1", []string{"Google Chrome", "1 window"})
	voOnly("VO+Fn+1", []string{"Application Chooser", "Google Chrome"})
	if _, _, res := step("Escape"); len(res) != 1 || !strings.Contains(res[0], "Application Chooser closed") {
		t.Errorf("Escape in the Application Chooser: results %q", res)
	}
	// VO+Fn+Command+F2: the window's size and ninth of the screen; again its
	// top left and that nothing overlaps it. In inches by default, in
	// points or millimetres as "Speak size and position in" says.
	wv, werr := b.active.Evaluate(`() => {` + voLenJS + `
		const w = outerWidth || innerWidth, h = outerHeight || innerHeight;
		const third = (f) => Math.min(Math.max(Math.floor(f * 3), 0), 2);
		const row = ['top', '', 'bottom'][third((screenY + h / 2) / screen.height)];
		const col = ['left', '', 'right'][third((screenX + w / 2) / screen.width)];
		return ['width ' + voLen(w) + ', height ' + voLen(h), ((row + ' ' + col).trim() || 'center') + ' of the screen', 'x ' + voLen(screenX) + ', y ' + voLen(screenY),
			'width ' + voLen(w, 'points') + ', height ' + voLen(h, 'points'), 'x ' + voLen(screenX, 'millimeters') + ', y ' + voLen(screenY, 'millimeters')];
	}`)
	if werr != nil {
		t.Fatal(werr)
	}
	win := wv.([]any)
	if !strings.Contains(win[0].(string), " inches") {
		t.Errorf("the window's size in inches: %q", win[0])
	}
	voOnly("VO+Fn+Command+F2", []string{win[0].(string), win[1].(string)})
	voOnly("VO+Command+Fn+2", []string{win[2].(string), "nothing overlaps it"})
	voOnly("VO+Fn+Command+F2+F2", []string{win[2].(string), "nothing overlaps it"})
	SetVoiceOverSizeUnits(b, preset.VoiceOverSizePoints)
	voOnly("VO+Fn+Command+F2", []string{win[3].(string), win[1].(string)})
	SetVoiceOverSizeUnits(b, preset.VoiceOverSizeMillimeters)
	voOnly("VO+Fn+Command+F2+F2", []string{win[4].(string), "nothing overlaps it"})
	SetVoiceOverSizeUnits(b, "")
	// The keys with nothing to do, and those that leave the browser: nothing
	// said, the result says why.
	for key, why := range map[string]string{
		"VO+Shift+Fn+F2": "active one already", "VO+Shift+Z": "not simulated", "VO+Command+Escape": "close Chrome's only window",
		"VO+~": "resizing Chrome's window by VoiceOver isn't simulated", "VO+Shift+`": "resizing Chrome's window by VoiceOver isn't simulated",
		"VO+`": "moving Chrome's window by VoiceOver isn't simulated", "VO+Command+~": "resizing an object by VoiceOver isn't simulated",
		"VO+Command+`": "moving an object by VoiceOver isn't simulated",
		"VO+D":         "to the Dock", "VO+Shift+D": "to the desktop", "VO+M+M": "status menus",
		"VO+O": "Notification Center", "VO+Shift+O": "Control Center", "VO+Shift+J": "input method",
		"VO+Command+Backslash": "parent folder", "VO+Fn+F8": "VoiceOver Utility",
		"VO+Fn+Command+F8": "VoiceOver Tutorial", "VO+?": "VoiceOver User Guide",
	} {
		if nvda, vo, res := step(key); len(nvda) != 0 || len(vo) != 0 || len(res) != 1 || !strings.Contains(res[0], why) || voMenuOpen(b) {
			t.Errorf("%s: NVDA %q, VoiceOver %q, results %q; want nothing said, the result naming %q", key, nvda, vo, res, why)
		}
	}
	// VO+M moves to Chrome's menu bar instead (vomenubar.go, see
	// TestE2EVoiceOverMenuBar); Escape leaves it, saying nothing.
	voOnly("VO+M", []string{"menu bar", "Apple", "menu bar item"})
	if !voChromeMenuOpen(b) {
		t.Error("VO+M: no menu bar")
	}
	if nvda, vo, res := step("Escape"); len(nvda) != 0 || len(vo) != 0 || len(res) != 1 || !strings.Contains(res[0], "left Chrome's menu bar") || voChromeMenuOpen(b) {
		t.Errorf("Escape in the menu bar: NVDA %q, VoiceOver %q, results %q", nvda, vo, res)
	}
	// VO+Shift+K turns Option-key commands on, then off (vocommands.go): it
	// no longer leaves the browser.
	voOnly("VO+Shift+K", []string{"Option key commands on"})
	if _, _, res := step("VO+Shift+K"); len(res) != 1 || !strings.Contains(res[0], "Option-key commands off") {
		t.Errorf("VO+Shift+K again: results %q", res)
	}
	if keys := takePageKeys(t, b); len(keys) != 0 {
		t.Errorf("the page got keys %v", keys)
	}
	voOnly("VO+Fn+F7", []string{"Sunday, December 6, 2026 at 3:45 PM"})
	if nvda, vo, res := step("VO+F4"); len(nvda) != 0 || len(vo) != 0 || len(res) != 1 || !strings.Contains(res[0], "not simulated") {
		t.Errorf("VO+F4 without Fn: NVDA %q, VoiceOver %q, results %q", nvda, vo, res)
	}

	// VO+Fn+F4 twice in a text item: the insertion point; anything between
	// starts over.
	do(t, b, typeText("#t", "ab\ncd"), press("ArrowLeft"))
	browseStep(t, b)
	voOnly("VO+Fn+F4", []string{"Notes", "ab\ncd", "text entry area"}) // a textarea: AppKit's AXTextArea
	// Apple's sentence: the caret's offset from the text area's top left, in
	// inches to two decimals, then its role.
	var inX, inY float64
	if _, vo, _ := step("VO+Fn+F4"); len(vo) != 1 {
		t.Errorf("VO+Fn+F4 twice: VoiceOver %q", vo)
	} else if n, err := fmt.Sscanf(vo[0], "Insertion point is %f inches right, %f inches down from top-left corner of text entry area", &inX, &inY); n != 2 || err != nil || inX <= 0 || inX > 0.5 || inY < 0 || inY > 1 {
		t.Errorf("VO+Fn+F4 twice: VoiceOver %q (%v), want decimal inches", vo, err)
	}
	if _, _, res := step("VO+Fn+4"); len(res) != 1 || !strings.Contains(res[0], "inches") || strings.Contains(res[0], "doesn't document") {
		t.Errorf("VO+Fn+4 twice: results %q", res)
	}
	// In points: after the "c" of the second line, right of the box's
	// padding and down a line.
	SetVoiceOverSizeUnits(b, preset.VoiceOverSizePoints)
	step("VO+Fn+F4")
	_, ipVO, _ := step("VO+Fn+F4")
	var ipX, ipY int
	if len(ipVO) != 1 {
		t.Errorf("VO+Fn+F4 twice in points: VoiceOver %q", ipVO)
	} else if n, err := fmt.Sscanf(ipVO[0], "Insertion point is %d points right, %d points down from top-left corner of text entry area", &ipX, &ipY); n != 2 || err != nil || ipX < 6 || ipX > 30 || ipY < 12 || ipY > 40 {
		t.Errorf("VO+Fn+F4 twice in points: VoiceOver %q (%v), want the second line's second character", ipVO, err)
	}
	SetVoiceOverSizeUnits(b, "")
	step("ArrowLeft")
	if _, vo, _ := step("VO+Fn+F4"); len(vo) == 0 || vo[0] != "Notes" {
		t.Errorf("VO+Fn+F4 after another key: VoiceOver %q, want the item again", vo)
	}

	// Interacting with the text area, VO+Fn+F3 reads the word and character
	// at VoiceOver's position in it, twice its total and visible lines
	// (a two-row text area); off it, it describes the item again.
	do(t, b, js(`(() => { const t = document.getElementById('t'); t.value = 'ab\ncd\nef'; t.setSelectionRange(8, 8); })()`))
	browseStep(t, b)
	step("VO+Shift+ArrowDown")
	voOnly("VO+Fn+F3", []string{"ab", "a"})
	voOnly("VO+Fn+F3", []string{"3 lines", "2 visible"})
	step("VO+ArrowRight")
	step("VO+ArrowRight")
	voOnly("VO+Fn+3", []string{"cd", "c"})
	// With phonetic characters on, the character has its phonetic word.
	SetVoiceOverPhoneticCharacters(b, true)
	step("VO+ArrowLeft")
	step("VO+ArrowRight")
	voOnly("VO+Fn+F3", []string{"cd", "c charlie"})
	SetVoiceOverPhoneticCharacters(b, false)
	step("VO+Shift+ArrowUp")
	if _, vo, _ := step("VO+Fn+F3"); len(vo) == 0 || vo[0] != "Notes" {
		t.Errorf("VO+Fn+F3 after interacting: VoiceOver %q, want the item described", vo)
	}
	do(t, b, js(`(() => { const t = document.getElementById('t'); t.value = 'ab\ncd'; t.setSelectionRange(4, 4); })()`))
	browseStep(t, b)

	// VO+Fn+F7 twice and three times (battery, network): not simulated.
	step("VO+Fn+F7")
	if nvda, vo, res := step("VO+Fn+F7"); len(nvda) != 0 || len(vo) != 0 || len(res) != 1 || !strings.Contains(res[0], "battery") {
		t.Errorf("VO+Fn+F7 twice: NVDA %q, VoiceOver %q, results %q", nvda, vo, res)
	}
	if nvda, vo, res := step("VO+Fn+F7"); len(nvda) != 0 || len(vo) != 0 || len(res) != 1 || !strings.Contains(res[0], "network") {
		t.Errorf("VO+Fn+F7 three times: NVDA %q, VoiceOver %q, results %q", nvda, vo, res)
	}
	// VO+Slash creates a custom label: on an unnamed icon button VoiceOver
	// opens its label field ("Label"); typed text goes into it, Return saves
	// it. VoiceOver then says the label in place of the name, NVDA still
	// says the button unnamed, and the page keeps it unnamed.
	do(t, b, js(`(() => { const x = document.createElement('button'); x.id = 'x'; x.innerHTML = '<svg aria-hidden="true" width="10" height="10"></svg>'; document.querySelector('main').appendChild(x); })()`))
	browseStep(t, b)
	if _, vo, _ := step("Tab"); !slices.Contains(vo, "button") || slices.Contains(vo, "Close") {
		t.Errorf("Tab to the unnamed button: VoiceOver %q", vo)
	}
	if nvda, vo, res := step("VO+Slash"); len(nvda) != 0 || !reflect.DeepEqual(vo, []string{"Label"}) || len(res) != 1 || !strings.Contains(res[0], "label field") {
		t.Errorf("VO+Slash: NVDA %q, VoiceOver %q, results %q", nvda, vo, res)
	}
	if nvda, vo, _ := browseStep(t, b, typeKeys("Clos"), press("e")); len(nvda) != 0 || len(vo) != 0 {
		t.Errorf("typing the label: NVDA %q, VoiceOver %q; want nothing said", nvda, vo)
	}
	if nvda, vo, res := step("Enter"); len(nvda) != 0 || len(vo) != 0 || len(res) != 1 || !strings.Contains(res[0], `saved the custom label "Close"`) {
		t.Errorf("Enter in the label field: NVDA %q, VoiceOver %q, results %q", nvda, vo, res)
	}
	voOnly("VO+Fn+F3", []string{"Close", "button"})
	step("Shift+Tab")
	if nvda, vo, _ := step("Tab"); len(vo) < 2 || !reflect.DeepEqual(vo[:2], []string{"Close", "button"}) || slices.Contains(nvda, "Close") || !slices.Contains(nvda, "button") {
		t.Errorf("Tab to the labelled button: VoiceOver %q, NVDA %q; want VoiceOver the label, NVDA the button unnamed", vo, nvda)
	}
	if v, err := b.active.Evaluate(`() => document.getElementById('x').getAttribute('aria-label')`); err != nil || v != nil {
		t.Errorf("the page's button: aria-label %v (%v), want none", v, err)
	}
	// Escape cancels; VO+Slash again renames it.
	step("VO+Slash")
	browseStep(t, b, typeKeys("Shut"))
	step("Escape")
	voOnly("VO+Fn+F3", []string{"Close", "button"})
	step("VO+Slash")
	browseStep(t, b, typeKeys("Shut"))
	step("Enter")
	voOnly("VO+Fn+F3", []string{"Shut", "button"})
	// VO+F and a VO key that moves the cursor close the open label field,
	// unsaved, and the result says so.
	for _, k := range []string{"VO+F", "VO+ArrowLeft"} {
		step("VO+Slash")
		browseStep(t, b, typeKeys("Zed"))
		if _, _, res := step(k); len(res) != 1 || !strings.Contains(res[0], "custom label field closed, unsaved") {
			t.Errorf("%s with the label field open: results %q", k, res)
		}
		if k == "VO+F" {
			step("Escape") // closes the Find field
		}
		if k == "VO+ArrowLeft" {
			step("VO+ArrowRight") // back to the button
		}
		voOnly("VO+Fn+F3", []string{"Shut", "button"})
	}
	// A VO key that opens a menu closes the field too: the rotor's Enter moves
	// the cursor, and typing then saves nothing.
	step("VO+Slash")
	browseStep(t, b, typeKeys("Zed"))
	if _, _, res := step("VO+U"); len(res) != 1 || !strings.Contains(res[0], "custom label field closed, unsaved") {
		t.Errorf("VO+U with the label field open: results %q", res)
	}
	step("Enter") // the rotor jumps to its first item, moving the cursor
	browseStep(t, b, typeKeys("Zed"))
	step("Enter")
	step("VO+Shift+Fn+F4") // the cursor back to the focused button
	voOnly("VO+Fn+F3", []string{"Shut", "button"})
	// VO+H+H opens the Commands menu and closes the field the same way.
	step("VO+Slash")
	browseStep(t, b, typeKeys("Zed"))
	if _, _, res := step("VO+H+H"); len(res) != 1 || !strings.Contains(res[0], "custom label field closed, unsaved") {
		t.Errorf("VO+H+H with the label field open: results %q", res)
	}
	step("Escape") // closes the menu
	browseStep(t, b, typeKeys("Q"))
	voOnly("VO+Fn+F3", []string{"Shut", "button"})
	// On a group (the main landmark, left with VO+Shift+ArrowUp) no field
	// opens and nothing is said.
	step("VO+Shift+ArrowUp")
	if nvda, vo, res := step("VO+Slash"); len(nvda) != 0 || len(vo) != 0 || len(res) != 1 || !strings.Contains(res[0], "can't create labels for toolbars or groups") {
		t.Errorf("VO+Slash on a group: NVDA %q, VoiceOver %q, results %q", nvda, vo, res)
	}
	step("VO+Shift+Fn+F4") // the cursor back to the focused button
	// An empty label removes it.
	step("VO+Slash")
	if _, _, res := step("Enter"); len(res) != 1 || !strings.Contains(res[0], "removed") {
		t.Errorf("Enter in an empty label field: results %q", res)
	}
	voOnly("VO+Fn+F3", []string{"button"})
	step("Shift+Tab")
	do(t, b, js(`document.getElementById('x').remove()`))
	browseStep(t, b)

	// VO+Fn+F6 reads the selected text, the not-found sound with none.
	voOnly("VO+Fn+F6", []string{voSoundNotFound})
	do(t, b, js(`document.getElementById('t').setSelectionRange(0, 2)`))
	browseStep(t, b)
	voOnly("VO+Fn+F6", []string{"ab"})
	voOnly("VO+Fn+6", []string{"ab"})

	// VO+Shift+Fn+F3 turns cursor tracking off: the cursor stays on the
	// text area when focus moves, and focus stays when the cursor moves.
	// VO+Fn+Command+F4 brings focus to the cursor, VO+Shift+Fn+F4 the
	// cursor to focus; tracking on again, the cursor follows focus.
	activeID := func() string {
		t.Helper()
		v, err := b.active.Evaluate(`() => document.activeElement.id`)
		if err != nil {
			t.Fatal(err)
		}
		return v.(string)
	}
	voOnly("VO+Shift+Fn+F3", []string{"Cursor tracking off"})
	step("Shift+Tab") // focus to the checkbox
	if _, vo, _ := step("VO+Fn+F3"); len(vo) == 0 || vo[0] != "Notes" {
		t.Errorf("VO+Fn+F3 with tracking off: VoiceOver %q, want the text area still", vo)
	}
	voOnly("VO+Shift+Fn+F4", []string{"Agree", "checked", "checkbox"})
	if nvda, vo, _ := step("VO+Shift+End"); len(nvda) != 0 || len(vo) == 0 || vo[0] != "Notes" || activeID() != "c" {
		t.Errorf("VO+Shift+End with tracking off: NVDA %q, VoiceOver %q, focus on %q; want the text area said by VoiceOver alone, focus staying", nvda, vo, activeID())
	}
	if nvda, _, res := step("VO+Fn+Command+F4"); len(nvda) == 0 || nvda[0] != "Notes" || activeID() != "t" || !strings.Contains(res[0], "moved keyboard focus") {
		t.Errorf("VO+Fn+Command+F4: NVDA %q, focus on %q, results %q; want focus on the text area", nvda, activeID(), res)
	}
	voOnly("VO+Shift+Fn+F3", []string{"Cursor tracking on"})
	step("Shift+Tab")
	voOnly("VO+Fn+F3", []string{"Agree", "checked", "checkbox"})
	step("Tab")

	// VO+Fn+F5 describes the item under the mouse pointer; again, the
	// pointer's x and y on the screen, a third time in the window (inches
	// from the top left by default, the window's chrome above the page).
	// The hover itself says the heading ("Speak text under mouse after
	// delay", on by default), the VoiceOver cursor staying; again, nothing.
	if _, vo, _ := browseStep(t, b, hover("h1")); !reflect.DeepEqual(vo, []string{"Settings", "heading level 1"}) {
		t.Errorf("hover over the heading: VoiceOver %q, want the heading said (Speak text under mouse after delay)", vo)
	}
	if _, vo, _ := browseStep(t, b, hover("h1")); len(vo) != 0 {
		t.Errorf("hover over the heading again: VoiceOver %q, want nothing", vo)
	}
	v, err := b.active.Evaluate(`() => {` + voLenJS + `
		const r = document.querySelector('h1').getBoundingClientRect();
		const dw = Math.max(0, outerWidth - innerWidth), dh = Math.max(0, outerHeight - innerHeight);
		const x = r.x + r.width / 2 + dw / 2, y = r.y + r.height / 2 + dh - dw / 2;
		return ['x ' + voLen(x + screenX) + ', y ' + voLen(y + screenY), 'x ' + voLen(x) + ', y ' + voLen(y),
			'x ' + voLen(x + screenX, 'points') + ', y ' + voLen(y + screenY, 'points'), 'x ' + voLen(x, 'millimeters') + ', y ' + voLen(y, 'millimeters')];
	}`)
	if err != nil {
		t.Fatal(err)
	}
	at := v.([]any)
	voOnly("VO+Fn+F5", []string{"Settings", "heading level 1"})
	voOnly("VO+Fn+F5", []string{at[0].(string)})
	voOnly("VO+Fn+5", []string{at[1].(string)})
	voOnly("VO+Fn+F5", []string{"Settings", "heading level 1"})
	// Written as one key: Apple's VO-Fn-F5-F5 and VO-Fn-F5-F5-F5.
	voOnly("VO+Fn+F5+F5", []string{at[0].(string)})
	voOnly("VO+Fn+F5+F5+F5", []string{at[1].(string)})
	// In points, then millimetres ("Speak size and position in").
	SetVoiceOverSizeUnits(b, preset.VoiceOverSizePoints)
	voOnly("VO+Fn+F5+F5", []string{at[2].(string)})
	SetVoiceOverSizeUnits(b, preset.VoiceOverSizeMillimeters)
	voOnly("VO+Fn+F5+F5+F5", []string{at[3].(string)})
	SetVoiceOverSizeUnits(b, "")
	// VO+Shift+Fn+F5 brings the VoiceOver cursor to the pointer's item,
	// focus staying (a heading takes none).
	voOnly("VO+Shift+Fn+F5", []string{"Settings", "heading level 1", onIn("heading level 1", "main")})
	voOnly("VO+Fn+F3", []string{"Settings", "heading level 1"})
	if activeID() != "t" {
		t.Errorf("VO+Shift+Fn+F5: focus on %q, want it on the text area still", activeID())
	}

	// VO+Fn+Command+F3 on the heading: its size (in inches by default) and
	// the ninth of the screen it is in; twice its top left on the screen and
	// what overlaps it.
	v, err = b.active.Evaluate(`() => {` + voLenJS + `
		const r = document.querySelector('h1').getBoundingClientRect();
		const dw = Math.max(0, outerWidth - innerWidth), dh = Math.max(0, outerHeight - innerHeight);
		const ox = dw / 2 + screenX, oy = dh - dw / 2 + screenY;
		const third = (f) => Math.min(Math.max(Math.floor(f * 3), 0), 2);
		const row = ['top', '', 'bottom'][third((r.y + r.height / 2 + oy) / screen.height)];
		const col = ['left', '', 'right'][third((r.x + r.width / 2 + ox) / screen.width)];
		const section = (row + ' ' + col).trim() || 'center';
		return ['width ' + voLen(r.width) + ', height ' + voLen(r.height), section + ' of the screen',
			'x ' + voLen(r.x + ox) + ', y ' + voLen(r.y + oy),
			'width ' + voLen(r.width, 'millimeters') + ', height ' + voLen(r.height, 'millimeters'),
			'x ' + voLen(r.x + ox, 'points') + ', y ' + voLen(r.y + oy, 'points')];
	}`)
	if err != nil {
		t.Fatal(err)
	}
	place := v.([]any)
	voOnly("VO+Fn+Command+F3", []string{place[0].(string), place[1].(string)})
	voOnly("VO+Fn+Command+F3", []string{place[2].(string), "nothing overlaps it"})
	SetVoiceOverSizeUnits(b, preset.VoiceOverSizeMillimeters)
	voOnly("VO+Fn+Command+F3", []string{place[3].(string), place[1].(string)})
	SetVoiceOverSizeUnits(b, preset.VoiceOverSizePoints)
	voOnly("VO+Fn+Command+F3", []string{place[4].(string), "nothing overlaps it"})
	SetVoiceOverSizeUnits(b, "")
	do(t, b, js(`(() => {
		const d = document.createElement('div');
		d.id = 'over';
		d.textContent = 'Banner';
		const r = document.querySelector('h1').getBoundingClientRect();
		d.style.cssText = 'position:absolute;left:' + (r.x + scrollX) + 'px;top:' + (r.y + scrollY) + 'px;width:80px;height:10px;background:#fff';
		document.body.appendChild(d);
	})()`))
	browseStep(t, b)
	voOnly("VO+Command+Fn+3", []string{place[0].(string), place[1].(string)})
	voOnly("VO+Fn+Command+F3", []string{place[2].(string), "overlapped by Banner"})
	do(t, b, js(`document.getElementById('over').remove()`))
	browseStep(t, b)
	// An item drawn beneath the heading doesn't overlap it.
	do(t, b, js(`(() => {
		const d = document.createElement('div');
		d.id = 'under';
		d.textContent = 'Under';
		const h = document.querySelector('h1');
		const r = h.getBoundingClientRect();
		h.style.cssText = 'position:relative;z-index:2;background:#fff';
		d.style.cssText = 'position:absolute;z-index:1;left:' + (r.x + scrollX) + 'px;top:' + (r.y + scrollY) + 'px;width:80px;height:10px';
		document.body.appendChild(d);
	})()`))
	browseStep(t, b)
	voOnly("VO+Command+Fn+3", []string{place[0].(string), place[1].(string)})
	voOnly("VO+Fn+Command+F3", []string{place[2].(string), "nothing overlaps it"})
	do(t, b, js(`(() => { document.getElementById('under').remove(); document.querySelector('h1').style.cssText = ''; })()`))
	browseStep(t, b)
	// So does one with a negative z-index, though its paint layer is numbered after the page's.
	do(t, b, js(`(() => {
		const d = document.createElement('div');
		d.id = 'behind';
		d.textContent = 'Behind';
		const r = document.querySelector('h1').getBoundingClientRect();
		d.style.cssText = 'position:absolute;z-index:-1;left:' + (r.x + scrollX) + 'px;top:' + (r.y + scrollY) + 'px;width:80px;height:10px';
		document.body.appendChild(d);
	})()`))
	browseStep(t, b)
	voOnly("VO+Command+Fn+3", []string{place[0].(string), place[1].(string)})
	voOnly("VO+Fn+Command+F3", []string{place[2].(string), "nothing overlaps it"})
	do(t, b, js(`document.getElementById('behind').remove()`))
	browseStep(t, b)

	// A negative z-index sits beneath the in-flow content of its own stacking
	// context only: a backdrop inside a positive z-index context is above it.
	do(t, b, js(`(() => {
		const w = document.createElement('div');
		w.id = 'ctx';
		const d = document.createElement('div');
		d.textContent = 'Backdrop';
		const r = document.querySelector('h1').getBoundingClientRect();
		w.style.cssText = 'position:absolute;z-index:1;left:' + (r.x + scrollX) + 'px;top:' + (r.y + scrollY) + 'px;width:80px;height:10px';
		d.style.cssText = 'position:absolute;z-index:-1;left:0;top:0;width:80px;height:10px';
		w.appendChild(d);
		document.body.appendChild(w);
	})()`))
	browseStep(t, b)
	voOnly("VO+Command+Fn+3", []string{place[0].(string), place[1].(string)})
	voOnly("VO+Fn+Command+F3", []string{place[2].(string), "overlapped by Backdrop"})
	do(t, b, js(`document.getElementById('ctx').remove()`))
	browseStep(t, b)
	// z-index has no effect on a non-positioned element: it doesn't hide it.
	do(t, b, js(`(() => {
		const d = document.createElement('div');
		d.id = 'flat';
		d.textContent = 'Flat';
		const r = document.querySelector('h1').getBoundingClientRect();
		d.style.cssText = 'position:absolute;left:' + (r.x + scrollX) + 'px;top:' + (r.y + scrollY) + 'px;width:80px;height:10px;background:#fff';
		const e = document.createElement('div');
		e.id = 'flatwrap';
		e.style.cssText = 'z-index:-1';
		e.appendChild(d);
		document.body.appendChild(e);
	})()`))
	browseStep(t, b)
	voOnly("VO+Command+Fn+3", []string{place[0].(string), place[1].(string)})
	voOnly("VO+Fn+Command+F3", []string{place[2].(string), "overlapped by Flat"})
	do(t, b, js(`document.getElementById('flatwrap').remove()`))
	browseStep(t, b)

	// Both inside one position:relative wrapper with z-index auto: the
	// positioned badge is still painted above the in-flow heading.
	do(t, b, js(`(() => {
		const h = document.querySelector('h1');
		const w = document.createElement('div');
		w.id = 'relwrap';
		w.style.cssText = 'position:relative';
		h.parentNode.insertBefore(w, h);
		w.appendChild(h);
		const d = document.createElement('div');
		d.textContent = 'Badge';
		d.style.cssText = 'position:absolute;left:0;top:0;width:80px;height:10px;background:#fff';
		w.appendChild(d);
	})()`))
	browseStep(t, b)
	voOnly("VO+Command+Fn+3", []string{place[0].(string), place[1].(string)})
	voOnly("VO+Fn+Command+F3", []string{place[2].(string), "overlapped by Badge"})
	do(t, b, js(`(() => {
		const w = document.getElementById('relwrap');
		w.parentNode.insertBefore(w.querySelector('h1'), w);
		w.remove();
	})()`))
	browseStep(t, b)

	// A click-through overlay (pointer-events:none) painted over it still overlaps it.
	do(t, b, js(`(() => {
		const d = document.createElement('div');
		d.id = 'ghost';
		d.textContent = 'Overlay';
		const r = document.querySelector('h1').getBoundingClientRect();
		d.style.cssText = 'position:absolute;pointer-events:none;background:rgba(255,0,0,.8);left:' + (r.x + scrollX) + 'px;top:' + (r.y + scrollY) + 'px;width:80px;height:10px';
		document.body.appendChild(d);
	})()`))
	browseStep(t, b)
	// The report leaves no trace the page can observe.
	do(t, b, js(`(() => { window.muts = 0; new MutationObserver(r => { window.muts += r.length; }).observe(document.documentElement, {subtree: true, childList: true, attributes: true, characterData: true}); })()`))
	voOnly("VO+Command+Fn+3", []string{place[0].(string), place[1].(string)})
	voOnly("VO+Fn+Command+F3", []string{place[2].(string), "overlapped by Overlay"})
	if muts, err := b.active.Evaluate(`() => window.muts`); err != nil || (muts != 0 && muts != float64(0)) {
		t.Errorf("the page saw %v DOM mutations from the overlap report (%v), want 0", muts, err)
	}
	do(t, b, js(`document.getElementById('ghost').remove()`))
	browseStep(t, b)

	// A group over it holding several items: the group is one overlap, what
	// is inside it is not listed again, and a second real overlap still shows.
	do(t, b, js(`(() => {
		const r = document.querySelector('h1').getBoundingClientRect();
		const x = r.x + scrollX, y = r.y + scrollY;
		const d = document.createElement('div');
		d.id = 'promo';
		d.setAttribute('role', 'dialog');
		d.setAttribute('aria-label', 'Promo');
		d.style.cssText = 'position:absolute;z-index:5;background:#fff;left:' + x + 'px;top:' + y + 'px;width:80px;height:30px';
		d.innerHTML = '<h2>Sale</h2><button>Buy</button><a href="#x">More</a>';
		document.body.appendChild(d);
		const e = document.createElement('div');
		e.id = 'second';
		e.textContent = 'Second';
		e.style.cssText = 'position:absolute;z-index:6;background:#fff;left:' + x + 'px;top:' + y + 'px;width:80px;height:10px';
		document.body.appendChild(e);
	})()`))
	browseStep(t, b)
	voOnly("VO+Command+Fn+3", []string{place[0].(string), place[1].(string)})
	voOnly("VO+Fn+Command+F3", []string{place[2].(string), "overlapped by Promo", "overlapped by Second"})
	do(t, b, js(`(() => { document.getElementById('promo').remove(); document.getElementById('second').remove(); })()`))
	browseStep(t, b)

	// A tall heading, taller than the page: its ninth is where its part on
	// the screen is, and an item painted over its part below the fold still
	// overlaps it.
	do(t, b, js(`(() => {
		const h = document.querySelector('h1');
		h.style.cssText = 'height:3000px;position:relative;z-index:1';
		const d = document.createElement('div');
		d.id = 'far';
		d.textContent = 'Far';
		const r = h.getBoundingClientRect();
		d.style.cssText = 'position:absolute;z-index:3;background:#fff;left:' + (r.x + scrollX) + 'px;top:' + (r.y + scrollY + 2800) + 'px;width:80px;height:10px';
		document.body.appendChild(d);
	})()`))
	browseStep(t, b)
	v, err = b.active.Evaluate(`() => {` + voLenJS + `
		const r = document.querySelector('h1').getBoundingClientRect();
		const dw = Math.max(0, outerWidth - innerWidth), dh = Math.max(0, outerHeight - innerHeight);
		const ox = dw / 2 + screenX, oy = dh - dw / 2 + screenY;
		const l = Math.max(r.left, 0), rt = Math.min(r.right, innerWidth), tp = Math.max(r.top, 0), bt = Math.min(r.bottom, innerHeight);
		const third = (f) => Math.min(Math.max(Math.floor(f * 3), 0), 2);
		const row = ['top', '', 'bottom'][third(((tp + bt) / 2 + oy) / screen.height)];
		const col = ['left', '', 'right'][third(((l + rt) / 2 + ox) / screen.width)];
		const section = (row + ' ' + col).trim() || 'center';
		return ['width ' + voLen(r.width) + ', height ' + voLen(3000), section + ' of the screen', 'x ' + voLen(r.x + ox) + ', y ' + voLen(r.y + oy)];
	}`)
	if err != nil {
		t.Fatal(err)
	}
	tall := v.([]any)
	voOnly("VO+Command+Fn+3", []string{tall[0].(string), tall[1].(string)})
	voOnly("VO+Fn+Command+F3", []string{tall[2].(string), "overlapped by Far"})
	do(t, b, js(`(() => { document.getElementById('far').remove(); document.querySelector('h1').style.cssText = ''; })()`))
	browseStep(t, b)

	// The pointer over an iframe's empty part: VoiceOver describes the
	// frame's own web area, as Chromium's hit test stops there.
	do(t, b, js(`(() => {
		const f = document.createElement('iframe');
		f.id = 'pf';
		f.style.cssText = 'position:fixed;left:0;top:0;width:200px;height:120px';
		f.srcdoc = '<title>Inner</title><p>Inside frame</p>';
		document.body.appendChild(f);
		return new Promise(r => { f.onload = () => r(1); });
	})()`))
	browseStep(t, b)
	// Speak text under mouse after delay says nothing over only a web area.
	if _, vo, _ := browseStep(t, b, hover("#pf")); len(vo) != 0 {
		t.Errorf("hover over the frame's empty part: VoiceOver %q, want nothing", vo)
	}
	voOnly("VO+Fn+F5", []string{"Inner", "web content"})
	voOnly("VO+Shift+Fn+F5", []string{"Inner", "web content"})
	voOnly("VO+Fn+F3", []string{"Inner", "web content"})
	// VO+Fn+Command+F5 from the frame's web area puts the pointer over the
	// iframe. The hover over the heading says it again: the frame's web
	// area between forgot the item said last under the mouse.
	if _, vo, _ := browseStep(t, b, hover("h1")); !reflect.DeepEqual(vo, []string{"Settings", "heading level 1"}) {
		t.Errorf("hover over the heading after the frame: VoiceOver %q, want the heading said", vo)
	}
	if _, _, res := step("VO+Fn+Command+F5"); len(res) == 0 || !strings.Contains(res[0], "moved the mouse pointer") {
		t.Errorf("VO+Fn+Command+F5 on the frame's web area: results %q, want the pointer moved", res)
	}
	voOnly("VO+Fn+F5", []string{"Inner", "web content"})
	voOnly("VO+Shift+Fn+F5", []string{"Inner", "web content"})
	if _, vo, _ := step("VO+ArrowRight"); len(vo) == 0 || !strings.Contains(strings.Join(vo, " "), "Inside frame") {
		t.Errorf("VO+ArrowRight after VO+Shift+Fn+F5 on the frame: VoiceOver %q, want it to go into the frame to \"Inside frame\"", vo)
	}
	// VO+ArrowLeft from the frame goes to the item just before it, not into
	// the frame and not two items back.
	voOnly("VO+Shift+Fn+F5", []string{"Inner", "web content"})
	if _, vo, _ := step("VO+ArrowLeft"); len(vo) == 0 || strings.Contains(strings.Join(vo, " "), "Inside frame") {
		t.Errorf("VO+ArrowLeft after VO+Shift+Fn+F5 on the frame: VoiceOver %q, want the item before the frame", vo)
	}
	// VO+Shift+Fn+F4 sends the cursor back to the page's web area, leaving the frame.
	voOnly("VO+Shift+Fn+F5", []string{"Inner", "web content"})
	step("VO+Shift+Fn+F4")
	if _, vo, _ := step("VO+Fn+F3"); strings.Contains(strings.Join(vo, " "), "Inner") {
		t.Errorf("VO+Fn+F3 after VO+Shift+Fn+F4: VoiceOver %q, want the cursor off the frame", vo)
	}
	do(t, b, js(`document.getElementById('pf').remove()`))
	browseStep(t, b)

	// No VO key reached the page; VO+Tab lets the next one through, as the
	// keys VO+ stands for.
	keys := func() string {
		t.Helper()
		_, _, res := browseStep(t, b, js(`window.keys.join(' ')`))
		return res[0]
	}
	if k := keys(); strings.Contains(k, "Control") || strings.Contains(k, "F4") || strings.Contains(k, "z") {
		t.Errorf("page keys %s: a VO key reached the page", k)
	}
	voOnly("VO+Tab", nil)
	if nvda, vo, res := step("VO+z"); len(nvda) != 0 || len(vo) != 0 || len(res) != 1 || !strings.Contains(res[0], "Control+Alt+z") {
		t.Errorf("VO+Z after VO+Tab: NVDA %q, VoiceOver %q, results %q", nvda, vo, res)
	}
	if k := strings.Trim(keys(), `"`); !strings.HasSuffix(k, "Control+Alt+z") {
		t.Errorf("page keys %s, want the passed Control+Alt+z last", k)
	}

	// NVDA's repeat count goes on across VO keys: NVDA+T, VO+Fn+F2, NVDA+T
	// in one batch of actions spells the title.
	if nvda, _, _ := browseStep(t, b, press("NVDA+t"), press("VO+Fn+F2"), press("NVDA+t")); len(nvda) < 4 || nvda[0] != "VO Keys - Google Chrome" || nvda[1] != "(higher pitch)" || nvda[2] != "V" {
		t.Errorf("NVDA+T again after a VO key: NVDA %q, want the title, then it spelled", nvda)
	}

	// VoiceOver is a separate program: in browse mode VO+Z repeats its last
	// phrase as in focus mode, NVDA saying nothing.
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	if nvda, vo, res := step("VO+z"); len(nvda) != 0 || len(vo) == 0 || len(res) != 1 || strings.Contains(res[0], "VoiceOver is off") {
		t.Errorf("VO+Z in browse mode: NVDA %q, VoiceOver %q, results %q", nvda, vo, res)
	}
}

// VO-Shift-R (macOS 27) opens the image recognition menu: its name and
// first item; ArrowUp / ArrowDown move through Image Description, Screen
// Description and Ask About Image; Return runs one, Escape closes. Image
// Description says what VO-Shift-L says; the other two need a vision model
// and say nothing, the result telling so. Keys go to the menu, in NVDA's
// browse mode too: neither the page nor NVDA gets them.
func TestE2EVoiceOverImageRecognitionMenu(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, `<!doctype html><title>Recognition</title>
<h1>Shop</h1>
<img alt="Red apple" width="10" height="10" src="data:image/gif;base64,R0lGODlhAQABAIAAAAAAAP///yH5BAEAAAAALAAAAAABAAEAAAIBRAA7">
<script>window.keys = []; document.addEventListener('keydown', (e) => window.keys.push(e.key), true);</script>`), "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("VO+Home"), press("VO+ArrowRight"))
	if keys := pageKeys(t, b); len(keys) != 0 {
		t.Fatalf("the page got keys %v before the menu", keys)
	}
	for _, c := range []struct {
		key    string
		want   []string
		result string
	}{
		{"VO+Shift+R", []string{"Image Recognition", "Image Description"}, "opened its image recognition menu (3 items"},
		{"ArrowDown", []string{"Screen Description"}, "item 2 of 3"},
		{"ArrowDown", []string{"Ask About Image"}, "item 3 of 3"},
		{"ArrowDown", nil, "no item that way"},
		{"ArrowUp", []string{"Screen Description"}, "item 2 of 3"},
		{"Enter", nil, "Screen Description isn't simulated, and nothing was said: real VoiceOver (macOS 27) describes what the whole screen shows"},
		{"VO+Shift+R", []string{"Image Recognition", "Image Description"}, "opened"},
		{"ArrowDown", []string{"Screen Description"}, "item 2 of 3"},
		{"ArrowDown", []string{"Ask About Image"}, "item 3 of 3"},
		{"Enter", nil, "Ask About Image isn't simulated, and nothing was said: real VoiceOver (macOS 27) lets the user type a question about the image"},
		// Image Description is VO-Shift-L.
		{"VO+Shift+R", []string{"Image Recognition", "Image Description"}, "opened"},
		{"Enter", []string{"Red apple"}, "ran Image Description, as VO+Shift+L does: VoiceOver described the image under the VoiceOver cursor. Real VoiceOver describes the image with Apple Intelligence"},
		{"VO+Shift+L", []string{"Red apple"}, "describes the image with Apple Intelligence"},
		{"VO+Shift+R", []string{"Image Recognition", "Image Description"}, "opened"},
		{"Escape", nil, "image recognition menu closed without moving"},
		// Off an image, Image Description says nothing, as VO-Shift-L.
		{"VO+Home", []string{"Shop", "heading level 1"}, ""},
		{"VO+Shift+R", []string{"Image Recognition", "Image Description"}, "opened"},
		{"Enter", nil, "isn't an image"},
	} {
		nvda, vo, results := browseStep(t, b, press(c.key))
		if len(nvda) != 0 || len(vo) < len(c.want) || !sameSpeech(vo[:len(c.want)], c.want) || len(c.want) == 0 && len(vo) != 0 ||
			len(results) == 0 || !strings.Contains(results[len(results)-1], c.result) {
			t.Errorf("%s: NVDA %q, VoiceOver %q, results %q; want VoiceOver %q, %q", c.key, nvda, vo, results, c.want, c.result)
		}
	}
	if voMenuOpen(b) {
		t.Error("the image recognition menu is still open")
	}
	if keys := pageKeys(t, b); len(keys) != 0 {
		t.Errorf("the page got keys %v, want none", keys)
	}
}

// VO-Command-Space on a slider lists Chromium's actions for it, Decrement
// then Increment; Return on Increment steps it up (its change heard as
// any is). Keys go to the menu, not the page. Interacting with the slider
// or a stepper (VO+Shift+ArrowDown), the VO arrows do the same actions, the
// new value said as focus speech's value change; VO+Shift+ArrowUp stops.
func TestE2EVoiceOverActionsMenu(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, `<!doctype html><title>Actions</title>
<input type="range" id="v" aria-label="Volume" min="0" max="10" value="5">
<input type="number" id="c" aria-label="Count" min="0" max="9" value="2">
<script>window.keys = []; document.addEventListener('keydown', (e) => window.keys.push(e.key), true);</script>`), "/")
	if err := b.active.Focus("#v"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	for _, c := range []struct {
		key    string
		want   []string
		result string
	}{
		{"VO+Command+Space", []string{"Actions", "Decrement"}, "2 items"},
		// While it is open, another menu's VO key (the image recognition
		// menu's) goes to it and does nothing.
		{"VO+Shift+R", nil, "is open: that key does nothing"},
		{"ArrowDown", []string{"Increment"}, "item 2 of 2"},
		{"Enter", nil, `performed its "Increment" action`},
	} {
		nvda, vo, results := browseStep(t, b, press(c.key))
		if c.want != nil && (len(nvda) != 0 || !reflect.DeepEqual(vo, c.want)) || len(results) == 0 || !strings.Contains(results[len(results)-1], c.result) {
			t.Errorf("%s: NVDA %q, VoiceOver %q, results %q; want VoiceOver %q, %q", c.key, nvda, vo, results, c.want, c.result)
		}
	}
	if v, _ := b.active.Evaluate(`() => document.getElementById('v').value`); v != "6" {
		t.Errorf("after Increment: value %v, want 6", v)
	}
	// Interacting with the slider, then the stepper.
	number := false
	for _, c := range []struct {
		key    string
		want   []string
		result string
	}{
		{"VO+Shift+ArrowDown", []string{voSoundInteract}, "interacting with the control"},
		{"VO+ArrowUp", []string{"7"}, "increased"},
		{"VO+ArrowRight", []string{"8"}, "increased"},
		{"VO+ArrowLeft", []string{"7"}, "decreased"},
		{"VO+ArrowDown", []string{"6"}, "decreased"},
		{"VO+Shift+ArrowDown", nil, "already interacting"},
		{"VO+Shift+ArrowUp", []string{voSoundStopInteracting, "out of slider"}, "stopped interacting"},
		// At the page's top level: out of the web area, to Chrome's
		// window (vowindow.go); Tab's focus change brings it back in.
		{"VO+Shift+ArrowUp", []string{voSoundStopInteracting, "out of web content", "Actions", "web content", webAreaHint("Actions"), enterWebAreaHint}, "stopped interacting with the web area"},
		// Tab into the stepper interacts with it already (vo2753).
		{"Tab", nil, ""},
		{"VO+Shift+ArrowDown", nil, "already interacting"},
		{"VO+ArrowUp", []string{"3"}, "increased"},
		{"VO+ArrowLeft", []string{"2"}, "decreased"},
		{"VO+Shift+ArrowUp", []string{voSoundStopInteracting, "out of stepper"}, "stopped interacting"},
	} {
		nvda, vo, results := browseStep(t, b, press(c.key))
		if c.key == "Tab" {
			number = true
			continue
		}
		if !sameSpeech(vo, c.want) || len(results) != 1 || !strings.Contains(results[0], c.result) {
			t.Errorf("%s: NVDA %q, VoiceOver %q, results %q; want VoiceOver %q, %q", c.key, nvda, vo, results, c.want, c.result)
		}
		if stepped := strings.HasPrefix(c.result, "increased") || strings.HasPrefix(c.result, "decreased"); stepped && !number != (len(nvda) != 0) {
			t.Errorf("%s: NVDA said %q, want it to hear a step only (a number input's change is left to the editing echo)", c.key, nvda)
		}
	}
	if v, _ := b.active.Evaluate(`() => document.getElementById('v').value + ',' + document.getElementById('c').value`); v != "6,2" {
		t.Errorf("after interacting: values %v, want 6,2", v)
	}
	// Stopped, VO+ArrowUp moves the cursor again: the value stays.
	browseStep(t, b, press("VO+ArrowUp"))
	if v, _ := b.active.Evaluate(`() => document.getElementById('c').value`); v != "2" {
		t.Errorf("VO+ArrowUp after interacting: value %v, want 2", v)
	}
	if keys := pageKeys(t, b); len(keys) != 1 || keys[0] != "Tab" {
		t.Errorf("the page got keys %v, want only Tab", keys)
	}

	// A <div onclick> has Press (Chromium's IsClickable), which clicks it as
	// VO-Space does; a span inside a clickable element (kClickAncestor) has
	// no actions.
	c := openAnnouncing(t, pageServer(t, `<!doctype html><title>Clickable</title>
<div id="d" tabindex="0" onclick="document.title = 'Opened'">Open settings</div>
<div onclick="1"><span id="in" tabindex="0">Inner</span></div>`), "/")
	if err := c.active.Focus("#d"); err != nil {
		t.Fatal(err)
	}
	if _, vo, _ := browseStep(t, c); !reflect.DeepEqual(vo, []string{"Open settings", "clickable"}) {
		t.Errorf("focus on the div: VoiceOver %q, want \"Open settings\", \"clickable\"", vo)
	}
	for _, s := range []struct {
		key    string
		want   []string
		result string
	}{
		{"VO+Command+Space", []string{"Actions", "Press"}, "1 item"},
		{"Enter", nil, `performed its "Press" action`},
	} {
		nvda, vo, results := browseStep(t, c, press(s.key))
		if s.want != nil && (len(nvda) != 0 || !reflect.DeepEqual(vo, s.want)) || len(results) == 0 || !strings.Contains(results[len(results)-1], s.result) {
			t.Errorf("div onclick %s: NVDA %q, VoiceOver %q, results %q; want VoiceOver %q, %q", s.key, nvda, vo, results, s.want, s.result)
		}
	}
	if title, _ := c.active.Title(); title != "Opened" {
		t.Errorf("Press on the div: title %q, want it clicked", title)
	}
	if err := c.active.Focus("#in"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, c)
	if nvda, vo, results := browseStep(t, c, press("VO+Command+Space")); len(nvda) != 0 || len(vo) != 0 || len(results) != 1 || !strings.Contains(results[0], "has no actions") {
		t.Errorf("span in a clickable div, VO+Command+Space: NVDA %q, VoiceOver %q, results %q", nvda, vo, results)
	}

	// aria-actions: Chromium on macOS gives VoiceOver a custom action per
	// target (accessibilityCustomActions), named by it, after Press; Return
	// clicks the target, focus staying on the tab. ariaActionsElements on
	// ElementInternals gives them too; a target that isn't focusable is
	// dropped, as Blink drops it.
	d := openAnnouncing(t, pageServer(t, `<!doctype html><title>Tabs</title>
<div role="tablist">
<div role="tab" id="t" tabindex="0" aria-selected="true" aria-actions="close1 nofocus">Inbox <button id="close1" aria-label="Close" onclick="window.closeClicks = (window.closeClicks || 0) + 1">x</button><span id="nofocus" role="button" aria-label="Pin">p</span></div>
<x-tab id="x" tabindex="-1">Drafts</x-tab><button id="del" onclick="window.deleted = true">Delete</button>
<div role="tab" id="plain" tabindex="-1">Sent</div>
</div>
<script>
customElements.define('x-tab', class extends HTMLElement {
  constructor() { super(); const i = this.attachInternals(); i.role = 'tab'; i.ariaActionsElements = [document.getElementById('del')]; }
});
</script>`), "/")
	if err := d.active.Focus("#t"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, d)
	for _, s := range []struct {
		key    string
		want   []string
		result string
	}{
		{"VO+Command+Space", []string{"Actions", "Press"}, "2 items"},
		{"ArrowDown", []string{"Close"}, "item 2 of 2"},
		{"Enter", nil, `performed its "Close" action`},
	} {
		nvda, vo, results := browseStep(t, d, press(s.key))
		if s.want != nil && (len(nvda) != 0 || !reflect.DeepEqual(vo, s.want)) || len(results) == 0 || !strings.Contains(results[len(results)-1], s.result) {
			t.Errorf("aria-actions %s: NVDA %q, VoiceOver %q, results %q; want VoiceOver %q, %q", s.key, nvda, vo, results, s.want, s.result)
		}
	}
	if v, _ := d.active.Evaluate(`() => [window.closeClicks, document.activeElement.id].join()`); v != "1,close1" {
		t.Errorf("after Close: clicks, focus %v, want 1,close1 (the close button clicked once, focus moves to it, as Chromium's native click does)", v)
	}
	// A tab with no aria-actions: Press alone.
	for _, s := range []struct {
		sel, count string
	}{{"#x", "2 items"}, {"#plain", "1 item"}} {
		if err := d.active.Focus(s.sel); err != nil {
			t.Fatal(err)
		}
		browseStep(t, d)
		nvda, vo, results := browseStep(t, d, press("VO+Command+Space"))
		if len(nvda) != 0 || !reflect.DeepEqual(vo, []string{"Actions", "Press"}) || len(results) == 0 || !strings.Contains(results[len(results)-1], s.count) {
			t.Errorf("%s VO+Command+Space: NVDA %q, VoiceOver %q, results %q; want VoiceOver Actions, Press, %q", s.sel, nvda, vo, results, s.count)
		}
		if s.sel == "#plain" {
			browseStep(t, d, press("Escape"))
			continue
		}
		if _, vo, _ := browseStep(t, d, press("ArrowDown")); !reflect.DeepEqual(vo, []string{"Delete"}) {
			t.Errorf("ElementInternals' action: VoiceOver %q, want Delete", vo)
		}
		browseStep(t, d, press("Enter"))
		if v, _ := d.active.Evaluate(`() => [window.deleted, document.activeElement.id].join()`); v != "true,del" {
			t.Errorf("ElementInternals' Delete: deleted, focus %v, want true,del (focus moves to the target)", v)
		}
	}
}

// roleWordsPage has the roles Chromium describes to VoiceOver by its own
// role descriptions (AXRoleDescription) rather than VoiceOver's role names.
const roleWordsPage = `<!doctype html><title>Role words</title>
<p><button id="start">Start</button></p>
<p><input type="email" aria-label="Email"> <input type="tel" aria-label="Phone"> <input type="url" aria-label="Site"></p>
<p><input type="date" aria-label="Born"> <input type="week" aria-label="Week"> <input type="color" aria-label="Ink"></p>
<div role="tooltip" tabindex="0">Tip</div>
<div role="treegrid" tabindex="0" aria-label="Files"><div role="row"><div role="gridcell">a.go</div></div></div>
<blockquote>Quoted</blockquote>
<dl><dt>Tea</dt><dd>Hot</dd><dt>Milk</dt><dd>Cold</dd></dl>
<p><input type="search" aria-label="Query"> <input type="password" aria-label="PIN"> <select aria-label="Size"><option>Small</option><option selected>Medium</option></select></p>
<p><button aria-haspopup="dialog">Share</button> <input type="radio" name="r" aria-label="Red"> <input type="file" aria-label="Photo"></p>
<p><progress tabindex="0" value="0.4"></progress> <progress tabindex="0" aria-label="Copy" value="40" max="200"></progress> <meter tabindex="0" aria-label="Disk" value="0.5"></meter></p>
<p><input role="combobox" aria-label="City" aria-expanded="false" aria-controls="cities"> <div role="combobox" tabindex="0" aria-label="Fruit" aria-expanded="false">Apple</div></p>
<ul id="cities" role="listbox" hidden><li role="option">Paris</li></ul>
<p><del tabindex="0">Old</del> <ins tabindex="0">New</ins> <span role="comment" tabindex="0">Note</span> <span role="suggestion" tabindex="0">Maybe</span></p>
<p><label for="sum">Total</label> <output id="sum" tabindex="0">42</output> <output id="bare" tabindex="0">7</output> <abbr tabindex="0" title="World Health Organization">WHO</abbr></p>
<div role="listbox" aria-label="Food"><div role="group" aria-label="Fruit"><div role="option" tabindex="0" id="apple">Apple</div></div></div>
<script>window.keys = []; document.addEventListener('keydown', (e) => window.keys.push(e.key), true);</script>`

// VoiceOver says the role Chromium gives it as AXRoleDescription: a text
// field by its input type, a date picker, a colour well, a tooltip, a tree
// grid; its rotor and Item Chooser list the same words. NVDA reads the text
// fields as before (its words for the date and colour inputs:
// TestE2ENVDAWindowsRoles).
func TestE2EVoiceOverRoleDescriptions(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, roleWordsPage), "/")
	if err := b.active.Focus("#start"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	for _, c := range []struct {
		nvda, vo []string
	}{
		{[]string{"Email", "edit", "blank"}, []string{"Email", "email", voSoundInteract, onPage("email"), fieldHint}}, // Tab interacts with the field (vo2753)
		{[]string{"Phone", "edit", "blank"}, []string{"Phone", "telephone", voSoundInteract, onPage("telephone"), fieldHint}},
		{[]string{"Site", "edit", "blank"}, []string{"Site", "url", voSoundInteract, onPage("url"), fieldHint}},
	} {
		nvda, vo, _ := browseStep(t, b, press("Tab"))
		if !reflect.DeepEqual(nvda, c.nvda) || !reflect.DeepEqual(vo, c.vo) {
			t.Errorf("Tab: NVDA %q VoiceOver %q, want NVDA %q VoiceOver %q", nvda, vo, c.nvda, c.vo)
		}
	}
	for _, c := range []struct {
		sel  string
		want []string
	}{
		{`[aria-label="Born"]`, []string{"Born", "date picker"}},
		{`[aria-label="Week"]`, []string{"Week", "week picker"}},
		{`[aria-label="Ink"]`, []string{"Ink", "number sign 000000", "color well"}}, // "#" by VoiceOver's punctuation level
		{`[role="tooltip"]`, []string{"Tip", "tooltip"}},
		{`[role="treegrid"]`, []string{"Files", "tree grid"}},
		// Chromium's "search text field" (not Windows' "search box"), AppKit's
		// secure text field; a <select>'s and a file input's value first, a
		// popup as a state before "button", an unchecked radio "unselected"
		// (TetraLogical's VoiceOver with Chrome).
		{`[type="search"]`, []string{"Query", "search text field"}},
		{`[type="password"]`, []string{"PIN", "secure edit text"}},
		{`select`, []string{"Medium", "Size", "menu pop-up", "collapsed", "button"}},
		// An ARIA combo box, editable or select-only, isn't a <select>:
		// Chromium gives it as a combo box (NSAccessibilityComboBoxRole),
		// its popup, Blink's implicit listbox, a state before "combo box".
		{`[role="combobox"][aria-label="City"]`, []string{"City", "list box pop-up", "collapsed", "combo box"}},
		{`div[role="combobox"]`, []string{"Fruit", "Apple", "list box pop-up", "collapsed", "combo box"}},
		{`[aria-haspopup="dialog"]`, []string{"Share", "dialog pop-up", "button"}},
		{`[type="radio"]`, []string{"Red", "unselected", "radio button", "1 of 1"}},
		{`[type="file"]`, []string{"No file chosen", "Photo", "file upload button"}},
		// A progress bar's value as a percentage of its range, a meter's
		// value before its name (TetraLogical's VoiceOver with Chrome).
		{`progress:not([aria-label])`, []string{"40 percent", "progress indicator"}},
		{`progress[aria-label="Copy"]`, []string{"Copy", "20 percent", "progress indicator"}},
		{`meter`, []string{"0.5", "Disk", "level indicator"}},
		// Chromium's role descriptions for a deletion, an insertion, a
		// comment and a suggestion (IDS_AX_ROLE_CONTENT_DELETION, …).
		{`del`, []string{"Old", "deletion"}},
		{`ins`, []string{"New", "insertion"}},
		{`[role="comment"]`, []string{"comment"}}, // no name from its contents
		{`[role="suggestion"]`, []string{"suggestion"}},
		// As TetraLogical heard VoiceOver with Chrome: a named <output> its
		// value then "status" (not its name), an unnamed one its value alone;
		// a titled <abbr> its title, "group", its text; a list box's group
		// labelled by aria-label after the option, as any group in a list
		// box, with its place among the list box's children (the option in
		// it with none), the list box unsaid.
		{`#sum`, []string{"42", "status"}},
		{`#bare`, []string{"7"}},
		{`abbr`, []string{"World Health Organization", "group", "WHO"}},
		{`#apple`, []string{"Apple", "selected", "Fruit", "group", "1 of 1"}},
	} {
		if err := b.active.Focus(c.sel); err != nil {
			t.Fatal(err)
		}
		_, vo, _ := browseStep(t, b)
		if len(vo) < len(c.want) || !reflect.DeepEqual(vo[:len(c.want)], c.want) {
			t.Errorf("%s: VoiceOver %q, want it to start %q", c.sel, vo, c.want)
		}
		if c.sel == "#bare" && !reflect.DeepEqual(vo, c.want) {
			t.Errorf("%s: VoiceOver %q, want only %q (no \"status\" without a name)", c.sel, vo, c.want)
		}
	}
	// The rotor's Form Controls and the Item Chooser word them the same.
	if err := b.active.Focus("#start"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	browseStep(t, b, press("VO+U"))
	var controls []string
	for i := 0; i < 6; i++ {
		_, vo, _ := browseStep(t, b, press("ArrowRight"))
		if len(vo) > 0 && vo[0] == "Form Controls menu" {
			b.announcer.mu.Lock()
			for _, l := range b.announcer.vo.menu.lists {
				if l.name == "Form Controls" {
					for _, it := range l.items {
						controls = append(controls, it.text)
					}
				}
			}
			b.announcer.mu.Unlock()
			break
		}
	}
	browseStep(t, b, press("Escape"))
	for _, w := range []string{"Email email", "Phone telephone", "Site url", "Born date picker", "Week week picker", "Ink color well",
		"Query search text field", "PIN secure edit text", "Size pop-up button", "Photo file upload button", "City combo box", "Fruit combo box"} {
		if !slices.Contains(controls, w) {
			t.Errorf("rotor's Form Controls %q, want %q among them", controls, w)
		}
	}
	browseStep(t, b, press("VO+I"))
	b.announcer.mu.Lock()
	var items []string
	for _, it := range b.announcer.vo.menu.lists[0].items {
		items = append(items, it.text)
	}
	b.announcer.mu.Unlock()
	browseStep(t, b, press("Escape"))
	for _, w := range []string{"Email email", "Born date picker", "Files tree grid"} {
		if !slices.Contains(items, w) {
			t.Errorf("Item Chooser %q, want %q among them", items, w)
		}
	}
	// The VoiceOver cursor reads a <dl> (Chromium's DescriptionList, no
	// ARIA role) by Chromium's word too.
	if err := b.active.Focus(`[role="treegrid"]`); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	var heard [][]string
	for i := 0; i < 6; i++ {
		_, vo, _ := browseStep(t, b, press("VO+ArrowRight"))
		heard = append(heard, vo)
	}
	saw := func(word string) bool {
		return slices.ContainsFunc(heard, func(vo []string) bool { return slices.Contains(vo, word) })
	}
	if !saw("definition list") {
		t.Errorf("VO+ArrowRight past the tree grid: VoiceOver %q, want \"definition list\" among them", heard)
	}
	// A blockquote's content is read as normal text (TetraLogical's
	// VoiceOver with Chrome): no "blockquote", no group, its text an item.
	if saw("blockquote") || !slices.ContainsFunc(heard, func(vo []string) bool { return slices.Equal(vo, []string{"Quoted"}) }) {
		t.Errorf("VO+ArrowRight past the tree grid: VoiceOver %q, want [\"Quoted\"] and no \"blockquote\" among them", heard)
	}
	// A term with its number among the list's terms (TetraLogical: "the
	// current dt list item number out of the overall number of dt elements
	// is also announced"), then its hint: where it is, in the definition list.
	if !slices.ContainsFunc(heard, func(vo []string) bool {
		return slices.Equal(vo, []string{"Tea", "term", "1 of 2", onIn("term", "definition list")})
	}) {
		t.Errorf("VO+ArrowRight past the tree grid: VoiceOver %q, want [\"Tea\" \"term\" \"1 of 2\" <its hint>] among them", heard)
	}
	// As TetraLogical heard VoiceOver with Chrome: a named <audio> its name
	// then "audio", an <embed> and an <object> a "frame" (not Chromium's
	// "embedded object"), a named <canvas> an "image"; the Item Chooser
	// words them the same, an unnamed canvas's fallback content in its
	// place. NVDA keeps its own words: a <canvas> without fallback content
	// is a "graphic" (ROLE_SYSTEM_GRAPHIC, no IA2_ROLE_CANVAS).
	m := openAnnouncing(t, mediaServer(t), "/")
	for _, c := range []struct {
		sel      string
		vo, nvda []string
	}{
		{`audio`, []string{"Podcast", "audio"}, []string{"Podcast", "grouping"}},
		{`embed`, []string{"Player", "frame"}, []string{"Player", "embedded object"}},
		{`object`, []string{"Movie", "frame"}, []string{"Movie", "embedded object"}},
		{`canvas`, []string{"Chart", "image"}, []string{"Chart", "graphic"}},
	} {
		if err := m.active.Focus(c.sel); err != nil {
			t.Fatal(err)
		}
		nvda, vo, _ := browseStep(t, m)
		if len(vo) < len(c.vo) || !reflect.DeepEqual(vo[:len(c.vo)], c.vo) {
			t.Errorf("%s: VoiceOver %q, want it to start %q", c.sel, vo, c.vo)
		}
		if !slices.Equal(nvda, c.nvda) {
			t.Errorf("%s: NVDA %q, want %q", c.sel, nvda, c.nvda)
		}
	}
	browseStep(t, m, press("VO+I"))
	m.announcer.mu.Lock()
	items = nil
	for _, it := range m.announcer.vo.menu.lists[0].items {
		items = append(items, it.text)
	}
	m.announcer.mu.Unlock()
	browseStep(t, m, press("Escape"))
	// The audio's controls are its items there, as a video's.
	for _, w := range []string{"play button", "Player frame", "Movie frame", "Chart image", "Fallback text"} {
		if !slices.Contains(items, w) {
			t.Errorf("media Item Chooser %q, want %q among them", items, w)
		}
	}
}

// openAnnouncingIn is openAnnouncing with VoiceOver worded in lang
// (Preset.Language).
func openAnnouncingIn(t *testing.T, srv *httptest.Server, path string, lang preset.Language) *Browser {
	t.Helper()
	b, _ := open(t, engine.Chromium)
	if err := Navigate(b, srv.URL+path); err != nil {
		t.Fatal(err)
	}
	if err := StartAnnouncing(b, lang); err != nil {
		t.Fatal(err)
	}
	TakeAnnouncements(b)
	return b
}

// With Preset.Language "de" VoiceOver says the role descriptions Chrome
// hands it in German (ax_strings_de.xtb): "E-Mail", "Datumsauswahl",
// "Feld für den Suchtext", "HTML-Inhalte" for the page; AppKit's and
// VoiceOver's own words ("color well", "secure edit text", "menu pop-up",
// "collapsed", the hints) stay English. NVDA's feed is byte-identical to
// the one with VoiceOver in US English: Preset.Language words VoiceOver
// alone.
func TestE2EVoiceOverRoleDescriptionsGerman(t *testing.T) {
	e2e(t)
	srv := pageServer(t, roleWordsPage)
	en := openAnnouncingIn(t, srv, "/", preset.LanguageEnUS)
	de := openAnnouncingIn(t, srv, "/", preset.LanguageDe)
	var marked []string // the first Tab's speech, voice changes kept
	// step runs as on both browsers and returns the German VoiceOver's
	// speech, its voice changes left out, failing when the two NVDA feeds
	// differ.
	step := func(name string, focus string, as ...action.Action) []string {
		t.Helper()
		var nvda [2][]string
		var vo []string
		for i, b := range []*Browser{en, de} {
			if focus != "" {
				if err := b.active.Focus(focus); err != nil {
					t.Fatal(err)
				}
			}
			nvda[i], vo, _ = browseStep(t, b, as...)
		}
		if name == "Tab" && marked == nil {
			marked = vo
		}
		if strings.Join(nvda[0], "\n") != strings.Join(nvda[1], "\n") {
			t.Errorf("%s: NVDA %q with VoiceOver in German, %q in English: want the same", name, nvda[1], nvda[0])
		}
		return slices.DeleteFunc(slices.Clone(vo), func(s string) bool { return strings.HasPrefix(s, "(voice: ") })
	}
	step("focus", "#start")
	for _, want := range [][]string{
		{"Email", "E-Mail", voSoundInteract, onPage("email")}, // Tab interacts with the field (vo2753); the hint stays English, with its English role word
		{"Phone", "Telefonnummer"},
		{"Site", "URL"},
	} {
		if vo := step("Tab", "", press("Tab")); len(vo) < len(want) || !reflect.DeepEqual(vo[:len(want)], want) {
			t.Errorf("Tab: VoiceOver %q, want it to start %q", vo, want)
		}
	}
	// VoiceOver's own voice is German: the page's English text (no lang,
	// the browser's accept language) is read in its English voice.
	if want := []string{"(voice: English)", "Email", "(voice: German)", "E-Mail"}; len(marked) < len(want) || !reflect.DeepEqual(marked[:len(want)], want) {
		t.Errorf("Tab: VoiceOver %q, want it to start %q", marked, want)
	}
	for _, c := range []struct {
		sel  string
		want []string
	}{
		{`[aria-label="Born"]`, []string{"Born", "Datumsauswahl"}},
		{`[aria-label="Week"]`, []string{"Week", "Wochenauswahl"}},
		{`[aria-label="Ink"]`, []string{"Ink", "number sign 000000", "color well"}}, // AppKit's word
		{`[role="tooltip"]`, []string{"Tip", "Kurzinfo"}},
		{`[role="treegrid"]`, []string{"Files", "Baumraster"}},
		{`[type="search"]`, []string{"Query", "Feld für den Suchtext"}},
		{`[type="password"]`, []string{"PIN", "secure edit text"}},
		{`select`, []string{"Medium", "Size", "menu pop-up", "collapsed", "Button"}},
		{`[type="radio"]`, []string{"Red", "unselected", "Optionsfeld", "1 of 1"}},
		{`del`, []string{"Old", "Löschen"}},
		{`#sum`, []string{"42", "Status"}},
	} {
		if vo := step(c.sel, c.sel); len(vo) < len(c.want) || !reflect.DeepEqual(vo[:len(c.want)], c.want) {
			t.Errorf("%s: VoiceOver %q, want it to start %q", c.sel, vo, c.want)
		}
	}
	// The page itself, as it loads: its title, then Chrome's German word for
	// the web area.
	for _, b := range []*Browser{en, de} {
		SetVoiceOverHints(b, false)
		SetNVDAModes(b, []action.NVDAMode{action.NVDAModeFocus}) // VoiceOver stays on as the page loads
	}
	if vo := step("page load", "", goTo(srv.URL+"/")); len(vo) < 2 || !reflect.DeepEqual(vo[:2], []string{"Role words", "HTML-Inhalte"}) {
		t.Errorf("page load: VoiceOver %q, want it to start [\"Role words\" \"HTML-Inhalte\"]", vo)
	}
}

// frenchSettingsPage is a French page (lang="fr") with a heading level 2 and
// a checkbox.
const frenchSettingsPage = `<!doctype html><html lang="fr"><meta charset="utf-8"><title>Réglages</title>
<p><button id="go">Aller</button></p>
<h2 tabindex="0">Réglages</h2>
<p><input type="checkbox" aria-label="Accepter"></p>`

// With Preset.Language "fr" VoiceOver says the role descriptions Chrome
// hands it in French (ax_strings_fr.xtb): "e-mail", "sélecteur de date",
// "champ de recherche de texte", "case à cocher", "titre 2", "Contenu HTML"
// for the page; AppKit's and VoiceOver's own words ("color well", "secure
// edit text", "menu pop-up", "collapsed", "unchecked", the hints) stay
// English. Its own voice is French: English text is marked "(voice:
// English)", French text has no marker. NVDA's feed is byte-identical to
// the one with VoiceOver in US English: Preset.Language words VoiceOver
// alone.
func TestE2EVoiceOverRoleDescriptionsFrench(t *testing.T) {
	e2e(t)
	srv := pageServer(t, roleWordsPage)
	en := openAnnouncingIn(t, srv, "/", preset.LanguageEnUS)
	fr := openAnnouncingIn(t, srv, "/", preset.LanguageFr)
	var marked []string // the first Tab's speech, voice changes kept
	var raw []string    // the last step's speech, voice changes kept
	// step runs as on both browsers and returns the French VoiceOver's
	// speech, its voice changes left out, failing when the two NVDA feeds
	// differ.
	step := func(name string, focus string, as ...action.Action) []string {
		t.Helper()
		var nvda [2][]string
		var vo []string
		for i, b := range []*Browser{en, fr} {
			if focus != "" {
				if err := b.active.Focus(focus); err != nil {
					t.Fatal(err)
				}
			}
			nvda[i], vo, _ = browseStep(t, b, as...)
		}
		raw = vo
		if name == "Tab" && marked == nil {
			marked = vo
		}
		if strings.Join(nvda[0], "\n") != strings.Join(nvda[1], "\n") {
			t.Errorf("%s: NVDA %q with VoiceOver in French, %q in English: want the same", name, nvda[1], nvda[0])
		}
		return slices.DeleteFunc(slices.Clone(vo), func(s string) bool { return strings.HasPrefix(s, "(voice: ") })
	}
	step("focus", "#start")
	for _, want := range [][]string{
		{"Email", "e-mail", voSoundInteract, onPage("email")}, // Tab interacts with the field (vo2753); the hint stays English, with its English role word
		{"Phone", "téléphone"},
		{"Site", "URL"},
	} {
		if vo := step("Tab", "", press("Tab")); len(vo) < len(want) || !reflect.DeepEqual(vo[:len(want)], want) {
			t.Errorf("Tab: VoiceOver %q, want it to start %q", vo, want)
		}
	}
	// VoiceOver's own voice is French: the page's English text (no lang,
	// the browser's accept language) is read in its English voice.
	if want := []string{"(voice: English)", "Email", "(voice: French)", "e-mail"}; len(marked) < len(want) || !reflect.DeepEqual(marked[:len(want)], want) {
		t.Errorf("Tab: VoiceOver %q, want it to start %q", marked, want)
	}
	for _, c := range []struct {
		sel  string
		want []string
	}{
		{`[aria-label="Born"]`, []string{"Born", "sélecteur de date"}},
		{`[aria-label="Week"]`, []string{"Week", "sélecteur de semaine"}},
		{`[aria-label="Ink"]`, []string{"Ink", "number sign 000000", "color well"}}, // AppKit's word
		{`[role="tooltip"]`, []string{"Tip", "info-bulle"}},
		{`[role="treegrid"]`, []string{"Files", "arborescence"}},
		{`[type="search"]`, []string{"Query", "champ de recherche de texte"}},
		{`[type="password"]`, []string{"PIN", "secure edit text"}},
		{`select`, []string{"Medium", "Size", "menu pop-up", "collapsed", "bouton"}},
		{`[type="radio"]`, []string{"Red", "unselected", "case d'option", "1 of 1"}},
		{`del`, []string{"Old", "suppression"}},
		{`#sum`, []string{"42", "état"}},
	} {
		if vo := step(c.sel, c.sel); len(vo) < len(c.want) || !reflect.DeepEqual(vo[:len(c.want)], c.want) {
			t.Errorf("%s: VoiceOver %q, want it to start %q", c.sel, vo, c.want)
		}
	}
	// The page itself, as it loads: its title, then Chrome's French word for
	// the web area.
	for _, b := range []*Browser{en, fr} {
		SetVoiceOverHints(b, false)
		SetNVDAModes(b, []action.NVDAMode{action.NVDAModeFocus}) // VoiceOver stays on as the page loads
	}
	if vo := step("page load", "", goTo(srv.URL+"/")); len(vo) < 2 || !reflect.DeepEqual(vo[:2], []string{"Role words", "Contenu HTML"}) {
		t.Errorf("page load: VoiceOver %q, want it to start [\"Role words\" \"Contenu HTML\"]", vo)
	}
	// A French page: a heading level 2 is "titre 2", a checkbox "case à
	// cocher" with VoiceOver's English "unchecked", and the French text is
	// read in VoiceOver's own voice, with no voice change.
	fsrv := pageServer(t, frenchSettingsPage)
	step("French page load", "", goTo(fsrv.URL+"/"))
	step("focus", "#go")
	for _, want := range [][]string{
		{"Réglages", "titre 2"},
		{"Accepter", "unchecked", "case à cocher"},
	} {
		if vo := step("Tab", "", press("Tab")); len(vo) < len(want) || !reflect.DeepEqual(vo[:len(want)], want) {
			t.Errorf("Tab: VoiceOver %q, want it to start %q", vo, want)
		}
		if slices.ContainsFunc(raw, func(s string) bool { return strings.HasPrefix(s, "(voice: ") }) {
			t.Errorf("Tab on the French page: VoiceOver %q, want no voice change", raw)
		}
	}
}

// spanishSettingsPage is a Spanish page (lang="es") with a button, a
// heading level 2 and a checkbox.
const spanishSettingsPage = `<!doctype html><html lang="es"><meta charset="utf-8"><title>Ajustes</title>
<p><a id="go" href="#ajustes">Inicio</a></p>
<p><button>Enviar</button></p>
<h2 id="ajustes" tabindex="0">Ajustes</h2>
<p><input type="checkbox" aria-label="Aceptar"></p>`

// With Preset.Language "es" VoiceOver says the role descriptions Chrome
// hands it in Spanish (ax_strings_es.xtb), as French: "correo electrónico",
// "selector de fecha", "campo para buscar texto", "botón", "encabezado 2",
// "casilla de verificación", "Contenido HTML" for the page; AppKit's and
// VoiceOver's own words stay English. Its own voice is Spanish: English
// text is marked "(voice: English)", Spanish text has no marker. NVDA's
// feed is byte-identical to the one with VoiceOver in US English.
func TestE2EVoiceOverRoleDescriptionsSpanish(t *testing.T) {
	e2e(t)
	srv := pageServer(t, roleWordsPage)
	en := openAnnouncingIn(t, srv, "/", preset.LanguageEnUS)
	es := openAnnouncingIn(t, srv, "/", preset.LanguageEs)
	var marked []string // the first Tab's speech, voice changes kept
	var raw []string    // the last step's speech, voice changes kept
	// step runs as on both browsers and returns the Spanish VoiceOver's
	// speech, its voice changes left out, failing when the two NVDA feeds
	// differ.
	step := func(name string, focus string, as ...action.Action) []string {
		t.Helper()
		var nvda [2][]string
		var vo []string
		for i, b := range []*Browser{en, es} {
			if focus != "" {
				if err := b.active.Focus(focus); err != nil {
					t.Fatal(err)
				}
			}
			nvda[i], vo, _ = browseStep(t, b, as...)
		}
		raw = vo
		if name == "Tab" && marked == nil {
			marked = vo
		}
		if strings.Join(nvda[0], "\n") != strings.Join(nvda[1], "\n") {
			t.Errorf("%s: NVDA %q with VoiceOver in Spanish, %q in English: want the same", name, nvda[1], nvda[0])
		}
		return slices.DeleteFunc(slices.Clone(vo), func(s string) bool { return strings.HasPrefix(s, "(voice: ") })
	}
	step("focus", "#start")
	for _, want := range [][]string{
		{"Email", "correo electrónico", voSoundInteract, onPage("email")}, // Tab interacts with the field (vo2753); the hint stays English, with its English role word
		{"Phone", "teléfono"},
		{"Site", "URL"},
	} {
		if vo := step("Tab", "", press("Tab")); len(vo) < len(want) || !reflect.DeepEqual(vo[:len(want)], want) {
			t.Errorf("Tab: VoiceOver %q, want it to start %q", vo, want)
		}
	}
	// VoiceOver's own voice is Spanish: the page's English text (no lang,
	// the browser's accept language) is read in its English voice.
	if want := []string{"(voice: English)", "Email", "(voice: Spanish)", "correo electrónico"}; len(marked) < len(want) || !reflect.DeepEqual(marked[:len(want)], want) {
		t.Errorf("Tab: VoiceOver %q, want it to start %q", marked, want)
	}
	for _, c := range []struct {
		sel  string
		want []string
	}{
		{`[aria-label="Born"]`, []string{"Born", "selector de fecha"}},
		{`[aria-label="Week"]`, []string{"Week", "selector de semana"}},
		{`[aria-label="Ink"]`, []string{"Ink", "number sign 000000", "color well"}}, // AppKit's word
		{`[role="tooltip"]`, []string{"Tip", "descripción emergente"}},
		{`[role="treegrid"]`, []string{"Files", "cuadrícula de árbol"}},
		{`[type="search"]`, []string{"Query", "campo para buscar texto"}},
		{`[type="password"]`, []string{"PIN", "secure edit text"}},
		{`select`, []string{"Medium", "Size", "menu pop-up", "collapsed", "botón"}},
		{`[type="radio"]`, []string{"Red", "unselected", "botón de selección", "1 of 1"}},
		{`del`, []string{"Old", "eliminación"}},
		{`#sum`, []string{"42", "estado"}},
	} {
		if vo := step(c.sel, c.sel); len(vo) < len(c.want) || !reflect.DeepEqual(vo[:len(c.want)], c.want) {
			t.Errorf("%s: VoiceOver %q, want it to start %q", c.sel, vo, c.want)
		}
	}
	// The page itself, as it loads: its title, then Chrome's Spanish word for
	// the web area.
	for _, b := range []*Browser{en, es} {
		SetVoiceOverHints(b, false)
		SetNVDAModes(b, []action.NVDAMode{action.NVDAModeFocus}) // VoiceOver stays on as the page loads
	}
	if vo := step("page load", "", goTo(srv.URL+"/")); len(vo) < 2 || !reflect.DeepEqual(vo[:2], []string{"Role words", "Contenido HTML"}) {
		t.Errorf("page load: VoiceOver %q, want it to start [\"Role words\" \"Contenido HTML\"]", vo)
	}
	// A Spanish page: a button is "botón", a heading level 2 "encabezado 2",
	// a checkbox "casilla de verificación" with VoiceOver's English
	// "unchecked", and the Spanish text is read in VoiceOver's own voice,
	// with no voice change.
	ssrv := pageServer(t, spanishSettingsPage)
	step("Spanish page load", "", goTo(ssrv.URL+"/"))
	step("focus", "#go")
	for _, want := range [][]string{
		{"Enviar", "botón"},
		{"Ajustes", "encabezado 2"},
		{"Aceptar", "unchecked", "casilla de verificación"},
	} {
		if vo := step("Tab", "", press("Tab")); len(vo) < len(want) || !reflect.DeepEqual(vo[:len(want)], want) {
			t.Errorf("Tab: VoiceOver %q, want it to start %q", vo, want)
		}
		if slices.ContainsFunc(raw, func(s string) bool { return strings.HasPrefix(s, "(voice: ") }) {
			t.Errorf("Tab on the Spanish page: VoiceOver %q, want no voice change", raw)
		}
	}
}

// mediaServer serves a page with an <audio controls aria-label="Podcast">,
// an <embed> and an <object> (each a small HTML document), a labelled
// <canvas> and one with fallback content, focusable where the element
// isn't already.
func mediaServer(t *testing.T) *httptest.Server {
	t.Helper()
	wav := silenceWAV()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/silence.wav":
			w.Header().Set("Content-Type", "audio/wav")
			w.Write(wav) //nolint:errcheck // the test page's media
			return
		case "/inner":
			w.Header().Set("Content-Type", "text/html")
			fmt.Fprint(w, `<!doctype html><title>Inner</title><p>Inside</p>`)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Media</title>
<p>Before</p>
<audio controls aria-label="Podcast" src="/silence.wav"></audio>
<p>Embeds</p>
<embed title="Player" type="text/html" src="/inner" width="200" height="50" tabindex="0">
<object aria-label="Movie" type="text/html" data="/inner" width="200" height="50" tabindex="0"></object>
<p>Canvases</p>
<canvas aria-label="Chart" width="10" height="10" tabindex="0"></canvas>
<canvas width="10" height="10"><p>Fallback text</p></canvas>
<p>After</p>`)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// VoiceOver's general commands (Apple's cpvokys01): keyboard help (VO+K),
// the Help (VO+H), Commands (VO+H+H), Find Commands (VO+Shift+F) and
// Notifications (VO+N) menus, and the VO lock (VO+Semicolon). Their keys
// reach neither NVDA nor the page.
func TestE2EVoiceOverHelpMenus(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, rotorServer(t), "/")
	cursor := func() int {
		a := b.announcer
		a.mu.Lock()
		defer a.mu.Unlock()
		return voCursorAt(a)
	}
	step := func(act action.Action, want []string, result string) {
		t.Helper()
		nvda, vo, results := browseStep(t, b, act)
		if len(nvda) != 0 || !sameSpeech(vo, want) || len(results) == 0 || !strings.Contains(results[len(results)-1], result) {
			t.Errorf("%+v: NVDA %q, VoiceOver %q, results %q; want VoiceOver %q, %q", act.Data, nvda, vo, results, want, result)
		}
	}
	// Keyboard help: each key says its name and a VO key its command,
	// doing nothing; Escape leaves.
	step(press("VO+K"), []string{"keyboard help on"}, "started keyboard help")
	before := cursor()
	step(press("VO+ArrowRight"), []string{"Control-Option-Right Arrow", "Move the VoiceOver cursor to the right"}, "Move the VoiceOver cursor to the right")
	step(press("Tab"), []string{"Tab"}, "said the key's name")
	step(press("VO+Shift+F"), []string{"Control-Option-Shift-F", "Open the Find Commands menu"}, "described this key")
	step(typeKeys("x"), []string{"X"}, "took 1 of the typed characters")
	// The mouse pointer commands and the sticky mouse, described, not done.
	step(press("VO+Fn+F5"), []string{"Control-Option-Fn-F5", "Hear a description of the item under the pointer, including the item's current state, such as whether a checkbox is selected, or the percent value of a slider"}, "described this key")
	step(press("VO+Shift+Fn+F5"), []string{"Control-Option-Shift-Fn-F5", "Move the VoiceOver cursor to the mouse pointer"}, "described this key")
	step(press("VO+Fn+Command+F5"), []string{"Control-Option-Command-Fn-F5", "Move the mouse pointer to the VoiceOver cursor"}, "described this key")
	step(press("VO+Fn+Command+F3"), []string{"Control-Option-Command-Fn-F3", "Hear the dimensions of the current item and the section of the screen where it's located"}, "described this key")
	// VO+Home and VO+Shift+Home in Apple's words (cpvokys04).
	step(press("VO+Home"), []string{"Control-Option-Home", "Move to the top of the area (such as a window or text area) where the VoiceOver cursor is located, scrolling if necessary"}, "described this key")
	step(press("VO+Shift+Home"), []string{"Control-Option-Shift-Home", "Move to the top of the visible area (such as a window or text area) where the VoiceOver cursor is located"}, "described this key")
	// Apple's Fn spellings of them, named as written, described as the key
	// they stand for: "VO-Fn-Left Arrow" for VO-Home, Fn-Down Arrow Page Down.
	step(press("VO+Fn+ArrowLeft"), []string{"Control-Option-Fn-Left Arrow", "Move to the top of the area (such as a window or text area) where the VoiceOver cursor is located, scrolling if necessary"}, "described this key")
	step(press("VO+Shift+Fn+ArrowLeft"), []string{"Control-Option-Shift-Fn-Left Arrow", "Move to the top of the visible area (such as a window or text area) where the VoiceOver cursor is located"}, "described this key")
	step(press("VO+Command+Fn+ArrowRight"), []string{"Control-Option-Command-Fn-Right Arrow", "Move to the lower-right corner of a window, the last item in the Dock, or the last item on your desktop, depending on your location"}, "described this key")
	step(press("VO+Shift+Fn+ArrowDown"), []string{"Control-Option-Shift-Fn-Down Arrow", "Read the next paragraph"}, "described this key")
	// The hot spot and window spot keys, described, not done.
	step(press("VO+Shift+1"), []string{"Control-Option-Shift-1", "Set or remove a hot spot"}, "described this key")
	step(press("VO+3"), []string{"Control-Option-3", "Jump to a hot spot"}, "described this key")
	step(press("VO+Command+Shift+0"), []string{"Control-Option-Shift-Command-0", "Toggles watching a hot spot for changes"}, "described this key")
	step(press("VO+Command+Shift+}"), []string{"Control-Option-Shift-Command-Right Brace", "Create a window spot"}, "described this key")
	step(press("VO+Command+]"), []string{"Control-Option-Command-Right Bracket", "Move to the next window spot (only spots you created)"}, "described this key")
	// The commands Apple's tables list that the simulation already did,
	// pressed twice or three times written as one key, in Apple's words; off
	// a table VO+C is the character's.
	step(press("VO+W+W"), []string{"Control-Option-W-W", "Spell the word at the cursor alphabetically"}, "described this key")
	step(press("VO+W+W+W"), []string{"Control-Option-W-W-W", "Spell the word at the cursor phonetically"}, "described this key")
	step(press("VO+C"), []string{"Control-Option-C", "Read the current character"}, "described this key")
	step(press("VO+C+C"), []string{"Control-Option-C-C", "Read the character at the cursor phonetically"}, "described this key")
	step(press("VO+Shift+Space+Space"), []string{"Control-Option-Shift-Space-Space", "Double-click the mouse"}, "described this key")
	step(press("VO+Fn+F7+F7"), []string{"Control-Option-Fn-F7-F7", "Read the battery status of your Mac"}, "described this key")
	step(press("VO+Fn+F7+F7+F7"), []string{"Control-Option-Fn-F7-F7-F7", "Read the network status of your Mac"}, "described this key")
	step(press("VO+R"), []string{"Control-Option-R", "Read the row header in a table"}, "described this key")
	step(press("VO+Shift+T+T"), []string{"Control-Option-Shift-T-T", "Read the number of columns and rows (the dimensions) in a table"}, "described this key")
	step(press("VO+Shift+|"), []string{"Control-Option-Shift-Vertical Line", "Read webpage statistics"}, "described this key")
	step(press("VO+U"), []string{"Control-Option-U", "Open the VoiceOver rotor"}, "described this key")
	step(press("VO+Shift+X"), []string{"Control-Option-Shift-X", "Open the Hot Spot Chooser"}, "described this key")
	// The image recognition menu (macOS 27), described, not opened.
	step(press("VO+Shift+R"), []string{"Control-Option-Shift-R", "Open the image recognition menu"}, "described this key")
	// The Activity commands (cpvokys07), described, not done.
	step(press("VO+X"), []string{"Control-Option-X", "Open the Activity Chooser"}, "described this key")
	step(press("VO+X+X"), []string{"Control-Option-X-X", "Switch to the previous activity"}, "described this key")
	step(press("VO+Shift+S"), []string{"Control-Option-Shift-S", "Interact with scroll bars"}, "described this key")
	step(press("VO+}"), []string{"Control-Option-Right Brace", "Move to the next hot spot"}, "described this key")
	step(press("VO+["), []string{"Control-Option-Left Bracket", "Move to the previous window spot (automatically created spots and spots you created)"}, "described this key")
	step(press("VO+Command+Shift+Space"), []string{"Control-Option-Shift-Command-Space", "Perform a sticky mouse down or mouse up"}, "described this key")
	// Drag and drop (vo14056), described, not done.
	step(press("VO+Comma"), []string{"Control-Option-Comma", "Mark an item for drag and drop"}, "described this key")
	step(press("VO+Period"), []string{"Control-Option-Period", "Drop the marked item on the cursor location"}, "described this key")
	step(press("VO+<"), []string{"Control-Option-Less Than", "Drop the marked item in front of the cursor location"}, "described this key")
	step(press("VO+Shift+Period"), []string{"Control-Option-Shift-Period", "Drop the marked item after the cursor location"}, "described this key")
	// Multiple selection, described, not started; VO+Fn+Command+F4 keeps its own.
	step(press("VO+Command+Return"), []string{"Control-Option-Command-Return", "Start multiple selection in a list or table, and select each item"}, "described this key")
	step(press("VO+Command+F4"), []string{"Control-Option-Command-F4", "Deselect all items except the one in the VoiceOver cursor"}, "described this key")
	step(press("VO+Fn+Command+F4"), []string{"Control-Option-Command-Fn-F4", "Move the keyboard focus to the VoiceOver cursor"}, "described this key")
	// The window and app orientation commands, pressed twice written as one
	// key, and the keys that leave the browser, in Apple's words.
	step(press("VO+Fn+F1"), []string{"Control-Option-Fn-F1", "Hear a summary of open apps"}, "described this key")
	step(press("VO+Fn+F1+F1"), []string{"Control-Option-Fn-F1-F1", "Open the Application Chooser"}, "described this key")
	step(press("VO+Fn+F2"), []string{"Control-Option-Fn-F2", "Hear a summary of the current window"}, "described this key")
	step(press("VO+Fn+F2+F2"), []string{"Control-Option-Fn-F2-F2", "Open the Window Chooser to access open windows and system dialogs"}, "described this key")
	step(press("VO+Fn+Command+F2"), []string{"Control-Option-Command-Fn-F2", "Hear the dimensions of the current window and the section of the screen where it's located"}, "described this key")
	step(press("VO+Fn+Command+F2+F2"), []string{"Control-Option-Command-Fn-F2-F2", "Hear the position of the current window and whether anything overlaps it"}, "described this key")
	step(press("VO+Fn+1+1"), []string{"Control-Option-Fn-1-1", "Open the Application Chooser"}, "described this key")
	step(press("VO+Fn+Command+3+3"), []string{"Control-Option-Command-Fn-3-3", "Hear the position of the current item and whether anything overlaps it"}, "described this key")
	step(press("VO+Fn+F4+F4"), []string{"Control-Option-Fn-F4-F4", "Hear details about the item that has keyboard focus"}, "described this key")
	step(press("VO+Fn+F5+F5"), []string{"Control-Option-Fn-F5-F5", "Hear the location of the pointer as x and y coordinates on the screen, relative to the top-left corner of the screen"}, "described this key")
	step(press("VO+Fn+F5+F5+F5"), []string{"Control-Option-Fn-F5-F5-F5", "Hear the location of the pointer as x and y coordinates relative to the current window"}, "described this key")
	step(press("VO+Shift+Fn+F2"), []string{"Control-Option-Shift-Fn-F2", "Move the window containing the VoiceOver cursor to the front, making it the active window"}, "described this key")
	step(press("VO+Shift+Z"), []string{"Control-Option-Shift-Z", "Save the last spoken phrase and the crash log to a file on the desktop for troubleshooting"}, "described this key")
	step(press("VO+Command+Escape"), []string{"Control-Option-Command-Escape", "Close the current window or the selected desktop in Mission Control"}, "described this key")
	step(press("VO+~"), []string{"Control-Option-Tilde", "Resize a window"}, "described this key")
	step(press("VO+`"), []string{"Control-Option-Grave Accent", "Move a window"}, "described this key")
	step(press("VO+Command+Shift+`"), []string{"Control-Option-Shift-Command-Grave Accent", "Resize an object"}, "described this key")
	step(press("VO+Command+`"), []string{"Control-Option-Command-Grave Accent", "Move an object"}, "described this key")
	step(press("VO+D"), []string{"Control-Option-D", "Move to the Dock"}, "described this key")
	step(press("VO+M+M"), []string{"Control-Option-M-M", "Move to the status menus in the menu bar"}, "described this key")
	step(press("VO+Shift+O"), []string{"Control-Option-Shift-O", "Open or close Control Center"}, "described this key")
	step(press("VO+Command+Backslash"), []string{"Control-Option-Command-Backslash", "Jump back to a parent folder"}, "described this key")
	step(press("VO+Fn+F8"), []string{"Control-Option-Fn-F8", "Open VoiceOver Utility"}, "described this key")
	step(press("VO+?"), []string{"Control-Option-Question Mark", "Open the VoiceOver User Guide"}, "described this key")
	// The screen curtain, the visual panels and VO-Clear (cpvokys01).
	step(press("VO+Shift+Fn+F11"), []string{"Control-Option-Shift-Fn-F11", "Turn the screen curtain on or off"}, "described this key")
	step(press("VO+Fn+Command+F11"), []string{"Control-Option-Command-Fn-F11", "Temporarily hide or show the VoiceOver cursor and the caption or braille panels"}, "described this key")
	step(press("VO+Fn+Command+F10"), []string{"Control-Option-Command-Fn-F10", "Hide or show the caption panel only"}, "described this key")
	step(press("VO+Shift+Fn+F10"), []string{"Control-Option-Shift-Fn-F10", "Resize or move the caption panel"}, "described this key")
	step(press("VO+Fn+Command+F9"), []string{"Control-Option-Command-Fn-F9", "Hide or show the braille panel only"}, "described this key")
	step(press("VO+Shift+Fn+F9"), []string{"Control-Option-Shift-Fn-F9", "Resize or move the braille panel"}, "described this key")
	step(press("VO+Fn+F10"), []string{"Control-Option-Fn-F10", "Tile visuals"}, "described this key")
	step(press("VO+Clear"), []string{"Control-Option-Clear", "Turn the option to control VoiceOver with NumPad keys on or off (only if your keyboard has a Clear key)"}, "described this key")
	step(press("VO+Y"), []string{"Control-Option-Y", "Turn Braille Keyboard Input on or off"}, "described this key")
	if after := cursor(); after != before {
		t.Errorf("keyboard help moved the VoiceOver cursor from %d to %d", before, after)
	}
	if voMenuOpen(b) {
		t.Error("keyboard help opened a menu")
	}
	step(press("Escape"), []string{"keyboard help off"}, "left keyboard help")

	// Done, they say nothing, neither reader hears them, and the cursor
	// stays; the screen curtain toggles.
	step(press("VO+Shift+Fn+F11"), nil, "screen curtain is on now")
	step(press("VO+Shift+Fn+F11"), nil, "screen curtain is off now")
	// NVDA's mode (NVDA+Space to browse mode and back) leaves the curtain
	// as it is.
	step(press("VO+Shift+Fn+F11"), nil, "screen curtain is on now")
	browseStep(t, b, press("NVDA+Space"))
	browseStep(t, b, press("NVDA+Space"))
	before = cursor() // browse mode moved the cursor; the keys below must not
	step(press("VO+Shift+Fn+F11"), nil, "screen curtain is off now")
	step(press("VO+Shift+Fn+F11"), nil, "screen curtain is on now")
	step(press("VO+Shift+Fn+F11"), nil, "screen curtain is off now")
	step(press("VO+Fn+Command+F10"), nil, "changes only what is shown on the screen")
	step(press("VO+Fn+0"), nil, "changes only what is shown on the screen")
	if after := cursor(); after != before {
		t.Errorf("the screen curtain and panel keys moved the VoiceOver cursor from %d to %d", before, after)
	}
	// VO-Clear turns NumPad Commander on (vonumpad.go): keyboard help says a
	// keypad key's command, and the Commands menu lists the assignments after
	// General, until VO-Clear turns it off again.
	step(press("VO+Clear"), []string{"NumPad Commander on"}, "turned NumPad Commander on")
	step(press("VO+K"), []string{"keyboard help on"}, "started keyboard help")
	step(press("Numpad8"), []string{"Keypad 8", "Move up"}, "NumPad Commander's Move up")
	step(press("Numpad0+Numpad4"), []string{"Keypad 0-Keypad 4", "Find previous heading"}, "NumPad Commander's Find previous heading")
	step(press("Numpad3"), []string{"Keypad 3"}, "unassigned")
	step(press("Escape"), []string{"keyboard help off"}, "left keyboard help")
	if after := cursor(); after != before {
		t.Errorf("keyboard help on the keypad moved the VoiceOver cursor from %d to %d", before, after)
	}
	step(press("VO+H+H"), []string{"Commands", "Start keyboard help, Control-Option-K"}, "categories are General, NumPad Commander, Orientation")
	step(press("ArrowRight"), []string{"NumPad Commander", "Go to Dock, Clear"}, "")
	step(press("ArrowDown"), []string{"Go to menu bar, Keypad Equals"}, "")
	step(press("Escape"), nil, "")
	step(press("VO+NumLock"), []string{"NumPad Commander off"}, "turned NumPad Commander off")
	step(press("VO+H+H"), []string{"Commands", "Start keyboard help, Control-Option-K"}, "categories are General, Orientation")
	step(press("Escape"), nil, "")
	// VO-Y turns Braille Keyboard Input on (vobraille.go): keyboard help says
	// a chord's name and its command or character, and the Commands menu
	// lists Apple's braille commands after General, until VO-Y turns it off.
	step(press("VO+Y"), []string{"Braille keyboard input on"}, "turned Braille Keyboard Input on")
	step(press("VO+K"), []string{"keyboard help on"}, "started keyboard help")
	step(press("f+j+k+Space"), []string{"Dots 1-4-5 + Space", "Map Braille key to Delete key"}, "Braille Keyboard Input's Map Braille key to Delete key")
	step(press("j+Space"), []string{"Dot 4 + Space", "Move to next item"}, "Braille Keyboard Input's Move to next item")
	step(press("f+j"), []string{"Dots 1-4", "c"}, "the braille character these keys type")
	step(press("Escape"), []string{"keyboard help off"}, "left keyboard help")
	if after := cursor(); after != before {
		t.Errorf("keyboard help on braille chords moved the VoiceOver cursor from %d to %d", before, after)
	}
	step(press("VO+H+H"), []string{"Commands", "Start keyboard help, Control-Option-K"}, "categories are General, Braille Keyboard Input, Orientation")
	step(press("ArrowRight"), []string{"Braille Keyboard Input", "Move to previous item, Dot 1 + Space"}, "")
	step(press("ArrowDown"), []string{"Move to next item, Dot 4 + Space"}, "")
	step(press("Escape"), nil, "")
	step(press("VO+Y"), []string{"Braille keyboard input off"}, "turned Braille Keyboard Input off")
	step(press("VO+H+H"), []string{"Commands", "Start keyboard help, Control-Option-K"}, "categories are General, Orientation")
	step(press("Escape"), nil, "")

	// The drag and drop commands (vo14056) are listed under Interaction,
	// Drop Marked Item by its name alone; run, it asks for a hot spot's
	// number, and a number with no hot spot drops nothing.
	step(press("VO+H+H"), []string{"Commands", "Start keyboard help, Control-Option-K"}, "categories are General, Orientation")
	for range 3 {
		browseStep(t, b, press("ArrowRight"))
	}
	step(typeKeys("drag and drop"), []string{"Mark an item for drag and drop, Control-Option-Comma"}, "1 item")
	step(press("Escape"), nil, "")
	step(press("VO+H+H"), []string{"Commands", "Start keyboard help, Control-Option-K"}, "categories are General, Orientation")
	for range 3 {
		browseStep(t, b, press("ArrowRight"))
	}
	// Typing narrows the list letter by letter: "mark" first finds VO+Comma.
	step(typeKeys("marked item"), []string{"Mark an item for drag and drop, Control-Option-Comma", "Drop the marked item on the cursor location, Control-Option-Period"}, "4 items")
	step(press("ArrowDown"), []string{"Drop the marked item in front of the cursor location, Control-Option-Less Than"}, "item 2 of 4")
	step(press("ArrowDown"), []string{"Drop the marked item after the cursor location, Control-Option-Greater Than"}, "item 3 of 4")
	step(press("ArrowDown"), []string{"Drop Marked Item"}, "item 4 of 4")
	step(press("Enter"), []string{"Press the number key for the hot spot"}, "asks for the number key of the hot spot")
	step(press("7"), []string{"(sound: not found)"}, "no hot spot 7")

	// Find Commands: typing filters, Return finds as VO+Command+H does.
	step(press("VO+Shift+F"), []string{"Find Commands", "Find the next bold text, Control-Option-Command-B"}, "40 items")
	step(typeKeys("next heading"), []string{"Find the next heading, Control-Option-Command-H"}, "2 items")
	step(press("ArrowDown"), []string{"Find the next heading of the same level, Control-Option-Command-M"}, "item 2 of 2")
	step(press("ArrowUp"), []string{"Find the next heading, Control-Option-Command-H"}, "item 1 of 2")
	step(press("Enter"), []string{"Welcome", "heading level 1", onIn("heading level 1", "main")}, "ran VO+Command+H")
	if voMenuOpen(b) {
		t.Error("the Find Commands menu is still open after Return")
	}
	step(press("VO+Command+H"), []string{"Products", "heading level 2", onIn("heading level 2", "main")}, "")

	// Quick Nav on, the Commands menu lists its keys under Quick Nav, after
	// General (Apple's vo27943); Return runs one as its key does, and
	// keyboard help describes them. Off, the category is gone.
	step(press("VO+Q"), []string{"Single-Key Quick Nav on"}, "")
	step(press("VO+H+H"), []string{"Commands", "Start keyboard help, Control-Option-K"}, "General, Quick Nav, Orientation")
	step(press("ArrowRight"), []string{"Quick Nav", "Find the next button, B"}, "Quick Nav list (54 items")
	step(typeKeys("next heading"), []string{"Find the next heading, H"}, "7 items")
	step(press("ArrowDown"), []string{"Find the next heading level 1, 1"}, "item 2 of 7")
	step(press("ArrowDown"), []string{"Find the next heading level 2, 2"}, "item 3 of 7")
	step(press("ArrowUp"), []string{"Find the next heading level 1, 1"}, "item 2 of 7")
	step(press("ArrowUp"), []string{"Find the next heading, H"}, "item 1 of 7")
	step(press("Enter"), []string{"Prices", "heading level 2", onIn("heading level 2", "main")}, "ran h (Find the next heading)")
	if voMenuOpen(b) {
		t.Error("the Commands menu is still open after Return")
	}
	step(press("VO+K"), []string{"keyboard help on"}, "started keyboard help")
	step(press("h"), []string{"H", "Find the next heading"}, "described this key")
	step(press("Shift+H"), []string{"Shift-H", "Find the previous heading"}, "described this key")
	step(press("m"), []string{"M", "Find the next item of the same type"}, "described this key")
	step(press("ArrowDown"), []string{"Down Arrow"}, "said the key's name")
	step(press("Escape"), []string{"keyboard help off"}, "left keyboard help")
	step(press("VO+Q"), []string{"Single-Key Quick Nav off"}, "")
	step(press("VO+Shift+Q"), []string{"Quick Nav on"}, "")
	step(press("VO+H+H"), []string{"Commands", "Start keyboard help, Control-Option-K"}, "General, Quick Nav, Orientation")
	step(press("ArrowRight"), []string{"Quick Nav", "Move around the screen, Right Arrow"}, "Quick Nav list (12 items")
	step(press("ArrowDown"), []string{"Move around the screen, Left Arrow"}, "item 2 of 12")
	step(press("ArrowDown"), []string{"Move to next item without interacting with groups, Shift-Right Arrow"}, "item 3 of 12")
	step(press("ArrowDown"), []string{"Move to previous item without interacting with groups, Shift-Left Arrow"}, "item 4 of 12")
	step(press("ArrowDown"), []string{"Perform the default action on the item in the VoiceOver cursor, Down Arrow-Up Arrow"}, "item 5 of 12")
	step(press("Escape"), nil, "closed without moving")
	step(press("VO+H+H"), []string{"Commands", "Start keyboard help, Control-Option-K"}, "Commands menu")
	step(press("ArrowRight"), []string{"Quick Nav", "Move around the screen, Right Arrow"}, "Quick Nav list")
	step(typeKeys("navigate items"), []string{"Navigate items in the current category, Down Arrow"}, "2 items")
	step(press("Enter"), []string{"Details heading level 3", onIn("heading level 3", "main")}, "ran ArrowDown (Navigate items in the current category)")
	step(press("VO+K"), []string{"keyboard help on"}, "started keyboard help")
	step(press("ArrowDown+ArrowUp"), []string{"Down Arrow-Up Arrow", "Perform the default action on the item in the VoiceOver cursor"}, "described these keys")
	step(press("ArrowLeft"), []string{"Left Arrow", "Move around the screen"}, "described this key")
	step(press("h"), []string{"H"}, "said the key's name")
	step(press("Escape"), []string{"keyboard help off"}, "left keyboard help")
	step(press("VO+Shift+Q"), []string{"Quick Nav off"}, "")
	step(press("VO+H+H"), []string{"Commands", "Start keyboard help, Control-Option-K"}, "General, Orientation, Navigation")
	step(press("Escape"), nil, "closed without moving")

	// The Help menu, and VO+H again (VO-H-H) the Commands menu by category.
	step(press("VO+H"), []string{"Help", "Commands"}, "Help menu (2 items)")
	step(press("VO+H"), []string{"Commands", "Start keyboard help, Control-Option-K"}, "Commands menu")
	// Orientation, Apple's grouping (cpvokys03), after General.
	step(press("ArrowRight"), []string{"Orientation", "Hear a summary of open apps, Control-Option-Fn-F1"}, "Orientation list (20 items")
	step(press("ArrowRight"), []string{"Navigation", "Move the VoiceOver cursor to the right, Control-Option-Right Arrow"}, "Navigation list")
	// Interacting with a slider or a text field, the VO arrows and VO+Return
	// do Apple's Interaction and Text commands, listed there too.
	step(press("ArrowRight"), []string{"Interaction", "Perform the default action for the item, Control-Option-Space"}, "Interaction list (41 items")
	step(press("ArrowRight"), []string{"Text", "Read the line in the VoiceOver cursor, Control-Option-L"}, "Text list (19 items")
	// Web (vo27972) has the column commands and VO+Q (under General too),
	// in Apple's words.
	step(press("ArrowRight"), []string{"Find", "Find text, Control-Option-F"}, "Find list")
	step(press("ArrowRight"), []string{"Web", "Read from the beginning of a webpage to the current location, Control-Option-B"}, "Web list (17 items")
	step(typeKeys("column"), []string{"Move to the next column, Control-Option-Command-Y"}, "2 items")
	step(press("ArrowDown"), []string{"Move to the previous column, Control-Option-Shift-Command-Y"}, "item 2 of 2")
	step(press("Escape"), nil, "closed without moving")
	step(press("VO+H+H"), []string{"Commands", "Start keyboard help, Control-Option-K"}, "Commands menu")
	step(press("ArrowLeft"), []string{"Web", "Read from the beginning of a webpage to the current location, Control-Option-B"}, "Web list")
	step(typeKeys("quick nav"), []string{"Turn single-key Quick Nav on or off, Control-Option-Q"}, "1 item")
	step(press("Escape"), nil, "closed without moving")
	// "Toggle Web Navigation DOM or Group" (Apple, vo2711: VO-H-H, type
	// "dom"), keyless: Return switches Navigate webpages by to grouping
	// items, and again back to DOM order; keyboard help has no key for it.
	step(press("VO+H+H"), []string{"Commands", "Start keyboard help, Control-Option-K"}, "Commands menu")
	step(press("ArrowLeft"), []string{"Web", "Read from the beginning of a webpage to the current location, Control-Option-B"}, "Web list")
	step(typeKeys("dom"), []string{"Toggle Web Navigation DOM or Group"}, "1 item")
	step(press("Enter"), []string{"Groups, web navigation"}, "ran Toggle Web Navigation DOM or Group (it has no key): VoiceOver now navigates webpages by grouping items")
	if b.announcer.voWeb.navigateBy != preset.VoiceOverNavigateGrouping {
		t.Errorf("after the toggle: navigate by %q, want grouping items", b.announcer.voWeb.navigateBy)
	}
	step(press("VO+H+H"), []string{"Commands", "Start keyboard help, Control-Option-K"}, "Commands menu")
	step(press("ArrowLeft"), []string{"Web", "Read from the beginning of a webpage to the current location, Control-Option-B"}, "Web list")
	step(typeKeys("dom"), []string{"Toggle Web Navigation DOM or Group"}, "1 item")
	step(press("Enter"), []string{"DOM, web navigation"}, "VoiceOver now navigates webpages in DOM order")
	step(press("VO+H+H"), []string{"Commands", "Start keyboard help, Control-Option-K"}, "Commands menu")
	// A command pressed twice runs as its second press: the Window Chooser.
	step(press("ArrowRight"), []string{"Orientation", "Hear a summary of open apps, Control-Option-Fn-F1"}, "Orientation list")
	step(press("ArrowDown"), []string{"Open the Application Chooser, Control-Option-Fn-F1-F1"}, "item 2 of 20")
	step(press("ArrowDown"), []string{"Hear a summary of the current window, Control-Option-Fn-F2"}, "item 3 of 20")
	step(press("ArrowDown"), []string{"Open the Window Chooser to access open windows and system dialogs, Control-Option-Fn-F2-F2"}, "item 4 of 20")
	step(press("Enter"), []string{"Window Chooser", "Rotor"}, "ran VO+Fn+F2+F2")
	step(press("Enter"), nil, "active one already")
	step(press("VO+H+H"), []string{"Commands", "Start keyboard help, Control-Option-K"}, "Commands menu")
	step(press("Fn+Tab"), nil, "closed without moving")
	step(press("VO+H"), []string{"Help", "Commands"}, "Help menu")
	step(press("ArrowDown"), []string{"Keyboard Help"}, "item 2 of 2")
	step(press("Enter"), []string{"keyboard help on"}, "ran VO+K")
	step(press("Escape"), []string{"keyboard help off"}, "left keyboard help")

	// Notifications: VoiceOver's recent announcements, newest first.
	step(press("VO+N"), []string{"Notifications"}, "0 items")
	step(press("Escape"), nil, "closed")
	browseStep(t, b, js(`const d = document.createElement('div'); d.setAttribute('aria-live', 'polite'); document.body.append(d); window.live = d`))
	browseStep(t, b, js(`window.live.textContent = 'Saved'`))
	browseStep(t, b, js(`window.live.textContent = 'Sent'`))
	step(press("VO+N"), []string{"Notifications", "Sent"}, "2 items")
	step(press("ArrowDown"), []string{"Saved"}, "item 2 of 2")
	step(press("Enter"), []string{"Saved"}, "read the notification again")

	// The VO lock: every key is VO and the key, until VO+Semicolon again
	// (or Semicolon alone).
	step(press("VO+Semicolon"), []string{"VO lock on"}, "locked")
	before = cursor()
	nvda, vo, _ := browseStep(t, b, press("ArrowRight"))
	if len(nvda) != 0 || len(vo) == 0 || cursor() == before {
		t.Errorf("ArrowRight with the VO lock: NVDA %q, VoiceOver %q; want the VoiceOver cursor moved", nvda, vo)
	}
	step(press("Semicolon"), []string{"VO lock off"}, "unlocked")
	step(press("VO+;"), []string{"VO lock on"}, "locked")
	step(press("VO+;"), []string{"VO lock off"}, "unlocked")
	if keys := pageKeys(t, b); len(keys) != 0 {
		t.Errorf("the page got keys %v", keys)
	}
	// Unlocked, a key reaches the page again.
	browseStep(t, b, press("ArrowDown"))
	if keys := pageKeys(t, b); len(keys) != 1 {
		t.Errorf("after the VO lock: the page got keys %v, want ArrowDown", keys)
	}
}

// A list marker goes with its item's first sentence (VO-S says "1. Wash the
// fruit.", not "1."), one in front of a list item with no text isn't said
// before the next paragraph, and the Item Chooser lists a marker where the
// cursor says it: before the first text of a list item with a link or a
// nested list in it.
func TestE2EVoiceOverListMarkerEdges(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, `<!doctype html><title>Lists</title>
<ol><li>Wash the fruit. Then dry it.</li></ol>
<ul><li></li></ul>
<p>After empty</p>
<ul><li>See <a href="#x">docs</a> now</li></ul>`), "/")
	browseStep(t, b, press("VO+ArrowRight"), press("VO+ArrowRight"))
	nvda, vo, _ := browseStep(t, b, press("VO+S"))
	if want := []string{"1. Wash the fruit."}; len(nvda) != 0 || !reflect.DeepEqual(vo, want) {
		t.Errorf("VO+S: NVDA %q, VoiceOver %q, want %q", nvda, vo, want)
	}
	browseStep(t, b, press("VO+I"))
	a := b.announcer
	a.mu.Lock()
	var items []string
	for _, it := range a.vo.menu.lists[0].items {
		items = append(items, it.text)
	}
	a.mu.Unlock()
	want := []string{"1. Wash the fruit. Then dry it.", "After empty", "bullet See", "docs link", "now"}
	if !reflect.DeepEqual(items, want) {
		t.Errorf("Item Chooser %q, want %q", items, want)
	}
}

// The cursor says a list item's marker before its first text when the item
// has a link or a nested list in it, as the Item Chooser lists it.
func TestE2EVoiceOverListMarkerGroupItems(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, `<!doctype html><title>Lists</title>
<ul><li>See <a href="#x">docs</a> now</li></ul>
<ul><li>Fruit<ul><li>Apple</li></ul></li></ul>`), "/")
	var all [][]string
	for range 6 {
		_, vo, _ := browseStep(t, b, press("VO+ArrowRight"))
		all = append(all, vo)
	}
	for i, want := range map[int][]string{1: {"bullet", "See"}, 5: {"bullet", "Fruit"}} {
		if !reflect.DeepEqual(all[i], want) {
			t.Errorf("VO+ArrowRight %d: %q, want %q", i+1, all[i], want)
		}
	}
}

// A role="term" outside a <dl> says no position (TetraLogical's is a <dt>'s
// number among the <dl>'s dt elements), and a <dt> with an explicit role
// counts like any other, through a <div> that groups terms.
func TestE2EVoiceOverInlineTerm(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, `<!doctype html><title>Terms</title>
<p>A <span role="term">widget</span> is a thing. A <span role="term">gadget</span> too.</p>
<dl><dt role="term">R1</dt><dd>q</dd><div><dt role="term">R2</dt><dd>w</dd></div></dl>`), "/")
	heard := map[string]bool{}
	for i := 0; i < 12; i++ {
		_, vo, _ := browseStep(t, b, press("VO+ArrowRight"))
		heard[strings.Join(withoutVOHint(vo), "|")] = true // the term, without the hint after it
	}
	for _, bad := range []string{"widget|term|1 of 2", "gadget|term|2 of 2", "R1|term|1 of 1"} {
		if heard[bad] {
			t.Errorf("VoiceOver said %q", bad)
		}
	}
	for _, want := range []string{"R1|term|1 of 2", "R2|term|2 of 2", "widget|term", "gadget|term"} {
		if !heard[want] {
			t.Errorf("VoiceOver never said %q; heard %v", want, heard)
		}
	}
}

// Entering a tab, its web contents gaining window focus, fires a focus event
// on its focused node (Chromium's OnWindowFocused): with nothing focused in
// the page, the web area, which VoiceOver speaks as on a page load (its
// title, then "web content"), its cursor starting at the top; with an
// element focused, that element's focus speech alone.
func TestE2EVoiceOverTabSwitch(t *testing.T) {
	e2e(t)
	srv := voServer(t)
	b := openAnnouncing(t, srv, "/")
	SetNVDAModes(b, []action.NVDAMode{action.NVDAModeFocus})
	browseStep(t, b, press("VO+ArrowRight"), press("VO+ArrowRight")) // the cursor past the top
	// A new blank tab has focus in the address bar: no focus event, silence.
	if _, vo, _ := browseStep(t, b, action.Action{Type: action.TypeTabOpen, Data: action.TabOpen{}}); len(vo) != 0 {
		t.Errorf("new blank tab: VoiceOver %q, want nothing", vo)
	}
	browseStep(t, b, goTo(srv.URL+"/"))
	browseStep(t, b, js(`document.title = 'Other'; document.querySelector('button').focus()`))

	_, vo, _ := browseStep(t, b, action.Action{Type: action.TypeTabSwitch, Data: action.TabSwitch{Index: 1}})
	if want := []string{"Shop", "web content"}; !reflect.DeepEqual(vo, want) {
		t.Errorf("back in the first tab, nothing focused: VoiceOver %q, want %q", vo, want)
	}
	if _, vo, _ := browseStep(t, b, press("VO+ArrowRight")); !reflect.DeepEqual(vo, []string{"Welcome", "heading level 1", onPage("heading level 1")}) {
		t.Errorf("VO+ArrowRight after the switch: VoiceOver %q, want the first item", vo)
	}

	_, vo, _ = browseStep(t, b, action.Action{Type: action.TypeTabSwitch, Data: action.TabSwitch{Index: 2}})
	if want := []string{"Go", "button", onPage("button"), buttonHint}; !reflect.DeepEqual(vo, want) {
		t.Errorf("back in the second tab, its button focused: VoiceOver %q, want %q", vo, want)
	}
}

// clickableCursor is TestE2EVoiceOverCursor's clickable items: a focusable
// <div onclick> is "clickable" to VoiceOver after its text (Chromium's
// AXPress from IsClickable, not its role), as the cursor lands on it, as
// focus does, with VO-Fn-F3 and VO-A; a button isn't (its role has the
// action), nor a span inside a clickable element (kClickAncestor), nor an
// element whose child alone has the handler. NVDA's speech has no
// "clickable" from it.
func clickableCursor(t *testing.T) {
	b := openAnnouncing(t, pageServer(t, `<!doctype html><title>Clickable</title>
<p>Start</p>
<div tabindex="0" onclick="document.title = 'Opened'">Open settings</div>
<button onclick="1">Go</button>
<div onclick="1"><span tabindex="0">Inner</span></div>
<div tabindex="0"><b onclick="1">Bold</b> child</div>`), "/")
	buttonSaid := []string{"Go", "button", onPage("button"), buttonHint}
	for _, c := range []struct {
		key        string
		nvda, want []string
	}{
		{"VO+ArrowRight", nil, []string{"Start"}},
		{"VO+ArrowRight", []string{"Open settings", "section"}, []string{"Open settings", "clickable"}},
		{"VO+ArrowRight", []string{"Go", "button"}, buttonSaid},
		{"VO+ArrowRight", []string{"Inner", "section"}, []string{"Inner"}},
		{"VO+ArrowRight", []string{"Bold child", "section"}, []string{"Bold child"}},
		{"Shift+Tab", []string{"Inner", "section"}, []string{"Inner"}},
		{"Shift+Tab", []string{"Go", "button"}, buttonSaid},
		{"Shift+Tab", []string{"Open settings", "section"}, []string{"Open settings", "clickable"}},
		{"VO+Fn+F3", nil, []string{"Open settings", "clickable"}},
		{"VO+A", nil, []string{"Open settings", "clickable", "Go", "button", "Inner", "Bold child"}},
	} {
		nvda, vo, _ := browseStep(t, b, press(c.key))
		if !reflect.DeepEqual(nvda, c.nvda) && !(len(nvda) == 0 && len(c.nvda) == 0) || !reflect.DeepEqual(vo, c.want) {
			t.Errorf("clickable %s: NVDA %q, VoiceOver %q, want NVDA %q, VoiceOver %q", c.key, nvda, vo, c.nvda, c.want)
		}
	}
}

// Blink's rule, not NVDA's clickAction: a <label> and a slider with a mouse
// listener are "clickable" to VoiceOver, a disabled slider isn't.
func TestE2EVoiceOverClickableBlinkRule(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, `<!doctype html><title>Blink</title>
<label tabindex="0" onclick="1">Label click</label>
<div role="slider" tabindex="0" aria-label="Vol" aria-valuenow="5" aria-valuemin="0" aria-valuemax="10" onmousedown="1"></div>
<div role="slider" tabindex="0" aria-disabled="true" aria-label="Off" aria-valuenow="5" aria-valuemin="0" aria-valuemax="10" onmousedown="1"></div>`), "/")
	for _, c := range []struct {
		key, word string
		clickable bool
	}{
		{"Tab", "Label click", true}, {"Tab", "Vol", true}, {"Tab", "Off", false},
	} {
		_, vo, _ := browseStep(t, b, press(c.key))
		if slices.Contains(vo, "clickable") != c.clickable || len(vo) == 0 || vo[0] != c.word {
			t.Errorf("%s: VoiceOver %q, clickable want %v", c.word, vo, c.clickable)
		}
	}
}

// VO-Fn-F4-F4 with the caret after an editable's last block (its own child
// count) measures that block's end, not the editable's top left; and a
// combobox input's sentence ends with its role alone, with no popup words.
func TestE2EVoiceOverInsertionPointEnd(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, `<!doctype html><title>End</title>
<div contenteditable="true" aria-label="Draft"><div>first line here</div><div>second line</div><p>third</p></div>
<input role="combobox" aria-label="Pick" value="abc">`), "/")
	SetVoiceOverSizeUnits(b, preset.VoiceOverSizePoints)
	browseStep(t, b, press("Tab"))
	if _, err := b.active.Evaluate(`() => { const e = document.querySelector('[contenteditable]'); getSelection().collapse(e, e.childNodes.length); }`); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	browseStep(t, b, press("VO+Fn+F4"))
	_, vo, _ := browseStep(t, b, press("VO+Fn+F4"))
	var x, y int
	if len(vo) != 1 {
		t.Fatalf("VO+Fn+F4 twice: VoiceOver %q", vo)
	}
	if n, err := fmt.Sscanf(vo[0], "Insertion point is %d points right, %d points down from top-left corner of", &x, &y); n != 2 || err != nil || x <= 0 || y < 20 {
		t.Errorf("VO+Fn+F4 twice at the end of the editable: %q (%v), want a caret after the third line", vo, err)
	}
	// The same blocks with source whitespace between them.
	if _, err := b.active.Evaluate(`() => { const e = document.querySelector('[contenteditable]'); e.innerHTML = '\n  <p>first</p>\n  <p>third</p>\n'; e.focus(); getSelection().collapse(e, e.childNodes.length); }`); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	browseStep(t, b, press("VO+Fn+F4"))
	_, vo, _ = browseStep(t, b, press("VO+Fn+F4"))
	if len(vo) != 1 {
		t.Fatalf("whitespace-separated blocks: VoiceOver %q", vo)
	}
	if n, err := fmt.Sscanf(vo[0], "Insertion point is %d points right, %d points down from top-left corner of", &x, &y); n != 2 || err != nil || x <= 0 || y < 20 {
		t.Errorf("whitespace-separated blocks: %q (%v), want a caret after the last paragraph", vo, err)
	}
	browseStep(t, b, press("Tab"))
	browseStep(t, b, press("VO+Fn+F4"))
	_, vo, _ = browseStep(t, b, press("VO+Fn+F4"))
	if len(vo) != 1 || !strings.HasSuffix(vo[0], "corner of combo box") {
		t.Errorf("combobox VO+Fn+F4 twice: VoiceOver %q, want the role alone", vo)
	}
}

// VO+Command+Shift+arrows are VoiceOver's speech settings rotor, in every
// NVDA mode: Right starts on Rate and goes on to Pitch, Up and Down change
// it by 10, a limit plays the boundary sound, and the next press after
// another key starts on the setting adjusted last. NVDA says nothing, no
// key reaches the page, VO+Command+arrows stay the web rotor's and NVDA's
// synth settings ring is untouched.
func TestE2EVoiceOverSpeechRotor(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, rotorServer(t), "/")
	steps := []struct {
		mode   action.NVDAMode
		key    string
		want   []string
		result string
	}{
		{"", "VO+Command+Shift+ArrowRight", []string{"Rate 50 percent"}, "speech settings rotor is on Rate, 50 percent"},
		{"", "VO+Command+Shift+ArrowRight", []string{"Pitch 50 percent"}, "on Pitch"},
		{"", "VO+Command+Shift+ArrowUp", []string{"60 percent"}, "speech text is unaffected"},
		{action.NVDAModeBrowse, "VO+Command+Shift+ArrowRight", []string{"Pitch 60 percent"}, "on Pitch"},
		{"", "VO+Command+Shift+ArrowLeft", []string{"Rate 50 percent"}, "on Rate"},
		{"", "VO+Command+Shift+ArrowLeft", []string{"Voice Samantha"}, "on Voice"},
		{"", "VO+Command+Shift+ArrowDown", []string{"(sound: boundary)"}, "at its limit"},
		{action.NVDAModeInputHelp, "VO+Command+Shift+ArrowRight", []string{"Pitch 60 percent"}, "on Pitch"},
		{action.NVDAModeSleep, "VO+Command+Shift+ArrowDown", []string{"50 percent"}, "Pitch changed to 50 percent"},
		{action.NVDAModeOneKeyPass, "VO+Command+Shift+ArrowLeft", []string{"Pitch 50 percent"}, "on Pitch"},
		{action.NVDAModeFocus, "VO+Command+Shift+ArrowRight", []string{"Pitch 50 percent"}, "on Pitch"},
	}
	for _, s := range steps {
		if s.mode != "" {
			browseStep(t, b, nvdaMode(s.mode))
		}
		nvda, vo, results := browseStep(t, b, press(s.key))
		if len(nvda) != 0 || !reflect.DeepEqual(vo, s.want) || len(results) == 0 || !strings.Contains(results[len(results)-1], s.result) {
			t.Errorf("%s (NVDA mode %q): NVDA %q, VoiceOver %q, results %q; want VoiceOver %q, %q", s.key, s.mode, nvda, vo, results, s.want, s.result)
		}
	}
	if keys := pageKeys(t, b); len(keys) != 0 {
		t.Errorf("the page got keys %v", keys)
	}
	// With the VO lock on the keys are VoiceOver's too, and a held press
	// keeps cycling.
	browseStep(t, b, press("VO+Semicolon"))
	for _, want := range []string{"Pitch 50 percent", "Volume 50 percent"} {
		if nvda, vo, _ := browseStep(t, b, press("Command+Shift+ArrowRight")); !reflect.DeepEqual(vo, []string{want}) || len(nvda) != 0 {
			t.Errorf("VO lock, Command+Shift+ArrowRight: VoiceOver %q (NVDA %q), want %q", vo, nvda, want)
		}
	}
	browseStep(t, b, press("VO+Semicolon"))
	// Without Shift the keys are the web rotor's still.
	if nvda, vo, _ := browseStep(t, b, press("VO+Command+ArrowRight")); !reflect.DeepEqual(vo, []string{"Links"}) || len(nvda) != 0 {
		t.Errorf("VO+Command+ArrowRight: VoiceOver %q (NVDA %q)", vo, nvda)
	}
	// NVDA's synth settings ring starts where it did: on Rate, at 50.
	if nvda, _, _ := browseStep(t, b, press("NVDA+Control+ArrowUp")); !reflect.DeepEqual(nvda, []string{"Rate 55"}) {
		t.Errorf("NVDA+Control+ArrowUp: NVDA %q", nvda)
	}
}

// voLinkPage has the issue's links: a nav's links, one the current page; a
// link with visually hidden text; a link with an image and text.
const voLinkPage = `<!doctype html><title>Links</title>
<style>.sr{position:absolute;width:1px;height:1px;overflow:hidden;clip:rect(0 0 0 0)}</style>
<nav aria-label="Sections"><a href="#home">Home</a> <a href="#dash" aria-current="page">Dashboards</a></nav>
<main><a href="#edit">Edit<span class="sr"> Revenue</span></a>
<a href="#report"><img alt="Quarterly report" src="data:image/gif;base64,R0lGODlhAQABAAAAACw="> Quarterly report</a></main>`

// A link keyboard focus reaches is said, by VoiceOver, with its state words
// and "link" before its name, as real VoiceOver with Chrome and Safari says
// it ("current page link Dashboards"); the VoiceOver cursor reaching it says
// its name first, and VO+Command+L on the last link says "Last link" and the
// link again. NVDA's speech is unchanged.
func TestE2EVoiceOverLinkOrder(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, voLinkPage), "/")
	for _, c := range []struct {
		key        string
		vo, nvdaIn []string
	}{
		{"Tab", []string{"link", "Home", "Sections", "navigation"}, []string{"Home"}},
		{"Tab", []string{"current page", "link", "Dashboards"}, []string{"Dashboards"}},
		{"Tab", []string{"link", "Edit Revenue", "main"}, []string{"Edit Revenue"}},
		{"Tab", []string{"link", "Quarterly report Quarterly report"}, []string{"Quarterly report Quarterly report"}},
		{"VO+Command+L", []string{"Last link", "Quarterly report Quarterly report", "link"}, nil},
		{"VO+Command+Shift+L", []string{"Edit Revenue", "link"}, nil},
	} {
		nvda, vo, _ := browseStep(t, b, press(c.key))
		if got := withoutVOHint(vo); !reflect.DeepEqual(got, c.vo) {
			t.Errorf("%s: VoiceOver %q, want %q", c.key, vo, c.vo)
		}
		for _, w := range c.nvdaIn {
			if !slices.Contains(nvda, w) {
				t.Errorf("%s: NVDA %q, want it to say %q", c.key, nvda, w)
			}
		}
		if c.nvdaIn == nil && len(nvda) != 0 && !strings.HasPrefix(c.key, "VO+Command+Shift") {
			t.Errorf("%s: NVDA %q, want nothing", c.key, nvda)
		}
	}
	// "When encountering a link/attachment": VO+L on the link says "link"
	// before its text at Speak, the default; at Change Pitch the pitch
	// marker "(different pitch)" in its place, an item of its own; at Do
	// Nothing the text alone. NVDA says nothing for VO+L.
	for _, c := range []struct {
		set preset.VoiceOverLinks
		vo  []string
	}{
		{"", []string{"link Edit Revenue"}},
		{preset.VoiceOverLinksChangePitch, []string{"(different pitch)", "Edit Revenue"}},
		{preset.VoiceOverLinksDoNothing, []string{"Edit Revenue"}},
	} {
		SetVoiceOverLinks(b, c.set)
		nvda, vo, _ := browseStep(t, b, press("VO+L"))
		if !reflect.DeepEqual(vo, c.vo) || len(nvda) != 0 {
			t.Errorf("links %q, VO+L: VoiceOver %q, NVDA %q; want VoiceOver %q, NVDA nothing", c.set, vo, nvda, c.vo)
		}
	}
}

// VO-Space on an SVG element with a role does Chromium's default action
// (AXPress: OnNativeClickAction's AccessKeyAction, a simulated pointerdown,
// mousedown, pointerup, mouseup and click, as an SVG element has no click()):
// the page's click handler opens the menu and focuses its first item. A
// MathML element is only focused, with no event (its AccessKeyAction does
// nothing); an HTML button still gets its one click().
func TestE2EVoiceOverActivateSVGButton(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, nonHTMLButtonsPage), "/")
	browseStep(t, b, press("Tab"), press("VO+Space"))
	if got := takeEvents(t, b); got != "pt:pointerdown pt:mousedown pt:pointerup pt:mouseup pt:click:PointerEvent1" {
		t.Errorf("VO+Space on the SVG button: events %q, want its pointer and mouse events and click", got)
	}
	if got := activeText(t, b); got != "Drill down" {
		t.Errorf("VO+Space on the SVG button: focus on %q, want the menu's first item", got)
	}
	for _, c := range []struct{ id, want string }{
		{"mi", ""},
		{"btn", "btn:click"},
	} {
		browseStep(t, b, js(`document.getElementById('`+c.id+`').focus()`), press("VO+Space"))
		if got := takeEvents(t, b); got != c.want {
			t.Errorf("VO+Space on %s: events %q, want %q", c.id, got, c.want)
		}
	}
}

// TestE2EVoiceOverGermanToggleAndUnlabeledImage: Chrome's German role word
// for a toggle button, "Ein-/Aus-Button", goes through the punctuation level like
// any speech ("Ein- slash Aus-Button": the symbol names are English), and an unlabeled image has Chrome's German
// prompt and role word.
func TestE2EVoiceOverGermanToggleAndUnlabeledImage(t *testing.T) {
	e2e(t)
	srv := pageServer(t, `<!doctype html><title>Toggle</title>
<button id="tog" aria-pressed="true">Fett</button>
<img id="im" src="/a.png" width="40" height="40" tabindex="0">`)
	b := openAnnouncingIn(t, srv, "/", preset.LanguageDe)
	SetVoiceOverHints(b, false)
	if err := b.active.Focus("#tog"); err != nil {
		t.Fatal(err)
	}
	_, vo, _ := browseStep(t, b, press("Shift+Tab"), press("Tab"))
	if !slices.Contains(vo, "Ein- slash Aus-Button") {
		t.Errorf("toggle button: VoiceOver %q, want Ein- slash Aus-Button (a role word goes through the punctuation level like any speech)", vo)
	}
	_, vo, _ = browseStep(t, b, press("Tab"))
	want := []string{"Wenn du fehlende Bildbeschreibungen abrufen möchtest, öffne das Kontextmenü.", "Bild ohne Label"}
	if len(vo) < 2 || !reflect.DeepEqual(vo[:2], want) {
		t.Errorf("unlabeled image: VoiceOver %q, want it to start %q", vo, want)
	}
}

// voNbspPage has text runs of no-break spaces alone: an &nbsp; in a span,
// and a ::before's "\00a0" (NHS.UK Frontend's visually hidden text, issue
// #2270), with ordinary spaces between inline elements.
const voNbspPage = `<!doctype html><title>Spaces</title>
<style>.vh::before, .vh::after { content: "\00a0"; } .gap::before { content: "\00a0"; }</style>
<p>Call<span>&nbsp;</span>now</p>
<p>Ordinary <span>spaced</span> <span>words</span></p>
<h2>Search<span class="vh"> all content</span></h2>
<p>Act<span class="gap"></span>today</p>`

// voNbspSaid is what VO+A, VO+B (from the last stop) and VO+Shift+W say of
// voNbspPage: "space" for each run of no-break spaces alone, the heading as
// one item, by Chromium's name for it (its no-break spaces kept, as before).
var voNbspSaid = []string{"Call", "space", "now", "Ordinary", "spaced", "words", "Search\u00a0 all content\u00a0", "heading level 2", "Act", "space", "today"}

// voCursorNbsp checks a text run of no-break spaces alone is a VoiceOver
// cursor stop said "space", as VoiceOver with Chrome says it (NHS.UK
// Frontend issue #2270), and ordinary spaces between inline elements no
// stop; a heading is still one item, said by its name. NVDA hears none of
// the VO keys, and its own reading of the page is unchanged.
func voCursorNbsp(t *testing.T) {
	t.Helper()
	b := openAnnouncing(t, pageServer(t, voNbspPage), "/")
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"VO+ArrowRight", []string{"Call"}},
		{"VO+ArrowRight", []string{"space"}},
		{"VO+ArrowRight", []string{"now"}},
		{"VO+ArrowLeft", []string{"space"}},
		{"VO+ArrowRight", []string{"now"}},
		{"VO+ArrowRight", []string{"Ordinary"}},
		{"VO+ArrowRight", []string{"spaced"}},
		{"VO+ArrowRight", []string{"words"}},
		// The heading says Chromium's name for it, its no-break spaces as
		// before: no "space" of their own.
		{"VO+ArrowRight", []string{"Search\u00a0 all content\u00a0", "heading level 2", onPage("heading level 2")}},
		{"VO+ArrowRight", []string{"Act"}},
		{"VO+ArrowRight", []string{"space"}},
		{"VO+ArrowRight", []string{"today"}},
	} {
		nvda, vo, _ := browseStep(t, b, press(c.key))
		if len(nvda) != 0 || !reflect.DeepEqual(vo, c.want) {
			t.Errorf("no-break spaces %s: NVDA %q, VoiceOver %q, want VoiceOver %q", c.key, nvda, vo, c.want)
		}
	}
	// VO+B reads from the top to the cursor, on "today", each stop as
	// VO+ArrowRight said it.
	if nvda, vo, _ := browseStep(t, b, press("VO+B")); len(nvda) != 0 || !reflect.DeepEqual(vo, voNbspSaid) {
		t.Errorf("no-break spaces VO+B: NVDA %q, VoiceOver %q, want VoiceOver %q", nvda, vo, voNbspSaid)
	}
	// The rotor's Static Text list has the &nbsp; run as "space" (the
	// pseudo-elements' text, with no DOM node, isn't listed, as any
	// generated text isn't), the plain spaces nothing: Call, space, now,
	// Ordinary, spaced, words, Act, today.
	SetVoiceOverWebRotor(b, []preset.VoiceOverRotorList{preset.VoiceOverRotorStaticText})
	for _, c := range []struct {
		key, want, result string
	}{
		{"VO+U", "Static Text menu Call", "Static Text list (8 items)"},
		{"ArrowDown", "space", "item 2 of 8"},
		{"ArrowDown", "now", "item 3 of 8"},
		{"ArrowDown", "Ordinary", "item 4 of 8"},
	} {
		nvda, vo, results := browseStep(t, b, press(c.key))
		if len(nvda) != 0 || strings.Join(vo, " ") != c.want || len(results) != 1 || !strings.Contains(results[0], c.result) {
			t.Errorf("Static Text rotor %s: NVDA %q, VoiceOver %q, results %q; want VoiceOver %q, %q", c.key, nvda, vo, results, c.want, c.result)
		}
	}
	browseStep(t, b, press("Escape"))
	// NVDA's browse mode reads the page from its own buffer, as before.
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	var nvdaLines [][]string
	for _, k := range []string{"Control+Home", "ArrowDown", "ArrowDown", "ArrowDown"} {
		nvda, _, _ := browseStep(t, b, press(k))
		nvdaLines = append(nvdaLines, nvda)
	}
	if want := [][]string{{"Call", "now"}, {"Ordinary", "spaced", "words"}, {"heading", "level 2", "Search all content"}, {"Act", "today"}}; !reflect.DeepEqual(nvdaLines, want) {
		t.Errorf("NVDA's lines %q, want %q", nvdaLines, want)
	}
}

// voLanguageRoleWords are the words VoiceOver says with a Preset.Language
// Chrome hands its role descriptions for (ax_strings_<locale>.xtb), for
// voRoleDescriptionsIn: roleWordsPage's elements in it, then a page in the
// language (lang) with a link, a button, a heading level 2 and a checkbox,
// then a toggle button and an unlabeled image.
type voLanguageRoleWords struct {
	lang  preset.Language
	voice string // VoiceOver's own voice, "(voice: <voice>)"
	// roleWordsPage's elements' role words.
	email, tel, url, date, week, tooltip, treegrid, search, button, radio, deletion, status, webArea string
	// The page in the language.
	pageLang, title, home, send, settings, agree, heading, checkbox string
	// The toggle button's role word, as spoken, and the unlabeled image's
	// prompt and role.
	toggle, imagePrompt, imageRole string
}

// voRoleDescriptionsIn checks VoiceOver in c.lang as
// TestE2EVoiceOverRoleDescriptionsSpanish checks it in Spanish: Chrome's
// role descriptions in the language, AppKit's and VoiceOver's own words in
// English, English text in its English voice and the language's in its own,
// and NVDA's feed byte-identical to the one with VoiceOver in US English.
func voRoleDescriptionsIn(t *testing.T, c voLanguageRoleWords) {
	t.Helper()
	srv := pageServer(t, roleWordsPage)
	en := openAnnouncingIn(t, srv, "/", preset.LanguageEnUS)
	lb := openAnnouncingIn(t, srv, "/", c.lang)
	var marked []string // the first Tab's speech, voice changes kept
	var raw []string    // the last step's speech, voice changes kept
	// step runs as on both browsers and returns c.lang's VoiceOver's
	// speech, its voice changes left out, failing when the two NVDA feeds
	// differ.
	step := func(name string, focus string, as ...action.Action) []string {
		t.Helper()
		var nvda [2][]string
		var vo []string
		for i, b := range []*Browser{en, lb} {
			if focus != "" {
				if err := b.active.Focus(focus); err != nil {
					t.Fatal(err)
				}
			}
			nvda[i], vo, _ = browseStep(t, b, as...)
		}
		raw = vo
		if name == "Tab" && marked == nil {
			marked = vo
		}
		if strings.Join(nvda[0], "\n") != strings.Join(nvda[1], "\n") {
			t.Errorf("%s: NVDA %q with VoiceOver in %s, %q in English: want the same", name, nvda[1], c.lang, nvda[0])
		}
		return slices.DeleteFunc(slices.Clone(vo), func(s string) bool { return strings.HasPrefix(s, "(voice: ") })
	}
	step("focus", "#start")
	for _, want := range [][]string{
		{"Email", c.email, voSoundInteract, onPage("email")}, // Tab interacts with the field (vo2753); the hint stays English, with its English role word
		{"Phone", c.tel},
		{"Site", c.url},
	} {
		if vo := step("Tab", "", press("Tab")); len(vo) < len(want) || !reflect.DeepEqual(vo[:len(want)], want) {
			t.Errorf("Tab: VoiceOver %q, want it to start %q", vo, want)
		}
	}
	// VoiceOver's own voice is the language's: the page's English text (no
	// lang, the browser's accept language) is read in its English voice.
	if want := []string{"(voice: English)", "Email", "(voice: " + c.voice + ")", c.email}; len(marked) < len(want) || !reflect.DeepEqual(marked[:len(want)], want) {
		t.Errorf("Tab: VoiceOver %q, want it to start %q", marked, want)
	}
	for _, e := range []struct {
		sel  string
		want []string
	}{
		{`[aria-label="Born"]`, []string{"Born", c.date}},
		{`[aria-label="Week"]`, []string{"Week", c.week}},
		{`[aria-label="Ink"]`, []string{"Ink", "number sign 000000", "color well"}}, // AppKit's word
		{`[role="tooltip"]`, []string{"Tip", c.tooltip}},
		{`[role="treegrid"]`, []string{"Files", c.treegrid}},
		{`[type="search"]`, []string{"Query", c.search}},
		{`[type="password"]`, []string{"PIN", "secure edit text"}},
		{`select`, []string{"Medium", "Size", "menu pop-up", "collapsed", c.button}},
		{`[type="radio"]`, []string{"Red", "unselected", c.radio, "1 of 1"}},
		{`del`, []string{"Old", c.deletion}},
		{`#sum`, []string{"42", c.status}},
	} {
		if vo := step(e.sel, e.sel); len(vo) < len(e.want) || !reflect.DeepEqual(vo[:len(e.want)], e.want) {
			t.Errorf("%s: VoiceOver %q, want it to start %q", e.sel, vo, e.want)
		}
	}
	// The page itself, as it loads: its title, then Chrome's word for the
	// web area.
	for _, b := range []*Browser{en, lb} {
		SetVoiceOverHints(b, false)
		SetNVDAModes(b, []action.NVDAMode{action.NVDAModeFocus}) // VoiceOver stays on as the page loads
	}
	if vo := step("page load", "", goTo(srv.URL+"/")); len(vo) < 2 || !reflect.DeepEqual(vo[:2], []string{"Role words", c.webArea}) {
		t.Errorf("page load: VoiceOver %q, want it to start [\"Role words\" %q]", vo, c.webArea)
	}
	// A page in the language: a button, a heading level 2 and a checkbox in
	// Chrome's words, with VoiceOver's English "unchecked", and the text read
	// in VoiceOver's own voice, with no voice change.
	lsrv := pageServer(t, `<!doctype html><html lang="`+c.pageLang+`"><meta charset="utf-8"><title>`+c.title+`</title>
<p><a id="go" href="#s">`+c.home+`</a></p>
<p><button>`+c.send+`</button></p>
<h2 id="s" tabindex="0">`+c.settings+`</h2>
<p><input type="checkbox" aria-label="`+c.agree+`"></p>`)
	step("page load", "", goTo(lsrv.URL+"/"))
	step("focus", "#go")
	for _, want := range [][]string{
		{c.send, c.button},
		{c.settings, c.heading},
		{c.agree, "unchecked", c.checkbox},
	} {
		if vo := step("Tab", "", press("Tab")); len(vo) < len(want) || !reflect.DeepEqual(vo[:len(want)], want) {
			t.Errorf("Tab: VoiceOver %q, want it to start %q", vo, want)
		}
		if slices.ContainsFunc(raw, func(s string) bool { return strings.HasPrefix(s, "(voice: ") }) {
			t.Errorf("Tab on the %s page: VoiceOver %q, want no voice change", c.lang, raw)
		}
	}
	// A toggle button and an unlabeled image (Chrome's prompt and role in
	// the language), as TestE2EVoiceOverGermanToggleAndUnlabeledImage.
	isrv := pageServer(t, `<!doctype html><title>Toggle</title>
<button id="tog" aria-pressed="true">B</button>
<img id="im" src="/a.png" width="40" height="40" tabindex="0">`)
	b := openAnnouncingIn(t, isrv, "/", c.lang)
	SetVoiceOverHints(b, false)
	if err := b.active.Focus("#tog"); err != nil {
		t.Fatal(err)
	}
	if _, vo, _ := browseStep(t, b, press("Shift+Tab"), press("Tab")); !slices.Contains(vo, c.toggle) {
		t.Errorf("toggle button: VoiceOver %q, want %q among it", vo, c.toggle)
	}
	_, vo, _ := browseStep(t, b, press("Tab"))
	vo = slices.DeleteFunc(vo, func(s string) bool { return strings.HasPrefix(s, "(voice: ") })
	if want := []string{c.imagePrompt, c.imageRole}; len(vo) < 2 || !reflect.DeepEqual(vo[:2], want) {
		t.Errorf("unlabeled image: VoiceOver %q, want it to start %q", vo, want)
	}
}

// With Preset.Language "it" VoiceOver says the role descriptions Chrome
// hands it in Italian (ax_strings_it.xtb), as Spanish: "intestazione 2",
// "casella di controllo", "Contenuti HTML" for the page; AppKit's and
// VoiceOver's own words stay English. NVDA's feed is unchanged.
func TestE2EVoiceOverRoleDescriptionsItalian(t *testing.T) {
	e2e(t)
	voRoleDescriptionsIn(t, voLanguageRoleWords{
		lang: preset.LanguageIt, voice: "Italian",
		email: "email", tel: "telefono", url: "url", date: "selettore di data", week: "selettore della settimana",
		tooltip: "descrizione comando", treegrid: "griglia ad albero", search: "campo di testo della ricerca",
		button: "pulsante", radio: "pulsante di opzione", deletion: "eliminazione", status: "stato", webArea: "Contenuti HTML",
		pageLang: "it", title: "Impostazioni", home: "Home", send: "Invia", settings: "Impostazioni", agree: "Accetta",
		heading: "intestazione 2", checkbox: "casella di controllo",
		toggle:      "pulsante di attivazione o disattivazione",
		imagePrompt: "Per accedere alle descrizioni mancanti delle immagini, apri il menu contestuale.", imageRole: "immagine senza etichetta",
	})
}

// With Preset.Language "pt-BR" VoiceOver says Chrome's Brazilian Portuguese
// role descriptions (ax_strings_pt-BR.xtb), as Spanish: "cabeçalho 2",
// "caixa de seleção", "Conteúdo HTML"; its own voice is Portuguese.
func TestE2EVoiceOverRoleDescriptionsBrazilianPortuguese(t *testing.T) {
	e2e(t)
	voRoleDescriptionsIn(t, voLanguageRoleWords{
		lang: preset.LanguagePtBR, voice: "Portuguese",
		email: "e-mail", tel: "telefone", url: "url", date: "seletor de data", week: "seletor de semana",
		tooltip: "dica", treegrid: "grade de árvore", search: "campo de texto da pesquisa",
		button: "botão", radio: "botão de opção", deletion: "exclusão", status: "status", webArea: "Conteúdo HTML",
		pageLang: "pt-BR", title: "Configurações", home: "Início", send: "Enviar", settings: "Configurações", agree: "Aceitar",
		heading: "cabeçalho 2", checkbox: "caixa de seleção",
		toggle:      `botão "alternar"`,
		imagePrompt: "Para acessar descrições ausentes de imagens, abra o menu de contexto.", imageRole: "Imagem sem etiqueta",
	})
}

// With Preset.Language "nl" VoiceOver says Chrome's Dutch role descriptions
// (ax_strings_nl.xtb), as Spanish: "koptekst 2" (though a heading alone is
// "kop"), "selectievakje", "HTML-content".
func TestE2EVoiceOverRoleDescriptionsDutch(t *testing.T) {
	e2e(t)
	voRoleDescriptionsIn(t, voLanguageRoleWords{
		lang: preset.LanguageNl, voice: "Dutch",
		email: "e-mail", tel: "telefoon", url: "url", date: "datumkiezer", week: "weekkiezer",
		tooltip: "tooltip", treegrid: "boomstructuur", search: "zoektekstveld",
		button: "knop", radio: "keuzerondje", deletion: "verwijdering", status: "status", webArea: "HTML-content",
		pageLang: "nl", title: "Instellingen", home: "Start", send: "Verzenden", settings: "Instellingen", agree: "Akkoord",
		heading: "koptekst 2", checkbox: "selectievakje",
		toggle:      "schakelknop",
		imagePrompt: "Als je ontbrekende afbeeldingsbeschrijvingen wilt ophalen, open je het contextmenu.", imageRole: "Ongelabelde afbeelding",
	})
}

// With Preset.Language "ja" VoiceOver says Chrome's Japanese role
// descriptions (ax_strings_ja.xtb), as Spanish: "見出し 2", "チェックボックス",
// "HTML コンテンツ".
func TestE2EVoiceOverRoleDescriptionsJapanese(t *testing.T) {
	e2e(t)
	voRoleDescriptionsIn(t, voLanguageRoleWords{
		lang: preset.LanguageJa, voice: "Japanese",
		email: "メール", tel: "電話", url: "URL", date: "日付選択ツール", week: "週選択ツール",
		tooltip: "ツールチップ", treegrid: "ツリーグリッド", search: "検索テキスト欄",
		button: "ボタン", radio: "ラジオボタン", deletion: "削除", status: "ステータス", webArea: "HTML コンテンツ",
		pageLang: "ja", title: "設定", home: "ホーム", send: "送信", settings: "設定", agree: "同意する",
		heading: "見出し 2", checkbox: "チェックボックス",
		toggle:      "切り替えボタン",
		imagePrompt: "画像の説明がない場合に取得するには、コンテキスト メニューを開きます。", imageRole: "ラベルのない画像",
	})
}

// With Preset.Language "zh-CN" VoiceOver says Chrome's Simplified Chinese
// role descriptions (ax_strings_zh-CN.xtb), as Spanish: "标题 2", "复选框",
// "HTML 内容"; its own voice is Chinese.
func TestE2EVoiceOverRoleDescriptionsChineseSimplified(t *testing.T) {
	e2e(t)
	voRoleDescriptionsIn(t, voLanguageRoleWords{
		lang: preset.LanguageZhCN, voice: "Chinese",
		email: "邮箱", tel: "电话号码", url: "网址", date: "日期选择器", week: "星期选择器",
		tooltip: "提示", treegrid: "树状网格", search: "搜索文本字段",
		button: "按钮", radio: "单选按钮", deletion: "删除", status: "状态", webArea: "HTML 内容",
		pageLang: "zh-CN", title: "设置", home: "首页", send: "发送", settings: "设置", agree: "同意",
		heading: "标题 2", checkbox: "复选框",
		toggle:      "切换按钮",
		imagePrompt: "要获取缺失的图片说明，请打开上下文菜单。", imageRole: "未加标签的图片",
	})
}

// With Preset.Language "zh-TW" VoiceOver says Chrome's Traditional Chinese
// role descriptions (ax_strings_zh-TW.xtb), as Spanish: "標題 2", "核取方塊",
// "HTML 內容"; its own voice is Chinese.
func TestE2EVoiceOverRoleDescriptionsChineseTraditional(t *testing.T) {
	e2e(t)
	voRoleDescriptionsIn(t, voLanguageRoleWords{
		lang: preset.LanguageZhTW, voice: "Chinese",
		email: "電子郵件", tel: "電話", url: "網址", date: "日期選擇器", week: "週挑選器",
		tooltip: "工具提示", treegrid: "樹狀目錄網格", search: "搜尋文字欄位",
		button: "按鈕", radio: "圓形按鈕", deletion: "刪除", status: "狀態", webArea: "HTML 內容",
		pageLang: "zh-TW", title: "設定", home: "首頁", send: "傳送", settings: "設定", agree: "同意",
		heading: "標題 2", checkbox: "核取方塊",
		toggle:      "切換鈕",
		imagePrompt: "如要為缺少說明的圖片取得說明，請開啟內容選單。", imageRole: "未標示的圖片",
	})
}

// With Preset.Language "ko" VoiceOver says Chrome's Korean role
// descriptions (ax_strings_ko.xtb), as Spanish: "제목 2" (though a heading
// alone is "항목"), "체크박스", "HTML 콘텐츠".
func TestE2EVoiceOverRoleDescriptionsKorean(t *testing.T) {
	e2e(t)
	voRoleDescriptionsIn(t, voLanguageRoleWords{
		lang: preset.LanguageKo, voice: "Korean",
		email: "이메일", tel: "전화번호", url: "URL", date: "날짜 선택기", week: "주 선택도구",
		tooltip: "도움말", treegrid: "트리 격자", search: "검색어 입력란",
		button: "버튼", radio: "라디오 버튼", deletion: "삭제", status: "상태", webArea: "HTML 콘텐츠",
		pageLang: "ko", title: "설정", home: "홈", send: "보내기", settings: "설정", agree: "동의",
		heading: "제목 2", checkbox: "체크박스",
		toggle:      "전환 버튼",
		imagePrompt: "누락된 이미지 설명을 확인하려면 컨텍스트 메뉴를 여세요.", imageRole: "라벨이 없는 이미지",
	})
}

// With Preset.Language "ru" VoiceOver says Chrome's Russian role
// descriptions (ax_strings_ru.xtb), as Spanish: "заголовок 2", "флажок",
// "HTML-содержание".
func TestE2EVoiceOverRoleDescriptionsRussian(t *testing.T) {
	e2e(t)
	voRoleDescriptionsIn(t, voLanguageRoleWords{
		lang: preset.LanguageRu, voice: "Russian",
		email: "электронная почта", tel: "телефон", url: "url", date: "окно выбора даты", week: "выбор недели",
		tooltip: "подсказка", treegrid: "сетка в виде дерева", search: "поле поиска",
		button: "кнопка", radio: "переключатель", deletion: "удаление", status: "статус", webArea: "HTML-содержание",
		pageLang: "ru", title: "Настройки", home: "Главная", send: "Отправить", settings: "Настройки", agree: "Согласен",
		heading: "заголовок 2", checkbox: "флажок",
		toggle:      "кнопка-переключатель",
		imagePrompt: "Чтобы получить недостающие описания изображений, откройте контекстное меню.", imageRole: "Изображение без описания",
	})
}

// With Preset.Language "sv" VoiceOver says Chrome's Swedish role
// descriptions (ax_strings_sv.xtb), as Spanish: "rubrik 2", "kryssruta",
// "HTML-innehåll".
func TestE2EVoiceOverRoleDescriptionsSwedish(t *testing.T) {
	e2e(t)
	voRoleDescriptionsIn(t, voLanguageRoleWords{
		lang: preset.LanguageSv, voice: "Swedish",
		email: "e-post", tel: "telefon", url: "webbadress", date: "datumväljare", week: "veckoväljare",
		tooltip: "beskrivning", treegrid: "träddiagram", search: "fält för söktext",
		button: "knapp", radio: "alternativknapp", deletion: "borttagning", status: "status", webArea: "HTML-innehåll",
		pageLang: "sv", title: "Inställningar", home: "Hem", send: "Skicka", settings: "Inställningar", agree: "Godkänn",
		heading: "rubrik 2", checkbox: "kryssruta",
		toggle:      "växlingsknapp",
		imagePrompt: "Öppna snabbmenyn om du vill hämta en bildbeskrivning när en sådan saknas.", imageRole: "Bild utan etikett",
	})
}

// With Preset.Language "pl" VoiceOver says Chrome's Polish role
// descriptions (ax_strings_pl.xtb), as Spanish: "nagłówek 2", "pole
// wyboru", "Treść HTML".
func TestE2EVoiceOverRoleDescriptionsPolish(t *testing.T) {
	e2e(t)
	voRoleDescriptionsIn(t, voLanguageRoleWords{
		lang: preset.LanguagePl, voice: "Polish",
		email: "e-mail", tel: "telefon", url: "url", date: "selektor daty", week: "selektor tygodnia",
		tooltip: "etykietka", treegrid: "siatka drzewa", search: "pole tekstowe wyszukiwania",
		button: "przycisk", radio: "przycisk opcji", deletion: "usunięcie", status: "stan", webArea: "Treść HTML",
		pageLang: "pl", title: "Ustawienia", home: "Strona główna", send: "Wyślij", settings: "Ustawienia", agree: "Zgadzam się",
		heading: "nagłówek 2", checkbox: "pole wyboru",
		toggle:      "przycisk przełączania",
		imagePrompt: "Aby uzyskać brakujące opisy obrazów, otwórz menu kontekstowe.", imageRole: "Obraz bez etykiety",
	})
}
