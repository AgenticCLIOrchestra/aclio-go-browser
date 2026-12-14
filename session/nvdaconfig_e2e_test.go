package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA+Control+R goes back to the saved configuration, the preset's to start
// with, and speech to talk mode; NVDA+Control+C saves the current one.
// Pressed three times, NVDA+Control+R resets to NVDA's factory defaults,
// leaving the saved configuration as it was.
func TestE2ENVDAConfigurationRevert(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/doc")
	p := preset.NVDADefaults()
	p.ReportLinks = false // the preset's, not NVDA's defaults
	SetNVDASettings(b, &p)
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	expect := func(label string, want []string, as ...action.Action) {
		t.Helper()
		if nvda, _, _ := browseStep(t, b, as...); !reflect.DeepEqual(nvda, want) {
			t.Errorf("%s: NVDA %q, want %q", label, nvda, want)
		}
	}

	browseStep(t, b, press("NVDA+2"), press("NVDA+p"), press("NVDA+s"))
	if reflect.DeepEqual(NVDASettings(b), p) || NVDASpeechMode(b) == preset.NVDASpeechTalk {
		t.Fatalf("NVDA+2, NVDA+P and NVDA+S changed nothing: %+v, speech %q", NVDASettings(b), NVDASpeechMode(b))
	}
	expect("NVDA+Control+R", []string{"Configuration applied"}, press("NVDA+Control+r"))
	if got := NVDASettings(b); !reflect.DeepEqual(got, p) {
		t.Errorf("after NVDA+Control+R: settings %+v, want the preset's %+v", got, p)
	}
	if NVDASpeechMode(b) != preset.NVDASpeechTalk {
		t.Errorf("after NVDA+Control+R: speech mode %q, want talk", NVDASpeechMode(b))
	}

	// Saved, a change stays.
	browseStep(t, b, press("NVDA+2"))
	changed := NVDASettings(b)
	expect("NVDA+Control+C", []string{"Configuration saved"}, press("NVDA+Control+c"))
	browseStep(t, b, press("NVDA+p"))
	expect("NVDA+Control+R after saving", []string{"Configuration applied"}, press("NVDA+Control+r"))
	if got := NVDASettings(b); !reflect.DeepEqual(got, changed) {
		t.Errorf("after saving and NVDA+Control+R: settings %+v, want the saved %+v", got, changed)
	}

	// The second press does nothing, the third resets to factory defaults,
	// the fourth does nothing.
	expect("NVDA+Control+R twice", []string{}, press("NVDA+Control+r"))
	expect("NVDA+Control+R three times", []string{"Configuration restored to factory defaults"}, press("NVDA+Control+r"))
	if got := NVDASettings(b); !reflect.DeepEqual(got, preset.NVDADefaults()) {
		t.Errorf("after NVDA+Control+R three times: settings %+v, want NVDA's defaults", got)
	}
	expect("NVDA+Control+R four times", []string{}, press("NVDA+Control+r"))
	if got := NVDASettings(b); !reflect.DeepEqual(got, preset.NVDADefaults()) {
		t.Errorf("after NVDA+Control+R four times: settings %+v, want NVDA's defaults", got)
	}
	// The saved configuration is still the one saved.
	browseStep(t, b, press("NVDA+End"))
	expect("NVDA+Control+R after the reset", []string{"Configuration applied"}, press("NVDA+Control+r"))
	if got := NVDASettings(b); !reflect.DeepEqual(got, changed) {
		t.Errorf("NVDA+Control+R after the reset: settings %+v, want the saved %+v", got, changed)
	}

	// In focus mode too.
	browseStep(t, b, nvdaMode(action.NVDAModeFocus), press("NVDA+p"))
	expect("NVDA+Control+R in focus mode", []string{"Configuration applied"}, press("NVDA+Control+r"))
	if got := NVDASettings(b); !reflect.DeepEqual(got, changed) {
		t.Errorf("NVDA+Control+R in focus mode: settings %+v, want the saved %+v", got, changed)
	}

	// And in a message window, as NVDA's other global setting keys.
	browseStep(t, b, press("NVDA+x"), press("NVDA+x"), press("NVDA+p"))
	expect("NVDA+Control+R in a message window", []string{"Configuration applied"}, press("NVDA+Control+r"))
	if got := NVDASettings(b); !reflect.DeepEqual(got, changed) {
		t.Errorf("NVDA+Control+R in a message window: settings %+v, want the saved %+v", got, changed)
	}
	browseStep(t, b, press("Escape"))

	// The Advanced panel's expired focus speech, busy document and text
	// paragraph settings, set in the dialog (its warning box checked, the
	// two combo boxes moved by the keys given, the regular expression typed
	// over its selected text): NVDA+Control+C saves them,
	// NVDA+Control+R puts the saved ones back, three presses NVDA's
	// defaults.
	setAdvanced := func(expired, busy, regex string) preset.NVDASettings {
		t.Helper()
		browseStep(t, b, nvdaMode(action.NVDAModeFocus), press("NVDA+Control+V"), press("Shift+Tab"), press("End"), press("Tab"), press("Space"))
		for range 4 {
			browseStep(t, b, press("Tab"))
		}
		browseStep(t, b, press(expired), press("Tab"), press("Tab"), press(busy))
		for range 3 {
			browseStep(t, b, press("Tab"))
		}
		browseStep(t, b, press(regex), press("Enter"))
		return NVDASettings(b)
	}
	advanced := setAdvanced("End", "ArrowDown", "x")
	if advanced.CancelExpiredFocusSpeech != preset.NVDAExpiredFocusNo || advanced.LoadChromiumVBufOnBusyState != preset.NVDABoolFlagDisabled || advanced.TextParagraphRegex != "x" {
		t.Fatalf("the Advanced panel's OK: expired focus %d, busy %q, regex %q", advanced.CancelExpiredFocusSpeech, advanced.LoadChromiumVBufOnBusyState, advanced.TextParagraphRegex)
	}
	expect("NVDA+Control+C, Advanced", []string{"Configuration saved"}, press("NVDA+Control+c"))
	if s := setAdvanced("ArrowUp", "ArrowDown", "y"); s.CancelExpiredFocusSpeech != preset.NVDAExpiredFocusYes || s.LoadChromiumVBufOnBusyState != preset.NVDABoolFlagEnabled || s.TextParagraphRegex != "y" {
		t.Fatalf("the Advanced panel's OK again: expired focus %d, busy %q, regex %q", s.CancelExpiredFocusSpeech, s.LoadChromiumVBufOnBusyState, s.TextParagraphRegex)
	}
	expect("NVDA+Control+R, Advanced", []string{"Configuration applied"}, press("NVDA+Control+r"))
	if got := NVDASettings(b); !reflect.DeepEqual(got, advanced) {
		t.Errorf("NVDA+Control+R, Advanced: settings %+v, want the saved %+v", got, advanced)
	}
	browseStep(t, b, press("NVDA+Control+r"))
	expect("NVDA+Control+R three times, Advanced", []string{"Configuration restored to factory defaults"}, press("NVDA+Control+r"))
	if got := NVDASettings(b); got.CancelExpiredFocusSpeech != preset.NVDAExpiredFocusDefault || got.LoadChromiumVBufOnBusyState != preset.NVDABoolFlagDefault ||
		got.TextParagraphRegex != preset.NVDADefaultTextParagraphRegex {
		t.Errorf("factory defaults, Advanced: expired focus %d, busy %q, regex %q", got.CancelExpiredFocusSpeech, got.LoadChromiumVBufOnBusyState, got.TextParagraphRegex)
	}
}
