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

// reportLineIndentation: moving by line in a text field, a line indented
// otherwise than the last says so first ("4 space", "tab", "no indent"),
// as speech or tones; off (the default), nothing.
func TestE2ELineIndentation(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, "<!doctype html><title>Code</title><textarea aria-label=\"Code\" rows=\"6\">if x:\n    y = 1\n    z = 2\n\tw\nend</textarea>")
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	set := preset.NVDADefaults()
	set.ReportLineIndentation = preset.NVDAIndentationSpeech
	SetNVDASettings(b, &set)
	browseStep(t, b, nvdaMode(action.NVDAModeFocus), press("Tab"), press("Control+Home"))
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"ArrowDown", []string{"4 space", "y equals 1"}},
		{"ArrowDown", []string{"z equals 2"}}, // the same indentation
		{"ArrowDown", []string{"tab", "w"}},
		{"ArrowDown", []string{"no indent", "end"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("%s: NVDA %q, want %q", s.key, nvda, s.want)
		}
	}
	set.ReportLineIndentation = preset.NVDAIndentationTones
	SetNVDASettings(b, &set)
	if nvda, _, _ := browseStep(t, b, press("ArrowUp")); !reflect.DeepEqual(nvda, []string{"(sound: indent tone 247 Hz)", "w"}) {
		t.Errorf("ArrowUp with tones: NVDA %q", nvda)
	}
	// NVDA+Up arrow reads by line too: down to "end" with the setting off,
	// then on, it says its indentation, changed from the tab read last.
	set.ReportLineIndentation = preset.NVDAIndentationOff
	SetNVDASettings(b, &set)
	browseStep(t, b, press("ArrowDown"))
	set.ReportLineIndentation = preset.NVDAIndentationSpeech
	SetNVDASettings(b, &set)
	if nvda, _, _ := browseStep(t, b, press("NVDA+ArrowUp")); !reflect.DeepEqual(nvda, []string{"no indent", "end"}) {
		t.Errorf("NVDA+Up arrow in the field: NVDA %q", nvda)
	}
	// Say all in focus mode reads the field from its caret by reading
	// chunk, with no indentation, and leaves the caret at the last.
	b.active.Evaluate(`() => document.querySelector('textarea').setSelectionRange(6, 6)`) // the second line's start
	if nvda, _, _ := browseStep(t, b, press("NVDA+ArrowDown")); !reflect.DeepEqual(nvda, []string{"y equals 1", "z equals 2", "w", "end"}) {
		t.Errorf("say all in the field: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+ArrowUp")); len(nvda) < 1 || !reflect.DeepEqual(nvda[len(nvda)-1:], []string{"end"}) {
		t.Errorf("after say all, the caret's line: NVDA %q", nvda)
	}
}

// In browse mode, a <pre>'s lines are lines of their own, as NVDA's buffer
// breaks them, and with reportLineIndentation one indented otherwise than
// the last says so first; say all reads no indentation.
func TestE2EBrowseIndentation(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, "<!doctype html><title>Code</title><p>Intro</p><pre>if x:\n    y = 1\n\tz\nend</pre><p>Out</p>")
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	set := preset.NVDADefaults()
	set.ReportLineIndentation = preset.NVDAIndentationSpeech
	SetNVDASettings(b, &set)
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"ArrowDown", []string{"if x:"}},
		{"ArrowDown", []string{"4 space", "y equals 1"}},
		{"ArrowDown", []string{"tab", "z"}},
		{"ArrowDown", []string{"no indent", "end"}},
		{"ArrowDown", []string{"Out"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("%s: NVDA %q, want %q", s.key, nvda, s.want)
		}
	}
	if nvda, _, _ := browseStep(t, b, press("Control+Home"), press("NVDA+ArrowDown")); !reflect.DeepEqual(nvda[len(nvda)-6:], []string{"Intro", "if x:", "y equals 1", "z", "end", "Out"}) {
		t.Errorf("say all: NVDA %q", nvda)
	}
	// NVDA+Up arrow reads by line too: moved to "y = 1" with the setting
	// off (nothing read of indentation), then on, it says the indentation.
	set.ReportLineIndentation = preset.NVDAIndentationOff
	SetNVDASettings(b, &set)
	browseStep(t, b, press("Control+Home"), press("ArrowDown"), press("ArrowDown"), press("ArrowDown"), press("ArrowDown")) // end
	browseStep(t, b, press("ArrowUp"), press("ArrowUp"))                                                                    // y = 1
	set.ReportLineIndentation = preset.NVDAIndentationSpeech
	SetNVDASettings(b, &set)
	if nvda, _, _ := browseStep(t, b, press("NVDA+ArrowUp")); !reflect.DeepEqual(nvda, []string{"4 space", "y equals 1"}) {
		t.Errorf("NVDA+Up arrow: NVDA %q", nvda)
	}
}

// Moving by character onto a tab says "tab", its own symbol, as NVDA's
// spelling (processSpeechSymbol) has it: in a text field and in a <pre> in
// browse mode.
func TestE2ETabCharacter(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, "<!doctype html><title>Tabs</title><textarea aria-label=\"Code\">a&#9;b</textarea><pre>x\ty</pre>")
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeFocus), press("Tab"), press("Control+Home"))
	steps := []struct {
		key  string
		want []string
	}{
		{"ArrowRight", []string{"tab"}},
		{"ArrowRight", []string{"b"}},
		{"ArrowLeft", []string{"tab"}},
	}
	for _, s := range steps {
		if nvda, _, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("in the field, %s: NVDA %q, want %q", s.key, nvda, s.want)
		}
	}
	// The <pre>'s line, "x", tab, "y", from its start.
	browseStep(t, b, press("Escape"), nvdaMode(action.NVDAModeBrowse), press("Control+End"), press("Home"))
	steps[1].want = []string{"y"}
	for _, s := range steps {
		if nvda, _, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("in the pre, %s: NVDA %q, want %q", s.key, nvda, s.want)
		}
	}
}
