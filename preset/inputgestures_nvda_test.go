package preset

import (
	"strings"
	"testing"
)

// The scripts NVDA's Input Gestures dialog lists over Gestures: each with a
// category and a description, the bindable ones accepted by validation and
// the others refused with validation's reason; the categories are NVDA's
// SCRCAT_* names.
func TestNVDAInputGestureScripts(t *testing.T) {
	scripts := NVDAInputGestureScripts()
	if want := 2*len(NVDAGestureItems) + len(NVDAGlobalScripts) + len(nvdaUnsimulatedGlobalScripts); len(scripts) != want {
		t.Errorf("%d scripts, want %d", len(scripts), want)
	}
	seen := map[string]bool{}
	for _, s := range scripts {
		if seen[s.Script] {
			t.Errorf("%s listed twice", s.Script)
		}
		seen[s.Script] = true
		if s.Category == "" || s.Doc == "" {
			t.Errorf("%s: category %q, description %q", s.Script, s.Category, s.Doc)
		}
		err := NVDAGesturesError(map[string]string{"kb:nvda+alt+f1": s.Script})
		switch {
		case s.Refused == "" && err != nil:
			t.Errorf("%s: bindable, but validation says %v", s.Script, err)
		case s.Refused != "" && (err == nil || !strings.Contains(err.Error(), s.Refused)):
			t.Errorf("%s: refused for %q, validation says %v", s.Script, s.Refused, err)
		}
	}
	for _, c := range []struct{ script, cat, ctx, doc string }{
		{"nextArticle", "Browse mode", "", "moves to the next article"},
		{"previousToggleButton", "Browse mode", "", "moves to the previous toggle button"},
		{"toggleReportLinks", "Document formatting", "", "Toggles on and off the reporting of links"},
		{"activateInputGesturesDialog", "Configuration", "", "Shows the NVDA input gestures dialog"},
		{"reportLinkDestinationInWindow", "Tools", "script category", NVDAGlobalScriptDoc("reportLinkDestinationInWindow")},
		{"cycleOcrLanguage", "Miscellaneous", "", "Cycles through the available languages for Windows OCR"},
		{"toggleFollowMouse", "Magnifier", "", "Toggle magnifier mouse tracking"},
		{"toggleRemoteMute", "Remote Access", "remote", "Mutes or unmutes the speech coming from the remote computer"},
	} {
		for _, s := range scripts {
			if s.Script == c.script && (s.Category != c.cat || s.CategoryContext != c.ctx || s.Doc != c.doc) {
				t.Errorf("%s: %+v, want category %q (%q), description %q", c.script, s, c.cat, c.ctx, c.doc)
			}
		}
	}
	for id, want := range map[string]string{"kb:NVDA+alt+L": "kb:alt+nvda+l", "control+shift+j": "kb:ctrl+shift+j", "j": "kb:j"} {
		if got := NVDAGestureID(id); got != want {
			t.Errorf("NVDAGestureID(%q) = %q, want %q", id, got, want)
		}
	}
}
