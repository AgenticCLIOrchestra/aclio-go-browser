package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

const formattingPage = `<!doctype html><title>Formatting</title>
<p id="sp">Speling</p>
<p id="gr">grammer</p>
<p id="mk">noted</p>
<p dir="rtl">שלום</p>
<p style="font-family: 'No Such Font', monospace">code</p>
<script>
for (const [id, type] of [['sp', 'spelling-error'], ['gr', 'grammar-error'], ['mk', 'highlight']]) {
  const r = new Range();
  r.selectNodeContents(document.getElementById(id));
  const h = new Highlight(r);
  h.type = type;
  CSS.highlights.set(id, h);
}
</script>`

// NVDA+F with the text markers Chromium gives NVDA (the page's highlights:
// spelling and grammar errors, and a highlight that is "marked"), Blink's
// alignment (start is left even right to left), and the font Chrome
// rendered with, from its own font lookup.
func TestE2EFormattingMarkers(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, formattingPage)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/fmt")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	for _, want := range []string{
		"<font> 12 pt black on white align left spelling error",
		"<font> 12 pt black on white align left grammar error",
		"<font> 12 pt black on white marked align left",
		"<font> 12 pt black on white align left", // right to left, start: left
	} {
		if nvda, _, _ := browseStep(t, b, press("NVDA+f")); !reflect.DeepEqual(withoutFont(nvda), []string{want}) {
			t.Errorf("NVDA+f: %q, want %q", nvda, want)
		}
		browseStep(t, b, press("ArrowDown"))
	}
	// The font is the one Chrome drew the text in: the first family it has
	// ("No Such Font" isn't installed), not the CSS's.
	nvda, _, _ := browseStep(t, b, press("NVDA+f"))
	if len(nvda) != 1 || strings.HasPrefix(nvda[0], "No Such Font") || strings.HasPrefix(nvda[0], "monospace") || strings.HasPrefix(nvda[0], " ") {
		t.Errorf("monospace text: %q", nvda)
	}
	t.Logf("fonts here: %q", nvda)
}

// A paragraph's CSS text-indent isn't in NVDA's formatting in browse mode:
// Chromium gives it as the "text-indent" object attribute, which NVDA's
// virtual buffer (gecko_ia2's backend copies only text-align from the
// object attributes) doesn't take, so even NVDA+F, which reports paragraph
// indentation, has none for it.
func TestE2EFormattingNoParagraphIndent(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Indent</title><p style="text-indent: 2cm; margin-left: 3cm">Indented paragraph</p>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	if nvda, _, _ := browseStep(t, b, press("NVDA+f")); !reflect.DeepEqual(withoutFont(nvda), []string{"<font> 12 pt black on white align left"}) {
		t.Errorf("NVDA+f: %q, want no indentation", nvda)
	}
}

// With reportParagraphIndentation, moving in a text field reads its first
// line indent (CSS text-indent, an IA2 object attribute: the same all
// through it) the first time after focusing it, as NVDA's format field
// cache has it, then nothing while it stays; a field without one says
// nothing.
func TestE2EFieldParagraphIndentReading(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Indent</title><textarea aria-label="Notes" rows="4" style="text-indent: 0.5in">One
Two
Three</textarea><textarea aria-label="Plain" rows="3">A
B</textarea>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	set := preset.NVDADefaults()
	set.ReportParagraphIndentation = true
	SetNVDASettings(b, &set)
	browseStep(t, b, nvdaMode(action.NVDAModeFocus), press("Tab"))
	home := func() { b.active.Evaluate(`() => document.activeElement.setSelectionRange(0, 0)`) }
	home()
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"ArrowDown", []string{"first line indent 0.50 inches", "Two"}},
		{"ArrowDown", []string{"Three"}}, // the same: nothing
		{"Tab", nil},                     // another field: its cache empty
		{"ArrowDown", []string{"B"}},     // no indent: nothing
	} {
		if s.key == "Tab" {
			browseStep(t, b, press(s.key))
			home()
			continue
		}
		if nvda, _, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("%s: NVDA %q, want %q", s.key, nvda, s.want)
		}
	}
	// Off, as by default: nothing.
	SetNVDASettings(b, nil)
	browseStep(t, b, press("Shift+Tab"))
	home()
	if nvda, _, _ := browseStep(t, b, press("ArrowDown")); !reflect.DeepEqual(nvda, []string{"Two"}) {
		t.Errorf("setting off: NVDA %q", nvda)
	}
}

// In focused text NVDA has the paragraph's first line indent (IAccessible's
// FORMAT_OBJECT_ATTRIBS), so NVDA+F in a focused field says it, in inches.
func TestE2EFormattingFieldParagraphIndent(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Indent</title><textarea aria-label="Notes" style="text-indent: 0.5in">Some text</textarea>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeFocus), press("Tab"))
	nvda, _, _ := browseStep(t, b, press("NVDA+f"))
	if len(nvda) != 1 || !strings.HasSuffix(nvda[0], "align left first line indent 0.50 inches") {
		t.Errorf("NVDA+f in the field: %q", nvda)
	}
}
