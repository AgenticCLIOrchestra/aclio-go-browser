package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/engine"
)

// formPopupPage has a text field with a <datalist> (one option without a
// value, one disabled, one labelled), a date input, a time input, a
// colour input, a date input in Hebrew (written right to left) and one
// with a step of a week, each logging its input and change events into
// window.ev.
const formPopupPage = `<!doctype html><title>Form</title><main>
<button id="b">Before</button>
<label for="f">Fruit</label> <input id="f" list="fruits">
<datalist id="fruits"><option value="Apple"><option value="Banana" label="Yellow"><option value="Cherry"><option value=""><option value="Damson" disabled></datalist>
<label for="d">Born</label> <input type="date" id="d" value="2024-01-15" min="2024-01-01">
<label for="t">Alarm</label> <input type="time" id="t" value="09:30">
<label for="c">Paint</label> <input type="color" id="c" value="#ff0000">
<label for="r">Moed</label> <input type="date" id="r" lang="he" value="2024-01-15">
<label for="s">Payday</label> <input type="date" id="s" value="2024-01-15" min="2024-01-01" step="7">
<button id="a">After</button>
</main><script>
window.ev = [];
for (const id of ['f', 'd', 't', 'c', 'r', 's']) {
  const el = document.getElementById(id);
  el.addEventListener('input', () => ev.push('input ' + el.value));
  el.addEventListener('change', () => ev.push('change ' + el.value));
}
</script>`

// formPopupBrowser opens formPopupPage with the screen readers listening,
// NVDA in focus mode, focus on el (the button before the fields when "").
func formPopupBrowser(t *testing.T, el string) *Browser {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, formPopupPage)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	if el == "" {
		el = "b"
	}
	browseStep(t, b, js(`document.getElementById('b').focus()`), nvdaMode(action.NVDAModeFocus))
	if el != "b" {
		browseStep(t, b, js(`document.getElementById('`+el+`').focus()`))
	}
	return b
}

// popupStep is a key, what NVDA and VoiceOver say for it, and the events
// the page gets ("" for none).
type popupStep struct {
	key      string
	nvda, vo []string
	events   string
}

// runPopupSteps presses each step's key, checking the speech and events.
func runPopupSteps(t *testing.T, b *Browser, what string, steps []popupStep) {
	t.Helper()
	for i, s := range steps {
		nvda, vo, _ := browseStep(t, b, press(s.key))
		v, err := b.active.Evaluate(`ev.splice(0).join(', ')`)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(nvda, s.nvda) || !slices.Equal(vo, s.vo) || v != s.events {
			t.Errorf("%s, step %d (%s): NVDA %q, VoiceOver %q, events %q; want %q, %q, %q", what, i, s.key, nvda, vo, v, s.nvda, s.vo, s.events)
		}
	}
}

// A <datalist>'s suggestions, as Chrome's autofill popup has them on
// Windows: ArrowDown opens them with the first highlighted, the arrows move
// round them, Enter fills the field (input, then change), Escape closes
// them. NVDA hears each highlighted suggestion as its focus ("list", its
// name, its place); closing, the field again. VoiceOver too, as its focus
// ("list box", "3 items", the name, "selected", its place; no hint), and the
// field again, with its new value, closing.
func TestE2EDatalistSuggestions(t *testing.T) {
	e2e(t)
	b := formPopupBrowser(t, "")
	field := func(value string) []string {
		return []string{"main landmark", "Fruit", "combo box", "has auto complete", "editable", value}
	}
	voField := func(value string) []string {
		return append(append([]string{"Fruit"}, value), "list box pop-up", "combo box", "You are currently on a combo box, inside of a main.", "To enter text in this field, type.")
	}
	voRow := func(name, pos string) []string { return []string{name, "selected", pos} }
	runPopupSteps(t, b, "datalist", []popupStep{
		{"Tab", []string{"Fruit", "combo box", "has auto complete", "editable", "blank"}, []string{"Fruit", "list box pop-up", "combo box", "You are currently on a combo box, inside of a main.", "To enter text in this field, type."}, ""},
		// No value, disabled: left out. A label is said after the value.
		{"ArrowDown", []string{"list", "Apple", "1 of 3"}, append([]string{"list box", "3 items"}, voRow("Apple", "1 of 3")...), ""},
		{"ArrowDown", []string{"Banana Yellow", "2 of 3"}, voRow("Banana Yellow", "2 of 3"), ""},
		{"ArrowUp", []string{"Apple", "1 of 3"}, voRow("Apple", "1 of 3"), ""},
		{"ArrowUp", []string{"Cherry", "3 of 3"}, voRow("Cherry", "3 of 3"), ""},
		{"ArrowDown", []string{"Apple", "1 of 3"}, voRow("Apple", "1 of 3"), ""},
		{"PageDown", []string{"Cherry", "3 of 3"}, voRow("Cherry", "3 of 3"), ""},
		{"PageUp", []string{"Apple", "1 of 3"}, voRow("Apple", "1 of 3"), ""},
		{"Escape", field("blank"), []string{"Fruit", "list box pop-up", "combo box", "You are currently on a combo box, inside of a main.", "To enter text in this field, type."}, ""},
		// Alt+ArrowDown opens it too; Enter fills the field.
		{"Alt+ArrowDown", []string{"list", "Apple", "1 of 3"}, append([]string{"list box", "3 items"}, voRow("Apple", "1 of 3")...), ""},
		{"ArrowDown", []string{"Banana Yellow", "2 of 3"}, voRow("Banana Yellow", "2 of 3"), ""},
		{"Enter", field("Banana"), voField("Banana"), "input Banana, change Banana"},
		// The field's text filters the suggestions.
		{"ArrowDown", []string{"list", "Banana Yellow", "1 of 1"}, append([]string{"list box", "1 item"}, voRow("Banana Yellow", "1 of 1")...), ""},
		{"Escape", field("Banana"), voField("Banana"), ""},
	})
	// Typing keeps it open and refilters it, with no row highlighted (Chrome
	// rebuilds the rows, PopupViewViews::OnSuggestionsChanged), so the field is
	// NVDA's focus again. NVDA echoes no character while a row is its focus
	// (speakTypedCharacters, only in edit controls); VoiceOver echoes the
	// typing. No row left closes it.
	browseStep(t, b, js(`(() => {
  document.getElementById('f').value = '';
  for (const v of ['Grape', 'Apricot']) { const o = document.createElement('option'); o.value = v; document.getElementById('fruits').append(o); }
  ev.length = 0;
})()`))
	runPopupSteps(t, b, "datalist refiltered", []popupStep{
		{"ArrowDown", []string{"list", "Apple", "1 of 5"}, append([]string{"list box", "5 items"}, voRow("Apple", "1 of 5")...), ""},
		// The rows are rebuilt with none highlighted: the field is NVDA's focus.
		{"a", field("a"), append([]string{"a"}, voField("a")...), "input a"},
		{"p", []string{"p"}, []string{"p"}, "input ap"},
		{"ArrowDown", []string{"list", "Apple", "1 of 3"}, append([]string{"list box", "3 items"}, voRow("Apple", "1 of 3")...), ""},
		{"ArrowDown", []string{"Grape", "2 of 3"}, voRow("Grape", "2 of 3"), ""},
		// Backspace widens it, none highlighted again.
		{"Backspace", field("a"), append([]string{"(lower pitch)", "p"}, voField("a")...), "input a"},
		{"ArrowDown", []string{"list", "Apple", "1 of 4"}, append([]string{"list box", "4 items"}, voRow("Apple", "1 of 4")...), ""},
		{"x", field("ax"), append([]string{"x"}, voField("ax")...), "input ax"},
	})
	if nvda, vo, _ := browseStep(t, b, press("ArrowDown")); !slices.Equal(nvda, []string{"ax"}) || len(vo) != 0 {
		t.Errorf("ArrowDown with no suggestion left: NVDA %q, VoiceOver %q", nvda, vo)
	}
	// An empty value closes it (ShouldAutofillOnEmptyValues).
	browseStep(t, b, js(`(() => { document.getElementById('f').value = 'a'; ev.length = 0; })()`))
	browseStep(t, b, press("ArrowDown"))
	runPopupSteps(t, b, "datalist emptied", []popupStep{
		{"Backspace", field("blank"), []string{"(lower pitch)", "a", "Fruit", "list box pop-up", "combo box", "You are currently on a combo box, inside of a main.", "To enter text in this field, type."}, "input "},
	})
	// A caret not at the end closes it (RequiresCaretAtEnd).
	browseStep(t, b, js(`(() => { const f = document.getElementById('f'); f.value = 'a'; ev.length = 0; })()`))
	browseStep(t, b, press("ArrowDown"))
	browseStep(t, b, press("Home"))
	runPopupSteps(t, b, "datalist caret", []popupStep{
		{"r", field("ra"), append([]string{"r"}, voField("ra")...), "input ra"},
	})
	// Tab fills the field with the highlighted one and goes on.
	browseStep(t, b, js(`(() => { const f = document.getElementById('f'); f.value = ''; ev.length = 0; })()`))
	browseStep(t, b, press("ArrowDown"))
	if nvda, _, _ := browseStep(t, b, press("Tab")); len(nvda) < 6 || !slices.Equal(nvda[:6], field("Apple")) || nvda[len(nvda)-1] != "1" {
		t.Errorf("Tab with the suggestions open: NVDA %q", nvda)
	}
	if v, _ := b.active.Evaluate(`document.getElementById('f').value + ' ' + ev.join(', ')`); v != "Apple input Apple, change Apple" {
		t.Errorf("Tab with the suggestions open: %q", v)
	}
	// Closed, no popup row is the focus any more.
	fe, err := Focused(b)
	if err != nil || fe == nil || fe.NVDAPopup != nil {
		t.Errorf("Focused after the suggestions closed: %+v (%v)", fe, err)
	}
}

// A date input's calendar: Alt+ArrowDown, F4 or Space open it, the arrows
// and Page Up / Page Down move the day, each putting it into the input
// (input), Escape puts the first day back then closes it, Enter closes it
// on the day (change). NVDA and VoiceOver hear the days as their focus
// (VoiceOver with no hint), then the field again on closing; NVDA says a
// day's row and column in the calendar's table as they change. Enter on
// the "Show date picker" button opens it too. Tab goes to its Clear and
// Today buttons; Clear empties the input, Today puts today's date in, each
// closing it. With a Hebrew browser, ArrowLeft moves a day forward; with a step of a
// week, the arrows go to the next day on the step.
func TestE2EDatePickerPopup(t *testing.T) {
	e2e(t)
	b := formPopupBrowser(t, "")
	browseStep(t, b, js(`document.getElementById('f').focus()`))
	voStepper := func(name, v string) []string {
		return []string{name, v, "stepper", "You are currently on a stepper, inside of a main.", "To begin interacting with this stepper, press Control-Option-Shift-Down Arrow."}
	}
	// NVDA hears a day with its place as it changed; VoiceOver without.
	dayN := func(name string, place ...string) []string { return append([]string{name, "selected"}, place...) }
	day := func(name string) []string { return []string{name, "selected"} }
	openedN := func(name string, place ...string) []string { return append([]string{"table"}, dayN(name, place...)...) }
	opened := func(name string) []string { return append([]string{"table"}, day(name)...) }
	btn := func(name string) []string { return []string{name, "button"} }
	button := []string{"Show date picker Show date picker", "menu pop-up", "button", "You are currently on a button, inside of a main.", "To display a list of options, press Control-Option-Space."}
	nvdaButton := []string{"Show date picker Show date picker", "menu button", "sub Menu"}
	runPopupSteps(t, b, "date picker", []popupStep{
		{"Tab", []string{"Born", "date edit", "Month Month", "spin button", "1"}, []string{"Born", "2024-01-15", "date picker", "You are currently on a date picker, inside of a main.", "To enter text in this field, type."}, ""},
		{"Alt+ArrowDown", openedN("Monday, January 15, 2024", "row 3", "column 2"), opened("Monday, January 15, 2024"), ""},
		{"ArrowRight", dayN("Tuesday, January 16, 2024", "column 3"), day("Tuesday, January 16, 2024"), "input 2024-01-16"},
		{"ArrowDown", dayN("Tuesday, January 23, 2024", "row 4"), day("Tuesday, January 23, 2024"), "input 2024-01-23"},
		// A min from 1970 on leaves Page Down without effect in Chrome.
		{"PageDown", nil, nil, ""},
		{"Home", dayN("Monday, January 1, 2024", "row 1", "column 2"), day("Monday, January 1, 2024"), "input 2024-01-01"},
		{"Escape", dayN("Monday, January 15, 2024", "row 3"), day("Monday, January 15, 2024"), "input 2024-01-15"},
		{"Escape", []string{"Month Month", "spin button", "1"}, voStepper("Month Month", "1"), ""},
		// min stops it. A new popup is a new table: its row and column again.
		{"F4", openedN("Monday, January 15, 2024", "row 3", "column 2"), opened("Monday, January 15, 2024"), ""},
		{"PageUp", nil, nil, ""},
		{"ArrowUp", dayN("Monday, January 8, 2024", "row 2"), day("Monday, January 8, 2024"), "input 2024-01-08"},
		{"Enter", []string{"Month Month", "spin button", "1"}, voStepper("Month Month", "1"), "change 2024-01-08"},
		// The picker button: Enter opens it.
		{"Tab", []string{"01", "Day Day", "spin button", "8"}, voStepper("Day Day", "8"), ""},
		{"Tab", []string{"08", "Year Year", "spin button", "2024"}, voStepper("Year Year", "2024"), ""},
		{"Tab", nvdaButton, button, ""},
		{"Enter", openedN("Monday, January 8, 2024", "row 2", "column 2"), opened("Monday, January 8, 2024"), ""},
		{"Escape", nvdaButton, button, ""},
		{"Space", openedN("Monday, January 8, 2024", "row 2", "column 2"), opened("Monday, January 8, 2024"), ""},
		// Tab goes to Clear and Today, in the grid, and no further; back on
		// the grid, the same cell says no place.
		{"Tab", btn("Clear"), btn("Clear"), ""},
		{"Tab", btn("Today"), btn("Today"), ""},
		// The date picker's Tab past Today would wrap to the header: nothing.
		{"Tab", nil, nil, ""},
		{"Shift+Tab", btn("Clear"), btn("Clear"), ""},
		{"Shift+Tab", dayN("Monday, January 8, 2024"), day("Monday, January 8, 2024"), ""},
		{"ArrowRight", dayN("Tuesday, January 9, 2024", "column 3"), day("Tuesday, January 9, 2024"), "input 2024-01-09"},
		// A button leaves the arrows alone.
		{"Tab", btn("Clear"), btn("Clear"), ""},
		{"ArrowLeft", nil, nil, ""},
		// Clear empties the input and closes the picker.
		{"Space", nvdaButton, button, "input , change "},
	})
	// Today puts today's date in and closes it.
	v, err := b.active.Evaluate(`(() => { const d = new Date(); return d.getFullYear() + '-' + String(d.getMonth() + 1).padStart(2, '0') + '-' + String(d.getDate()).padStart(2, '0'); })()`)
	if err != nil {
		t.Fatal(err)
	}
	today := v.(string)
	browseStep(t, b, press("Space"), press("Tab"), press("Tab"))
	browseStep(t, b, js(`ev.length = 0`))
	runPopupSteps(t, b, "date picker's Today", []popupStep{
		{"Enter", nvdaButton, button, "input " + today + ", change " + today},
	})
	// The time input's picker: its columns are list boxes, which VoiceOver
	// enters with their count of values.
	runPopupSteps(t, b, "time picker", []popupStep{
		{"Tab", []string{"Alarm", "grouping", "Hours Hours", "spin button", "9"}, []string{"Alarm", "09:30", "time field", "You are currently on a time field, inside of a main.", "To enter text in this field, type."}, ""},
		{"Space", []string{"Hours", "list", "09", "9 of 12"}, []string{"Hours", "list box", "12 items", "09", "selected", "9 of 12"}, ""},
		{"ArrowDown", []string{"10", "10 of 12"}, []string{"10", "selected", "10 of 12"}, "input 10:30"},
		{"ArrowRight", []string{"Minutes", "list", "30", "30 of 60"}, []string{"Minutes", "list box", "60 items", "30", "selected", "30 of 60"}, ""},
		{"End", []string{"59", "59 of 60"}, []string{"59", "selected", "59 of 60"}, "input 10:59"},
		{"ArrowRight", []string{"AM slash PM", "list", "AM", "1 of 2"}, []string{"AM slash PM", "list box", "2 items", "AM", "selected", "1 of 2"}, ""},
		{"ArrowDown", []string{"PM", "2 of 2"}, []string{"PM", "selected", "2 of 2"}, "input 22:59"},
		{"Enter", []string{"Hours Hours", "spin button", "10"}, voStepper("Hours Hours", "10"), "change 22:59"},
		// It opens on the column of the field that has focus.
		{"Tab", []string{"Minutes Minutes", "spin button", "59"}, voStepper("Minutes Minutes", "59"), ""},
		{"Space", []string{"Minutes", "list", "59", "59 of 60"}, []string{"Minutes", "list box", "60 items", "59", "selected", "59 of 60"}, ""},
		{"Escape", []string{"Minutes Minutes", "spin button", "59"}, voStepper("Minutes Minutes", "59"), ""},
	})
	// In a browser whose language is Hebrew (written right to left; faked, as
	// the input's lang does not count), ArrowLeft goes forward a
	// day and ArrowRight back; the columns stay in the days' order.
	names, err := b.active.Evaluate(`[15, 16].map((d) => new Intl.DateTimeFormat('he', { weekday: 'long', year: 'numeric', month: 'long', day: 'numeric', timeZone: 'UTC' }).format(new Date(Date.UTC(2024, 0, d))))`)
	if err != nil {
		t.Fatal(err)
	}
	he := names.([]any)
	browseStep(t, b, js(`Object.defineProperty(navigator, 'language', { value: 'he', configurable: true })`))
	browseStep(t, b, js(`document.getElementById('r').focus()`))
	browseStep(t, b, js(`ev.length = 0`))
	runPopupSteps(t, b, "right-to-left date picker", []popupStep{
		{"Alt+ArrowDown", openedN(he[0].(string), "row 3", "column 2"), opened(he[0].(string)), ""},
		{"ArrowLeft", dayN(he[1].(string), "column 3"), day(he[1].(string)), "input 2024-01-16"},
		{"ArrowRight", dayN(he[0].(string), "column 2"), day(he[0].(string)), "input 2024-01-15"},
	})
	browseStep(t, b, press("Escape"))
	browseStep(t, b, js(`delete navigator.language`))
	// A step of a week: the arrows, Home and End go to the next Monday
	// (min's weekday) that way.
	browseStep(t, b, js(`document.getElementById('s').focus()`))
	browseStep(t, b, js(`ev.length = 0`))
	runPopupSteps(t, b, "stepped date picker", []popupStep{
		{"Alt+ArrowDown", openedN("Monday, January 15, 2024", "row 3", "column 2"), opened("Monday, January 15, 2024"), ""},
		{"ArrowRight", dayN("Monday, January 22, 2024", "row 4"), day("Monday, January 22, 2024"), "input 2024-01-22"},
		{"ArrowLeft", dayN("Monday, January 15, 2024", "row 3"), day("Monday, January 15, 2024"), "input 2024-01-15"},
		{"End", dayN("Monday, February 5, 2024", "row 2"), day("Monday, February 5, 2024"), "input 2024-02-05"},
		{"Enter", []string{"Month Month", "spin button", "2"}, voStepper("Month Month", "2"), "change 2024-02-05"},
	})
	if fe, err := Focused(b); err != nil || fe == nil || fe.NVDAPopup != nil {
		t.Errorf("Focused after the pickers closed: %+v (%v)", fe, err)
	}
}

// A colour input opens Windows' Color dialog: NVDA reads "Color", "dialog",
// then OK; Tab goes round OK, Cancel and the Red:, Green: and Blue: fields;
// Enter gives the input the colour (input, change), Escape leaves it.
// VoiceOver reads it as Chrome's colour panel on a Mac, AppKit's "Colors"
// window: "Colors", "window", the focused control in its words, its typing
// echo, its cursor over the panel (its title first; VO+Space pressing a
// button), and the page's focus again as it closes, then the input's new
// value. NVDA's speech is the Windows dialog's, unchanged.
func TestE2EColorChooser(t *testing.T) {
	e2e(t)
	b := formPopupBrowser(t, "c")
	voButton := func(name string) []string {
		return []string{name, "button", onIn("button", "window"), "To click this button, press Control-Option-Space."}
	}
	voField := func(name, value string) []string {
		return []string{name, value, "edit text", onIn("edit text", "window"), "To enter text in this field, type."}
	}
	// VoiceOver: AppKit's colour panel, "Colors", "window", then OK.
	voOpened := append([]string{"Colors", "window"}, voButton("OK")...)
	nvda, vo, results := browseStep(t, b, press("Space"))
	if want := []string{"Color", "dialog", "OK", "button"}; !slices.Equal(nvda, want) || !slices.Equal(vo, voOpened) {
		t.Errorf("Space on the colour input: NVDA %q, VoiceOver %q, want %q, %q", nvda, vo, want, voOpened)
	}
	if len(results) != 1 || !strings.Contains(results[0], `"Color" dialog (red 255, green 0, blue 0)`) {
		t.Errorf("Space on the colour input: results %q", results)
	}
	if !dialogOpen(gateOf(b)) {
		t.Fatal("no Color dialog")
	}
	if d := Perform(b, []action.Action{click("#a")}); d[0].Succeeded {
		t.Error("a click with the Color dialog open succeeded")
	}
	for _, s := range []struct {
		key      string
		nvda, vo []string
	}{
		{"Tab", []string{"Cancel", "button"}, voButton("Cancel")},
		{"Tab", []string{"Red:", "edit", "selected 255"}, voField("Red:", "255")},
		{"Tab", []string{"Green:", "edit", "selected 0"}, voField("Green:", "0")},
		{"Shift+Tab", []string{"Red:", "edit", "selected 255"}, voField("Red:", "255")},
		{"Tab", []string{"Green:", "edit", "selected 0"}, voField("Green:", "0")},
		{"NVDA+t", []string{"Color"}, nil},
	} {
		if nvda, vo, _ := browseStep(t, b, press(s.key)); !slices.Equal(nvda, s.nvda) || !slices.Equal(vo, s.vo) {
			t.Errorf("%s in the Color dialog: NVDA %q, VoiceOver %q, want %q, %q", s.key, nvda, vo, s.nvda, s.vo)
		}
	}
	// The window over the dialog gives focus back to the field, its number
	// selected again.
	browseStep(t, b, press("NVDA+x"), press("NVDA+x"))
	if nvda, vo, _ := browseStep(t, b, press("Escape")); !slices.Equal(nvda, []string{"Color", "dialog", "Green:", "edit", "selected 0"}) || len(vo) != 0 {
		t.Errorf("Escape from the window over the Color dialog: NVDA %q, VoiceOver %q", nvda, vo)
	}
	if nvda, vo, _ := browseStep(t, b, typeKeys("128")); !slices.Equal(nvda, []string{"1", "selection removed", "2", "8"}) || !slices.Equal(vo, []string{"1", "2", "8"}) {
		t.Errorf("typing in Green: NVDA %q, VoiceOver %q", nvda, vo)
	}
	// VoiceOver's cursor goes over the dialog, focus following it onto a
	// field (its number selected), to the title at the start.
	for _, s := range []struct {
		key      string
		nvda, vo []string
	}{
		{"VO+ArrowRight", []string{"Blue:", "edit", "selected 0"}, voField("Blue:", "0")},
		{"VO+ArrowLeft", []string{"Green:", "edit", "selected 128"}, voField("Green:", "128")},
	} {
		if nvda, vo, _ := browseStep(t, b, press(s.key)); !slices.Equal(nvda, s.nvda) || !slices.Equal(vo, s.vo) {
			t.Errorf("%s in the Color dialog: NVDA %q, VoiceOver %q, want %q, %q", s.key, nvda, vo, s.nvda, s.vo)
		}
	}
	nvda, vo, results = browseStep(t, b, press("Enter"))
	if want := []string{"Form", "document", "main landmark", "Paint", "color chooser", "100 percent red 0 percent green 0 percent blue", "100 percent red 50 percent green 0 percent blue"}; !slices.Equal(nvda, want) || !slices.Equal(vo, []string{"Paint", "number sign ff0000", "color well", "number sign ff8000"}) {
		t.Errorf("OK: NVDA %q, VoiceOver %q, want %q, the page's focus then the new value", nvda, vo, want)
	}
	if len(results) != 1 || results[0] != "Pressed OK: the Color dialog closed, choosing #ff8000." {
		t.Errorf("OK: results %q", results)
	}
	if v, _ := b.active.Evaluate(`ev.splice(0).join(', ')`); v != "input #ff8000, change #ff8000" {
		t.Errorf("OK: events %q", v)
	}
	if dialogOpen(gateOf(b)) {
		t.Fatal("the Color dialog is still open")
	}
	voBack := []string{"Paint", "number sign ff8000", "color well"}
	// A click opens it too; Escape leaves the colour.
	if nvda, vo, _ := browseStep(t, b, click("#c")); !slices.Equal(nvda, []string{"Color", "dialog", "OK", "button"}) || !slices.Equal(vo, voOpened) {
		t.Errorf("clicking the colour input: NVDA %q, VoiceOver %q", nvda, vo)
	}
	nvda, vo, _ = browseStep(t, b, press("Escape"))
	if want := []string{"Form", "document", "main landmark", "Paint", "color chooser", "100 percent red 50 percent green 0 percent blue"}; !slices.Equal(nvda, want) || !slices.Equal(vo, voBack) {
		t.Errorf("Escape: NVDA %q, VoiceOver %q, want %q, %q", nvda, vo, want, voBack)
	}
	if v, _ := b.active.Evaluate(`document.getElementById('c').value + ' ' + ev.splice(0).join(', ')`); v != "#ff8000 " {
		t.Errorf("Escape: %q", v)
	}
	// VO+Space presses the button VoiceOver's cursor is on: OK, where it
	// starts, chooses the colour; Cancel leaves it.
	browseStep(t, b, click("#c"))
	if _, vo, _ := browseStep(t, b, press("VO+ArrowLeft")); !slices.Equal(vo, []string{"Colors"}) {
		t.Errorf("VO+ArrowLeft onto the title: VoiceOver %q", vo)
	}
	if _, vo, _ := browseStep(t, b, press("VO+ArrowRight")); !slices.Equal(vo, voButton("OK")) {
		t.Errorf("VO+ArrowRight back onto OK: VoiceOver %q", vo)
	}
	nvda, vo, results = browseStep(t, b, press("VO+Space"))
	if !slices.Equal(nvda, []string{"Form", "document", "main landmark", "Paint", "color chooser", "100 percent red 50 percent green 0 percent blue"}) || !slices.Equal(vo, voBack) ||
		len(results) != 1 || results[0] != "VoiceOver pressed OK: the Color dialog closed, choosing #ff8000." {
		t.Errorf("VO+Space on OK: NVDA %q, VoiceOver %q, results %q", nvda, vo, results)
	}
	browseStep(t, b, click("#c"))
	if nvda, vo, _ := browseStep(t, b, press("VO+ArrowRight")); !slices.Equal(nvda, []string{"Cancel", "button"}) || !slices.Equal(vo, voButton("Cancel")) {
		t.Errorf("VO+ArrowRight onto Cancel: NVDA %q, VoiceOver %q", nvda, vo)
	}
	if _, vo, results := browseStep(t, b, press("VO+Space")); !slices.Equal(vo, voBack) || len(results) != 1 || results[0] != "VoiceOver pressed Cancel: the Color dialog closed, and the colour input kept its colour." {
		t.Errorf("VO+Space on Cancel: VoiceOver %q, results %q", vo, results)
	}
	if dialogOpen(gateOf(b)) {
		t.Fatal("the Color dialog is still open after VO+Space")
	}
	if v, _ := b.active.Evaluate(`document.getElementById('c').value + ' ' + ev.splice(0).join(', ')`); v != "#ff8000 " {
		t.Errorf("VO+Space: %q", v)
	}
	// Alt+F4, Windows' close key, cancels as Escape does, from a field with a
	// colour typed into it: the input keeps its colour, NVDA and VoiceOver
	// say the same, and the page gets no keydown.
	if _, err := b.active.Evaluate(`window.keydowns = 0; addEventListener("keydown", () => window.keydowns++, true)`); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b, click("#c"), press("Tab"), press("Tab"), typeKeys("9"))
	if nvda, vo, results := browseStep(t, b, press("Alt+F4")); !slices.Equal(nvda, []string{"Form", "document", "main landmark", "Paint", "color chooser", "100 percent red 50 percent green 0 percent blue"}) || !slices.Equal(vo, voBack) ||
		len(results) != 1 || results[0] != "Alt+F4: the Color dialog closed, and the colour input kept its colour." {
		t.Errorf("Alt+F4: NVDA %q, VoiceOver %q, results %q", nvda, vo, results)
	}
	if dialogOpen(gateOf(b)) {
		t.Fatal("the Color dialog is still open after Alt+F4")
	}
	if v, _ := b.active.Evaluate(`document.getElementById('c').value + ' ' + ev.splice(0).join(', ') + window.keydowns`); v != "#ff8000 0" {
		t.Errorf("Alt+F4: %q", v)
	}
	// The page moves focus to a button while the dialog is open: closing
	// it, NVDA says the document before the button as it does when focus
	// did not move.
	browseStep(t, b, click("#c"))
	if _, err := b.active.Evaluate(`document.getElementById('a').focus()`); err != nil {
		t.Fatal(err)
	}
	if nvda, _, _ := browseStep(t, b, press("Escape")); !slices.Equal(nvda, []string{"Form", "document", "After", "button"}) {
		t.Errorf("Escape with focus moved to a button meanwhile: NVDA %q", nvda)
	}
	// Command+A, as a Mac sends select all, selects a field's number as it
	// does in prompt()'s field.
	browseStep(t, b, click("#c"), press("Tab"), press("Tab"), press("ArrowRight"))
	nvda, vo, _ = browseStep(t, b, press("Meta+a"))
	if !slices.Equal(nvda, []string{"255 selected"}) || !slices.Equal(vo, []string{"255", "selected"}) {
		t.Errorf("Command+A in Red: NVDA %q, VoiceOver %q", nvda, vo)
	}
	browseStep(t, b, press("Escape"))
	// With VoiceOver's cursor tracking off, VO+ArrowRight reads the next
	// control without moving focus; VO+Space on a field focuses it; typing
	// goes there, and OK then chooses the colour.
	browseStep(t, b, press("VO+Shift+Fn+F3"), click("#c"))
	if nvda, vo, _ = browseStep(t, b, press("VO+ArrowRight")); len(nvda) != 0 || !slices.Equal(vo, voButton("Cancel")) {
		t.Errorf("tracking off, VO+ArrowRight onto Cancel: NVDA %q, VoiceOver %q", nvda, vo)
	}
	browseStep(t, b, press("VO+ArrowRight"))
	if nvda, vo, _ = browseStep(t, b, press("VO+ArrowRight")); len(nvda) != 0 || !slices.Equal(vo, voField("Green:", "128")) {
		t.Errorf("tracking off, VO+ArrowRight onto Green: NVDA %q, VoiceOver %q", nvda, vo)
	}
	if nvda, vo, _ = browseStep(t, b, press("VO+Space")); !slices.Equal(nvda, []string{"Green:", "edit", "selected 128"}) || !slices.Equal(vo, voField("Green:", "128")) {
		t.Errorf("tracking off, VO+Space on Green: NVDA %q, VoiceOver %q", nvda, vo)
	}
	if nvda, vo, _ = browseStep(t, b, typeKeys("1")); !slices.Equal(nvda, []string{"1", "selection removed"}) {
		t.Errorf("tracking off, typing in Green: NVDA %q, VoiceOver %q", nvda, vo)
	}
	browseStep(t, b, press("VO+ArrowLeft"), press("VO+ArrowLeft"), press("VO+ArrowLeft"))
	_, vo, results = browseStep(t, b, press("VO+Space"))
	if !slices.Equal(vo, []string{"Paint", "number sign ff8000", "color well", "number sign ff0100"}) || len(results) != 1 || results[0] != "VoiceOver pressed OK: the Color dialog closed, choosing #ff0100." {
		t.Errorf("tracking off, VO+Space on OK: VoiceOver %q, results %q", vo, results)
	}
	browseStep(t, b, press("VO+Shift+Fn+F3"))
	// With VoiceOverDialogTextOff it says only OK as the dialog opens.
	SetVoiceOverDialogText(b, false)
	_, vo, _ = browseStep(t, b, click("#c"))
	if !slices.Equal(vo, voButton("OK")) {
		t.Errorf("dialog text off: VoiceOver %q, want %q", vo, voButton("OK"))
	}
	browseStep(t, b, press("Escape"))
	SetVoiceOverDialogText(b, true)
}

// monthWeekPage has a month, a week and a datetime-local input, each
// logging its input and change events into window.ev.
const monthWeekPage = `<!doctype html><title>Form</title><main>
<button id="b">Before</button>
<label for="m">Trip</label> <input type="month" id="m" value="2024-01" min="2023-11">
<label for="w">Sprint</label> <input type="week" id="w" value="2024-W03">
<label for="l">Meeting</label> <input type="datetime-local" id="l" value="2024-01-15T09:30">
<button id="a">After</button>
</main><script>
window.ev = [];
for (const id of ['m', 'w', 'l']) {
  const el = document.getElementById(id);
  el.addEventListener('input', () => ev.push('input ' + el.value));
  el.addEventListener('change', () => ev.push('change ' + el.value));
}
</script>`

// The month, week and datetime-local inputs' pickers, as Blink's page
// popups have them: Alt+ArrowDown, F4 or Space open them, each move puts
// the value into the input (input), Escape puts the first value back then
// closes, Enter closes on the value (change). NVDA hears the month and
// week cells and the datetime-local's days and time columns as its focus,
// and a week's or day's row and column in the calendar's table as they
// change; VoiceOver hears the same rows as its focus (with "selected" and
// the list box's count, no place), and the field again, with its value,
// when it closes. Tab goes from the grid to the Clear and Today ("This
// month", "This week") buttons, then a datetime-local's time columns;
// its Today puts today's date in, the picker staying open.
func TestE2EMonthWeekPickerPopup(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, monthWeekPage)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, js(`document.getElementById('b').focus()`), nvdaMode(action.NVDAModeFocus))
	vo := func(field, v string) []string {
		return []string{field, v, "stepper", "You are currently on a stepper, inside of a main.", "To begin interacting with this stepper, press Control-Option-Shift-Down Arrow."}
	}
	btn := func(name string) []string { return []string{name, "button"} }
	runPopupSteps(t, b, "month picker", []popupStep{
		{"Tab", []string{"Trip", "date edit", "Month Month", "spin button", "1"}, []string{"Trip", "2024-01", "month picker", "You are currently on a month picker, inside of a main.", "To enter text in this field, type."}, ""},
		{"Alt+ArrowDown", []string{"table", "January 2024", "selected"}, []string{"table", "January 2024", "selected"}, ""},
		{"ArrowRight", []string{"February 2024", "selected"}, []string{"February 2024", "selected"}, "input 2024-02"},
		// Four months back is before min: no move.
		{"ArrowUp", nil, nil, ""},
		{"ArrowDown", []string{"June 2024", "selected"}, []string{"June 2024", "selected"}, "input 2024-06"},
		{"End", []string{"December 2024", "selected"}, []string{"December 2024", "selected"}, "input 2024-12"},
		{"PageUp", []string{"December 2023", "selected"}, []string{"December 2023", "selected"}, "input 2023-12"},
		// January 2023 is before min: no move.
		{"Home", nil, nil, ""},
		{"Escape", []string{"January 2024", "selected"}, []string{"January 2024", "selected"}, "input 2024-01"},
		{"Escape", []string{"Month Month", "spin button", "1"}, vo("Month Month", "1"), ""},
		{"F4", []string{"table", "January 2024", "selected"}, []string{"table", "January 2024", "selected"}, ""},
		{"ArrowLeft", []string{"December 2023", "selected"}, []string{"December 2023", "selected"}, "input 2023-12"},
		// The month picker's buttons are beside its grid; a move key there
		// still puts the month into the input (here unchanged).
		{"Tab", btn("Clear"), btn("Clear"), ""},
		{"Tab", btn("This month"), btn("This month"), ""},
		{"ArrowLeft", nil, nil, ""},
		// Tab past This month wraps to the grid, and Shift+Tab from the grid
		// to This month.
		{"Tab", []string{"table", "December 2023", "selected"}, []string{"table", "December 2023", "selected"}, ""},
		{"Shift+Tab", btn("This month"), btn("This month"), ""},
		{"Shift+Tab", btn("Clear"), btn("Clear"), ""},
		{"Shift+Tab", []string{"table", "December 2023", "selected"}, []string{"table", "December 2023", "selected"}, ""},
		{"Enter", []string{"Month Month", "spin button", "12"}, vo("Month Month", "12"), "change 2023-12"},
	})
	browseStep(t, b, js(`document.getElementById('w').focus()`))
	runPopupSteps(t, b, "week picker", []popupStep{
		{"Space", []string{"table", "Week 03, 2024, starting on Monday, January 15, 2024", "selected", "row 3", "column 1"}, []string{"table", "Week 03, 2024, starting on Monday, January 15, 2024", "selected"}, ""},
		// Every arrow moves a week; Page Down the month, the same place
		// among its Mondays; Home / End to the month's first and last week.
		// The week number cell is the row's first: only its row changes.
		{"ArrowDown", []string{"Week 04, 2024, starting on Monday, January 22, 2024", "selected", "row 4"}, []string{"Week 04, 2024, starting on Monday, January 22, 2024", "selected"}, "input 2024-W04"},
		{"PageDown", []string{"Week 09, 2024, starting on Monday, February 26, 2024", "selected", "row 5"}, []string{"Week 09, 2024, starting on Monday, February 26, 2024", "selected"}, "input 2024-W09"},
		{"Home", []string{"Week 05, 2024, starting on Monday, January 29, 2024", "selected", "row 1"}, []string{"Week 05, 2024, starting on Monday, January 29, 2024", "selected"}, "input 2024-W05"},
		{"End", []string{"Week 09, 2024, starting on Monday, February 26, 2024", "selected", "row 5"}, []string{"Week 09, 2024, starting on Monday, February 26, 2024", "selected"}, "input 2024-W09"},
		{"ArrowLeft", []string{"Week 08, 2024, starting on Monday, February 19, 2024", "selected", "row 4"}, []string{"Week 08, 2024, starting on Monday, February 19, 2024", "selected"}, "input 2024-W08"},
		{"Escape", []string{"Week 03, 2024, starting on Monday, January 15, 2024", "selected", "row 3"}, []string{"Week 03, 2024, starting on Monday, January 15, 2024", "selected"}, "input 2024-W03"},
		{"Escape", []string{"Week Week", "spin button", "3"}, vo("Week Week", "3"), ""},
		{"Alt+ArrowDown", []string{"table", "Week 03, 2024, starting on Monday, January 15, 2024", "selected", "row 3", "column 1"}, []string{"table", "Week 03, 2024, starting on Monday, January 15, 2024", "selected"}, ""},
		{"ArrowUp", []string{"Week 02, 2024, starting on Monday, January 8, 2024", "selected", "row 2"}, []string{"Week 02, 2024, starting on Monday, January 8, 2024", "selected"}, "input 2024-W02"},
		{"Tab", btn("Clear"), btn("Clear"), ""},
		{"Tab", btn("This week"), btn("This week"), ""},
		{"Shift+Tab", btn("Clear"), btn("Clear"), ""},
		{"Shift+Tab", []string{"Week 02, 2024, starting on Monday, January 8, 2024", "selected"}, []string{"Week 02, 2024, starting on Monday, January 8, 2024", "selected"}, ""},
		{"Enter", []string{"Week Week", "spin button", "2"}, vo("Week Week", "2"), "change 2024-W02"},
		// The picker button: Enter opens it.
		{"Tab", []string{"02", "Year Year", "spin button", "2024"}, vo("Year Year", "2024"), ""},
		{"Tab", []string{"Show week picker Show week picker", "menu button", "sub Menu"}, []string{"Show week picker Show week picker", "menu pop-up", "button", "You are currently on a button, inside of a main.", "To display a list of options, press Control-Option-Space."}, ""},
		{"Enter", []string{"table", "Week 02, 2024, starting on Monday, January 8, 2024", "selected", "row 2", "column 1"}, []string{"table", "Week 02, 2024, starting on Monday, January 8, 2024", "selected"}, ""},
		{"Escape", []string{"Show week picker Show week picker", "menu button", "sub Menu"}, []string{"Show week picker Show week picker", "menu pop-up", "button", "You are currently on a button, inside of a main.", "To display a list of options, press Control-Option-Space."}, ""},
	})
	v, err := b.active.Evaluate(`(() => { const d = new Date(); return d.getFullYear() + '-' + String(d.getMonth() + 1).padStart(2, '0') + '-' + String(d.getDate()).padStart(2, '0'); })()`)
	if err != nil {
		t.Fatal(err)
	}
	today := v.(string)
	browseStep(t, b, js(`document.getElementById('l').focus()`))
	runPopupSteps(t, b, "datetime-local picker", []popupStep{
		// From a date field, the calendar's grid.
		{"Alt+ArrowDown", []string{"table", "Monday, January 15, 2024", "selected", "row 3", "column 2"}, []string{"table", "Monday, January 15, 2024", "selected"}, ""},
		{"ArrowRight", []string{"Tuesday, January 16, 2024", "selected", "column 3"}, []string{"Tuesday, January 16, 2024", "selected"}, "input 2024-01-16T09:30"},
		// Tab goes on to Clear, Today, then the time columns.
		{"Tab", btn("Clear"), btn("Clear"), ""},
		{"Tab", btn("Today"), btn("Today"), ""},
		{"Tab", []string{"Hours", "list", "09", "9 of 12"}, []string{"Hours", "list box", "12 items", "09", "selected", "9 of 12"}, ""},
		{"ArrowDown", []string{"10", "10 of 12"}, []string{"10", "selected", "10 of 12"}, "input 2024-01-16T10:30"},
		{"ArrowRight", []string{"Minutes", "list", "30", "30 of 60"}, []string{"Minutes", "list box", "60 items", "30", "selected", "30 of 60"}, ""},
		{"Shift+Tab", []string{"Hours", "list", "10", "10 of 12"}, []string{"Hours", "list box", "12 items", "10", "selected", "10 of 12"}, ""},
		// The buttons are in the grid: focus enters it again.
		{"Shift+Tab", []string{"table", "Today", "button"}, []string{"table", "Today", "button"}, ""},
		{"Shift+Tab", btn("Clear"), btn("Clear"), ""},
		{"Shift+Tab", []string{"Tuesday, January 16, 2024", "selected"}, []string{"Tuesday, January 16, 2024", "selected"}, ""},
		// Escape puts the date and the time back.
		{"Escape", []string{"Monday, January 15, 2024", "selected", "column 2"}, []string{"Monday, January 15, 2024", "selected"}, "input 2024-01-15T09:30"},
		{"Escape", []string{"Month Month", "spin button", "1"}, vo("Month Month", "1"), ""},
		// It opens on the time column of the field that has focus.
		{"Tab", []string{"01", "Day Day", "spin button", "15"}, vo("Day Day", "15"), ""},
		{"Tab", []string{"Year Year", "spin button", "2024"}, vo("Year Year", "2024"), ""},
		{"Tab", []string{"Hours Hours", "spin button", "9"}, vo("Hours Hours", "9"), ""},
		{"F4", []string{"Hours", "list", "09", "9 of 12"}, []string{"Hours", "list box", "12 items", "09", "selected", "9 of 12"}, ""},
		{"End", []string{"12", "12 of 12"}, []string{"12", "selected", "12 of 12"}, "input 2024-01-15T00:30"},
		// Today puts today's date in, with the time; the picker stays open.
		{"Shift+Tab", []string{"table", "Today", "button"}, []string{"table", "Today", "button"}, ""},
		{"Space", nil, nil, "input " + today + "T00:30"},
		{"Tab", []string{"Hours", "list", "12", "12 of 12"}, []string{"Hours", "list box", "12 items", "12", "selected", "12 of 12"}, ""},
		{"Enter", []string{"Hours Hours", "spin button", "12"}, vo("Hours Hours", "12"), "change " + today + "T00:30"},
	})
	if fe, err := Focused(b); err != nil || fe == nil || fe.NVDAPopup != nil {
		t.Errorf("Focused after the datetime-local picker closed: %+v (%v)", fe, err)
	}
}

// With Opts.MacColorPanel, a colour input opens the Mac's Colors panel
// (colorpanel.go), not Windows' Color dialog: VoiceOver says "Colors",
// "window", then its Red slider, and never OK or Cancel; each slider step
// and the Hex Color # field's Return give the input its colour at once,
// firing input; Command+W, Escape or a click in the page closes it, firing
// change once when the colour changed, and the page's focus is spoken
// again. Other page actions fail while it is open. NVDA hears the same
// panel in its own words.
func TestE2EVoiceOverMacColorPanel(t *testing.T) {
	e2e(t)
	dir := t.TempDir()
	b, err := Open(Opts{Browser: engine.Chromium, VideoDir: filepath.Join(dir, "video"), ArtifactsDir: filepath.Join(dir, "artifacts"), MacColorPanel: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = Close(b) })
	if err := Navigate(b, pageServer(t, formPopupPage).URL); err != nil {
		t.Fatal(err)
	}
	if err := StartAnnouncing(b, ""); err != nil {
		t.Fatal(err)
	}
	TakeAnnouncements(b)
	browseStep(t, b, js(`document.getElementById('b').focus()`), nvdaMode(action.NVDAModeFocus))
	browseStep(t, b, js(`document.getElementById('c').focus()`))
	var heardVO []string
	step := func(a action.Action) (nvda, vo, results []string, events string) {
		t.Helper()
		nvda, vo, results = browseStep(t, b, a)
		heardVO = append(heardVO, vo...)
		v, err := b.active.Evaluate(`ev.splice(0).join(', ')`)
		if err != nil {
			t.Fatal(err)
		}
		return nvda, vo, results, v.(string)
	}
	voSlider := func(name, value string) []string {
		return []string{name, value, "slider", "You are currently on a slider, inside of a window.", "To begin interacting with this slider, press Control-Option-Shift-Down Arrow."}
	}
	voOpened := append([]string{"Colors", "window"}, voSlider("Red", "255")...)
	nvda, vo, results, events := step(press("Space"))
	if want := []string{"Colors", "dialog", "Red", "slider", "255"}; !slices.Equal(nvda, want) || !slices.Equal(vo, voOpened) || events != "" {
		t.Errorf("Space on the colour input: NVDA %q, VoiceOver %q, events %q; want %q, %q", nvda, vo, events, want, voOpened)
	}
	if len(results) != 1 || !strings.Contains(results[0], "the Mac's Colors panel") || !strings.Contains(results[0], "no OK and no Cancel") {
		t.Errorf("Space on the colour input: results %q", results)
	}
	if !dialogOpen(gateOf(b)) {
		t.Fatal("no Colors panel")
	}
	// The panel is the key window: a page action other than a click fails.
	if d := Perform(b, []action.Action{{Type: action.TypeScroll, Data: action.Scroll{DeltaY: 100}}}); d[0].Succeeded || !strings.Contains(*d[0].Reason, "Colors panel") {
		t.Errorf("a scroll with the Colors panel open: %+v", d[0])
	}
	for _, s := range []struct {
		key      string
		nvda, vo []string
		events   string
	}{
		{"ArrowRight", nil, nil, ""}, // Red is at 255 already
		{"ArrowLeft", []string{"254"}, []string{"254"}, "input #fe0000"},
		{"Tab", []string{"Green", "slider", "0"}, voSlider("Green", "0"), ""},
		{"ArrowUp", []string{"1"}, []string{"1"}, "input #fe0100"},
		{"Tab", []string{"Blue", "slider", "0"}, voSlider("Blue", "0"), ""},
		{"Tab", []string{"Hex Color number", "edit", "selected FE 0100"}, []string{"Hex Color number sign", "FE0100", "edit text", "You are currently on an edit text, inside of a window.", "To enter text in this field, type."}, ""},
		{"NVDA+t", []string{"Colors"}, nil, ""},
	} {
		if nvda, vo, _, events := step(press(s.key)); !slices.Equal(nvda, s.nvda) || !slices.Equal(vo, s.vo) || events != s.events {
			t.Errorf("%s in the Colors panel: NVDA %q, VoiceOver %q, events %q; want %q, %q, %q", s.key, nvda, vo, events, s.nvda, s.vo, s.events)
		}
	}
	if _, _, _, events := step(typeKeys("00ff80")); events != "" {
		t.Errorf("typing in Hex Color #: events %q", events)
	}
	if _, _, results, events := step(press("Enter")); events != "input #00ff80" || len(results) != 1 || !strings.Contains(results[0], "the panel is still open") {
		t.Errorf("Return in Hex Color #: events %q, results %q", events, results)
	}
	// VoiceOver's cursor goes over the panel, to its title at the start.
	if nvda, vo, _, _ := step(press("VO+ArrowLeft")); !slices.Equal(nvda, []string{"Blue", "slider", "128"}) || !slices.Equal(vo, voSlider("Blue", "128")) {
		t.Errorf("VO+ArrowLeft onto Blue: NVDA %q, VoiceOver %q", nvda, vo)
	}
	step(press("VO+ArrowLeft"))
	step(press("VO+ArrowLeft"))
	if _, vo, _, _ := step(press("VO+ArrowLeft")); !slices.Equal(vo, []string{"Colors"}) {
		t.Errorf("VO+ArrowLeft onto the title: VoiceOver %q", vo)
	}
	// Command+W closes it: change, once; the page's focus is spoken again.
	voBack := []string{"Paint", "number sign 00ff80", "color well"}
	nvda, vo, results, events = step(press("Command+W"))
	if want := []string{"Form", "document", "main landmark", "Paint", "color chooser", "0 percent red 100 percent green 50 percent blue"}; !slices.Equal(nvda, want) || !slices.Equal(vo, voBack) || events != "change #00ff80" {
		t.Errorf("Command+W: NVDA %q, VoiceOver %q, events %q; want %q, %q", nvda, vo, events, want, voBack)
	}
	if len(results) != 1 || !strings.Contains(results[0], "fired change") {
		t.Errorf("Command+W: results %q", results)
	}
	if dialogOpen(gateOf(b)) {
		t.Fatal("the Colors panel is still open after Command+W")
	}
	if _, _, _, events := step(press("Tab")); events != "" {
		t.Errorf("Tab after the panel closed: events %q", events)
	}
	// Escape closes it too; unchanged, no change fires.
	step(click("#c"))
	if _, vo, results, events := step(press("Escape")); !slices.Equal(vo, voBack) || events != "" || len(results) != 1 || !strings.Contains(results[0], "no change fired") {
		t.Errorf("Escape, unchanged: VoiceOver %q, events %q, results %q", vo, events, results)
	}
	// A click in the page closes it first (windowDidResignKey:), firing
	// change, then lands.
	step(click("#c"))
	if _, _, _, events := step(press("ArrowRight")); events != "input #01ff80" {
		t.Errorf("ArrowRight on Red: events %q", events)
	}
	nvda, vo, results, events = step(click("#a"))
	if want := []string{"Form", "document", "main landmark", "Paint", "color chooser", "0 percent red 100 percent green 50 percent blue", "After", "button"}; !slices.Equal(nvda[:min(len(nvda), len(want))], want) ||
		!slices.Equal(vo[:min(len(vo), 5)], []string{"Paint", "number sign 01ff80", "color well", "After", "button"}) || events != "change #01ff80" {
		t.Errorf("a click in the page: NVDA %q, VoiceOver %q, events %q", nvda, vo, events)
	}
	if len(results) != 1 || !strings.HasPrefix(results[0], "The Colors panel closed as the click made the browser window key, and the colour input fired change.") {
		t.Errorf("a click in the page: results %q", results)
	}
	if dialogOpen(gateOf(b)) {
		t.Fatal("the Colors panel is still open after a click in the page")
	}
	for _, w := range heardVO {
		if w == "OK" || w == "Cancel" {
			t.Errorf("VoiceOver said %q in the Colors panel's feed %q", w, heardVO)
		}
	}
}
