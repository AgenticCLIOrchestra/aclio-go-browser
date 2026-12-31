package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA cuts itself off within a batch of actions: a key it gets cancels what
// it was saying, and focus moving on cancels the focus speech it left; a
// wait lets speech finish, and live region speech isn't cut by focus
// moving. Cut-off items stay, marked.
func TestE2ESpeechCutOff(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/form")
	// heard is NVDA's items from the batch, each with whether it was cut off.
	heard := func(as ...action.Action) map[string]bool {
		t.Helper()
		do(t, b, as...)
		out := map[string]bool{}
		for _, a := range TakeAnnouncements(b) {
			if a.NVDA {
				out[a.Text] = out[a.Text] || a.NVDACutOff
			}
			if !a.NVDA && a.NVDACutOff {
				t.Errorf("%q: VoiceOver's alone, marked cut off", a.Text)
			}
		}
		return out
	}
	expect := func(label string, got map[string]bool, cut, whole []string) {
		t.Helper()
		for _, s := range cut {
			if c, ok := got[s]; !ok || !c {
				t.Errorf("%s: %q heard %v, cut off %v; want cut off (all: %v)", label, s, ok, c, got)
			}
		}
		for _, s := range whole {
			if c, ok := got[s]; !ok || c {
				t.Errorf("%s: %q heard %v, cut off %v; want heard whole (all: %v)", label, s, ok, c, got)
			}
		}
	}
	reset := func() {
		t.Helper()
		do(t, b, js(`document.activeElement && document.activeElement.blur()`))
		TakeAnnouncements(b)
	}

	// from puts focus on the first field, its speech taken.
	// from puts focus before the links, its speech taken.
	from := func() {
		t.Helper()
		do(t, b, js(`document.getElementById('a').focus()`))
		TakeAnnouncements(b)
	}
	from()
	expect("Tab, Tab", heard(press("Tab"), press("Tab")), []string{"Second"}, []string{"Save"})
	from()
	expect("Tab, wait, Tab", heard(press("Tab"), action.Action{Type: action.TypeWait, Data: action.Wait{Milliseconds: 300}}, press("Tab")),
		nil, []string{"Second", "Save"})

	// A modifier alone cancels too (Control is how NVDA users stop it).
	for _, k := range []string{"Control", "Alt", "Insert"} {
		from()
		expect("Tab, "+k, heard(press("Tab"), press(k)), []string{"Second"}, nil)
		if k == "Alt" {
			// Alt alone also focuses Chrome's app menu button (chromeui.go):
			// Escape gives focus back to the page.
			do(t, b, press("Escape"))
		}
	}
	// Shift alone pauses: cut off, unless Shift resumes it before NVDA says
	// anything new or cancels its speech.
	from()
	expect("Tab, Shift", heard(press("Tab"), press("Shift")), []string{"Second"}, nil)
	from()
	expect("Tab, Shift, Shift", heard(press("Tab"), press("Shift"), press("Shift")), nil, []string{"Second"})
	from()
	expect("Tab, Shift, Tab", heard(press("Tab"), press("Shift"), press("Tab")), []string{"Second"}, []string{"Save"})
	from()
	expect("Tab, Shift, Control, Shift", heard(press("Tab"), press("Shift"), press("Control"), press("Shift")), []string{"Second"}, nil)

	// Typing: each key cuts off the echo of the one before.
	from()
	expect("typing", heard(typeText("#a", "xy")), []string{"x"}, []string{"y"})
	// An NVDA+ key NVDA has no command for cuts off too, and types its key
	// in the field without the NVDA key.
	from()
	expect("Tab, NVDA+h", heard(press("Tab"), press("NVDA+h")), []string{"Second"}, []string{"h"})

	// Focus moved twice by the page: the first element's speech is cut off.
	reset()
	expect("focus, focus", heard(js(`document.getElementById('a').focus(); document.getElementById('b').focus()`)),
		[]string{"First"}, []string{"Second"})

	// A live region: focus moving doesn't cut it off, a key does.
	do(t, b, js(`document.body.insertAdjacentHTML('beforeend', '<div role="status" id="st"></div>')`))
	reset()
	expect("live, then focus", heard(js(`document.getElementById('st').textContent = 'Saved'; setTimeout(() => document.getElementById('a').focus(), 0)`)),
		nil, []string{"Saved", "First"})
	expect("live, then a key", heard(js(`document.getElementById('st').textContent = 'Saved again'`), press("Tab")),
		[]string{"Saved again"}, []string{"Second"})

	// The agent's view: marked in NVDA's feed.
	from()
	do(t, b, press("Tab"), press("Tab"))
	got := preset.DescribeAnnouncement(preset.State{Announcement: TakeAnnouncements(b)})
	if lines := strings.Split(got, "\n"); !slices.Contains(lines, "- Second (cut off)") || !slices.Contains(lines, "- Save") {
		t.Errorf("described:\n%s", got)
	}

	// "Attempt to cancel speech for expired focus events:" No: focus moving
	// on no longer cuts off the focus speech it left; a key still does.
	s := preset.NVDADefaults()
	s.CancelExpiredFocusSpeech = preset.NVDAExpiredFocusNo
	SetNVDASettings(b, &s)
	reset()
	expect("focus, focus, No", heard(js(`document.getElementById('a').focus(); document.getElementById('b').focus()`)),
		nil, []string{"First", "Second"})
	from()
	expect("Tab, Tab, No", heard(press("Tab"), press("Tab")), []string{"Second"}, []string{"Save"})
	from()
	expect("Tab, Shift, No", heard(press("Tab"), press("Shift")), []string{"Second"}, nil)
	s.CancelExpiredFocusSpeech = preset.NVDAExpiredFocusYes
	SetNVDASettings(b, &s)
	reset()
	expect("focus, focus, Yes", heard(js(`document.getElementById('a').focus(); document.getElementById('b').focus()`)),
		[]string{"First"}, []string{"Second"})
}

// Which keys cancel NVDA's speech: any but Shift (which pauses it) or a
// volume key, a modifier alone included.
func TestCancelsSpeech(t *testing.T) {
	for k, want := range map[string]bool{
		"Tab": true, "a": true, "Enter": true, "NVDA+t": true, "Control+c": true, "Shift+Tab": true,
		"Control": true, "Alt": true, "Meta": true, "NVDA": true, "Insert": true, "CapsLock": true,
		"Shift": false, "Control+Shift": false, "AudioVolumeUp": false,
	} {
		if got := cancelsSpeech(preset.NVDADefaults(), parseKey(k), false); got != want {
			t.Errorf("cancelsSpeech(%q) = %v, want %v", k, got, want)
		}
	}
}

// With speechInterruptForCharacters off, a character key (Shift at most)
// and a toggle key don't cancel NVDA's speech, a command key (Control or
// Alt alone too) still does, and Shift doesn't pause it either;
// with speechInterruptForEnter off, Enter doesn't. In input help every key
// does.
func TestCancelsSpeechSettings(t *testing.T) {
	noChars := preset.NVDADefaults()
	noChars.SpeechInterruptForCharacters = false
	noEnter := preset.NVDADefaults()
	noEnter.SpeechInterruptForEnter = false
	for _, c := range []struct {
		s    preset.NVDASettings
		key  string
		want bool
	}{
		{noChars, "a", false}, {noChars, "Shift+a", false}, {noChars, "Space", false}, {noChars, ",", false},
		{noChars, "CapsLock", false}, {noChars, "NumLock", false}, {noChars, "Shift+CapsLock", false}, {noChars, "Control+NumLock", false},
		{noChars, "Alt+ScrollLock", false}, {preset.NVDADefaults(), "Shift+CapsLock", true},
		{noChars, "Tab", true}, {noChars, "Enter", true}, {noChars, "Control+c", true}, {noChars, "NVDA+t", true}, {noChars, "ArrowDown", true},
		{noEnter, "Enter", false}, {noEnter, "Shift+Enter", false}, {noEnter, "NumpadEnter", false},
		{noEnter, "a", true}, {noEnter, "Tab", true},
		{noChars, "Control", true}, {noChars, "Alt", true}, {noChars, "NVDA", true}, {noChars, "Insert", true}, {noChars, "Shift", false},
	} {
		if got := cancelsSpeech(c.s, parseKey(c.key), false); got != c.want {
			t.Errorf("cancelsSpeech(characters %v, Enter %v, %q) = %v, want %v",
				c.s.SpeechInterruptForCharacters, c.s.SpeechInterruptForEnter, c.key, got, c.want)
		}
	}
	if !cancelsSpeech(noChars, parseKey("a"), true) {
		t.Error("a key in input help doesn't cancel speech")
	}
	if !cancelsSpeech(preset.NVDADefaults(), parseKey("Shift"), true) || pausesSpeech(preset.NVDADefaults(), parseKey("Shift"), true) {
		t.Error("Shift in input help doesn't cancel speech")
	}
	for _, c := range []struct {
		s    preset.NVDASettings
		key  string
		want bool
	}{
		{preset.NVDADefaults(), "Shift", true}, {preset.NVDADefaults(), "Control+Shift", true},
		{preset.NVDADefaults(), "Control", false}, {preset.NVDADefaults(), "Shift+a", false}, {noChars, "Shift", false},
	} {
		if got := pausesSpeech(c.s, parseKey(c.key), false); got != c.want {
			t.Errorf("pausesSpeech(characters %v, %q) = %v, want %v", c.s.SpeechInterruptForCharacters, c.key, got, c.want)
		}
	}

	// "Attempt to cancel speech for expired focus events:": Default (Yes)
	// and Yes cut off the focus speech of an element focus left in the
	// batch, as focus moves on (an element, NVDA's own focus, or the
	// document); No (_shouldCancelExpiredFocusEvents false) leaves it whole.
	// Keys and Shift are as before either way.
	for _, c := range []struct {
		v   preset.NVDAExpiredFocusSpeech
		cut bool
	}{{preset.NVDAExpiredFocusDefault, true}, {preset.NVDAExpiredFocusYes, true}, {preset.NVDAExpiredFocusNo, false}} {
		for name, next := range map[string]func(a *announcer){
			"element":      func(a *announcer) { noteFocusSpeech(a, 2, 1, true) },
			"NVDA's focus": func(a *announcer) { noteFocusSpeechNVDA(a, 2, 1) },
			"the document": func(a *announcer) { cutExpiredFocusNVDA(a, nil) },
		} {
			a := &announcer{nvda: nvdaOf(&Browser{}), batching: true}
			a.nvda.settings.CancelExpiredFocusSpeech = c.v
			a.said = []preset.Announcement{{Text: "First", NVDA: true}}
			a.focusSpans = []focusSpan{{from: 0, to: 1, node: 1}}
			a.said = append(a.said, preset.Announcement{Text: "Second", NVDA: true})
			next(a)
			if a.said[0].NVDACutOff != c.cut || a.said[1].NVDACutOff {
				t.Errorf("cancelExpiredFocusSpeech %d, focus moving to %s: first cut off %v, second %v; want %v, false",
					c.v, name, a.said[0].NVDACutOff, a.said[1].NVDACutOff, c.cut)
			}
		}
		s := preset.NVDADefaults()
		s.CancelExpiredFocusSpeech = c.v
		if !cancelsSpeech(s, parseKey("Tab"), false) || !pausesSpeech(s, parseKey("Shift"), false) {
			t.Errorf("cancelExpiredFocusSpeech %d changed what keys do", c.v)
		}
	}
}

// VoiceOver cuts itself off within a batch too, marked apart from NVDA:
// focus landing on another item, a typed key and a high-priority (assertive)
// announcement cut off what it was still saying; a polite one is queued,
// and a wait lets speech finish. NVDA's marking stays its own.
func TestE2EVoiceOverSpeechCutOff(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Links</title>
<button id="start">Start</button>
<p><a href="#one" id="one">One</a> <a href="#two" id="two">Two</a></p>
<input id="n" aria-label="Name">
<div aria-live="assertive" id="as"></div><div aria-live="polite" id="po"></div>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	// heard is each reader's items from the batch, with whether that reader
	// cut it off.
	heard := func(as ...action.Action) (vo, nvda map[string]bool) {
		t.Helper()
		do(t, b, as...)
		vo, nvda = map[string]bool{}, map[string]bool{}
		for _, a := range TakeAnnouncements(b) {
			if a.VoiceOver {
				vo[a.Text] = vo[a.Text] || a.VoiceOverCutOff
			} else if a.VoiceOverCutOff {
				t.Errorf("%q: NVDA's alone, marked cut off for VoiceOver", a.Text)
			}
			if a.NVDA {
				nvda[a.Text] = nvda[a.Text] || a.NVDACutOff
			}
		}
		return vo, nvda
	}
	expect := func(label string, got map[string]bool, cut, whole []string) {
		t.Helper()
		for _, s := range cut {
			if c, ok := got[s]; !ok || !c {
				t.Errorf("%s: %q heard %v, cut off %v; want cut off (all: %v)", label, s, ok, c, got)
			}
		}
		for _, s := range whole {
			if c, ok := got[s]; !ok || c {
				t.Errorf("%s: %q heard %v, cut off %v; want heard whole (all: %v)", label, s, ok, c, got)
			}
		}
	}
	reset := func() {
		t.Helper()
		do(t, b, js(`document.activeElement && document.activeElement.blur()`))
		TakeAnnouncements(b)
	}
	// from puts focus before the links, its speech taken.
	from := func() {
		t.Helper()
		do(t, b, js(`document.getElementById('start').focus()`))
		TakeAnnouncements(b)
	}
	from()
	vo, nvda := heard(press("Tab"), press("Tab"))
	expect("Tab, Tab: VoiceOver", vo, []string{"One"}, []string{"Two"})
	expect("Tab, Tab: NVDA", nvda, []string{"One"}, []string{"Two"})
	from()
	vo, _ = heard(press("Tab"), action.Action{Type: action.TypeWait, Data: action.Wait{Milliseconds: 300}}, press("Tab"))
	expect("Tab, wait, Tab", vo, nil, []string{"One", "Two"})

	// The agent's view: marked in VoiceOver's feed.
	from()
	do(t, b, press("Tab"), press("Tab"))
	got := preset.DescribeAnnouncement(preset.State{Announcement: TakeAnnouncements(b)})
	vop, _, _ := strings.Cut(got, "NVDA said")
	if lines := strings.Split(vop, "\n"); !slices.Contains(lines, "- One (cut off)") || !slices.Contains(lines, "- Two") {
		t.Errorf("described:\n%s", got)
	}

	// An assertive region cuts off the focus speech in progress; a polite
	// one is queued after it.
	reset()
	vo, nvda = heard(js(`document.getElementById('one').focus(); setTimeout(() => document.getElementById('as').textContent = 'Error', 0)`))
	expect("assertive: VoiceOver", vo, []string{"One"}, []string{"Error"})
	expect("assertive: NVDA", nvda, nil, []string{"One", "Error"})
	reset()
	vo, _ = heard(js(`document.getElementById('two').focus(); setTimeout(() => document.getElementById('po').textContent = 'Saved', 0)`))
	expect("polite", vo, nil, []string{"Two", "Saved"})

	// During a Read All (VO+A) of the same batch, VoiceOver drops a polite
	// region's change: it says nothing for it, and the result says so. NVDA,
	// which VO+A never reaches, speaks it as before. An assertive one still
	// cuts the Read All off and is spoken.
	from()
	p := Perform(b, []action.Action{press("VO+A"), js(`setTimeout(() => document.getElementById('po').textContent = 'Queued', 0)`)})
	readAll := TakeAnnouncements(b)
	vo, nvda = map[string]bool{}, map[string]bool{}
	for _, a := range readAll {
		if a.VoiceOver {
			vo[a.Text] = vo[a.Text] || a.VoiceOverCutOff
		}
		if a.NVDA {
			nvda[a.Text] = nvda[a.Text] || a.NVDACutOff
		}
	}
	if _, ok := vo["Queued"]; ok || len(vo) == 0 {
		t.Errorf("VO+A, polite: VoiceOver %v, want its Read All without Queued", vo)
	}
	for s, c := range vo {
		if c {
			t.Errorf("VO+A, polite: VoiceOver's %q cut off (all: %v)", s, vo)
		}
	}
	b.announcer.mu.Lock()
	var notes, hist []string
	if b.announcer.vo != nil {
		notes = slices.Clone(b.announcer.vo.notifications)
		hist = slices.Clone(b.announcer.vo.history)
	}
	b.announcer.mu.Unlock()
	if !slices.Contains(hist, "Queued") || slices.Contains(notes, "Queued") {
		t.Errorf("VO+A, polite: braille history %q, VO+N %q, want Queued in the history alone", hist, notes)
	}
	expect("VO+A, polite: NVDA", nvda, nil, []string{"Queued"})
	if len(nvda) != 1 {
		t.Errorf("VO+A, polite: NVDA %v, want Queued alone", nvda)
	}
	if r := p[1].Result; r == nil || !strings.Contains(*r, `VoiceOver dropped "Queued"`) {
		t.Errorf("VO+A, polite: result %v, want it to say VoiceOver dropped Queued", r)
	}
	from()
	vo, _ = heard(press("VO+A"), js(`setTimeout(() => document.getElementById('as').textContent = 'Failed', 0)`))
	expect("VO+A, assertive", vo, []string{"Start"}, []string{"Failed"})

	// Typing: each key cuts off the echo of the one before.
	do(t, b, js(`document.getElementById('n').focus()`))
	TakeAnnouncements(b)
	vo, _ = heard(typeText("#n", "xy"))
	expect("typing", vo, []string{"x"}, []string{"y"})

	// Arrowing in a field: each echo cuts off the one before.
	do(t, b, js(`const n = document.getElementById('n'); n.value = 'abcd'; n.focus(); n.setSelectionRange(4, 4)`))
	TakeAnnouncements(b)
	vo, _ = heard(press("ArrowLeft"), press("ArrowLeft"), press("ArrowLeft"))
	expect("arrowing", vo, []string{"d", "c"}, []string{"b"})
}
