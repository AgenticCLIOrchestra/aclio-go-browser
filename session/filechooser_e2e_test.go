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
// Windows' "File not found" message box; Escape cancels. VoiceOver says
// nothing of the dialog.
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
	silentVO := func(what string, vo []string) {
		t.Helper()
		if slices.ContainsFunc(vo, func(s string) bool { return s == "Open" || s == "File name:" || strings.Contains(s, "File not found") }) {
			t.Errorf("%s: VoiceOver %q heard the Open dialog", what, vo)
		}
	}
	opened := []string{"Open", "dialog", "File name:", "combo box", "blank"}

	// Space on the file input, in focus mode, opens the dialog.
	browseStep(t, b, press("Tab"))
	nvda, vo, results := browseStep(t, b, press("Space"))
	if !ends(nvda, opened) {
		t.Errorf("Space on the file input: NVDA %q, want it to end %q", nvda, opened)
	}
	silentVO("Space", vo)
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
	// NVDA+T says its title; Tab and Shift+Tab go round its controls.
	for _, step := range []struct {
		key  string
		nvda []string
	}{
		{"NVDA+t", []string{"Open"}},
		{"Tab", []string{"Open", "button"}},
		{"Tab", []string{"Cancel", "button"}},
		{"Tab", []string{"File name:", "combo box", "blank"}},
		{"Shift+Tab", []string{"Cancel", "button"}},
		{"Shift+Tab", []string{"Open", "button"}},
		{"Shift+Tab", []string{"File name:", "combo box", "blank"}},
	} {
		if nvda, vo, _ := browseStep(t, b, press(step.key)); !reflect.DeepEqual(nvda, step.nvda) || len(vo) != 0 {
			t.Errorf("%s in the Open dialog: NVDA %q, VoiceOver %q, want %q", step.key, nvda, vo, step.nvda)
		}
	}

	// A name that isn't there: Windows' message box, then back in File name,
	// its text selected.
	if nvda, vo, _ := browseStep(t, b, typeKeys("no.txt")); !reflect.DeepEqual(nvda, []string{"n", "o", "dot", "t", "x", "t"}) || len(vo) != 0 {
		t.Errorf("typing in File name: NVDA %q, VoiceOver %q", nvda, vo)
	}
	nvda, vo, results = browseStep(t, b, press("Enter"))
	if want := []string{"Open", "dialog", "no dot txt File not found. Check the file name and try again.", "OK", "button"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("Enter on a missing name: NVDA %q, want %q", nvda, want)
	}
	silentVO("the missing name", vo)
	if len(results) != 1 || !strings.Contains(results[0], "File not found") {
		t.Errorf("Enter on a missing name: results %q", results)
	}
	if want := []string{"Open", "dialog", "File name:", "combo box", "selected no dot txt"}; !reflectEqual(t, b, press("Enter"), want) {
		t.Error("closing the message box")
	}
	if !dialogOpen(gateOf(b)) {
		t.Fatal("the Open dialog closed with the message box")
	}

	// Typing an artifact's name over the selection and Enter: the file is
	// set, NVDA is back on the input, and the page's reaction is heard.
	browseStep(t, b, typeKeys("cv.txt"))
	nvda, vo, results = browseStep(t, b, press("Enter"))
	if dialogOpen(gateOf(b)) {
		t.Fatal("the Open dialog is still open after Enter")
	}
	if !slices.Contains(nvda, "Photo") || !ends(nvda, []string{"Chosen: cv dot txt (5)"}) {
		t.Errorf("Enter on cv.txt: NVDA %q", nvda)
	}
	if !ends(vo, []string{"Chosen: cv.txt (5)"}) {
		t.Errorf("Enter on cv.txt: VoiceOver %q", vo)
	}
	silentVO("Enter on cv.txt", vo)
	if len(results) != 1 || !strings.Contains(results[0], `"cv.txt"`) {
		t.Errorf("Enter on cv.txt: results %q", results)
	}
	if v := eval(`() => document.getElementById('f').files[0].name`); v != "cv.txt" {
		t.Errorf("the input's file: %v", v)
	}

	// Escape cancels: nothing chosen, the input's cancel event fired.
	browseStep(t, b, press("Tab"))
	nvda, _, _ = browseStep(t, b, press("Space"))
	if !ends(nvda, opened) {
		t.Errorf("Space on the multiple input: NVDA %q", nvda)
	}
	if nvda, _, results := browseStep(t, b, press("Escape")); !slices.Contains(nvda, "Docs") || len(results) != 1 || !strings.Contains(results[0], "no file was chosen") {
		t.Errorf("Escape: NVDA %q, results %q", nvda, results)
	}
	if dialogOpen(gateOf(b)) {
		t.Fatal("the Open dialog is still open after Escape")
	}
	if v := eval(`() => [document.getElementById('m').files.length, window.cancelled]`); !reflect.DeepEqual(v, []any{0, 1}) {
		t.Errorf("after Escape: files, cancel events %v", v)
	}

	// In browse mode, Enter on the multiple input opens it; two names in
	// quotes pick both.
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	nvda, vo, _ = browseStep(t, b, press("Enter"))
	if !ends(nvda, opened) {
		t.Errorf("Enter in browse mode: NVDA %q", nvda)
	}
	silentVO("Enter in browse mode", vo)
	browseStep(t, b, typeKeys(`"cv.txt" "b.txt"`))
	nvda, _, _ = browseStep(t, b, press("Enter"))
	if !ends(nvda, []string{"Chosen: cv dot txt (5), b dot txt (2)"}) {
		t.Errorf("two files: NVDA %q", nvda)
	}

	// A click opens it too; VO keys do nothing there; Cancel closes it.
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	nvda, vo, _ = browseStep(t, b, click("#f"))
	if !ends(nvda, opened) {
		t.Errorf("click: NVDA %q", nvda)
	}
	silentVO("click", vo)
	if nvda, vo, results := browseStep(t, b, press("VO+ArrowRight")); len(nvda)+len(vo) != 0 || len(results) != 1 || !strings.Contains(results[0], "VoiceOver") {
		t.Errorf("VO key in the Open dialog: NVDA %q, VoiceOver %q, results %q", nvda, vo, results)
	}
	browseStep(t, b, press("Shift+Tab"))
	if _, _, results := browseStep(t, b, press("Enter")); len(results) != 1 || !strings.Contains(results[0], "Cancel") {
		t.Errorf("Cancel: results %q", results)
	}
	if dialogOpen(gateOf(b)) {
		t.Fatal("the Open dialog is still open after Cancel")
	}
	if v := eval(`() => document.getElementById('f').files[0].name`); v != "cv.txt" {
		t.Errorf("Cancel changed the input's file: %v", v)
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
}

// reflectEqual runs a, a key press, and reports whether NVDA said want.
func reflectEqual(t *testing.T, b *Browser, a action.Action, want []string) bool {
	t.Helper()
	nvda, _, _ := browseStep(t, b, a)
	if !reflect.DeepEqual(nvda, want) {
		t.Errorf("NVDA %q, want %q", nvda, want)
		return false
	}
	return true
}
