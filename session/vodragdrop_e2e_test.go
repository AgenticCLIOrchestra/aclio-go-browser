package session

import (
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// VoiceOver's drag and drop (Apple's vo14056): VO+Comma marks the cursor's
// item, VO+Period / VO+< / VO+> drop it on / in front of / after the item
// the cursor moved to with a real drag, the cursor staying and the item
// staying marked for another drop; with nothing marked a drop plays the
// not-found sound. "Drop Marked Item", given a key in a User command set,
// drops on the hot spot whose number comes next. VoiceOver says nothing for
// the drag itself, but the web area when it takes focus off a focused
// element (focusLostVO); NVDA hears nothing.
func TestE2EVoiceOverDragAndDrop(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, `<!doctype html><title>DnD</title>
<style>li { display: block; height: 40px; line-height: 40px; }</style>
<ul id="dl"><li draggable="true">Apple</li><li draggable="true">Banana</li><li draggable="true">Cherry</li><li draggable="true">Date</li></ul>
<script>
let dragged = null;
const ul = document.getElementById('dl');
ul.addEventListener('dragstart', (e) => { dragged = e.target.closest('li'); e.dataTransfer.setData('text/plain', dragged.textContent); });
ul.addEventListener('dragover', (e) => e.preventDefault());
ul.addEventListener('drop', (e) => {
  e.preventDefault();
  const li = e.target.closest('li');
  if (!li || !dragged) return;
  window.drops = (window.drops || 0) + 1;
  const r = li.getBoundingClientRect(), f = (e.clientY - r.top) / r.height;
  if (li === dragged) document.title = 'self';
  else if (f < 1 / 3) li.before(dragged);
  else if (f > 2 / 3) li.after(dragged);
  else document.title = 'on ' + li.textContent + ' ' + window.drops;
});
</script>`), "/")
	step := func(key string, wantVO []string, result string) []string {
		t.Helper()
		nvda, vo, results := browseStep(t, b, press(key))
		if len(nvda) != 0 || (wantVO != nil && !slices.Equal(vo, wantVO)) || len(results) == 0 || !strings.Contains(results[len(results)-1], result) {
			t.Errorf("%s: NVDA %q, VoiceOver %q, results %q; want VoiceOver %q, result with %q", key, nvda, vo, results, wantVO, result)
		}
		return vo
	}
	onItem := func(key, want string) {
		t.Helper()
		_, vo, _ := browseStep(t, b, press(key))
		if !slices.Contains(vo, want) {
			t.Fatalf("%s: VoiceOver %q, want %s", key, vo, want)
		}
	}
	order := func(want string) {
		t.Helper()
		if v, _ := b.active.Evaluate(`() => [...document.querySelectorAll('#dl li')].map((li) => li.textContent).join(' ')`); v != want {
			t.Errorf("list %v, want %s", v, want)
		}
	}
	title := func(want string) {
		t.Helper()
		if got, _ := b.active.Title(); got != want {
			t.Errorf("title %q, want %q", got, want)
		}
	}

	browseStep(t, b, press("VO+Shift+Home")) // the list
	onItem("VO+ArrowRight", "Apple")
	// Nothing marked: the not-found sound, nothing dragged.
	step("VO+Period", []string{"(sound: not found)"}, "no item is marked")
	order("Apple Banana Cherry Date")

	// Mark Apple, drop it after Cherry.
	step("VO+Comma", []string{}, "marked the item under its cursor")
	onItem("VO+ArrowRight", "Banana")
	onItem("VO+ArrowRight", "Cherry")
	step("VO+>", nil, "dragged the marked item")
	order("Banana Cherry Apple Date")
	onItem("VO+Fn+F3", "Cherry") // the cursor stayed

	// The same mark again, in front of Banana (VO+Shift+Comma is VO+<).
	browseStep(t, b, press("VO+Shift+Home"))
	onItem("VO+ArrowRight", "Banana")
	step("VO+Shift+Comma", nil, "dragged the marked item")
	order("Apple Banana Cherry Date")

	// On Cherry.
	onItem("VO+ArrowRight", "Cherry")
	step("VO+Period", nil, "dragged the marked item")
	order("Apple Banana Cherry Date")
	title("on Cherry 3")

	// Drop Marked Item, a User command set's VO+Command+Comma: it asks for a
	// hot spot's number, and 1 drops on hot spot 1 (Cherry); the cursor
	// stays on Banana.
	browseStep(t, b, press("VO+Shift+1")) // hot spot 1 on Cherry
	SetVoiceOverCommands(b, []preset.VoiceOverCommandAssignment{
		{Command: preset.VoiceOverDropMarkedItemCommand, Input: preset.VoiceOverInputKey, Key: "VO+Command+Comma"},
	})
	browseStep(t, b, press("VO+Shift+Home"))
	onItem("VO+ArrowRight", "Apple")
	onItem("VO+ArrowRight", "Banana")
	step("VO+Command+Comma", []string{"Press the number key for the hot spot"}, "asks for the number key of the hot spot")
	step("1", nil, "hot spot 1's item")
	title("on Cherry 4")
	onItem("VO+Fn+F3", "Banana")

	// With single-key Quick Nav on and focus in a role="application", the
	// number key still belongs to VoiceOver while it waits for one. The
	// drag's press takes focus off the button, lost to the document: what
	// VoiceOver says is the web area, focus's new place (focusLostVO).
	browseStep(t, b, press("VO+Q"))
	do(t, b, js(`document.body.insertAdjacentHTML('beforeend', '<div role="application" aria-label="Editor"><button id="tool">Tool</button></div>');
		document.getElementById('tool').focus()`))
	TakeAnnouncements(b)
	step("VO+Command+Comma", []string{"Press the number key for the hot spot"}, "asks for the number key of the hot spot")
	if _, vo, res := browseStep(t, b, press("1")); !slices.Equal(vo, []string{"on Cherry 5", preset.VoiceOverWebAreaFocus}) || len(res) == 0 || !strings.Contains(res[len(res)-1], "hot spot 1's item") {
		t.Errorf("1 in an application: VoiceOver %q, results %q", vo, res)
	}
	title("on Cherry 5")
	do(t, b, js(`document.querySelector('[role=application]').remove()`))
	browseStep(t, b, press("VO+Q"))
	SetVoiceOverCommands(b, nil)

	// The marked item removed: no longer marked.
	do(t, b, js(`document.querySelector('#dl li').remove()`))
	TakeAnnouncements(b)
	step("VO+Period", []string{"(sound: not found)"}, "removed or hidden")
	step("VO+Period", []string{"(sound: not found)"}, "no item is marked")
	order("Banana Cherry Date")
}
