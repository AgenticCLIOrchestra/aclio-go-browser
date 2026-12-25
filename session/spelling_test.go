package session

import (
	"reflect"
	"slices"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's spelling: each character by its symbol name or letter, with
// descriptions for letters only, "blank" for nothing, trailing spaces
// dropped.
func TestSpellItems(t *testing.T) {
	for _, c := range []struct {
		text string
		desc bool
		want []string
	}{
		{"Ab, 1", false, []string{"A", "b", "comma", "space", "1"}},
		{"Ab, 1", true, []string{"Alfa", "Bravo", "comma", "space", "1"}},
		{"hi  ", false, []string{"h", "i"}},
		{"  ", false, []string{"space", "space"}},
		{"", true, []string{"blank"}},
		{"☭", false, []string{"hammer and sickle"}},
	} {
		if got := spellItems(nil, nil, c.text, c.desc); !reflect.DeepEqual(got, c.want) {
			t.Errorf("spellItems(%q, %v) = %q, want %q", c.text, c.desc, got, c.want)
		}
	}
}

// NVDA's capital pitch change (speech.<synth>.capPitchChange, 30 by
// default): a capital spelled, typed or moved onto, and its delayed
// description, are spoken at a changed pitch, marked before the item it
// wraps ("(higher pitch)", "(lower pitch)" for a negative change; none for
// 0, or with the No speech synthesizer, which has no PitchCommand). The
// beep and "cap" are inside it. The marker isn't text: symbols leave it as
// it is; NVDA+X repeats it, and the text of the last speech leaves it out.
func TestSpellItemsCapPitch(t *testing.T) {
	for _, c := range []struct {
		name   string
		pitch  int
		silent bool
		mark   []string // before a capital
	}{
		{"30", 30, false, []string{"(higher pitch)"}},
		{"0", 0, false, nil},
		{"-20", -20, false, []string{"(lower pitch)"}},
		{"No speech", 30, true, nil},
	} {
		a := &announcer{nvda: nvdaOf(&Browser{})}
		a.nvda.settings = preset.NVDADefaults()
		a.nvda.settings.DelayedCharacterDescriptions = true
		preset.SetNVDAInert(&a.nvda.settings, preset.NVDACapPitchChange, c.pitch)
		if c.silent {
			a.nvda.synth = synthSilence
		}
		with := func(items ...string) []string { return append(slices.Clone(c.mark), items...) }
		if got, want := spellItemsIn(nil, nil, settingsOf(a), capPitch(a), "Ab", true), append(with("Alfa"), "Bravo"); !slices.Equal(got, want) {
			t.Errorf("%s: Ab spelled with descriptions = %q, want %q", c.name, got, want)
		}
		if got, want := spellItemsIn(nil, nil, settingsOf(a), capPitch(a), "aB", false), append([]string{"a"}, with("B")...); !slices.Equal(got, want) {
			t.Errorf("%s: aB spelled = %q, want %q", c.name, got, want)
		}
		// Moved onto by character: the letter, then its delayed description,
		// both at the pitch; a lowercase letter at neither.
		text := []rune("aB")
		if got, want := append(spellCharIn(a, nil, text, 1), delayedDescriptionIn(a, nil, text, 1)...), append(with("B"), with("Bravo")...); !slices.Equal(got, want) {
			t.Errorf("%s: B moved onto = %q, want %q", c.name, got, want)
		}
		if got, want := append(spellCharIn(a, nil, text, 0), delayedDescriptionIn(a, nil, text, 0)...), []string{"a", "Alfa"}; !slices.Equal(got, want) {
			t.Errorf("%s: a moved onto = %q, want %q", c.name, got, want)
		}
		if got, want := typedEchoIn(nil, nil, settingsOf(a), capPitch(a), 'Z', false), with("Z"); !slices.Equal(got, want) {
			t.Errorf("%s: Z typed = %q, want %q", c.name, got, want)
		}
		// The pitch wraps the beep and "cap".
		a.nvda.settings.SayCapForCapitals, a.nvda.settings.BeepForCapitals = true, true
		if got, want := typedEchoIn(nil, nil, settingsOf(a), capPitch(a), 'Z', false), with("(sound: capital beep)", "cap", "Z"); !slices.Equal(got, want) {
			t.Errorf("%s: Z typed with beep and cap = %q, want %q", c.name, got, want)
		}
	}

	// Spoken at symbol level all, the marker stays as it is, and NVDA+X
	// repeats the marker with the letter.
	a := &announcer{nvda: nvdaOf(&Browser{})}
	a.nvda.settings = preset.NVDADefaults()
	a.nvda.settings.SymbolLevel = preset.NVDASymbolAll
	saySpelling(a, "A", false)
	if got, want := preset.NVDASaid(a.said), []string{"(higher pitch)", "A"}; !slices.Equal(got, want) {
		t.Errorf("A spelled at symbol level all: %q, want %q", got, want)
	}
	if got, want := a.nvda.lastSpeech, []string{"(higher pitch)", "A"}; !slices.Equal(got, want) {
		t.Errorf("last speech after A spelled: %q, want %q", got, want)
	}
	// A line read isn't spelled: no pitch.
	a.said = nil
	sayNVDA(a, "ABC")
	if got, want := preset.NVDASaid(a.said), []string{"ABC"}; !slices.Equal(got, want) {
		t.Errorf("ABC read: %q, want %q", got, want)
	}
}
