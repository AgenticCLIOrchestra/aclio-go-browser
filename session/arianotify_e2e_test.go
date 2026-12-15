package session

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// ariaNotify: both readers speak the announcement. NVDA speaks it by the UI
// Automation NotificationProcessing Chrome raises it with: interrupt "all",
// or "pending" with priority "high", cuts off what NVDA was still saying in
// the same batch, unless a say all is running, which it goes into, and
// which goes on; priority "high" goes after the say all's chunk being said,
// a normal one after the chunks buffered. VoiceOver cuts off for priority
// "high" only: Chrome on macOS doesn't read interrupt
// (BrowserAccessibilityManagerMac::FireAriaNotificationEvent).
func TestE2EAriaNotify(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/doc")
	if v, err := b.active.Evaluate(`() => typeof document.ariaNotify`); err != nil || v != "function" {
		t.Skipf("this Chromium has no ariaNotify (%v)", v)
	}
	TakeAnnouncements(b)
	said := func(code string) []preset.Announcement {
		t.Helper()
		Perform(b, []action.Action{js(code)})
		return TakeAnnouncements(b)
	}
	got := said(`document.ariaNotify('Saved 3 items')`)
	if !reflect.DeepEqual(preset.NVDASaid(got), []string{"Saved 3 items"}) || !reflect.DeepEqual(preset.VoiceOverSaid(got), []string{"Saved 3 items"}) {
		t.Errorf("ariaNotify: %+v", got)
	}
	got = said(`document.ariaNotify('First'); document.ariaNotify('Second', { interrupt: 'all' })`)
	if len(got) != 2 || !got[0].NVDACutOff || got[1].NVDACutOff || got[1].Text != "Second" {
		t.Errorf("interrupt all: %+v", got)
	}
	// VoiceOver: priority "high" is NSAccessibilityPriorityHigh, which cuts
	// off what it was saying; otherwise, interrupt alone included, it is
	// NSAccessibilityPriorityMedium and queues.
	if len(got) != 2 || got[0].VoiceOverCutOff || got[1].VoiceOverCutOff {
		t.Errorf("interrupt all, VoiceOver: %+v", got)
	}
	got = said(`document.ariaNotify('First'); document.ariaNotify('Second', { priority: 'high' })`)
	if len(got) != 2 || got[0].NVDACutOff || !got[0].VoiceOverCutOff || got[1].VoiceOverCutOff {
		t.Errorf("priority high: %+v", got)
	}
	got = said(`document.ariaNotify('First'); document.ariaNotify('Second')`)
	if len(got) != 2 || got[0].NVDACutOff || got[0].VoiceOverCutOff || got[1].VoiceOverCutOff {
		t.Errorf("normal: %+v", got)
	}
	// Pending with priority high is ImportantMostRecent, as interrupt all:
	// NVDA cancels its speech. Pending alone (CurrentThenMostRecent) is
	// queued. VoiceOver cuts off for the first, by its priority, and queues
	// the second.
	got = said(`document.ariaNotify('First'); document.ariaNotify('Second', { interrupt: 'pending', priority: 'high' })`)
	if len(got) != 2 || !got[0].NVDACutOff || got[1].NVDACutOff || !got[0].VoiceOverCutOff || got[1].VoiceOverCutOff || got[1].Text != "Second" {
		t.Errorf("pending, priority high: %+v", got)
	}
	got = said(`document.ariaNotify('First'); document.ariaNotify('Second', { interrupt: 'pending' })`)
	if len(got) != 2 || got[0].NVDACutOff || got[1].NVDACutOff || got[0].VoiceOverCutOff || got[1].VoiceOverCutOff {
		t.Errorf("pending: %+v", got)
	}
	// Priority high (Spri.NEXT) while focus speech is queued: nothing of
	// NVDA's is cut off, and it comes after it, as an assertive live region
	// does outside say all.
	got = said(`document.querySelector('a, button, input, [tabindex]').focus(); document.ariaNotify('Done', { priority: 'high' })`)
	if n := len(got); n < 2 || got[n-1].Text != "Done" || !got[n-1].NVDA || got[n-1].NVDACutOff {
		t.Errorf("focus, priority high: %+v", got)
	}
	for _, it := range got {
		if it.NVDACutOff {
			t.Errorf("focus, priority high: NVDA cut off %+v", got)
		}
		if it.Text != "Done" && it.VoiceOver && !it.VoiceOverCutOff {
			t.Errorf("focus, priority high: VoiceOver not cut off %+v", got)
		}
	}
	t.Run("say all", testAriaNotifySayAll)
}

// testAriaNotifySayAll: ariaNotify during a say all started in the same
// batch: interrupt "all" is spoken at once (Spri.NOW), the say all
// resuming, not cut off; priority "high" (Spri.NEXT) after the chunk being
// said; a normal one after the chunks buffered.
func testAriaNotifySayAll(t *testing.T) {
	e2e(t)
	var page strings.Builder
	page.WriteString(`<!doctype html><title>Lines</title>`)
	for i := 1; i <= 15; i++ {
		fmt.Fprintf(&page, "<p>Line %d</p>", i)
	}
	b := openAnnouncing(t, pageServer(t, page.String()), "/")
	if v, err := b.active.Evaluate(`() => typeof document.ariaNotify`); err != nil || v != "function" {
		t.Skipf("this Chromium has no ariaNotify (%v)", v)
	}
	lines := func(at map[int]string) []string {
		var want []string
		for i := 1; i <= 15; i++ {
			want = append(want, fmt.Sprintf("Line %d", i))
			if s, ok := at[i]; ok {
				want = append(want, s)
			}
		}
		return want
	}
	for _, c := range []struct {
		name, code string
		want       []string
	}{
		{"interrupt all", `document.ariaNotify('Saved', { interrupt: 'all' })`, lines(map[int]string{1: "Saved"})},
		{"pending, priority high", `document.ariaNotify('Saved', { interrupt: 'pending', priority: 'high' })`, lines(map[int]string{1: "Saved"})},
		{"priority high", `document.ariaNotify('Saved', { priority: 'high' })`, lines(map[int]string{1: "Saved"})},
		{"normal", `document.ariaNotify('Saved')`, lines(map[int]string{10: "Saved"})},
	} {
		browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
		Perform(b, []action.Action{press("NVDA+ArrowDown"), js(c.code)})
		time.Sleep(300 * time.Millisecond)
		got := TakeAnnouncements(b)
		if nvda := preset.NVDASaid(got); !reflect.DeepEqual(nvda, c.want) {
			t.Errorf("%s during say all: NVDA %q, want %q", c.name, nvda, c.want)
		}
		for _, it := range got {
			if it.NVDACutOff {
				t.Errorf("%s during say all: cut off %+v", c.name, it)
			}
		}
		// VoiceOver, a separate program, speaks the announcement in NVDA's
		// browse mode too, and nothing of NVDA's say all.
		if vo := preset.VoiceOverSaid(got); !reflect.DeepEqual(vo, []string{"Saved"}) {
			t.Errorf("%s during say all: VoiceOver %q, want Saved", c.name, vo)
		}
	}
}
