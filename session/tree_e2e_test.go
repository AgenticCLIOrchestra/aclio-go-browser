package session

import (
	"reflect"
	"testing"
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
