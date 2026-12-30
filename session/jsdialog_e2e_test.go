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

// The page's JavaScript dialogs are held open as Chrome's, and NVDA reads
// them as focus lands in them: the dialog ("<site> says", its text), then
// the focused control. Keys go to the dialog until it closes; closing it,
// NVDA speaks the page's focus again. VoiceOver, on while NVDA is in focus
// mode, reads it too (title, role word, message, then the focused control),
// and its cursor keys go over it.
func TestE2EJavaScriptDialogs(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		switch r.URL.Path {
		case "/leave":
			fmt.Fprint(w, `<!doctype html><title>Draft</title><a id="away" href="/away">Away</a>
<script>addEventListener('beforeunload', (e) => { e.preventDefault(); e.returnValue = ''; });</script>`)
		case "/away":
			fmt.Fprint(w, `<!doctype html><title>Away</title><p>Gone</p>`)
		default:
			fmt.Fprint(w, `<!doctype html><title>Dialogs</title>
<button id="a" onclick="window.r = alert('Saved')">Save</button>
<button id="c" onclick="window.r = confirm('Delete?')">Delete</button>
<button id="p" onclick="window.r = prompt('Name?', 'Ann')">Name</button>`)
		}
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	title := strings.TrimPrefix(srv.URL, "http://") + " says"
	result := func() any {
		v, err := b.active.Evaluate(`() => window.r`)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	ends := func(said, want []string) bool {
		return len(said) >= len(want) && reflect.DeepEqual(said[len(said)-len(want):], want)
	}

	// alert(): the dialog, its text and its OK button; Enter closes it, NVDA
	// back on the page's focus (the button the click focused, which the
	// dialog froze before the screen readers heard it). VoiceOver, in any of
	// NVDA's modes, says the same: title, role word, message, then OK.
	nvda, vo, results := browseStep(t, b, click("#a"))
	if !ends(nvda, []string{title, "dialog", "Saved", "OK", "button"}) {
		t.Errorf("alert: NVDA %q", nvda)
	}
	if !ends(vo, []string{title, "dialog", "Saved", "OK", "button", onIn("button", "dialog"), "To click this button, press Control-Option-Space."}) {
		t.Errorf("alert: VoiceOver %q", vo)
	}
	if len(results) != 1 || !strings.Contains(results[0], "JavaScript alert dialog") || !strings.Contains(results[0], "Escape") {
		t.Errorf("alert: results %q", results)
	}
	if fe, err := Focused(b); err != nil || fe == nil || fe.Name == nil || *fe.Name != "OK" {
		t.Errorf("Focused with the alert open: %+v (%v)", fe, err)
	}
	if nvda, vo, _ := browseStep(t, b, press("Enter")); !reflect.DeepEqual(nvda, []string{"Dialogs", "document", "Save", "button"}) || len(vo) == 0 || vo[0] != "Save" {
		t.Errorf("Enter on the alert: NVDA %q, VoiceOver %q", nvda, vo)
	}
	if dialogOpen(gateOf(b)) {
		t.Fatal("the alert is still open")
	}

	// VoiceOver's cursor in the alert: VO+ArrowLeft / VO+ArrowRight go over
	// the title, the message and OK, the boundary sound at either end;
	// VO+Space presses OK, and both readers are back on the page's focus.
	browseStep(t, b, click("#a"))
	for _, step := range []struct {
		key  string
		want []string
	}{
		{"VO+ArrowLeft", []string{"Saved"}},
		{"VO+ArrowLeft", []string{title}},
		{"VO+ArrowLeft", []string{"(sound: boundary)"}},
		{"VO+ArrowRight", []string{"Saved"}},
		{"VO+ArrowRight", []string{"OK", "button", onIn("button", "dialog"), "To click this button, press Control-Option-Space."}},
		{"VO+ArrowRight", []string{"(sound: boundary)"}},
	} {
		if nvda, vo, _ := browseStep(t, b, press(step.key)); len(nvda) != 0 || !reflect.DeepEqual(vo, step.want) {
			t.Errorf("%s in the alert: NVDA %q, VoiceOver %q, want %q", step.key, nvda, vo, step.want)
		}
	}
	if nvda, vo, results := browseStep(t, b, press("VO+Space")); !reflect.DeepEqual(nvda, []string{"Dialogs", "document", "Save", "button"}) || !reflect.DeepEqual(vo, []string{"Save", "button"}) || len(results) != 1 || !strings.Contains(results[0], "accepted") {
		t.Errorf("VO+Space on the alert's OK: NVDA %q, VoiceOver %q, results %q", nvda, vo, results)
	}
	if dialogOpen(gateOf(b)) {
		t.Fatal("the alert is still open after VO+Space")
	}

	// "Automatically speak text in dialog boxes" off: VoiceOver says only
	// the focused control as the dialog opens, not its title, role word or
	// message, which its cursor still reaches. NVDA is unchanged. A
	// prompt's field is said as before: it is named with the message.
	SetVoiceOverDialogText(b, false)
	nvda, vo, _ = browseStep(t, b, click("#p"))
	if !ends(nvda, []string{title, "dialog", "Name?", "edit", "selected Ann"}) {
		t.Errorf("prompt, dialog text off: NVDA %q", nvda)
	}
	if !ends(vo, []string{"Name?", "Ann", "edit text", onIn("edit text", "dialog"), "To enter text in this field, type."}) || slices.Contains(vo, title) || slices.Contains(vo, "dialog") {
		t.Errorf("prompt, dialog text off: VoiceOver %q", vo)
	}
	browseStep(t, b, press("Escape"))
	nvda, vo, _ = browseStep(t, b, click("#a"))
	if !ends(nvda, []string{title, "dialog", "Saved", "OK", "button"}) {
		t.Errorf("alert, dialog text off: NVDA %q", nvda)
	}
	if !ends(vo, []string{"OK", "button", onIn("button", "dialog"), "To click this button, press Control-Option-Space."}) || slices.Contains(vo, title) || slices.Contains(vo, "dialog") || slices.Contains(vo, "Saved") {
		t.Errorf("alert, dialog text off: VoiceOver %q", vo)
	}
	for _, step := range []struct {
		key  string
		want []string
	}{
		{"VO+ArrowLeft", []string{"Saved"}},
		{"VO+ArrowLeft", []string{title}},
		{"VO+ArrowRight", []string{"Saved"}},
	} {
		if nvda, vo, _ := browseStep(t, b, press(step.key)); len(nvda) != 0 || !reflect.DeepEqual(vo, step.want) {
			t.Errorf("%s in the alert, dialog text off: NVDA %q, VoiceOver %q, want %q", step.key, nvda, vo, step.want)
		}
	}
	browseStep(t, b, press("Escape"))
	SetVoiceOverDialogText(b, true)
	if dialogOpen(gateOf(b)) {
		t.Fatal("a dialog is still open after Escape")
	}

	// confirm(), from the keyboard in browse mode: Tab to the button, Enter
	// opens it; Enter presses OK (true), NVDA back in the document, reading
	// its line. Tab to
	// Cancel, then Space (false). VoiceOver, a separate program, reads the
	// dialog in browse mode as in focus mode, and its keys work there.
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Tab"))
	nvda, vo, _ = browseStep(t, b, press("Enter"))
	if !ends(nvda, []string{title, "dialog", "Delete?", "OK", "button"}) {
		t.Errorf("confirm: NVDA %q", nvda)
	}
	if !ends(vo, []string{title, "dialog", "Delete?", "OK", "button", onIn("button", "dialog"), "To click this button, press Control-Option-Space."}) {
		t.Errorf("confirm in browse mode: VoiceOver %q, want it to read the dialog", vo)
	}
	if nvda, vo, results := browseStep(t, b, press("VO+ArrowLeft")); len(nvda) != 0 || !reflect.DeepEqual(vo, []string{"Delete?"}) || len(results) != 1 || strings.Contains(results[0], "VoiceOver is off") {
		t.Errorf("VO key in the confirm in browse mode: NVDA %q, VoiceOver %q, results %q", nvda, vo, results)
	}
	if nvda, _, _ := browseStep(t, b, press("Enter")); !reflect.DeepEqual(nvda, []string{"Dialogs", "document", "button", "Save", "button", "Delete", "button", "Name"}) {
		t.Errorf("Enter on the confirm: NVDA %q", nvda)
	}
	if r := result(); r != true {
		t.Errorf("confirm, Enter: %v", r)
	}
	browseStep(t, b, press("Enter"))
	if nvda, _, _ := browseStep(t, b, press("Tab")); !reflect.DeepEqual(nvda, []string{"Cancel", "button"}) {
		t.Errorf("Tab in the confirm: NVDA %q", nvda)
	}
	browseStep(t, b, press("Space"))
	if r := result(); r != false {
		t.Errorf("confirm, Cancel: %v", r)
	}
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))

	// prompt(): the field has the default text, selected; typing replaces
	// it, echoed, and OK returns it. Escape returns null.
	nvda, vo, _ = browseStep(t, b, click("#p"))
	if !ends(nvda, []string{title, "dialog", "Name?", "edit", "selected Ann"}) {
		t.Errorf("prompt: NVDA %q", nvda)
	}
	// VoiceOver: the dialog, then the field (named with the message, which
	// Chrome hides from the dialog itself), its default text and role.
	if !ends(vo, []string{title, "dialog", "Name?", "Ann", "edit text", onIn("edit text", "dialog"), "To enter text in this field, type."}) {
		t.Errorf("prompt: VoiceOver %q", vo)
	}
	// Already selected: select all says nothing, as in NVDA.
	if nvda, _, _ := browseStep(t, b, press("Control+a")); len(nvda) != 0 {
		t.Errorf("select all with the text selected: NVDA %q", nvda)
	}
	// Typed over the selected default: the echo, then its removal (NVDA's
	// auto select detection, generalized: the text changed). VoiceOver
	// echoes the characters alone.
	if nvda, vo, _ := browseStep(t, b, typeKeys("Bob")); !reflect.DeepEqual(nvda, []string{"(higher pitch)", "B", "selection removed", "o", "b"}) || !reflect.DeepEqual(vo, []string{"(higher pitch)", "B", "o", "b"}) {
		t.Errorf("typing in the prompt: NVDA %q, VoiceOver %q", nvda, vo)
	}
	if nvda, vo, _ := browseStep(t, b, press("Control+a")); !reflect.DeepEqual(nvda, []string{"Bob selected"}) || !reflect.DeepEqual(vo, []string{"Bob", "selected"}) {
		t.Errorf("select all after typing: NVDA %q, VoiceOver %q", nvda, vo)
	}
	// Tab and Shift+Tab: VoiceOver speaks each control in its words.
	if _, vo, _ := browseStep(t, b, press("Tab")); !reflect.DeepEqual(vo, []string{"OK", "button", onIn("button", "dialog"), "To click this button, press Control-Option-Space."}) {
		t.Errorf("Tab in the prompt: VoiceOver %q", vo)
	}
	if _, vo, _ := browseStep(t, b, press("Shift+Tab")); !reflect.DeepEqual(vo, []string{"Name?", "Bob", "edit text", onIn("edit text", "dialog"), "To enter text in this field, type."}) {
		t.Errorf("Shift+Tab in the prompt: VoiceOver %q", vo)
	}
	browseStep(t, b, press("Enter"))
	if r := result(); r != "Bob" {
		t.Errorf("prompt: %v, want Bob", r)
	}
	// The prompt's field is editable text to NVDA: the caret keys speak the
	// character (or word) at the caret, Shift with them the selection's
	// change, a character typed over a selection its echo, then "selection
	// removed"; Delete the character now at the caret, Backspace the one it
	// deleted. VoiceOver echoes the text's changes, and the caret's moves as
	// in a page's field: the text passed (by character, by word, to Home /
	// End), the selection's change "… selected" / "… unselected".
	// NVDA's report commands report the field and the dialog, its typed
	// words echo with NVDA+3, NVDA+X repeats its last speech.
	browseStep(t, b, click("#p"))
	for _, step := range []struct {
		key      string
		nvda, vo []string
	}{
		{"End", []string{"blank", "Ann unselected"}, []string{"Ann", "unselected"}},
		{"ArrowLeft", []string{"n"}, []string{"n"}},
		{"Control+ArrowLeft", []string{"Ann"}, []string{"An"}},
		{"End", []string{"blank"}, []string{"Ann"}},
		{"ArrowLeft", []string{"n"}, []string{"n"}},
		{"ArrowRight", []string{"blank"}, []string{"n"}},
		{"ArrowLeft", []string{"n"}, []string{"n"}},
		{"Shift+ArrowLeft", []string{"n selected"}, []string{"n", "selected"}},
		{"Shift+ArrowRight", []string{"n unselected"}, []string{"n", "unselected"}},
		{"Home", []string{"(higher pitch)", "A"}, []string{"An"}},
		{"Control+End", []string{"Ann"}, []string{"Ann"}},
		{"ArrowUp", []string{"Ann"}, nil},
		{"Control+Home", []string{"Ann"}, []string{"Ann"}},
		{"Shift+Control+ArrowRight", []string{"Ann selected"}, []string{"Ann", "selected"}},
		{"Shift+Control+ArrowLeft", []string{"Ann unselected"}, []string{"Ann", "unselected"}},
		{"Shift+End", []string{"Ann selected"}, []string{"Ann", "selected"}},
		{"x", []string{"x", "selection removed"}, []string{"x"}},
		{"NVDA+ArrowUp", []string{"x"}, nil},
		{"NVDA+Shift+ArrowUp", []string{"No selection"}, nil},
		{"NVDA+t", []string{title}, nil},
		{"NVDA+Tab", []string{"Name?", "edit", "focused", "x"}, nil},
		{"Delete", []string{"blank"}, nil},
		{"Shift+Home", []string{"x selected"}, []string{"x", "selected"}},
		{"NVDA+Shift+ArrowUp", []string{"x selected"}, nil},
		{"Backspace", []string{"selection removed"}, []string{"(lower pitch)", "x"}},
		{"NVDA+3", []string{"Speak typed words Only in edit controls"}, nil},
		{"NVDA+x", []string{"Speak typed words Only in edit controls"}, nil},
	} {
		if nvda, vo, _ := browseStep(t, b, press(step.key)); !reflect.DeepEqual(nvda, step.nvda) || len(vo)+len(step.vo) > 0 && !reflect.DeepEqual(vo, step.vo) {
			t.Errorf("%s in the prompt: NVDA %q, VoiceOver %q, want %q, %q", step.key, nvda, vo, step.nvda, step.vo)
		}
	}
	if nvda, vo, _ := browseStep(t, b, typeKeys("hi yo")); !reflect.DeepEqual(nvda, []string{"h", "i", "hi", "space", "y", "o"}) || !reflect.DeepEqual(vo, []string{"h", "i", "hi", "y", "o"}) {
		t.Errorf("typed words in the prompt: NVDA %q, VoiceOver %q", nvda, vo)
	}
	if nvda, _, _ := browseStep(t, b, press("Control+Backspace")); !reflect.DeepEqual(nvda, []string{"yo"}) {
		t.Errorf("Control+Backspace in the prompt: NVDA %q", nvda)
	}
	browseStep(t, b, press("NVDA+3"), press("NVDA+3")) // typed words off again
	browseStep(t, b, press("Escape"))
	if r := result(); r != nil {
		t.Errorf("prompt, Escape: %v, want null", r)
	}

	// NVDA's multi-press global commands work over the dialog as over any
	// window: NVDA+T three times and NVDA+Control+X copy (the session's
	// clipboard, NVDA+C reading it), NVDA+Shift+Up arrow four times and
	// NVDA+X twice open NVDA's message window over it, which has the keys;
	// Escape (or Close) gives focus back to the dialog's field, NVDA saying
	// the dialog again. VoiceOver hears none of NVDA's windows.
	browseStep(t, b, click("#p"))
	nvda, vo, results = browseStep(t, b, press("NVDA+Shift+ArrowUp"), press("NVDA+Shift+ArrowUp"), press("NVDA+Shift+ArrowUp"), press("NVDA+Shift+ArrowUp"))
	if !ends(nvda, []string{"NVDA Message", "dialog", "NVDA Message", "Ann"}) || len(vo) != 0 || !strings.Contains(results[len(results)-1], "NVDA showed the selection") {
		t.Errorf("NVDA+Shift+ArrowUp four times in the prompt: NVDA %q, VoiceOver %q, results %q", nvda, vo, results)
	}
	if nvda, _, _ := browseStep(t, b, press("ArrowDown")); !reflect.DeepEqual(nvda, []string{"Ann"}) {
		t.Errorf("ArrowDown in the window over the prompt: NVDA %q", nvda)
	}
	if nvda, vo, results := browseStep(t, b, press("Escape")); !reflect.DeepEqual(nvda, []string{title, "dialog", "Name?", "edit", "selected Ann"}) || len(vo) != 0 || !dialogOpen(gateOf(b)) || !strings.Contains(results[0], "back in the JavaScript dialog") {
		t.Errorf("Escape in the window over the prompt: NVDA %q, VoiceOver %q, results %q, open %v", nvda, vo, results, dialogOpen(gateOf(b)))
	}
	nvda, _, results = browseStep(t, b, press("NVDA+t"), press("NVDA+t"), press("NVDA+t"))
	if !ends(nvda, []string{"Copied to clipboard: " + title}) || !strings.Contains(results[len(results)-1], "copied the title") {
		t.Errorf("NVDA+T three times in the prompt: NVDA %q, results %q", nvda, results)
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+c")); !reflect.DeepEqual(nvda, []string{title}) {
		t.Errorf("NVDA+C after copying the title: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+Control+x")); !reflect.DeepEqual(nvda, []string{"Copied to clipboard: " + title}) {
		t.Errorf("NVDA+Control+X in the prompt: NVDA %q", nvda)
	}
	if nvda, vo, _ := browseStep(t, b, press("NVDA+x"), press("NVDA+x")); !reflect.DeepEqual(nvda, []string{
		"Copied to clipboard: " + title,
		"Last spoken information", "dialog", "Last spoken information", "Copied to clipboard: " + title}) || len(vo) != 0 {
		t.Errorf("NVDA+X twice in the prompt: NVDA %q, VoiceOver %q", nvda, vo)
	}
	if nvda, _, _ := browseStep(t, b, press("Alt+c")); !reflect.DeepEqual(nvda, []string{"Copied to clipboard"}) {
		t.Errorf("Alt+C in the window over the prompt: NVDA %q", nvda)
	}
	browseStep(t, b, press("Tab"), press("Tab"))
	if nvda, _, _ := browseStep(t, b, press("Enter")); !reflect.DeepEqual(nvda, []string{title, "dialog", "Name?", "edit", "selected Ann"}) || !dialogOpen(gateOf(b)) {
		t.Errorf("Close in the window over the prompt: NVDA %q", nvda)
	}
	browseStep(t, b, press("Enter"))
	if r := result(); r != "Ann" {
		t.Errorf("prompt after NVDA's window: %v, want Ann", r)
	}
	b.announcer.mu.Lock()
	clip, pending := b.announcer.nvda.clipboard, b.announcer.nvda.clipboardPending
	b.announcer.mu.Unlock()
	if clip != "Copied to clipboard: "+title || pending != nil {
		t.Errorf("the clipboard after the prompt closed: %q (pending %v)", clip, pending)
	}

	// The review cursor and object navigation over the confirm's objects
	// (NVDA's global commands): object review reads OK's text, NVDA+Numpad8
	// goes up to the dialog, whose text is its name and message, NVDA+Numpad2
	// down to its static text, the message, which the review cursor reads;
	// NVDA+Numpad6 on to its buttons. NVDA+NumpadEnter on Cancel clicks it:
	// "Activate", focus lands on it, and it cancels the dialog.
	browseStep(t, b, click("#c"))
	for _, step := range []struct {
		key  string
		nvda []string
	}{
		{"Numpad8", []string{"OK"}},
		{"NVDA+Numpad8", []string{title, "dialog", "Delete?"}},
		{"NVDA+Numpad8", []string{"No containing object"}},
		{"Numpad8", []string{title + " Delete?"}},
		{"NVDA+Numpad2", []string{"Delete?"}},
		{"Numpad7", []string{"Top", "Delete?"}},
		{"Numpad8", []string{"Delete?"}},
		{"Numpad9", []string{"Bottom", "Delete?"}},
		{"Numpad6", []string{"question"}}, // NVDA's words: "Delete", "?" (spelled)
		{"Numpad6", []string{"Bottom", "question"}},
		{"Numpad1", []string{"e"}},
		{"Numpad3", []string{"question"}},
		{"NVDA+Numpad5", []string{"Delete?"}},
		{"NVDA+Numpad4", []string{"No previous"}},
		{"NVDA+Numpad6", []string{"OK", "button"}},
		{"NVDA+Numpad6", []string{"Cancel", "button"}},
		{"NVDA+Numpad6", []string{"No next"}},
		{"NVDA+Numpad2", []string{"No objects inside"}},
		{"NVDA+NumpadSubtract", []string{"Move to focus", "OK", "button"}},
		{"NVDA+Numpad7", []string{"Screen review", "blank"}},
		{"NVDA+Numpad7", []string{"No next review mode"}},
		{"NVDA+Numpad1", []string{"Object review", "OK"}},
		{"NVDA+Numpad6", []string{"Cancel", "button"}},
	} {
		if nvda, _, results := browseStep(t, b, press(step.key)); !reflect.DeepEqual(nvda, step.nvda) || !dialogOpen(gateOf(b)) {
			t.Errorf("%s in the confirm: NVDA %q, want %q (results %q)", step.key, nvda, step.nvda, results)
		}
	}
	if nvda, _, results := browseStep(t, b, press("NVDA+NumpadEnter")); len(nvda) < 3 || !reflect.DeepEqual(nvda[:3], []string{"Activate", "Cancel", "button"}) || len(results) != 1 || !strings.Contains(results[0], "dismissed") {
		t.Errorf("NVDA+NumpadEnter on the confirm's Cancel: NVDA %q, results %q", nvda, results)
	}
	if r := result(); r != false || dialogOpen(gateOf(b)) {
		t.Errorf("confirm, activated Cancel: %v, open %v", r, dialogOpen(gateOf(b)))
	}
	// Back on the page, the navigator object follows focus there.
	if nvda, _, _ := browseStep(t, b, press("NVDA+Numpad5")); len(nvda) == 0 || nvda[0] != "Delete" {
		t.Errorf("NVDA+Numpad5 after the confirm: NVDA %q", nvda)
	}

	// Alt+F4, Windows' close key, closes each dialog as Escape does: alert
	// dismissed, confirm and prompt cancelled (false, null), both readers
	// saying what they say after Escape, the page's focus again; the page
	// gets no keydown for it. On the page, it would close Chrome's window:
	// not simulated, nothing said, the page gets no keydown.
	keydowns := func() any {
		v, err := b.active.Evaluate(`() => window.keydowns`)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	if _, err := b.active.Evaluate(`() => { window.keydowns = 0; addEventListener("keydown", () => window.keydowns++, true); }`); err != nil {
		t.Fatal(err)
	}
	for _, sel := range []string{"#a", "#c", "#p"} {
		// Each run starts with focus on another button, so VoiceOver comes
		// back to a new item (and gives its hint) both times.
		other := "#c"
		if sel == "#c" {
			other = "#a"
		}
		reset := func() {
			if _, err := b.active.Evaluate(`() => { window.r = "unset"; }`); err != nil {
				t.Fatal(err)
			}
			browseStep(t, b, js(`document.querySelector("`+other+`").focus()`))
		}
		reset()
		browseStep(t, b, click(sel))
		escNVDA, escVO, _ := browseStep(t, b, press("Escape"))
		escR := result()
		reset()
		browseStep(t, b, click(sel))
		nvda, vo, results := browseStep(t, b, press("Alt+F4"))
		if !reflect.DeepEqual(nvda, escNVDA) || !reflect.DeepEqual(vo, escVO) || len(nvda) == 0 || len(results) != 1 || !strings.HasPrefix(results[0], "Alt+F4: ") || !strings.Contains(results[0], "dismissed") {
			t.Errorf("Alt+F4 in %s's dialog: NVDA %q, VoiceOver %q, results %q; after Escape NVDA %q, VoiceOver %q", sel, nvda, vo, results, escNVDA, escVO)
		}
		if r := result(); dialogOpen(gateOf(b)) || !reflect.DeepEqual(r, escR) || r == "unset" {
			t.Errorf("Alt+F4 in %s's dialog: open %v, answer %v, want %v as Escape", sel, dialogOpen(gateOf(b)), r, escR)
		}
	}
	nvda, vo, results = browseStep(t, b, press("Alt+F4"))
	if len(nvda) != 0 || len(vo) != 0 || len(results) != 1 || !strings.Contains(results[0], "isn't simulated") || !strings.Contains(results[0], "didn't reach the page") {
		t.Errorf("Alt+F4 on the page: NVDA %q, VoiceOver %q, results %q", nvda, vo, results)
	}
	// Input help only names it.
	nvda, _, _ = browseStep(t, b, press("NVDA+1"), press("Alt+F4"), press("NVDA+1"))
	if !slices.Contains(nvda, "alt plus f 4") {
		t.Errorf("Alt+F4 in input help: NVDA %q", nvda)
	}
	if n := keydowns(); n != 0.0 && n != 0 {
		t.Errorf("the page got %v keydowns for Alt+F4 (and Escape) in and out of its dialogs and in input help", n)
	}

	// While it is open, an action on the page fails rather than hang.
	browseStep(t, b, click("#a"))
	if d := Perform(b, []action.Action{click("#c")}); d[0].Succeeded {
		t.Error("a click with the alert open succeeded")
	}
	browseStep(t, b, press("Escape"))

	// beforeunload: Leave site?, Leave focused; Cancel keeps the page.
	if err := Navigate(b, srv.URL+"/leave"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b, nvdaMode(action.NVDAModeFocus)) // VoiceOver on: the new page left NVDA in browse mode
	nvda, vo, _ = browseStep(t, b, click("#away"))
	if !ends(nvda, []string{"Leave site?", "dialog", "Changes you made may not be saved.", "Leave", "button"}) {
		t.Errorf("beforeunload: NVDA %q", nvda)
	}
	if !ends(vo, []string{"Leave site?", "dialog", "Changes you made may not be saved.", "Leave", "button", onIn("button", "dialog"), "To click this button, press Control-Option-Space."}) {
		t.Errorf("beforeunload: VoiceOver %q", vo)
	}
	if nvda, vo, _ := browseStep(t, b, press("Tab")); !reflect.DeepEqual(nvda, []string{"Cancel", "button"}) || !reflect.DeepEqual(vo, []string{"Cancel", "button", onIn("button", "dialog"), "To click this button, press Control-Option-Space."}) {
		t.Errorf("Tab in beforeunload: NVDA %q, VoiceOver %q", nvda, vo)
	}
	browseStep(t, b, press("Enter"))
	if u := b.active.URL(); !strings.HasSuffix(u, "/leave") {
		t.Errorf("Cancel left the page: %s", u)
	}
	// Alt+F4 is Cancel there too: the page stays, both readers back on its
	// focus as after Escape.
	browseStep(t, b, click("#away"))
	escNVDA, escVO, _ := browseStep(t, b, press("Escape"))
	browseStep(t, b, click("#away"))
	nvda, vo, results = browseStep(t, b, press("Alt+F4"))
	if !reflect.DeepEqual(nvda, escNVDA) || !reflect.DeepEqual(vo, escVO) || len(results) != 1 || !strings.HasPrefix(results[0], "Alt+F4: ") || dialogOpen(gateOf(b)) {
		t.Errorf("Alt+F4 in beforeunload: NVDA %q, VoiceOver %q, results %q; after Escape NVDA %q, VoiceOver %q", nvda, vo, results, escNVDA, escVO)
	}
	if u := b.active.URL(); !strings.HasSuffix(u, "/leave") {
		t.Errorf("Alt+F4 left the page: %s", u)
	}
}
