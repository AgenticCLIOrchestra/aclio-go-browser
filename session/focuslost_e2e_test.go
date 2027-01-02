package session

import (
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

const focusLostPage = `<!doctype html><html lang="en"><head><title>Lost</title></head><body><p>Start</p></body></html>`

// Focus lost (the focused element removed, hidden with display:none, or
// blurred): Chromium makes the document the focus, and NVDA in focus mode
// says "<title> document" (browseMode's event_gainFocus on its root, passed
// on in pass-through), then the document's text (its first line, or its
// selection), staying in focus mode with no sound. In browse mode it
// says nothing. VoiceOver, whatever NVDA's mode, says the new focus, the
// web area: the page's title, then "web content" (focusLostVO). A focus
// coming straight after wins for both.
func TestE2EFocusLost(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, focusLostPage), "/")
	// setUp inserts html and focuses its element #<id>, taking what that said.
	setUp := func(html, id string) {
		t.Helper()
		do(t, b, js(`document.body.insertAdjacentHTML('beforeend', `+"`"+html+"`"+`); document.getElementById('`+id+`').focus()`))
		heardBoth(t, b, "", 500*time.Millisecond)
	}
	cases := []struct {
		label, html, lose string
	}{
		{"removed", `<button id="ID">Remove me</button>`, `document.getElementById('ID').remove()`},
		{"hidden", `<input id="ID" aria-label="Name">`, `document.getElementById('ID').style.display = 'none'`},
		{"blurred", `<button id="ID">Blur me</button>`, `document.getElementById('ID').blur()`},
	}
	for _, mode := range []action.NVDAMode{action.NVDAModeFocus, action.NVDAModeBrowse, action.NVDAModeSleep} {
		for _, c := range cases {
			id := string(mode) + c.label
			html := strings.ReplaceAll(c.html, "ID", id)
			setUp(html, id)
			if mode != action.NVDAModeFocus {
				do(t, b, nvdaMode(mode))
				heardBoth(t, b, "", 300*time.Millisecond)
			} else if got := NVDAMode(b); got != action.NVDAModeFocus {
				t.Fatalf("%s %s: mode before %q", mode, c.label, got)
			}
			do(t, b, js(strings.ReplaceAll(c.lose, "ID", id)))
			last, wait := "document", 2*time.Second
			var want []string
			if mode == action.NVDAModeFocus {
				want = []string{"Lost", "document"}
			} else {
				last = preset.VoiceOverWebArea
			}
			vo, nvda := heardBoth(t, b, last, wait)
			if len(nvda) == 0 && len(want) == 0 {
				nvda = nil
			}
			if !reflect.DeepEqual(nvda, want) {
				t.Errorf("%s mode, %s: NVDA %q, want %q", mode, c.label, nvda, want)
			}
			if want := []string{"Lost", "web content"}; !reflect.DeepEqual(vo, want) {
				t.Errorf("%s mode, %s: VoiceOver %q, want %q", mode, c.label, vo, want)
			}
			if got := NVDAMode(b); got != mode {
				t.Errorf("%s mode, %s: mode after %q", mode, c.label, got)
			}
			// Lost once: nothing more after.
			if vo, nvda := heardBoth(t, b, "", 300*time.Millisecond); len(vo)+len(nvda) != 0 {
				t.Errorf("%s mode, %s: then VoiceOver %q, NVDA %q", mode, c.label, vo, nvda)
			}
		}
		do(t, b, nvdaMode(action.NVDAModeFocus))
		heardBoth(t, b, "", 300*time.Millisecond)
	}

	// In focus mode, the document's text after "document" (getObjectSpeech
	// with its text content, doctext.go): the root's first line, whose child
	// objects are embedded object characters, unspoken (the <p> above:
	// nothing); the text directly in the body is read up to the first
	// block; an empty document is "blank"; a selection is "selected …",
	// the root's own text in it read, a child object reached into not.
	// VoiceOver says the web area alone.
	for _, c := range []struct {
		label, body, sel string
		want             []string
	}{
		{"text in the body", `Hello <button id="x">OK</button><p>Next</p>`, "", []string{"Lost", "document", "Hello"}},
		{"empty", `<button id="x">Gone</button>`, "", []string{"Lost", "document", "blank"}},
		{"text selected", `Hello there <button id="x">OK</button><p>Next</p>`,
			`const r = document.createRange(); r.setStart(document.body.firstChild, 6); r.setEnd(document.body.firstChild, 11); getSelection().removeAllRanges(); getSelection().addRange(r)`,
			[]string{"Lost", "document", "selected there"}},
		{"body contents selected", `Hello there <button id="x">OK</button><p>Next</p>`,
			`getSelection().selectAllChildren(document.body)`,
			[]string{"Lost", "document", "selected Hello there"}},
		{"a child object selected", `Hello <button id="x">OK</button><p>Next</p>`,
			`getSelection().selectAllChildren(document.querySelector('p'))`,
			[]string{"Lost", "document", "selected"}},
	} {
		do(t, b, js(`document.body.innerHTML = '`+c.body+`'; getSelection().removeAllRanges(); document.getElementById('x').focus(); `+c.sel))
		heardBoth(t, b, "", 500*time.Millisecond)
		lose := `document.getElementById('x').blur()`
		if c.label == "empty" {
			lose = `document.getElementById('x').remove()`
		}
		do(t, b, js(lose))
		vo, nvda := heardBoth(t, b, c.want[len(c.want)-1], 2*time.Second)
		if !reflect.DeepEqual(nvda, c.want) {
			t.Errorf("focus mode, %s: NVDA %q, want %q", c.label, nvda, c.want)
		}
		if want := []string{"Lost", "web content"}; !reflect.DeepEqual(vo, want) {
			t.Errorf("focus mode, %s: VoiceOver %q, want %q", c.label, vo, want)
		}
	}
	// Browse mode: NVDA still says nothing, text or not; VoiceOver the web
	// area.
	do(t, b, js(`document.body.innerHTML = 'Hello <button id="x">OK</button>'; document.getElementById('x').focus()`))
	heardBoth(t, b, "", 500*time.Millisecond)
	do(t, b, nvdaMode(action.NVDAModeBrowse))
	heardBoth(t, b, "", 300*time.Millisecond)
	do(t, b, js(`document.getElementById('x').blur()`))
	if vo, nvda := heardBoth(t, b, preset.VoiceOverWebArea, 2*time.Second); len(nvda) != 0 || !reflect.DeepEqual(vo, []string{"Lost", "web content"}) {
		t.Errorf("browse mode, text in the body: VoiceOver %q, NVDA %q, want VoiceOver the web area alone", vo, nvda)
	}
	do(t, b, nvdaMode(action.NVDAModeFocus))
	heardBoth(t, b, "", 300*time.Millisecond)

	// A focus in the next timer task after the loss wins: NVDA says only the
	// new focus (the announcer's followed path), and VoiceOver too, with no
	// web area before it. A refocus in the same task never loses focus as
	// far as the observer sees.
	setUp(`<button id="blurred">Blurred</button><button id="next">Next</button>`, "blurred")
	do(t, b, js(`document.getElementById('blurred').blur(); setTimeout(() => document.getElementById('next').focus(), 0)`))
	vo, nvda := heardBoth(t, b, "button", 2*time.Second)
	if want := []string{"Next", "button"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("blurred then focus: NVDA %q, want %q", nvda, want)
	}
	if want := []string{"Next", "button"}; len(vo) < 2 || !reflect.DeepEqual(vo[:2], want) || slices.Contains(vo, preset.VoiceOverWebArea) { // then its hint
		t.Errorf("blurred then focus: VoiceOver %q, want %q", vo, want)
	}
}

const focusLostInlinePage = `<!doctype html><html lang="en"><head><title>Lost</title></head><body>Hello <a href="#">l</a> <button id="x">OK</button></body></html>`

// A body of inline content alone is an unignored generic (Blink keeps a
// block flow "unless it directly parents inline children"), so the root's
// text is its one embedded object character: nothing after "document".
func TestE2EFocusLostInlineBody(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, focusLostInlinePage), "/")
	do(t, b, js(`document.getElementById('x').focus()`))
	heardBoth(t, b, "", 500*time.Millisecond)
	if got := NVDAMode(b); got != action.NVDAModeFocus {
		t.Fatalf("mode before %q", got)
	}
	do(t, b, js(`document.getElementById('x').blur()`))
	vo, nvda := heardBoth(t, b, "document", 2*time.Second)
	if want := []string{"Lost", "document"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("NVDA %q, want %q", nvda, want)
	}
	if want := []string{"Lost", "web content"}; !reflect.DeepEqual(vo, want) {
		t.Errorf("VoiceOver %q, want %q", vo, want)
	}
	heardBoth(t, b, "", 700*time.Millisecond) // nothing more follows
}

const focusLostWrapPage = `<!doctype html><html lang="en"><head><title>Wrapped</title>
<style>body { width: 10em; font: 16px/1.2 sans-serif; }</style></head>
<body>Alpha bravo charlie delta echo foxtrot golf hotel india juliet kilo lima <button id="x">OK</button><p>Next</p></body></html>`

// The root's own text wrapped over several drawn lines: NVDA reads the
// root's text by line (IA2_TEXT_BOUNDARY_LINE, Chromium's kLineStart from
// its inline text boxes), so only the first drawn line follows "document".
func TestE2EFocusLostWrapped(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, focusLostWrapPage), "/")
	// The first drawn line, as the page lays it out.
	v, err := b.active.Evaluate(`() => {
  const t = document.body.firstChild, r = document.createRange();
  const top = (i) => { r.setStart(t, i); r.setEnd(t, i + 1); return r.getClientRects()[0].top; };
  let end = 0;
  while (end < t.data.length && (/\s/.test(t.data[end]) || top(end) === top(0))) end++;
  return t.data.slice(0, end).trim();
}`)
	if err != nil {
		t.Fatal(err)
	}
	first, _ := v.(string)
	if first == "" || strings.Contains(first, "lima") {
		t.Fatalf("first drawn line %q: the text doesn't wrap", first)
	}
	do(t, b, js(`document.getElementById('x').focus()`))
	heardBoth(t, b, "", 500*time.Millisecond)
	if got := NVDAMode(b); got != action.NVDAModeFocus {
		t.Fatalf("mode before %q", got)
	}
	do(t, b, js(`document.getElementById('x').blur()`))
	vo, nvda := heardBoth(t, b, first, 2*time.Second)
	if want := []string{"Wrapped", "document", first}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("NVDA %q, want %q", nvda, want)
	}
	if want := []string{"Wrapped", "web content"}; !reflect.DeepEqual(vo, want) {
		t.Errorf("VoiceOver %q, want %q", vo, want)
	}
}

const focusLostDialogPage = `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Case 47 — Screen reader comparison lab</title></head><body>
<h1>Dashboard</h1>
<div role="dialog" aria-label="Share dashboard" id="dlg"><p>Anyone with the link can view.</p>
<button id="close" onclick="document.getElementById('dlg').hidden = true">Close dialog</button></div>
<p>After</p></body></html>`

// Case 47: a dialog's "Close dialog" button hides the dialog without
// moving focus, so focus is lost to the document. Real VoiceOver with
// Chrome says focus's new place, the web area: "Case 47 — Screen reader
// comparison lab web content" (recorded on macOS 26.7.3 and 27.2.1). Its
// cursor follows focus to the web area: VO-Right goes on from the page's
// first item.
func TestE2EFocusLostDialogClosed(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, focusLostDialogPage), "/")
	do(t, b, js(`document.getElementById('close').focus()`))
	heardBoth(t, b, "", 500*time.Millisecond)
	nvda, vo, _ := browseStep(t, b, press("Enter"))
	if want := []string{"Case 47 — Screen reader comparison lab", "web content"}; !reflect.DeepEqual(vo, want) {
		t.Errorf("Enter on Close dialog: VoiceOver %q, want %q", vo, want)
	}
	if want := []string{"Case 47 — Screen reader comparison lab", "document"}; len(nvda) < 2 || !reflect.DeepEqual(nvda[:2], want) {
		t.Errorf("Enter on Close dialog: NVDA %q, want %q first", nvda, want)
	}
	if _, vo, _ := browseStep(t, b, press("VO+ArrowRight")); len(vo) < 2 || !reflect.DeepEqual(vo[:2], []string{"Dashboard", "heading level 1"}) {
		t.Errorf("VO+ArrowRight after: VoiceOver %q, want the page's first item, %q", vo, []string{"Dashboard", "heading level 1"})
	}
}

// tabOffPage opens page, Tabs onto its first control, sets NVDA's mode and
// presses key, which runs off the page's end. VoiceOver says Chrome's address
// bar, which Chromium's TakeFocus moves focus to (tabOffVO): "Address and
// search bar", the address, "edit text", the address, "selected", not the
// web area. NVDA says the address bar too, as on Control+L (tabOffNVDA):
// "Address and search bar", "edit", "selected <address>", in browse mode and
// focus mode alike, not "<title> document". Only the speech is simulated (the
// cursor stays, focus stays in the page, NVDA's mode too); the next key press
// (key again) goes back into the page, to the control next (again), heard as
// focus coming back from outside the document (title, "document"; browse mode
// then says the cursor's line, browseBack, and nothing for the control focus
// left from), as
// Chrome's Tab from the address bar does.
func tabOffPage(t *testing.T, page, key, title, again string, browseBack []string) {
	t.Helper()
	for _, mode := range []action.NVDAMode{action.NVDAModeBrowse, action.NVDAModeFocus} {
		srv := pageServer(t, page)
		b := openAnnouncing(t, srv, "/")
		browseStep(t, b, press("Tab"))
		do(t, b, nvdaMode(mode))
		heardBoth(t, b, "", 300*time.Millisecond)
		url := "http: slash slash " + strings.TrimPrefix(srv.URL, "http://") + " slash"
		nvda, vo, _ := browseStep(t, b, press(key))
		if want := []string{"Address and search bar", url, "edit text", url, "selected"}; !reflect.DeepEqual(vo, want) {
			t.Errorf("%s mode, %s off the page: VoiceOver %q, want %q", mode, key, vo, want)
		}
		if want := []string{"Address and search bar", "edit", "selected " + url}; !reflect.DeepEqual(nvda, want) {
			t.Errorf("%s mode, %s off the page: NVDA %q, want %q", mode, key, nvda, want)
		}
		if got := NVDAMode(b); got != mode {
			t.Errorf("%s mode, %s off the page: mode after %q", mode, key, got)
		}
		if omniboxFocused(b) {
			t.Errorf("%s mode, %s off the page: the simulated address bar has focus", mode, key)
		}
		nvda, vo, _ = browseStep(t, b, press(key))
		wantNVDA := []string{title, "document", again, "button"}
		if mode == action.NVDAModeBrowse {
			wantNVDA = browseBack
		}
		want := []string{again, "button"}
		if !reflect.DeepEqual(nvda, wantNVDA) || len(vo) < 2 || !reflect.DeepEqual(vo[:2], want) {
			t.Errorf("%s mode, %s again: NVDA %q, want %q; VoiceOver %q, want %q first", mode, key, nvda, wantNVDA, vo, want)
		}
	}
}

// Tab off the page's last control hands focus to Chrome's address bar.
func TestE2EFocusLostTabOffEnd(t *testing.T) {
	e2e(t)
	tabOffPage(t, `<!doctype html><html lang="en"><head><title>Tab end</title></head><body><h1>Top</h1><button>A</button></body></html>`, "Tab", "Tab end", "A", []string{"Tab end", "document", "button", "A"})
}

// A button in a disabled fieldset can't take focus, so Tab from the last real
// control still runs off the page's end.
func TestE2EFocusLostTabOffEndFieldset(t *testing.T) {
	e2e(t)
	tabOffPage(t, `<!doctype html><html lang="en"><head><title>FS</title></head><body><h1>Top</h1><button id="a">A</button><fieldset disabled><button>Off</button></fieldset></body></html>`, "Tab", "FS", "A", []string{"FS", "document", "button", "A"})
}

// Shift+Tab off the page's first control hands focus to Chrome's address bar
// too (AdvanceFocus(reverse)); Shift+Tab again goes to the page's last
// control.
func TestE2EFocusLostShiftTabOffStart(t *testing.T) {
	e2e(t)
	tabOffPage(t, `<!doctype html><html lang="en"><head><title>Tab start</title></head><body><h1>Top</h1><button>A</button><p>Mid</p><button>B</button></body></html>`, "Shift+Tab", "Tab start", "B", []string{"Tab start", "document", "button", "A", "B", "button"})
}

// A Tab onto a control that removes itself later stays in the page: the web
// area gets focus, so VoiceOver says the page (Tab is not off the page's end).
func TestE2EFocusLostTabOntoRemoved(t *testing.T) {
	e2e(t)
	page := `<!doctype html><html lang="en"><head><title>Tab gone</title></head><body><h1>Top</h1><button id="p" onfocus="setTimeout(()=>this.remove(),800)">Probe</button></body></html>`
	b := openAnnouncing(t, pageServer(t, page), "/")
	browseStep(t, b, press("Tab"))
	vo, _ := heardBoth(t, b, "web content", 3*time.Second)
	if len(vo) == 0 || vo[len(vo)-1] != "web content" {
		t.Errorf("Tab onto a button that removes itself: VoiceOver %q, want the page's web content", vo)
	}
}

// Focus moved by Tab (the cursor follows it, no VO key read it yet) and then
// lost: the cursor goes to the web area, so VO+ArrowRight says the page's
// first item (not measured: low confidence).
func TestE2EFocusLostAfterTab(t *testing.T) {
	e2e(t)
	page := `<!doctype html><html lang="en"><head><title>Tab loss</title></head><body><h1>Top</h1><p>Intro</p><button id="a">A</button><p>Text here</p><button>B</button></body></html>`
	b := openAnnouncing(t, pageServer(t, page), "/")
	browseStep(t, b, press("Tab"))
	do(t, b, js(`document.getElementById('a').blur()`))
	heardBoth(t, b, "", 500*time.Millisecond)
	if _, vo, _ := browseStep(t, b, press("VO+ArrowRight")); len(vo) < 2 || !reflect.DeepEqual(vo[:2], []string{"Top", "heading level 1"}) {
		t.Errorf("VO+ArrowRight after Tab and blur: VoiceOver %q, want the page's first item", vo)
	}
}

// Inline boxes that start on the first line but reach below the text's
// bottom (vertical-align) stay on it: layout's line boxes keep them there.
func TestE2EFocusLostWrappedInlineBoxes(t *testing.T) {
	e2e(t)
	for _, c := range []struct{ name, body, want string }{
		{"raised tall box", `Hello <span role="img" aria-label="pic" style="display:inline-block;vertical-align:top;height:100px">x</span> world and more words here <button id="x">OK</button><p>Next</p>`, "Hello world and more words here"},
		{"inline-flex box", `Hi <span role="img" aria-label="pic" style="display:inline-flex"><span>X</span></span> alpha bravo charlie delta echo foxtrot golf hotel india juliet kilo lima mike november oscar papa <button id="x">OK</button><p>Next</p>`, "Hi alpha bravo charlie delta echo foxtrot golf hotel india juliet kilo lima mike november"},
		{"lowered sub", `Water H<sub style="font-size:30px;vertical-align:-20px">2</sub>O here <button id="x">OK</button><p>Next</p>`, "Water H O here"},
	} {
		t.Run(c.name, func(t *testing.T) {
			page := `<!doctype html><html lang="en"><head><title>Boxes</title><style>body{width:40em;font:16px sans-serif}</style></head><body>` + c.body + `</body></html>`
			b := openAnnouncing(t, pageServer(t, page), "/")
			do(t, b, js(`document.getElementById('x').focus()`))
			heardBoth(t, b, "", 500*time.Millisecond)
			do(t, b, js(`document.getElementById('x').blur()`))
			_, nvda := heardBoth(t, b, c.want, 2*time.Second)
			if len(nvda) < 3 || nvda[2] != c.want {
				t.Errorf("NVDA %q, want the line %q", nvda, c.want)
			}
		})
	}
}

// Focus that comes back to the document some other way after Tab ran off its
// end (the address bar and Escape, F6, a reload) leaves the next Tab an
// ordinary move inside the document: NVDA says only the control.
func TestE2EFocusLostTabOffThenReturnOtherWay(t *testing.T) {
	e2e(t)
	page := `<!doctype html><html lang="en"><head><title>Tab back</title></head><body><h1>Top</h1><button>A</button><p>Mid</p><button>B</button></body></html>`
	for _, mode := range []action.NVDAMode{action.NVDAModeBrowse, action.NVDAModeFocus} {
		for _, c := range []struct {
			name string
			keys []string
		}{
			{"Control+L, Escape, Escape", []string{"Control+L", "Escape", "Escape"}},
			{"F6, F6", []string{"F6", "F6"}},
			{"F5", []string{"F5"}},
		} {
			b := openAnnouncing(t, pageServer(t, page), "/")
			browseStep(t, b, press("Tab"))
			browseStep(t, b, press("Tab"))
			do(t, b, nvdaMode(mode))
			heardBoth(t, b, "", 300*time.Millisecond)
			browseStep(t, b, press("Tab")) // off the page
			for _, k := range c.keys {
				browseStep(t, b, press(k))
			}
			heardBoth(t, b, "", 500*time.Millisecond)
			nvda, _, _ := browseStep(t, b, press("Tab"))
			if !reflect.DeepEqual(nvda, []string{"A", "button"}) {
				t.Errorf("%s mode, Tab off, %s, Tab: NVDA %q, want only the control", mode, c.name, nvda)
			}
		}
	}
}

// NVDA's test_i12147 (chromeTests.py): a button that removes itself when
// activated and focuses an <h4 tabindex=-1>: the new focus is announced.
func TestE2ENVDAChrome_i12147(t *testing.T) {
	e2e(t)
	b := openNVDAChrome(t, `
<div>
  <button id='trigger0'>trigger 0</button>
  <h4 id='target0' tabindex='-1'>target 0</h4>
</div>
<script>
	let trigger0 = document.querySelector('#trigger0');
	trigger0.addEventListener('click', e => {
	  let focusTarget = document.querySelector('#target0');
	  trigger0.remove();
	  focusTarget.focus();
	})
</script>`, nil)
	runNVDAChrome(t, b, "i12147", []nvdaChromeStep{
		{"Tab", "trigger 0  button"},
		{"Enter", "target 0  heading  level 4"},
	})
}
