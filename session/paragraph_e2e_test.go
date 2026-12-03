package session

import (
	"reflect"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// Control+ArrowDown / ArrowUp move by paragraph and Alt+ArrowDown / ArrowUp
// by sentence, reading the whole unit; at the ends of the document the
// cursor stays, reading its unit again.
func TestE2EParagraphAndSentence(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/prose")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	steps := []struct {
		key  string
		want []string
	}{
		{"Control+ArrowUp", []string{"heading", "level 1", "Story"}},
		{"Control+ArrowDown", []string{"It was late. The", "link", "station", "was empty. Nobody came."}},
		{"Alt+ArrowDown", []string{"The", "link", "station", "was empty."}},
		{"Alt+ArrowDown", []string{"Nobody came."}},
		{"Alt+ArrowDown", []string{"She waited, e dot g. for a train."}}, // no break before a lower-case word; "." mid-word is "dot"
		{"Alt+ArrowDown", []string{"Then she left!"}},
		{"Alt+ArrowUp", []string{"She waited, e dot g. for a train."}},
		{"Alt+ArrowUp", []string{"Nobody came."}},
		// Mid-paragraph, Control+ArrowUp goes to the previous paragraph.
		{"Control+ArrowUp", []string{"heading", "level 1", "Story"}},
		{"Alt+ArrowDown", []string{"It was late."}},
		{"Control+ArrowDown", []string{"She waited, e dot g. for a train. Then she left!"}},
		{"Control+ArrowDown", []string{"The end"}},
		{"Control+ArrowDown", []string{"The end"}},
		{"Alt+ArrowDown", []string{"The end"}},
		{"ArrowRight", []string{"h"}}, // the cursor is at the paragraph's start
	}
	for _, s := range steps {
		if nvda, _, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("%s: NVDA %q, want %q", s.key, nvda, s.want)
		}
	}
	// Moving by paragraph drops a selection.
	browseStep(t, b, press("Shift+ArrowRight"))
	if nvda, _, _ := browseStep(t, b, press("Control+ArrowUp")); !reflect.DeepEqual(nvda, []string{"She waited, e dot g. for a train. Then she left!", "h unselected"}) {
		t.Errorf("Control+ArrowUp with a selection: NVDA %q", nvda)
	}
}

// With NVDA's "multiple line breaks" paragraph style, Control+ArrowDown /
// ArrowUp move between runs of lines with a blank line between them (here
// an empty table cell's), read as plain text; with none left, "No next
// paragraph".
func TestE2EParagraphMultiLineBreak(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/paras")
	set := preset.NVDADefaults()
	set.ParagraphStyle = preset.NVDAParagraphMultiLineBreak
	SetNVDASettings(b, &set)
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"Control+ArrowDown", []string{"B Three"}}, // its lines, as spoken
		{"Control+ArrowDown", []string{"No next paragraph"}},
		{"Control+ArrowUp", []string{"One Two A"}},
		{"Control+ArrowUp", []string{"No previous paragraph"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("%s: NVDA %q, want %q", s.key, nvda, s.want)
		}
	}
}

// A paragraph longer than the maximum line length is read whole, and its
// sentences run across its lines.
func TestE2EParagraphWrapped(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/spaces")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	nvda, _, _ := browseStep(t, b, press("Control+ArrowDown"))
	if got := strings.Join(nvda, " "); !strings.HasPrefix(got, "Alpha beta") || !strings.HasSuffix(got, "psi omega.") {
		t.Errorf("Control+ArrowDown: NVDA %q, want the whole paragraph", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("Alt+ArrowDown")); !reflect.DeepEqual(nvda, []string{"End."}) {
		t.Errorf("Alt+ArrowDown: NVDA %q", nvda)
	}
	nvda, _, _ = browseStep(t, b, press("Alt+ArrowUp"))
	if got := strings.Join(nvda, " "); !strings.HasPrefix(got, "Alpha beta") || !strings.HasSuffix(got, "psi omega.") {
		t.Errorf("Alt+ArrowUp: NVDA %q, want the long sentence", nvda)
	}
}
