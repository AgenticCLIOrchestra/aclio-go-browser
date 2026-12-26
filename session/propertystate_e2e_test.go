package session

import (
	"slices"
	"testing"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// propertyStatePage has controls whose state or value a script changes
// through a property, which changes no attribute: a checkbox a keydown
// handler toggles, a <select>, a range, a text field, a switch, custom
// elements whose ARIA is set through ElementInternals (a disclosure in a
// shadow root, a toggle button, a tree item, a group around a button) and a
// polite live region.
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
<label><input type="checkbox" role="switch" id="sw"> Dark mode</label>
<x-aria id="bold" data-role="button" data-label="Bold" data-pressed="false"></x-aria>
<div role="tree" aria-label="Files"><x-aria id="docs" data-role="treeitem" data-label="Docs" data-expanded="false"></x-aria></div>
<x-aria id="panel" data-role="group" data-label="Panel" data-expanded="false" data-unfocusable><button id="inner">Inner</button></x-aria>
<div id="host"></div>
<div id="log" aria-live="polite"></div>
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
// x-aria takes its role, name and states from its data attributes, set
// through its ElementInternals.
customElements.define('x-aria', class extends HTMLElement {
  connectedCallback() {
    if (this.internals) return;
    this.internals = this.attachInternals();
    this.internals.role = this.dataset.role;
    this.internals.ariaLabel = this.dataset.label;
    if (this.dataset.pressed) this.internals.ariaPressed = this.dataset.pressed;
    if (this.dataset.expanded) this.internals.ariaExpanded = this.dataset.expanded;
    if (!('unfocusable' in this.dataset)) this.tabIndex = 0;
  }
});
document.getElementById('host').attachShadow({ mode: 'open' }).innerHTML = '<x-toggle id="toggle"></x-toggle>';
window.$toggle = () => document.getElementById('host').shadowRoot.getElementById('toggle');
window.$ = (id) => document.getElementById(id);
</script>`

// A script changing the focused control through a property, with no event
// and no attribute: Chromium raises CHECKED_STATE_CHANGED,
// SELECTED_VALUE_CHANGED, RANGE_VALUE_CHANGED and the ARIA state changes
// from its tree whatever changed it, and NVDA speaks them for the focus
// (event_stateChange, event_valueChange), in browse and focus mode alike; a
// text field's value change it doesn't speak
// (EditableTextWithAutoSelectDetection). VoiceOver hears them too, after
// NVDA, in the light DOM and in a shadow root: BrowserAccessibilityManagerMac
// posts its value changed, expanded and row expanded notifications with no
// focus check, so it says what it says for the same change made by an
// attribute: a toggled control's state word, name and role, an expanded
// control read again, a tree item's "row 1 expanded", a range's or
// <select>'s new value; for a text field's value, the text put in (its
// VALUE_IN_TEXT_FIELD_CHANGED edit, voScriptEdit). Nothing for a state
// Chromium posts nothing for on macOS (aria-selected, aria-disabled,
// aria-required, aria-haspopup set through ElementInternals), nor a focus
// ancestor's change; live text given with an expanded change cuts it off.
func TestE2ENVDAPropertyStateChange(t *testing.T) {
	e2e(t)
	srv := pageServer(t, propertyStatePage)
	b := openAnnouncing(t, srv, "/")
	// Loaded again with the page side installed from the start, so it sees
	// the custom elements' internals made.
	if err := Navigate(b, srv.URL+"/"); err != nil {
		t.Fatal(err)
	}
	SetVoiceOverHints(b, false)
	TakeAnnouncements(b)
	for _, mode := range []action.NVDAMode{action.NVDAModeBrowse, action.NVDAModeFocus} {
		focus := func(code string) {
			t.Helper()
			browseStep(t, b, js(code+".focus()"), nvdaMode(mode))
		}
		for _, c := range []struct {
			label, focus string
			act          action.Action
			nvda, vo     []string
			cut          []string // VoiceOver's speech cut off by live text
		}{
			{"keydown checking the checkbox", "$('cb')", press("F2"), []string{"checked"}, []string{"checked", "Subscribe", "checkbox"}, nil},
			{"keydown unchecking it", "", press("F2"), []string{"not checked"}, []string{"unchecked", "Subscribe", "checkbox"}, nil},
			{"indeterminate set", "", js("$('cb').indeterminate = true"), []string{"half checked"}, []string{"mixed", "Subscribe", "checkbox"}, nil},
			{"selectedIndex set", "$('size')", js("$('size').selectedIndex = 1"), []string{"Large"}, []string{"Large"}, nil},
			{"options.selectedIndex set", "", js("$('size').options.selectedIndex = 0"), []string{"Small"}, []string{"Small"}, nil},
			{"option selected set", "", js("$('size').options[1].selected = true"), []string{"Large"}, []string{"Large"}, nil},
			{"select value set", "", js("$('size').value = 'Small'"), []string{"Small"}, []string{"Small"}, nil},
			{"range value set", "$('vol')", js("$('vol').value = 70"), []string{"70"}, []string{"70"}, nil},
			{"stepUp", "$('vol')", js("$('vol').stepUp(5)"), []string{"75"}, []string{"75"}, nil},
			{"valueAsNumber set", "", js("$('vol').valueAsNumber = 90"), []string{"90"}, []string{"90"}, nil},
			{"radio of another group checked", "$('ra')", js("$('rc').checked = true"), nil, nil, nil},
			{"same-name radio in another form checked", "", js("$('rd').checked = true"), nil, nil, nil},
			{"radio of the group checked", "", js("$('rb').checked = true"), []string{"not checked"}, []string{"unselected", "A", "radio button"}, nil},
			{"focused radio checked again", "", js("$('ra').checked = true"), []string{"checked"}, []string{"selected", "A", "radio button"}, nil},
			{"checkbox unchecked", "$('cb2')", js("$('cb2').checked = false"), []string{"not checked"}, []string{"unchecked", "Remember", "checkbox"}, nil},
			{"form reset", "", js("$('f1').reset()"), []string{"checked"}, []string{"checked", "Remember", "checkbox"}, nil},
			{"form-owned checkbox outside the form unchecked", "$('cb3')", js("$('cb3').checked = false"), []string{"not checked"}, []string{"unchecked", "Outside", "checkbox"}, nil},
			{"reset of the form owning it", "", js("$('f3').reset()"), []string{"checked"}, []string{"checked", "Outside", "checkbox"}, nil},
			{"text field value set", "$('q')", js("$('q').value = 'abc'"), nil, []string{"abc"}, nil}, // VoiceOver: the text put in (voScriptEdit)
			{"switch checked", "$('sw')", js("$('sw').checked = true"), []string{"on"}, []string{"on", "Dark mode", "switch"}, nil},
			{"ElementInternals ariaExpanded set", "$toggle()", js("$toggle().internals.ariaExpanded = 'true'"), []string{"expanded"}, []string{"Details", "expanded", "button"}, nil},
			{"ElementInternals ariaExpanded cleared with live text", "", js("$toggle().internals.ariaExpanded = 'false'; $('log').textContent = 'Closed'"), []string{"Closed", "collapsed"}, []string{"Closed"}, []string{"Details", "collapsed", "button"}},
			{"ElementInternals ariaSelected set", "", js("$toggle().internals.ariaSelected = 'true'"), nil, nil, nil},
			{"ElementInternals ariaDisabled set", "", js("$toggle().internals.ariaDisabled = 'true'"), []string{"unavailable"}, nil, nil},
			{"ElementInternals ariaRequired set", "", js("$toggle().internals.ariaRequired = 'true'"), nil, nil, nil},
			{"ElementInternals ariaHasPopup set", "", js("$toggle().internals.ariaHasPopup = 'menu'"), []string{"sub Menu"}, nil, nil},
			{"ElementInternals ariaPressed set", "$('bold')", js("$('bold').internals.ariaPressed = 'true'"), []string{"pressed"}, []string{"selected", "Bold", "toggle button"}, nil},
			{"ElementInternals ariaExpanded on a tree item", "$('docs')", js("$('docs').internals.ariaExpanded = 'true'"), []string{"expanded"}, []string{"row 1 expanded"}, nil},
			{"a focus ancestor's ariaExpanded set", "$('inner')", js("$('panel').internals.ariaExpanded = 'true'"), nil, nil, nil},
		} {
			if c.focus != "" {
				focus(c.focus)
			}
			do(t, b, c.act)
			time.Sleep(200 * time.Millisecond)
			said := TakeAnnouncements(b)
			nvda, vo, cut := preset.NVDASaid(said), []string{}, []string{}
			for _, it := range said {
				if it.VoiceOver {
					if it.VoiceOverCutOff {
						cut = append(cut, it.Text)
					} else {
						vo = append(vo, it.Text)
					}
				}
			}
			if !slices.Equal(nvda, c.nvda) || !slices.Equal(vo, c.vo) || !slices.Equal(cut, c.cut) {
				t.Errorf("%s mode, %s: NVDA %q, VoiceOver %q, cut off %q; want NVDA %q, VoiceOver %q, cut off %q", mode, c.label, nvda, vo, cut, c.nvda, c.vo, c.cut)
			}
		}
		browseStep(t, b, js("$('cb').indeterminate = false; $('cb').checked = false; $('size').selectedIndex = 0; $('vol').value = 20; $('ra').checked = true; $('rc').checked = false; $('rd').checked = false; $('cb2').checked = true; $('q').value = ''; $('sw').checked = false; const i = $toggle().internals; i.ariaExpanded = 'false'; i.ariaSelected = null; i.ariaDisabled = null; i.ariaRequired = null; i.ariaHasPopup = null; $('bold').internals.ariaPressed = 'false'; $('docs').internals.ariaExpanded = 'false'; $('panel').internals.ariaExpanded = 'false'; $('log').textContent = ''; document.activeElement.blur()"))
	}
}

// A script's change that sets no attribute to the item under the VoiceOver
// cursor that isn't focused is heard as a change under the cursor
// (voCursorChange), as Chromium posts it for any element: an ElementInternals
// ariaChecked, "checked", "Agree", "checkbox"; its ariaExpanded, the item
// read again; an unnotified ariaDisabled, nothing. NVDA hears none of it.
func TestE2EVoiceOverPropertyCursorChange(t *testing.T) {
	e2e(t)
	srv := pageServer(t, `<!doctype html><title>Cursor</title>
<h1>Tasks</h1>
<x-aria id="c" data-role="checkbox" data-label="Agree" data-checked="false"></x-aria>
<x-aria id="x" data-role="button" data-label="More" data-expanded="false"></x-aria>
<form id="f"><input type="radio" name="g" id="ra" checked aria-label="A"><input type="radio" name="g" id="rb" aria-label="B"></form>
<form id="f2"><input type="text" id="q" aria-label="Query"></form>
<script>
customElements.define('x-aria', class extends HTMLElement {
  connectedCallback() {
    if (this.internals) return;
    this.internals = this.attachInternals();
    this.internals.role = this.dataset.role;
    this.internals.ariaLabel = this.dataset.label;
    if (this.dataset.checked) this.internals.ariaChecked = this.dataset.checked;
    if (this.dataset.expanded) this.internals.ariaExpanded = this.dataset.expanded;
  }
});
window.$ = (id) => document.getElementById(id);
</script>`)
	b := openAnnouncing(t, srv, "/")
	if err := Navigate(b, srv.URL+"/"); err != nil {
		t.Fatal(err)
	}
	SetVoiceOverHints(b, false)
	TakeAnnouncements(b)
	step := func(name string, wantVO []string, as ...action.Action) {
		t.Helper()
		nvda, vo, _ := browseStep(t, b, as...)
		if !sameSpeech(vo, wantVO) || len(nvda) != 0 {
			t.Errorf("%s: VoiceOver %q, NVDA %q; want VoiceOver %q, NVDA nothing", name, vo, nvda, wantVO)
		}
	}
	browseStep(t, b, press("VO+Shift+Home"), press("VO+ArrowRight")) // Tasks, then the checkbox
	step("ariaChecked set", []string{"checked", "Agree", "checkbox"}, js("$('c').internals.ariaChecked = 'true'"))
	step("ariaDisabled set", nil, js("$('c').internals.ariaDisabled = 'true'"))
	browseStep(t, b, press("VO+ArrowRight"))
	step("ariaExpanded set", []string{"More", "expanded", "button"}, js("$('x').internals.ariaExpanded = 'true'"))
	step("the checkbox, not under the cursor, changed", nil, js("$('c').internals.ariaChecked = 'false'"))
	// Radio A takes the focus too; blurred with cursor tracking off (on, the
	// cursor would follow focus to the web area, focusLostVO), the cursor
	// alone holds it, so the speech comes from the setter hooks' cursor path
	// (sameGroup, reset).
	blur := []action.Action{press("VO+Shift+Fn+F3"), js("document.activeElement.blur()"), press("VO+Shift+Fn+F3")}
	browseStep(t, b, append([]action.Action{press("VO+ArrowRight"), press("VO+ArrowRight")}, blur...)...) // the form, then radio A
	step("another radio of the group checked", []string{"unselected", "A", "radio button"}, js("$('rb').checked = true"))
	step("form reset checks the radio again", []string{"selected", "A", "radio button"}, js("$('f').reset()"))
	browseStep(t, b, append([]action.Action{press("VO+ArrowRight"), press("VO+ArrowRight"), press("VO+ArrowRight"), press("VO+ArrowRight")}, blur...)...) // radio B, form, text field
	step("text field's form reset", nil, js("$('q').value = 'abc'; $('f2').reset()"))
}

// TestE2EVoiceOverComboGroupingRequired: a <div role=combobox> wrapping an
// input is Chromium's kComboBoxGrouping, in SupportsRequired but not IsControl,
// so VoiceOver says "required" and no "invalid data" for it. CDP gives it the
// plain role "combobox", so the session tells it by not being focusable.
func TestE2EVoiceOverComboGroupingRequired(t *testing.T) {
	e2e(t)
	srv := pageServer(t, `<!doctype html><title>Combo</title>
<h1>Tasks</h1>
<div role="combobox" aria-label="City" aria-required="true" aria-invalid="true" aria-expanded="false"><input aria-label="City text"></div>
<div role="combobox" aria-label="Town" aria-required="true" aria-invalid="true" aria-disabled="true" aria-expanded="false"><input aria-label="Town text"></div>
<label>Size <select disabled required aria-invalid="true"><option value="">Pick</option></select></label>
<button role="combobox" disabled aria-required="true" aria-invalid="true" aria-expanded="false">B</button>`)
	b := openAnnouncing(t, srv, "/")
	if err := Navigate(b, srv.URL+"/"); err != nil {
		t.Fatal(err)
	}
	SetVoiceOverHints(b, false)
	TakeAnnouncements(b)
	_, vo, _ := browseStep(t, b, press("VO+Shift+Home"), press("VO+ArrowRight"))
	if !slices.Contains(vo, "required") || slices.Contains(vo, "invalid data") {
		t.Errorf("VoiceOver %q, want required and no invalid data", vo)
	}
	// An aria-disabled wrapper is still a wrapper: required, no invalid data.
	_, vo, _ = browseStep(t, b, press("VO+ArrowRight"), press("VO+ArrowRight"))
	if !slices.Contains(vo, "Town") || !slices.Contains(vo, "required") || slices.Contains(vo, "invalid data") {
		t.Errorf("VoiceOver on the disabled wrapper %q, want Town, required and no invalid data", vo)
	}
	// A natively disabled <select> and <button role=combobox> are controls
	// without required: invalid data, no required.
	for _, name := range []string{"Pick", "B"} {
		vo = nil
		for i := 0; i < 4 && !slices.Contains(vo, name); i++ {
			_, vo, _ = browseStep(t, b, press("VO+ArrowRight"))
		}
		if !slices.Contains(vo, name) || !slices.Contains(vo, "invalid data") || slices.Contains(vo, "required") {
			t.Errorf("VoiceOver on %s %q, want invalid data and no required", name, vo)
		}
	}
}
