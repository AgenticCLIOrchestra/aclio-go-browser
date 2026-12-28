package session

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// treePage is a tree whose items carry aria-checked, with a roving tabindex
// moved by the arrow keys and Space toggling the focused item.
const treePage = `<!doctype html><title>Tree</title>
<ul role="tree" aria-label="Files">
  <li role="treeitem" aria-checked="true" tabindex="0">Docs</li>
  <li role="treeitem" aria-checked="false" tabindex="-1">Music</li>
  <li role="treeitem" aria-checked="mixed" tabindex="-1">Photos</li>
</ul>
<script>
const items = [...document.querySelectorAll('[role=treeitem]')];
document.querySelector('[role=tree]').addEventListener('keydown', (e) => {
  const i = items.indexOf(e.target);
  const to = { ArrowDown: i + 1, ArrowUp: i - 1 }[e.key];
  if (to !== undefined && items[to]) {
    e.target.tabIndex = -1; items[to].tabIndex = 0; items[to].focus(); e.preventDefault();
  } else if (e.key === ' ') {
    e.target.setAttribute('aria-checked', e.target.getAttribute('aria-checked') === 'true' ? 'false' : 'true');
    e.preventDefault();
  }
});
</script>`

// Both readers speak a tree item's aria-checked, as they do a check box's:
// NVDA says "checked", "not checked" or "half checked" on any element that
// can be checked, not only check boxes, radio buttons and menu items.
func TestE2ECheckableTreeItems(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, treePage), "/")
	for _, c := range []struct {
		key      string
		nvda, vo []string
	}{
		{"Tab", []string{"Files", "tree view", "level 1", "Docs", "checked", "1 of 3"}, nil},
		{"ArrowDown", []string{"Music", "not checked", "2 of 3", "level 1"}, nil},
		{"Space", []string{"checked"}, []string{"checked"}},
		{"ArrowDown", []string{"Photos", "half checked", "3 of 3", "level 1"}, nil},
	} {
		nvda, vo, _ := browseStep(t, b, press(c.key))
		if !reflect.DeepEqual(nvda, c.nvda) || (c.vo != nil && !reflect.DeepEqual(vo, c.vo)) {
			t.Errorf("%s: NVDA %q, VoiceOver %q; want NVDA %q", c.key, nvda, vo, c.nvda)
		}
	}
}

// outlinePage is a two-level tree, Folders > Sales (Q1, Q2), Marketing (Ads,
// Events), Finance, with a roving tabindex: ArrowDown and ArrowUp move
// among the visible items, ArrowRight expands an item or moves into it,
// ArrowLeft collapses it or moves to its parent. A collapsed item's group
// is hidden.
const outlinePage = `<!doctype html><title>Outline</title>
<button>Before</button>
<ul role="tree" aria-label="Folders">
  <li role="treeitem" id="sales" aria-expanded="false" aria-selected="false" tabindex="0"><span>Sales</span>
    <ul role="group" hidden>
      <li role="treeitem" id="q1" aria-selected="false" tabindex="-1">Q1</li>
      <li role="treeitem" id="q2" aria-selected="false" tabindex="-1">Q2</li>
    </ul></li>
  <li role="treeitem" id="marketing" aria-expanded="false" aria-selected="false" tabindex="-1"><span>Marketing</span>
    <ul role="group" hidden>
      <li role="treeitem" aria-selected="false" tabindex="-1">Ads</li>
      <li role="treeitem" aria-selected="false" tabindex="-1">Events</li>
    </ul></li>
  <li role="treeitem" id="finance" aria-selected="false" tabindex="-1">Finance</li>
</ul>
<script>
const tree = document.querySelector('[role=tree]');
const visible = () => [...tree.querySelectorAll('[role=treeitem]')].filter((i) => i.offsetParent !== null);
const groupOf = (i) => i.querySelector(':scope > [role=group]');
const move = (from, to) => { from.tabIndex = -1; to.tabIndex = 0; to.focus(); };
const setOpen = (i, open) => { i.setAttribute('aria-expanded', String(open)); groupOf(i).hidden = !open; };
tree.addEventListener('keydown', (e) => {
  const i = e.target.closest('[role=treeitem]');
  const items = visible();
  const at = items.indexOf(i);
  const open = i.getAttribute('aria-expanded');
  if (e.key === 'ArrowDown' && items[at + 1]) move(i, items[at + 1]);
  else if (e.key === 'ArrowUp' && items[at - 1]) move(i, items[at - 1]);
  else if (e.key === 'ArrowRight' && open === 'false') setOpen(i, true);
  else if (e.key === 'ArrowRight' && open === 'true') move(i, groupOf(i).querySelector('[role=treeitem]'));
  else if (e.key === 'ArrowLeft' && open === 'true') setOpen(i, false);
  else if (e.key === 'ArrowLeft' && i.parentElement.closest('[role=treeitem]')) move(i, i.parentElement.closest('[role=treeitem]'));
  else return;
  e.preventDefault();
});
</script>`

// VoiceOver reads a tree's items as an outline's rows, as real VoiceOver
// with Chrome does: expanding or collapsing says "row N expanded" (N among
// the visible rows), a top-level item's position is of the visible rows, a
// nested item has none, the tree and its groups aren't said, and a move
// from an item to its parent says nothing. NVDA's speech is its own.
func TestE2EVoiceOverOutlineRows(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, outlinePage), "/")
	if err := b.active.Focus("button"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	for _, c := range []struct {
		step string
		key  string // a key to press, or "#…" to focus that element
		vo   []string
	}{
		{"Tab to Sales", "Tab", []string{"Sales", "collapsed", "outline row", "1 of 3"}},
		{"expand Sales", "ArrowRight", []string{"row 1 expanded"}},
		{"Q1", "ArrowDown", []string{"Q1", "outline row"}},
		{"Q2", "ArrowDown", []string{"Q2", "outline row"}},
		{"back to Sales", "ArrowLeft", nil},
		{"Marketing", "#marketing", []string{"Marketing", "collapsed", "outline row", "2 of 5"}},
		{"expand Marketing", "ArrowRight", []string{"row 4 expanded"}},
		{"collapse Marketing", "ArrowLeft", []string{"row 4 collapsed"}},
		{"Sales from Marketing", "#sales", []string{"Sales", "expanded", "outline row", "1 of 5"}},
		{"collapse Sales", "ArrowLeft", []string{"row 1 collapsed"}},
		// The issue's first sequence goes on from Q1, not Q2.
		{"expand Sales again", "ArrowRight", []string{"row 1 expanded"}},
		{"Q1 again", "ArrowDown", []string{"Q1", "outline row"}},
		{"back to Sales from Q1", "ArrowLeft", nil},
		{"collapse Sales again", "ArrowLeft", []string{"row 1 collapsed"}},
	} {
		var as []action.Action
		if strings.HasPrefix(c.key, "#") {
			if err := b.active.Focus(c.key); err != nil {
				t.Fatal(err)
			}
		} else {
			as = append(as, press(c.key))
		}
		nvda, vo, _ := browseStep(t, b, as...)
		vo = slices.DeleteFunc(vo, func(s string) bool { return strings.HasPrefix(s, "You are currently on") })
		if len(vo) == 0 {
			vo = nil
		}
		if !reflect.DeepEqual(vo, c.vo) {
			t.Errorf("%s: VoiceOver %q, want %q (NVDA %q)", c.step, vo, c.vo, nvda)
		}
	}
}

// outlineParentPage is outlinePage with Sales open, a treegrid of
// aria-level rows, Docs > Notes > Draft, then Media, and the page's
// keydowns recorded (takePageKeys).
const outlineParentPage = outlinePage + `
<table role="treegrid" aria-label="Files">
  <tr role="row" id="docs" aria-level="1" aria-expanded="true" tabindex="-1"><td role="gridcell">Docs</td></tr>
  <tr role="row" id="notes" aria-level="2" aria-expanded="true" tabindex="-1"><td role="gridcell">Notes</td></tr>
  <tr role="row" id="draft" aria-level="3" tabindex="-1"><td role="gridcell">Draft</td></tr>
  <tr role="row" id="media" aria-level="1" tabindex="-1"><td role="gridcell">Media</td></tr>
</table>
<script>
document.getElementById('sales').setAttribute('aria-expanded', 'true');
document.querySelector('#sales > [role=group]').hidden = false;
window.keys = [];
addEventListener('keydown', (e) => window.keys.push(e.key), true);
</script>`

// VO+Command+Backslash in an outline ("Jump to the parent level of the
// current cell", Apple's tables page): on a nested tree item or a treegrid
// row of level 2 or more, the VoiceOver cursor goes to the parent row,
// focusing it and saying it; on a top-level row it plays the boundary sound;
// elsewhere the key still leaves the browser. NumPad Commander's Shift+7 does
// the same, and keyboard help says Apple's words for the place. The key
// reaches neither the page nor NVDA: NVDA hears only the focus change.
func TestE2EVoiceOverOutlineParent(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, outlineParentPage), "/")
	focus := func(sel string) {
		t.Helper()
		if err := b.active.Focus(sel); err != nil {
			t.Fatal(err)
		}
		browseStep(t, b)
	}
	active := func() string {
		t.Helper()
		v, err := b.active.Evaluate(`() => document.activeElement.id || document.activeElement.tagName`)
		if err != nil {
			t.Fatal(err)
		}
		return v.(string)
	}
	noHint := func(vo []string) []string {
		return slices.DeleteFunc(vo, func(s string) bool { return strings.HasPrefix(s, "You are currently on") })
	}
	// jump presses key and checks the cursor landed on, and focused, row
	// want, said with its name first.
	jump := func(key, from, want, name string) {
		t.Helper()
		focus(from)
		nvda, vo, results := browseStep(t, b, press(key))
		vo = noHint(vo)
		if active() != want || len(vo) == 0 || vo[0] != name || len(results) == 0 || !strings.Contains(results[len(results)-1], "jumped to the parent row") {
			t.Errorf("%s on %s: focus on #%s, VoiceOver %q, results %q; want #%s said", key, from, active(), vo, results, want)
		}
		if len(nvda) == 0 || !slices.Contains(nvda, name) {
			t.Errorf("%s on %s: NVDA %q; want the focus change on %s", key, from, nvda, name)
		}
	}
	// boundary presses key on top-level row from: the boundary sound, the
	// cursor and focus staying.
	boundary := func(key, from string) {
		t.Helper()
		focus(from)
		nvda, vo, results := browseStep(t, b, press(key))
		if !reflect.DeepEqual(vo, []string{voSoundBoundary}) || len(nvda) != 0 || "#"+active() != from || len(results) == 0 || !strings.Contains(results[len(results)-1], "top-level row") {
			t.Errorf("%s on %s: VoiceOver %q, NVDA %q, focus #%s, results %q; want the boundary sound", key, from, vo, nvda, active(), results)
		}
	}
	const key = "VO+Command+Backslash"
	jump(key, "#q1", "sales", "Sales")
	jump(key, "#q2", "sales", "Sales")
	boundary(key, "#sales")
	boundary(key, "#finance")
	jump(key, "#notes", "docs", "Docs")
	jump(key, "#draft", "notes", "Notes")
	boundary(key, "#docs")
	boundary(key, "#media")

	// Outside an outline the key still leaves the browser.
	focus("button")
	if nvda, vo, results := browseStep(t, b, press(key)); len(vo) != 0 || len(nvda) != 0 || len(results) != 1 || !strings.Contains(results[0], "out of the browser, to the parent folder in the Finder") || active() != "BUTTON" {
		t.Errorf("%s on a button: VoiceOver %q, NVDA %q, results %q", key, vo, nvda, results)
	}

	// Keyboard help: Apple's tables page's words on a tree item or treegrid
	// row, the Finder's elsewhere.
	browseStep(t, b, press("VO+K"))
	for _, c := range []struct{ at, want string }{
		{"#q1", "Jump to the parent level of the current cell"},
		{"#notes", "Jump to the parent level of the current cell"},
		{"button", "Jump back to a parent folder"},
	} {
		focus(c.at)
		if nvda, vo, _ := browseStep(t, b, press(key)); !reflect.DeepEqual(vo, []string{"Control-Option-Command-Backslash", c.want}) || len(nvda) != 0 {
			t.Errorf("keyboard help on %s: VoiceOver %q, NVDA %q; want %q", c.at, vo, nvda, c.want)
		}
	}
	browseStep(t, b, press("Escape"))

	// NumPad Commander's Shift+7, "Move to parent row".
	browseStep(t, b, press("VO+Clear"))
	focus("#q1")
	if _, vo, results := browseStep(t, b, press("Shift+Numpad7")); active() != "sales" || len(noHint(vo)) == 0 || noHint(vo)[0] != "Sales" || len(results) == 0 || !strings.HasPrefix(results[len(results)-1], "NumPad Commander, Shift+Numpad7 (Move to parent row): ") {
		t.Errorf("Shift+Numpad7 on Q1: focus #%s, VoiceOver %q, results %q", active(), vo, results)
	}
	browseStep(t, b, press("VO+Clear"))

	if ks := takePageKeys(t, b); len(ks) != 0 {
		t.Errorf("the page got keydowns %v", ks)
	}
}

// outlineActivePage is a tree using aria-activedescendant, P1 > C1, then P2,
// with C1 active.
const outlineActivePage = `<ul role="tree" id="at" tabindex="0" aria-label="T" aria-activedescendant="c1">
  <li role="treeitem" id="p1" aria-expanded="true">P1<ul role="group"><li role="treeitem" id="c1">C1</li></ul></li>
  <li role="treeitem" id="p2">P2</li>
</ul>`

// A tree using aria-activedescendant: the focused element is the tree, and
// the cursor is on its active descendant, so the key jumps from there; at
// the window level the key still leaves the browser.
func TestE2EVoiceOverOutlineParentActiveDescendant(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, outlineActivePage), "/")
	if err := b.active.Focus("#at"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	_, _, results := browseStep(t, b, press("VO+Command+Backslash"))
	if len(results) == 0 || strings.Contains(results[len(results)-1], "out of the browser") || !strings.Contains(results[len(results)-1], "P1") {
		t.Errorf("key on the active descendant: results %q; want a jump to P1", results)
	}
	if _, vo, results := browseStep(t, b, press("VO+Command+Backslash")); len(vo) != 1 || vo[0] != voSoundBoundary || len(results) == 0 || !strings.Contains(results[len(results)-1], "top-level row") {
		t.Errorf("second press on P1: VoiceOver %q, results %q; want the boundary sound and a top-level row", vo, results)
	}
	browseStep(t, b, press("VO+K"))
	if _, vo, _ := browseStep(t, b, press("VO+Command+Backslash")); len(vo) < 2 || vo[1] != "Jump to the parent level of the current cell" {
		t.Errorf("keyboard help on the active descendant: VoiceOver %q", vo)
	}
	browseStep(t, b, press("Escape"))
	browseStep(t, b, press("VO+Shift+Escape"))
	if _, _, results := browseStep(t, b, press("VO+Command+Backslash")); len(results) == 0 || !strings.Contains(results[len(results)-1], "out of the browser") {
		t.Errorf("key at the window level: results %q; want the Finder's answer", results)
	}
}
