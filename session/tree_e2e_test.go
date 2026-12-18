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
