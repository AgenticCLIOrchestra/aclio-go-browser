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
	if got := NVDASettings(b); got != preset.NVDADefaults() {
		t.Errorf("settings before any = %+v, want NVDA's defaults", got)
	}
	s := preset.NVDADefaults()
	s.ReportLinks = false
	SetNVDASettings(b, &s)
	if NVDASettings(b).ReportLinks {
		t.Error("ReportLinks still on")
	}
	SetNVDASettings(b, nil)
	if got := NVDASettings(b); got != preset.NVDADefaults() {
		t.Errorf("settings after nil = %+v, want NVDA's defaults", got)
	}
}

// A progress bar beeps every percent and speaks every 10 percent, by its
// output mode; a value that isn't a number says nothing.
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
	for i, s := range steps {
		st.settings.ProgressBarOutput = s.mode
		if got := progressUpdate(nil, st, 7, s.value); !reflect.DeepEqual(got, s.want) {
			t.Errorf("%d: %s %q = %q, want %q", i, s.mode, s.value, got, s.want)
		}
	}
	// Each progress bar keeps its own last value.
	st.settings.ProgressBarOutput = preset.NVDAProgressBeep
	if got := progressUpdate(nil, st, 8, "10"); !reflect.DeepEqual(got, []string{"(sound: progress beep 10%)"}) {
		t.Errorf("another bar = %q", got)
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
