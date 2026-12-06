package session

import (
	"fmt"
	"testing"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// guardPage is a modal trapped the way floating-ui does it: hidden focus
// guards at either end that pass focus on only in the next animation frame,
// which comes lagMs late (60 ms is a busy page; on this empty page the next
// frame alone comes before Perform's own work between two keys does).
func guardPage(lagMs int) string {
	return fmt.Sprintf(guardPageTmpl, lagMs)
}

const guardPageTmpl = `<!doctype html><title>Guards</title>
<button>Behind</button>
<div role="dialog" aria-modal="true" aria-label="Settings">
  <span tabindex="0" aria-hidden="true" data-guard="start"></span>
  <button id="first">First</button>
  <button id="last">Last</button>
  <span tabindex="0" aria-hidden="true" data-guard="end"></span>
</div>
<button>After</button>
<script>
for (const g of document.querySelectorAll('[data-guard]')) {
  g.addEventListener('focus', () => setTimeout(() => requestAnimationFrame(() =>
    document.getElementById(g.dataset.guard === 'end' ? 'first' : 'last').focus()), %d));
}
document.getElementById('last').focus();
</script>`

// focusedText is the text of the focused element.
func focusedText(t *testing.T, b *Browser) string {
	t.Helper()
	v, err := b.active.Evaluate(`() => document.activeElement.textContent`)
	if err != nil {
		t.Fatal(err)
	}
	s, _ := v.(string)
	return s
}

// With ActionDelay the page gets its next frame between keys, so two Tabs
// from the modal's last button go round the trap to its second button, as
// they would for a person. Sent back to back, the second Tab arrives while
// focus still sits on the guard and leaves the modal: against a guard a
// second late, so a slow machine's own work between the keys can't outlast
// it.
func TestE2EActionDelay(t *testing.T) {
	e2e(t)
	for _, c := range []struct {
		delay time.Duration
		lagMs int
		want  string
	}{
		{150 * time.Millisecond, 60, "Last"},
		{0, 1000, "After"},
	} {
		was := ActionDelay
		ActionDelay = c.delay
		b := openAnnouncing(t, pageServer(t, guardPage(c.lagMs)), "/")
		for _, d := range Perform(b, []action.Action{press("Tab"), press("Tab")}) {
			if !d.Succeeded {
				t.Fatalf("%v failed: %s", d.Action.Type, *d.Reason)
			}
		}
		if got := focusedText(t, b); got != c.want {
			t.Errorf("ActionDelay %v: focus on %q, want %q", c.delay, got, c.want)
		}
		ActionDelay = was
	}
}
