package session

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// The focused control's checked, pressed or expanded state changing says the
// control again, as real VoiceOver (macOS 27.2.1) with Chrome does: Space on
// a toggle button, switch or checkbox the new state word, then its name and
// role ("selected Bold toggle button"; released, "Bold toggle button"), in
// the system's language ("ticked Remember me tick box" in British English);
// Enter on a disclosure button the button as on focus ("Filter details
// expanded button"). A checkbox going to or from "mixed", a radio button
// and a menu item checkbox get the same notification from Chromium and say
// the same, without their position (inferred, not recorded).
func TestE2EVoiceOverStateChangeSaysControl(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, `<!doctype html><title>Toggles</title>
<button id="bold" aria-pressed="false">Bold</button>
<button id="dark" role="switch" aria-checked="false">Dark mode</button>
<label><input type="checkbox" id="remember"> Remember me</label>
<button id="filter" aria-expanded="false">Filter details</button>
<div id="all" role="checkbox" tabindex="0" aria-checked="false">Select all</div>
<fieldset><legend>Shipping</legend>
<label><input type="radio" name="ship"> Standard</label>
<label><input type="radio" name="ship" id="express"> Express</label>
<label><input type="radio" name="ship"> Overnight</label>
</fieldset>
<div role="radiogroup" aria-label="Size">
<div role="radio" id="small" tabindex="0" aria-checked="true">Small</div>
<div role="radio" tabindex="-1" aria-checked="false">Large</div>
</div>
<div role="menu" aria-label="View">
<div role="menuitemcheckbox" id="grid" tabindex="-1" aria-checked="false">Show grid</div>
<div role="menuitemcheckbox" tabindex="-1" aria-checked="false">Show rulers</div>
</div>
<script>
const flip = (id, attr) => { const e = document.getElementById(id); e.addEventListener('click', () => e.setAttribute(attr, e.getAttribute(attr) === 'true' ? 'false' : 'true')); };
flip('bold', 'aria-pressed'); flip('dark', 'aria-checked'); flip('filter', 'aria-expanded');
const grid = document.getElementById('grid');
grid.addEventListener('keydown', ev => { if (ev.key === ' ') { ev.preventDefault(); grid.setAttribute('aria-checked', grid.getAttribute('aria-checked') === 'true' ? 'false' : 'true'); } });
</script>`), "/")
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	focus := func(id string) {
		t.Helper()
		browseStep(t, b, js(`document.getElementById('`+id+`').focus()`))
	}
	for _, c := range []struct {
		name, id, key string
		lang          preset.Language
		want          []string
	}{
		{"pressed", "bold", "Space", "", []string{"selected", "Bold", "toggle button"}},
		{"released", "", "Space", "", []string{"Bold", "toggle button"}},
		{"switch on", "dark", "Space", "", []string{"on", "Dark mode", "switch"}},
		{"switch off", "", "Space", "", []string{"off", "Dark mode", "switch"}},
		{"checked", "remember", "Space", "", []string{"checked", "Remember me", "checkbox"}},
		{"unchecked", "", "Space", "", []string{"unchecked", "Remember me", "checkbox"}},
		{"ticked", "", "Space", preset.LanguageEnGB, []string{"ticked", "Remember me", "tick box"}},
		{"unticked", "", "Space", preset.LanguageEnGB, []string{"unticked", "Remember me", "tick box"}},
		{"expanded", "filter", "Enter", "", []string{"Filter details", "expanded", "button"}},
		{"collapsed", "", "Enter", "", []string{"Filter details", "collapsed", "button"}},
		// A key that isn't a key is a script run with focus where it is.
		{"mixed", "all", "js:document.getElementById('all').setAttribute('aria-checked', 'mixed')", "", []string{"mixed", "Select all", "checkbox"}},
		{"from mixed", "", "js:document.getElementById('all').setAttribute('aria-checked', 'true')", "", []string{"checked", "Select all", "checkbox"}},
		{"radio", "express", "Space", "", []string{"selected", "Express", "radio button"}},
		{"radio unchecked by a script", "small", "js:document.getElementById('small').setAttribute('aria-checked', 'false')", "", []string{"unselected", "Small", "radio button"}},
		{"menu item checkbox", "grid", "Space", "", []string{"checked", "Show grid", "menu item"}},
		{"menu item checkbox unchecked", "", "Space", "", []string{"unchecked", "Show grid", "menu item"}},
	} {
		if err := StartAnnouncing(b, c.lang); err != nil {
			t.Fatal(err)
		}
		if c.id != "" {
			focus(c.id)
		}
		step := press(c.key)
		if code, ok := strings.CutPrefix(c.key, "js:"); ok {
			step = js(code)
		}
		if _, vo, _ := browseStep(t, b, step); !reflect.DeepEqual(vo, c.want) {
			t.Errorf("%s: VoiceOver %q, want %q", c.name, vo, c.want)
		}
	}
}

// Case 41: Tab onto a toggle button with aria-expanded says no "collapsed",
// as real VoiceOver with Chrome doesn't (macOS 26.7.3 and 27.2.1): Chromium
// exposes a toggle button as a check box. A plain button with aria-expanded
// keeps it.
func TestE2EVoiceOverToggleButtonExpanded(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, `<!doctype html><title>Period</title>
<button id="start">Start</button>
<div role="group" aria-label="Custom period type"><button aria-pressed="false" aria-haspopup="dialog" aria-expanded="false">Static period</button> <button aria-pressed="false" aria-haspopup="dialog" aria-expanded="false">Relative period</button></div>
<button aria-expanded="false">Filter details</button>`), "/")
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	browseStep(t, b, js(`document.getElementById('start').focus()`))
	for _, want := range [][]string{
		{"Static period", "toggle button", "Custom period type", "group"},
		{"Relative period", "toggle button"},
		{"Filter details", "collapsed", "button"},
	} {
		// The hints follow (VoiceOverHint).
		if _, vo, _ := browseStep(t, b, press("Tab")); len(vo) < len(want) || !reflect.DeepEqual(vo[:len(want)], want) || slices.Contains(vo, "collapsed") != (want[1] == "collapsed") {
			t.Errorf("Tab: VoiceOver %q, want it to start %q", vo, want)
		}
	}
}
