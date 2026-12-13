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
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// notifyServer serves a page that asks for notifications, notifies (from
// the page and through its service worker), and asks for the location.
func notifyServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/sw.js" {
			w.Header().Set("Content-Type", "text/javascript")
			fmt.Fprint(w, `self.addEventListener('install', () => self.skipWaiting());`)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Chat</title>
<button id="ask" onclick="Notification.requestPermission().then((p) => { window.st = p; })">Enable notifications</button>
<button id="notify" onclick="const n = new Notification('New message', { body: 'Ann: lunch?' }); n.onshow = () => { window.ev = 'show'; }; n.onerror = () => { window.ev = 'error'; };">Notify</button>
<button id="sw" onclick="navigator.serviceWorker.register('/sw.js').then(() => navigator.serviceWorker.ready).then((r) => r.showNotification('Mail', { body: '2 new' })).then(() => { window.sw = 'shown'; }, (e) => { window.sw = String(e); })">Mail</button>
<button id="geo" onclick="navigator.geolocation.getCurrentPosition(() => { window.geo = 'ok'; }, (e) => { window.geo = e.code; })">Where</button>
<button id="other">Other</button>`)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// Chrome's permission prompt, as NVDA reads it, and a web notification
// spoken as NVDA speaks a Windows toast: in focus mode, in browse mode and
// asleep; not with Report notifications off; Block remembered; VoiceOver
// hearing none of it.
func TestE2ENotifications(t *testing.T) {
	e2e(t)
	srv := notifyServer(t)
	b := openAnnouncing(t, srv, "/")
	// http: the scheme is shown (OMIT_CRYPTOGRAPHIC), and NVDA reads its
	// slashes at its default symbol level.
	spoken := func(u string) string { return "http: slash slash " + strings.TrimPrefix(u, "http://") }
	site := spoken(srv.URL)
	value := func(expr string) any {
		t.Helper()
		v, err := b.active.Evaluate(expr)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	waitFor := func(expr string, want any) {
		t.Helper()
		for range 50 {
			if reflect.DeepEqual(value(expr), want) {
				return
			}
			time.Sleep(50 * time.Millisecond)
		}
		t.Fatalf("%s = %v, want %v", expr, value(expr), want)
	}
	ends := func(said, want []string) bool {
		return len(said) >= len(want) && reflect.DeepEqual(said[len(said)-len(want):], want)
	}
	// A click's own reading can come before or after the prompt's speech.
	has := func(said, want []string) bool {
		for i := 0; i+len(want) <= len(said); i++ {
			if reflect.DeepEqual(said[i:i+len(want)], want) {
				return true
			}
		}
		return false
	}
	// In browse mode the click's own reading and the toast race, so either
	// may come first.
	contains := func(said, want []string) bool {
		for i := 0; i+len(want) <= len(said); i++ {
			if reflect.DeepEqual(said[i:i+len(want)], want) {
				return true
			}
		}
		return false
	}
	toast := []string{"New message", "window", "Ann: lunch?"}
	silentVO := func(what string, vo []string) {
		t.Helper()
		if slices.ContainsFunc(vo, func(s string) bool {
			return strings.Contains(s, "wants to") || s == "Allow" || s == "Block" || strings.Contains(s, "New message") || strings.Contains(s, "Ann: lunch?")
		}) {
			t.Errorf("%s: VoiceOver %q heard the prompt or the toast", what, vo)
		}
	}
	if got := value(`() => Notification.permission`); got != "default" {
		t.Errorf("Notification.permission before asking = %v, want default", got)
	}

	// The page asks: the prompt takes focus, NVDA reads it as a dialog.
	nvda, vo, askResults := browseStep(t, b, click("#ask"))
	if len(askResults) != 1 || !strings.Contains(askResults[0], "permission prompt has focus") {
		t.Errorf("the click that opened the prompt reported %q", askResults)
	}
	prompt := []string{site + " wants to: Show notifications", "dialog", "Show notifications", "Allow", "button"}
	if !has(nvda, prompt) {
		t.Errorf("the prompt: NVDA %q, want it to end %q", nvda, prompt)
	}
	silentVO("the prompt", vo)
	if !permPromptFocused(b.nvda) {
		t.Fatal("the prompt doesn't have focus")
	}
	// Tab and Shift+Tab go between Allow and Block.
	if nvda, vo, _ := browseStep(t, b, press("Tab")); !reflect.DeepEqual(nvda, []string{"Block", "button"}) || len(vo) != 0 {
		t.Errorf("Tab: NVDA %q, VoiceOver %q", nvda, vo)
	}
	if nvda, _, _ := browseStep(t, b, press("Shift+Tab")); !reflect.DeepEqual(nvda, []string{"Allow", "button"}) {
		t.Errorf("Shift+Tab: NVDA %q", nvda)
	}
	// F6 leaves it for the address bar, Shift+F6 comes back to it.
	if nvda, _, _ := browseStep(t, b, press("F6")); len(nvda) == 0 || nvda[0] != omniboxName || permPromptFocused(b.nvda) {
		t.Errorf("F6 from the prompt: NVDA %q", nvda)
	}
	if nvda, _, results := browseStep(t, b, press("Shift+F6")); !reflect.DeepEqual(nvda, prompt) || len(results) != 1 || !strings.Contains(results[0], "permission prompt") {
		t.Errorf("Shift+F6 back to the prompt: NVDA %q, results %q", nvda, results)
	}
	// Allow: the page's promise settles granted, NVDA is back on the page.
	nvda, vo, results := browseStep(t, b, press("Enter"))
	if len(results) != 1 || !strings.Contains(results[0], "Pressed Allow") || !ends(nvda, []string{"Enable notifications", "button"}) {
		t.Errorf("Allow: NVDA %q, results %q", nvda, results)
	}
	silentVO("Allow", vo)
	waitFor(`() => window.st`, "granted")
	if got := value(`() => Notification.permission`); got != "granted" {
		t.Errorf("Notification.permission after Allow = %v", got)
	}
	if got := value(`async () => (await navigator.permissions.query({ name: 'notifications' })).state`); got != "granted" {
		t.Errorf("permissions.query after Allow = %v", got)
	}

	// A notification in focus mode: the toast, after the button's focus.
	nvda, vo, _ = browseStep(t, b, click("#notify"))
	if !ends(nvda, toast) {
		t.Errorf("the toast in focus mode: NVDA %q, want it to end %q", nvda, toast)
	}
	silentVO("the toast in focus mode", vo)
	waitFor(`() => window.ev`, "show")
	// Through the service worker's registration.
	nvda, _, _ = browseStep(t, b, click("#sw"))
	waitFor(`() => window.sw`, "shown")
	nvda = append(nvda, preset.NVDASaid(TakeAnnouncements(b))...)
	if !ends(nvda, []string{"Mail", "window", "2 new"}) {
		t.Errorf("showNotification: NVDA %q", nvda)
	}

	// In browse mode.
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	if nvda, vo, _ := browseStep(t, b, click("#notify")); !contains(nvda, toast) || len(vo) != 0 {
		t.Errorf("the toast in browse mode: NVDA %q, VoiceOver %q", nvda, vo)
	}

	// Asleep: the toast isn't Chrome's, so NVDA still speaks it, alone.
	browseStep(t, b, press("NVDA+Shift+s"))
	if nvda, vo, _ := browseStep(t, b, click("#notify")); !reflect.DeepEqual(nvda, toast) || len(vo) != 0 {
		t.Errorf("the toast asleep: NVDA %q, VoiceOver %q, want %q", nvda, vo, toast)
	}
	browseStep(t, b, press("NVDA+Shift+s"), nvdaMode(action.NVDAModeFocus))

	// The answer is remembered: a reload asks nothing.
	if _, err := b.active.Reload(); err != nil {
		t.Fatal(err)
	}
	TakeAnnouncements(b)
	if got := value(`() => Notification.permission`); got != "granted" {
		t.Errorf("Notification.permission after a reload = %v", got)
	}
	nvda, _, _ = browseStep(t, b, click("#ask"))
	waitFor(`() => window.st`, "granted")
	if slices.Contains(nvda, "dialog") || permPromptOf(b.nvda) != nil {
		t.Errorf("asking again after Allow opened a prompt: NVDA %q", nvda)
	}

	// Report notifications off: no toast; VoiceOver's feed is the same.
	browseStep(t, b, click("#other"))
	_, voOn, _ := browseStep(t, b, click("#notify"))
	s := preset.NVDADefaults()
	s.ReportHelpBalloons = false
	SetNVDASettings(b, &s)
	browseStep(t, b, click("#other"))
	nvda, voOff, _ := browseStep(t, b, click("#notify"))
	if slices.Contains(nvda, "New message") || slices.Contains(nvda, "window") {
		t.Errorf("the toast with Report notifications off: NVDA %q", nvda)
	}
	if !reflect.DeepEqual(voOn, voOff) {
		t.Errorf("VoiceOver's feed changed with Report notifications: on %q, off %q", voOn, voOff)
	}
	silentVO("the toast", voOn)
	SetNVDASettings(b, nil)

	// Another origin: Escape dismisses (asked again, it prompts again), Block
	// is remembered, and its notification is silent.
	other := notifyServer(t)
	if err := Navigate(b, other.URL+"/"); err != nil {
		t.Fatal(err)
	}
	TakeAnnouncements(b)
	if nvda, _, _ := browseStep(t, b, click("#ask")); !has(nvda, []string{spoken(other.URL) + " wants to: Show notifications", "dialog", "Show notifications", "Allow", "button"}) {
		t.Errorf("the other origin's prompt: NVDA %q", nvda)
	}
	if _, _, results := browseStep(t, b, press("Escape")); len(results) != 1 || !strings.Contains(results[0], "dismissed") {
		t.Errorf("Escape: results %q", results)
	}
	waitFor(`() => window.st`, "default")
	browseStep(t, b, click("#ask"), press("Tab"))
	nvda, vo, results = browseStep(t, b, press("Enter"))
	if len(results) != 1 || !strings.Contains(results[0], "Pressed Block") {
		t.Errorf("Block: NVDA %q, results %q", nvda, results)
	}
	silentVO("Block", vo)
	waitFor(`() => window.st`, "denied")
	if nvda, _, _ := browseStep(t, b, click("#notify")); slices.Contains(nvda, "New message") {
		t.Errorf("the toast after Block: NVDA %q", nvda)
	}
	waitFor(`() => window.ev`, "error")
	// The location: its own prompt line.
	if nvda, _, _ := browseStep(t, b, click("#geo")); !has(nvda, []string{spoken(other.URL) + " wants to: Know your location", "dialog", "Know your location", "Allow while visiting the site", "button"}) {
		t.Errorf("the location prompt: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("Tab")); !reflect.DeepEqual(nvda, []string{"Allow this time", "button"}) {
		t.Errorf("Tab in the location prompt: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("Shift+Tab"), press("Shift+Tab")); !reflect.DeepEqual(nvda, []string{"Allow while visiting the site", "button", "Never allow", "button"}) {
		t.Errorf("Shift+Tab round the location prompt: NVDA %q", nvda)
	}
	browseStep(t, b, press("Escape"))
	waitFor(`() => window.geo`, 1)

	// The tab navigating closes the prompt, from Go (the page's pagehide
	// can't call out as the document unloads); the new document asks again.
	browseStep(t, b, click("#geo"))
	if permPromptOf(b.nvda) == nil {
		t.Fatal("the location prompt didn't open")
	}
	if err := Navigate(b, other.URL+"/?x"); err != nil {
		t.Fatal(err)
	}
	for range 50 {
		if permPromptOf(b.nvda) == nil {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if permPromptOf(b.nvda) != nil {
		t.Error("the prompt stayed open after its tab navigated")
	}
	TakeAnnouncements(b)
	if nvda, _, _ := browseStep(t, b, click("#geo")); !slices.Contains(nvda, "dialog") {
		t.Errorf("asking from the new document: NVDA %q, want its prompt", nvda)
	}
	browseStep(t, b, press("Escape"))

	// "Allow this time" holds like Allow until the origin's last tab leaves
	// it: still granted after a same-origin navigation, asked again after
	// visiting another origin and coming back.
	geoState := `async () => (await navigator.permissions.query({ name: 'geolocation' })).state`
	browseStep(t, b, click("#geo"), press("Tab"))
	if nvda, _, results := browseStep(t, b, press("Enter")); len(results) != 1 || !strings.Contains(results[0], "Pressed Allow this time") {
		t.Errorf("Allow this time: NVDA %q, results %q", nvda, results)
	}
	waitFor(geoState, "granted")
	if nvda, _, _ := browseStep(t, b, click("#geo")); slices.Contains(nvda, "dialog") || permPromptOf(b.nvda) != nil {
		t.Errorf("asking again after Allow this time opened a prompt: NVDA %q", nvda)
	}
	if err := Navigate(b, other.URL+"/?y"); err != nil {
		t.Fatal(err)
	}
	TakeAnnouncements(b)
	waitFor(geoState, "granted")
	if err := Navigate(b, srv.URL+"/"); err != nil {
		t.Fatal(err)
	}
	if err := Navigate(b, other.URL+"/"); err != nil {
		t.Fatal(err)
	}
	TakeAnnouncements(b)
	waitFor(geoState, "prompt")
	if nvda, _, _ := browseStep(t, b, click("#geo")); !slices.Contains(nvda, "dialog") {
		t.Errorf("asking after leaving the origin: NVDA %q, want its prompt", nvda)
	}
	browseStep(t, b, press("Escape"))
}
