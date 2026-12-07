package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA+5, NVDA+6 and NVDA+7 toggle their settings, saying the new state;
// NVDA+U cycles the progress bar output: beep (the default), both, off,
// speak, beep.
func TestSettingKeys(t *testing.T) {
	b := &Browser{}
	b.announcer = &announcer{nvda: nvdaOf(b)}
	press := func(key string) []string {
		b.announcer.said = nil
		if handled, _, _ := nvdaKey(b, key); !handled {
			t.Fatalf("%s not handled", key)
		}
		return preset.NVDASaid(b.announcer.said)
	}
	cases := []struct {
		key  string
		want string
		on   func(preset.NVDASettings) bool
	}{
		{"NVDA+5", "report dynamic content changes off", func(s preset.NVDASettings) bool { return !s.ReportDynamicContentChanges }},
		{"NVDA+5", "report dynamic content changes on", func(s preset.NVDASettings) bool { return s.ReportDynamicContentChanges }},
		{"NVDA+6", "caret moves review cursor off", func(s preset.NVDASettings) bool { return !s.FollowCaret }},
		{"NVDA+6", "caret moves review cursor on", func(s preset.NVDASettings) bool { return s.FollowCaret }},
		{"NVDA+7", "focus moves navigator object off", func(s preset.NVDASettings) bool { return !s.FollowFocus }},
		{"NVDA+7", "focus moves navigator object on", func(s preset.NVDASettings) bool { return s.FollowFocus }},
		{"NVDA+u", "Beep and speak progress bar updates", func(s preset.NVDASettings) bool { return s.ProgressBarOutput == preset.NVDAProgressBoth }},
		{"NVDA+u", "No progress bar updates", func(s preset.NVDASettings) bool { return s.ProgressBarOutput == preset.NVDAProgressOff }},
		{"NVDA+u", "Speak progress bar updates", func(s preset.NVDASettings) bool { return s.ProgressBarOutput == preset.NVDAProgressSpeak }},
		{"NVDA+u", "Beep for progress bar updates", func(s preset.NVDASettings) bool { return s.ProgressBarOutput == preset.NVDAProgressBeep }},
	}
	for i, c := range cases {
		if got := press(c.key); !reflect.DeepEqual(got, []string{c.want}) {
			t.Errorf("%d: %s said %q, want %q", i, c.key, got, c.want)
		}
		if !c.on(NVDASettings(b)) {
			t.Errorf("%d: %s left settings %+v", i, c.key, NVDASettings(b))
		}
	}
}

// SetNVDASettings sets the settings; nil puts NVDA's defaults back.
func TestSetNVDASettings(t *testing.T) {
	b := &Browser{}
	if got := NVDASettings(b); !reflect.DeepEqual(got, preset.NVDADefaults()) {
		t.Errorf("settings before any = %+v, want NVDA's defaults", got)
	}
	s := preset.NVDADefaults()
	s.ReportLinks = false
	SetNVDASettings(b, &s)
	if NVDASettings(b).ReportLinks {
		t.Error("ReportLinks still on")
	}
	SetNVDASettings(b, nil)
	if got := NVDASettings(b); !reflect.DeepEqual(got, preset.NVDADefaults()) {
		t.Errorf("settings after nil = %+v, want NVDA's defaults", got)
	}
}

// A progress bar beeps every percent and speaks every 10 percent, by its
// output mode; a value that isn't a number says nothing. The last values are
// kept by the bar's place on screen, and a bar off screen gets nothing but
// its value when it is the focus.
func TestProgressUpdate(t *testing.T) {
	st := &nvdaState{settings: preset.NVDADefaults()}
	steps := []struct {
		mode  preset.NVDAProgressBarOutput
		value string
		want  []string
	}{
		{preset.NVDAProgressBeep, "10", []string{"(sound: progress beep 10%)"}},
		{preset.NVDAProgressBeep, "10.5", nil}, // less than a percent since the last beep
		{preset.NVDAProgressBeep, "12", []string{"(sound: progress beep 12%)"}},
		{preset.NVDAProgressBoth, "15", []string{"(sound: progress beep 15%)", "15 percent"}},
		{preset.NVDAProgressSpeak, "20", nil}, // 5 percent since it was last spoken
		{preset.NVDAProgressSpeak, "25%", []string{"25 percent"}},
		{preset.NVDAProgressSpeak, "250", []string{"100 percent"}}, // clamped
		{preset.NVDAProgressSpeak, "Loading", nil},
		{preset.NVDAProgressOff, "50", nil},
	}
	here := progressPlace{100, 20}
	onScreen := func() bool { return false }
	at := func(p progressPlace) func() progressPlace { return func() progressPlace { return p } }
	for i, s := range steps {
		st.settings.ProgressBarOutput = s.mode
		if got := progressBarChange(nil, st, s.value, false, onScreen, at(here)); !reflect.DeepEqual(got, s.want) {
			t.Errorf("%d: %s %q = %q, want %q", i, s.mode, s.value, got, s.want)
		}
	}
	// The last values are kept by the bar's centre on screen: a bar
	// elsewhere has its own; a bar re-created at the same place, with the
	// same value, doesn't beep again.
	st.settings.ProgressBarOutput = preset.NVDAProgressBeep
	if got := progressBarChange(nil, st, "10", false, onScreen, at(progressPlace{100, 60})); !reflect.DeepEqual(got, []string{"(sound: progress beep 10%)"}) {
		t.Errorf("another bar = %q", got)
	}
	if got := progressBarChange(nil, st, "10", false, onScreen, at(progressPlace{100, 60})); got != nil {
		t.Errorf("a bar re-created at the same place = %q, want nothing", got)
	}

	// Off screen, NVDA neither beeps nor speaks a percentage, nor records
	// it; focused, it speaks the value as any value change of the focus.
	// So it does with output off or a value that isn't a number, and a
	// focused bar that beeps doesn't also speak its value.
	st = &nvdaState{settings: preset.NVDADefaults()}
	offScreen := func() bool { return true }
	noPlace := func() progressPlace {
		t.Error("location asked for a bar NVDA doesn't beep for")
		return progressPlace{}
	}
	if got := progressBarChange(nil, st, "40", false, offScreen, noPlace); got != nil {
		t.Errorf("off screen = %q, want nothing", got)
	}
	if got := progressBarChange(nil, st, "40", true, offScreen, noPlace); !reflect.DeepEqual(got, []string{"40"}) {
		t.Errorf("focused off screen = %q, want the value", got)
	}
	if got := progressBarChange(nil, st, "40", true, onScreen, at(here)); !reflect.DeepEqual(got, []string{"(sound: progress beep 40%)"}) {
		t.Errorf("on screen after off screen = %q, want a beep", got)
	}
	if got := progressBarChange(nil, st, "Step 2", true, onScreen, noPlace); !reflect.DeepEqual(got, []string{"Step 2"}) {
		t.Errorf("focused, not a number = %q, want the value", got)
	}
	st.settings.ProgressBarOutput = preset.NVDAProgressOff
	if got := progressBarChange(nil, st, "60", true, func() bool { t.Error("off screen asked with output off"); return false }, noPlace); !reflect.DeepEqual(got, []string{"60"}) {
		t.Errorf("focused, output off = %q, want the value", got)
	}
	if got := progressBarChange(nil, st, "60", false, onScreen, noPlace); got != nil {
		t.Errorf("output off = %q, want nothing", got)
	}

	// The centre is NVDA's: left + width // 2, top + height // 2, in whole
	// screen pixels; (0, 0) with no location.
	if got, want := progressPlaceOf(screenRect{X: 10.5, Y: 20, W: 101, H: 9.9, OK: true}), (progressPlace{60, 24}); got != want {
		t.Errorf("progressPlaceOf = %v, want %v", got, want)
	}
	if got := progressPlaceOf(screenRect{X: 10, Y: 20}); got != (progressPlace{}) {
		t.Errorf("progressPlaceOf with no location = %v", got)
	}
}

// With passThroughAudioIndication off, NVDA says the mode instead of playing
// its sound.
func TestPassThroughIndication(t *testing.T) {
	b := &Browser{}
	a := &announcer{nvda: nvdaOf(b)}
	b.announcer = a
	b.nvda.mode = action.NVDAModeBrowse
	switchMode(a, a.nvda, action.NVDAModeFocus, true)
	a.nvda.settings.PassThroughAudioIndication = false
	switchMode(a, a.nvda, action.NVDAModeBrowse, false)
	if got, want := preset.NVDASaid(a.said), []string{"(sound: focus mode)", "Browse mode"}; !reflect.DeepEqual(got, want) {
		t.Errorf("NVDA said %q, want %q", got, want)
	}
}

// NVDA+Control+R puts back the saved configuration (the preset's settings,
// keyboard layout and speech modes, then what NVDA+Control+C saved), with
// the synth settings ring's values on Rate and speech in talk mode; pressed
// three times, NVDA's factory defaults. NVDA's settings dialog applies
// without saving.
func TestNVDAConfigurationKeys(t *testing.T) {
	b := &Browser{}
	b.announcer = &announcer{nvda: nvdaOf(b)}
	st := b.nvda
	press := func(key string) []string {
		t.Helper()
		b.announcer.said = nil
		if handled, _, _ := nvdaKey(b, key); !handled {
			t.Fatalf("%s not handled", key)
		}
		return preset.NVDASaid(b.announcer.said)
	}
	p := preset.NVDADefaults()
	p.ReportLinks = false
	modes := []preset.NVDASpeechMode{preset.NVDASpeechTalk, preset.NVDASpeechOff}
	SetNVDASettings(b, &p)
	SetNVDAKeyboardLayout(b, preset.NVDAKeyboardLaptop)
	SetNVDASpeechModes(b, modes)

	// Changes as NVDA's settings dialog (applied, not saved) and the keys
	// make them.
	st.settings.ReportHeadings = false
	st.layout = ""
	st.speechCycle = nil
	press("NVDA+2")
	press("NVDA+Control+ArrowUp") // Rate 55
	press("NVDA+Control+ArrowRight")
	press("NVDA+s")
	if got := press("NVDA+control+r"); !reflect.DeepEqual(got, []string{"Configuration applied"}) {
		t.Errorf("NVDA+Control+R said %q", got)
	}
	if !reflect.DeepEqual(st.settings, p) || st.layout != preset.NVDAKeyboardLaptop || !reflect.DeepEqual(st.speechCycle, modes) || speechOf(st) != preset.NVDASpeechTalk {
		t.Errorf("after NVDA+Control+R: settings %+v, layout %q, speech modes %q, speech %q", st.settings, st.layout, st.speechCycle, speechOf(st))
	}
	if r := ringOf(st); r.rate != 50 || r.current != ringInitial {
		t.Errorf("after NVDA+Control+R: ring %+v, want NVDA's defaults on Rate", *r)
	}

	// The layout is the laptop one again.
	press("NVDA+p")
	press("NVDA+Shift+Control+ArrowUp")
	saved := st.settings
	if got := press("NVDA+control+c"); !reflect.DeepEqual(got, []string{"Configuration saved"}) {
		t.Errorf("NVDA+Control+C said %q", got)
	}
	press("NVDA+Shift+Control+ArrowRight") // Rate boost
	press("NVDA+p")
	press("NVDA+control+r")
	if r := ringOf(st); !reflect.DeepEqual(st.settings, saved) || r.rate != 55 || r.current != ringInitial {
		t.Errorf("after saving and NVDA+Control+R: settings %+v, ring %+v", st.settings, *r)
	}
	if got := press("NVDA+control+r"); len(got) != 0 {
		t.Errorf("NVDA+Control+R twice said %q", got)
	}
	if got := press("NVDA+control+r"); !reflect.DeepEqual(got, []string{"Configuration restored to factory defaults"}) {
		t.Errorf("NVDA+Control+R three times said %q", got)
	}
	if r := ringOf(st); !reflect.DeepEqual(st.settings, preset.NVDADefaults()) || st.layout != "" || st.speechCycle != nil || r.rate != 50 {
		t.Errorf("after the reset: settings %+v, layout %q, speech modes %q, ring %+v", st.settings, st.layout, st.speechCycle, *r)
	}
	if got := press("NVDA+control+r"); len(got) != 0 {
		t.Errorf("NVDA+Control+R four times said %q", got)
	}
	press("NVDA+2")
	press("NVDA+control+r")
	if !reflect.DeepEqual(st.settings, saved) || st.layout != preset.NVDAKeyboardLaptop {
		t.Errorf("NVDA+Control+R after the reset: settings %+v, layout %q, want the saved ones", st.settings, st.layout)
	}
}
