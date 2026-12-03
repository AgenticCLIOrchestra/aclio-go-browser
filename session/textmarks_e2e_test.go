package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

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
