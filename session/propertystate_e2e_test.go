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
<form id="f1"><label><input type="checkbox" id="cb2" checked> Remember</label></form>
<label><input type="radio" name="g" id="ra" checked> A</label>
<label><input type="radio" name="g" id="rb"> B</label>
<label><input type="radio" name="h" id="rc"> C</label>
<form id="f2"><label><input type="radio" name="g" id="rd"> D</label></form>
<label><input type="checkbox" id="cb3" form="f3" checked> Outside</label>
<form id="f3"></form>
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
// (EditableTextWithAutoSelectDetection). VoiceOver hears none of it in
// the light DOM, but does for the focused element inside a shadow root
// (Chromium posts its notifications from the tree whatever changed it).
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
			{"options.selectedIndex set", "", js("document.getElementById('size').options.selectedIndex = 0"), []string{"Small"}},
			{"option selected set", "", js("document.getElementById('size').options[1].selected = true"), []string{"Large"}},
			{"select value set", "", js("document.getElementById('size').value = 'Small'"), []string{"Small"}},
			{"range value set", "document.getElementById('vol')", js("document.getElementById('vol').value = 70"), []string{"70"}},
			{"stepUp", "document.getElementById('vol')", js("document.getElementById('vol').stepUp(5)"), []string{"75"}},
			{"valueAsNumber set", "", js("document.getElementById('vol').valueAsNumber = 90"), []string{"90"}},
			{"radio of another group checked", "document.getElementById('ra')", js("document.getElementById('rc').checked = true"), nil},
			{"same-name radio in another form checked", "", js("document.getElementById('rd').checked = true"), nil},
			{"radio of the group checked", "", js("document.getElementById('rb').checked = true"), []string{"not checked"}},
			{"focused radio checked again", "", js("document.getElementById('ra').checked = true"), []string{"checked"}},
			{"checkbox unchecked", "document.getElementById('cb2')", js("document.getElementById('cb2').checked = false"), []string{"not checked"}},
			{"form reset", "", js("document.getElementById('f1').reset()"), []string{"checked"}},
			{"form-owned checkbox outside the form unchecked", "document.getElementById('cb3')", js("document.getElementById('cb3').checked = false"), []string{"not checked"}},
			{"reset of the form owning it", "", js("document.getElementById('f3').reset()"), []string{"checked"}},
			{"text field value set", "document.getElementById('q')", js("document.getElementById('q').value = 'abc'"), nil},
			{"ElementInternals ariaExpanded set", "$toggle()", js("$toggle().internals.ariaExpanded = 'true'"), []string{"expanded"}},
		} {
			if c.focus != "" {
				focus(c.focus)
			}
			// A shadow root's change in place is heard by VoiceOver too.
			var wantVO []string
			if c.label == "ElementInternals ariaExpanded set" {
				wantVO = []string{"Details", "expanded", "button"}
			}
			nvda, vo, _ := browseStep(t, b, c.act)
			if (len(nvda) != 0 || len(c.nvda) != 0) && !reflect.DeepEqual(nvda, c.nvda) || (len(vo) != 0 || len(wantVO) != 0) && !reflect.DeepEqual(vo, wantVO) {
				t.Errorf("%s mode, %s: NVDA %q, VoiceOver %q; want NVDA %q, VoiceOver %q", mode, c.label, nvda, vo, c.nvda, wantVO)
			}
		}
		browseStep(t, b, js("document.getElementById('cb').indeterminate = false; document.getElementById('cb').checked = false; document.getElementById('size').selectedIndex = 0; document.getElementById('vol').value = 20; document.getElementById('ra').checked = true; document.getElementById('rc').checked = false; document.getElementById('rd').checked = false; document.getElementById('cb2').checked = true; document.getElementById('q').value = ''; $toggle().internals.ariaExpanded = 'false'; document.activeElement.blur()"))
	}
}
