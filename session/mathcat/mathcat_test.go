package mathcat

import (
	"errors"
	"testing"
)

// MathCAT speaks MathML as NVDA sets it up (TTS SSML, English, ClearSpeak)
// and navigates it with its commands.
func TestEngine(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	if v, err := e.Version(); err != nil || v != "0.7.5" {
		t.Errorf("Version: %q, %v", v, err)
	}
	for _, p := range [][2]string{{"TTS", "SSML"}, {"Language", "en"}, {"SpeechStyle", "ClearSpeak"}, {"Verbosity", "Medium"}} {
		if err := e.SetPreference(p[0], p[1]); err != nil {
			t.Fatalf("SetPreference(%q, %q): %v", p[0], p[1], err)
		}
	}
	if v, err := e.Preference("SpeechStyle"); err != nil || v != "ClearSpeak" {
		t.Errorf("Preference(SpeechStyle): %q, %v", v, err)
	}
	if _, err := e.SetMathML("<math><msup><mi>x</mi><mn>2</mn></msup><mo>+</mo><mn>1</mn></math>"); err != nil {
		t.Fatal(err)
	}
	const want = "<say-as interpret-as='characters'>x</say-as> squared  plus  1"
	if got, err := e.SpokenText(); err != nil || got != want {
		t.Errorf("SpokenText: %q, %v; want %q", got, err, want)
	}
	for _, step := range []struct{ cmd, want string }{
		{"ZoomIn", "<say-as interpret-as='characters'>x</say-as> squared"},
		{"MoveNext", "plus"},
		{"MoveNext", "1"},
		{"MovePrevious", "plus"},
		{"ZoomOut", "<say-as interpret-as='characters'>x</say-as> squared  plus  1"},
	} {
		if got, err := e.NavigateCommand(step.cmd); err != nil || got != step.want {
			t.Errorf("NavigateCommand(%q): %q, %v; want %q", step.cmd, got, err, step.want)
		}
	}
	var merr *Error
	if _, err := e.SetMathML("<math><mi>x</mi></mrow>"); !errors.As(err, &merr) {
		t.Errorf("SetMathML of invalid MathML: %v, want a MathCAT error", err)
	}
	if _, err := e.NavigateCommand("Fly"); !errors.As(err, &merr) {
		t.Errorf("NavigateCommand(Fly): %v, want a MathCAT error", err)
	}
	if v, err := e.Preference("Language"); err != nil || v != "en" {
		t.Errorf("Preference(Language): %q, %v", v, err)
	}
}
