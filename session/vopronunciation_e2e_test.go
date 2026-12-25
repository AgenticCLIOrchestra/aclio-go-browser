package session

import (
	"reflect"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// VoiceOver Utility's Speech > Pronunciation substitutions: the page's text
// VoiceOver reads (the VoiceOver cursor's items, VO+L, VO+W's word, a
// field's echoed word) says each substitution for its text, before the
// punctuation level; VoiceOver's role words and hints, a single character
// said alone (VO+C, VO+W spelling, a typed character) and NVDA's speech
// keep theirs.
func TestE2EVoiceOverPronunciation(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, `<!doctype html><title>Help</title>
<h1>FAQ</h1>
<p>Read the FAQ &amp; heading tips. Heading out?</p>
<input id="f" aria-label="Notes">`), "/")
	SetVoiceOverPronunciations(b, []preset.VoiceOverPronunciation{
		{Text: "FAQ", Substitution: "frequently asked questions"},
		{Text: "&", Substitution: "and"},
		{Text: "heading", Substitution: "title", IgnoreCase: true},
		{Text: "F", Substitution: "eff"},
	})
	SetVoiceOverPunctuation(b, preset.VoiceOverPunctuationAll)
	for _, c := range []struct {
		key  string
		want []string
	}{
		// The heading's text, not its role words.
		{"VO+ArrowRight", []string{"frequently asked questions", "heading level 1", onPage("heading level 1")}},
		{"VO+C", []string{"(higher pitch)", "F"}}, // a single character keeps its name, its pitch marker left alone
		{"VO+ArrowRight", []string{"Read the frequently asked questions and title tips period title out question mark"}},
		{"VO+L", []string{"Read the frequently asked questions and title tips period title out question mark"}},
		{"VO+Z", []string{"Read the frequently asked questions and title tips period title out question mark"}},
		{"VO+W", []string{"Read"}},
	} {
		nvda, vo, _ := browseStep(t, b, press(c.key))
		if len(nvda) != 0 || !reflect.DeepEqual(vo, c.want) {
			t.Errorf("%s: NVDA %q, VoiceOver %q, want %q", c.key, nvda, vo, c.want)
		}
	}
	browseStep(t, b, press("VO+ArrowLeft"))
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"VO+W", []string{"frequently asked questions"}},
		{"VO+W", []string{"(higher pitch)", "F", "(higher pitch)", "A", "(higher pitch)", "Q"}}, // spelled: VoiceOver's character names
	} {
		nvda, vo, _ := browseStep(t, b, press(c.key))
		if len(nvda) != 0 || !reflect.DeepEqual(vo, c.want) {
			t.Errorf("heading %s: NVDA %q, VoiceOver %q, want %q", c.key, nvda, vo, c.want)
		}
	}
	// A field: each typed character keeps its name, the finished word takes
	// the substitution; NVDA echoes the characters, as by default.
	if err := b.active.Focus("#f"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	nvda, vo, _ := browseStep(t, b, typeText("#f", "FAQ "))
	if want := []string{"(higher pitch)", "F", "(higher pitch)", "A", "(higher pitch)", "Q", "frequently asked questions"}; !reflect.DeepEqual(vo, want) {
		t.Errorf("typing: VoiceOver %q, want %q", vo, want)
	}
	if want := []string{"(higher pitch)", "F", "(higher pitch)", "A", "(higher pitch)", "Q", "space"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("typing: NVDA %q, want %q", nvda, want)
	}
	// Without substitutions, the text is as written.
	SetVoiceOverPronunciations(b, nil)
	SetVoiceOverPunctuation(b, "")
	browseStep(t, b, press("VO+Shift+Home"))
	if nvda, vo, _ := browseStep(t, b, press("VO+ArrowRight")); len(nvda) != 0 || !reflect.DeepEqual(vo, []string{"Read the FAQ ampersand heading tips. Heading out?"}) {
		t.Errorf("none: NVDA %q, VoiceOver %q", nvda, vo)
	}
}

// TestE2EVoiceOverPronunciationNavigation: the substitutions apply however the
// VoiceOver cursor reaches an item, by a rotor jump or from the rotor's lists.
func TestE2EVoiceOverPronunciationNavigation(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, `<!doctype html><title>Help</title>
<h1>FAQ</h1>
<p>Text.</p>`), "/")
	SetVoiceOverPronunciations(b, []preset.VoiceOverPronunciation{{Text: "FAQ", Substitution: "frequently asked questions"}})
	for _, key := range []string{"VO+Command+Shift+H", "VO+U"} {
		nvda, vo, _ := browseStep(t, b, press(key))
		if len(nvda) != 0 || !strings.Contains(strings.Join(vo, " "), "frequently asked questions") || strings.Contains(strings.Join(vo, " "), "FAQ") {
			t.Errorf("%s: NVDA %q, VoiceOver %q, want the heading as \"frequently asked questions\"", key, nvda, vo)
		}
		browseStep(t, b, press("Escape"))
	}
}
