package session

import (
	"reflect"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

const menuStartPage = `<!doctype html><html lang="en"><head><title>Menus</title>
<style>.closed { display: none }</style></head><body>
<button id="trigger">Actions</button>
<div id="menu" role="menu" aria-label="Actions" style="visibility:hidden">
<div role="menuitem" tabindex="-1" id="edit">Edit</div><div role="menuitem" tabindex="-1">Delete</div>
</div>
<button id="other">Other</button>
<div id="kinds"></div>
</body></html>`

// menuActive is the id of the page's focused element.
func menuActive(t *testing.T, b *Browser) string {
	t.Helper()
	v, err := b.active.Evaluate(`() => document.activeElement.id`)
	if err != nil {
		t.Fatal(err)
	}
	s, _ := v.(string)
	return s
}

// A role="menu" shown while focus stays on the button that showed it takes
// NVDA's focus (Chromium's menu-popup-start, NVDA's menuStart:
// processFocusNVDAEvent(menu, force=True)): NVDA says "Actions menu" and, in
// browse mode, switches to focus mode with its sound; NVDA+Tab reads the
// menu. document.activeElement stays the button, and VoiceOver hears
// nothing. Hiding the menu again (menuEnd) brings the button back (_fakeFocus,
// 50 ms later), browse mode switching back; with NVDA's focus on the button
// already it says nothing. Every way of hiding an element that Chrome keeps
// in its tree as ignored counts (visibility, aria-hidden, display:none, the
// hidden attribute, a class, on the menu or an ancestor); a menu created
// doesn't. A menu shown with its item focused in the same batch says only
// the item; one shown as another button is focused takes NVDA's focus after
// it. Asleep, nothing happens; NVDA's speech modes apply as usual.
func TestE2EMenuStartFocus(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, menuStartPage), "/")
	show := js(`document.getElementById('menu').style.visibility = 'visible'`)
	hide := js(`document.getElementById('menu').style.visibility = 'hidden'`)
	check := func(label string, nvda, vo, wantNVDA, wantVO []string) {
		t.Helper()
		if len(nvda) == 0 && len(wantNVDA) == 0 {
			nvda = wantNVDA
		}
		if len(vo) == 0 && len(wantVO) == 0 {
			vo = wantVO
		}
		if !reflect.DeepEqual(nvda, wantNVDA) {
			t.Errorf("%s: NVDA %q, want %q", label, nvda, wantNVDA)
		}
		if !reflect.DeepEqual(vo, wantVO) {
			t.Errorf("%s: VoiceOver %q, want %q", label, vo, wantVO)
		}
	}
	browseStep(t, b, js(`document.getElementById('trigger').focus()`))
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))

	// Browse mode: the menu shown, NVDA in focus mode.
	nvda, vo, _ := browseStep(t, b, show)
	check("menu shown in browse mode", nvda, vo, []string{"Actions", "menu", "(sound: focus mode)"}, nil)
	if got := menuActive(t, b); got != "trigger" {
		t.Errorf("menu shown: document.activeElement %q, want trigger", got)
	}
	if got := NVDAMode(b); got != action.NVDAModeFocus {
		t.Errorf("menu shown: mode %q, want focus", got)
	}
	// NVDA's focus is the menu, which hasn't Chromium's focus.
	nvda, vo, _ = browseStep(t, b, press("NVDA+Tab"))
	check("NVDA+Tab on the menu", nvda, vo, []string{"Actions", "menu"}, nil)
	// Hidden: the button again, back in browse mode.
	nvda, vo, _ = browseStep(t, b, hide)
	check("menu hidden", nvda, vo, []string{"Actions", "button", "(sound: browse mode)"}, nil)
	if got := NVDAMode(b); got != action.NVDAModeBrowse {
		t.Errorf("menu hidden: mode %q, want browse", got)
	}
	// Focus mode from here on, VoiceOver listening.
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))

	// Focus coming back to the button (blurred and focused again) is NVDA's
	// focus: hiding the menu then says nothing more.
	browseStep(t, b, show)
	nvda, vo, _ = browseStep(t, b, js(`document.getElementById('trigger').blur(); document.getElementById('trigger').focus()`))
	check("button refocused", nvda, vo, []string{"Actions", "button"}, nil)
	nvda, vo, _ = browseStep(t, b, hide)
	check("menu hidden, NVDA's focus on the button", nvda, vo, nil, nil)

	// The button's own changes while NVDA's focus is on the menu are
	// VoiceOver's alone, as without the menu; NVDA hears its focus come back.
	nvda, vo, _ = browseStep(t, b, js(`document.getElementById('trigger').setAttribute('aria-expanded', 'true'); document.getElementById('menu').style.visibility = 'visible'`))
	check("expanded and shown", nvda, vo, []string{"expanded", "Actions", "menu"}, []string{"Actions", "expanded", "button"})
	nvda, vo, _ = browseStep(t, b, js(`document.getElementById('trigger').setAttribute('aria-expanded', 'false'); document.getElementById('menu').style.visibility = 'hidden'`))
	check("collapsed and hidden", nvda, vo, []string{"Actions", "button", "collapsed"}, []string{"Actions", "collapsed", "button"})
	browseStep(t, b, js(`document.getElementById('trigger').removeAttribute('aria-expanded')`))

	// Shown with its first item focused in the same batch: the item alone.
	nvda, _, _ = browseStep(t, b, js(`document.getElementById('menu').style.visibility = 'visible'; document.getElementById('edit').focus()`))
	check("shown with its item focused", nvda, nil, []string{"Edit", "1 of 2"}, nil)
	// Hidden as focus goes back to the button: the button, as any focus.
	nvda, _, _ = browseStep(t, b, js(`document.getElementById('menu').style.visibility = 'hidden'; document.getElementById('trigger').focus()`))
	check("hidden, the button focused", nvda, nil, []string{"Actions", "button"}, nil)

	// Shown as another button is focused: the menu after it.
	nvda, _, _ = browseStep(t, b, js(`document.getElementById('other').focus(); document.getElementById('menu').style.visibility = 'visible'`))
	check("shown as Other is focused", nvda, nil, []string{"Other", "button", "Actions", "menu"}, nil)
	if got := menuActive(t, b); got != "other" {
		t.Errorf("shown as Other is focused: document.activeElement %q, want other", got)
	}
	nvda, _, _ = browseStep(t, b, hide)
	check("hidden, back to Other", nvda, nil, []string{"Other", "button"}, nil)
	browseStep(t, b, js(`document.getElementById('trigger').focus()`))

	// Hidden and shown again within 50 ms: NVDA's focus stays on the menu
	// (_fakeFocus drops the hidden event, its focus having changed).
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	browseStep(t, b, show)
	browseStep(t, b, js(`(() => { const m = document.getElementById('menu'); m.style.visibility = 'hidden'; setTimeout(() => { m.style.visibility = 'visible' }, 10) })()`))
	nvda, _, _ = browseStep(t, b, press("NVDA+Tab"))
	check("hidden and shown again, NVDA+Tab", nvda, nil, []string{"Actions", "menu"}, nil)
	if got := NVDAMode(b); got != action.NVDAModeFocus {
		t.Errorf("hidden and shown again: mode %q, want focus", got)
	}
	browseStep(t, b, hide)
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))

	// Each way of hiding the menu (or an ancestor) that keeps it in Chrome's
	// tree as ignored; inserting it, shown or hidden, fires nothing.
	for _, k := range []struct{ name, attrs, inner, show, hide string }{
		{"visibility", `style="visibility:hidden"`, "", `M.style.visibility = 'visible'`, `M.style.visibility = 'hidden'`},
		{"aria-hidden", `aria-hidden="true"`, "", `M.removeAttribute('aria-hidden')`, `M.setAttribute('aria-hidden', 'true')`},
		{"display", `style="display:none"`, "", `M.style.display = 'block'`, `M.style.display = 'none'`},
		{"hidden", `hidden`, "", `M.hidden = false`, `M.hidden = true`},
		{"class", `class="closed"`, "", `M.classList.remove('closed')`, `M.classList.add('closed')`},
		{"ancestor", ``, `style="visibility:hidden"`, `M.parentElement.style.visibility = 'visible'`, `M.parentElement.style.visibility = 'hidden'`},
	} {
		name := strings.ToUpper(k.name[:1]) + k.name[1:]
		html := `<button id="b-` + k.name + `">Open</button><div ` + k.inner + `><div role="menu" id="m-` + k.name + `" aria-label="` + name + `" ` + k.attrs + `><div role="menuitem" tabindex="-1">Item</div></div></div>`
		do := func(code string) ([]string, []string) {
			nvda, vo, _ := browseStep(t, b, js(`(() => { const M = document.getElementById('m-`+k.name+`'); `+code+` })()`))
			return nvda, vo
		}
		browseStep(t, b, js(`document.getElementById('kinds').innerHTML = '`+strings.ReplaceAll(html, "'", `\'`)+`'; document.getElementById('b-`+k.name+`').focus()`))
		nvda, vo := do(k.show)
		check(k.name+" shown", nvda, vo, []string{name, "menu"}, nil)
		nvda, vo = do(k.hide)
		check(k.name+" hidden", nvda, vo, []string{"Open", "button"}, nil)
	}
	browseStep(t, b, js(`document.getElementById('trigger').focus()`))
	nvda, vo, _ = browseStep(t, b, js(`document.getElementById('kinds').innerHTML = '<div role="menu" aria-label="New"><div role="menuitem" tabindex="-1">Item</div></div>'`))
	check("a menu inserted shown", nvda, vo, nil, nil)
	nvda, vo, _ = browseStep(t, b, js(`document.getElementById('kinds').innerHTML = '<div role="menu" id="late" aria-label="Late" hidden><div role="menuitem" tabindex="-1">Item</div></div>'; document.getElementById('late').hidden = false`))
	check("a menu inserted and shown at once", nvda, vo, nil, nil)

	// Asleep: nothing, NVDA's focus staying on the button.
	browseStep(t, b, nvdaMode(action.NVDAModeSleep))
	nvda, vo, _ = browseStep(t, b, show)
	check("asleep, shown", nvda, vo, nil, nil)
	nvda, _, _ = browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	check("awake", nvda, nil, []string{"Sleep mode off", "Actions", "button"}, nil)
	nvda, vo, _ = browseStep(t, b, hide)
	check("awake, hidden", nvda, vo, nil, nil)

	// Speech modes: off says nothing, beeps beeps for the menu's speech.
	browseStep(t, b, press("NVDA+s"), press("NVDA+s")) // on-demand, off
	if NVDASpeechMode(b) != preset.NVDASpeechOff {
		t.Fatalf("speech mode %q, want off", NVDASpeechMode(b))
	}
	nvda, _, _ = browseStep(t, b, show)
	check("speech off, shown", nvda, nil, nil, nil)
	browseStep(t, b, hide)
	browseStep(t, b, press("NVDA+s")) // beeps
	nvda, _, _ = browseStep(t, b, show)
	check("beeps, shown", nvda, nil, []string{"(beep)"}, nil)
	browseStep(t, b, hide, press("NVDA+s"))

	// Shown with nothing focused, then hidden: NVDA's focus goes back to the
	// document (focusLostNVDA), "<title> document" and, in focus mode, its
	// first line (doctext.go): the text directly in the body, the button
	// after it an embedded object, unspoken. VoiceOver hears nothing.
	browseStep(t, b, js(`document.body.prepend("Pick: "); document.getElementById("trigger").blur()`))
	nvda, _, _ = browseStep(t, b, show)
	check("shown, nothing focused", nvda, nil, []string{"Actions", "menu"}, nil)
	nvda, vo, _ = browseStep(t, b, hide)
	check("hidden, nothing focused", nvda, vo, []string{"Menus", "document", "Pick:"}, nil)
}
