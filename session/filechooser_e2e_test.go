package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// Activating a file input opens Windows' Open dialog, which NVDA reads:
// "Open", "dialog", then its File name field. Typing is echoed; Enter picks
// the artifact named there, and the page's reaction to the change is heard
// once NVDA is back on the page's focus. A name that isn't there opens
// Windows' "File not found" message box; Escape cancels. VoiceOver, in any
// NVDA mode, reads it as Chrome's open sheet on a Mac: "sheet" (no title),
// the focused control in its words ("Open" and "Cancel" buttons), its typing
// echo, the message box with its text, the page's focus again as it closes;
// its cursor goes over the sheet and VO+Space presses a button. Command+Shift+G
// (Meta+Shift+g) opens AppKit's "Go to the folder:" field: the name and
// Return twice upload the file, NVDA saying nothing of the field.
func TestE2EFileChooser(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Upload</title>
<label for="f">Photo</label> <input type="file" id="f">
<label for="m">Docs</label> <input type="file" id="m" multiple>
<p id="out" aria-live="polite"></p>
<label for="d">Folder</label> <input type="file" id="d" webkitdirectory>
<script>
for (const id of ['f', 'm']) {
  const el = document.getElementById(id);
  el.addEventListener('change', () => {
    document.getElementById('out').textContent = 'Chosen: ' + Array.from(el.files, (f) => f.name + ' (' + f.size + ')').join(', ');
  });
  el.addEventListener('cancel', () => { window.cancelled = (window.cancelled || 0) + 1; });
}
</script>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b,
		action.Action{Type: action.TypeCreateArtifact, Data: action.CreateArtifact{Name: "cv.txt", Content: "hello"}},
		action.Action{Type: action.TypeCreateArtifact, Data: action.CreateArtifact{Name: "b.txt", Content: "hi"}},
		nvdaMode(action.NVDAModeFocus))
	eval := func(code string) any {
		t.Helper()
		v, err := b.active.Evaluate(code)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	ends := func(said, want []string) bool {
		return len(said) >= len(want) && reflect.DeepEqual(said[len(said)-len(want):], want)
	}
	opened := []string{"Open", "dialog", "File name:", "combo box", "blank"}
	// VoiceOver: AppKit's open sheet, "sheet" with no title (Chrome sets
	// none), then File name in its focus wording.
	voField := []string{"File name:", "list box pop-up", "combo box", onIn("combo box", "dialog"), "To enter text in this field, type."}
	voOpened := append([]string{"sheet"}, voField...)
	voButton := func(name string) []string {
		return []string{name, "button", onIn("button", "dialog"), "To click this button, press Control-Option-Space."}
	}
	voOpen := func(what string, vo []string) {
		t.Helper()
		if !ends(vo, voOpened) {
			t.Errorf("%s: VoiceOver %q, want it to end %q", what, vo, voOpened)
		}
	}

	// Space on the file input, in focus mode, opens the dialog.
	browseStep(t, b, press("Tab"))
	nvda, vo, results := browseStep(t, b, press("Space"))
	if !ends(nvda, opened) {
		t.Errorf("Space on the file input: NVDA %q, want it to end %q", nvda, opened)
	}
	voOpen("Space", vo)
	if len(results) != 1 || !strings.Contains(results[0], "Open") || !strings.Contains(results[0], "File name") {
		t.Errorf("Space on the file input: results %q", results)
	}
	if !dialogOpen(gateOf(b)) {
		t.Fatal("no Open dialog")
	}
	if fe, err := Focused(b); err != nil || fe == nil || fe.Name == nil || *fe.Name != "File name:" {
		t.Errorf("Focused with the Open dialog open: %+v (%v)", fe, err)
	}
	// A click on the page fails while it is open.
	if d := Perform(b, []action.Action{click("#m")}); d[0].Succeeded {
		t.Error("a click with the Open dialog open succeeded")
	}
	// NVDA+T says its title; Tab and Shift+Tab go round its controls, which
	// VoiceOver speaks in its words.
	for _, step := range []struct {
		key      string
		nvda, vo []string
	}{
		{"NVDA+t", []string{"Open"}, nil},
		{"Tab", []string{"Open", "button"}, voButton("Open")},
		{"Tab", []string{"Cancel", "button"}, voButton("Cancel")},
		{"Tab", []string{"File name:", "combo box", "blank"}, voField},
		{"Shift+Tab", []string{"Cancel", "button"}, voButton("Cancel")},
		{"Shift+Tab", []string{"Open", "button"}, voButton("Open")},
		{"Shift+Tab", []string{"File name:", "combo box", "blank"}, voField},
	} {
		if nvda, vo, _ := browseStep(t, b, press(step.key)); !slices.Equal(nvda, step.nvda) || !slices.Equal(vo, step.vo) {
			t.Errorf("%s in the Open dialog: NVDA %q, VoiceOver %q, want %q, %q", step.key, nvda, vo, step.nvda, step.vo)
		}
	}

	// A name that isn't there: Windows' message box, then back in File name,
	// its text selected. VoiceOver echoes the typing, and says the box as a
	// dialog with its text.
	if nvda, vo, _ := browseStep(t, b, typeKeys("no.txt")); !reflect.DeepEqual(nvda, []string{"n", "o", "dot", "t", "x", "t"}) || !reflect.DeepEqual(vo, []string{"n", "o", "no", "period", "t", "x", "t"}) {
		t.Errorf("typing in File name: NVDA %q, VoiceOver %q", nvda, vo)
	}
	nvda, vo, results = browseStep(t, b, press("Enter"))
	if want := []string{"Open", "dialog", "no dot txt File not found. Check the file name and try again.", "OK", "button"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("Enter on a missing name: NVDA %q, want %q", nvda, want)
	}
	if want := append([]string{"sheet", "no.txt File not found. Check the file name and try again."}, voButton("OK")...); !reflect.DeepEqual(vo, want) {
		t.Errorf("Enter on a missing name: VoiceOver %q, want %q", vo, want)
	}
	if len(results) != 1 || !strings.Contains(results[0], "File not found") {
		t.Errorf("Enter on a missing name: results %q", results)
	}
	nvda, vo, _ = browseStep(t, b, press("Enter"))
	if want := []string{"Open", "dialog", "File name:", "combo box", "selected no dot txt"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("closing the message box: NVDA %q, want %q", nvda, want)
	}
	if want := []string{"sheet", "File name:", "no.txt", "list box pop-up", "combo box", onIn("combo box", "dialog"), "To enter text in this field, type."}; !reflect.DeepEqual(vo, want) {
		t.Errorf("closing the message box: VoiceOver %q, want %q", vo, want)
	}
	if !dialogOpen(gateOf(b)) {
		t.Fatal("the Open dialog closed with the message box")
	}
	// The review cursor and object navigation over its objects (see
	// winreview.go): File name's text, the dialog above it, its controls;
	// NVDA+NumpadEnter on Cancel would close it, so focus goes back first.
	for _, step := range []struct {
		key  string
		nvda []string
	}{
		{"Numpad8", []string{"no dot txt"}},
		{"Numpad7", []string{"Top", "no dot txt"}},
		{"NVDA+Numpad8", []string{"Open", "dialog"}},
		{"Numpad8", []string{"Open"}},
		{"NVDA+Numpad2", []string{"File name:", "combo box", "selected no dot txt"}},
		{"NVDA+Numpad6", []string{"Open", "button"}},
		{"Numpad9", []string{"Bottom", "Open"}},
		{"NVDA+Numpad6", []string{"Cancel", "button"}},
		{"NVDA+Numpad6", []string{"No next"}},
		{"NVDA+NumpadSubtract", []string{"Move to focus", "File name:", "combo box", "selected no dot txt"}},
	} {
		if nvda, vo, results := browseStep(t, b, press(step.key)); !slices.Equal(nvda, step.nvda) || len(vo) != 0 || !dialogOpen(gateOf(b)) {
			t.Errorf("%s in the Open dialog: NVDA %q, VoiceOver %q, want %q (results %q)", step.key, nvda, vo, step.nvda, results)
		}
	}

	// Typing an artifact's name over the selection and Enter: the file is
	// set, NVDA is back on the input, and the page's reaction is heard.
	browseStep(t, b, typeKeys("cv.txt"))
	nvda, vo, results = browseStep(t, b, press("Enter"))
	if dialogOpen(gateOf(b)) {
		t.Fatal("the Open dialog is still open after Enter")
	}
	if !slices.Contains(nvda, "Photo") || !ends(nvda, []string{"Chosen: cv dot txt (5)", "cv dot txt"}) {
		t.Errorf("Enter on cv.txt: NVDA %q", nvda)
	}
	// VoiceOver speaks the page's focus again, then hears the reaction.
	if !slices.Contains(vo, "Photo") || !ends(vo, []string{"Chosen: cv.txt (5)"}) {
		t.Errorf("Enter on cv.txt: VoiceOver %q", vo)
	}
	if len(results) != 1 || !strings.Contains(results[0], `"cv.txt"`) {
		t.Errorf("Enter on cv.txt: results %q", results)
	}
	if v := eval(`() => document.getElementById('f').files[0].name`); v != "cv.txt" {
		t.Errorf("the input's file: %v", v)
	}

	// Escape cancels: nothing chosen, the input's cancel event fired.
	browseStep(t, b, press("Tab"))
	nvda, vo, _ = browseStep(t, b, press("Space"))
	if !ends(nvda, opened) {
		t.Errorf("Space on the multiple input: NVDA %q", nvda)
	}
	voOpen("Space on the multiple input", vo)
	if nvda, vo, results := browseStep(t, b, press("Escape")); !slices.Contains(nvda, "Docs") || !slices.Contains(vo, "Docs") || slices.Contains(vo, "File name:") || len(results) != 1 || !strings.Contains(results[0], "no file was chosen") {
		t.Errorf("Escape: NVDA %q, VoiceOver %q, results %q", nvda, vo, results)
	}
	if dialogOpen(gateOf(b)) {
		t.Fatal("the Open dialog is still open after Escape")
	}
	if v := eval(`() => [document.getElementById('m').files.length, window.cancelled]`); !reflect.DeepEqual(v, []any{0, 1}) {
		t.Errorf("after Escape: files, cancel events %v", v)
	}

	// In browse mode, Enter on the multiple input opens it (VoiceOver, a
	// separate program, reads it as in focus mode); two names in quotes
	// pick both.
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	nvda, vo, _ = browseStep(t, b, press("Enter"))
	if !ends(nvda, opened) {
		t.Errorf("Enter in browse mode: NVDA %q", nvda)
	}
	voOpen("Enter in browse mode", vo)
	browseStep(t, b, typeKeys(`"cv.txt" "b.txt"`))
	nvda, _, _ = browseStep(t, b, press("Enter"))
	if !ends(nvda, []string{"Chosen: cv dot txt (5), b dot txt (2)", "2 files"}) {
		t.Errorf("two files: NVDA %q", nvda)
	}

	// A click opens it too. VoiceOver's cursor goes over it, keyboard focus
	// following onto a control (both readers hearing it), its boundary sound
	// past Cancel; Enter on Cancel closes it, VoiceOver back on the input.
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	nvda, vo, _ = browseStep(t, b, click("#f"))
	if !ends(nvda, opened) {
		t.Errorf("click: NVDA %q", nvda)
	}
	voOpen("click", vo)
	for _, step := range []struct {
		key      string
		nvda, vo []string
	}{
		{"VO+ArrowRight", []string{"Open", "button"}, voButton("Open")},
		{"VO+ArrowRight", []string{"Cancel", "button"}, voButton("Cancel")},
		{"VO+ArrowRight", nil, []string{voSoundBoundary}},
	} {
		if nvda, vo, _ := browseStep(t, b, press(step.key)); !slices.Equal(nvda, step.nvda) || !slices.Equal(vo, step.vo) {
			t.Errorf("%s in the Open dialog: NVDA %q, VoiceOver %q, want %q, %q", step.key, nvda, vo, step.nvda, step.vo)
		}
	}
	if _, vo, results := browseStep(t, b, press("Enter")); len(results) != 1 || !strings.Contains(results[0], "Cancel") || !slices.Contains(vo, "Photo") {
		t.Errorf("Cancel: VoiceOver %q, results %q", vo, results)
	}
	if dialogOpen(gateOf(b)) {
		t.Fatal("the Open dialog is still open after Cancel")
	}
	if v := eval(`() => document.getElementById('f').files[0].name`); v != "cv.txt" {
		t.Errorf("Cancel changed the input's file: %v", v)
	}

	// "Automatically speak text in dialog boxes" off: VoiceOver says only
	// the focused control as the dialog (or its message box) opens, not its
	// "sheet" or the box's text, which its cursor still reaches.
	// NVDA is unchanged.
	SetVoiceOverDialogText(b, false)
	nvda, vo, _ = browseStep(t, b, click("#f"))
	if !ends(nvda, opened) {
		t.Errorf("click, dialog text off: NVDA %q", nvda)
	}
	if !ends(vo, voField) || slices.Contains(vo, "sheet") || slices.Contains(vo, "Open") || slices.Contains(vo, "dialog") {
		t.Errorf("click, dialog text off: VoiceOver %q, want it to end %q alone", vo, voField)
	}
	browseStep(t, b, typeKeys("no.txt"))
	const notFound = "no.txt File not found. Check the file name and try again."
	nvda, vo, _ = browseStep(t, b, press("Enter"))
	if want := []string{"Open", "dialog", "no dot txt File not found. Check the file name and try again.", "OK", "button"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("missing name, dialog text off: NVDA %q, want %q", nvda, want)
	}
	if want := voButton("OK"); !reflect.DeepEqual(vo, want) {
		t.Errorf("missing name, dialog text off: VoiceOver %q, want %q", vo, want)
	}
	for _, step := range []struct {
		key string
		vo  []string
	}{
		{"VO+ArrowLeft", []string{notFound}},
		{"VO+ArrowLeft", []string{voSoundBoundary}}, // the sheet has no title to stop on
	} {
		if nvda, vo, _ := browseStep(t, b, press(step.key)); len(nvda) != 0 || !slices.Equal(vo, step.vo) {
			t.Errorf("%s in the message box, dialog text off: NVDA %q, VoiceOver %q, want %q", step.key, nvda, vo, step.vo)
		}
	}
	browseStep(t, b, press("Enter"))
	browseStep(t, b, press("Escape"))
	SetVoiceOverDialogText(b, true)
	if dialogOpen(gateOf(b)) {
		t.Fatal("the Open dialog is still open after Escape, dialog text off")
	}

	// Alt+F4, Windows' close key, is Escape there: it closes the "File not
	// found" box as Escape does (NVDA and VoiceOver back in File name), then
	// the dialog, choosing nothing (the input keeps its file, its cancel
	// event fires), both readers back on the page's focus; the page gets no keydown.
	eval(`() => { window.keydowns = 0; addEventListener("keydown", () => window.keydowns++, true); }`)
	cancels := eval(`() => window.cancelled`)
	browseStep(t, b, click("#f"))
	browseStep(t, b, typeKeys("no.txt"), press("Enter"))
	escNVDA, escVO, _ := browseStep(t, b, press("Escape"))
	browseStep(t, b, press("Enter"))
	if nvda, vo, results := browseStep(t, b, press("Alt+F4")); !slices.Equal(nvda, escNVDA) || !slices.Equal(vo, escVO) || len(nvda) == 0 || !dialogOpen(gateOf(b)) || len(results) != 1 || !strings.Contains(results[0], "File not found") {
		t.Errorf("Alt+F4 in the File not found box: NVDA %q, VoiceOver %q, results %q; after Escape NVDA %q, VoiceOver %q", nvda, vo, results, escNVDA, escVO)
	}
	if nvda, vo, results := browseStep(t, b, press("Alt+F4")); len(nvda) == 0 || slices.Contains(nvda, "File name:") || !slices.Contains(vo, "Photo") || slices.Contains(vo, "File name:") || len(results) != 1 || !strings.HasPrefix(results[0], "Alt+F4: ") || !strings.Contains(results[0], "no file was chosen") {
		t.Errorf("Alt+F4 in the Open dialog: NVDA %q, VoiceOver %q, results %q", nvda, vo, results)
	}
	if dialogOpen(gateOf(b)) {
		t.Fatal("the Open dialog is still open after Alt+F4")
	}
	if v := eval(`() => [document.getElementById('f').files[0].name, window.cancelled, window.keydowns]`); !reflect.DeepEqual(v, []any{"cv.txt", cancels.(int) + 1, 0}) {
		t.Errorf("after Alt+F4: the file, cancel events, keydowns %v (cancel events before: %v)", v, cancels)
	}

	// A folder input (webkitdirectory) would open Chromium's folder picker,
	// not the Open dialog, which isn't simulated: nothing opens, and no
	// action fails for a dialog that is gone.
	eval(`() => { window.dirEvents = []; document.getElementById('d').addEventListener('cancel', () => window.dirEvents.push('cancel')); }`)
	nvda, _, results = browseStep(t, b, click("#d"))
	// The cancel event is dispatched off the handler's goroutine: wait for it.
	var v any
	for i := 0; i < 50; i++ {
		if v = eval(`() => window.dirEvents.join()`); v == "cancel" {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if v != "cancel" {
		t.Errorf("click on the folder input: events %v, want cancel", v)
	}
	if dialogOpen(gateOf(b)) || slices.Contains(nvda, "Open") || slices.Contains(nvda, "File name:") {
		t.Errorf("click on the folder input: NVDA %q opened the Open dialog", nvda)
	}
	if len(results) > 0 && strings.Contains(strings.Join(results, " "), "Open dialog") {
		t.Errorf("click on the folder input: results %q", results)
	}

	// The Mac way to type a path: Command+Shift+G (Meta+Shift+g) opens
	// AppKit's "Go to the folder:" field, which VoiceOver says as a sheet and
	// NVDA not at all; Return goes to the name typed, File name holding it,
	// and Return again presses Open, uploading it.
	browseStep(t, b, click("#f"))
	nvda, vo, results = browseStep(t, b, press("Meta+Shift+g"))
	if len(nvda) != 0 || len(vo) < 3 || !slices.Equal(vo[:3], []string{"sheet", "Go to the folder:", "edit text"}) || len(results) != 1 || !strings.Contains(results[0], "Go to the folder:") || !dialogOpen(gateOf(b)) {
		t.Errorf("Meta+Shift+g in the open sheet: NVDA %q, VoiceOver %q, results %q", nvda, vo, results)
	}
	if _, vo, _ := browseStep(t, b, typeKeys("b.txt")); len(vo) == 0 {
		t.Error("typing in the Go to field: no VoiceOver echo")
	}
	nvda, vo, results = browseStep(t, b, press("Enter"))
	if len(nvda) != 0 || len(vo) < 2 || !slices.Equal(vo[:2], []string{"File name:", "b.txt"}) || !dialogOpen(gateOf(b)) || len(results) != 1 || !strings.Contains(results[0], "Return again") {
		t.Errorf("Return in the Go to field: NVDA %q, VoiceOver %q, results %q", nvda, vo, results)
	}
	nvda, _, results = browseStep(t, b, press("Enter"))
	if dialogOpen(gateOf(b)) || !slices.Contains(nvda, "Chosen: b dot txt (2)") || len(results) != 1 || !strings.Contains(results[0], `"b.txt"`) {
		t.Errorf("Return again: NVDA %q, results %q", nvda, results)
	}
	if v := eval(`() => document.getElementById('f').files[0].name`); v != "b.txt" {
		t.Errorf("the input's file after Go to: %v", v)
	}
}
