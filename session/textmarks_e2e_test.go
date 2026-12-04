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
