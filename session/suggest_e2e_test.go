package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// A field's suggestions opening and closing: Chromium changes the combo
// box's expanded state, which NVDA, the combo box being focused, speaks
// (stateChange), after the typed character or, on Backspace, the character
// deleted (its script speaks that before the queued events run). NVDA's
// suggestion sounds play only for UIA's controllerFor event, never over
// IA2 in a browser, so there are none.
func TestE2ESuggestions(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Suggest</title>
<label for="c">City</label><input id="c" role="combobox" aria-expanded="false" aria-autocomplete="list" aria-controls="l">
<ul id="l" role="listbox" hidden><li role="option">Paris</li><li role="option">Prague</li></ul>
<label for="k">Country</label><input id="k" role="combobox" aria-expanded="false" aria-autocomplete="inline">
<script>
const c = document.getElementById('c'), l = document.getElementById('l');
c.addEventListener('input', () => { const on = c.value !== ''; l.hidden = !on; c.setAttribute('aria-expanded', on); });
// An inline autocomplete: the rest of the first match typed in, selected.
const k = document.getElementById('k'), names = ['Canada', 'Chile'];
k.addEventListener('input', (e) => {
  if (e.inputType !== 'insertText') return;
  const typed = k.value.slice(0, k.selectionStart);
  const m = names.find((n) => n.length > typed.length && n.toLowerCase().startsWith(typed.toLowerCase()));
  if (!m) return;
  k.value = typed + m.slice(typed.length);
  k.setSelectionRange(typed.length, k.value.length);
});
</script>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Tab"))
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"p", []string{"p", "expanded"}},
		{"Backspace", []string{"p", "collapsed"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("%s: NVDA %q, want %q", s.key, nvda, s.want)
		}
	}
	// An inline autocomplete selecting its completion: NVDA's auto select
	// detection speaks the whole new selection, the text having changed
	// (generalize), after the typed character; typed on, the selection that
	// shrank "… selected instead"; Backspace, the character before the caret
	// (the selection's end), then "selection removed".
	browseStep(t, b, press("Tab"))
	for _, s := range []struct {
		label string
		do    action.Action
		want  []string
	}{
		{"C", typeText("#k", "C"), []string{"(higher pitch)", "C", "anada selected"}},
		{"a", press("a"), []string{"a", "nada selected instead"}},
		{"n", press("n"), []string{"n", "ada selected instead"}},
		{"Backspace", press("Backspace"), []string{"a", "selection removed"}},
		{"ArrowLeft", press("ArrowLeft"), []string{"n"}},
		{"Shift+End", press("Shift+End"), []string{"n selected"}},
	} {
		if nvda, _, _ := browseStep(t, b, s.do); !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("inline %s: NVDA %q, want %q", s.label, nvda, s.want)
		}
	}
	if v, _ := b.active.Evaluate(`() => document.getElementById('k').value`); v != "Can" {
		t.Errorf("value %q, want Can", v)
	}
}

// An editable combo box whose list box popup, after it, is driven by
// aria-activedescendant (ARIA 1.2's pattern), in focus mode: the combo box
// says "editable" (Chromium's IA2_STATE_EDITABLE, which NVDA keeps on a
// focusable combo box); each option made active is NVDA's focus (Chromium's
// GetFocus), the list box entered with the first, the caret's line left
// unread (its caret script yields to the focus event); Enter removing the
// active descendant puts the focus back on the combo box, read whole. In a
// combo box with no popup, an arrow still reads the line.
func TestE2EActiveDescendantComboBox(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Combo</title>
<label for="c">Country</label><input id="c" role="combobox" aria-expanded="false" aria-autocomplete="list" aria-controls="lb">
<ul id="lb" role="listbox" aria-label="Countries" hidden></ul>
<label for="k">Town</label><input id="k" role="combobox" aria-expanded="false" aria-autocomplete="list" value="Oslo">
<main><label for="r">Region</label><input id="r" role="combobox" aria-expanded="false" aria-autocomplete="list" aria-controls="rl"></main>
<ul id="rl" role="listbox" aria-label="Regions" hidden><li role="option" id="r0">Alberta</li><li role="option" id="r1">Ontario</li></ul>
<script>
const c = document.getElementById('c'), lb = document.getElementById('lb');
const names = ['Canada', 'Chile', 'China', 'Colombia', 'Peru'];
let i = -1;
const close = () => { lb.hidden = true; c.setAttribute('aria-expanded', 'false'); c.removeAttribute('aria-activedescendant'); i = -1; };
c.addEventListener('input', () => {
  const m = names.filter((n) => c.value && n.toLowerCase().startsWith(c.value.toLowerCase()));
  lb.innerHTML = m.map((n, j) => '<li role="option" id="o' + j + '">' + n + '</li>').join('');
  i = -1;
  c.removeAttribute('aria-activedescendant');
  lb.hidden = m.length === 0;
  c.setAttribute('aria-expanded', m.length > 0);
});
c.addEventListener('keydown', (e) => {
  const opts = lb.querySelectorAll('[role=option]');
  if (e.key === 'ArrowDown' && !lb.hidden && i < opts.length - 1) {
    i++;
    c.setAttribute('aria-activedescendant', opts[i].id);
    e.preventDefault();
  } else if (e.key === 'Enter' && i >= 0) {
    c.value = opts[i].textContent;
    close();
    e.preventDefault();
  }
});
const r = document.getElementById('r'), rl = document.getElementById('rl');
r.addEventListener('keydown', (e) => {
  if (e.key === 'ArrowDown') { rl.hidden = false; r.setAttribute('aria-expanded', 'true'); r.setAttribute('aria-activedescendant', 'r0'); e.preventDefault(); }
  else if (e.key === 'Enter') { rl.hidden = true; r.setAttribute('aria-expanded', 'false'); e.preventDefault(); }
});
</script>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	nvda, _, _ := browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Tab"))
	// Tab switches to focus mode itself, so its sound comes after the focus speech.
	if len(nvda) == 0 || nvda[len(nvda)-1] != "(sound: focus mode)" {
		t.Fatalf("Tab: NVDA %q, want the focus mode sound last", nvda)
	}
	got := nvda[:len(nvda)-1]
	if want := []string{"Country", "combo box", "collapsed", "has auto complete", "editable", "blank"}; len(got) < len(want) || !reflect.DeepEqual(got[len(got)-len(want):], want) {
		t.Errorf("Tab: NVDA %q, want it to end %q then the focus mode sound", nvda, want)
	}
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"c", []string{"c", "expanded"}},
		{"ArrowDown", []string{"Countries", "list", "Canada", "1 of 4"}},
		{"ArrowDown", []string{"Chile", "2 of 4"}},
		{"Enter", []string{"Country", "combo box", "collapsed", "has auto complete", "editable", "Chile"}},
		// Tab selects the text; End takes the caret off it.
		{"Tab", []string{"Town", "combo box", "collapsed", "has auto complete", "editable", "selected Oslo"}},
		{"End", []string{"blank", "Oslo unselected"}},
		{"ArrowUp", []string{"Oslo"}},
		// The list box hidden with aria-activedescendant left set: the focus is
		// back on the combo box all the same, read whole, its landmark entered.
		{"Tab", []string{"main landmark", "Region", "combo box", "collapsed", "has auto complete", "editable", "blank"}},
		{"ArrowDown", []string{"expanded", "Regions", "list", "Alberta", "1 of 2"}},
		{"Enter", []string{"main landmark", "Region", "combo box", "collapsed", "has auto complete", "editable", "blank"}},
		// Shown again with the attribute still on the same option: a new focus.
		{"ArrowDown", []string{"expanded", "Regions", "list", "Alberta", "1 of 2"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("%s: NVDA %q, want %q", s.key, nvda, s.want)
		}
	}
}
