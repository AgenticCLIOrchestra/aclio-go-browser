package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

const fieldsPage = `<!doctype html><title>Fields</title><main>
<p><a href="#end">Skip</a> <a href="/other">Other</a> <a href="/fields" aria-current="page">Home</a></p>
<label for="e">Email</label> <input id="e" placeholder="name@example.com">
<label for="p">Password</label> <input id="p" type="password">
<label for="n">Notes</label> <textarea id="n"></textarea>
<label for="c">Code</label> <input id="c" aria-invalid="true" aria-errormessage="err" value="12"> <span id="err">Code must be 6 digits</span>
<button aria-details="note" aria-keyshortcuts="Control+S">Save</button> <div role="comment" id="note">Check first</div>
<p><button aria-keyshortcuts="Shift+?">Help</button></p>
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
// aria-details ("has comment"), aria-keyshortcuts. VoiceOver says only the
// visited links and aria-current, as its states, an empty field's
// placeholder, in its value's place, and the keyboard shortcut, last.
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
		{[]string{"main landmark", "Skip", "link"}, []string{"link", "Skip", "main", onIn("link", "main"), linkHint}},
		{[]string{"Other", "link", "visited"}, []string{"visited", "link", "Other", onIn("link", "main"), linkHint}},
		{[]string{"Home", "link", "visited", "current page"}, []string{"visited", "current page", "link", "Home", onIn("link", "main"), linkHint}},                   // the page itself is visited
		{[]string{"Email", "edit", "name at example dot com", "blank"}, []string{"Email", "name at example.com", "edit text", onIn("edit text", "main"), fieldHint}}, // NVDA's symbol level, "some"; then its empty text
		{[]string{"Password", "edit", "protected", "blank"}, []string{"Password", "secure edit text", onIn("secure edit text", "main"), fieldHint}},
		{[]string{"Notes", "edit", "multi line", "blank"}, []string{"Notes", "text entry area", onIn("text entry area", "main"), fieldHint}},
		{[]string{"Code", "edit", "invalid entry", "Code must be 6 digits", "selected 12"}, []string{"Code", "12", "invalid data", "edit text", onIn("edit text", "main"), fieldHint}}, // Tab selects its text; NVDA reads it last
		{[]string{"Save", "button", "Control plus S", "has comment"}, []string{"Save", "button", "Control plus S", onIn("button", "main"), buttonHint}},                                // the shortcut's "+" said by both readers' symbol levels
		{[]string{"Help", "button", "Shift plus question"}, []string{"Help", "button", "Shift plus?", onIn("button", "main"), buttonHint}},                                             // NVDA names the "?" (getKeyboardShortcutsSpeech); VoiceOver reads the string as written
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
		{"ArrowDown", []string{"Code", "edit", "invalid entry", "12", "Code must be 6 digits", "Code must be 6 digits", "button", "has comment", "Control plus S", "Save"}},
		{"ArrowDown", []string{"Check first"}},
		{"ArrowDown", []string{"button", "Shift plus question", "Help"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(c.key)); !reflect.DeepEqual(nvda, c.want) {
			t.Errorf("%s: NVDA %q, want %q", c.key, nvda, c.want)
		}
	}

	// A comment before its button: NVDA's page buffer never learns its
	// role (fillVBufAriaDetails reads a "role" attribute it never set), so
	// browse mode says "has details"; focus reads Chrome's details-roles,
	// "has comment". VoiceOver says nothing of either.
	before := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Before</title>
<p><button>Back</button></p><div role="comment" id="early">Looks good</div><p><button aria-details="early">Send</button></p>`)
	}))
	t.Cleanup(before.Close)
	if err := Navigate(b, before.URL+"/"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"Control+Home", []string{"button", "Back"}},
		{"b", []string{"Send", "button", "has details"}},
		{"Shift+b", []string{"Back", "button"}},
		{"ArrowDown", []string{"Looks good"}},
		{"ArrowDown", []string{"button", "has details", "Send"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(c.key)); !reflect.DeepEqual(nvda, c.want) {
			t.Errorf("before, browse mode %s: NVDA %q, want %q", c.key, nvda, c.want)
		}
	}
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	if err := b.active.Focus("button"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	if nvda, vo, _ := browseStep(t, b, press("Tab")); !reflect.DeepEqual(nvda, []string{"Send", "button", "has comment"}) || !reflect.DeepEqual(vo, []string{"Send", "button", "You are currently on a button.", buttonHint}) {
		t.Errorf("before, focus: NVDA %q VoiceOver %q", nvda, vo)
	}
}

// VoiceOver says "blank" for an empty field named only by its placeholder
// (Chromium's macOS title is empty: real VoiceOver with Chrome 158 and Safari
// 26.6.2, macOS 26.7.3), not for a labelled one, with or without a
// placeholder.
func TestE2EPlaceholderBlank(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Placeholders</title><main>
<p><button>Start</button></p>
<input placeholder="Search dashboards">
<label for="e">Email</label> <input id="e" type="email" placeholder="name@company.com">
<label for="s">Search</label> <input id="s" placeholder="Search">
</main>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	if err := b.active.Focus("button"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	for _, want := range [][]string{
		{"Search dashboards", "edit text", "blank"},
		{"Email", "name at company.com", "email"},
		{"Search", "edit text"},
	} {
		if _, vo, _ := browseStep(t, b, press("Tab")); len(vo) < len(want) || !reflect.DeepEqual(vo[:len(want)], want) || slices.Contains(vo[len(want):], "blank") {
			t.Errorf("Tab: VoiceOver %q, want %q first", vo, want)
		}
	}
}

// Chrome gives a placeholder name source only to a text field (Blink's
// ax_node_object.cc: placeholder under IsTextControl, aria-placeholder under
// IsTextField), so a non-editable combo box or list box has none and NVDA
// says none (getObjectSpeech reads it only with _hasNavigableText). An
// editable combo box keeps it, read before its empty line.
func TestE2EPlaceholderNonEditable(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Placeholders</title><main>
<p><button>Start</button></p>
<div id="c" role="combobox" tabindex=0 aria-label="Fruit" aria-placeholder="Pick one" aria-expanded="false"></div>
<div id="l" role="listbox" tabindex=0 aria-label="Veg" aria-placeholder="Pick one"></div>
<input id="e" role="combobox" aria-label="Nut" placeholder="Pick one" aria-expanded="false">
</main>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	if err := b.active.Focus("button"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	for _, c := range []struct {
		id          string
		placeholder bool
	}{{"c", false}, {"l", false}, {"e", true}} {
		nvda, _, _ := browseStep(t, b, press("Tab"))
		fe, err := Focused(b)
		if err != nil || fe == nil {
			t.Fatalf("Focused #%s: %+v, err %v", c.id, fe, err)
		}
		want := ""
		if c.placeholder {
			want = "Pick one"
		}
		if (fe.Placeholder == nil) != !c.placeholder || derefString(fe.Placeholder) != want {
			t.Errorf("#%s: Placeholder %q (nil %v), want %q", c.id, derefString(fe.Placeholder), fe.Placeholder == nil, want)
		}
		if slices.Contains(nvda, "Pick one") != c.placeholder {
			t.Errorf("#%s: NVDA %q, placeholder spoken want %v", c.id, nvda, c.placeholder)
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
	// "xy" isn't a word: Chrome's spell checker would mark it for NVDA (spellcheck.go).
	SetBrowserSpellcheck(b, false)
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
// focus ancestors, IA2_ROLE_COMMENT and IA2_ROLE_SUGGESTION. A date or time
// input's focus is Chrome's, on one of its spin buttons: NVDA enters the
// input, then speaks the spin button; moving between the fields is a focus
// change, a field's new value a value change. In browse mode the spin
// buttons are fields of their own. VoiceOver says the input, in its own
// words, then follows Chrome's focus through its fields, steppers.
func TestE2ENVDAWindowsRoles(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, windowsRolesPage), "/")
	if err := b.active.Focus("#start"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	// Tab lands Chrome's focus on the date input's Month spin button (in its
	// user agent shadow tree); the page's focus is the input, the spin
	// button's date editor ancestor. NVDA enters the date editor and speaks
	// the spin button, its name and value Chrome's (an empty field has no
	// valuetext: its value, 0); VoiceOver the input, its focus the spin
	// button.
	nvda, vo, _ := browseStep(t, b, press("Tab"))
	month := chromeFocus(t, b, "Date")
	if !strings.HasPrefix(month.name, "Month") || month.value != "0" {
		t.Errorf("Chrome's focus %+v, want the Month spin button, value 0", month)
	}
	if want := []string{"Born", "date edit", month.name, "spin button", month.value}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("Tab to the date input: NVDA %q, want %q", nvda, want)
	}
	if want := []string{"Born", "date picker", onPage("date picker"), fieldHint}; !reflect.DeepEqual(vo, want) {
		t.Errorf("Tab to the date input: VoiceOver %q, want %q", vo, want)
	}
	voOnField := func(when, field string) {
		t.Helper()
		b.announcer.mu.Lock()
		f := voFocused(b.announcer)
		b.announcer.mu.Unlock()
		if f == nil || derefString(f.Role) != "spinbutton" || !strings.HasPrefix(derefString(f.Name), field) {
			t.Errorf("%s: VoiceOver's focus %+v, want the %s spin button", when, f, field)
		}
	}
	voOnField("Tab", "Month")
	if fe, err := Focused(b); err != nil || fe == nil || fe.ChromeRole != "Date" || fe.NVDAFocus == nil || derefString(fe.NVDAFocus.Role) != "spinbutton" {
		t.Errorf("Focused: %+v, err %v, want the Date input, NVDA's focus its spin button", fe, err)
	}
	// ArrowRight moves Chrome's focus to the Day field: a focus change to
	// NVDA, and to VoiceOver, which says the stepper and its hint. ArrowUp
	// gives it a value, a typed digit another (not echoed: a spin button
	// isn't an edit control), each said alone, and a second digit completing
	// it moves on to the Year field, after its value for NVDA, alone for
	// VoiceOver.
	nvda, vo, _ = browseStep(t, b, press("ArrowRight"))
	day := chromeFocus(t, b, "Date")
	if want, wantVO := []string{day.name, "spin button", "0"}, []string{day.name, "0", "stepper", onPage("stepper"), stepperHint}; !strings.HasPrefix(day.name, "Day") || !reflect.DeepEqual(nvda, want) || !reflect.DeepEqual(vo, wantVO) {
		t.Errorf("ArrowRight: NVDA %q VoiceOver %q, want NVDA %q, VoiceOver %q", nvda, vo, want, wantVO)
	}
	voOnField("ArrowRight", "Day")
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"ArrowUp", []string{"1"}},
		{"2", []string{"2"}},
	} {
		nvda, vo, _ = browseStep(t, b, press(c.key))
		if now := chromeFocus(t, b, "Date"); !reflect.DeepEqual(nvda, c.want) || !reflect.DeepEqual(vo, c.want) || now.value != c.want[0] {
			t.Errorf("%s: NVDA %q VoiceOver %q, Chrome's value %q, want both %q", c.key, nvda, vo, now.value, c.want)
		}
	}
	nvda, vo, _ = browseStep(t, b, press("5"))
	year := chromeFocus(t, b, "Date")
	if want, wantVO := []string{"25", year.name, "spin button", "0"}, []string{year.name, "0", "stepper", onPage("stepper"), stepperHint}; !strings.HasPrefix(year.name, "Year") || !reflect.DeepEqual(nvda, want) || !reflect.DeepEqual(vo, wantVO) {
		t.Errorf("a digit completing the day: NVDA %q VoiceOver %q, want NVDA %q, VoiceOver %q", nvda, vo, want, wantVO)
	}
	voOnField("a digit completing the day", "Year")
	if fe, err := Focused(b); err != nil || fe == nil || fe.ChromeRole != "Date" || derefString(fe.Name) != "Born" {
		t.Errorf("in the date input's fields: Focused %+v, err %v, want the date input", fe, err)
	}
	for _, c := range []struct {
		sel      string
		nvda, vo []string
	}{
		{`[aria-label="At"]`, []string{"At", "grouping", "Hours Hours", "spin button", "0"}, []string{"At", "time field", onPage("time field"), fieldHint}},
		{`[aria-label="Ink"]`, []string{"Ink", "color chooser", "0 percent red 0 percent green 0 percent blue"}, nil},
		{`[role="timer"]`, []string{"Countdown", "clock"}, []string{"Countdown", "timer", onPage("timer")}},
		{`[role="comment"] button`, []string{"comment", "1 of 1", "Reply", "button"}, []string{"Reply", "button", onPage("button"), buttonHint}}, // a comment needs no set (ComputeSetSizePosInSetAndCache)
		{`[role="suggestion"] button`, []string{"suggestion", "inserted", "Accept", "button"}, []string{"Accept", "button", onPage("button"), buttonHint}},
	} {
		if err := b.active.Focus(c.sel); err != nil {
			t.Fatal(err)
		}
		nvda, vo, _ := browseStep(t, b)
		if !reflect.DeepEqual(nvda, c.nvda) || (c.vo != nil && !reflect.DeepEqual(vo, c.vo)) {
			t.Errorf("%s: NVDA %q VoiceOver %q, want NVDA %q VoiceOver %q", c.sel, nvda, vo, c.nvda, c.vo)
		}
	}
	// Browse mode: by line, by F and in the Elements List's form fields, as
	// Chrome's buffer has them. The date editor is layout, its spin buttons
	// single-line fields (their text Chrome's: "mm", the day typed, "yyyy")
	// and its picker a menu button, the one form field among them; the time
	// input a grouping around its own. The colour input is read by line but
	// found by neither F nor B (IA2_ROLE_COLOR_CHOOSER is in neither
	// search). A timer, comment or suggestion is layout.
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	dateLine := []string{"Month Month", "spin button", "mm", "slash", "Day Day", "spin button", "25", "slash", "Year Year", "spin button", "yyyy",
		"menu button", "sub Menu", "Show date picker Show date picker"}
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"Control+Home", []string{"button", "Start"}},
		{"ArrowDown", dateLine},
		{"ArrowDown", []string{"At", "grouping", "Hours Hours", "spin button", "--", ":", "Minutes Minutes", "spin button", "--",
			"AM slash PM AM slash PM", "spin button", "--", "menu button", "sub Menu", "Show time picker Show time picker"}},
		{"ArrowDown", []string{"out of grouping", "color chooser", "0 percent red 0 percent green 0 percent blue", "Ink"}},
		{"ArrowDown", []string{"5"}},
		{"Control+Home", []string{"button", "Start"}},
		{"f", []string{"Show date picker Show date picker", "menu button", "sub Menu"}},
		{"f", []string{"At", "grouping", "Show time picker Show time picker", "menu button", "sub Menu"}},
		{"f", []string{"Reply", "button"}},
		{"Control+Home", []string{"button", "Start"}},
		{"b", []string{"Show date picker Show date picker", "menu button", "sub Menu"}},
		{"b", []string{"At", "grouping", "Show time picker Show time picker", "menu button", "sub Menu"}},
		{"b", []string{"Reply", "button"}},
		{"Control+Home", []string{"button", "Start"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(c.key)); !reflect.DeepEqual(nvda, c.want) {
			t.Errorf("%s: NVDA %q, want %q", c.key, nvda, c.want)
		}
	}
	browseStep(t, b, press("NVDA+F7"), press("Alt+F"), press("Tab"))
	for _, want := range []string{"Show date picker Show date picker; menu button; sub Menu", "Show time picker Show time picker; menu button; sub Menu", "Reply; button"} {
		if nvda, _, _ := browseStep(t, b, press("ArrowDown")); len(nvda) == 0 || nvda[0] != want {
			t.Errorf("Elements List's form fields: NVDA %q, want %q first", nvda, want)
		}
	}
	browseStep(t, b, press("Escape"))
}

// axFocus is the node Chromium's accessibility focus is on, as CDP's tree
// gives it: its role, name, description and value as Chromium's Windows
// value has it (its valuetext, else its numeric value; GetTextForRangeValue).
type axFocus struct {
	role, name, value, description string
}

// chromeFocus is Chrome's accessibility focus (CDP's focused property, not
// the document's), checked to be inside an element with internal role host.
func chromeFocus(t *testing.T, b *Browser, host string) axFocus {
	t.Helper()
	s, err := b.context.NewCDPSession(b.active)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Detach()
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
		if axBool(n, "focused") && n.Role != nil && n.Role.Value != "RootWebArea" {
			focused = &tree.Nodes[i]
		}
	}
	if focused == nil {
		t.Fatalf("no accessibility focus")
	}
	inHost := false
	for n, ok := byID[focused.ParentID]; ok; n, ok = byID[n.ParentID] {
		if n.Role != nil && n.Role.Type == "internalRole" && n.Role.Value == host {
			inHost = true
			break
		}
	}
	if !inHost {
		t.Errorf("Chrome's focus %+v isn't in the %s element", focused, host)
	}
	ax := axFromNode(*focused)
	f := axFocus{role: derefString(ax.Role), name: derefString(ax.Name), value: derefString(ax.Value), description: derefString(ax.Description)}
	if ax.State.ValueText != nil {
		f.value = *ax.State.ValueText
	}
	return f
}

// Live validation setting aria-invalid on the focused field: Chromium fires
// no state change NVDA hears (only UI Automation events), so NVDA says
// nothing, while VoiceOver speaks it. NVDA's speech cache keeps the states
// it last spoke: the field's next state change it does hear of (becoming
// required) says the invalid state too, in NVDA's order. VoiceOver says
// nothing for that one: Chromium posts it no notification for
// REQUIRED_STATE_CHANGED.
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
		{"required", `() => document.getElementById('e').setAttribute('aria-required', 'true')`, []string{"required", "invalid entry"}, nil},
	} {
		if _, err := b.active.Evaluate(c.script); err != nil {
			t.Fatal(err)
		}
		if nvda, vo, _ := browseStep(t, b); !reflect.DeepEqual(nvda, c.nvda) && (len(nvda) != 0 || len(c.nvda) != 0) || !reflect.DeepEqual(vo, c.vo) && (len(vo) != 0 || len(c.vo) != 0) {
			t.Errorf("%s: NVDA %q VoiceOver %q, want NVDA %q VoiceOver %q", c.name, nvda, vo, c.nvda, c.vo)
		}
	}
}

// Chrome finds a comment in the 8th child of a region, 3 levels down, past
// seven children with eight inline children each and ignored wrappers.
func TestE2EDetailsDeepComment(t *testing.T) {
	e2e(t)
	filler := strings.Repeat(`<div><span>a</span><b>b</b><i>c</i><a href="#">d</a><span>e</span><b>f</b><i>g</i><span>h</span></div>`, 7)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Deep</title><button aria-details="r">Go</button>
<div role="region" aria-label="R" id="r">`+filler+`<div><div role="comment">Deep</div></div></div>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	if nvda, _, _ := browseStep(t, b, press("Tab")); !reflect.DeepEqual(nvda, []string{"Go", "button", "has comment"}) {
		t.Errorf("deep comment: NVDA %q", nvda)
	}
}

// Chrome's walk follows platform children: a comment in an open shadow root
// or owned through aria-owns is found, as a slotted one is.
func TestE2EDetailsCommentTreeShapes(t *testing.T) {
	e2e(t)
	pages := map[string]string{
		"shadow": `<button aria-details="h">Go</button><div role="group" id="h"></div>
<script>document.getElementById('h').attachShadow({mode:'open'}).innerHTML='<div><div role="comment">C</div></div>'</script>`,
		"owns": `<button aria-details="g">Go</button><div role="group" id="g" aria-owns="cm"></div><div id="elsewhere"><div role="comment" id="cm">C</div></div>`,
		"slot": `<button aria-details="h">Go</button><div role="group" id="h"><div role="comment">C</div></div>
<script>document.getElementById('h').attachShadow({mode:'open'}).innerHTML='<slot></slot>'</script>`,
	}
	for name, body := range pages {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html")
			fmt.Fprint(w, `<!doctype html><title>T</title>`+body)
		}))
		t.Cleanup(srv.Close)
		b := openAnnouncing(t, srv, "/")
		browseStep(t, b, nvdaMode(action.NVDAModeFocus))
		if nvda, _, _ := browseStep(t, b, press("Tab")); !reflect.DeepEqual(nvda, []string{"Go", "button", "has comment"}) {
			t.Errorf("%s: NVDA %q", name, nvda)
		}
	}
}

// Focused's role for an element Chromium gives an internal role with no
// corresponding ARIA role (a <dl>, a <legend>, a <figcaption>, a <ruby>,
// a <video>): generic, with Chromium's own role as chromeRole; an <svg>,
// which Chromium maps, its ARIA role. Tabbing through, as the issue's
// reproduction does.
func TestE2EFocusedInternalRoles(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<button id="start">Start</button>'
		+ '<svg tabindex="0" aria-label="Chart" width="20" height="20"><rect width="10" height="10"/></svg>'
		+ '<dl tabindex="0" aria-label="Fruit"><dt>Apple</dt><dd>Red</dd></dl>'
		+ '<fieldset><legend tabindex="0">Shipping</legend><input></fieldset>'
		+ '<figure><img alt="x" src="data:,"><figcaption tabindex="0">Caption</figcaption></figure>'
		+ '<ruby tabindex="0">漢<rt>kan</rt></ruby>'
		+ '<video tabindex="0" aria-label="Clip"></video>'`))
	if err := b.active.Focus("#start"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	for _, c := range []struct{ role, chromeRole string }{
		{"image", ""},
		{"generic", "DescriptionList"},
		{"generic", "Legend"},
		{"textbox", ""}, // the fieldset's <input>
		{"generic", "Figcaption"},
		{"generic", "Ruby"},
		{"generic", "Video"},
	} {
		browseStep(t, b, press("Tab"))
		fe, err := Focused(b)
		if err != nil || fe == nil {
			t.Fatalf("Tab to the %s %s: Focused %+v, err %v", c.role, c.chromeRole, fe, err)
		}
		if derefString(fe.Role) != c.role || fe.ChromeRole != c.chromeRole {
			t.Errorf("Tab: Focused role %q, chromeRole %q, want role %q, chromeRole %q", derefString(fe.Role), fe.ChromeRole, c.role, c.chromeRole)
		}
		// context still leaves out generic and internal-role ancestors.
		for _, ctx := range fe.Context {
			if ctx.Role == "" || ctx.Role == "generic" {
				t.Errorf("%s %s: context %+v has a generic item", c.role, c.chromeRole, fe.Context)
			}
		}
	}
	// Date, time and number inputs, each tabbed to from a button before it
	// (Tab inside a date or time input moves between its fields): Chromium's
	// Date, InputTime and DateTime roles (an ARIA textbox), a number input a
	// spinbutton as role="spinbutton" is, and VoiceOver's words for them
	// (Chromium's role descriptions: voChromeRoleWords, voInputTimeWord,
	// dateTimeWords, roleWords["spinbutton"]).
	do(t, b, js(`document.body.innerHTML = '<button id="b1">1</button><input type="date" aria-label="Born">'
		+ '<button id="b2">2</button><input type="time" aria-label="At">'
		+ '<button id="b3">3</button><input type="datetime-local" aria-label="Meet">'
		+ '<button id="b4">4</button><input type="number" aria-label="Qty" value="3">'
		+ '<button id="b5">5</button><div role="spinbutton" tabindex="0" aria-label="Count" aria-valuenow="5" aria-valuemin="0" aria-valuemax="9"></div>'`))
	for _, c := range []struct {
		start, role, chromeRole string
		vo                      []string
	}{
		{"#b1", "textbox", "Date", []string{"Born", "date picker"}},
		{"#b2", "textbox", "InputTime", []string{"At", "time field"}},
		{"#b3", "textbox", "DateTime", []string{"Meet", "local date and time picker"}},
		{"#b4", "spinbutton", "", []string{"Qty", "3", "stepper"}},
		{"#b5", "spinbutton", "", []string{"Count", "5", "stepper"}},
	} {
		if err := b.active.Focus(c.start); err != nil {
			t.Fatal(err)
		}
		browseStep(t, b)
		_, vo, _ := browseStep(t, b, press("Tab"))
		fe, err := Focused(b)
		if err != nil || fe == nil {
			t.Fatalf("Tab to the %s %s: Focused %+v, err %v", c.role, c.chromeRole, fe, err)
		}
		if derefString(fe.Role) != c.role || fe.ChromeRole != c.chromeRole {
			t.Errorf("Tab from %s: Focused role %q, chromeRole %q, want role %q, chromeRole %q", c.start, derefString(fe.Role), fe.ChromeRole, c.role, c.chromeRole)
		}
		if len(vo) < len(c.vo) || !reflect.DeepEqual(vo[:len(c.vo)], c.vo) {
			t.Errorf("Tab from %s: VoiceOver %q, want it to start %q", c.start, vo, c.vo)
		}
	}
}

// Required is said only where Chromium exposes it: a native control Blink
// takes required on (IsRequiredFormControl), or aria-required on a role that
// supports it. aria-required on a button or tab and required on a range
// input are not exposed, so neither Focused, NVDA nor VoiceOver says
// "required" for them.
func TestE2ERequiredOnlyWhereExposed(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Required</title><main>
<button id="btn" aria-required="true">Send</button>
<div id="ariatab" role="tab" aria-selected="false" aria-required="true" tabindex="0">X</div>
<label>Vol <input id="range" type="range" required></label>
<label>Agree <input id="box" type="checkbox" required></label>
<label>Size <select id="sel" required><option value="">Pick</option><option>Small</option></select></label>
<label>Notes <textarea id="notes" required></textarea></label>
<div id="tb" role="textbox" contenteditable="true" aria-label="Name" aria-required="true"></div>
</main>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	for _, c := range []struct {
		sel      string
		want, vo bool
	}{
		{"#btn", false, false},
		{"#ariatab", false, false},
		{"#range", false, false},
		{"#box", true, true},
		// Chrome lists no AXRequired for a <select> (kComboBoxSelect isn't
		// in ui::SupportsRequired), so VoiceOver says no "required".
		{"#sel", true, false},
		{"#notes", true, true},
		{"#tb", true, true},
	} {
		if err := b.active.Focus(c.sel); err != nil {
			t.Fatal(err)
		}
		_, vo, _ := browseStep(t, b)
		if slices.Contains(vo, "required") != c.vo {
			t.Errorf("%s: VoiceOver %q, want required %v", c.sel, vo, c.vo)
		}
		if fe, err := Focused(b); err != nil || fe == nil || fe.Required != c.want {
			t.Errorf("%s: Focused %+v, err %v, want required %v", c.sel, fe, err, c.want)
		}
		if nvda, _, _ := browseStep(t, b, press("NVDA+Tab")); slices.Contains(nvda, "required") != c.want {
			t.Errorf("%s: NVDA %q, want required %v", c.sel, nvda, c.want)
		}
	}
}

// A read-only field or control is read only to both readers though the
// tree CDP gives has the state only for some roles (a text field, not a
// search or number field or an ARIA check box): NVDA says "read only" on
// focus for an edit field and a check box (not for a spin button, whose
// READONLY processAndLabelStates drops), and treats no read-only field as
// editable (no echo of typing); VoiceOver neither. aria-readonly on a role
// that doesn't take it (a button), and readonly on a date input, aren't
// read only. Browse mode reads the same.
func TestE2EReadOnlyFields(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Read only</title>
<p>Start</p>
<p><label>Search <input id="s" type="search" readonly value="cats"></label></p>
<p><label>Qty <input id="q" type="number" readonly value="3"></label></p>
<div role="checkbox" aria-checked="false" aria-readonly="true" tabindex="0">Agree</div>
<p><label>Email <input id="e" type="email" readonly value="a@b.c"></label></p>
<p><button aria-readonly="true">Go</button></p>
<p><label>Born <input id="d" type="date" readonly value="2020-01-02"></label></p>
<p>End</p>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	for _, c := range []struct {
		nvda     []string
		readOnly bool
	}{
		{[]string{"Search", "edit", "read only", "selected cats"}, true}, // Tab selects its text
		{[]string{"Qty", "spin button", "3"}, true},
		{[]string{"Agree", "check box", "not checked", "read only"}, true},
		{[]string{"Email", "edit", "read only", "a at b dot c"}, true},
		{[]string{"Go", "button"}, false},
	} {
		nvda, _, _ := browseStep(t, b, press("Tab"))
		fe, err := Focused(b)
		if err != nil || fe == nil || !reflect.DeepEqual(nvda, c.nvda) || fe.ReadOnly != c.readOnly {
			t.Errorf("Tab: NVDA %q, read only %v (err %v), want %q, %v", nvda, fe != nil && fe.ReadOnly, err, c.nvda, c.readOnly)
		}
	}
	for _, sel := range []string{"#s", "#q"} {
		if err := b.active.Focus(sel); err != nil {
			t.Fatal(err)
		}
		browseStep(t, b)
		fe, err := Focused(b)
		if err != nil || fe == nil || preset.NVDAEditable(fe) || preset.VoiceOverEditable(fe) {
			t.Errorf("%s: editable to NVDA or VoiceOver (err %v)", sel, err)
		}
		if nvda, vo, _ := browseStep(t, b, press("x")); len(nvda) != 0 || len(vo) != 0 {
			t.Errorf("%s: typing x echoed: NVDA %q VoiceOver %q", sel, nvda, vo)
		}
	}
	if err := b.active.Focus("#d"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	if fe, err := Focused(b); err != nil || fe == nil || fe.ReadOnly {
		t.Errorf("date input read only (err %v)", err)
	}
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	for _, want := range [][]string{
		{"Search", "edit", "read only", "cats"},
		{"Qty", "spin button", "3"},
		{"check box", "not checked", "read only", "Agree"},
		{"Email", "edit", "read only", "a at b dot c"},
		{"button", "Go"},
	} {
		if nvda, _, _ := browseStep(t, b, press("ArrowDown")); !reflect.DeepEqual(nvda, want) {
			t.Errorf("browse mode: NVDA %q, want %q", nvda, want)
		}
	}
}

// Chrome's form validation bubble is an alert to both screen readers: after
// the field's focus speech, VoiceOver says its alert earcon and Chrome's
// validationMessage, and NVDA (IAccessible's event_alert on the alert Blink
// adds) the message and "alert", in focus mode and from browse mode (Enter
// on the button, focus moving into the field switches to focus mode).
// aria-errormessage, a cancelled invalid event, novalidate and
// checkValidity() give no message to either; VoiceOver's web announcements
// off silence VoiceOver alone: NVDA's feed is the same with them on and off.
func TestE2EVoiceOverFormValidation(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	SetVoiceOverHints(b, false) // a hint would follow the speech after the pause
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	const form = `<form onsubmit="event.preventDefault()" %s><label>Email <input id="e" required type="email" %s></label><button id="send">Send</button></form>`
	run := func(formAttrs, fieldAttrs, setup string, steps ...action.Action) (vo, nvda []string) {
		t.Helper()
		do(t, b, js(`document.body.innerHTML = `+fmt.Sprintf("%q", fmt.Sprintf(form, formAttrs, fieldAttrs))+`; `+setup))
		if err := b.active.Focus("#send"); err != nil {
			t.Fatal(err)
		}
		browseStep(t, b)
		do(t, b, steps...)
		return heardBoth(t, b, "", 1500*time.Millisecond)
	}
	// wantMessage checks VoiceOver said the field, then the alert.
	wantMessage := func(name string, vo []string, msg string) {
		t.Helper()
		n := len(vo)
		if n < 3 || vo[n-2] != voSoundAlert || vo[n-1] != msg || !slices.Contains(vo[:n-2], "Email") {
			t.Errorf("%s: VoiceOver %q, want the field's focus speech, then %q and %q", name, vo, voSoundAlert, msg)
		}
	}
	// wantNVDAMessage checks NVDA said the field, then the message and
	// "alert".
	wantNVDAMessage := func(name string, nvda []string, msg string) {
		t.Helper()
		n := len(nvda)
		if n < 3 || nvda[n-2] != msg || nvda[n-1] != "alert" || !slices.Contains(nvda[:n-2], "Email") {
			t.Errorf("%s: NVDA %q, want the field's focus speech, then %q and %q", name, nvda, msg, "alert")
		}
	}
	wantNone := func(name string, vo, nvda []string) {
		t.Helper()
		if slices.Contains(vo, voSoundAlert) || slices.ContainsFunc(vo, func(s string) bool { return strings.Contains(s, "Please") || strings.Contains(s, "Pick") }) {
			t.Errorf("%s: VoiceOver %q, want no validation message", name, vo)
		}
		if slices.Contains(nvda, "alert") || slices.ContainsFunc(nvda, func(s string) bool { return strings.Contains(s, "Please") || strings.Contains(s, "Pick") }) {
			t.Errorf("%s: NVDA %q, want no validation message", name, nvda)
		}
	}

	vo, nvdaOn := run("", "", "", press("Enter"))
	wantMessage("required", vo, "Please fill out this field.")
	wantNVDAMessage("required", nvdaOn, "Please fill out this field.")
	b.announcer.mu.Lock()
	notes := slices.Clone(b.announcer.vo.notifications)
	b.announcer.mu.Unlock()
	if len(notes) == 0 || notes[len(notes)-1] != "Please fill out this field." {
		t.Errorf("VO-N lists %q", notes)
	}

	do(t, b, js(`document.body.innerHTML = ''`))
	SetVoiceOverWebAnnouncements(b, false)
	vo, nvdaOff := run("", "", "", press("Enter"))
	if slices.Contains(vo, voSoundAlert) || slices.ContainsFunc(vo, func(s string) bool { return strings.Contains(s, "Please") }) {
		t.Errorf("web announcements off: VoiceOver %q, want no validation message", vo)
	}
	if !reflect.DeepEqual(nvdaOn, nvdaOff) {
		t.Errorf("NVDA said %q with web announcements on, %q off", nvdaOn, nvdaOff)
	}
	SetVoiceOverWebAnnouncements(b, true)

	vo, nvda := run("", "", "", typeText("#e", "ann"), press("Enter"))
	// Chrome's "Please include an '@' in the email address. 'ann' is missing
	// an '@'.", "@" read by VoiceOver's punctuation as " at".
	wantMessage("email mismatch", vo, "Please include an ' at' in the email address. 'ann' is missing an ' at'.")
	// NVDA's symbol processing at level some: "@" read as " at ", the
	// apostrophes around it dropped.
	wantNVDAMessage("email mismatch", nvda, "Please include an at in the email address. ann' is missing an at .")

	vo, nvda = run("", "", `const e = document.getElementById('e'); e.type = 'date'; e.required = false; e.setCustomValidity('Pick a date');`,
		js(`document.getElementById('e').reportValidity()`))
	wantMessage("custom", vo, "Pick a date")
	wantNVDAMessage("custom", nvda, "Pick a date")

	vo, nvda = run("", `aria-errormessage="x"`, `document.body.insertAdjacentHTML('beforeend', '<p id="x">Enter your email</p>')`, press("Enter"))
	wantNone("aria-errormessage", vo, nvda)
	vo, nvda = run("", `aria-errormessage="nope"`, "", press("Enter"))
	wantMessage("aria-errormessage missing id", vo, "Please fill out this field.")
	wantNVDAMessage("aria-errormessage missing id", nvda, "Please fill out this field.")
	vo, nvda = run("", "", `const p = document.createElement("p"); document.body.append(p); document.getElementById("e").ariaErrorMessageElements = [p]`, press("Enter"))
	wantNone("ariaErrorMessageElements", vo, nvda)
	vo, nvda = run("", "", `document.getElementById('e').addEventListener('invalid', (ev) => ev.preventDefault())`, press("Enter"))
	wantNone("cancelled", vo, nvda)
	vo, nvda = run("novalidate", "", "", press("Enter"))
	wantNone("novalidate", vo, nvda)
	vo, nvda = run("", "", "", js(`document.getElementById('e').focus(); document.querySelector('form').checkValidity()`))
	wantNone("checkValidity", vo, nvda)

	// From browse mode: Enter on the button submits, focus moves into the
	// field, NVDA switches to focus mode and speaks it, then the alert.
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	vo, nvda = run("", "", "", press("Enter"))
	wantMessage("browse mode", vo, "Please fill out this field.")
	wantNVDAMessage("browse mode", nvda, "Please fill out this field.")
	if got := NVDAMode(b); got != action.NVDAModeFocus {
		t.Errorf("browse mode: NVDA in %q after the submit, want focus mode", got)
	}

	// Asleep, NVDA runs no alert event.
	browseStep(t, b, nvdaMode(action.NVDAModeSleep))
	vo, nvda = run("", "", "", press("Enter"))
	wantMessage("sleep mode", vo, "Please fill out this field.")
	if len(nvda) > 0 {
		t.Errorf("sleep mode: NVDA said %q", nvda)
	}

	// VoiceOver says "required" and "invalid data" only where Chrome lists
	// AXRequired (ui::SupportsRequired) and AXInvalid (ui::IsControl): a
	// <select> is a control without AXRequired (its empty value makes it
	// invalid: "invalid data" stays), a link has neither, a radio group
	// AXRequired alone. An invalid change on the focused link says
	// nothing. NVDA says them as before, for any role.
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	do(t, b, js(`document.body.innerHTML = '<button id="start">Start</button>'
		+ '<label>Size <select id="sel" required><option value="">Pick</option><option>Small</option></select></label>'
		+ '<a id="lnk" href="#x" aria-invalid="true">Terms</a>'
		+ '<div id="rg" role="radiogroup" aria-label="Plan" aria-required="true" aria-invalid="true" tabindex="0"><div role="radio" aria-checked="false">Basic</div></div>'
		+ '<a id="lnk2" href="#y">Help</a>'`))
	for _, c := range []struct {
		sel                   string
		voRequired, voInvalid bool     // VoiceOver says "required", "invalid data"
		nvda                  []string // among NVDA's words
	}{
		{"#sel", false, true, []string{"required", "invalid entry"}},
		{"#lnk", false, false, []string{"invalid entry"}},
		{"#rg", true, false, []string{"required", "invalid entry"}},
	} {
		if err := b.active.Focus("#start"); err != nil {
			t.Fatal(err)
		}
		browseStep(t, b)
		if err := b.active.Focus(c.sel); err != nil {
			t.Fatal(err)
		}
		nvda, vo, _ := browseStep(t, b)
		if slices.Contains(vo, "required") != c.voRequired || slices.Contains(vo, "invalid data") != c.voInvalid {
			t.Errorf("%s: VoiceOver %q, want required %v, invalid data %v", c.sel, vo, c.voRequired, c.voInvalid)
		}
		for _, w := range c.nvda {
			if !slices.Contains(nvda, w) {
				t.Errorf("%s: NVDA %q, want %q among them", c.sel, nvda, w)
			}
		}
	}
	if err := b.active.Focus("#lnk2"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	do(t, b, js(`document.getElementById('lnk2').setAttribute('aria-invalid', 'true')`))
	if _, vo, _ := browseStep(t, b); slices.Contains(vo, "invalid data") {
		t.Errorf("link turning invalid: VoiceOver %q, want no invalid data", vo)
	}
}
