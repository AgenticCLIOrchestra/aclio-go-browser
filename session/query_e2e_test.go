package session

import (
	"reflect"
	"testing"
)

// queryPage has a link, a list, a table, a list box with a selected active
// descendant, and a link far below the viewport.
const queryPage = `<!doctype html><title>Query</title>
<main>
  <a id="home" href="/next">Home</a>
  <ul><li>Milk</li><li>Eggs</li></ul>
  <table><caption>Prices</caption>
    <tr><th>Item</th><th>Cost</th></tr>
    <tr><td>Tea</td><td>2</td></tr>
    <tr><td>Jam</td><td>3</td></tr>
  </table>
  <div id="fruit" role="listbox" tabindex="0" aria-label="Fruit" aria-activedescendant="banana">
    <div role="option" id="apple" aria-selected="false">Apple</div>
    <div role="option" id="banana" aria-selected="true">Banana</div>
    <div role="option" id="cherry" aria-selected="false">Cherry</div>
  </div>
  <p style="margin-top: 4000px"><a id="far" href="/far">Far</a></p>
</main>`

// NVDA+Tab and NVDA+Numpad5 speak with OutputReason.QUERY: "focused" on the
// focus, "linked" on a link, "read only" on a list and a list item
// (Chromium's by default), a selected option's "selected", "off screen" out
// of the viewport, and a table's row and column counts; the object
// navigation moves speak as focus does.
func TestE2EQueryStates(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, queryPage), "/")
	if err := b.active.Focus("#home"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"NVDA+Tab", []string{"Home", "link", "focused", "linked"}},
		{"NVDA+Numpad5", []string{"Home", "link", "focused", "linked"}},
		{"NVDA+Numpad6", []string{"list"}},
		{"NVDA+Numpad5", []string{"list", "read only"}},
		{"NVDA+Numpad2", []string{"level 1", "list item"}},
		{"NVDA+Numpad5", []string{"level 1", "list item", "read only"}},
		{"NVDA+Numpad8", []string{"list"}},
		{"NVDA+Numpad6", []string{"Prices", "table"}},
		{"NVDA+Numpad5", []string{"Prices", "table", "with 3 rows and 2 columns"}},
	} {
		if nvda, vo, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) || len(vo) != 0 {
			t.Errorf("%s: NVDA %q (VoiceOver %q), want NVDA %q", s.key, nvda, vo, s.want)
		}
	}

	// A list box's selected active descendant is the focus object: focused,
	// then selected, in NVDA's State order. On focus, neither.
	if err := b.active.Focus("#fruit"); err != nil {
		t.Fatal(err)
	}
	if nvda, _, _ := browseStep(t, b); !reflect.DeepEqual(nvda, []string{"Fruit", "list", "Banana", "2 of 3"}) {
		t.Errorf("focus on the list box: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+Tab")); !reflect.DeepEqual(nvda, []string{"Banana", "list item", "focused", "selected", "2 of 3"}) {
		t.Errorf("NVDA+Tab on the list box: NVDA %q", nvda)
	}

	// Focused without scrolling to it, the far link is off screen.
	browseStep(t, b, press("NVDA+t")) // not NVDA+Tab pressed twice
	if _, err := b.active.Evaluate(`() => document.getElementById('far').focus({ preventScroll: true })`); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	if nvda, _, _ := browseStep(t, b, press("NVDA+Tab")); !reflect.DeepEqual(nvda, []string{"Far", "link", "focused", "linked", "off screen"}) {
		t.Errorf("NVDA+Tab off screen: NVDA %q", nvda)
	}
}
