package session

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// datalistPage has an <input list> between two buttons; the field logs the
// keys and events the page gets into window.dlEvents.
const datalistPage = `<!doctype html>
<title>Datalist</title>
<button id="before">Before</button>
<label for="f">Fruit</label>
<input id="f" list="fruits">
<datalist id="fruits">
<option value="Apple">
<option value="Apricot">
<option value="Banana" label="Yellow">
<option value="Cherry" disabled>
<option value="Blackberry">
</datalist>
<button id="after">After</button>
<script>
window.dlEvents = [];
const f = document.getElementById('f');
for (const t of ['keydown', 'keyup']) f.addEventListener(t, (e) => dlEvents.push(t + ' ' + (e.key || '-')));
for (const t of ['input', 'change']) f.addEventListener(t, () => dlEvents.push(t + ' ' + f.value));
</script>`

// Chrome's datalist suggestion popup (datalist.go): Arrow Down opens it on
// its first suggestion, NVDA hearing focus enter the list and each
// suggestion selected, its name and position; Enter fills the field, the
// page getting the value, and NVDA hears focus back on the field; Escape
// closes it; Tab chooses and moves on. VoiceOver hears none of the popup.
func TestE2EDatalistSuggestions(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, datalistPage), "/")
	browseStep(t, b, js(`document.getElementById('before').focus()`))
	events := func() []string {
		v, err := b.active.Evaluate(`() => dlEvents.splice(0)`)
		if err != nil {
			t.Fatal(err)
		}
		out := []string{}
		for _, e := range v.([]any) {
			out = append(out, e.(string))
		}
		return out
	}
	rows := func() []string {
		v, err := b.active.Evaluate(`() => { const s = window[Symbol.for('aclio.datalist')].state(); return s ? JSON.stringify(s.rows) : '[]'; }`)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		if err := json.Unmarshal([]byte(v.(string)), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	none := []string{}
	for _, s := range []struct {
		label  string
		do     []action.Action
		nvda   []string
		vo     []string // nil: not checked
		events []string
	}{
		{"Tab onto the field", []action.Action{press("Tab")}, []string{"Fruit", "combo box", "has auto complete", "blank"}, nil, []string{"keyup Tab"}},
		// The key reaches the page, then the popup opens on its first
		// suggestion; the caret line isn't read (a focus event pending).
		{"ArrowDown opens", []action.Action{press("ArrowDown")}, []string{"list", "Apple", "1 of 4"}, none, []string{"keydown ArrowDown", "keyup ArrowDown"}},
		{"ArrowDown", []action.Action{press("ArrowDown")}, []string{"Apricot", "2 of 4"}, none, none},
		// A row is its value, then its label.
		{"ArrowDown", []action.Action{press("ArrowDown")}, []string{"Banana Yellow", "3 of 4"}, none, none},
		{"ArrowUp", []action.Action{press("ArrowUp")}, []string{"Apricot", "2 of 4"}, none, none},
		// Wrapping, past the disabled option.
		{"ArrowUp", []action.Action{press("ArrowUp")}, []string{"Apple", "1 of 4"}, none, none},
		{"ArrowUp wraps", []action.Action{press("ArrowUp")}, []string{"Blackberry", "4 of 4"}, none, none},
		{"ArrowDown wraps", []action.Action{press("ArrowDown")}, []string{"Apple", "1 of 4"}, none, none},
		{"ArrowDown", []action.Action{press("ArrowDown")}, []string{"Apricot", "2 of 4"}, none, none},
		// Enter fills the field as Chrome's autofill agent does; NVDA's
		// focus comes back to it.
		{"Enter", []action.Action{press("Enter")}, []string{"Fruit", "combo box", "has auto complete", "Apricot"}, []string{"Apricot"}, []string{"keydown -", "input Apricot", "change Apricot", "keyup -"}},
		// Typing opens it with nothing selected: nothing heard.
		{"select all, type b", []action.Action{press("Control+a"), press("b")}, []string{"Apricot selected", "b", "selection removed"}, nil, []string{"keydown Control", "keydown a", "keyup a", "keyup Control", "keydown b", "input b", "keyup b"}},
		{"ArrowDown selects", []action.Action{press("ArrowDown")}, []string{"list", "Banana Yellow", "1 of 2"}, none, none},
		{"Escape", []action.Action{press("Escape")}, []string{"Fruit", "combo box", "has auto complete", "b"}, none, none},
		{"ArrowDown reopens", []action.Action{press("ArrowDown")}, []string{"list", "Banana Yellow", "1 of 2"}, none, []string{"keydown ArrowDown", "keyup ArrowDown"}},
		{"PageDown", []action.Action{press("PageDown")}, []string{"Blackberry", "2 of 2"}, none, none},
		// Tab chooses and moves on (focus events coalescing, NVDA hears
		// the next element alone); leaving fires no second change.
		{"Tab", []action.Action{press("Tab")}, []string{"After", "button"}, nil, []string{"keydown -", "input Blackberry", "change Blackberry", "keyup -", "keydown Tab"}},
	} {
		nvda, vo, _ := browseStep(t, b, s.do...)
		if !reflect.DeepEqual(nvda, s.nvda) {
			t.Errorf("%s: NVDA %q, want %q", s.label, nvda, s.nvda)
		}
		if s.vo != nil && !reflect.DeepEqual(append([]string{}, vo...), s.vo) {
			t.Errorf("%s: VoiceOver %q, want %q", s.label, vo, s.vo)
		}
		if ev := events(); !reflect.DeepEqual(ev, s.events) {
			t.Errorf("%s: page got %q, want %q", s.label, ev, s.events)
		}
	}
	if v, _ := b.active.Evaluate(`() => f.value`); v != "Blackberry" {
		t.Errorf("value %q, want Blackberry", v)
	}

	// Chrome's filter: each word typed, in the value or the label.
	browseStep(t, b, press("Shift+Tab"), press("Control+a"), press("Backspace"))
	for _, s := range []struct {
		text string
		want []string
	}{
		{"yel", []string{"Banana Yellow"}},
		{"ap", []string{"Apple", "Apricot"}},
		{"berry black", []string{"Blackberry"}},
		{"che", []string{}}, // the disabled option
	} {
		browseStep(t, b, press("Control+a"), typeText("#f", s.text))
		if got := rows(); !reflect.DeepEqual(append([]string{}, got...), s.want) {
			t.Errorf("typed %q: rows %q, want %q", s.text, got, s.want)
		}
	}
	// A page cancelling Arrow Down keeps it closed.
	browseStep(t, b, js(`f.value = ''; f.addEventListener('keydown', (e) => e.preventDefault())`))
	if nvda, _, _ := browseStep(t, b, press("ArrowDown")); len(nvda) != 0 && nvda[0] == "list" {
		t.Errorf("cancelled ArrowDown: NVDA %q", nvda)
	}
	if got := rows(); len(got) != 0 {
		t.Errorf("cancelled ArrowDown opened %q", got)
	}
}
