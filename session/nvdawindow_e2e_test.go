package session

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// checkNVDAWindowGlobals checks NVDA's global commands in one of its own
// windows open over b's page (title its title, focus what NVDA+Tab says of
// its focused control), as they run in any of NVDA's wx windows: NVDA+T
// says the title, NVDA+Tab the control, NVDA+X repeats that, NVDA+Space
// does nothing (the window has no tree interceptor), NVDA+S changes the
// speech mode, to on-demand, where NVDA+T and NVDA+Tab still speak. Speech
// goes back to talk after. No key reaches the page and VoiceOver hears none
// of it; the window stays open, for the caller's next steps in it.
func checkNVDAWindowGlobals(t *testing.T, b *Browser, title string, focus []string) {
	t.Helper()
	if _, err := b.active.Evaluate(`() => {
		if (!window.windowKeys) {
			window.windowKeys = [];
			addEventListener('keydown', (e) => window.windowKeys.push(e.key), true);
		}
		window.windowKeys.splice(0);
	}`); err != nil {
		t.Fatal(err)
	}
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"NVDA+t", []string{title}},
		{"NVDA+Tab", focus},
		{"NVDA+x", focus},
		{"NVDA+Space", nil},
		{"NVDA+s", []string{"Speech mode on-demand"}},
		{"NVDA+t", []string{title}},
		{"NVDA+Tab", focus},
	} {
		nvda, vo, _ := browseStep(t, b, press(s.key))
		if len(nvda)+len(s.want) > 0 && !reflect.DeepEqual(nvda, s.want) || len(vo) != 0 {
			t.Errorf("%s in %q: NVDA %q (VoiceOver %q), want %q", s.key, title, nvda, vo, s.want)
		}
	}
	for range len(preset.NVDASpeechModes()) {
		if NVDASpeechMode(b) == preset.NVDASpeechTalk {
			break
		}
		browseStep(t, b, press("NVDA+s"))
	}
	if NVDASpeechMode(b) != preset.NVDASpeechTalk {
		t.Errorf("NVDA+S didn't come back to talk: %q", NVDASpeechMode(b))
	}
	if v, err := b.active.Evaluate(`() => window.windowKeys.length`); err != nil || v != 0 {
		t.Errorf("keys in %q reached the page: %v (%v)", title, v, err)
	}
}

// While one of NVDA's own windows is in front, NVDA hears none of the
// page's events (eventHandler.shouldAcceptEvent, the live region hook's
// foreground check, event_UIA_notification's appModule check): a live
// region, a role=alert insertion, an ariaNotify call, a progress bar change
// and a failed form submit's validation message fired from a page timer
// give it nothing, and VoiceOver hears them as with the window closed. They are dropped, not
// queued: closing the window says none of them, and those fired after it
// closes are spoken. With reportBackgroundProgressBars on, the bar beeps
// with the window open.
func TestE2ENVDAWindowSilencesPageEvents(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	SetVoiceOverHints(b, false)
	ariaNotify := true
	if v, err := b.active.Evaluate(`() => typeof document.ariaNotify`); err != nil || v != "function" {
		ariaNotify = false // this Chromium has none: the rest is still checked
	}
	const page = `<h1>Orders</h1><div aria-live="polite" id="live"></div><div id="al"></div>` +
		`<div role="progressbar" id="p" aria-valuenow="0" aria-label="Upload" style="height:10px"></div>` +
		`<form onsubmit="event.preventDefault()"><label>Email <input id="e" required></label><button id="send">Send</button></form>`
	// Each event, fired with a number n so that each firing differs (a
	// progress bar's last value is kept by its place on screen), and what
	// NVDA says of it with no window open.
	events := []struct {
		name string
		code func(n int) string
		want func(n int) string
	}{
		{"live region", func(n int) string {
			return fmt.Sprintf(`document.getElementById('live').textContent = 'Saved %d items'`, n)
		},
			func(n int) string { return fmt.Sprintf("Saved %d items", n) }},
		{"role=alert", func(n int) string {
			return fmt.Sprintf(`document.getElementById('al').innerHTML = '<div role="alert">Connection lost %d</div>'`, n)
		}, func(n int) string { return fmt.Sprintf("Connection lost %d", n) }},
		{"ariaNotify", func(n int) string { return fmt.Sprintf(`document.ariaNotify('Draft %d saved')`, n) },
			func(n int) string { return fmt.Sprintf("Draft %d saved", n) }},
		{"progress bar", func(n int) string {
			return fmt.Sprintf(`document.getElementById('p').setAttribute('aria-valuenow', '%d')`, n)
		},
			func(n int) string { return fmt.Sprintf("(sound: progress beep %d%%)", n) }},
		{"form submit", func(int) string { return `document.querySelector('form').requestSubmit()` },
			func(int) string { return "Please fill out this field." }},
	}
	reset := func() {
		t.Helper()
		do(t, b, js(`scrollTo(0, 0); document.body.innerHTML = `+fmt.Sprintf("%q", page)))
		heardBoth(t, b, "", 500*time.Millisecond)
	}
	// fire runs code from a page timer, opening NVDA's window by open
	// first, and returns what each reader heard after.
	fire := func(code, open string) (vo, nvda []string) {
		t.Helper()
		do(t, b, js(`setTimeout(() => { `+code+` }, 700)`))
		if open != "" {
			browseStep(t, b, press(open))
		}
		return heardBoth(t, b, "", 2000*time.Millisecond)
	}
	for _, w := range []struct{ name, open string }{{"Elements List", "NVDA+F7"}, {"settings dialog", "NVDA+Control+G"}} {
		for i, ev := range events {
			if ev.name == "ariaNotify" && !ariaNotify {
				continue
			}
			n := 10*i + 20
			reset()
			voClosed, nvdaClosed := fire(ev.code(n), "")
			if !slices.Contains(nvdaClosed, ev.want(n)) {
				t.Errorf("%s, no window: NVDA %q, want %q", ev.name, nvdaClosed, ev.want(n))
			}
			reset()
			vo, nvda := fire(ev.code(n+1), w.open)
			if len(nvda) != 0 {
				// The form submit's too: the validation message's alert event
				// and the page's focus moving to the field (gainFocus) are
				// dropped.
				t.Errorf("%s with %s open: NVDA %q, want nothing", ev.name, w.name, nvda)
			}
			want := voClosed
			if ev.name == "ariaNotify" || ev.name == "live region" || ev.name == "role=alert" {
				want = slices.Clone(voClosed)
				for j, s := range want {
					want[j] = strings.ReplaceAll(s, fmt.Sprint(n), fmt.Sprint(n+1))
				}
			}
			if ev.name == "progress bar" {
				want = nil // VoiceOver says a bar's value only under its cursor
				if len(vo) != len(voClosed) {
					t.Errorf("%s with %s open: VoiceOver %q, without %q", ev.name, w.name, vo, voClosed)
				}
			} else if !reflect.DeepEqual(vo, want) {
				t.Errorf("%s with %s open: VoiceOver %q, want %q", ev.name, w.name, vo, want)
			}
			// Closing the window says nothing of it; fired after, it is
			// spoken.
			closing, _, _ := browseStep(t, b, press("Escape"))
			if slices.ContainsFunc(closing, func(s string) bool { return strings.Contains(s, fmt.Sprint(n+1)) || s == "alert" }) {
				t.Errorf("%s: closing %s said %q", ev.name, w.name, closing)
			}
			if ev.name == "form submit" {
				// The field focused meanwhile is spoken once, as focus comes
				// back to the document; the field is focused already, so the
				// submit fired again is checked with no window above.
				if c := countItem(closing, "Email"); c != 1 {
					t.Errorf("%s: closing %s said %q, want the field once", ev.name, w.name, closing)
				}
				continue
			}
			if _, nvda := fire(ev.code(n+2), ""); !slices.Contains(nvda, ev.want(n+2)) {
				t.Errorf("%s after %s closed: NVDA %q, want %q", ev.name, w.name, nvda, ev.want(n+2))
			}
		}
	}

	// The page's focus moving (a timer's el.focus()) and the focused
	// element's state changing (a timer toggling aria-expanded) while the
	// window is open: NVDA hears nothing then (shouldAcceptEvent drops
	// gainFocus and stateChange; Chromium fires no focus event while its
	// view hasn't the focus), VoiceOver as with no window. Closing it, NVDA
	// says the focus as it is by then, once: the field (switching to focus
	// mode), or the button in its final state.
	focusCases := []struct {
		name, page, setup, code string
		want                    string // the item said once on closing
		mode                    action.NVDAMode
	}{
		{"timer focus", `<h1>Orders</h1><p>Intro</p><label>Email <input id="e"></label>`, "",
			`document.getElementById('e').focus()`, "Email", action.NVDAModeFocus},
		{"timer aria-expanded", `<h1>Orders</h1><button id="m" aria-expanded="false">Menu</button>`,
			`document.getElementById('m').focus()`,
			`const m = document.getElementById('m'); m.setAttribute('aria-expanded', 'true'); m.setAttribute('aria-expanded', 'false'); m.setAttribute('aria-expanded', 'true')`,
			"expanded", action.NVDAModeBrowse},
	}
	for _, w := range []struct{ name, open string }{{"Elements List", "NVDA+F7"}, {"settings dialog", "NVDA+Control+G"}} {
		for _, c := range focusCases {
			setUp := func() {
				t.Helper()
				do(t, b, js(`scrollTo(0, 0); document.activeElement && document.activeElement.blur(); document.body.innerHTML = `+fmt.Sprintf("%q", c.page)))
				heardBoth(t, b, "", 500*time.Millisecond)
				if NVDAMode(b) != action.NVDAModeBrowse {
					browseStep(t, b, press("NVDA+Space"))
				}
				if c.setup != "" {
					do(t, b, js(c.setup))
					heardBoth(t, b, "", 500*time.Millisecond)
				}
			}
			setUp()
			voClosed, nvdaClosed := fire(c.code, "")
			if !slices.Contains(nvdaClosed, c.want) {
				t.Errorf("%s, no window: NVDA %q, want %q", c.name, nvdaClosed, c.want)
			}
			setUp()
			vo, nvda := fire(c.code, w.open)
			if len(nvda) != 0 {
				t.Errorf("%s with %s open: NVDA %q, want nothing", c.name, w.name, nvda)
			}
			if !reflect.DeepEqual(vo, voClosed) {
				t.Errorf("%s with %s open: VoiceOver %q, want %q as with no window", c.name, w.name, vo, voClosed)
			}
			closing, voClosing, _ := browseStep(t, b, press("Escape"))
			if countItem(closing, c.want) != 1 || slices.Contains(closing, "collapsed") {
				t.Errorf("%s: closing %s said %q, want %q once", c.name, w.name, closing, c.want)
			}
			if len(voClosing) != 0 {
				t.Errorf("%s: closing %s, VoiceOver %q", c.name, w.name, voClosing)
			}
			if m := NVDAMode(b); m != c.mode {
				t.Errorf("%s: closing %s left NVDA in %s mode, want %s", c.name, w.name, m, c.mode)
			}
		}
	}

	// Report background progress bars on: the bar beeps with the window
	// open.
	s := preset.NVDADefaults()
	s.ReportBackgroundProgressBars = true
	SetNVDASettings(b, &s)
	reset()
	if _, nvda := fire(`document.getElementById('p').setAttribute('aria-valuenow', '70')`, "NVDA+F7"); !reflect.DeepEqual(nvda, []string{"(sound: progress beep 70%)"}) {
		t.Errorf("background progress bars on, Elements List open: NVDA %q, want the beep", nvda)
	}
	browseStep(t, b, press("Escape"))
}

// countItem is how many of items are item.
func countItem(items []string, item string) int {
	n := 0
	for _, s := range items {
		if s == item {
			n++
		}
	}
	return n
}

// Closing NVDA's window with the page's focus moved to a field meanwhile:
// the document and its line are cut off by the switch to focus mode
// (event_gainFocus cancels speech), and Move to hears the field first, then
// moves the cursor to the element (ElementsListDialog.onAction closes first).
func TestE2ENVDAWindowFocusAfterClose(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	SetVoiceOverHints(b, false)
	const page = `<h1>Orders</h1><a href="#z">Zebra</a><label>Email <input id="e"></label>`
	setUp := func() {
		t.Helper()
		do(t, b, js(`scrollTo(0, 0); document.activeElement && document.activeElement.blur(); document.body.innerHTML = `+fmt.Sprintf("%q", page)))
		heardBoth(t, b, "", 500*time.Millisecond)
		if NVDAMode(b) != action.NVDAModeBrowse {
			browseStep(t, b, press("NVDA+Space"))
		}
		do(t, b, js(`setTimeout(() => document.getElementById('e').focus(), 700)`))
		browseStep(t, b, press("NVDA+F7"))
		heardBoth(t, b, "", 2000*time.Millisecond)
		TakeAnnouncements(b)
	}
	setUp()
	Perform(b, []action.Action{press("Escape")})
	time.Sleep(300 * time.Millisecond)
	said := TakeAnnouncements(b)
	cut := false
	for _, s := range said {
		if s.Text == "Orders" {
			cut = s.NVDACutOff
		}
	}
	if !cut || NVDAMode(b) != action.NVDAModeFocus {
		t.Errorf("Escape: want the line cut off and focus mode, got %+v (mode %s)", said, NVDAMode(b))
	}
	// After the cut, focus mode's _replayFocusEnteredEvents: the root
	// document, a new focus ancestor, then the field. Nothing of Chrome's
	// above the document (its window, its panes) is spoken.
	var after []string
	for _, s := range said {
		if s.NVDA && !s.NVDACutOff && !strings.HasPrefix(s.Text, "(sound:") {
			after = append(after, s.Text)
		}
	}
	if i := slices.Index(after, "Email"); i < 1 || after[i-1] != "document" || slices.ContainsFunc(after, func(s string) bool { return strings.HasSuffix(s, "Google Chrome") }) {
		t.Errorf("Escape: want the document entered before the field, got %q", after)
	}

	// Move to: the field is heard, then cut off by move()'s cancelSpeech, and
	// the link is reported after it.
	setUp()
	Perform(b, []action.Action{press("Alt+M")})
	time.Sleep(300 * time.Millisecond)
	said = TakeAnnouncements(b)
	fieldCut, linkAfter := false, false
	for _, s := range said {
		if s.NVDA && s.Text == "Email" {
			fieldCut = s.NVDACutOff
		}
		if s.NVDA && s.Text == "Zebra" && !s.NVDACutOff {
			linkAfter = true
		}
	}
	if !fieldCut || !linkAfter {
		t.Errorf("Move to: want the field cut off and the link said, got %+v", said)
	}
}
