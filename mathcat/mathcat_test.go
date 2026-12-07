package mathcat

import (
	"errors"
	"strings"
	"testing"
)

// MathCAT itself, the version NVDA bundles, with its rules: ClearSpeak
// speech, navigation, preferences and its errors.
func TestEngine(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	if v, err := e.Version(); err != nil || v != "0.7.2" {
		t.Errorf("Version: %q (%v), want NVDA's 0.7.2", v, err)
	}
	for _, p := range [][2]string{{"TTS", "SSML"}, {"Language", "en"}, {"SpeechStyle", "ClearSpeak"}, {"Verbosity", "Medium"}} {
		if err := e.SetPreference(p[0], p[1]); err != nil {
			t.Fatalf("SetPreference(%s, %s): %v", p[0], p[1], err)
		}
	}
	if s, err := e.GetPreference("SpeechStyle"); err != nil || s != "ClearSpeak" {
		t.Errorf("GetPreference(SpeechStyle): %q (%v)", s, err)
	}
	for _, c := range []struct{ mathml, want string }{
		{"<math><msup><mi>x</mi><mn>2</mn></msup></math>", "<say-as interpret-as='characters'>x</say-as> squared"},
		{"<math><mfrac><mn>1</mn><mn>2</mn></mfrac></math>", "1 half"},
	} {
		if _, err := e.SetMathML(c.mathml); err != nil {
			t.Fatalf("SetMathML(%s): %v", c.mathml, err)
		}
		if s, err := e.GetSpokenText(); err != nil || s != c.want {
			t.Errorf("GetSpokenText for %s: %q (%v), want %q", c.mathml, s, err, c.want)
		}
	}
	if _, err := e.SetMathML("<math><msup><mi>x</mi><mn>2</mn></msup></math>"); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ command, want string }{
		{"ZoomIn", "in base <break time='400ms'/> <say-as interpret-as='characters'>x</say-as>"},
		{"MoveNext", "in exponent <break time='400ms'/> 2"},
	} {
		if s, err := e.DoNavigateCommand(c.command); err != nil || s != c.want {
			t.Errorf("DoNavigateCommand(%s): %q (%v), want %q", c.command, s, err, c.want)
		}
	}
	if ml, err := e.GetNavigationMathML(); err != nil || !strings.HasPrefix(strings.TrimSpace(ml), "<mn") {
		t.Errorf("GetNavigationMathML: %q (%v), want the exponent", ml, err)
	}
	var mcErr *Error
	if _, err := e.SetMathML("<math><mi>x</mi"); !errors.As(err, &mcErr) || !strings.Contains(mcErr.Message, "Invalid MathML") {
		t.Errorf("SetMathML of invalid MathML: %v", err)
	}
	if _, err := e.DoNavigateCommand("Bogus"); !errors.As(err, &mcErr) {
		t.Errorf("DoNavigateCommand(Bogus): %v", err)
	}
	// Still usable after errors.
	if _, err := e.SetMathML("<math><mi>y</mi></math>"); err != nil {
		t.Fatal(err)
	}
	if s, err := e.GetSpokenText(); err != nil || s != "<say-as interpret-as='characters'>y</say-as>" {
		t.Errorf("GetSpokenText after errors: %q (%v)", s, err)
	}
}
