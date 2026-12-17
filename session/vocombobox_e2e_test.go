package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

// An editable combo box driven by aria-activedescendant (the ARIA 1.2
// pattern), as real VoiceOver with Chrome reads it (macOS 26.7.3, Chrome
// 158): Chromium posts its active descendant as a selected-children change
// on the combo box, not a focus change, so an option says its name and
// position, no "selected"; Enter taking the active descendant away reads
// the combo box again, value first, before "collapsed" and the value's
// echo; expanding says the popup it controls before the typed character's
// echo. A list box's own active descendant still says "selected".
func TestE2EVoiceOverEditableComboBox(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Combo</title>
<label for="c">Country</label>
<input id="c" role="combobox" aria-autocomplete="list" aria-expanded="false" aria-controls="lb">
<ul id="lb" role="listbox" aria-label="Countries" hidden></ul>
<ul id="fruit" role="listbox" aria-label="Fruit" tabindex="0">
<li id="f1" role="option" aria-selected="false">Apple</li><li id="f2" role="option" aria-selected="false">Banana</li>
</ul>
<script>
const names = ['Canada', 'Chile', 'China', 'Colombia', 'France', 'Germany'];
const c = document.getElementById('c'), lb = document.getElementById('lb');
let active = -1;
function show() {
  const q = c.value.toLowerCase();
  const items = q ? names.filter((n) => n.toLowerCase().startsWith(q)) : [];
  lb.innerHTML = items.map((n, i) => '<li role="option" id="o' + i + '" aria-selected="false">' + n + '</li>').join('');
  lb.hidden = items.length === 0;
  c.setAttribute('aria-expanded', items.length > 0);
  active = -1;
  c.removeAttribute('aria-activedescendant');
}
c.addEventListener('input', show);
c.addEventListener('keydown', (e) => {
  const opts = lb.querySelectorAll('[role=option]');
  if (e.key === 'ArrowDown' && opts.length) {
    e.preventDefault();
    if (active >= 0) opts[active].setAttribute('aria-selected', 'false');
    active = Math.min(active + 1, opts.length - 1);
    opts[active].setAttribute('aria-selected', 'true');
    c.setAttribute('aria-activedescendant', opts[active].id);
  } else if (e.key === 'Enter' && active >= 0) {
    e.preventDefault();
    c.value = opts[active].textContent;
    c.removeAttribute('aria-activedescendant');
    lb.hidden = true;
    lb.innerHTML = '';
    active = -1;
    c.setAttribute('aria-expanded', 'false');
  }
});
const fruit = document.getElementById('fruit');
let fa = -1;
fruit.addEventListener('keydown', (e) => {
  const opts = fruit.querySelectorAll('[role=option]');
  if (e.key !== 'ArrowDown') return;
  e.preventDefault();
  if (fa >= 0) opts[fa].setAttribute('aria-selected', 'false');
  fa = Math.min(fa + 1, opts.length - 1);
  opts[fa].setAttribute('aria-selected', 'true');
  fruit.setAttribute('aria-activedescendant', opts[fa].id);
});
</script>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, press("Tab"))
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"c", []string{"expanded", "list box", "Countries", "4 items", "c"}},
		{"ArrowDown", []string{"Canada", "1 of 4"}},
		{"ArrowDown", []string{"Chile", "2 of 4"}},
		{"Enter", []string{"Chile", "Country", "list box pop-up", "collapsed", "combo box", "collapsed", "Chile"}},
	} {
		if _, vo, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(vo, s.want) {
			t.Errorf("%s: VoiceOver %q, want %q", s.key, vo, s.want)
		}
	}
	// A list box's own active descendant is a focus change: "selected" stays.
	browseStep(t, b, press("Tab"))
	if _, vo, _ := browseStep(t, b, press("ArrowDown")); !reflect.DeepEqual(vo, []string{"Apple", "selected", "1 of 2"}) {
		t.Errorf("list box ArrowDown: VoiceOver %q, want %q", vo, []string{"Apple", "selected", "1 of 2"})
	}
}
