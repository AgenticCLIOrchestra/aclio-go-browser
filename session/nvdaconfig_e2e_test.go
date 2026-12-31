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

	// Within one batch the first press applies the saved configuration, the
	// second does nothing, the third resets to factory defaults, the fourth
	// does nothing.
	wantReset := []string{"Configuration applied", "Configuration restored to factory defaults"}
	expect("NVDA+Control+R three times", wantReset, press("NVDA+Control+r"), press("NVDA+Control+r"), press("NVDA+Control+r"))
	if got := NVDASettings(b); !reflect.DeepEqual(got, preset.NVDADefaults()) {
		t.Errorf("after NVDA+Control+R three times: settings %+v, want NVDA's defaults", got)
	}
	expect("NVDA+Control+R four times", wantReset, press("NVDA+Control+r"), press("NVDA+Control+r"), press("NVDA+Control+r"), press("NVDA+Control+r"))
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

	// The Advanced panel's expired focus speech, speech dictionary regular
	// expression engine, busy document and text paragraph settings, set in
	// the dialog (its warning box checked, the three combo boxes moved by the keys given, the regular expression typed
	// over its selected text): NVDA+Control+C saves them,
	// NVDA+Control+R puts the saved ones back, three presses NVDA's
	// defaults.
	setAdvanced := func(expired, dict, busy, regex string) preset.NVDASettings {
		t.Helper()
		browseStep(t, b, nvdaMode(action.NVDAModeFocus), press("NVDA+Control+V"), press("Shift+Tab"), press("End"), press("Tab"), press("Space"))
		for range 16 {
			browseStep(t, b, press("Tab"))
		}
		browseStep(t, b, press(expired), press("Tab"), press("Tab"), press("Tab"), press(dict), press("Tab"), press(busy))
		for range 5 {
			browseStep(t, b, press("Tab"))
		}
		browseStep(t, b, press(regex), press("Enter"))
		return NVDASettings(b)
	}
	advanced := setAdvanced("End", "End", "ArrowDown", "x")
	if advanced.SpeechDictsUseModernRegex != preset.NVDABoolFlagEnabled {
		t.Fatalf("the Advanced panel's OK: speech dictionary regex %q, want ENABLED", advanced.SpeechDictsUseModernRegex)
	}
	if advanced.CancelExpiredFocusSpeech != preset.NVDAExpiredFocusNo || advanced.LoadChromiumVBufOnBusyState != preset.NVDABoolFlagDisabled || advanced.TextParagraphRegex != "x" {
		t.Fatalf("the Advanced panel's OK: expired focus %d, busy %q, regex %q, speech dictionary regex %q", advanced.CancelExpiredFocusSpeech, advanced.LoadChromiumVBufOnBusyState, advanced.TextParagraphRegex, advanced.SpeechDictsUseModernRegex)
	}
	expect("NVDA+Control+C, Advanced", []string{"Configuration saved"}, press("NVDA+Control+c"))
	if s := setAdvanced("ArrowUp", "ArrowUp", "ArrowDown", "y"); s.SpeechDictsUseModernRegex != preset.NVDABoolFlagDisabled || s.CancelExpiredFocusSpeech != preset.NVDAExpiredFocusYes || s.LoadChromiumVBufOnBusyState != preset.NVDABoolFlagEnabled || s.TextParagraphRegex != "y" {
		t.Fatalf("the Advanced panel's OK again: expired focus %d, busy %q, regex %q, speech dictionary regex %q", s.CancelExpiredFocusSpeech, s.LoadChromiumVBufOnBusyState, s.TextParagraphRegex, s.SpeechDictsUseModernRegex)
	}
	expect("NVDA+Control+R, Advanced", []string{"Configuration applied"}, press("NVDA+Control+r"))
	if got := NVDASettings(b); !reflect.DeepEqual(got, advanced) {
		t.Errorf("NVDA+Control+R, Advanced: settings %+v, want the saved %+v", got, advanced)
	}
	expect("NVDA+Control+R three times, Advanced", []string{"Configuration applied", "Configuration restored to factory defaults"}, press("NVDA+Control+r"), press("NVDA+Control+r"), press("NVDA+Control+r"))
	if got := NVDASettings(b); got.CancelExpiredFocusSpeech != preset.NVDAExpiredFocusDefault || got.LoadChromiumVBufOnBusyState != preset.NVDABoolFlagDefault ||
		got.TextParagraphRegex != preset.NVDADefaultTextParagraphRegex || got.SpeechDictsUseModernRegex != preset.NVDABoolFlagDefault {
		t.Errorf("factory defaults, Advanced: expired focus %d, busy %q, regex %q, speech dictionary regex %q", got.CancelExpiredFocusSpeech, got.LoadChromiumVBufOnBusyState, got.TextParagraphRegex, got.SpeechDictsUseModernRegex)
	}

	// The speech dictionaries: NVDA+Control+C and NVDA+Control+R save and
	// revert which are used (speech.speechDictionaries), not their entries,
	// which are NVDA's .dic files: factory defaults use both again, the
	// entries kept.
	ds := preset.NVDADefaults()
	ds.TemporaryDictionary = []preset.NVDASpeechDictEntry{{Pattern: "world", Replacement: "planet", Type: preset.NVDADictWord}}
	ds.DefaultDictionary = []preset.NVDASpeechDictEntry{{Pattern: "hello", Replacement: "greetings", Type: preset.NVDADictWord}}
	SetNVDASettings(b, &ds)
	do(t, b, js(`document.body.innerHTML = '<p>Hello world</p>'`))
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	top := func(label string, want string) {
		t.Helper()
		expect(label, []string{want}, press("Control+Home"))
	}
	top("dictionaries", "greetings planet")
	uncheckDefault := func() {
		t.Helper()
		browseStep(t, b, press("NVDA+Control+V"), press("Alt+e"), press("Space"), press("Enter"))
		if NVDASettings(b).UseDefaultDictionary {
			t.Fatal("the default dictionary still used after unchecking it")
		}
	}
	uncheckDefault()
	top("default dictionary unchecked", "Hello planet")
	expect("NVDA+Control+R, dictionaries", []string{"Configuration applied"}, press("NVDA+Control+r"))
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	top("NVDA+Control+R, dictionaries", "greetings planet")
	uncheckDefault()
	expect("NVDA+Control+C, dictionaries", []string{"Configuration saved"}, press("NVDA+Control+c"))
	expect("NVDA+Control+R after saving, dictionaries", []string{"Configuration applied"}, press("NVDA+Control+r"))
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	top("NVDA+Control+R after saving, dictionaries", "Hello planet")
	browseStep(t, b, press("NVDA+Control+r"), press("NVDA+Control+r"), press("NVDA+Control+r"))
	if got := NVDASettings(b); !got.UseDefaultDictionary || !got.UseVoiceDictionary || !reflect.DeepEqual(got.DefaultDictionary, ds.DefaultDictionary) || !reflect.DeepEqual(got.TemporaryDictionary, ds.TemporaryDictionary) {
		t.Errorf("factory defaults, dictionaries: default %v, voice %v, entries %+v, %+v; want both used, the entries kept", got.UseDefaultDictionary, got.UseVoiceDictionary, got.DefaultDictionary, got.TemporaryDictionary)
	}
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	top("factory defaults, dictionaries", "greetings planet")

	// The user symbol pronunciations are NVDA's symbols-<locale>.dic, which
	// the symbol pronunciation dialog's OK writes, not nvda.ini:
	// NVDA+Control+C doesn't save them, NVDA+Control+R (factory defaults
	// too) keeps them.
	do(t, b, js(`document.body.innerHTML = '<p>Item #1</p>'`))
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	top("built-in #", "Item number 1")
	user := map[string][]preset.NVDAUserSymbol{"en": {{Symbol: "#", Replacement: "hash"}}}
	b.announcer.mu.Lock()
	b.nvda.settings.UserSymbols = user // as the dialog's OK leaves them
	b.announcer.mu.Unlock()
	top("the user's #", "Item hash 1")
	expect("NVDA+Control+R, user symbols", []string{"Configuration applied"}, press("NVDA+Control+r"))
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	top("NVDA+Control+R, user symbols", "Item hash 1")
	browseStep(t, b, press("NVDA+Control+r"), press("NVDA+Control+r"), press("NVDA+Control+r"))
	if got := NVDASettings(b).UserSymbols; !reflect.DeepEqual(got, user) {
		t.Errorf("factory defaults, user symbols: %+v, want %+v kept", got, user)
	}
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	top("factory defaults, user symbols", "Item hash 1")

	// The screen curtain's warnOnLoad and playToggleSounds are the preset's
	// (both off here): the curtain goes on at once and silently. The
	// Privacy and Security panel turns the sounds on (OK); NVDA+Control+R
	// puts the preset's back, the temporary curtain going off silently.
	cs := preset.NVDADefaults()
	cs.ScreenCurtainWarnOnLoad, cs.ScreenCurtainPlayToggleSounds = false, false
	cs.Gestures = map[string]string{"kb:nvda+alt+f9": "activatePrivacyAndSecuritySettings"}
	SetNVDASettings(b, &cs)
	expect("NVDA+Control+Escape, silent", []string{"Temporary Screen curtain, enabled until next restart"}, press("NVDA+Control+Escape"))
	browseStep(t, b, press("NVDA+Alt+F9"), press("Tab"))
	expect("Play sound when toggling Screen Curtain", []string{"Play sound when toggling Screen Curtain", "check box", "not checked", "Alt plus P"}, press("Tab"))
	browseStep(t, b, press("Space"), press("Enter"))
	if got := NVDASettings(b); !got.ScreenCurtainPlayToggleSounds || got.ScreenCurtainWarnOnLoad {
		t.Errorf("the panel's OK: playToggleSounds %v, warnOnLoad %v; want on, off", got.ScreenCurtainPlayToggleSounds, got.ScreenCurtainWarnOnLoad)
	}
	// Both presses in one batch: the second counts as a repeat.
	expect("NVDA+Control+Escape twice, with sound", []string{"(sound: screen curtain off)", "Screen curtain disabled", "(sound: screen curtain on)", "Screen curtain enabled"}, press("NVDA+Control+Escape"), press("NVDA+Control+Escape"))
	expect("NVDA+Control+R, screen curtain", []string{"Configuration applied"}, press("NVDA+Control+r"))
	if got := NVDASettings(b); got.ScreenCurtainPlayToggleSounds || got.ScreenCurtainWarnOnLoad || b.nvda.curtain.running {
		t.Errorf("NVDA+Control+R, screen curtain: playToggleSounds %v, warnOnLoad %v, running %v; want the preset's, the curtain off",
			got.ScreenCurtainPlayToggleSounds, got.ScreenCurtainWarnOnLoad, b.nvda.curtain.running)
	}
}

// NVDA's synthesizer is speech.synth: chosen in the Select Synthesizer
// dialog (NVDA+Control+S), No speech silences NVDA (its sounds and
// VoiceOver still heard) until NVDA+Control+R goes back to the saved
// OneCore; saved with NVDA+Control+C, NVDA+Control+R keeps No speech, and
// factory defaults are OneCore's.
func TestE2ENVDAConfigurationRevertSynth(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<p>Hello</p><button>Go</button>'`))
	TakeAnnouncements(b)
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	expect := func(label string, want []string, as ...action.Action) {
		t.Helper()
		if nvda, _, _ := browseStep(t, b, as...); !reflect.DeepEqual(nvda, want) {
			t.Errorf("%s: NVDA %q, want %q", label, nvda, want)
		}
	}
	noSpeech := func() {
		t.Helper()
		browseStep(t, b, press("NVDA+Control+s"), press("End"))
		expect("No speech chosen", []string{}, press("Enter"))
		if synthOf(b.nvda) != synthSilence {
			t.Fatalf("synthesizer %v, want No speech", synthOf(b.nvda))
		}
	}
	noSpeech()
	expect("the top line with No speech", []string{}, press("Control+Home"))
	expect("NVDA+Control+R", []string{"Configuration applied"}, press("NVDA+Control+r"))
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	expect("the top line, OneCore again", []string{"Hello"}, press("Control+Home"))

	// VoiceOver isn't silenced: in focus mode it says what NVDA doesn't.
	noSpeech()
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	if nvda, vo, _ := browseStep(t, b, press("Tab")); len(nvda) != 0 || len(vo) == 0 {
		t.Errorf("Tab with No speech: NVDA %q, VoiceOver %q; want VoiceOver alone", nvda, vo)
	}
	expect("NVDA+Control+C with No speech", []string{}, press("NVDA+Control+c"))
	expect("NVDA+Control+R with No speech saved", []string{}, press("NVDA+Control+r"))
	if synthOf(b.nvda) != synthSilence {
		t.Errorf("after NVDA+Control+R: synthesizer %v, want the saved No speech", synthOf(b.nvda))
	}
	// Repeats count only within one batch: the first press reverts to the saved
	// configuration silently, the third restores the factory defaults.
	expect("factory defaults", []string{"Configuration restored to factory defaults"}, press("NVDA+Control+r"), press("NVDA+Control+r"), press("NVDA+Control+r"))
	if synthOf(b.nvda) != synthOneCore {
		t.Errorf("factory defaults: synthesizer %v, want OneCore", synthOf(b.nvda))
	}
}
