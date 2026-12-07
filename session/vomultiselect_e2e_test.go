package session

import (
	"strings"
	"testing"
)

// multiSelectPage has a native multi-select list box and an ARIA one whose
// options toggle on a Command (Meta) or Control click, as the platform's
// convention has it, and select alone on a plain click.
const multiSelectPage = `<!doctype html><title>Pick</title>
<h1>Fruit</h1>
<select id="s" multiple aria-label="Fruit" size="4"><option>Apple</option><option>Banana</option><option>Cherry</option><option>Date</option></select>
<div id="lb" role="listbox" aria-label="Colours" aria-multiselectable="true" tabindex="0">
<div role="option" id="red" aria-selected="false">Red</div>
<div role="option" id="green" aria-selected="false">Green</div>
<div role="option" id="blue" aria-selected="false">Blue</div>
</div>
<button id="done">Done</button>
<script>
document.getElementById('lb').addEventListener('click', (e) => {
	const o = e.target.closest('[role=option]');
	if (!o) return;
	if (e.ctrlKey || e.metaKey) {
		o.setAttribute('aria-selected', o.getAttribute('aria-selected') === 'true' ? 'false' : 'true');
		return;
	}
	for (const x of document.querySelectorAll('#lb [role=option]')) x.setAttribute('aria-selected', x === o ? 'true' : 'false');
});
</script>`

// VO-Command-Return starts multiple selection in a list box (cursor
// tracking off) and Command-clicks the item under the VoiceOver cursor, each
// press toggling it; VO-Command-F4 deselects all but the cursor's; Escape,
// VO-Shift-Up out of the list or the cursor leaving it stop, tracking back
// on. VoiceOver says nothing of its own; NVDA hears none of the keys.
func TestE2EVoiceOverMultipleSelection(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, multiSelectPage), "/")
	state := func() string { // the native list's selected options | the ARIA list's | focus
		t.Helper()
		v, err := b.active.Evaluate(`() => [...document.getElementById('s').selectedOptions].map(o => o.text).join(',')
			+ ' | ' + [...document.querySelectorAll('#lb [aria-selected=true]')].map(o => o.id).join(',')
			+ ' | ' + document.activeElement.id`)
		if err != nil {
			t.Fatal(err)
		}
		return v.(string)
	}
	tracking := func() bool {
		t.Helper()
		b.announcer.mu.Lock()
		defer b.announcer.mu.Unlock()
		return voTracking(b.announcer)
	}
	for i, c := range []struct {
		key, result, state string
		tracking           bool
		nvda               bool // NVDA hears the focus a move with tracking on gives
	}{
		{"VO+ArrowRight", "", " |  | ", true, false},
		{"VO+ArrowRight", "", " |  | s", true, true}, // the native list box, focused
		// Off an item: nothing selected, the mode not started.
		{"VO+Command+Return", "isn't a selectable item of a list or table", " |  | s", true, false},
		{"VO+Command+F4", "isn't selecting multiple items", " |  | s", true, false},
		{"VO+Shift+ArrowDown", "", " |  | s", true, false},
		{"VO+Command+Return", "started multiple selection in the list box", "Apple |  | s", false, false},
		{"VO+Shift+ArrowRight", "", "Apple |  | s", false, false},
		{"VO+ArrowRight", "", "Apple |  | s", false, false},
		{"VO+Command+Return", "it is now selected", "Apple,Cherry |  | s", false, false},
		// Again on a selected item: deselected.
		{"VO+Command+Return", "it is now deselected", "Apple |  | s", false, false},
		{"VO+Command+Return", "it is now selected", "Apple,Cherry |  | s", false, false},
		{"VO+Shift+ArrowLeft", "", "Apple,Cherry |  | s", false, false},
		{"VO+Command+Return", "it is now selected", "Apple,Banana,Cherry |  | s", false, false},
		{"VO+Command+F4", "Command-clicked the 2 other selected", "Banana |  | s", false, false},
		{"VO+Command+F4", "No other item", "Banana |  | s", false, false},
		// Escape stops it, tracking back on; VO-Command-F4 then does nothing.
		{"Escape", "", "Banana |  | s", true, false},
		{"VO+Command+F4", "isn't selecting multiple items", "Banana |  | s", true, false},
		// VO-Shift-Up out of the list stops it too.
		{"VO+Command+Return", "started multiple selection", " |  | s", false, false},
		{"VO+Shift+ArrowUp", "stopped multiple selection", " |  | s", true, false},
		// The ARIA list box, its focus on the list (options not focusable),
		// and moving out of it with VO-ArrowRight.
		{"VO+Shift+ArrowRight", "", " |  | lb", true, true},
		{"VO+Shift+ArrowDown", "", " |  | lb", true, false},
		{"VO+Command+Return", "started multiple selection in the list box", " | red | lb", false, false},
		{"VO+ArrowRight", "", " | red | lb", false, false},
		{"VO+ArrowRight", "", " | red | lb", false, false},
		{"VO+Command+Return", "it is now selected", " | red,blue | lb", false, false},
		// The move came with tracking off: focus stays, tracking on after it.
		{"VO+ArrowRight", "stopped multiple selection", " | red,blue | lb", true, false},
		// With tracking off before it started, stopping leaves it off.
		{"VO+Shift+Fn+F3", "", " | red,blue | lb", false, false},
		{"VO+ArrowLeft", "", " | red,blue | lb", false, false},
		{"VO+Command+Return", "started multiple selection", " | red | lb", false, false},
		{"Escape", "", " | red | lb", false, false},
		{"VO+Shift+Fn+F3", "", " | red | lb", true, false},
		// Arrow-key Quick Nav's Left+Down (VO-Shift-Up) out of the list stops it.
		{"VO+Shift+Q", "", " | red | lb", true, false},
		{"VO+Command+Return", "started multiple selection", " | red,blue | lb", false, false},
		{"ArrowLeft+ArrowDown", "stopped multiple selection", " | red,blue | lb", true, false},
	} {
		nvda, _, results := browseStep(t, b, press(c.key))
		res := strings.Join(results, " ")
		if (len(nvda) != 0) != c.nvda || !strings.Contains(res, c.result) || state() != c.state || tracking() != c.tracking {
			t.Errorf("%d %s: NVDA %q, results %q, state %q, tracking %v; want %q, %q, tracking %v", i, c.key, nvda, results, state(), tracking(), c.result, c.state, c.tracking)
		}
	}
}

// A plain list's item has no selection state in Chromium: VO-Command-Return
// on its link doesn't start multiple selection and doesn't click it (a
// Command-click would open the link in a new tab).
func TestE2EVoiceOverMultipleSelectionPlainList(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, `<!doctype html><title>Nav</title>
<ul><li><a href="/x" style="display:block">Home</a></li><li><a href="/y" style="display:block">About</a></li></ul>
<script>window.clicks = 0; document.addEventListener('click', () => window.clicks++, true);</script>`), "/")
	for _, k := range []string{"VO+ArrowRight", "VO+ArrowRight", "VO+Command+Return"} {
		_, _, results := browseStep(t, b, press(k))
		if k == "VO+Command+Return" && !strings.Contains(strings.Join(results, " "), "isn't a selectable item") {
			t.Errorf("VO+Command+Return on a plain list item: %q", results)
		}
	}
	v, err := b.active.Evaluate(`() => window.clicks`)
	if err != nil {
		t.Fatal(err)
	}
	if n, _ := v.(float64); n != 0 {
		t.Errorf("clicks on the plain list: %v, want 0", v)
	}
	b.announcer.mu.Lock()
	defer b.announcer.mu.Unlock()
	if !voTracking(b.announcer) {
		t.Error("cursor tracking is off")
	}
}
