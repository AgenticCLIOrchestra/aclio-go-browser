package session

import (
	"encoding/binary"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

const mediaPage = `<!doctype html><title>Media</title>
<p><button id="start">Start</button></p>
<video controls aria-label="Intro" src="/silence.wav" width="300" height="150"></video>
<p><button id="after">After</button></p>`

// silenceWAV is three seconds of silent 8 kHz mono 8-bit PCM: something
// Chromium plays, so its media controls are enabled.
func silenceWAV() []byte {
	const rate, n = 8000, 3 * 8000
	b := make([]byte, 44+n)
	copy(b, "RIFF")
	binary.LittleEndian.PutUint32(b[4:], 36+n)
	copy(b[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(b[16:], 16) // PCM header size
	binary.LittleEndian.PutUint16(b[20:], 1)  // PCM
	binary.LittleEndian.PutUint16(b[22:], 1)  // mono
	binary.LittleEndian.PutUint32(b[24:], rate)
	binary.LittleEndian.PutUint32(b[28:], rate) // bytes per second
	binary.LittleEndian.PutUint16(b[32:], 1)    // block align
	binary.LittleEndian.PutUint16(b[34:], 8)    // bits per sample
	copy(b[36:], "data")
	binary.LittleEndian.PutUint32(b[40:], n)
	for i := 44; i < len(b); i++ {
		b[i] = 128 // silence
	}
	return b
}

// Chrome's focus in a <video controls>'s media controls: Tab focuses the
// video (a grouping to NVDA), then its play button, in its user agent
// shadow tree, which NVDA has as its focus (the grouping it was on isn't
// entered again); Space plays it, the button's new name ("pause") spoken
// as a name change, the space not echoed (a button isn't an edit
// control); Tab goes on to the time scrubber, a slider with its
// description. The names, values and description are Chrome's. VoiceOver
// follows Chrome's focus too: each control in its words, with its hint,
// the new name as a change of its focus.
func TestE2ENVDAMediaControls(t *testing.T) {
	e2e(t)
	wav := silenceWAV()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/silence.wav" {
			w.Header().Set("Content-Type", "audio/wav")
			w.Write(wav) //nolint:errcheck // the test page's media
			return
		}
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, mediaPage)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	if _, err := b.active.Evaluate(`() => new Promise((ok) => { const v = document.querySelector('video'); if (v.readyState >= 1) ok(); else v.addEventListener('loadedmetadata', ok, { once: true }); })`); err != nil {
		t.Fatal(err)
	}
	if err := b.active.Focus("#start"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	voOn := func(when, role, name string) {
		t.Helper()
		b.announcer.mu.Lock()
		f := voFocused(b.announcer)
		b.announcer.mu.Unlock()
		if f == nil || derefString(f.Role) != role || derefString(f.Name) != name {
			t.Errorf("%s: VoiceOver's focus %+v, want the video's %s %q", when, f, role, name)
		}
	}
	nvda, vo, _ := browseStep(t, b, press("Tab"))
	if want := []string{"Intro", "grouping"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("Tab to the video: NVDA %q, want %q", nvda, want)
	}
	// VoiceOver with Chrome: a named video is its name, "group"
	// (TetraLogical), then where it is.
	if want := []string{"Intro", "group", onPage("group")}; !reflect.DeepEqual(vo, want) {
		t.Errorf("Tab to the video: VoiceOver %q, want %q", vo, want)
	}
	nvda, vo, _ = browseStep(t, b, press("Tab"))
	play := chromeFocus(t, b, "Video")
	if want, wantVO := []string{play.name, "button"}, []string{play.name, "button", onIn("button", "group"), buttonHint}; play.role != "button" || play.name != "play" || !reflect.DeepEqual(nvda, want) || !reflect.DeepEqual(vo, wantVO) {
		t.Errorf("Tab to the play button (Chrome's %+v): NVDA %q VoiceOver %q, want NVDA %q, VoiceOver %q", play, nvda, vo, want, wantVO)
	}
	voOn("on the play button", "button", "play")
	nvda, vo, _ = browseStep(t, b, press("Space"))
	pause := chromeFocus(t, b, "Video")
	if want := []string{pause.name}; pause.name != "pause" || !reflect.DeepEqual(nvda, want) || !reflect.DeepEqual(vo, want) {
		t.Errorf("Space (Chrome's %+v): NVDA %q VoiceOver %q, want both %q", pause, nvda, vo, want)
	}
	if paused, err := b.active.Evaluate(`() => document.querySelector('video').paused`); err != nil || paused != false {
		t.Errorf("Space: the video's paused %v (err %v), want playing", paused, err)
	}
	nvda, vo, _ = browseStep(t, b, press("Space"))
	if want := []string{"play"}; !reflect.DeepEqual(nvda, want) || !reflect.DeepEqual(vo, want) {
		t.Errorf("Space again: NVDA %q VoiceOver %q, want both %q", nvda, vo, want)
	}
	nvda, vo, _ = browseStep(t, b, press("Tab"))
	scrubber := chromeFocus(t, b, "Video")
	want := []string{scrubber.name, "slider", scrubber.value, scrubber.description}
	wantVO := []string{scrubber.name, scrubber.value, "slider", scrubber.description, voSoundInteract, onIn("slider", "group"), // Tab interacts with the slider (vo2753)
		"To begin interacting with this slider, press Control-Option-Shift-Down Arrow."}
	if scrubber.role != "slider" || scrubber.description == "" || !reflect.DeepEqual(nvda, want) || !reflect.DeepEqual(vo, wantVO) {
		t.Errorf("Tab to the time scrubber (Chrome's %+v): NVDA %q VoiceOver %q, want NVDA %q, VoiceOver %q", scrubber, nvda, vo, want, wantVO)
	}
	voOn("on the time scrubber", "slider", scrubber.name)
	if fe, err := Focused(b); err != nil || fe == nil || fe.ChromeRole != "Video" {
		t.Errorf("on the time scrubber: Focused %+v, err %v, want the video", fe, err)
	}
	if err := b.active.Focus("#after"); err != nil {
		t.Fatal(err)
	}
	if nvda, _, _ := browseStep(t, b); !reflect.DeepEqual(nvda, []string{"After", "button"}) {
		t.Errorf("out of the video: NVDA %q, want %q", nvda, []string{"After", "button"})
	}
}
