package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/mxschmitt/playwright-go"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

const imePage = `<!doctype html><title>IME</title>
<label>Name <input id="f"></label>
<label>Note <input id="g"></label>
<button id="b">Go</button>
<script>
window.imeLog = [];
for (const id of ['f', 'g']) {
  const el = document.getElementById(id);
  for (const type of ['compositionstart', 'compositionupdate', 'compositionend']) {
    el.addEventListener(type, (e) => imeLog.push(type + ':' + e.data));
  }
  el.addEventListener('input', (e) => imeLog.push('input:' + e.isComposing));
  el.addEventListener('keydown', (e) => imeLog.push('keydown'));
}
</script>`

func imeServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, imePage)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// compose is a type action composing text through an input method.
func compose(sel, text string, steps ...action.CompositionStep) action.Action {
	return action.Action{Type: action.TypeType, Data: action.Typing{Target: &action.Target{Selector: &sel}, Text: text, Composition: steps}}
}

// nihon composes "にほん" and converts it to "日本", its candidate list
// showing.
func nihon(sel string) action.Action {
	return compose(sel, "日本",
		action.CompositionStep{Text: "に"}, action.CompositionStep{Text: "にほ"}, action.CompositionStep{Text: "にほん"},
		action.CompositionStep{Text: "日本", Candidates: []string{"日本", "二本", "にほん"}, Selected: 1})
}

// Composing through an input method: the page gets composition events and
// no keys, NVDA speaks the inserted characters, the candidates and the
// commit as its input composition settings say (NVDAObjects/inputComposition.py,
// NVDAHelper's handlers), not the typing echo; VoiceOver hears the
// committed text arrive in the field, as for text inserted there.
func TestE2EIMEComposition(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, imeServer(t), "/")
	SetBrowserSpellcheck(b, false)
	if err := b.active.Focus("#f"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	pageLog := func() []string {
		t.Helper()
		v, err := b.active.Evaluate(`() => { const l = imeLog; imeLog = []; return l; }`)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, x := range v.([]any) {
			out = append(out, x.(string))
		}
		return out
	}
	value := func(sel string) string {
		t.Helper()
		v, err := b.active.Locator(sel).InputValue()
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	clear := func(sel string) {
		t.Helper()
		if err := b.active.Locator(sel).Fill(""); err != nil {
			t.Fatal(err)
		}
		browseStep(t, b)
		pageLog()
	}
	// VoiceOver hears the committed text arrive, as for inserted text.
	wantVO := []string{"日本"}
	run := func(label string, set func(s *preset.NVDASettings), want []string, as ...action.Action) {
		t.Helper()
		s := preset.NVDADefaults()
		if set != nil {
			set(&s)
		}
		SetNVDASettings(b, &s)
		nvda, vo, _ := browseStep(t, b, as...)
		if !reflect.DeepEqual(nvda, want) && !(len(nvda) == 0 && len(want) == 0) {
			t.Errorf("%s: NVDA %q, want %q", label, nvda, want)
		}
		if !reflect.DeepEqual(vo, wantVO) {
			t.Errorf("%s: VoiceOver %q, want %q", label, vo, wantVO)
		}
	}

	// The defaults: each step's new characters, the candidates, the
	// selected one, then the result. No description in English for 日 or
	// 本, so the name says each character bare.
	run("defaults", nil, []string{"に", "ほ", "ん", "日本", "1 日, 本, 2 二, 本, 3 に, ほ, ん, ", "1 日, 本", "日本"}, nihon("#f"))
	if got, want := pageLog(), []string{
		"compositionstart:", "compositionupdate:に", "input:true", "compositionupdate:にほ", "input:true",
		"compositionupdate:にほん", "input:true", "compositionupdate:日本", "input:true",
		"compositionupdate:日本", "input:true", "compositionend:日本",
	}; !reflect.DeepEqual(got, want) {
		t.Errorf("page events %q, want %q", got, want)
	}
	if v := value("#f"); v != "日本" {
		t.Errorf("field %q, want 日本", v)
	}
	clear("#f")

	for _, c := range []struct {
		label string
		set   func(s *preset.NVDASettings)
		want  []string
	}{
		{"typed characters and words off", func(s *preset.NVDASettings) {
			s.SpeakTypedCharacters, s.SpeakTypedWords = preset.NVDAEchoOff, preset.NVDAEchoOff
		}, []string{"1 日, 本, 2 二, 本, 3 に, ほ, ん, ", "1 日, 本", "日本"}},
		{"typed words alone", func(s *preset.NVDASettings) {
			s.SpeakTypedCharacters, s.SpeakTypedWords = preset.NVDAEchoOff, preset.NVDAEchoAlways
		}, []string{"に", "ほ", "ん", "日本", "1 日, 本, 2 二, 本, 3 に, ほ, ん, ", "1 日, 本", "日本"}},
		{"composition string changes off", func(s *preset.NVDASettings) { s.ReportCompositionStringChanges = false },
			[]string{"1 日, 本, 2 二, 本, 3 に, ほ, ん, ", "1 日, 本", "日本"}},
		{"all candidates off", func(s *preset.NVDASettings) { s.AutoReportAllCandidates = false },
			[]string{"に", "ほ", "ん", "日本", "1 日, 本", "日本"}},
		{"selected candidate off", func(s *preset.NVDASettings) { s.AnnounceSelectedCandidate = false },
			[]string{"に", "ほ", "ん", "日本", "1 日, 本, 2 二, 本, 3 に, ほ, ん, ", "日本"}},
		{"short descriptions off", func(s *preset.NVDASettings) { s.AlwaysIncludeShortCharacterDescriptionInCandidateName = false },
			[]string{"に", "ほ", "ん", "日本", "1 日本, 2 二本, 3 にほん, ", "1 日本", "日本"}},
	} {
		run(c.label, c.set, c.want, nihon("#f"))
		if v := value("#f"); v != "日本" {
			t.Errorf("%s: field %q, want 日本", c.label, v)
		}
		clear("#f")
	}

	// A reading string is the input method's own: NVDA speaks its changes
	// (unless Report changes to the reading string is off), the page never
	// sees it.
	reading := compose("#f", "日本", action.CompositionStep{Text: "に", Reading: true}, action.CompositionStep{Text: "にほ", Reading: true},
		action.CompositionStep{Text: "日本"})
	run("reading", nil, []string{"に", "ほ", "日本", "日本"}, reading)
	if got, want := pageLog(), []string{"compositionstart:", "compositionupdate:日本", "input:true", "compositionupdate:日本", "input:true", "compositionend:日本"}; !reflect.DeepEqual(got, want) {
		t.Errorf("reading: page events %q, want %q", got, want)
	}
	clear("#f")
	run("reading string changes off", func(s *preset.NVDASettings) { s.ReportReadingStringChanges = false }, []string{"日本", "日本"}, reading)
	clear("#f")

	// Moving through the list: the next candidate alone; with Announce
	// selected candidate off, the composition's change instead.
	cands := []string{"日本", "二本"}
	moving := compose("#f", "二本",
		action.CompositionStep{Text: "日本", Candidates: cands, Selected: 1},
		action.CompositionStep{Text: "二本", Candidates: cands, Selected: 2})
	wantVO = []string{"二本"}
	run("moving", nil, []string{"日本", "1 日, 本, 2 二, 本, ", "1 日, 本", "2 二, 本", "二本"}, moving)
	clear("#f")
	run("moving, selected candidate off", func(s *preset.NVDASettings) { s.AnnounceSelectedCandidate = false },
		[]string{"日本", "1 日, 本, 2 二, 本, ", "二", "二本"}, moving)
	clear("#f")
	wantVO = []string{"日本"}

	// Sleep mode: NVDA hears nothing; speech mode off: it says nothing.
	browseStep(t, b, nvdaMode(action.NVDAModeSleep))
	run("sleep", nil, nil, nihon("#f"))
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	clear("#f")
	if nvda, _, _ := browseStep(t, b, press("NVDA+s"), press("NVDA+s")); !reflect.DeepEqual(nvda, []string{"Speech mode on-demand", "Speech mode off"}) {
		t.Fatalf("NVDA+S twice: %q", nvda)
	}
	run("speech mode off", nil, nil, nihon("#f"))
	browseStep(t, b, press("NVDA+s"), press("NVDA+s")) // beeps, talk
	clear("#f")

	// The typed key by key: NVDA's echo as before, keys on the page.
	if nvda, vo, _ := browseStep(t, b, typeText("#g", "ab")); !reflect.DeepEqual(nvda, []string{"Note", "edit", "blank", "a", "b"}) || !reflect.DeepEqual(vo, []string{"Note", "edit text", "a", "b"}) {
		t.Errorf("typed key by key: NVDA %q, VoiceOver %q", nvda, vo)
	}

	// Composing with focus on a button fails: no text field.
	for _, d := range Perform(b, []action.Action{compose("#b", "日本", action.CompositionStep{Text: "に"})}) {
		if d.Succeeded {
			t.Errorf("composing on a button succeeded")
		}
	}
}

// Focus is judged in the frame that holds it, cross-origin or not: a text
// field there composes, a button there is refused.
func TestE2EIMECrossOriginFrame(t *testing.T) {
	e2e(t)
	inner := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Inner</title><input id="in" aria-label="Inner"><button id="btn">Go</button>`)
	}))
	t.Cleanup(inner.Close)
	outer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprintf(w, `<!doctype html><title>Outer</title><iframe id="fr" title="Frame" src=%q></iframe>`, inner.URL)
	}))
	t.Cleanup(outer.Close)
	b := openAnnouncing(t, outer, "/")
	var frame playwright.Frame
	for _, f := range b.active.Frames() {
		if f.URL() != b.active.URL() {
			frame = f
		}
	}
	if frame == nil {
		t.Fatal("no inner frame")
	}
	if err := frame.Locator("#in").Focus(); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	for _, d := range Perform(b, []action.Action{{Type: action.TypeType, Data: action.Typing{Text: "日本", Composition: []action.CompositionStep{{Text: "に"}, {Text: "日本"}}}}}) {
		if !d.Succeeded {
			t.Errorf("composing in a cross-origin frame's field failed: %+v", d)
		}
	}
	if v, err := frame.Locator("#in").InputValue(); err != nil || v != "日本" {
		t.Errorf("inner field = %q, %v; want 日本", v, err)
	}
	if err := frame.Locator("#btn").Focus(); err != nil {
		t.Fatal(err)
	}
	for _, d := range Perform(b, []action.Action{{Type: action.TypeType, Data: action.Typing{Text: "日本", Composition: []action.CompositionStep{{Text: "に"}, {Text: "日本"}}}}}) {
		if d.Succeeded {
			t.Errorf("composing with a button focused in a cross-origin frame succeeded")
		}
	}
}
