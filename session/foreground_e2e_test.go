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
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA+B (speakForeground) reads the foreground window's objects with say
// all over objects: on a page, the document's objects from its root on
// (the simple walk), the navigator object left on the last one; a key in
// the same batch cuts it off, leaving the navigator where it was; off
// speech mode says nothing and beeps mode beeps once, the walk stalled;
// on-demand mode speaks it. In NVDA's own windows, a message box and the
// Open dialog, their own objects. VoiceOver hears none of it.
func TestE2ESpeakForeground(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Shop</title>
<h1>Basket</h1>
<div><p>Two <a href="#pay">items</a></p></div>
<ul><li>One</li><li>Two</li></ul>
<table><tr><th>H</th></tr><tr><td>c</td></tr></table>
<button id="del" onclick="window.r = confirm('Empty it?')">Empty</button>
<label for="f">Receipt</label> <input type="file" id="f">`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	// Each object as NVDA speaks it for say all; text leaves are objects
	// too, a button's included (Chromium exposes its children).
	lastObject := []string{"Receipt", "button", "No file chosen"}
	// The tree level and table cell NVDA last spoke carry on from object to
	// object and from one say all to the next (getPropertiesSpeech's
	// oldTreeLevel, oldRowNumber, ...): the first read says the list items'
	// level first and the cells' row and column; the next reads, starting
	// from the last object read, put the level last and say no row or column.
	head := []string{"Shop", "document", "Basket", "heading", "level 1", "Basket", "Two", "items", "link", "items"}
	tail := []string{"Empty", "button", "Empty", "Receipt"}
	first := slices.Concat(head, []string{"list", "level 1", "list item", "1 of 2", "bullet", "One", "list item", "2 of 2", "level 1", "bullet", "Two",
		"table", "row", "H", "column header", "row 1", "column 1", "H", "row", "c", "row 2", "c"}, tail, lastObject)
	objects := slices.Concat(head, []string{"list", "list item", "1 of 2", "level 1", "bullet", "One", "list item", "2 of 2", "level 1", "bullet", "Two",
		"table", "row", "H", "column header", "row 1", "H", "row", "c", "row 2", "c"}, tail, lastObject)

	nvda, vo, results := browseStep(t, b, press("NVDA+b"))
	if !reflect.DeepEqual(nvda, first) || len(vo) != 0 {
		t.Errorf("NVDA+B on the page: NVDA %q (VoiceOver %q), want %q", nvda, vo, first)
	}
	if len(results) != 1 || !strings.Contains(results[0], "say all over objects") || !strings.Contains(results[0], "toolbars and tabs") {
		t.Errorf("NVDA+B on the page: results %q", results)
	}
	// NVDA+X repeats the last object's speech; the navigator object is on
	// it (NVDA+Numpad5 reports it).
	if got, _, _ := browseStep(t, b, press("NVDA+x")); !reflect.DeepEqual(got, lastObject) {
		t.Errorf("NVDA+X after NVDA+B: NVDA %q, want %q", got, lastObject)
	}
	if got, _, _ := browseStep(t, b, press("NVDA+Numpad5")); !reflect.DeepEqual(got, lastObject) {
		t.Errorf("NVDA+Numpad5 after NVDA+B: NVDA %q, want %q", got, lastObject)
	}
	// navigatorOnDocument checks whether the navigator object is the document
	// (NVDA+NumpadMinus put it there).
	navigatorOnDocument := func(what string) {
		t.Helper()
		if got, _, _ := browseStep(t, b, press("NVDA+Numpad5")); len(got) < 2 || got[0] != "Shop" || got[1] != "document" {
			t.Errorf("%s: NVDA+Numpad5 says %q, want the document", what, got)
		}
	}

	// A key in the same batch cuts it off before any of it was heard: the
	// navigator object stays where it was.
	browseStep(t, b, press("NVDA+NumpadMinus"))
	do(t, b, press("NVDA+b"), press("Control"))
	cut, whole := 0, 0
	for _, s := range TakeAnnouncements(b) {
		if s.NVDA && s.NVDACutOff {
			cut++
		} else if s.NVDA {
			whole++
		}
	}
	if cut != len(objects) || whole != 0 {
		t.Errorf("NVDA+B, Control: %d items cut off, %d heard whole; want all %d cut off", cut, whole, len(objects))
	}
	navigatorOnDocument("NVDA+B cut off")

	// Focus mode: the document root is read with its text content too (it
	// is dropped only in browse mode): its line at the caret, here the
	// heading's embedded object character alone, which speaks as nothing
	// (a line with text is below).
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	if nvda, vo, _ := browseStep(t, b, press("NVDA+b")); !reflect.DeepEqual(nvda, objects) || len(vo) != 0 {
		t.Errorf("NVDA+B in focus mode: NVDA %q (VoiceOver %q), want %q", nvda, vo, objects)
	}
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))

	// Speech modes: on-demand speaks it (speakOnDemand); off says nothing
	// and beeps mode beeps once, the walk stalled, the navigator object
	// unmoved, the first object's speech kept as the last speech.
	browseStep(t, b, press("NVDA+NumpadMinus"), press("NVDA+s")) // on-demand
	if nvda, _, _ := browseStep(t, b, press("NVDA+b")); !reflect.DeepEqual(nvda, objects) {
		t.Errorf("NVDA+B in on-demand mode: NVDA %q, want %q", nvda, objects)
	}
	browseStep(t, b, press("NVDA+NumpadMinus"))
	browseStep(t, b, press("NVDA+s")) // off
	if nvda, _, results := browseStep(t, b, press("NVDA+b")); len(nvda) != 0 || len(results) != 1 || !strings.Contains(results[0], "said nothing") {
		t.Errorf("NVDA+B in off mode: NVDA %q, results %q", nvda, results)
	}
	browseStep(t, b, press("NVDA+s")) // beeps
	if nvda, _, results := browseStep(t, b, press("NVDA+b")); !reflect.DeepEqual(nvda, []string{"(beep)"}) || len(results) != 1 || !strings.Contains(results[0], "beeped once") {
		t.Errorf("NVDA+B in beeps mode: NVDA %q, results %q", nvda, results)
	}
	if got := b.nvda.lastSpeech; !reflect.DeepEqual(got, objects[:2]) {
		t.Errorf("NVDA+B in beeps mode: last speech %q, want %q", got, objects[:2])
	}
	browseStep(t, b, press("NVDA+s")) // talk
	if NVDASpeechMode(b) != preset.NVDASpeechTalk {
		t.Fatalf("speech mode %q, want talk", NVDASpeechMode(b))
	}
	navigatorOnDocument("NVDA+B stalled")

	// NVDA's settings dialog: the dialog, then its controls in order.
	browseStep(t, b, press("NVDA+Control+k"))
	nvda, vo, _ = browseStep(t, b, press("NVDA+b"))
	if len(nvda) < 4 || !reflect.DeepEqual(nvda[:4], []string{"NVDA Settings: Keyboard (normal configuration)", "dialog", "Categories:", "list"}) ||
		!slices.Contains(nvda, "Keyboard") || !reflect.DeepEqual(nvda[len(nvda)-4:], []string{"OK", "button", "Cancel", "button"}) || len(vo) != 0 {
		t.Errorf("NVDA+B in the settings dialog: NVDA %q (VoiceOver %q)", nvda, vo)
	}
	browseStep(t, b, press("Escape"))

	// NVDA's "0 matches" message box: the dialog, its message, OK.
	browseStep(t, b, press("NVDA+Control+f"), action.Action{Type: action.TypeType, Data: action.Typing{Text: "zzz"}}, press("Enter"))
	nvda, _, _ = browseStep(t, b, press("NVDA+b"))
	if want := []string{"0 matches", "dialog", "text zzz not found", "text zzz not found", "OK", "button"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("NVDA+B in the 0 matches box: NVDA %q, want %q", nvda, want)
	}
	browseStep(t, b, press("Enter"))

	// A JavaScript dialog: its own objects.
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	do(t, b, js(`document.getElementById('del').focus()`))
	TakeAnnouncements(b)
	browseStep(t, b, press("Enter"))
	nvda, vo, results = browseStep(t, b, press("NVDA+b"))
	if len(nvda) < 2 || nvda[1] != "dialog" || !slices.Contains(nvda, "Empty it?") || !reflect.DeepEqual(nvda[len(nvda)-4:], []string{"OK", "button", "Cancel", "button"}) || len(vo) != 0 {
		t.Errorf("NVDA+B in the confirm dialog: NVDA %q (VoiceOver %q)", nvda, vo)
	}
	browseStep(t, b, press("Escape"))

	// Windows' Open dialog: its simulated controls.
	do(t, b, js(`document.getElementById('f').focus()`))
	TakeAnnouncements(b)
	browseStep(t, b, press("Space"))
	nvda, vo, _ = browseStep(t, b, press("NVDA+b"))
	if want := []string{"Open", "dialog", "File name:", "combo box", "blank", "Open", "button", "Cancel", "button"}; !reflect.DeepEqual(nvda, want) || len(vo) != 0 {
		t.Errorf("NVDA+B in the Open dialog: NVDA %q (VoiceOver %q), want %q", nvda, vo, want)
	}
	browseStep(t, b, press("Escape"))

	// The document root's text content (getObjectSpeech): none in browse
	// mode; in focus mode, and review mode entered from it, its line at the
	// caret after "<title> document", or "selected …" with a selection, in
	// the root's own utterance (cut off with it, NVDA+X's last speech in
	// beeps mode).
	b = openAnnouncing(t, pageServer(t, `<!doctype html><title>Greet</title>Hello there <h1>Hi</h1><p>Bye</p>`), "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	browse, vo, _ := browseStep(t, b, press("NVDA+b"))
	if want := []string{"Greet", "document", "Hello there", "Hi", "heading", "level 1", "Hi", "Bye"}; !reflect.DeepEqual(browse, want) || len(vo) != 0 {
		t.Fatalf("NVDA+B in browse mode: NVDA %q (VoiceOver %q), want the root without its text", browse, vo)
	}
	withText := func(text string) []string { return slices.Concat(browse[:2], []string{text}, browse[2:]) }
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	if nvda, vo, _ := browseStep(t, b, press("NVDA+b")); !reflect.DeepEqual(nvda, withText("Hello there")) || len(vo) != 0 {
		t.Errorf("NVDA+B in focus mode: NVDA %q (VoiceOver %q), want %q", nvda, vo, withText("Hello there"))
	}
	do(t, b, js(`const r = document.createRange(); r.setStart(document.body.firstChild, 6); r.setEnd(document.body.firstChild, 11); getSelection().removeAllRanges(); getSelection().addRange(r)`))
	TakeAnnouncements(b)
	if nvda, vo, _ := browseStep(t, b, press("NVDA+b")); !reflect.DeepEqual(nvda, withText("selected there")) || len(vo) != 0 {
		t.Errorf("NVDA+B in focus mode with a selection: NVDA %q (VoiceOver %q), want %q", nvda, vo, withText("selected there"))
	}
	do(t, b, js(`getSelection().removeAllRanges()`))
	TakeAnnouncements(b)
	// Review mode keeps the document's: with the text from focus mode,
	// without it from browse mode.
	browseStep(t, b, nvdaMode(action.NVDAModeReview))
	if nvda, _, _ := browseStep(t, b, press("NVDA+b")); !reflect.DeepEqual(nvda, withText("Hello there")) {
		t.Errorf("NVDA+B in review mode from focus mode: NVDA %q, want %q", nvda, withText("Hello there"))
	}
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	browseStep(t, b, nvdaMode(action.NVDAModeReview))
	if nvda, _, _ := browseStep(t, b, press("NVDA+b")); !reflect.DeepEqual(nvda, browse) {
		t.Errorf("NVDA+B in review mode from browse mode: NVDA %q, want %q", nvda, browse)
	}
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	// Cut off by a key in the same batch: the text with the rest.
	do(t, b, press("NVDA+b"), press("Control"))
	cut, whole = 0, 0
	for _, s := range TakeAnnouncements(b) {
		if s.NVDA && s.NVDACutOff {
			cut++
		} else if s.NVDA {
			whole++
		}
	}
	if want := len(withText("Hello there")); cut != want || whole != 0 {
		t.Errorf("NVDA+B, Control in focus mode: %d items cut off, %d heard whole; want all %d cut off", cut, whole, want)
	}
	// Beeps mode: one beep, the root's speech with its text the last speech.
	browseStep(t, b, press("NVDA+s"), press("NVDA+s"), press("NVDA+s")) // on-demand, off, beeps
	if nvda, _, _ := browseStep(t, b, press("NVDA+b")); !reflect.DeepEqual(nvda, []string{"(beep)"}) {
		t.Errorf("NVDA+B in focus mode, beeps mode: NVDA %q", nvda)
	}
	if got, want := b.nvda.lastSpeech, withText("Hello there")[:3]; !reflect.DeepEqual(got, want) {
		t.Errorf("NVDA+B in focus mode, beeps mode: last speech %q, want %q", got, want)
	}
	browseStep(t, b, press("NVDA+s")) // talk
	if NVDASpeechMode(b) != preset.NVDASpeechTalk {
		t.Fatalf("speech mode %q, want talk", NVDASpeechMode(b))
	}
}

// NVDA+B and object navigation speak an alert as an object: with its
// Dialog overlay's description, its message text, after "alert"
// (getDialogText). Browse mode's line speech doesn't.
func TestE2ESpeakForegroundAlert(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Shop</title><div role="alert"><p>Saved</p></div>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	if nvda, vo, _ := browseStep(t, b, press("NVDA+b")); !reflect.DeepEqual(nvda, []string{"Shop", "document", "alert", "Saved", "Saved"}) || len(vo) != 0 {
		t.Errorf("NVDA+B: NVDA %q (VoiceOver %q), want the alert's text after it", nvda, vo)
	}
	browseStep(t, b, press("NVDA+NumpadMinus"))
	if nvda, _, _ := browseStep(t, b, press("NVDA+Numpad2")); !reflect.DeepEqual(nvda, []string{"alert", "Saved"}) {
		t.Errorf("NVDA+Numpad2 onto the alert: NVDA %q, want alert, Saved", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+Numpad5")); !reflect.DeepEqual(nvda, []string{"alert", "Saved"}) {
		t.Errorf("NVDA+Numpad5 on the alert: NVDA %q, want alert, Saved", nvda)
	}
	// The buffer's line: its text once, no Dialog description.
	if nvda, _, _ := browseStep(t, b, press("Control+Home")); !reflect.DeepEqual(nvda, []string{"Saved"}) {
		t.Errorf("browse mode line: NVDA %q, want Saved", nvda)
	}
}
