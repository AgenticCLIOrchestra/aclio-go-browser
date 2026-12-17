package session

import (
	"reflect"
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
// expanded button").
func TestE2EVoiceOverStateChangeSaysControl(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, `<!doctype html><title>Toggles</title>
<button id="bold" aria-pressed="false">Bold</button>
<button id="dark" role="switch" aria-checked="false">Dark mode</button>
<label><input type="checkbox" id="remember"> Remember me</label>
<button id="filter" aria-expanded="false">Filter details</button>
<script>
const flip = (id, attr) => { const e = document.getElementById(id); e.addEventListener('click', () => e.setAttribute(attr, e.getAttribute(attr) === 'true' ? 'false' : 'true')); };
flip('bold', 'aria-pressed'); flip('dark', 'aria-checked'); flip('filter', 'aria-expanded');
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
	} {
		if err := StartAnnouncing(b, c.lang); err != nil {
			t.Fatal(err)
		}
		if c.id != "" {
			focus(c.id)
		}
		if _, vo, _ := browseStep(t, b, press(c.key)); !reflect.DeepEqual(vo, c.want) {
			t.Errorf("%s: VoiceOver %q, want %q", c.name, vo, c.want)
		}
	}
}
