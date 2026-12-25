package session

import (
	"reflect"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// VoiceOver's Change Pitch markers aren't speech, as its voice changes
// aren't: VO+Z and VO+Shift+C leave them out, cutting VoiceOver off doesn't
// cut them, its punctuation and number settings leave them, "Mute sound
// effects" keeps them, a muted VoiceOver has none, and a voice change goes
// ahead of one, which stays just before its text.
func TestVoiceOverPitchMarkersNotSpeech(t *testing.T) {
	a := &announcer{voMuteSounds: true, voText: voTextSettings{punctuation: preset.VoiceOverPunctuationAll, numbers: preset.VoiceOverNumbersDigits}}
	sayVO(a, voiceOverEdit(voSpeechOf(a), fieldCaret{OK: true, Text: "ab", Start: 2, End: 2}, fieldCaret{OK: true, Text: "a", Start: 1, End: 1})...)
	if got, want := preset.VoiceOverSaid(a.said), []string{"(lower pitch)", "b"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Backspace: VoiceOver %q, want %q", got, want)
	}
	if !voPitchMarker(a.said[0]) || voCuttable(a.said[0]) || !voCuttable(a.said[1]) {
		t.Errorf("the marker is cut off as speech, or the text isn't: %+v", a.said)
	}
	if !reflect.DeepEqual(a.vo.lastSpeech, []string{"b"}) {
		t.Errorf("VO+Z's speech %q, want the text alone", a.vo.lastSpeech)
	}

	// A marker standing in text (a misspelled word in the cursor's text) is
	// split off as the text settings apply, and VO+Z repeats the text alone.
	a.said = nil
	sayVO(a, "I saw "+voMisspelledPitchMark+" teh 12 cats.")
	if got, want := preset.VoiceOverSaid(a.said), []string{"I saw", voMisspelledPitch, "teh 1 2 cats period"}; !reflect.DeepEqual(got, want) {
		t.Errorf("inline marker: VoiceOver %q, want %q", got, want)
	}
	if !reflect.DeepEqual(a.vo.lastSpeech, []string{"I saw teh 12 cats."}) {
		t.Errorf("inline marker: VO+Z's speech %q, want the text alone", a.vo.lastSpeech)
	}

	muted := &announcer{vo: &voState{muted: true}}
	sayVO(muted, voPitchItem(voCapitalPitch), "H")
	if got := preset.VoiceOverSaid(muted.said); len(got) != 0 {
		t.Errorf("muted: VoiceOver %q, want nothing", got)
	}

	fr := &announcer{}
	sayVO(fr, voPitchItem(voMisspelledPitch), langItem("fr"), "Bonjour", langItem(""))
	if got, want := preset.VoiceOverSaid(fr.said), []string{"(voice: French)", "(lower pitch)", "Bonjour"}; !reflect.DeepEqual(got, want) {
		t.Errorf("voice change: VoiceOver %q, want %q", got, want)
	}
}

// In the Blind feed VoiceOver's "(higher pitch)" for a typed capital and
// NVDA's own (capItems) stay items of each reader's alone: neither is
// shared, so VoiceOver's exemptions apply to its own and NVDA's is
// untouched.
func TestVoiceOverPitchMarkersAttributed(t *testing.T) {
	a := &announcer{nvda: nvdaOf(&Browser{})}
	a.nvda.settings = preset.NVDADefaults()
	var nvda []preset.Announcement
	for _, s := range typedEchoIn(nil, nil, settingsOf(a), capPitch(a), 'H', false) {
		nvda = append(nvda, preset.Announcement{Text: s, NVDA: true})
	}
	appendSaid(a, nvda...)
	sayVO(a, voiceOverTyped(voSpeechOf(a), []rune("H"), 0, 'H')...)
	if got, want := preset.NVDASaid(a.said), []string{"(higher pitch)", "H"}; !reflect.DeepEqual(got, want) {
		t.Errorf("NVDA %q, want %q", got, want)
	}
	if got, want := preset.VoiceOverSaid(a.said), []string{"(higher pitch)", "H"}; !reflect.DeepEqual(got, want) {
		t.Errorf("VoiceOver %q, want %q", got, want)
	}
	for _, it := range a.said {
		if it.NVDA && it.VoiceOver {
			t.Errorf("%q is shared by both readers", it.Text)
		}
		if it.NVDA && voPitchMarker(it) {
			t.Errorf("NVDA's %q taken for VoiceOver's marker", it.Text)
		}
	}
}

// A page's own "(lower pitch)" is text, not a pitch marker; only the pitch
// marks the settings put in the text are split into markers.
func TestVoiceOverPageTextWithPitchWords(t *testing.T) {
	page := "Press (lower pitch) to drop (different pitch) it."
	if got := voSplitTones(page); !reflect.DeepEqual(got, []string{page}) {
		t.Errorf("voSplitTones(page) = %q", got)
	}
	// A page item that is exactly a marker's words is still the page's text:
	// speech, cut off, repeated by VO+Z, its voice change ahead of it.
	pg := &announcer{}
	sayVO(pg, voPageMark+"fr", "(lower pitch)", langMark)
	if pg.said[len(pg.said)-1].Text != "(lower pitch)" || voPitchMarker(pg.said[len(pg.said)-1]) || !voCuttable(pg.said[len(pg.said)-1]) {
		t.Errorf("page text %q taken for a pitch marker", preset.VoiceOverSaid(pg.said))
	}
	sayVO(pg, voPitchItem(voDeletePitch))
	if n := len(pg.said); !voPitchMarker(pg.said[n-1]) {
		t.Errorf("a real marker isn't one: %+v", pg.said)
	}
	if got := voStripPitchMarks(page); got != page {
		t.Errorf("voStripPitchMarks(page) = %q", got)
	}
	got := voSplitTones("Press " + voLinkPitchMark + " (lower pitch) it")
	if want := []string{"Press", voPitchItem(voLinkPitch), "(lower pitch) it"}; !reflect.DeepEqual(got, want) {
		t.Errorf("voSplitTones(mark) = %q, want %q", got, want)
	}
	if got := voStripPitchMarks("Press " + voMisspelledPitchMark + " (lower pitch) it"); got != "Press (lower pitch) it" {
		t.Errorf("voStripPitchMarks(mark) = %q", got)
	}
}

// voUnmarked is items as the feed has them: a pitch marker's mark (voPitchItem)
// dropped, as sayVO does when it makes the item.
func voUnmarked(items []string) []string {
	if items == nil {
		return nil
	}
	out := make([]string, len(items))
	for i, t := range items {
		out[i] = strings.TrimPrefix(t, voPitchItemMark)
	}
	return out
}
