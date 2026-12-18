package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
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
// it unfocused. VoiceOver hears none of it.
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
		if has(vo, "dialog is not currently focused") {
			t.Errorf("%s: VoiceOver %q heard the bubble", what, vo)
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
	if len(vo) != 0 {
		t.Errorf("F6: VoiceOver %q, want nothing", vo)
	}
	if !downloadBubbleFocused(b.nvda) || len(results) != 1 || !strings.Contains(results[0], "download bubble") {
		t.Errorf("F6: focused %v, results %q", downloadBubbleFocused(b.nvda), results)
	}
	// Tab goes to its quick actions.
	nvda, _, _ = browseStep(t, b, press("Tab"))
	if want := []string{"Show report dot csv in folder", "button"}; !slices.Equal(nvda, want) {
		t.Errorf("Tab in the bubble: NVDA %q, want %q", nvda, want)
	}
	nvda, _, _ = browseStep(t, b, press("Tab"))
	if want := []string{"Open report dot csv", "button"}; !slices.Equal(nvda, want) {
		t.Errorf("Tab again: NVDA %q, want %q", nvda, want)
	}
	// Object navigation: the previous object is the folder button.
	nvda, _, _ = browseStep(t, b, press("NVDA+Numpad4"))
	if !has(nvda, "Show report dot csv in folder") {
		t.Errorf("NVDA+Numpad4 in the bubble: NVDA %q, want the previous button", nvda)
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
	browseStep(t, b, press("Escape"))
	if downloadBubbleFocused(b.nvda) || downloadBubbleInactive(b.nvda) {
		t.Errorf("Escape left the bubble open")
	}

	// A blob: download: announced; a click in the page closes the bubble.
	nvda, vo, results = browseStep(t, b, click("#blob"))
	announced("the blob download", nvda, vo)
	if joined := strings.Join(results, " "); !strings.Contains(joined, `"notes.txt"`) {
		t.Errorf("the blob download: results %q, want the file named", results)
	}
	browseStep(t, b, click("#other"))
	if downloadBubbleInactive(b.nvda) {
		t.Errorf("a click in the page left the bubble open")
	}
}
