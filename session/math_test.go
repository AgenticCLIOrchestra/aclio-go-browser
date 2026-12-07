package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's speech for MathML is MathCAT's under NVDA's defaults (ClearSpeak,
// English), converted for OneCore: x²+1 is "x" (a character, read in
// character mode) then "squared plus 1", in MathCAT's language, "en".
// Invalid MathML says "Invalid math formatting found" and speaks an empty
// <math>. Capital letters follow the synthesizer's settings.
func TestSpeakMathML(t *testing.T) {
	sp := speakMathML(nil, "<math><msup><mi>x</mi><mn>2</mn></msup><mo>+</mo><mn>1</mn></math>")
	if len(sp.messages) != 0 || !reflect.DeepEqual(sp.text, []string{"x", "squared plus 1"}) {
		t.Errorf("x squared plus 1: %+v", sp)
	}
	if got := sp.items(nil, true); !reflect.DeepEqual(got, []string{langItem("en"), "x", "squared plus 1", langItem("")}) {
		t.Errorf("items: %q", got)
	}
	if sp := speakMathML(nil, "<math><mfrac><mn>1</mn><mn>2</mn></mfrac></math>"); !reflect.DeepEqual(sp.text, []string{"1 half"}) {
		t.Errorf("one half: %+v", sp)
	}
	if sp := speakMathML(nil, "<math><mi>x</mi></mrow>"); !reflect.DeepEqual(sp.messages, []string{"Invalid math formatting found"}) || len(sp.text) != 0 {
		t.Errorf("invalid MathML: %+v", sp)
	}
	set := preset.NVDADefaults()
	set.SayCapForCapitals = true
	if sp := speakMathML(&set, "<math><mi>X</mi></math>"); !reflect.DeepEqual(sp.text, []string{"cap", "x"}) {
		t.Errorf("X with say cap: %+v", sp)
	}
}

// MathCAT's SSML becomes NVDA's speech as convertSSMLTextForNVDA makes it
// for OneCore: text runs and characters are items, phonemes their text, a
// beep NVDA's capital beep; breaks and prosody aren't text.
func TestMathSSMLText(t *testing.T) {
	ssml := "<prosody pitch='130%'><say-as interpret-as='characters'>A</say-as></prosody> <break time='250ms'/> plus <phoneme alphabet='ipa' ph='eɪ'>a</phoneme> <audio src='beep.mp4'>beep</audio> end "
	if got := mathSSMLText(ssml); !reflect.DeepEqual(got, []string{"A", "plus", "a", "(sound: capital beep)", "end"}) {
		t.Errorf("mathSSMLText: %q", got)
	}
}
