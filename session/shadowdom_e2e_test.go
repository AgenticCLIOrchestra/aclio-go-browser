package session

import (
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// shadowChangesPage has the same controls in an open and in a closed shadow
// root: a disclosure button, a field with an aria-describedby hint, a
// polite live region, and a button controlling a list box. $s(mode, id)
// finds one.
const shadowChangesPage = `<!doctype html><title>Shadow</title>
<p>Start</p>
<div id="open-host"></div>
<div id="closed-host"></div>
<script>
const roots = {
  open: document.getElementById('open-host').attachShadow({ mode: 'open' }),
  closed: document.getElementById('closed-host').attachShadow({ mode: 'closed' }),
};
for (const r of Object.values(roots)) {
  r.innerHTML = '<button id="more" aria-expanded="false">More</button>'
    + '<input id="name" aria-label="Name" aria-describedby="hint"><p id="hint">Your full name</p>'
    + '<div id="news" aria-live="polite"></div>'
    + '<button id="mute" aria-labelledby="mlabel"></button><span id="mlabel">Mute</span>'
    + '<button id="pick" aria-controls="fruit">Pick</button>'
    + '<div id="fruit" role="listbox" aria-label="Fruit"><div role="option" id="apple" aria-selected="true">Apple</div><div role="option" id="pear" aria-selected="false">Pear</div></div>';
}
window.$s = (mode, id) => roots[mode].getElementById(id);
</script>`

// Chromium builds its accessibility tree from the flat tree, so to NVDA a
// web component's shadow root is the page like any other: a live region
// inside one speaks, and focus inside one is NVDA's focus (not the host
// document.activeElement gives), whose state, description and controlled
// selection changes it speaks (a selection as TestE2EControlsSelection
// has it). Closed roots too (attachShadow, wrapped).
// VoiceOver hears the same tree: Chromium's focus is the inner element, and
// on macOS it posts its focus and expanded notifications for it, and the
// live region's, as for the light DOM's (BrowserAccessibilityManagerMac).
// So VoiceOver speaks the focus ("More", "collapsed", "button"), its
// expanded change (the control read again) and the region. A description
// change (DESCRIPTION_CHANGED, unused on Mac) and the selection in the list
// the focus controls (NVDA's event_selection) stay NVDA's alone. Hints
// come only after the step's pause.
func TestE2EShadowDOMChanges(t *testing.T) {
	e2e(t)
	srv := pageServer(t, shadowChangesPage)
	b := openAnnouncing(t, srv, "/")
	// Loaded again with the page side installed from the start, so it sees
	// the closed root made.
	if err := Navigate(b, srv.URL+"/"); err != nil {
		t.Fatal(err)
	}
	TakeAnnouncements(b)
	for _, mode := range []string{"open", "closed"} {
		s := func(id, code string) string { return "$s('" + mode + "', '" + id + "')" + code }
		for _, c := range []struct {
			label, code string
			nvda, vo    []string
			cut         []string // VoiceOver's speech cut off by live text
		}{
			{"a polite region's insertion", s("news", ".textContent = 'Saved'"), []string{"Saved"}, []string{"Saved"}, nil},
			{"focus on the disclosure button", s("more", ".focus()"), []string{"More", "button", "collapsed"}, []string{"More", "collapsed", "button", onPage("button"), buttonHint, exitHint}, nil},
			{"the focused button expanded", s("more", ".setAttribute('aria-expanded', 'true')"), []string{"expanded"}, []string{"More", "expanded", "button"}, nil},
			{"the focused button collapsed with live text in the same task", s("more", ".setAttribute('aria-expanded', 'false'); ") + s("news", ".textContent = 'Shown now'"), []string{"Shown now", "collapsed"}, []string{"Shown now"}, []string{"More", "collapsed", "button"}},
			{"focus moving inside the root", s("name", ".focus()"), []string{"(sound: focus mode)", "Name", "edit", "Your full name", "blank"}, []string{"Name", "edit text", "Your full name", onPage("edit text"), fieldHint, exitHint}, nil},
			{"the focused field's description changed", s("hint", ".textContent = 'First and last name'"), []string{"First and last name"}, nil, nil},
			{"focus on the button controlling the list", s("pick", ".focus()"), []string{"(sound: browse mode)", "Pick", "button"}, []string{"Pick", "button", onPage("button"), buttonHint, exitHint}, nil},
			{"an item selected in the list it controls", s("apple", ".setAttribute('aria-selected', 'false'); ") + s("pear", ".setAttribute('aria-selected', 'true')"), []string{"Pear", "2 of 2"}, nil, nil},
			{"focus on the button named by a span", s("mute", ".focus()"), []string{"Mute", "button"}, []string{"Mute", "button", onPage("button"), buttonHint, exitHint}, nil},
			{"the focused button's naming text changed", s("mlabel", ".textContent = 'Unmute'"), []string{"Unmute"}, []string{"Unmute"}, nil},
		} {
			do(t, b, js(c.code))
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
			if c.vo == nil {
				c.vo = []string{}
			}
			if !reflect.DeepEqual(nvda, c.nvda) || !slices.Equal(vo, c.vo) || !slices.Equal(cut, c.cut) {
				t.Errorf("%s root, %s: NVDA %q, VoiceOver %q, cut off %q; want NVDA %q, VoiceOver %q, cut off %q", mode, c.label, nvda, vo, cut, c.nvda, c.vo, c.cut)
			}
		}
		// Typing in the root's field: VoiceOver echoes it as in the light DOM.
		browseStep(t, b, js("$s('"+mode+"', 'name').focus()"))
		for _, k := range []struct{ key, want string }{{"a", "a"}, {"b", "b"}, {"Backspace", "b"}} {
			if _, vo, _ := browseStep(t, b, press(k.key)); !reflect.DeepEqual(vo, []string{k.want}) {
				t.Errorf("%s root, typing %s: VoiceOver %q, want %q", mode, k.key, vo, []string{k.want})
			}
		}
		browseStep(t, b, js("$s('"+mode+"', 'pick').focus()")) // back to browse mode
		browseStep(t, b, js("document.activeElement.blur()"))
	}
}

// NVDA's edit echoes in a field inside a shadow root, open or closed, as in
// the light DOM (TestE2EFocusModeEditing): its focus is the inner <input>
// (Chromium's FocusedElement), not the host document.activeElement gives,
// so Backspace speaks the character it deleted, a caret key the character
// at the caret, Delete the one now at the caret.
func TestE2EShadowDOMEditing(t *testing.T) {
	e2e(t)
	srv := pageServer(t, shadowChangesPage)
	b := openAnnouncing(t, srv, "/")
	// Loaded again with the page side installed from the start, so it sees
	// the closed root made.
	if err := Navigate(b, srv.URL+"/"); err != nil {
		t.Fatal(err)
	}
	TakeAnnouncements(b)
	for _, mode := range []string{"open", "closed"} {
		field := "$s('" + mode + "', 'name')"
		// Focus mode stays on from the open root's field: its sound only the first time.
		if nvda, _, _ := browseStep(t, b, js(field+".focus()")); !reflect.DeepEqual(slices.DeleteFunc(nvda, func(s string) bool { return s == "(sound: focus mode)" }), []string{"Name", "edit", "Your full name", "blank"}) {
			t.Fatalf("%s root, focus: NVDA %q", mode, nvda)
		}
		for _, c := range []struct {
			key  string
			want []string
		}{
			{"a", []string{"a"}},
			{"b", []string{"b"}},
			{"Backspace", []string{"b"}}, // the character deleted
			{"ArrowLeft", []string{"a"}},
			{"Delete", []string{"blank"}}, // the character now at the caret
			{"o", []string{"o"}},
			{"n", []string{"n"}},
			{"e", []string{"e"}},
			{"Space", []string{"space"}},
			{"t", []string{"t"}},
			{"w", []string{"w"}},
			{"o", []string{"o"}},
			{"Control+Backspace", []string{"two"}}, // the word deleted
			{"Shift+Home", []string{"one selected"}},
		} {
			if nvda, _, _ := browseStep(t, b, press(c.key)); !reflect.DeepEqual(nvda, c.want) {
				t.Errorf("%s root, %s: NVDA %q, want %q", mode, c.key, nvda, c.want)
			}
		}
		if v, _ := b.active.Evaluate(`() => ` + field + `.value`); v != "one " {
			t.Errorf("%s root: value %q, want %q", mode, v, "one ")
		}
		b.active.Evaluate(`() => ` + field + `.value = ''`) //nolint:errcheck // reset for the next root
		browseStep(t, b, js("document.activeElement.blur()"))
	}
}
