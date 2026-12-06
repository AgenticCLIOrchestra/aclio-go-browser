package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// With NVDA's font settings on, reading says what formatting changed, in
// NVDA's order, compared with where speech last ended; off (the default)
// nothing.
func TestE2EReadingFormat(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Format</title>
<p>Plain <b>bold</b> and <i>italic</i> H<sub>2</sub>O</p>
<p style="text-align:center">Centered</p>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	if nvda, _, _ := browseStep(t, b, press("Control+Home")); !reflect.DeepEqual(nvda, []string{"Plain", "bold", "and", "italic", "H", "2", "O"}) {
		t.Errorf("settings off: NVDA %q", nvda)
	}
	set := preset.NVDADefaults()
	set.ReportFontAttributes, set.ReportSuperscriptsAndSubscripts, set.ReportAlignment = true, true, true
	SetNVDASettings(b, &set)
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"Control+Home", []string{"align left", "Plain", "bold", "bold", "no bold", "and", "italic", "italic", "no italic", "H", "subscript", "2", "baseline", "O"}},
		{"ArrowDown", []string{"align center", "Centered"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("%s: NVDA %q, want %q", s.key, nvda, s.want)
		}
	}

	// A spelling error with reportSpellingErrors2's speech and sound: the
	// error sound and "spelling error" come last of the format speech, after
	// "bold"; VoiceOver hears no sound.
	do(t, b, js(`document.body.innerHTML = '<p>An <b>errr</b> here</p>';
		const t = document.querySelector('b').firstChild;
		const h = new Highlight(new StaticRange({ startContainer: t, startOffset: 0, endContainer: t, endOffset: 4 }));
		h.type = 'spelling-error'; CSS.highlights.set('sp', h);`))
	set = preset.NVDADefaults()
	set.ReportFontAttributes, set.SpellingErrorReport = true, preset.NVDASpellingSpeechAndSound
	SetNVDASettings(b, &set)
	nvda, vo, _ := browseStep(t, b, press("Control+Home"))
	if want := []string{"An", "bold", "(sound: text error)", "spelling error", "errr", "no bold", "here"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("spelling error, speech and sound: NVDA %q, want %q", nvda, want)
	}
	for _, v := range vo {
		if v == "(sound: text error)" {
			t.Errorf("VoiceOver %q has NVDA's error sound", vo)
		}
	}
}

// Text markers read as NVDA reads them (getFormatFieldSpeech), here from the
// page's CSS highlights: "spelling error" / "grammar error" entering one,
// "out of …" leaving it only by character or word, "marked" / "not marked"
// for another highlight, compared with where speech last ended.
func TestE2ETextMarks(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Marks</title>
<p id="a">I saw teh cat</p>
<p id="b">They was here</p>
<p id="c">Read this now</p>
<p>Done</p>
<script>
const at = (id, s, e) => { const t = document.getElementById(id).firstChild; return new StaticRange({ startContainer: t, startOffset: s, endContainer: t, endOffset: e }); };
const sp = new Highlight(at('a', 6, 9)); sp.type = 'spelling-error'; CSS.highlights.set('sp', sp);
const gr = new Highlight(at('b', 5, 8)); gr.type = 'grammar-error'; CSS.highlights.set('gr', gr);
CSS.highlights.set('hl', new Highlight(at('c', 5, 13)));
</script>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"Control+Home", []string{"I saw", "spelling error", "teh", "cat"}},
		{"ArrowDown", []string{"They", "grammar error", "was", "here"}},
		{"ArrowDown", []string{"Read", "marked", "this now"}},
		{"ArrowDown", []string{"not marked", "Done"}},
		{"ArrowUp", []string{"Read", "marked", "this now"}},
		// By word on the first line: entering the error, then leaving it
		// (speech last ended on "cat", with no markers).
		{"Control+Home", []string{"not marked", "I saw", "spelling error", "teh", "cat"}},
		{"Control+ArrowRight", []string{"saw"}},
		{"Control+ArrowRight", []string{"spelling error", "teh"}},
		{"Control+ArrowRight", []string{"out of spelling error", "cat"}},
		// By paragraph: no spelling errors, highlights still.
		{"Control+Home", []string{"I saw", "spelling error", "teh", "cat"}},
		{"Control+ArrowDown", []string{"They", "was", "here"}},
		{"Control+ArrowDown", []string{"Read", "marked", "this now"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("%s: NVDA %q, want %q", s.key, nvda, s.want)
		}
	}

	// reportSpellingErrors2 with the sound flag: NVDA's error sound entering
	// an error, instead of its word (sound) or before it (speech and
	// sound); "out of …" with either; braille alone says nothing.
	for _, c := range []struct {
		report preset.NVDASpellingErrorReport
		steps  []struct {
			key  string
			want []string
		}
	}{
		{preset.NVDASpellingSound, []struct {
			key  string
			want []string
		}{
			{"Control+Home", []string{"not marked", "I saw", "(sound: text error)", "teh", "cat"}},
			{"ArrowDown", []string{"They", "(sound: text error)", "was", "here"}},
			{"Control+Home", []string{"I saw", "(sound: text error)", "teh", "cat"}},
			{"Control+ArrowRight", []string{"saw"}},
			{"Control+ArrowRight", []string{"(sound: text error)", "teh"}},
			{"Control+ArrowRight", []string{"out of spelling error", "cat"}},
		}},
		{preset.NVDASpellingSpeechAndSound, []struct {
			key  string
			want []string
		}{
			{"Control+Home", []string{"I saw", "(sound: text error)", "spelling error", "teh", "cat"}},
			{"ArrowDown", []string{"They", "(sound: text error)", "grammar error", "was", "here"}},
		}},
		{preset.NVDASpellingBraille, []struct {
			key  string
			want []string
		}{
			{"Control+Home", []string{"I saw", "teh", "cat"}},
			{"Control+ArrowRight", []string{"saw"}},
			{"Control+ArrowRight", []string{"teh"}},
			{"Control+ArrowRight", []string{"cat"}},
		}},
	} {
		set := preset.NVDADefaults()
		set.SpellingErrorReport = c.report
		SetNVDASettings(b, &set)
		for _, s := range c.steps {
			if nvda, _, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) {
				t.Errorf("%s, %s: NVDA %q, want %q", c.report, s.key, nvda, s.want)
			}
		}
	}
}

// aria-invalid="spelling" or "grammar" on text isn't a text marker: the
// only "invalid" text attribute Chromium gives NVDA comes from its document
// markers and highlights (GetSpellingAndGrammarAttributes); a field so
// marked is an invalid entry, as for any aria-invalid but "false".
func TestE2EAriaInvalidSpelling(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Invalid</title>
<p>I saw <span aria-invalid="spelling">teh</span> cat</p>
<p>They <span aria-invalid="grammar">was</span> here</p>
<input aria-label="Word" aria-invalid="spelling" value="teh">`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"Control+Home", []string{"I saw", "teh", "cat"}},
		{"ArrowDown", []string{"They", "was", "here"}},
		{"ArrowDown", []string{"Word", "edit", "invalid entry", "teh"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("%s: NVDA %q, want %q", s.key, nvda, s.want)
		}
	}
}
