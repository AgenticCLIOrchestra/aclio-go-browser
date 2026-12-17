package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// srOnlyPage has links and a button whose text ends in visually hidden
// (sr-only) text, out of flow, a visible control, and the issue's own
// link, its hidden word capitalised.
const srOnlyPage = `<!doctype html><title>sr-only</title>
<style>.sr-only{position:absolute;width:1px;height:1px;padding:0;margin:-1px;overflow:hidden;clip:rect(0,0,0,0);white-space:nowrap;border:0}</style>
<p>Start</p>
<p><a href="#a">Edit<span class="sr-only">revenue</span></a></p>
<p><a href="#b">Edit <span class="sr-only">revenue</span></a></p>
<p><a href="#c">Edit<span class="sr-only"> revenue</span></a></p>
<p><a href="#d">Edit <span>revenue</span></a></p>
<p><a href="#e">Edit<span class="sr-only">Revenue</span></a></p>
<p><button>Delete<span class="sr-only"> row</span></button></p>`

// Visually hidden text after a link's or a button's text is read by NVDA as
// Chrome's hypertext has it, run together ("Editrevenue"): the sr-only span
// is out of flow, so layout drops the space next to it, and Chrome's
// hypertext and NVDA's buffer add none. A space that is laid out stays.
// The buffer's "EditRevenue" is said "Edit Revenue": NVDA's builtin speech
// dictionary splits it at the capital, as real NVDA's synthesizer hears it
// (its Speech Viewer shows the text before that). VoiceOver reads the
// accessible name, which has the space, for all of them.
func TestE2ESrOnlyText(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, srOnlyPage), "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	for _, c := range []struct {
		key      string
		nvda, vo []string
	}{
		{"Tab", []string{"Editrevenue", "same page", "link"}, []string{"link", "Edit revenue"}},
		{"Tab", []string{"Editrevenue", "same page", "link"}, []string{"link", "Edit revenue"}},
		{"Tab", []string{"Editrevenue", "same page", "link"}, []string{"link", "Edit revenue"}},
		{"Tab", []string{"Edit revenue", "same page", "link"}, []string{"link", "Edit revenue"}},
		{"Tab", []string{"Edit Revenue", "same page", "link"}, []string{"link", "Edit Revenue"}},
		{"Tab", []string{"Deleterow", "button"}, []string{"Delete row", "button"}},
		{"Control+Home", nil, nil},
		{"k", []string{"Editrevenue", "same page", "link"}, nil},
		{"k", []string{"Editrevenue", "same page", "link"}, nil},
		{"k", []string{"Editrevenue", "same page", "link"}, nil},
		{"k", []string{"Edit revenue", "same page", "link"}, nil},
		{"k", []string{"Edit Revenue", "same page", "link"}, nil},
		{"Shift+K", []string{"Edit revenue", "same page", "link"}, nil},
	} {
		nvda, vo, _ := browseStep(t, b, press(c.key))
		if c.nvda == nil {
			continue
		}
		if !reflect.DeepEqual(nvda, c.nvda) {
			t.Errorf("%s: NVDA %q, want %q", c.key, nvda, c.nvda)
		}
		if c.vo != nil && (len(vo) < len(c.vo) || !reflect.DeepEqual(vo[:len(c.vo)], c.vo)) {
			t.Errorf("%s: VoiceOver %q, want %q first", c.key, vo, c.vo)
		}
	}
}
