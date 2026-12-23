package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

const orderedSetPage = `<!doctype html><title>Sets</title>
<div role="listbox" aria-label="Fruit">
  <div><div role="option" tabindex="-1">Apple</div></div>
  <div><div role="option" tabindex="-1">Banana</div></div>
  <div><div role="option" tabindex="-1" id="cherry">Cherry</div></div>
  <div><div role="option" tabindex="-1">Date</div></div>
  <div><div role="option" tabindex="-1">Elder</div></div>
</div>
<div role="listbox" aria-label="Veg" tabindex="-1" id="veg" aria-activedescendant="leek">
  <div><div role="option" id="kale">Kale</div></div>
  <div><div role="option">Okra</div></div>
  <div><div role="option">Pea</div></div>
  <div><div role="option" id="leek">Leek</div></div>
  <div><div role="option">Yam</div></div>
</div>
<div role="menu" aria-label="Edit">
  <div role="menuitem" tabindex="-1">Cut</div>
  <div role="menuitemcheckbox" aria-checked="false" tabindex="-1" id="wrap">Wrap</div>
  <div role="menuitem" tabindex="-1">Paste</div>
</div>
<div role="tree" aria-label="Files">
  <div role="treeitem" aria-level="1" tabindex="-1">src</div>
  <div role="treeitem" aria-level="2" tabindex="-1">a.go</div>
  <div role="treeitem" aria-level="2" tabindex="-1" id="bgo">b.go</div>
  <div role="treeitem" aria-level="1" tabindex="-1">docs</div>
  <div role="treeitem" aria-level="2" tabindex="-1" id="readme">readme</div>
</div>
<div role="listbox" aria-label="Sizes">
  <div role="option" tabindex="-1" aria-posinset="6" aria-setsize="5" id="big">Big</div>
</div>
<div role="listbox" aria-label="Counts" tabindex="-1" id="counts" aria-activedescendant="three">
  <div><div role="option" aria-setsize="10">One</div></div>
  <div><div role="option" aria-setsize="10">Two</div></div>
  <div><div role="option" aria-setsize="10" id="three">Three</div></div>
</div>
<div role="listbox" aria-label="Ranks">
  <div role="option" tabindex="-1" aria-posinset="4" id="fourth">Fourth</div>
</div>`

// NVDA reads Chromium's position in a set (its ordered set computation),
// VoiceOver its own count of the items (the DOM count) unless the item has
// aria-posinset or aria-setsize, when Chromium gives VoiceOver its numbers
// too (AXARIAPosInSet / AXARIASetSize): options each wrapped in a <div> are
// "3 of 5" to NVDA (Chromium looks through the wrappers), "1 of 1" to
// VoiceOver; a menu's items of every kind are one set, for both; a
// flattened tree is split by aria-level; aria-posinset and aria-setsize
// combine with the count, for both readers. NVDA+Tab and object navigation read the same
// position.
func TestE2ENVDAPosition(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, orderedSetPage)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	focus := func(sel string, wantNVDA, wantVO []string) {
		t.Helper()
		if err := b.active.Focus(sel); err != nil {
			t.Fatal(err)
		}
		nvda, vo, _ := browseStep(t, b)
		if !reflect.DeepEqual(nvda, wantNVDA) {
			t.Errorf("focus %s: NVDA %q, want %q", sel, nvda, wantNVDA)
		}
		if !reflect.DeepEqual(vo, wantVO) {
			t.Errorf("focus %s: VoiceOver %q, want %q", sel, vo, wantVO)
		}
	}
	key := func(k string, want []string) {
		t.Helper()
		if nvda, _, _ := browseStep(t, b, press(k)); !reflect.DeepEqual(nvda, want) {
			t.Errorf("%s: NVDA %q, want %q", k, nvda, want)
		}
	}

	focus("#cherry", []string{"Fruit", "list", "Cherry", "3 of 5"}, []string{"Cherry", "selected", "1 of 1"})
	key("NVDA+Tab", []string{"Cherry", "list item", "focused", "selected", "3 of 5"})
	key("NVDA+Numpad5", []string{"Cherry", "list item", "focused", "selected", "3 of 5"})
	// An active descendant's too, VoiceOver's focus as on macOS Chromium
	// posts its focus change for it, the list box unsaid
	// (preset.voDescendantFocus).
	focus("#veg", []string{"Veg", "list", "Leek", "4 of 5"}, []string{"Leek", "selected", "1 of 1"})
	key("NVDA+Tab", []string{"Leek", "list item", "focused", "selected", "4 of 5"})
	// Focus entering the menu says nothing for it in NVDA, which cancels its
	// speech instead (preset.NVDAFocusCancel). VoiceOver with Chrome says it
	// after the item, which keeps its position (VoiceOver's own count, among
	// the menu's items of every kind and its separators), with no count of
	// items (preset.voMenuAfterItem).
	focus("#wrap", []string{"Wrap", "not checked", "2 of 3"}, []string{"Wrap", "unchecked", "menu item", "2 of 3", "menu", "Edit", onIn("menu item", "menu"), menuItemHint})
	// VoiceOver says nothing of the tree as focus enters it (preset.voOutlineOf).
	focus("#bgo", []string{"Files", "tree view", "level 2", "b dot go", "2 of 2"}, []string{"b.go", "selected", "outline row", "3 of 5", onIn("outline row", "outline")})
	focus("#readme", []string{"readme", "1 of 1", "level 2"}, []string{"readme", "selected", "outline row", "5 of 5", onIn("outline row", "outline")})
	key("NVDA+Numpad5", []string{"level 2", "readme", "tree view item", "focused", "selected", "1 of 1"})
	// aria-posinset past aria-setsize: Chromium makes the size the larger, for
	// VoiceOver too.
	focus("#big", []string{"Sizes", "list", "Big", "6 of 6"}, []string{"Big", "selected", "6 of 6"})
	// aria-setsize alone, on wrapped options (an active descendant's): the
	// place is Chromium's, through the wrappers, for VoiceOver too.
	focus("#counts", []string{"Counts", "list", "Three", "3 of 10"}, []string{"Three", "selected", "3 of 10"})
	// aria-posinset alone: the size is at least the position.
	focus("#fourth", []string{"Ranks", "list", "Fourth", "4 of 4"}, []string{"Fourth", "selected", "4 of 4"})
}
