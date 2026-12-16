package session

import (
	"reflect"
	"slices"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA names emoji as NVDA's English cldr.dic (its default "cldr" symbol
// dictionary) does, at every symbol level: in browse mode, moving by
// character, focus mode, a live region and typing echo. VoiceOver names them
// by the same CLDR names, at every punctuation level, one by one.
func TestE2ECLDRSymbols(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, `<!doctype html><meta charset="utf-8"><title>Emoji</title>
<p>✅ Saved</p><button>🔍</button><input id="t" aria-label="Note"><div role="status" id="s"></div>`), "/")
	step := func(label string, wantNVDA, wantVO []string, as ...action.Action) []string {
		t.Helper()
		nvda, vo, _ := browseStep(t, b, as...)
		if !reflect.DeepEqual(nvda, wantNVDA) {
			t.Errorf("%s: NVDA %q, want %q", label, nvda, wantNVDA)
		}
		if wantVO != nil && !reflect.DeepEqual(vo, wantVO) {
			t.Errorf("%s: VoiceOver %q, want %q", label, vo, wantVO)
		}
		return vo
	}
	focus := func(sel string) {
		t.Helper()
		if err := b.active.Focus(sel); err != nil {
			t.Fatal(err)
		}
	}
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	step("browse mode", []string{"check mark button Saved"}, nil, press("Control+Home"))
	step("by character", []string{"space"}, nil, press("ArrowRight"))
	step("by character", []string{"check mark button"}, nil, press("ArrowLeft"))
	step("the next line", []string{"button", "magnifying glass tilted left", "Note", "edit"}, nil, press("ArrowDown"))

	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	focus("button")
	step("focus", []string{"magnifying glass tilted left", "button"},
		[]string{"magnifying glass tilted left", "button", onPage("button"), "To click this button, press Control-Option-Space.", exitHint})
	step("live region", []string{"check mark button Saved"}, []string{"check mark button Saved"},
		js(`document.getElementById('s').textContent = '✅ Saved'`))
	focus("#t")
	browseStep(t, b)
	if vo := step("typing echo", []string{"party popper"}, nil, typeText("#t", "🎉")); !slices.Contains(vo, "party popper") {
		t.Errorf("typing echo: VoiceOver %q, want party popper", vo)
	}

	// At symbol level none too; a run of four by the repeated-symbol rule.
	browseStep(t, b, press("NVDA+p"), press("NVDA+p"), press("NVDA+p"))
	step("level none", []string{"4 party popper Done"}, []string{"party popper party popper party popper party popper Done"},
		js(`document.getElementById('s').textContent = '🎉🎉🎉🎉 Done'`))
}

// With NVDA's cldr symbol dictionary off (speech.symbolDictionaries without
// "cldr"), emoji are left as they are: in browse mode, moving by character,
// focus, a live region and typing echo; symbols.dic's symbols are still
// named. VoiceOver names emoji either way (its punctuation level).
func TestE2ECLDRSymbolsOff(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, `<!doctype html><meta charset="utf-8"><title>Emoji</title>
<p>✅ Saved &amp; done</p><button>🔍</button><input id="t" aria-label="Note"><div role="status" id="s"></div>`), "/")
	s := preset.NVDADefaults()
	s.CLDRSymbols = false
	SetNVDASettings(b, &s)
	step := func(label string, wantNVDA, wantVO []string, as ...action.Action) []string {
		t.Helper()
		nvda, vo, _ := browseStep(t, b, as...)
		if !reflect.DeepEqual(nvda, wantNVDA) {
			t.Errorf("%s: NVDA %q, want %q", label, nvda, wantNVDA)
		}
		if wantVO != nil && !reflect.DeepEqual(vo, wantVO) {
			t.Errorf("%s: VoiceOver %q, want %q", label, vo, wantVO)
		}
		return vo
	}
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	step("browse mode", []string{"✅ Saved and done"}, nil, press("Control+Home"))
	step("by character", []string{"space"}, nil, press("ArrowRight"))
	step("by character", []string{"✅"}, nil, press("ArrowLeft"))

	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	if err := b.active.Focus("button"); err != nil {
		t.Fatal(err)
	}
	step("focus", []string{"🔍", "button"},
		[]string{"magnifying glass tilted left", "button", onPage("button"), "To click this button, press Control-Option-Space.", exitHint})
	step("live region", []string{"✅ Saved"}, []string{"check mark button Saved"},
		js(`document.getElementById('s').textContent = '✅ Saved'`))
	if err := b.active.Focus("#t"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	step("typing echo", []string{"🎉"}, nil, typeText("#t", "🎉"))

	// Back on, named again.
	SetNVDASettings(b, nil)
	step("on again", []string{"party popper Done"}, []string{"party popper Done"},
		js(`document.getElementById('s').textContent = '🎉 Done'`))
}
