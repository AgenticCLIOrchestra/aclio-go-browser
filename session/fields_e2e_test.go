package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

const fieldsPage = `<!doctype html><title>Fields</title><main>
<p><a href="#end">Skip</a> <a href="/other">Other</a> <a href="/fields" aria-current="page">Home</a></p>
<label for="e">Email</label> <input id="e" placeholder="name@example.com">
<label for="p">Password</label> <input id="p" type="password">
<label for="n">Notes</label> <textarea id="n"></textarea>
<label for="c">Code</label> <input id="c" aria-invalid="true" aria-errormessage="err" value="12"> <span id="err">Code must be 6 digits</span>
<button aria-details="note">Save</button> <div role="comment" id="note">Check first</div>
<p id="end">End</p>
</main>`

func fieldsServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		if r.URL.Path == "/other" {
			fmt.Fprint(w, `<!doctype html><title>Other</title><p>Other</p>`)
			return
		}
		fmt.Fprint(w, fieldsPage)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// NVDA's field properties, in focus and browse mode: visited and same page
// links, aria-current, a placeholder (only while the field is empty),
// protected and multi line fields, an invalid field's aria-errormessage and
// aria-details ("has comment"). VoiceOver says only the visited links and
// aria-current, as its states, and an empty field's placeholder, in its
// value's place.
func TestE2EFieldProperties(t *testing.T) {
	e2e(t)
	srv := fieldsServer(t)
	b := openAnnouncing(t, srv, "/other") // visited
	if err := Navigate(b, srv.URL+"/fields"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	// The page loading put NVDA in browse mode (and read it): back to focus
	// mode, where VoiceOver speaks too.
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	for _, c := range []struct{ nvda, vo []string }{
		{[]string{"main landmark", "Skip", "link"}, []string{"main", "Skip", "link", linkHint}},
		{[]string{"Other", "link", "visited"}, []string{"Other", "visited", "link", linkHint}},
		{[]string{"Home", "link", "visited", "current page"}, []string{"Home", "visited", "current page", "link", linkHint}},              // the page itself is visited
		{[]string{"Email", "edit", "name at example dot com", "blank"}, []string{"Email", "name at example.com", "edit text", fieldHint}}, // NVDA's symbol level, "some"; then its empty text
		{[]string{"Password", "edit", "protected", "blank"}, []string{"Password", "secure edit text", fieldHint}},
		{[]string{"Notes", "edit", "multi line", "blank"}, []string{"Notes", "edit text", fieldHint}},
		{[]string{"Code", "edit", "invalid entry", "Code must be 6 digits", "selected 12"}, []string{"Code", "12", "invalid data", "edit text", fieldHint}}, // Tab selects its text; NVDA reads it last
		{[]string{"Save", "button", "has comment"}, []string{"Save", "button", buttonHint}},
	} {
		if nvda, vo, _ := browseStep(t, b, press("Tab")); !reflect.DeepEqual(nvda, c.nvda) || !reflect.DeepEqual(vo, c.vo) {
			t.Errorf("Tab: NVDA %q VoiceOver %q, want NVDA %q VoiceOver %q", nvda, vo, c.nvda, c.vo)
		}
	}
	// Typing into the empty field drops its placeholder.
	// Focusing it, still empty, says its placeholder; the typed "a" is only
	// echoed, nothing said of the placeholder going.
	if _, vo, _ := browseStep(t, b, typeText("#e", "a")); !reflect.DeepEqual(vo, []string{"Email", "name at example.com", "edit text", "a"}) {
		t.Errorf("typing: VoiceOver %q", vo)
	}
	if err := b.active.Focus("#e"); err != nil {
		t.Fatal(err)
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+Tab")); !reflect.DeepEqual(nvda, []string{"Email", "edit", "focused", "a"}) {
		t.Errorf("Email with text: NVDA %q", nvda)
	}
	// Focused carries them.
	if err := b.active.Focus("#c"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	if fe, err := Focused(b); err != nil || fe == nil || fe.ErrorMessage == nil || *fe.ErrorMessage != "Code must be 6 digits" {
		t.Errorf("Focused errorMessage: %+v, err %v", fe, err)
	}
	if err := b.active.Focus("a[aria-current]"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	if fe, err := Focused(b); err != nil || fe == nil || fe.Current == nil || *fe.Current != "page" || !fe.Visited || fe.Aria["aria-current"] != "" {
		t.Errorf("Focused current / visited: %+v, err %v", fe, err)
	}

	b.active.Evaluate(`() => { document.getElementById('e').value = '' }`)
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	for _, c := range []struct {
		key  string
		want []string
	}{
		// A link's states come before its role in browse mode; a link to the
		// page itself is same page too, fragment or not.
		{"Control+Home", []string{"same page", "link", "Skip", "visited", "link", "Other", "visited", "same page", "link", "current page", "Home"}},
		{"ArrowDown", []string{"Email", "edit", "name at example dot com", "Password", "edit", "protected", "Notes"}},
		{"ArrowDown", []string{"edit", "multi line"}}, // its visible <label> was read as text, on the line before
		{"ArrowDown", []string{"Code", "edit", "invalid entry", "12", "Code must be 6 digits", "Code must be 6 digits", "button", "has comment", "Save"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(c.key)); !reflect.DeepEqual(nvda, c.want) {
			t.Errorf("%s: NVDA %q, want %q", c.key, nvda, c.want)
		}
	}
}

// Focus on an editable field reads its text at the caret, after the rest
// (NVDA's getObjectSpeech, which leaves out the value of an object with
// navigable text): a multi-line field the caret's line, not all of it.
func TestE2EFieldCaretText(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Caret</title>
<label for="n">Notes</label><textarea id="n">First line
Second line</textarea><button>Go</button>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	b.active.Evaluate(`() => { const n = document.getElementById('n'); n.focus(); n.setSelectionRange(15, 15); }`)
	if nvda, _, _ := browseStep(t, b); !reflect.DeepEqual(nvda, []string{"Notes", "edit", "multi line", "Second line"}) {
		t.Errorf("focus on the field: NVDA %q", nvda)
	}
	// NVDA+Tab reads it as it is now: the caret back on the first line.
	b.active.Evaluate(`() => document.getElementById('n').setSelectionRange(0, 0)`)
	if nvda, _, _ := browseStep(t, b, press("NVDA+Tab")); !reflect.DeepEqual(nvda, []string{"Notes", "edit", "focused", "multi line", "First line"}) {
		t.Errorf("NVDA+Tab: NVDA %q", nvda)
	}
}

// A password field's text is read as Chromium exposes it: a bullet for
// each UTF-16 code unit of its value (an emoji is two), whatever
// -webkit-text-security the page sets (Chrome's own style for a password
// input is disc, !important), the caret's offsets the page's.
func TestE2EPasswordMask(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, "<!doctype html><title>Masks</title>"+
			"<input type=\"password\" aria-label=\"Square\" value=\"a\U0001F600b\" style=\"-webkit-text-security: square\">")
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeFocus), press("Tab"))
	// The script's own change (the whole value was selected on focus) is
	// spoken as NVDA's auto select detection sees it; leave that out of the keys.
	b.active.Evaluate(`() => document.activeElement.setSelectionRange(0, 0)`)
	browseStep(t, b)
	// Right arrow moves past a, then past the emoji's two code units, then
	// past b: a bullet, a bullet, then the end.
	for _, want := range [][]string{{"bullet"}, {"bullet"}, {"blank"}} {
		if nvda, _, _ := browseStep(t, b, press("ArrowRight")); !reflect.DeepEqual(nvda, want) {
			t.Errorf("Right arrow: NVDA %q, want %q", nvda, want)
		}
	}
	if v, _ := b.active.Evaluate(`() => document.activeElement.selectionStart`); fmt.Sprint(v) != "4" {
		t.Errorf("caret at %v, want the end (4 code units)", v)
	}
}

// A field's caret is placed in its text by character, however the page
// counts it: an emoji before the caret (two UTF-16 code units, one
// character) doesn't shift what is read at it. NVDA names the emoji by its
// CLDR name ("grinning face").
func TestE2EFieldCaretPastEmoji(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, "<!doctype html><title>Emoji</title><textarea aria-label=\"Notes\">\U0001F600xy\n\U0001F600 Two</textarea>")
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeFocus), press("Tab"))
	b.active.Evaluate(`() => document.querySelector('textarea').setSelectionRange(0, 0)`)
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"ArrowRight", []string{"x"}},
		{"ArrowRight", []string{"y"}},
		{"ArrowDown", []string{"grinning face Two"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("%s: NVDA %q, want %q", s.key, nvda, s.want)
		}
	}
	// Say all from the second line's start (four code units in, three
	// characters) reads all of it.
	b.active.Evaluate(`() => document.querySelector('textarea').setSelectionRange(4, 4)`)
	if nvda, _, _ := browseStep(t, b, press("NVDA+ArrowDown")); len(nvda) != 1 || !strings.HasSuffix(nvda[0], "Two") || !strings.HasPrefix(nvda[0], "grinning face") {
		t.Errorf("say all: NVDA %q", nvda)
	}
}

// windowsRolesPage has the elements Chromium gives NVDA a Windows role of
// its own (ax_platform_node_win.cc): the date, time and colour inputs, a
// timer, a comment and a suggestion.
const windowsRolesPage = `<!doctype html><title>Windows roles</title>
<p><button id="start">Start</button></p>
<p><input type="date" aria-label="Born"> <input type="time" aria-label="At"> <input type="color" aria-label="Ink"></p>
<div role="timer" tabindex="0" aria-label="Countdown">5</div>
<div role="comment"><button>Reply</button></div>
<div role="suggestion"><ins><button>Accept</button></ins></div>`

// NVDA says the role Chromium gives an element on Windows: a date input is
// IA2_ROLE_DATE_EDITOR, "date edit"; a time input ROLE_SYSTEM_GROUPING,
// "grouping"; a colour input IA2_ROLE_COLOR_CHOOSER, "color chooser"; a
// timer ROLE_SYSTEM_CLOCK, "clock"; a comment and a suggestion, entered as
// focus ancestors, IA2_ROLE_COMMENT and IA2_ROLE_SUGGESTION. On focus, in
// browse mode by line and by F, and in the Elements List. VoiceOver's words
// are its own.
func TestE2ENVDAWindowsRoles(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, windowsRolesPage), "/")
	if err := b.active.Focus("#start"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	// Tab lands Chrome's focus on the date input's Month spin button (in its
	// user agent shadow tree); the page's focus, which the session follows,
	// is the input, the spin button's date editor ancestor. NVDA speaks the
	// date editor, as the session's focused object.
	nvda, vo, _ := browseStep(t, b, press("Tab"))
	if want := []string{"Born", "date edit", "blank"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("Tab to the date input: NVDA %q, want %q", nvda, want)
	}
	if want := []string{"Born", "date picker", fieldHint}; !reflect.DeepEqual(vo, want) {
		t.Errorf("Tab to the date input: VoiceOver %q, want %q", vo, want)
	}
	s, err := b.context.NewCDPSession(b.active)
	if err != nil {
		t.Fatal(err)
	}
	var tree struct{ Nodes []cdpAXNode }
	if err := cdpSend(s, "Accessibility.getFullAXTree", map[string]any{}, &tree); err != nil {
		t.Fatal(err)
	}
	byID := map[string]cdpAXNode{}
	for _, n := range tree.Nodes {
		byID[n.NodeID] = n
	}
	var focused *cdpAXNode
	for i, n := range tree.Nodes {
		for _, p := range n.Properties {
			if p.Name == "focused" && n.Role != nil && n.Role.Value != "RootWebArea" {
				focused = &tree.Nodes[i]
			}
		}
	}
	inDate := false
	if focused != nil {
		for n, ok := byID[focused.ParentID]; ok; n, ok = byID[n.ParentID] {
			if n.Role != nil && n.Role.Type == "internalRole" && n.Role.Value == "Date" {
				inDate = true
				break
			}
		}
	}
	if focused == nil || focused.Role.Value != "spinbutton" || !inDate {
		t.Errorf("Chrome's focus %+v, want a spin button in the Date input", focused)
	}
	if fe, err := Focused(b); err != nil || fe == nil || fe.ChromeRole != "Date" {
		t.Errorf("Focused: %+v, err %v, want the Date input", fe, err)
	}
	for _, c := range []struct {
		sel      string
		nvda, vo []string
	}{
		{`[aria-label="At"]`, []string{"At", "grouping", "blank"}, []string{"At", "time field", fieldHint}},
		{`[aria-label="Ink"]`, []string{"Ink", "color chooser", "0 percent red 0 percent green 0 percent blue"}, nil},
		{`[role="timer"]`, []string{"Countdown", "clock"}, []string{"Countdown", "timer"}},
		{`[role="comment"] button`, []string{"comment", "Reply", "button"}, []string{"Reply", "button", buttonHint}},
		{`[role="suggestion"] button`, []string{"suggestion", "inserted", "Accept", "button"}, []string{"Accept", "button", buttonHint}},
	} {
		if err := b.active.Focus(c.sel); err != nil {
			t.Fatal(err)
		}
		nvda, vo, _ := browseStep(t, b)
		if !reflect.DeepEqual(nvda, c.nvda) || (c.vo != nil && !reflect.DeepEqual(vo, c.vo)) {
			t.Errorf("%s: NVDA %q VoiceOver %q, want NVDA %q VoiceOver %q", c.sel, nvda, vo, c.nvda, c.vo)
		}
	}
	// Browse mode: by line, by F and in the Elements List's form fields. A
	// timer, comment or suggestion is layout there.
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"Control+Home", []string{"button", "Start"}},
		{"ArrowDown", []string{"Born", "date edit", "mm slash dd slash yyyy", "At", "grouping", "-- : -- --", "color chooser", "0 percent red 0 percent green 0 percent blue", "Ink"}},
		{"ArrowDown", []string{"5"}},
		{"Control+Home", []string{"button", "Start"}},
		{"f", []string{"Born", "date edit", "mm slash dd slash yyyy"}},
		{"f", []string{"At", "grouping", "-- : -- --"}},
		{"f", []string{"Ink", "color chooser", "0 percent red 0 percent green 0 percent blue"}},
		{"Control+Home", []string{"button", "Start"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(c.key)); !reflect.DeepEqual(nvda, c.want) {
			t.Errorf("%s: NVDA %q, want %q", c.key, nvda, c.want)
		}
	}
	browseStep(t, b, press("NVDA+F7"), press("Alt+F"), press("Tab"))
	for _, want := range []string{"Born; date edit; mm slash dd slash yyyy", "At; grouping; -- : -- --", "Ink; color chooser"} {
		if nvda, _, _ := browseStep(t, b, press("ArrowDown")); len(nvda) == 0 || nvda[0] != want {
			t.Errorf("Elements List's form fields: NVDA %q, want %q first", nvda, want)
		}
	}
	browseStep(t, b, press("Escape"))
}

// Live validation setting aria-invalid on the focused field: Chromium fires
// no state change NVDA hears (only UI Automation events), so NVDA says
// nothing, while VoiceOver speaks it. NVDA's speech cache keeps the states
// it last spoke: the field's next state change it does hear of (becoming
// required) says the invalid state too, in NVDA's order.
func TestE2EFieldLiveValidation(t *testing.T) {
	e2e(t)
	srv := fieldsServer(t)
	b := openAnnouncing(t, srv, "/fields")
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	if err := b.active.Focus("#e"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	for _, c := range []struct {
		name, script string
		nvda, vo     []string
	}{
		{"invalid", `() => document.getElementById('e').setAttribute('aria-invalid', 'true')`, nil, []string{"invalid data"}},
		{"required", `() => document.getElementById('e').setAttribute('aria-required', 'true')`, []string{"required", "invalid entry"}, []string{"required"}},
	} {
		if _, err := b.active.Evaluate(c.script); err != nil {
			t.Fatal(err)
		}
		if nvda, vo, _ := browseStep(t, b); !reflect.DeepEqual(nvda, c.nvda) && (len(nvda) != 0 || len(c.nvda) != 0) || !reflect.DeepEqual(vo, c.vo) && (len(vo) != 0 || len(c.vo) != 0) {
			t.Errorf("%s: NVDA %q VoiceOver %q, want NVDA %q VoiceOver %q", c.name, nvda, vo, c.nvda, c.vo)
		}
	}
}
