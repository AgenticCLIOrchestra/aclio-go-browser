package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// formPopupPage has a text field with a <datalist> (one option without a
// value, one disabled, one labelled), a date input, a time input and a
// colour input, each logging its input and change events into window.ev.
const formPopupPage = `<!doctype html><title>Form</title><main>
<button id="b">Before</button>
<label for="f">Fruit</label> <input id="f" list="fruits">
<datalist id="fruits"><option value="Apple"><option value="Banana" label="Yellow"><option value="Cherry"><option value=""><option value="Damson" disabled></datalist>
<label for="d">Born</label> <input type="date" id="d" value="2024-01-15" min="2024-01-01">
<label for="t">Alarm</label> <input type="time" id="t" value="09:30">
<label for="c">Paint</label> <input type="color" id="c" value="#ff0000">
<button id="a">After</button>
</main><script>
window.ev = [];
for (const id of ['f', 'd', 't', 'c']) {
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
// name, its place); closing, the field again. VoiceOver hears none of it,
// only the new value.
func TestE2EDatalistSuggestions(t *testing.T) {
	e2e(t)
	b := formPopupBrowser(t, "")
	field := func(value string) []string {
		return []string{"main landmark", "Fruit", "combo box", "has auto complete", value}
	}
	runPopupSteps(t, b, "datalist", []popupStep{
		{"Tab", []string{"Fruit", "combo box", "has auto complete", "blank"}, []string{"Fruit", "list box pop-up", "combo box", "You are currently on a combo box, inside of a main.", "To enter text in this field, type."}, ""},
		// No value, disabled: left out. A label is said after the value.
		{"ArrowDown", []string{"list", "Apple", "1 of 3"}, nil, ""},
		{"ArrowDown", []string{"Banana Yellow", "2 of 3"}, nil, ""},
		{"ArrowUp", []string{"Apple", "1 of 3"}, nil, ""},
		{"ArrowUp", []string{"Cherry", "3 of 3"}, nil, ""},
		{"ArrowDown", []string{"Apple", "1 of 3"}, nil, ""},
		{"PageDown", []string{"Cherry", "3 of 3"}, nil, ""},
		{"PageUp", []string{"Apple", "1 of 3"}, nil, ""},
		{"Escape", field("blank"), nil, ""},
		// Alt+ArrowDown opens it too; Enter fills the field.
		{"Alt+ArrowDown", []string{"list", "Apple", "1 of 3"}, nil, ""},
		{"ArrowDown", []string{"Banana Yellow", "2 of 3"}, nil, ""},
		{"Enter", field("Banana"), []string{"Banana"}, "input Banana, change Banana"},
		// The field's text filters the suggestions.
		{"ArrowDown", []string{"list", "Banana Yellow", "1 of 1"}, nil, ""},
		{"Escape", field("Banana"), nil, ""},
	})
	// Typing closes it (NVDA's focus back on the field, with the character
	// typed); a text no suggestion matches opens nothing.
	browseStep(t, b, press("ArrowDown"))
	if nvda, vo, _ := browseStep(t, b, typeKeys("x")); !slices.Equal(nvda, field("Bananax")) || !slices.Equal(vo, []string{"x"}) {
		t.Errorf("typing with the suggestions open: NVDA %q, VoiceOver %q", nvda, vo)
	}
	if nvda, vo, _ := browseStep(t, b, press("ArrowDown")); !slices.Equal(nvda, []string{"Bananax"}) || len(vo) != 0 {
		t.Errorf("ArrowDown with no suggestion left: NVDA %q, VoiceOver %q", nvda, vo)
	}
	// Tab fills the field with the highlighted one and goes on.
	browseStep(t, b, js(`(() => { const f = document.getElementById('f'); f.value = ''; ev.length = 0; })()`))
	browseStep(t, b, press("ArrowDown"))
	if nvda, _, _ := browseStep(t, b, press("Tab")); len(nvda) < 5 || !slices.Equal(nvda[:5], field("Apple")) || nvda[len(nvda)-1] != "1" {
		t.Errorf("Tab with the suggestions open: NVDA %q", nvda)
	}
	if v, _ := b.active.Evaluate(`document.getElementById('f').value + ' ' + ev.join(', ')`); v != "Apple input Apple, change Apple" {
		t.Errorf("Tab with the suggestions open: %q", v)
	}
	// VoiceOver alone (NVDA in browse mode would take the keys): the
	// suggestions are never in VoiceOver's focus.
	fe, err := Focused(b)
	if err != nil || fe == nil || fe.NVDAPopup != nil {
		t.Errorf("Focused after the suggestions closed: %+v (%v)", fe, err)
	}
}

// A date input's calendar: Alt+ArrowDown, F4 or Space open it, the arrows
// and Page Up / Page Down move the day, each putting it into the input
// (input), Escape puts the first day back then closes it, Enter closes it
// on the day (change). NVDA hears the days as its focus; VoiceOver only
// the value changes, as it hears any. Enter on the "Show date picker"
// button opens it too.
func TestE2EDatePickerPopup(t *testing.T) {
	e2e(t)
	b := formPopupBrowser(t, "")
	browseStep(t, b, js(`document.getElementById('f').focus()`))
	voMonth := func(v string) []string {
		return []string{"Month Month", v, "stepper", "You are currently on a stepper, inside of a main.", "To begin interacting with this stepper, press Control-Option-Shift-Down Arrow."}
	}
	runPopupSteps(t, b, "date picker", []popupStep{
		{"Tab", []string{"Born", "date edit", "Month Month", "spin button", "1"}, []string{"Born", "2024-01-15", "date picker", "You are currently on a date picker, inside of a main.", "To enter text in this field, type."}, ""},
		{"Alt+ArrowDown", []string{"table", "Monday, January 15, 2024", "selected"}, nil, ""},
		{"ArrowRight", []string{"Tuesday, January 16, 2024", "selected"}, voMonth("1"), "input 2024-01-16"},
		{"ArrowDown", []string{"Tuesday, January 23, 2024", "selected"}, voMonth("1"), "input 2024-01-23"},
		// A min from 1970 on leaves Page Down without effect in Chrome.
		{"PageDown", nil, nil, ""},
		{"Home", []string{"Monday, January 1, 2024", "selected"}, voMonth("1"), "input 2024-01-01"},
		{"Escape", []string{"Monday, January 15, 2024", "selected"}, voMonth("1"), "input 2024-01-15"},
		{"Escape", []string{"Month Month", "spin button", "1"}, nil, ""},
		// min stops it.
		{"F4", []string{"table", "Monday, January 15, 2024", "selected"}, nil, ""},
		{"PageUp", nil, nil, ""},
		{"ArrowUp", []string{"Monday, January 8, 2024", "selected"}, voMonth("1"), "input 2024-01-08"},
		{"Enter", []string{"Month Month", "spin button", "1"}, nil, "change 2024-01-08"},
		// The picker button: Enter opens it.
		{"Tab", []string{"01", "Day Day", "spin button", "8"}, []string{"Day Day", "8", "stepper", "You are currently on a stepper, inside of a main.", "To begin interacting with this stepper, press Control-Option-Shift-Down Arrow."}, ""},
		{"Tab", []string{"08", "Year Year", "spin button", "2024"}, []string{"Year Year", "2024", "stepper", "You are currently on a stepper, inside of a main.", "To begin interacting with this stepper, press Control-Option-Shift-Down Arrow."}, ""},
		{"Tab", []string{"Show date picker Show date picker", "menu button", "sub Menu"}, []string{"Show date picker Show date picker", "menu pop-up", "button", "You are currently on a button, inside of a main.", "To display a list of options, press Control-Option-Space."}, ""},
		{"Enter", []string{"table", "Monday, January 8, 2024", "selected"}, nil, ""},
		{"Escape", []string{"Show date picker Show date picker", "menu button", "sub Menu"}, nil, ""},
		{"Space", []string{"table", "Monday, January 8, 2024", "selected"}, nil, ""},
		{"Escape", []string{"Show date picker Show date picker", "menu button", "sub Menu"}, nil, ""},
	})
	// The time input's picker: its columns are list boxes.
	runPopupSteps(t, b, "time picker", []popupStep{
		{"Tab", []string{"Alarm", "grouping", "Hours Hours", "spin button", "9"}, []string{"Alarm", "09:30", "time field", "You are currently on a time field, inside of a main.", "To enter text in this field, type."}, ""},
		{"Space", []string{"Hours", "list", "09", "9 of 12"}, nil, ""},
		{"ArrowDown", []string{"10", "10 of 12"}, []string{"Hours Hours", "10", "stepper", "You are currently on a stepper, inside of a main.", "To begin interacting with this stepper, press Control-Option-Shift-Down Arrow."}, "input 10:30"},
		{"ArrowRight", []string{"Minutes", "list", "30", "30 of 60"}, nil, ""},
		{"End", []string{"59", "59 of 60"}, []string{"Hours Hours", "10", "stepper", "You are currently on a stepper, inside of a main.", "To begin interacting with this stepper, press Control-Option-Shift-Down Arrow."}, "input 10:59"},
		{"ArrowRight", []string{"AM slash PM", "list", "AM", "1 of 2"}, nil, ""},
		{"ArrowDown", []string{"PM", "2 of 2"}, []string{"Hours Hours", "10", "stepper", "You are currently on a stepper, inside of a main.", "To begin interacting with this stepper, press Control-Option-Shift-Down Arrow."}, "input 22:59"},
		{"Enter", []string{"Hours Hours", "spin button", "10"}, nil, "change 22:59"},
		// It opens on the column of the field that has focus.
		{"Tab", []string{"Minutes Minutes", "spin button", "59"}, []string{"Minutes Minutes", "59", "stepper", "You are currently on a stepper, inside of a main.", "To begin interacting with this stepper, press Control-Option-Shift-Down Arrow."}, ""},
		{"Space", []string{"Minutes", "list", "59", "59 of 60"}, nil, ""},
		{"Escape", []string{"Minutes Minutes", "spin button", "59"}, nil, ""},
	})
	if fe, err := Focused(b); err != nil || fe == nil || fe.NVDAPopup != nil {
		t.Errorf("Focused after the time picker closed: %+v (%v)", fe, err)
	}
}

// A colour input opens Windows' Color dialog, which NVDA alone reads: "Color",
// "dialog", then OK; Tab goes round OK, Cancel and the Red:, Green: and
// Blue: fields; Enter gives the input the colour (input, change), Escape
// leaves it. VoiceOver hears only the input's new value.
func TestE2EColorChooser(t *testing.T) {
	e2e(t)
	b := formPopupBrowser(t, "c")
	nvda, vo, results := browseStep(t, b, press("Space"))
	if want := []string{"Color", "dialog", "OK", "button"}; !slices.Equal(nvda, want) || len(vo) != 0 {
		t.Errorf("Space on the colour input: NVDA %q, VoiceOver %q, want %q, nothing", nvda, vo, want)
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
		key  string
		nvda []string
	}{
		{"Tab", []string{"Cancel", "button"}},
		{"Tab", []string{"Red:", "edit", "selected 255"}},
		{"Tab", []string{"Green:", "edit", "selected 0"}},
		{"Shift+Tab", []string{"Red:", "edit", "selected 255"}},
		{"Tab", []string{"Green:", "edit", "selected 0"}},
		{"NVDA+t", []string{"Color"}},
	} {
		if nvda, vo, _ := browseStep(t, b, press(s.key)); !slices.Equal(nvda, s.nvda) || len(vo) != 0 {
			t.Errorf("%s in the Color dialog: NVDA %q, VoiceOver %q, want %q, nothing", s.key, nvda, vo, s.nvda)
		}
	}
	if nvda, vo, _ := browseStep(t, b, typeKeys("128")); !slices.Equal(nvda, []string{"1", "selection removed", "2", "8"}) || len(vo) != 0 {
		t.Errorf("typing in Green: NVDA %q, VoiceOver %q", nvda, vo)
	}
	nvda, vo, results = browseStep(t, b, press("Enter"))
	if want := []string{"main landmark", "Paint", "color chooser", "100 percent red 0 percent green 0 percent blue", "100 percent red 50 percent green 0 percent blue"}; !slices.Equal(nvda, want) || !slices.Equal(vo, []string{"number sign ff8000"}) {
		t.Errorf("OK: NVDA %q, VoiceOver %q, want %q, the new value", nvda, vo, want)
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
	// A click opens it too; Escape leaves the colour.
	if nvda, _, _ := browseStep(t, b, click("#c")); !slices.Equal(nvda, []string{"Color", "dialog", "OK", "button"}) {
		t.Errorf("clicking the colour input: NVDA %q", nvda)
	}
	nvda, vo, _ = browseStep(t, b, press("Escape"))
	if want := []string{"main landmark", "Paint", "color chooser", "100 percent red 50 percent green 0 percent blue"}; !slices.Equal(nvda, want) || len(vo) != 0 {
		t.Errorf("Escape: NVDA %q, VoiceOver %q, want %q, nothing", nvda, vo, want)
	}
	if v, _ := b.active.Evaluate(`document.getElementById('c').value + ' ' + ev.splice(0).join(', ')`); v != "#ff8000 " {
		t.Errorf("Escape: %q", v)
	}
}
