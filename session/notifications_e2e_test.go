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
<button id="alert" onclick="window.n = new Notification('Meeting', { body: 'Starts now', requireInteraction: true }); window.n.onclose = () => { window.closes = (window.closes || 0) + 1; };">Alert</button>
<button id="other">Other</button>`)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// Chrome's permission prompt, as NVDA reads it, and a web notification
// spoken as NVDA speaks a Windows toast: in focus mode, in browse mode and
// asleep; not with Report notifications off; Block remembered. VoiceOver,
// in any NVDA mode, reads the prompt as a dialog (title, role word, text,
// then the focused button), its cursor keys go over it and VO+Space presses
// a button; it speaks the notification's banner ("Google Chrome", title,
// site, body) and lists it in its Notifications menu (VO+N).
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
	toast := []string{"New message", "window", "Ann: lunch?"}
	// silentVO checks that VoiceOver heard neither the prompt nor the
	// banner.
	silentVO := func(what string, vo []string) {
		t.Helper()
		if slices.ContainsFunc(vo, func(s string) bool {
			return strings.Contains(s, "wants to") || s == "Allow" || s == "Block" || strings.Contains(s, "New message") || strings.Contains(s, "Ann: lunch?")
		}) {
			t.Errorf("%s: VoiceOver %q heard the prompt or the toast", what, vo)
		}
	}
	// VoiceOver's banner: the app, the title, the site without its scheme,
	// the body.
	banner := func(u string) []string {
		return []string{"Google Chrome", "New message", strings.TrimPrefix(u, "http://"), "Ann: lunch?"}
	}
	// VoiceOver's wording of a button in the prompt, with its hint after its
	// pause.
	voButton := func(name string) []string {
		return []string{name, "button", onIn("button", "dialog"), buttonHint}
	}
	if got := value(`() => Notification.permission`); got != "default" {
		t.Errorf("Notification.permission before asking = %v, want default", got)
	}

	// "Automatically speak text in dialog boxes" off: VoiceOver says only the
	// focused button as the prompt opens; its cursor still reaches the title
	// and the text. NVDA is unchanged. Escape dismisses it, so the page can
	// ask again below.
	SetVoiceOverDialogText(b, false)
	nvda, vo, _ := browseStep(t, b, click("#ask"))
	offPrompt := []string{site + " wants to: Show notifications", "dialog", "Show notifications", "Allow", "button"}
	if !has(nvda, offPrompt) {
		t.Errorf("the prompt, dialog text off: NVDA %q, want it to contain %q", nvda, offPrompt)
	}
	if !has(vo, voButton("Allow")) || slices.Contains(vo, "dialog") || slices.Contains(vo, "Show notifications") || slices.Contains(vo, site+" wants to: Show notifications") {
		t.Errorf("the prompt, dialog text off: VoiceOver %q", vo)
	}
	for _, step := range []struct {
		key  string
		want []string
	}{
		{"VO+ArrowLeft", []string{"Show notifications"}},
		{"VO+ArrowLeft", []string{site + " wants to: Show notifications"}},
		{"VO+ArrowRight", []string{"Show notifications"}},
	} {
		if nvda, vo, _ := browseStep(t, b, press(step.key)); len(nvda) != 0 || !reflect.DeepEqual(vo, step.want) {
			t.Errorf("%s in the prompt, dialog text off: NVDA %q, VoiceOver %q, want %q", step.key, nvda, vo, step.want)
		}
	}
	if _, _, results := browseStep(t, b, press("Escape")); len(results) != 1 || !strings.Contains(results[0], "dismissed") {
		t.Errorf("Escape, dialog text off: results %q", results)
	}
	SetVoiceOverDialogText(b, true)
	// Alt+F4, Windows' close key, closes it unanswered as Escape does, both
	// readers back on the page's focus; the page may ask again.
	browseStep(t, b, click("#ask"))
	if nvda, vo, results := browseStep(t, b, press("Alt+F4")); len(results) != 1 || !strings.HasPrefix(results[0], "Alt+F4: Chrome closed its permission prompt unanswered") || len(nvda) == 0 || len(vo) == 0 {
		t.Errorf("Alt+F4 in the prompt: NVDA %q, VoiceOver %q, results %q", nvda, vo, results)
	}
	if got := value(`() => Notification.permission`); got != "default" {
		t.Errorf("Notification.permission after Alt+F4 = %v, want default", got)
	}

	// The page asks: the prompt takes focus, NVDA reads it as a dialog.
	nvda, vo, askResults := browseStep(t, b, click("#ask"))
	if len(askResults) != 1 || !strings.Contains(askResults[0], "permission prompt has focus") {
		t.Errorf("the click that opened the prompt reported %q", askResults)
	}
	prompt := []string{site + " wants to: Show notifications", "dialog", "Show notifications", "Allow", "button"}
	if !has(nvda, prompt) {
		t.Errorf("the prompt: NVDA %q, want it to contain %q", nvda, prompt)
	}
	// VoiceOver (Automatically speak text in dialog boxes): the title as
	// Chrome prints it, through VoiceOver's punctuation level (which reads
	// "//" as "slash slash" too), "dialog", the text, then Allow.
	if voPrompt := append([]string{site + " wants to: Show notifications", "dialog", "Show notifications"}, voButton("Allow")...); !ends(vo, voPrompt) {
		t.Errorf("the prompt: VoiceOver %q, want it to end %q", vo, voPrompt)
	}
	if !permPromptFocused(b.nvda) {
		t.Fatal("the prompt doesn't have focus")
	}
	// Tab and Shift+Tab go between Allow and Block, VoiceOver speaking each
	// focus change.
	if nvda, vo, _ := browseStep(t, b, press("Tab")); !reflect.DeepEqual(nvda, []string{"Block", "button"}) || !reflect.DeepEqual(vo, voButton("Block")) {
		t.Errorf("Tab: NVDA %q, VoiceOver %q", nvda, vo)
	}
	if nvda, _, _ := browseStep(t, b, press("Shift+Tab")); !reflect.DeepEqual(nvda, []string{"Allow", "button"}) {
		t.Errorf("Shift+Tab: NVDA %q", nvda)
	}
	// VoiceOver's cursor goes over the title, the text and the buttons, the
	// boundary sound at either end, focus following it onto Block (both
	// readers hear it) and back; its other keys do nothing there, and none
	// reaches the page.
	value(`() => { window.keys = []; addEventListener('keydown', (e) => window.keys.push(e.key), true); }`)
	for _, step := range []struct {
		key       string
		nvda, vo  []string
		focusedOn string
	}{
		{"VO+ArrowLeft", []string{}, []string{"Show notifications"}, "Allow"},
		{"VO+ArrowLeft", []string{}, []string{site + " wants to: Show notifications"}, "Allow"},
		{"VO+ArrowLeft", []string{}, []string{"(sound: boundary)"}, "Allow"},
		{"VO+ArrowRight", []string{}, []string{"Show notifications"}, "Allow"},
		{"VO+ArrowRight", []string{}, voButton("Allow"), "Allow"},
		{"VO+ArrowRight", []string{"Block", "button"}, voButton("Block"), "Block"},
		{"VO+ArrowRight", []string{}, []string{"(sound: boundary)"}, "Block"},
		{"VO+ArrowLeft", []string{"Allow", "button"}, voButton("Allow"), "Allow"},
		{"VO+Shift+ArrowDown", []string{}, []string{}, "Allow"},
	} {
		nvda, vo, _ := browseStep(t, b, press(step.key))
		if !reflect.DeepEqual(nvda, step.nvda) || !reflect.DeepEqual(vo, step.vo) {
			t.Errorf("%s in the prompt: NVDA %q, VoiceOver %q, want %q, %q", step.key, nvda, vo, step.nvda, step.vo)
		}
		if p := permPromptOf(b.nvda); p == nil || !p.focused || permButtons(p)[p.focus] != step.focusedOn {
			t.Fatalf("%s in the prompt: focus isn't on %s", step.key, step.focusedOn)
		}
	}
	if keys := pageKeys(t, b); len(keys) != 0 {
		t.Errorf("VO keys in the prompt reached the page: %q", keys)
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
	// VoiceOver too speaks the page's focus again.
	if !ends(vo, []string{"Enable notifications", "button"}) || slices.Contains(vo, "Allow") {
		t.Errorf("Allow: VoiceOver %q", vo)
	}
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
	// VoiceOver: the banner, after the button's focus, cutting nothing off.
	if !ends(vo, banner(srv.URL)) || !reflect.DeepEqual(vo[:2], []string{"Notify", "button"}) {
		t.Errorf("the banner in focus mode: VoiceOver %q, want it to end %q", vo, banner(srv.URL))
	}
	waitFor(`() => window.ev`, "show")
	// VO+N lists the banner while it is shown.
	if _, vo, results := browseStep(t, b, press("VO+N")); !reflect.DeepEqual(vo, []string{"Notifications", strings.Join(banner(srv.URL), ", ")}) || len(results) != 1 || !strings.Contains(results[0], "1 item") {
		t.Errorf("VO+N after the banner: VoiceOver %q, results %q", vo, results)
	}
	browseStep(t, b, press("Escape"))

	// A notification that requires interaction: NVDA's toast as ever;
	// VoiceOver says "Notification Alert" and the banner's items, its cursor
	// moving onto the alert, outside the page.
	onAlert := func() bool {
		b.announcer.mu.Lock()
		defer b.announcer.mu.Unlock()
		return voOnAlert(b.announcer)
	}
	alertsOpen := func() int {
		b.announcer.mu.Lock()
		defer b.announcer.mu.Unlock()
		return len(b.announcer.vo.alerts)
	}
	host := strings.TrimPrefix(srv.URL, "http://")
	alertItems := []string{"Google Chrome", "Meeting", host, "Starts now"}
	nvda, vo, _ = browseStep(t, b, click("#alert"))
	if !ends(nvda, []string{"Meeting", "window", "Starts now"}) {
		t.Errorf("the alert: NVDA %q, want the toast", nvda)
	}
	if !has(vo, append([]string{"Notification Alert"}, alertItems...)) || slices.Contains(vo, "Notify") {
		t.Errorf("the alert: VoiceOver %q, want %q", vo, append([]string{"Notification Alert"}, alertItems...))
	}
	if !ends(vo, []string{"Actions available", "Close", "Options"}) {
		t.Errorf("the alert: VoiceOver %q, want the hint at the end", vo)
	}
	if !onAlert() {
		t.Fatal("VoiceOver's cursor isn't on the alert")
	}
	waitFor(`() => window.ev`, "show")
	value(`() => { window.keys = []; }`)
	for _, step := range []struct {
		key, result string
		vo          []string
	}{
		{"VO+Fn+F3", "described the notification alert", alertItems},
		{"VO+Fn+F4", "described the notification alert", alertItems},
		{"VO+Shift+N", "hint", []string{"Actions available", "Close", "Options"}},
		{"VO+A", "outside the page", []string{}},
		{"VO+Command+Space", "Actions menu for the notification alert", []string{"Actions", "Close"}},
		{"ArrowDown", "selected item 2 of 2", []string{"Options"}},
		{"Escape", "closed without moving", []string{}},
		{"VO+N", "item", []string{"Notifications", strings.Join(alertItems, ", ")}}, // newest first, a banner perhaps still shown after it
		{"Escape", "closed without moving", []string{}},
	} {
		nvda, vo, results := browseStep(t, b, press(step.key))
		if len(nvda) != 0 || !reflect.DeepEqual(vo, step.vo) || len(results) != 1 || !strings.Contains(results[0], step.result) {
			t.Errorf("%s on the alert: NVDA %q, VoiceOver %q, results %q; want VoiceOver %q, a result with %q", step.key, nvda, vo, results, step.vo, step.result)
		}
		if !onAlert() {
			t.Fatalf("%s took VoiceOver's cursor off the alert", step.key)
		}
	}
	if keys := pageKeys(t, b); len(keys) != 0 {
		t.Errorf("VO keys on the alert reached the page: %q", keys)
	}
	// A navigation key takes the cursor back into the page, where it was (on
	// the Alert button: VO+ArrowLeft reads the one before it); the alert
	// stays listed past a banner's five seconds, until the page closes it.
	if _, vo, results := browseStep(t, b, press("VO+ArrowLeft")); !has(vo, []string{"Where", "button"}) || len(results) != 1 || !strings.Contains(results[0], "left the notification alert") || onAlert() {
		t.Errorf("VO+ArrowLeft on the alert: VoiceOver %q, results %q", vo, results)
	}
	value(`() => { window.n.close(); }`)
	for range 50 {
		if alertsOpen() == 0 {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if alertsOpen() != 0 {
		t.Error("the alert stayed open after the page closed it")
	}
	waitFor(`() => window.closes`, 1)
	// VO+Command+Space, then Close, closes it: the page's close event fires.
	browseStep(t, b, click("#alert"))
	if !onAlert() {
		t.Fatal("VoiceOver's cursor isn't on the second alert")
	}
	browseStep(t, b, press("VO+Command+Space"))
	if nvda, _, results := browseStep(t, b, press("Enter")); len(nvda) != 0 || len(results) != 1 || !strings.Contains(results[0], "closed the notification alert") || !strings.Contains(results[0], "close event") || onAlert() || alertsOpen() != 0 {
		t.Errorf("Close on the alert: NVDA %q, results %q", nvda, results)
	}
	waitFor(`() => window.closes`, 2)
	if _, vo, _ := browseStep(t, b, press("VO+N")); slices.Contains(vo, strings.Join(alertItems, ", ")) {
		t.Errorf("VO+N after Close: VoiceOver %q, still listing the alert", vo)
	}
	browseStep(t, b, press("Escape"))
	// Through the service worker's registration.
	nvda, _, _ = browseStep(t, b, click("#sw"))
	waitFor(`() => window.sw`, "shown")
	nvda = append(nvda, preset.NVDASaid(TakeAnnouncements(b))...)
	if !ends(nvda, []string{"Mail", "window", "2 new"}) {
		t.Errorf("showNotification: NVDA %q", nvda)
	}

	// In browse mode, VoiceOver (a separate program) says the banner as ever.
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	if nvda, vo, _ := browseStep(t, b, click("#notify")); !has(nvda, toast) || !has(vo, banner(srv.URL)) {
		t.Errorf("the toast in browse mode: NVDA %q, VoiceOver %q", nvda, vo)
	}

	// Asleep: the toast isn't Chrome's, so NVDA still speaks it; VoiceOver,
	// untouched by NVDA's sleep, its banner.
	browseStep(t, b, press("NVDA+Shift+s"))
	if nvda, vo, _ := browseStep(t, b, click("#notify")); !reflect.DeepEqual(nvda, toast) || !reflect.DeepEqual(vo, banner(srv.URL)) {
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
	// The banner is the same; the focus speech may come before or after it.
	if !has(voOff, banner(srv.URL)) {
		t.Errorf("VoiceOver's banner changed with Report notifications: on %q, off %q", voOn, voOff)
	}
	if !has(voOn, banner(srv.URL)) {
		t.Errorf("the toast after the reload (browse mode): VoiceOver %q, want its banner", voOn)
	}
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

	// VoiceOver in a third origin's prompts, NVDA in focus mode: Escape
	// closes it, both readers back on the page's focus; VO+Space presses
	// the button VoiceOver's cursor is on (Allow, which has focus).
	third := notifyServer(t)
	if err := Navigate(b, third.URL+"/"); err != nil {
		t.Fatal(err)
	}
	TakeAnnouncements(b)
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	if _, vo, _ := browseStep(t, b, click("#geo")); !has(vo, append([]string{spoken(third.URL) + " wants to: Know your location", "dialog", "Know your location"}, voButton("Allow while visiting the site")...)) {
		t.Errorf("the location prompt: VoiceOver %q", vo)
	}
	if nvda, vo, results := browseStep(t, b, press("Escape")); !ends(nvda, []string{"Where", "button"}) || !reflect.DeepEqual(vo, []string{"Where", "button"}) || len(results) != 1 || !strings.Contains(results[0], "dismissed") {
		t.Errorf("Escape with VoiceOver: NVDA %q, VoiceOver %q, results %q", nvda, vo, results)
	}
	waitFor(`() => window.geo`, 1)
	browseStep(t, b, click("#ask"))
	if nvda, vo, results := browseStep(t, b, press("VO+Space")); !ends(nvda, []string{"Enable notifications", "button"}) || !reflect.DeepEqual(vo, []string{"Enable notifications", "button"}) || len(results) != 1 || !strings.Contains(results[0], "VoiceOver pressed Allow") {
		t.Errorf("VO+Space on Allow: NVDA %q, VoiceOver %q, results %q", nvda, vo, results)
	}
	waitFor(`() => window.st`, "granted")
	if permPromptOf(b.nvda) != nil {
		t.Error("the prompt stayed open after VO+Space")
	}
	if _, vo, _ := browseStep(t, b, click("#notify")); !ends(vo, banner(third.URL)) {
		t.Errorf("the third origin's banner: VoiceOver %q, want it to end %q", vo, banner(third.URL))
	}
	if _, vo, _ := browseStep(t, b, press("VO+N")); len(vo) < 2 || vo[1] != strings.Join(banner(third.URL), ", ") {
		t.Errorf("VO+N: VoiceOver %q, want the newest banner first", vo)
	}
	browseStep(t, b, press("Escape"))
	// The banner is a system notification: neither Enable Web Announcements
	// nor NVDA's Report notifications off silences it.
	SetVoiceOverWebAnnouncements(b, false)
	s = preset.NVDADefaults()
	s.ReportHelpBalloons = false
	SetNVDASettings(b, &s)
	browseStep(t, b, click("#other"))
	if nvda, vo, _ := browseStep(t, b, click("#notify")); !has(vo, banner(third.URL)) || !has(vo, []string{"Notify", "button"}) || slices.Contains(nvda, "window") {
		t.Errorf("the banner with web announcements and Report notifications off: NVDA %q, VoiceOver %q", nvda, vo)
	}
	SetVoiceOverWebAnnouncements(b, true)
	SetNVDASettings(b, nil)
}
