package session

import (
	"reflect"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// In browse mode NVDA reads a field's description only where its
// getControlFieldSpeech does: any description (a title) by quick navigation
// or focus, with reportObjectDescriptions on; an aria-description by line
// and in say all too, even on a field that is otherwise layout; never one
// that is the field's own text.
func TestE2EBrowseDescriptions(t *testing.T) {
	e2e(t)
	srv := pageServer(t, `<!doctype html><html lang="en"><title>Desc</title>
<p>Start</p>
<p><a href="x" title="Opens PDF">Report</a></p>
<p><button aria-description="beta">Go</button></p>
<p><button aria-describedby="h">Send</button><span id="h" hidden>Send</span></p>
<p aria-description="note">Plain</p>
<p>End</p>
</html>`)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"Control+Home", []string{"Start"}},
		{"ArrowDown", []string{"link", "Report"}},
		{"ArrowDown", []string{"button", "beta", "Go"}},
		{"ArrowDown", []string{"button", "Send"}},
		{"ArrowDown", []string{"note", "Plain"}},
		{"Control+Home", []string{"Start"}},
		{"k", []string{"Report", "link", "Opens PDF"}},
		{"b", []string{"Go", "button", "beta"}},
		{"b", []string{"Send", "button"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(c.key)); !reflect.DeepEqual(nvda, c.want) {
			t.Errorf("%s: NVDA %q, want %q", c.key, nvda, c.want)
		}
	}
	nvda, _, _ := browseStep(t, b, press("Control+Home"), press("NVDA+ArrowDown"))
	got := strings.Join(nvda, "|")
	if !strings.Contains(got, "link|Report|button|beta|Go|button|Send|note|Plain") || strings.Contains(got, "Opens PDF") {
		t.Errorf("say all: NVDA %q", nvda)
	}
}

// A character key with no command in browse mode is kept from the page
// with Windows' default beep (script_trapNonCommandGesture), pressed or
// typed, in every speech mode.
func TestE2EBrowseTrapBeep(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/doc")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	beep := []string{"(sound: default beep)"}
	if nvda, vo, results := browseStep(t, b, press("j")); !reflect.DeepEqual(nvda, beep) || len(vo) != 0 || len(results) != 1 || !strings.Contains(results[0], "beeped") {
		t.Errorf("j: NVDA %q, VoiceOver %q, results %q", nvda, vo, results)
	}
	if nvda, _, _ := browseStep(t, b, action.Action{Type: action.TypeType, Data: action.Typing{Text: "jj"}}); !reflect.DeepEqual(nvda, append(beep, beep...)) {
		t.Errorf("typing jj: NVDA %q", nvda)
	}
	// NVDA+S: on-demand, off, beeps, then talk again.
	for range 4 {
		browseStep(t, b, press("NVDA+s"))
		if nvda, _, _ := browseStep(t, b, press("j")); !reflect.DeepEqual(nvda, beep) {
			t.Errorf("j in speech mode %q: NVDA %q", NVDASpeechMode(b), nvda)
		}
	}
}
