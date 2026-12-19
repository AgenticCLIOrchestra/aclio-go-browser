package session

import (
	"reflect"
	"testing"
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
// VoiceOver is left as it was: it hears none of it.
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
			nvda        []string
		}{
			{"a polite region's insertion", s("news", ".textContent = 'Saved'"), []string{"Saved"}},
			{"focus on the disclosure button", s("more", ".focus()"), []string{"More", "button", "collapsed"}},
			{"the focused button expanded", s("more", ".setAttribute('aria-expanded', 'true')"), []string{"expanded"}},
			{"focus moving inside the root", s("name", ".focus()"), []string{"(sound: focus mode)", "Name", "edit", "Your full name", "blank"}},
			{"the focused field's description changed", s("hint", ".textContent = 'First and last name'"), []string{"First and last name"}},
			{"focus on the button controlling the list", s("pick", ".focus()"), []string{"(sound: browse mode)", "Pick", "button"}},
			{"an item selected in the list it controls", s("apple", ".setAttribute('aria-selected', 'false'); ") + s("pear", ".setAttribute('aria-selected', 'true')"), []string{"Pear", "2 of 2"}},
		} {
			nvda, vo, _ := browseStep(t, b, js(c.code))
			if !reflect.DeepEqual(nvda, c.nvda) || len(vo) != 0 {
				t.Errorf("%s root, %s: NVDA %q, VoiceOver %q; want NVDA %q, VoiceOver nothing", mode, c.label, nvda, vo, c.nvda)
			}
		}
		browseStep(t, b, js("document.activeElement.blur()"))
	}
}
