package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

// downloadServer serves a page that downloads a file three ways: an
// <a download> link, a link to a Content-Disposition: attachment response,
// and a blob: URL made by script.
func downloadServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/report.csv":
			w.Header().Set("Content-Type", "text/csv")
			fmt.Fprint(w, "a,b\n1,2\n")
			return
		case "/invoice":
			w.Header().Set("Content-Type", "application/pdf")
			w.Header().Set("Content-Disposition", `attachment; filename="invoice.pdf"`)
			_, _ = w.Write([]byte("%PDF-1.4\n%%EOF\n"))
			return
		}
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Reports</title>
<a id="csv" href="/report.csv" download>Export CSV</a>
<a id="pdf" href="/invoice">Download PDF</a>
<button id="blob" onclick="const a = document.createElement('a'); a.href = window.URL.createObjectURL(new Blob(['hello'], {type: 'text/plain'})); a.download = 'notes.txt'; document.body.append(a); a.click();">Save notes</button>
<button id="other">Other</button>`)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// Chrome's download bubble, as NVDA meets it: a download the page starts
// shows the bubble without focus, and NVDA speaks Chrome's announcement as
// an alert; the action's result names the file; F6 reaches the bubble, its
// rows' buttons spoken in its dialog (NVDA reading "." and "•" as "dot"
// and "bullet" at its symbol level), Tab goes round them, NVDA's object
// navigation reads them, and Shift+F6 goes back to the page, closing it.
// Alt+Shift+A focuses it too, Escape closes it, a click in the page closes
// it unfocused. VoiceOver hears Chrome's announcement in the Mac's wording
// (listed in VO+N's Notifications menu, NVDA never hearing it), the bubble
// as a dialog as focus enters it ("Recent download history", "dialog", the
// row's button), each control as focus moves, and VO+ArrowRight /
// VO+ArrowLeft move its cursor over them, the boundary sound at the start;
// Command+Shift+Option+A focuses it as Alt+Shift+A does, without NVDA
// saying anything of the key, and Escape has VoiceOver speak the page's
// focus again.
func TestE2EChromeDownloadBubble(t *testing.T) {
	e2e(t)
	srv := downloadServer(t)
	b := openAnnouncing(t, srv, "/")
	has := func(said []string, s string) bool {
		return slices.ContainsFunc(said, func(x string) bool { return strings.Contains(x, s) })
	}
	announced := func(what string, nvda, vo []string) {
		t.Helper()
		i := slices.Index(nvda, downloadWords.inactive)
		if i < 0 || i+1 >= len(nvda) || nvda[i+1] != "alert" {
			t.Errorf("%s: NVDA %q, want Chrome's announcement, then alert", what, nvda)
		}
		if has(nvda, "Command-Shift-Option") {
			t.Errorf("%s: NVDA %q heard the Mac's announcement", what, nvda)
		}
		if !slices.Contains(vo, downloadWords.inactiveMac) || has(vo, "Alt-Shift A") {
			t.Errorf("%s: VoiceOver %q, want the Mac's announcement", what, vo)
		}
		if b.announcer.vo == nil || !slices.Contains(b.announcer.vo.notifications, downloadWords.inactiveMac) {
			t.Errorf("%s: the announcement isn't in VoiceOver's Notifications menu", what)
		}
	}
	// voButton checks a control as VoiceOver says it: its name (with name in
	// it), then "button" (its hint may follow).
	voButton := func(what string, vo []string, name string) {
		t.Helper()
		if i := slices.Index(vo, "button"); i < 1 || !strings.Contains(vo[i-1], name) {
			t.Errorf("%s: VoiceOver %q, want %q, then button", what, vo, name)
		}
	}

	// <a download>: the bubble shows, announced; the result names the file.
	nvda, vo, results := browseStep(t, b, click("#csv"))
	announced("the download link", nvda, vo)
	joined := strings.Join(results, " ")
	for _, want := range []string{`Chrome downloaded "report.csv" (8 B)`, "download bubble", `"New download available"`} {
		if !strings.Contains(joined, want) {
			t.Errorf("the download link: results %q, want %q in them", results, want)
		}
	}
	if !downloadBubbleInactive(b.nvda) || nativeUIOpen(b.nvda) {
		t.Fatalf("after the download, the bubble should be open without focus")
	}

	// F6 reaches the bubble: the dialog, then its first row's button.
	nvda, vo, results = browseStep(t, b, press("F6"))
	if !slices.Contains(nvda, "Recent download history") || !slices.Contains(nvda, "dialog") || !slices.Contains(nvda, "report dot csv 8 B bullet Done") || nvda[len(nvda)-1] != "button" {
		t.Errorf("F6: NVDA %q, want the dialog, then the row's button", nvda)
	}
	if len(vo) < 4 || vo[0] != "Recent download history" || vo[1] != "dialog" {
		t.Errorf("F6: VoiceOver %q, want the dialog, then the row's button", vo)
	}
	voButton("F6", vo, "report")
	if !downloadBubbleFocused(b.nvda) || len(results) != 1 || !strings.Contains(results[0], "download bubble") {
		t.Errorf("F6: focused %v, results %q", downloadBubbleFocused(b.nvda), results)
	}
	// Tab goes to its quick actions.
	nvda, vo, _ = browseStep(t, b, press("Tab"))
	if want := []string{"Show report dot csv in folder", "button"}; !slices.Equal(nvda, want) {
		t.Errorf("Tab in the bubble: NVDA %q, want %q", nvda, want)
	}
	voButton("Tab in the bubble", vo, "in folder")
	if slices.Contains(vo, "dialog") {
		t.Errorf("Tab in the bubble: VoiceOver %q said the dialog again", vo)
	}
	nvda, vo, _ = browseStep(t, b, press("Tab"))
	if want := []string{"Open report dot csv", "button"}; !slices.Equal(nvda, want) {
		t.Errorf("Tab again: NVDA %q, want %q", nvda, want)
	}
	voButton("Tab again", vo, "Open report")
	// Object navigation: the previous object is the folder button.
	nvda, _, _ = browseStep(t, b, press("NVDA+Numpad4"))
	if !has(nvda, "Show report dot csv in folder") {
		t.Errorf("NVDA+Numpad4 in the bubble: NVDA %q, want the previous button", nvda)
	}
	// VO+ArrowLeft: VoiceOver's cursor goes back over the controls, focus
	// following (NVDA hears it), the boundary sound at the first.
	nvda, vo, results = browseStep(t, b, press("VO+ArrowLeft"))
	voButton("VO+ArrowLeft", vo, "in folder")
	if !has(nvda, "Show report dot csv in folder") || dlControlName(dlControls(b.nvda.downloads)[b.nvda.downloads.focus], time.Now()) != "Show report.csv in folder" {
		t.Errorf("VO+ArrowLeft: NVDA %q, results %q, want focus on the folder button", nvda, results)
	}
	browseStep(t, b, press("VO+ArrowLeft"))
	_, vo, _ = browseStep(t, b, press("VO+ArrowLeft"))
	if !slices.Equal(vo, []string{voSoundBoundary}) || b.nvda.downloads.focus != 0 {
		t.Errorf("VO+ArrowLeft at the first control: VoiceOver %q, focus %d, want the boundary sound", vo, b.nvda.downloads.focus)
	}
	_, vo, _ = browseStep(t, b, press("VO+ArrowRight"))
	voButton("VO+ArrowRight", vo, "in folder")
	if !downloadBubbleFocused(b.nvda) {
		t.Errorf("VO keys took focus out of the bubble")
	}
	// Shift+F6: back to the page, the bubble closed.
	_, _, results = browseStep(t, b, press("Shift+F6"))
	if downloadBubbleFocused(b.nvda) || downloadBubbleInactive(b.nvda) || len(results) != 1 || !strings.Contains(results[0], "back to the page") {
		t.Errorf("Shift+F6: results %q, bubble still open", results)
	}
	// F6 now goes to the address bar, as before any download.
	_, _, results = browseStep(t, b, press("F6"))
	if !omniboxFocused(b) {
		t.Errorf("F6 with the bubble closed: results %q, want the address bar", results)
	}
	browseStep(t, b, press("F6"))

	// Content-Disposition: attachment: announced anew; Alt+Shift+A focuses
	// it, Escape closes it.
	nvda, vo, results = browseStep(t, b, click("#pdf"))
	announced("the attachment link", nvda, vo)
	if joined := strings.Join(results, " "); !strings.Contains(joined, `"invoice.pdf"`) {
		t.Errorf("the attachment link: results %q, want the file named", results)
	}
	nvda, _, _ = browseStep(t, b, press("Alt+Shift+A"))
	if !downloadBubbleFocused(b.nvda) || !has(nvda, "invoice dot pdf") {
		t.Errorf("Alt+Shift+A: NVDA %q, focused %v", nvda, downloadBubbleFocused(b.nvda))
	}
	_, vo, _ = browseStep(t, b, press("Escape"))
	if downloadBubbleFocused(b.nvda) || downloadBubbleInactive(b.nvda) {
		t.Errorf("Escape left the bubble open")
	}
	if !has(vo, "Download PDF") {
		t.Errorf("Escape: VoiceOver %q, want the page's focus again", vo)
	}

	// A blob: download: announced; Command+Shift+Option+A, the Mac's key,
	// focuses it, VoiceOver saying the dialog, NVDA nothing of the key.
	nvda, vo, results = browseStep(t, b, click("#blob"))
	announced("the blob download", nvda, vo)
	if joined := strings.Join(results, " "); !strings.Contains(joined, `"notes.txt"`) {
		t.Errorf("the blob download: results %q, want the file named", results)
	}
	for _, c := range []struct{ key, vo, nvda string }{{"Meta+Alt+Shift+a", "notes", "notes dot txt"}, {"Command+Shift+Option+A", "report", "report dot csv"}} {
		key := c.key
		nvda, vo, results = browseStep(t, b, press(key))
		if !downloadBubbleFocused(b.nvda) || len(results) != 1 || !strings.Contains(results[0], "Command+Shift+Option+A") {
			t.Errorf("%s: focused %v, results %q", key, downloadBubbleFocused(b.nvda), results)
		}
		if want := []string{"Recent download history", "dialog"}; len(vo) < 4 || !slices.Equal(vo[:2], want) {
			t.Errorf("%s: VoiceOver %q, want the dialog, then the row's button", key, vo)
		}
		voButton(key, vo, c.vo)
		if !has(nvda, c.nvda) || has(nvda, "command") || has(nvda, "windows") {
			t.Errorf("%s: NVDA %q, want the focus change alone", key, nvda)
		}
		browseStep(t, b, press("Escape"))
		if downloadBubbleFocused(b.nvda) || downloadBubbleInactive(b.nvda) {
			t.Errorf("%s, then Escape, left the bubble open", key)
		}
		// Open again, for the second key and the click.
		nvda, vo, _ = browseStep(t, b, click("#csv"))
		announced("the download link again", nvda, vo)
	}
	// With no bubble open without focus, the key does nothing.
	browseStep(t, b, click("#other"))
	if downloadBubbleInactive(b.nvda) {
		t.Errorf("a click in the page left the bubble open")
	}
	_, _, results = browseStep(t, b, press("Command+Shift+Option+A"))
	if downloadBubbleFocused(b.nvda) || len(results) != 1 || !strings.Contains(results[0], "nothing happened") {
		t.Errorf("Command+Shift+Option+A with no bubble: results %q", results)
	}

	// A page handler cancelling the keydown keeps Chrome from focusing the
	// bubble: the page gets the key first.
	browseStep(t, b, click("#csv"))
	if !downloadBubbleInactive(b.nvda) {
		t.Fatalf("the download link should open the bubble again")
	}
	if _, err := b.active.Evaluate(`() => addEventListener('keydown', (e) => { if (e.metaKey) e.preventDefault(); }, true)`); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b, press("Command+Shift+Option+A"))
	if downloadBubbleFocused(b.nvda) || !downloadBubbleInactive(b.nvda) {
		t.Errorf("a page cancelling the keydown: focused %v, inactive %v, want the bubble left inactive", downloadBubbleFocused(b.nvda), downloadBubbleInactive(b.nvda))
	}
}
