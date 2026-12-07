package session

import (
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// VO-T's words: the size, bold, italic, underline, strikethrough, a colour
// other than black and "misspelled", no font name; and Speak Attributes'
// words for what changed.
func TestVoAttributesSpeech(t *testing.T) {
	for _, c := range []struct {
		f    preset.TextFormat
		want string
	}{
		{preset.TextFormat{FontFamily: "Helvetica", FontSizePt: 12}, "12 point"},
		{preset.TextFormat{FontSizePt: 13.5, Bold: true, Italic: true}, "13.5 point, bold, italic"},
		{preset.TextFormat{FontSizePt: 12, Underline: true, Strike: true, Color: preset.RGB{R: 255}}, "12 point, underline, strikethrough, bright red text color"},
		{preset.TextFormat{FontSizePt: 12, SpellingError: true}, "12 point, misspelled"},
	} {
		if got := voAttributesSpeech(c.f); got != c.want {
			t.Errorf("%+v: %q, want %q", c.f, got, c.want)
		}
	}
	for _, c := range []struct {
		was, now voAttrs
		want     string
	}{
		{voAttrs{size: 12}, voAttrs{size: 12, bold: true}, "bold"},
		{voAttrs{size: 12, bold: true, italic: true}, voAttrs{size: 12}, "not bold, not italic"},
		{voAttrs{size: 12}, voAttrs{size: 18, underline: true}, "18 point, underline"},
		{voAttrs{size: 12, underline: true}, voAttrs{size: 12}, "not underline"},
	} {
		if got := voAttrChangeSpeech(c.was, c.now); got != c.want {
			t.Errorf("%+v to %+v: %q, want %q", c.was, c.now, got, c.want)
		}
	}
}

// Play Tone and Speak Attributes say a change before the text, not the
// first text; Do Nothing nothing.
func TestVoAttrsChanged(t *testing.T) {
	for _, c := range []struct {
		set  preset.VoiceOverTextAttributes
		want []string
	}{
		{preset.VoiceOverTextAttributesDoNothing, nil},
		{preset.VoiceOverTextAttributesPlayTone, []string{voAttributeTone}},
		{preset.VoiceOverTextAttributesSpeak, []string{"bold"}},
	} {
		a := &announcer{voText: voTextSettings{attributes: c.set}}
		voAttrsChanged(a, voAttrs{size: 12})
		voAttrsChanged(a, voAttrs{size: 12})
		voAttrsChanged(a, voAttrs{size: 12, bold: true})
		var got []string
		for _, s := range a.said {
			got = append(got, s.Text)
		}
		if len(got) != len(c.want) || (len(got) > 0 && got[0] != c.want[0]) {
			t.Errorf("%q: said %q, want %q", c.set, got, c.want)
		}
	}
}
