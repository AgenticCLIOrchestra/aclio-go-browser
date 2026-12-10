package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// NVDA+R (content recognition, recogUi.recognizeNavigatorObject): on a
// heading, "Recognizing", then NVDA's Result document gains focus ("Result",
// "document", its first line); its cursor keys read and select, NVDA's Find
// isn't supported, Enter clicks the word at the cursor, Escape goes back to
// the page. On an image, whose text an OCR would read from its pixels, the
// simulation finds none; on an empty box, "Content is not visible".
func TestE2ENVDAOcr(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Shop</title>
<h1>Welcome <b>ho</b>me again</h1>
<p><img alt="Logo" width="60" height="30" src="data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='60' height='30'%3E%3Ctext x='0' y='20'%3EACME%3C/text%3E%3C/svg%3E"></p>
<div role="img" aria-label="Empty box" style="width:100px;height:0"></div>
<div id="card" role="group" aria-label="Card" style="width:300px"><span id="hit" onclick="document.getElementById('out').textContent='Opened'">Open the box</span><br>Second line</div>
<div id="out" role="status"></div>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))

	step := func(name string, want []string, keys ...string) []string {
		t.Helper()
		as := make([]action.Action, len(keys))
		for i, k := range keys {
			as[i] = press(k)
		}
		nvda, _, results := browseStep(t, b, as...)
		if want != nil && !reflect.DeepEqual(nvda, want) {
			t.Errorf("%s: NVDA %q, want %q (results %q)", name, nvda, want, results)
		}
		return nvda
	}
	step("NVDA+R on the heading", []string{"Recognizing", "Result", "document", "Welcome home again"}, "NVDA+r")
	step("ArrowRight", []string{"e"}, "ArrowRight")
	step("Control+ArrowRight", []string{"home"}, "Control+ArrowRight")
	step("End", []string{"line feed"}, "End")
	step("Home", []string{"W"}, "Home")
	step("Shift+Control+ArrowRight", []string{"Welcome selected"}, "Shift+Control+ArrowRight")
	step("NVDA+Shift+ArrowUp", []string{"Welcome selected"}, "NVDA+Shift+ArrowUp")
	step("ArrowDown", []string{"blank", "Welcome unselected"}, "ArrowDown")
	step("Control+Home", []string{"Welcome home again"}, "Control+Home")
	step("NVDA+ArrowUp", []string{"Welcome home again"}, "NVDA+ArrowUp")
	step("NVDA+Control+F", []string{"Not supported in this document"}, "NVDA+Control+f")
	step("NVDA+F3", []string{"Not supported in this document"}, "NVDA+F3")
	step("NVDA+Shift+F3", []string{"Not supported in this document"}, "NVDA+Shift+F3")
	step("NVDA+F5", []string{}, "NVDA+F5")
	step("NVDA+R again", []string{"Already in a content recognition result"}, "NVDA+r")
	// A key with no script in the Result goes to the page, not to browse mode's
	// quick navigation: no heading is announced, the Result stays open.
	if got := step("a letter goes to the page", nil, "h"); slices.Contains(got, "heading") {
		t.Errorf("a letter ran quick navigation in the Result: NVDA %q", got)
	}
	// NVDA+F7 and NVDA+Space do nothing in the Result: no tree interceptor.
	step("NVDA+F7 in the Result", []string{}, "NVDA+F7")
	step("NVDA+Space in the Result", []string{}, "NVDA+Space")
	if _, _, res := browseStep(t, b, press("NVDA+Space")); len(res) != 1 || !strings.Contains(res[0], "no browse mode document for its Result document") {
		t.Errorf("NVDA+Space in the Result: results %q, want NVDA's nothing-happened note", res)
	}
	if b.nvda.recog == nil {
		t.Fatal("NVDA+F7 or NVDA+Space closed the Result document")
	}
	if modeOf(b.nvda) != action.NVDAModeBrowse {
		t.Errorf("NVDA+Space in the Result changed the mode to %v", modeOf(b.nvda))
	}
	if b.nvda.recog == nil {
		t.Fatal("the Result document closed before Escape")
	}
	// The screen curtain isn't refused from the Result: Windows OCR doesn't
	// refresh it (recogUi._shouldBlockScreenCurtainEnable). Yes gives the
	// focus back to the Result.
	if got := step("NVDA+Control+Escape in the Result", nil, "NVDA+Control+Escape"); len(got) < 2 || !reflect.DeepEqual(got[:2], []string{"(sound: asterisk)", "Warning"}) {
		t.Errorf("NVDA+Control+Escape in the Result: NVDA %q, want the warning dialog", got)
	}
	if got := step("Yes", nil, "Alt+y"); len(got) < 4 || !reflect.DeepEqual(got[:2], []string{"Result", "document"}) ||
		!reflect.DeepEqual(got[len(got)-2:], []string{"(sound: screen curtain on)", "Temporary Screen curtain, enabled until next restart"}) {
		t.Errorf("Yes over the Result: NVDA %q", got)
	}
	step("NVDA+Control+Escape again", []string{"(sound: screen curtain off)", "Screen curtain disabled"}, "NVDA+Control+Escape")
	if b.nvda.recog == nil {
		t.Fatal("the screen curtain closed the Result document")
	}
	if got := step("Escape", nil, "Escape"); len(got) < 3 || !reflect.DeepEqual(got[:3], []string{"Shop", "document", "heading"}) {
		t.Errorf("Escape: NVDA %q, want the page's document, then its line, the heading", got)
	}
	if b.nvda.recog != nil {
		t.Error("Escape left the Result document open")
	}

	// The image: an OCR reads its pixels, the simulation has no text there.
	step("ArrowDown to the image", nil, "ArrowDown")
	step("NVDA+R on the image", []string{"Recognizing", "Result", "document", "blank"}, "NVDA+r")
	step("Escape", nil, "Escape")

	// The empty box: no area on screen.
	step("ArrowDown to the empty box", nil, "ArrowDown")
	step("NVDA+R on the empty box", []string{"Content is not visible"}, "NVDA+r")
	if b.nvda.recog != nil {
		t.Error("an empty box opened a Result document")
	}

	// A card's two lines (the navigator object moved from its text to the
	// card); Enter clicks the word at the cursor, and the page's change is
	// heard.
	step("ArrowDown to the card", nil, "ArrowDown")
	step("NVDA+Numpad8 to the card", nil, "NVDA+Numpad8")
	got := step("NVDA+R on the card", nil, "NVDA+r")
	if len(got) < 4 || !reflect.DeepEqual(got[:4], []string{"Recognizing", "Result", "document", "Open the box"}) {
		t.Errorf("NVDA+R on the card: NVDA %q", got)
	}
	step("ArrowDown in the card", []string{"Second line"}, "ArrowDown")
	step("ArrowUp in the card", []string{"Open the box"}, "ArrowUp")
	step("Control+ArrowRight", []string{"the"}, "Control+ArrowRight")
	got = step("Enter", nil, "Enter")
	if len(got) == 0 || got[len(got)-1] != "Opened" {
		t.Errorf("Enter on a word: NVDA %q, want the page's status, Opened", got)
	}
	if b.nvda.recog == nil {
		t.Error("clicking text that takes no focus closed the Result document")
	}
	step("Escape", nil, "Escape")

	// In focus mode too; focus moving elsewhere dismisses it.
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	step("NVDA+R in focus mode", nil, "NVDA+r")
	if b.nvda.recog == nil {
		t.Fatal("NVDA+R in focus mode opened no Result document")
	}
	browseStep(t, b, js(`document.getElementById('hit').tabIndex = 0; document.getElementById('hit').focus()`))
	if b.nvda.recog != nil {
		t.Error("focus moving into the page left the Result document open")
	}
}
