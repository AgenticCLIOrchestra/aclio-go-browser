package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// propertyStatePage has controls whose state or value a script changes
// through a property, which changes no attribute: a checkbox a keydown
// handler toggles, a <select>, a range, a text field and a custom element in
// a shadow root whose ARIA is set through ElementInternals.
const propertyStatePage = `<!doctype html><title>Properties</title>
<p>Start</p>
<label><input type="checkbox" id="cb"> Subscribe</label>
<label for="size">Size</label><select id="size"><option>Small</option><option>Large</option></select>
<label for="vol">Volume</label><input type="range" id="vol" min="0" max="100" value="20">
<label for="q">Query</label><input id="q">
<div id="host"></div>
<script>
document.getElementById('cb').addEventListener('keydown', (e) => {
  if (e.key !== 'F2') return;
  e.preventDefault();
  e.currentTarget.checked = !e.currentTarget.checked;
});
customElements.define('x-toggle', class extends HTMLElement {
  constructor() {
    super();
    this.internals = this.attachInternals();
    this.internals.role = 'button';
    this.internals.ariaLabel = 'Details';
    this.internals.ariaExpanded = 'false';
    this.tabIndex = 0;
  }
});
document.getElementById('host').attachShadow({ mode: 'open' }).innerHTML = '<x-toggle id="toggle"></x-toggle>';
window.$toggle = () => document.getElementById('host').shadowRoot.getElementById('toggle');
</script>`

// A script changing the focused control through a property, with no event
// and no attribute: Chromium raises CHECKED_STATE_CHANGED,
// SELECTED_VALUE_CHANGED, RANGE_VALUE_CHANGED and the ARIA state changes
// from its tree whatever changed it, and NVDA speaks them for the focus
// (event_stateChange, event_valueChange), in browse and focus mode alike; a
// text field's value change it doesn't speak
// (EditableTextWithAutoSelectDetection). VoiceOver is unchanged: it hears
// none of it.
func TestE2ENVDAPropertyStateChange(t *testing.T) {
	e2e(t)
	srv := pageServer(t, propertyStatePage)
	b := openAnnouncing(t, srv, "/")
	// Loaded again with the page side installed from the start, so it sees
	// the custom element's internals made.
	if err := Navigate(b, srv.URL+"/"); err != nil {
		t.Fatal(err)
	}
	TakeAnnouncements(b)
	for _, mode := range []action.NVDAMode{action.NVDAModeBrowse, action.NVDAModeFocus} {
		focus := func(code string) {
			t.Helper()
			browseStep(t, b, js(code+".focus()"), nvdaMode(mode))
		}
		for _, c := range []struct {
			label, focus string
			act          action.Action
			nvda         []string
		}{
			{"keydown checking the checkbox", "document.getElementById('cb')", press("F2"), []string{"checked"}},
			{"keydown unchecking it", "", press("F2"), []string{"not checked"}},
			{"indeterminate set", "", js("document.getElementById('cb').indeterminate = true"), []string{"half checked"}},
			{"selectedIndex set", "document.getElementById('size')", js("document.getElementById('size').selectedIndex = 1"), []string{"Large"}},
			{"range value set", "document.getElementById('vol')", js("document.getElementById('vol').value = 70"), []string{"70"}},
			{"text field value set", "document.getElementById('q')", js("document.getElementById('q').value = 'abc'"), nil},
			{"ElementInternals ariaExpanded set", "$toggle()", js("$toggle().internals.ariaExpanded = 'true'"), []string{"expanded"}},
		} {
			if c.focus != "" {
				focus(c.focus)
			}
			nvda, vo, _ := browseStep(t, b, c.act)
			if (len(nvda) != 0 || len(c.nvda) != 0) && !reflect.DeepEqual(nvda, c.nvda) || len(vo) != 0 {
				t.Errorf("%s mode, %s: NVDA %q, VoiceOver %q; want NVDA %q, VoiceOver nothing", mode, c.label, nvda, vo, c.nvda)
			}
		}
		browseStep(t, b, js("document.getElementById('cb').indeterminate = false; document.getElementById('cb').checked = false; document.getElementById('size').selectedIndex = 0; document.getElementById('vol').value = 20; document.getElementById('q').value = ''; $toggle().internals.ariaExpanded = 'false'; document.activeElement.blur()"))
	}
}
