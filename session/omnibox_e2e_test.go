package session

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// Chrome's address bar (omnibox.go), as NVDA reads it: Control+L says
// "Address and search bar", "edit", "selected <url>"; what is typed there is
// echoed (no quick navigation, though the page is in browse mode), and Enter
// goes to it, heard as goTo's page load; F6 goes back to the page, spoken as
// focus returning to the document; Escape restores the address, and again
// goes back; Control+T opens a new tab, its empty address bar focused, and
// Control+W closes it; Control+Shift+T reopens it, Alt+Home goes to the New
// Tab page, its address bar focused. VoiceOver, in any NVDA mode, hears the
// address bar Command+L focuses (its name, address, role and selection),
// the typing echoed, VO keys doing nothing there; Command+T opens a tab.
func TestE2EAddressBar(t *testing.T) {
	e2e(t)
	srv := liveServer(t)
	b := openAnnouncing(t, srv, "/blank")
	browseStep(t, b, goTo(srv.URL+"/doc"))
	if NVDAMode(b) != action.NVDAModeBrowse {
		t.Fatalf("mode on /doc = %q, want browse", NVDAMode(b))
	}

	// NVDA speaks the address at its symbol level (some): "/" is "slash".
	spoken := func(path string) string {
		return "http: slash slash " + strings.TrimPrefix(srv.URL, "http://") + " slash " + strings.TrimPrefix(path, "/")
	}
	// VoiceOver, a separate program, hears the address bar in NVDA's browse
	// mode as in focus mode: its name, address, role and selection.
	voBar := func(path string) []string {
		return []string{"Address and search bar", spoken(path), "edit text", spoken(path), "selected"}
	}
	nvda, vo, results := browseStep(t, b, press("Control+L"))
	if want := []string{"Address and search bar", "edit", "selected " + spoken("/doc")}; !reflect.DeepEqual(nvda, want) || !reflect.DeepEqual(vo, voBar("/doc")) {
		t.Errorf("Control+L: NVDA %q, VoiceOver %q, want NVDA %q, VoiceOver %q", nvda, vo, want, voBar("/doc"))
	}
	if len(results) != 1 || !strings.Contains(results[0], "Chrome focused its address bar") {
		t.Errorf("Control+L: results %q", results)
	}
	if NVDAMode(b) != action.NVDAModeBrowse {
		t.Errorf("in the address bar: mode %q, want the document's (browse) kept", NVDAMode(b))
	}

	// Typing replaces the selection, each character echoed; "h" is no
	// quick navigation key here. The page doesn't get the keys.
	nvda, _, _ = browseStep(t, b, typeKeys("h"))
	if want := []string{"h", "selection removed"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("typing h: NVDA %q, want %q", nvda, want)
	}
	nvda, _, _ = browseStep(t, b, press("Backspace"))
	if want := []string{"h"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("Backspace: NVDA %q, want %q", nvda, want)
	}
	// Text that isn't an absolute address is a search, never relative to the page.
	before := b.active.URL()
	_, _, results = browseStep(t, b, typeKeys("spaces\n"))
	if joined := strings.Join(results, " "); b.active.URL() != before || !omniboxFocused(b) || !strings.Contains(joined, "would search") || strings.Count(joined, "typed into it") > 1 {
		t.Errorf("relative text and Enter: at %s (was %s), focused %v, results %q", b.active.URL(), before, omniboxFocused(b), results)
	}
	browseStep(t, b, press("Control+A"))
	nvda, vo, results = browseStep(t, b, typeKeys(srv.URL+"/spaces\n"))
	// The echo, a character at a time, then /spaces read from the top as
	// goTo has it.
	load := []string{"Spaces", "Hello big world", "Alpha beta gamma delta epsilon zeta eta theta iota kappa lambda mu nu xi omicron pi rho sigma tau", "upsilon phi chi psi omega.", "End."}
	if i := slices.Index(nvda, "Spaces"); i < 1 || nvda[0] != "h" || !reflect.DeepEqual(nvda[i:], load) || len(vo) < 3 || vo[0] != "h" || !reflect.DeepEqual(vo[len(vo)-2:], []string{"Spaces", "web content"}) {
		t.Errorf("typing the address and Enter: NVDA %q, VoiceOver %q, want the echo, then NVDA %q, VoiceOver Spaces, web content", nvda, vo, load)
	}
	if !strings.HasSuffix(b.active.URL(), "/spaces") || len(results) == 0 || !strings.Contains(results[len(results)-1], `Chrome went to "Spaces"`) {
		t.Errorf("Enter: at %s, results %q", b.active.URL(), results)
	}
	if omniboxFocused(b) {
		t.Errorf("after Enter, focus is still in the address bar")
	}

	// F6 there, F6 back: focus returning to the document, its title and
	// the cursor's line (the last, where say all left it).
	nvda, _, results = browseStep(t, b, press("F6"))
	if want := []string{"Address and search bar", "edit", "selected " + spoken("/spaces")}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("F6: NVDA %q, want %q", nvda, want)
	}
	if len(results) != 1 || !strings.Contains(results[0], "Chrome focused its address bar (F6)") {
		t.Errorf("F6: results %q", results)
	}
	nvda, _, results = browseStep(t, b, press("F6"))
	if want := []string{"Spaces", "document", "End."}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("F6 back: NVDA %q, want %q", nvda, want)
	}
	if len(results) != 1 || !strings.Contains(results[0], "back to the page") || omniboxFocused(b) {
		t.Errorf("F6 back: results %q", results)
	}

	// Object navigation above the page's document (see winreview.go):
	// NVDA+Numpad8 from the document goes on to Chrome's window (its client
	// pane, layout, skipped in simple review mode), the top; inside it, its
	// tool bar with its buttons and the address bar, then the document again. With the
	// address bar focused, the navigator follows it there, and goes up the
	// same way.
	window := "Spaces - Google Chrome"
	for _, s := range []struct {
		key  string
		want []string
		vo   []string // VoiceOver's, nil for nothing
	}{
		{"NVDA+NumpadSubtract", []string{"Move to focus", "Spaces", "document"}, nil},
		{"NVDA+Numpad8", []string{window, "window"}, nil},
		{"Numpad8", []string{window}, nil},
		{"NVDA+Numpad8", []string{"No containing object"}, nil},
		{"NVDA+Numpad2", []string{"tool bar"}, nil},
		// Its buttons (see chromeui.go): Back (the tab has a previous page),
		// Forward unavailable, Reload, the address bar, then the app menu
		// button, the last.
		{"NVDA+Numpad2", []string{"Back", "button", "Press to go back, context menu to see history"}, nil},
		{"Numpad8", []string{"Back Press to go back, context menu to see history"}, nil},
		{"NVDA+Numpad6", []string{"Forward", "button", "unavailable", "Press to go forward, context menu to see history"}, nil},
		{"NVDA+Numpad6", []string{"Reload", "button", "Reload this page"}, nil},
		{"NVDA+Numpad6", []string{"Address and search bar", "edit", spoken("/spaces")}, nil},
		{"Numpad8", []string{spoken("/spaces")}, nil},
		{"NVDA+Numpad6", []string{"Chrome", "menu button", "sub Menu", "Customize and control Google Chrome"}, nil},
		{"NVDA+Numpad6", []string{"No next"}, nil}, // the last in the tool bar
		{"NVDA+Numpad8", []string{"tool bar"}, nil},
		{"NVDA+Numpad6", []string{"Spaces", "document"}, nil}, // in the client pane, layout
		{"NVDA+Numpad2", []string{"Hello big world"}, nil},
		{"NVDA+Numpad8", []string{"Spaces", "document"}, nil},
		{"F6", []string{"Address and search bar", "edit", "selected " + spoken("/spaces")}, voBar("/spaces")},
		{"Numpad8", []string{spoken("/spaces")}, nil},
		{"NVDA+Numpad8", []string{"tool bar"}, nil},
		{"NVDA+Numpad8", []string{window, "window"}, nil},
		{"NVDA+NumpadSubtract", []string{"Move to focus", "Address and search bar", "edit", "selected " + spoken("/spaces")}, nil},
		{"F6", []string{"Spaces", "document", "End."}, []string{"Spaces", "web content"}},
	} {
		if nvda, vo, results := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) || !sameSpeech(vo, s.vo) {
			t.Errorf("%s: NVDA %q (VoiceOver %q), want %q (VoiceOver %q) (results %q)", s.key, nvda, vo, s.want, s.vo, results)
		}
	}

	// Alt+D, a character typed, Escape restores the address, Escape again
	// goes back to the page.
	browseStep(t, b, press("Alt+D"), typeKeys("x"))
	nvda, _, results = browseStep(t, b, press("Escape"))
	if want := []string{spoken("/spaces") + " selected"}; !reflect.DeepEqual(nvda, want) || !strings.Contains(results[0], "shows the page's address again") {
		t.Errorf("Escape: NVDA %q, results %q, want %q", nvda, results, want)
	}
	nvda, _, _ = browseStep(t, b, press("Escape"))
	if want := []string{"Spaces", "document", "End."}; !reflect.DeepEqual(nvda, want) || omniboxFocused(b) {
		t.Errorf("Escape again: NVDA %q, want %q", nvda, want)
	}

	// VoiceOver on (NVDA in focus mode) hears the address bar the Mac's
	// Command+L focuses, as macOS hands it Chrome's views Textfield: its
	// name, the address and its role, then the address selected. NVDA hears
	// it as Control+L's. Typing and Backspace are echoed; a VO key does
	// nothing there; Shift+F6 takes focus back to the page, which both
	// readers speak.
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	nvda, vo, results = browseStep(t, b, press("Meta+l"))
	if want := []string{"Address and search bar", "edit", "selected " + spoken("/spaces")}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("Meta+l: NVDA %q, want %q", nvda, want)
	}
	if want := []string{"Address and search bar", spoken("/spaces"), "edit text", spoken("/spaces"), "selected"}; !reflect.DeepEqual(vo, want) {
		t.Errorf("Meta+l: VoiceOver %q, want %q", vo, want)
	}
	if len(results) != 1 || !strings.Contains(results[0], "Chrome focused its address bar") || !omniboxFocused(b) {
		t.Errorf("Meta+l: results %q", results)
	}
	if nvda, vo, _ = browseStep(t, b, typeKeys("ab")); !reflect.DeepEqual(nvda, []string{"a", "selection removed", "b"}) || !reflect.DeepEqual(vo, []string{"a", "b"}) {
		t.Errorf("typing in the address bar: NVDA %q, VoiceOver %q", nvda, vo)
	}
	if nvda, vo, _ = browseStep(t, b, press("Backspace")); !reflect.DeepEqual(nvda, []string{"b"}) || !reflect.DeepEqual(vo, []string{"(lower pitch)", "b"}) {
		t.Errorf("Backspace in the address bar: NVDA %q, VoiceOver %q", nvda, vo)
	}
	if nvda, vo, _ = browseStep(t, b, press("ArrowLeft")); !reflect.DeepEqual(nvda, []string{"a"}) || !reflect.DeepEqual(vo, []string{"a"}) {
		t.Errorf("ArrowLeft in the address bar: NVDA %q, VoiceOver %q", nvda, vo)
	}
	if nvda, vo, results = browseStep(t, b, press("VO+ArrowRight")); len(nvda)+len(vo) != 0 || len(results) != 1 || !strings.Contains(results[0], "the VO key did nothing") || !omniboxFocused(b) {
		t.Errorf("VO+ArrowRight in the address bar: NVDA %q, VoiceOver %q, results %q", nvda, vo, results)
	}
	// Command+L again selects all of it, a selection change.
	if nvda, vo, _ = browseStep(t, b, press("Command+L")); !reflect.DeepEqual(nvda, []string{"a selected"}) || !reflect.DeepEqual(vo, []string{"a", "selected"}) {
		t.Errorf("Command+L in the address bar: NVDA %q, VoiceOver %q", nvda, vo)
	}
	nvda, vo, _ = browseStep(t, b, press("Shift+F6"))
	if !reflect.DeepEqual(nvda, []string{"Spaces", "document"}) || !reflect.DeepEqual(vo, []string{"Spaces", "web content"}) || omniboxFocused(b) {
		t.Errorf("Shift+F6 back to the page: NVDA %q, VoiceOver %q", nvda, vo)
	}
	// The page may cancel Command+L, as it may Control+L.
	if _, err := b.active.Evaluate(`() => { window.__cancelL = e => { if (e.metaKey && e.key === 'l') e.preventDefault(); }; addEventListener('keydown', window.__cancelL); }`); err != nil {
		t.Fatal(err)
	}
	if nvda, vo, results = browseStep(t, b, press("Meta+l")); len(nvda)+len(vo) != 0 || omniboxFocused(b) || len(results) != 1 || !strings.Contains(results[0], "The page cancelled Meta+l") {
		t.Errorf("Meta+l cancelled: NVDA %q, VoiceOver %q, results %q", nvda, vo, results)
	}
	if _, err := b.active.Evaluate(`() => removeEventListener('keydown', window.__cancelL)`); err != nil {
		t.Fatal(err)
	}
	// Command+T: a new tab, its empty address bar focused, as Control+T.
	_, vo, results = browseStep(t, b, press("Meta+t"))
	if len(b.context.Pages()) != 2 || len(results) != 1 || !strings.Contains(results[0], "opened a new tab, tab 2 of 2") || !omniboxFocused(b) || !reflect.DeepEqual(vo, []string{"Address and search bar", "edit text"}) {
		t.Errorf("Meta+t: %d tabs, results %q, VoiceOver %q", len(b.context.Pages()), results, vo)
	}
	browseStep(t, b, press("Meta+w"))
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))

	// Control+T: a new tab, its empty address bar focused; Control+W
	// closes it, back on the first tab.
	nvda, vo, results = browseStep(t, b, press("Control+T"))
	if want := []string{"Address and search bar", "edit", "blank"}; !reflect.DeepEqual(nvda, want) || !reflect.DeepEqual(vo, []string{"Address and search bar", "edit text"}) {
		t.Errorf("Control+T: NVDA %q, VoiceOver %q, want NVDA %q", nvda, vo, want)
	}
	if len(b.context.Pages()) != 2 || tabNumber(b) != 2 || len(results) != 1 || !strings.Contains(results[0], "opened a new tab, tab 2 of 2") || !omniboxFocused(b) {
		t.Errorf("Control+T: %d tabs, on tab %d, results %q", len(b.context.Pages()), tabNumber(b), results)
	}
	_, _, results = browseStep(t, b, press("Control+W"))
	if len(b.context.Pages()) != 1 || len(results) != 1 || !strings.Contains(results[0], "Chrome closed tab 2; now on tab 1 of 1") || omniboxFocused(b) {
		t.Errorf("Control+W: %d tabs, results %q", len(b.context.Pages()), results)
	}

	// Control+Shift+T reopens the tab closed last; Alt+Home goes to the New
	// Tab page, focus in its empty address bar.
	_, _, results = browseStep(t, b, press("Control+Shift+T"))
	if len(b.context.Pages()) != 2 || tabNumber(b) != 2 || len(results) != 1 || !strings.Contains(results[0], "Chrome reopened the tab closed last as tab 2 of 2") {
		t.Errorf("Control+Shift+T: %d tabs, on tab %d, results %q", len(b.context.Pages()), tabNumber(b), results)
	}
	browseStep(t, b, press("Control+W"))
	// Command+Shift+T must not reach NVDA's quick navigation ("shift+t").
	nvda, _, results = browseStep(t, b, press("Command+Shift+T"))
	if len(nvda) != 0 || len(b.context.Pages()) != 2 || len(results) != 1 || !strings.Contains(results[0], "Chrome reopened the tab closed last") {
		t.Errorf("Command+Shift+T: %d tabs, NVDA %q, results %q", len(b.context.Pages()), nvda, results)
	}
	browseStep(t, b, press("Control+W"))
	nvda, _, results = browseStep(t, b, press("Alt+Home"))
	if want := []string{"Address and search bar", "edit", "blank"}; len(nvda) < 3 || !reflect.DeepEqual(nvda[len(nvda)-3:], want) {
		t.Errorf("Alt+Home: NVDA %q, want it to end with %q", nvda, want)
	}
	if b.active.URL() != "about:blank" || len(results) != 1 || !strings.Contains(results[0], "went to its home page") || !omniboxFocused(b) {
		t.Errorf("Alt+Home: at %s, results %q", b.active.URL(), results)
	}
	browseStep(t, b, press("Escape"))

	// Control+N isn't simulated, and says so.
	if _, _, results = browseStep(t, b, press("Control+N")); len(results) != 1 || !strings.Contains(results[0], "isn't simulated") || len(b.context.Pages()) != 1 {
		t.Errorf("Control+N: results %q", results)
	}
}
