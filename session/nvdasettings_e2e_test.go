package session

import (
	"reflect"
	"slices"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// settingsWith is NVDA's defaults changed by set.
func settingsWith(set func(*preset.NVDASettings)) *preset.NVDASettings {
	s := preset.NVDADefaults()
	set(&s)
	return &s
}

// sameVoiceOver fails t when VoiceOver said otherwise with a setting off
// than on: NVDA's settings are NVDA's alone.
func sameVoiceOver(t *testing.T, label string, on, off []string) {
	t.Helper()
	if !reflect.DeepEqual(on, off) {
		t.Errorf("%s: VoiceOver %q with the setting on, %q off", label, on, off)
	}
}

// reportLinkType: a link into the page says "same page" in browse mode; off,
// it doesn't.
func TestE2EReportLinkType(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, `<!doctype html><title>Links</title><p><a href="#end">Skip</a></p><p id="end">End</p>`), "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	read := func(s *preset.NVDASettings) ([]string, []string) {
		t.Helper()
		SetNVDASettings(b, s)
		nvda, vo, _ := browseStep(t, b, press("Control+Home"))
		return nvda, vo
	}
	on, voOn := read(nil)
	if want := []string{"same page", "link", "Skip"}; !reflect.DeepEqual(on, want) {
		t.Errorf("on: NVDA %q, want %q", on, want)
	}
	off, voOff := read(settingsWith(func(s *preset.NVDASettings) { s.ReportLinkType = false }))
	if want := []string{"link", "Skip"}; !reflect.DeepEqual(off, want) {
		t.Errorf("off: NVDA %q, want %q", off, want)
	}
	sameVoiceOver(t, "link", voOn, voOff)
}

// reportMultiSelect: off by default; on, a multi-selectable list box says
// "multi-select" as focus lands on it.
func TestE2EReportMultiSelect(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, `<!doctype html><title>Pick</title><button id="start">Start</button>
<div role="listbox" id="lb" tabindex="0" aria-label="Fruit" aria-multiselectable="true"><div role="option" id="o1">Apple</div></div>
<select id="sel" multiple aria-label="Veg"><option>Leek</option></select>`), "/")
	focusOn := func(s *preset.NVDASettings, sel string) ([]string, []string) {
		t.Helper()
		SetNVDASettings(b, s)
		do(t, b, js(`document.getElementById('start').focus()`))
		TakeAnnouncements(b)
		nvda, vo, _ := browseStep(t, b, js(`document.getElementById('`+sel+`').focus()`))
		return nvda, vo
	}
	on := settingsWith(func(s *preset.NVDASettings) { s.ReportMultiSelect = true })
	for _, sel := range []string{"lb", "sel"} {
		def, voDef := focusOn(nil, sel)
		if slices.Contains(def, "multi-select") {
			t.Errorf("%s, default: NVDA %q, want no multi-select", sel, def)
		}
		got, voOn := focusOn(on, sel)
		if !slices.Contains(got, "multi-select") {
			t.Errorf("%s, on: NVDA %q, want multi-select", sel, got)
		}
		sameVoiceOver(t, sel, voOn, voDef)
	}
}

// uncheckAnnotation turns an annotations setting off as an NVDA user does:
// NVDA+Control+V, the categories list down to Advanced, Tab to its warning
// check box, Space to enable the Annotations group, Tab to the check box
// labelled label, Space, then Enter (OK). VoiceOver hears none of it.
func uncheckAnnotation(t *testing.T, b *Browser, label string) {
	t.Helper()
	var vo []string
	_, v, _ := browseStep(t, b, press("NVDA+Control+V"), press("Shift+Tab"), press("End"))
	vo = append(vo, v...)
	nvda, v, _ := browseStep(t, b, press("Tab"))
	vo = append(vo, v...)
	if want := []string{"I understand that changing these settings may cause NVDA to function incorrectly.", "check box", "not checked"}; len(nvda) < 3 || !reflect.DeepEqual(nvda[len(nvda)-3:], want) {
		t.Fatalf("Tab into Advanced: NVDA %q, want the warning check box", nvda)
	}
	if nvda, v, _ := browseStep(t, b, press("Space")); !reflect.DeepEqual(nvda, []string{"checked"}) || len(v) != 0 {
		t.Errorf("Space on the warning box: NVDA %q (VoiceOver %q), want checked", nvda, v)
	}
	for range 12 {
		nvda, v, _ := browseStep(t, b, press("Tab"))
		vo = append(vo, v...)
		if !slices.Contains(nvda, label) {
			continue
		}
		if nvda, _, _ := browseStep(t, b, press("Space")); !reflect.DeepEqual(nvda, []string{"not checked"}) {
			t.Errorf("Space on %s: NVDA %q, want not checked", label, nvda)
		}
		_, v, _ = browseStep(t, b, press("Enter"))
		if vo = append(vo, v...); len(vo) != 0 {
			t.Errorf("VoiceOver heard NVDA's settings dialog: %q", vo)
		}
		return
	}
	t.Fatalf("Tab never reached %q", label)
}

// reportDetails: off, focus on an element with aria-details doesn't say
// "has comment".
func TestE2EReportDetails(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, `<!doctype html><title>Details</title><button id="start">Start</button>
<button id="b" aria-details="c">Save</button><div role="comment" id="c">Check this</div>`), "/")
	focusOn := func(s *preset.NVDASettings) ([]string, []string) {
		t.Helper()
		SetNVDASettings(b, s)
		do(t, b, js(`document.getElementById('start').focus()`))
		TakeAnnouncements(b)
		nvda, vo, _ := browseStep(t, b, js(`document.getElementById('b').focus()`))
		return nvda, vo
	}
	on, voOn := focusOn(nil)
	if want := []string{"Save", "button", "has comment"}; !reflect.DeepEqual(on, want) {
		t.Errorf("on: NVDA %q, want %q", on, want)
	}
	off, voOff := focusOn(settingsWith(func(s *preset.NVDASettings) { s.ReportDetails = false }))
	if want := []string{"Save", "button"}; !reflect.DeepEqual(off, want) {
		t.Errorf("off: NVDA %q, want %q", off, want)
	}
	sameVoiceOver(t, "details", voOn, voOff)

	// Off from the Advanced panel's Annotations group, as a tester turns it
	// off.
	SetNVDASettings(b, nil)
	uncheckAnnotation(t, b, "Report has details' for structured annotations")
	if NVDASettings(b).ReportDetails {
		t.Error("Report 'has details' still on after OK")
	}
	do(t, b, js(`document.getElementById('start').focus()`))
	TakeAnnouncements(b)
	if got, want := func() []string {
		nvda, _, _ := browseStep(t, b, js(`document.getElementById('b').focus()`))
		return nvda
	}(), []string{"Save", "button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("off from the Advanced panel: NVDA %q, want %q", got, want)
	}
}

// reportAriaDescription: by line, NVDA reads an aria-description (a layout
// element's too) but not an aria-describedby one; off, neither. On focus,
// with descriptions off, the aria-description still.
func TestE2EReportAriaDescription(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, `<!doctype html><title>Desc</title>
<p><button id="a" aria-description="Saves the draft">Save</button></p>
<p><button id="d" aria-describedby="hint">Send</button></p>
<p><span aria-description="Editor's note">Mind the gap</span></p>
<p id="hint">Sends it now</p>`), "/")
	readLines := func() ([][]string, []string) {
		t.Helper()
		browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
		first, vo, _ := browseStep(t, b, press("Control+Home"))
		second, vo2, _ := browseStep(t, b, press("ArrowDown"))
		third, vo3, _ := browseStep(t, b, press("ArrowDown"))
		return [][]string{first, second, third}, append(append(vo, vo2...), vo3...)
	}
	lines := func(s *preset.NVDASettings) ([][]string, []string) {
		t.Helper()
		SetNVDASettings(b, s)
		return readLines()
	}
	on, voOn := lines(nil)
	if want := [][]string{{"button", "Saves the draft", "Save"}, {"button", "Send"}, {"Editor's note", "Mind the gap"}}; !reflect.DeepEqual(on, want) {
		t.Errorf("on: NVDA %q, want %q", on, want)
	}
	off, voOff := lines(settingsWith(func(s *preset.NVDASettings) { s.ReportAriaDescription = false }))
	if want := [][]string{{"button", "Save"}, {"button", "Send"}, {"Mind the gap"}}; !reflect.DeepEqual(off, want) {
		t.Errorf("off: NVDA %q, want %q", off, want)
	}
	sameVoiceOver(t, "by line", voOn, voOff)

	// Off from the Advanced panel (Report aria-description always), as a
	// tester turns it off: by line, browse mode no longer reads it.
	SetNVDASettings(b, nil)
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	uncheckAnnotation(t, b, "Report aria-description always")
	if NVDASettings(b).ReportAriaDescription {
		t.Error("Report aria-description always still on after OK")
	}
	if got, voPanel := readLines(); !reflect.DeepEqual(got, off) {
		t.Errorf("off from the Advanced panel: NVDA %q, want %q", got, off)
	} else {
		sameVoiceOver(t, "by line, off from the panel", voOn, voPanel)
	}

	// Focus mode, descriptions off: the aria-description only.
	focusOn := func(s *preset.NVDASettings, id string) []string {
		t.Helper()
		SetNVDASettings(b, s)
		browseStep(t, b, nvdaMode(action.NVDAModeFocus), js(`document.activeElement.blur()`))
		nvda, _, _ := browseStep(t, b, js(`document.getElementById('`+id+`').focus()`))
		return nvda
	}
	noDesc := settingsWith(func(s *preset.NVDASettings) { s.ReportObjectDescriptions = false })
	if got, want := focusOn(noDesc, "a"), []string{"Save", "button", "Saves the draft"}; !reflect.DeepEqual(got, want) {
		t.Errorf("focus, descriptions off: NVDA %q, want %q", got, want)
	}
	if got, want := focusOn(noDesc, "d"), []string{"Send", "button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("focus on describedby, descriptions off: NVDA %q, want %q", got, want)
	}
	neither := settingsWith(func(s *preset.NVDASettings) { s.ReportObjectDescriptions, s.ReportAriaDescription = false, false })
	if got, want := focusOn(neither, "a"), []string{"Save", "button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("focus, both off: NVDA %q, want %q", got, want)
	}
}

// speechInterruptForCharacters and speechInterruptForEnter: off, a typed
// character or Enter doesn't cut NVDA's speech off; a command key still
// does.
func TestE2ESpeechInterruptSettings(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/form")
	// cut is NVDA's items from the batch that were cut off.
	cut := func(as ...action.Action) []string {
		t.Helper()
		do(t, b, as...)
		var out []string
		for _, a := range TakeAnnouncements(b) {
			if a.NVDA && a.NVDACutOff {
				out = append(out, a.Text)
			}
		}
		return out
	}
	from := func(s *preset.NVDASettings) {
		t.Helper()
		SetNVDASettings(b, s)
		do(t, b, js(`document.getElementById('a').focus()`))
		TakeAnnouncements(b)
	}
	from(nil)
	if got := cut(typeText("#a", "xy")); !slices.Contains(got, "x") {
		t.Errorf("characters on: cut off %q, want x", got)
	}
	noChars := settingsWith(func(s *preset.NVDASettings) { s.SpeechInterruptForCharacters = false })
	from(noChars)
	if got := cut(typeText("#a", "xy")); len(got) != 0 {
		t.Errorf("characters off: cut off %q, want nothing", got)
	}
	from(noChars)
	if got := cut(typeText("#a", "x"), press("Tab")); !slices.Contains(got, "x") {
		t.Errorf("characters off, then Tab: cut off %q, want x", got)
	}
	from(nil)
	if got := cut(typeText("#a", "x"), press("Enter")); !slices.Contains(got, "x") {
		t.Errorf("Enter on: cut off %q, want x", got)
	}
	from(settingsWith(func(s *preset.NVDASettings) { s.SpeechInterruptForEnter = false }))
	if got := cut(typeText("#a", "x"), press("Enter")); slices.Contains(got, "x") {
		t.Errorf("Enter off: cut off %q, want no x", got)
	}
}

// The typing echo settings and the symbol level start from NVDA's settings,
// and their keys cycle on from there.
func TestE2ETypingEchoAndSymbolLevelSettings(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, editingServer(t), "/edit")
	expect := func(label string, want []string, as ...action.Action) {
		t.Helper()
		if nvda, _, _ := browseStep(t, b, as...); !reflect.DeepEqual(nvda, want) {
			t.Errorf("%s: NVDA %q, want %q", label, nvda, want)
		}
	}
	SetNVDASettings(b, settingsWith(func(s *preset.NVDASettings) {
		s.SpeakTypedCharacters, s.SpeakTypedWords, s.SpeakCommandKeys, s.SymbolLevel =
			preset.NVDAEchoOff, preset.NVDAEchoEditControls, true, preset.NVDASymbolAll
	}))
	if err := b.active.Focus("#t"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	expect("words, no characters", []string{"hi"}, typeText("#t", "hi "))
	expect("command keys", []string{"home", "h"}, press("Home"))
	// "all": the comma is spoken.
	expect("NVDA+2 from off", []string{"NVDA plus 2", "Speak typed characters Only in edit controls"}, press("NVDA+2"))
	expect("comma at all", []string{"comma"}, typeText("#t", ","))
	expect("NVDA+P from all", []string{"NVDA plus p", "Symbol level none"}, press("NVDA+P"))
	expect("NVDA+4 from on, \"+\" unspoken at none", []string{"NVDA 4", "speak command keys off"}, press("NVDA+4"))
	expect("NVDA+3 from edit controls", []string{"Speak typed words Always"}, press("NVDA+3"))
	if got := NVDASettings(b); got.SpeakTypedCharacters != preset.NVDAEchoEditControls || got.SymbolLevel != preset.NVDASymbolNone ||
		got.SpeakCommandKeys || got.SpeakTypedWords != preset.NVDAEchoAlways {
		t.Errorf("NVDASettings after the keys: %+v", got)
	}
}

// Caps Lock: a CapsLock press turns it on ("caps lock on"), a letter key
// then types the other case, and a lowercase letter typed beeps, with
// beepForLowercaseWithCapslock; off, it doesn't. VoiceOver says "caps lock on"
// too, never the beep.
func TestE2ECapsLockBeep(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, `<!doctype html><title>Caps</title><label>Name <input id="f"></label>`), "/")
	value := func() string {
		t.Helper()
		v, err := b.active.InputValue("#f")
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	if err := b.active.Focus("#f"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	nvda, voOn, _ := browseStep(t, b, press("CapsLock"))
	if want := []string{"caps lock on"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("CapsLock: NVDA %q, want %q", nvda, want)
	}
	if nvda, _, _ := browseStep(t, b, press("a")); !reflect.DeepEqual(nvda, []string{"(higher pitch)", "A"}) {
		t.Errorf("a with Caps Lock: NVDA %q, want A", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("Shift+B")); !reflect.DeepEqual(nvda, []string{"b", lowercaseCapsBeep}) {
		t.Errorf("Shift+B with Caps Lock: NVDA %q", nvda)
	}
	// type types as the keys would: Caps Lock swaps the case, so "C" is a
	// capital, no beep; "C" types a lowercase "c", which beeps.
	if nvda, _, _ := browseStep(t, b, typeText("#f", "c")); !reflect.DeepEqual(nvda, []string{"(higher pitch)", "C"}) {
		t.Errorf("typed c with Caps Lock: NVDA %q, want C", nvda)
	}
	if nvda, _, _ := browseStep(t, b, typeText("#f", "C")); !reflect.DeepEqual(nvda, []string{"c", lowercaseCapsBeep}) {
		t.Errorf("typed C with Caps Lock: NVDA %q", nvda)
	}
	if v := value(); v != "AbCc" {
		t.Errorf("value %q, want AbCc", v)
	}
	SetNVDASettings(b, settingsWith(func(s *preset.NVDASettings) { s.BeepForLowercaseWithCapsLock = false }))
	nvda, voOff, _ := browseStep(t, b, press("Shift+D"))
	if !reflect.DeepEqual(nvda, []string{"d"}) {
		t.Errorf("Shift+D with the beep off: NVDA %q", nvda)
	}
	// The beep is NVDA's alone; VoiceOver says Caps Lock's state itself
	// ("Announce when the Caps Lock key is pressed", on by default).
	notVoiceOvers(t, "caps lock", append(voOn, voOff...), lowercaseCapsBeep)
	if !slices.Contains(voOn, "caps lock on") {
		t.Errorf("CapsLock: VoiceOver %q, want its \"caps lock on\"", voOn)
	}
	if nvda, _, _ := browseStep(t, b, press("CapsLock")); !reflect.DeepEqual(nvda, []string{"caps lock off"}) {
		t.Errorf("CapsLock again: NVDA %q", nvda)
	}
	SetNVDASettings(b, nil)
	if nvda, _, _ := browseStep(t, b, press("e")); !reflect.DeepEqual(nvda, []string{"e"}) {
		t.Errorf("e with Caps Lock off: NVDA %q", nvda)
	}
	if v := value(); v != "AbCcde" {
		t.Errorf("value %q, want AbCcde", v)
	}

	// Caps Lock as an NVDA key: alone it does nothing; pressed twice in one
	// batch the second press toggles it, NVDA saying "caps lock on" (not
	// VoiceOver), and a lowercase letter typed then beeps.
	SetNVDASettings(b, settingsWith(func(s *preset.NVDASettings) { s.CapsLockNVDAKey = true }))
	if nvda, _, _ := browseStep(t, b, press("CapsLock")); len(nvda) != 0 {
		t.Errorf("CapsLock as an NVDA key: NVDA %q, want nothing", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("f")); !reflect.DeepEqual(nvda, []string{"f"}) {
		t.Errorf("f after one CapsLock as an NVDA key: NVDA %q", nvda)
	}
	nvda, vo, _ := browseStep(t, b, press("CapsLock"), press("CapsLock"))
	if want := []string{"caps lock on"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("CapsLock twice as an NVDA key: NVDA %q, want %q", nvda, want)
	}
	if slices.Contains(vo, "caps lock on") {
		t.Errorf("CapsLock twice as an NVDA key: VoiceOver %q", vo)
	}
	if nvda, _, _ := browseStep(t, b, press("Shift+G")); !reflect.DeepEqual(nvda, []string{"g", lowercaseCapsBeep}) {
		t.Errorf("Shift+G after CapsLock twice: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, typeText("#f", "h")); !reflect.DeepEqual(nvda, []string{"(higher pitch)", "H"}) {
		t.Errorf("typed h after CapsLock twice: NVDA %q, want H", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("CapsLock"), press("CapsLock")); !reflect.DeepEqual(nvda, []string{"caps lock off"}) {
		t.Errorf("CapsLock twice again: NVDA %q", nvda)
	}
	if v := value(); v != "AbCcdefgH" {
		t.Errorf("value %q, want AbCcdefgH", v)
	}
}

// alertForSpellingErrors: in a rich text editor, a space typed after a word
// the page marks as a spelling error (a CSS spelling-error highlight) plays
// NVDA's error sound; not with the setting off, nor in on-demand speech.
func TestE2EAlertForSpellingErrors(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, `<!doctype html><title>Spell</title>
<div id="ed" contenteditable="true" aria-label="Notes"></div>
<script>
const ed = document.getElementById('ed');
ed.addEventListener('input', () => {
  const h = new Highlight();
  h.type = 'spelling-error';
  const t = ed.firstChild;
  if (t && t.nodeType === 3) {
    for (const m of t.data.matchAll(/teh/g)) {
      const r = new Range(); r.setStart(t, m.index); r.setEnd(t, m.index + 3); h.add(r);
    }
  }
  CSS.highlights.set('spell', h);
});
</script>`), "/")
	type_ := func(text string) ([]string, []string) {
		t.Helper()
		nvda, vo, _ := browseStep(t, b, typeText("#ed", text))
		return nvda, vo
	}
	if err := b.active.Focus("#ed"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	nvda, voOn := type_("teh ")
	if want := []string{"t", "e", "h", "space", textErrorSound}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("on: NVDA %q, want %q", nvda, want)
	}
	if nvda, _ := type_("the "); slices.Contains(nvda, textErrorSound) {
		t.Errorf("a word without the marker: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("t"), press("e"), press("h"), press(",")); !slices.Contains(nvda, textErrorSound) {
		t.Errorf("pressed teh then comma: NVDA %q, want the error sound", nvda)
	}
	SetNVDASettings(b, settingsWith(func(s *preset.NVDASettings) { s.AlertForSpellingErrors = false }))
	nvda, voOff := type_(" teh ")
	if slices.Contains(nvda, textErrorSound) {
		t.Errorf("off: NVDA %q, want no error sound", nvda)
	}
	notVoiceOvers(t, "spelling", append(voOn, voOff...), textErrorSound)
	// reportSpellingErrors2 reported by sound or in braille alone isn't off:
	// the alert still sounds. Off (ReportSpellingErrors), it doesn't.
	for _, report := range []preset.NVDASpellingErrorReport{preset.NVDASpellingSound, preset.NVDASpellingBraille} {
		SetNVDASettings(b, settingsWith(func(s *preset.NVDASettings) { s.SpellingErrorReport = report }))
		if nvda, _ := type_(" teh "); !slices.Contains(nvda, textErrorSound) {
			t.Errorf("reported by %s: NVDA %q, want the error sound", report, nvda)
		}
	}
	SetNVDASettings(b, settingsWith(func(s *preset.NVDASettings) {
		s.ReportSpellingErrors, s.SpellingErrorReport = false, preset.NVDASpellingSound
	}))
	if nvda, _ := type_(" teh "); slices.Contains(nvda, textErrorSound) {
		t.Errorf("spelling errors off: NVDA %q, want no error sound", nvda)
	}
	SetNVDASettings(b, nil)
	browseStep(t, b, press("NVDA+S")) // talk, then on-demand
	if nvda, _ := type_("teh "); slices.Contains(nvda, textErrorSound) {
		t.Errorf("on-demand speech: NVDA %q, want no error sound", nvda)
	}
	browseStep(t, b, press("NVDA+S")) // off
	if nvda, _ := type_("teh "); slices.Contains(nvda, textErrorSound) {
		t.Errorf("speech off: NVDA %q, want no error sound", nvda)
	}
	browseStep(t, b, press("NVDA+S")) // beeps: sounds play
	if nvda, _ := type_("teh "); !slices.Contains(nvda, textErrorSound) {
		t.Errorf("beeps speech: NVDA %q, want the error sound", nvda)
	}
}

// notVoiceOvers fails t when VoiceOver said one of items: NVDA's alone.
func notVoiceOvers(t *testing.T, label string, vo []string, items ...string) {
	t.Helper()
	for _, it := range items {
		if slices.Contains(vo, it) {
			t.Errorf("%s: VoiceOver said %q (all: %q)", label, it, vo)
		}
	}
}
