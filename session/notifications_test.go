package session

import (
	"reflect"
	"testing"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// Chrome's permission prompt strings (permissionWords): the title names the
// site as FormatUrlForSecurityDisplay with OMIT_CRYPTOGRAPHIC shows it, a
// line per permission in Chrome's order, and Allow and Block; NVDA reads it
// as a dialog, its lines the dialog's text, then the focused button.
func TestPermissionWords(t *testing.T) {
	for origin, want := range map[string]string{
		"https://example.com":      "example.com",
		"https://example.com:443":  "example.com",
		"https://example.com:8443": "example.com:8443",
		"http://example.com":       "http://example.com",
		"http://example.com:80":    "http://example.com",
		"http://127.0.0.1:8080":    "http://127.0.0.1:8080",
		"null":                     "null",
	} {
		if got := permissionSite(origin); got != want {
			t.Errorf("permissionSite(%q) = %q, want %q", origin, got, want)
		}
	}
	if got := permTitle("https://chat.example", []string{permCamera, permMicrophone}); got != "chat.example wants to: Use your microphones and Use your cameras" {
		t.Errorf("permTitle for two = %q", got)
	}
	if got := permTitle("https://chat.example", []string{permNotifications}); got != "chat.example wants to: Show notifications" {
		t.Errorf("permTitle = %q", got)
	}
	for _, c := range []struct {
		kinds []string
		want  []string
	}{
		{[]string{permNotifications}, []string{"Show notifications"}},
		{[]string{permGeolocation}, []string{"Know your location"}},
		{[]string{permCamera}, []string{"Use your cameras"}},
		{[]string{permMicrophone}, []string{"Use your microphones"}},
		{[]string{permCamera, permMicrophone}, []string{"Use your microphones", "Use your cameras"}},
	} {
		if got := permLines(c.kinds); !reflect.DeepEqual(got, c.want) {
			t.Errorf("permLines(%q) = %q, want %q", c.kinds, got, c.want)
		}
	}
	if permissionWords.allow != "Allow" || permissionWords.block != "Block" {
		t.Errorf("buttons %q, %q, want Allow, Block", permissionWords.allow, permissionWords.block)
	}
	one := &permPrompt{kinds: []string{permGeolocation}}
	if got, want := permButtons(one), []string{"Allow while visiting the site", "Allow this time", "Never allow"}; !reflect.DeepEqual(got, want) {
		t.Errorf("one-time buttons %q, want %q", got, want)
	}
	one.focus = 1
	if permButtonAnswer(one) != permOnce {
		t.Errorf("Allow this time answers %q", permButtonAnswer(one))
	}
	for _, k := range permOrder {
		if permissionWords.fragments[k] == "" {
			t.Errorf("no prompt line for %q", k)
		}
	}

	p := &permPrompt{origin: "https://chat.example", kinds: []string{permMicrophone, permCamera}}
	fe := permPromptElement(p)
	if got, want := preset.AnnounceNVDA(nil, nil, fe, nil), []string{"chat.example wants to: Use your microphones and Use your cameras", "dialog", "Use your microphones Use your cameras", "Allow while visiting the site", "button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("focus landing in the prompt: %q, want %q", got, want)
	}
	prev := fe
	p.focus = 1
	if got, want := preset.AnnounceNVDA(nil, nil, permPromptElement(p), prev), []string{"Allow this time", "button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tab to the next button: %q, want %q", got, want)
	}
}

// The toast's wording (toastWords): speakObject's name ("New message"),
// "window" (Role.WINDOW isn't silent on focus), then the description (the
// body), dropped with Report object descriptions off, when empty, or when
// it equals the name.
func TestToastSpeech(t *testing.T) {
	off := preset.NVDADefaults()
	off.ReportObjectDescriptions = false
	for _, c := range []struct {
		s           *preset.NVDASettings
		title, body string
		want        []string
	}{
		{nil, "New message", "Ann: lunch?", []string{"New message", "window", "Ann: lunch?"}},
		{nil, "New  message", " Ann:\nlunch? ", []string{"New message", "window", "Ann: lunch?"}},
		{nil, "Reminder", "", []string{"Reminder", "window"}},
		{nil, "Same", "Same", []string{"Same", "window"}},
		{nil, "", "Body only", []string{"window", "Body only"}},
		{&off, "New message", "Ann: lunch?", []string{"New message", "window"}},
	} {
		if got := toastSpeech(c.s, "window", c.title, c.body, "https://chat.example"); !reflect.DeepEqual(got, c.want) {
			t.Errorf("toastSpeech(%q, %q) = %q, want %q", c.title, c.body, got, c.want)
		}
	}
	if toastWords.name != "%[1]s" || toastWords.description != "%[2]s" {
		t.Errorf("toastWords = %+v, want the title as the name, the body as the description", toastWords)
	}
	// Notification.event_alert brailles getPropertiesBraille(name, role):
	// the name and "wnd", the body left out; nothing with Report
	// notifications off or Show messages Disabled; asleep too. The speech
	// and VoiceOver's banner are as without NVDA's braille.
	const raw = `{"id":"1","title":"New  message","body":"Ann: lunch?","origin":"https://chat.example"}`
	plain := &announcer{nvda: &nvdaState{settings: preset.NVDADefaults()}}
	toastShown(plain, nil, raw)
	_, a := nvdaBrailleTestBrowser()
	toastShown(a, nil, raw)
	if got := nvdaBrailleShownNow(a); !reflect.DeepEqual(got, []string{"New message wnd"}) {
		t.Errorf("toast brailled %q, want [New message wnd]", got)
	}
	if got, want := preset.NVDASaid(a.said), preset.NVDASaid(plain.said); !reflect.DeepEqual(got, want) {
		t.Errorf("NVDA said %q, want %q", got, want)
	}
	if got, want := preset.VoiceOverSaid(a.said), preset.VoiceOverSaid(plain.said); !reflect.DeepEqual(got, want) {
		t.Errorf("VoiceOver said %q, want %q", got, want)
	}
	for name, set := range map[string]func(*nvdaState){
		"report notifications off": func(st *nvdaState) { st.settings.ReportHelpBalloons = false },
		"messages disabled":        func(st *nvdaState) { st.settings.BrailleShowMessages = preset.NVDABrailleMessagesDisabled },
	} {
		_, a := nvdaBrailleTestBrowser()
		set(a.nvda)
		toastShown(a, nil, raw)
		if got := nvdaBrailleShownNow(a); got != nil {
			t.Errorf("%s: brailled %q", name, got)
		}
	}
	// The toast is the shell's, not Chrome's sleeping appModule's, and
	// braille.handler.message doesn't check sleep: asleep it shows too.
	_, asleep := nvdaBrailleTestBrowser()
	asleep.nvda.mode = action.NVDAModeSleep
	toastShown(asleep, nil, raw)
	if got := nvdaBrailleShownNow(asleep); !reflect.DeepEqual(got, []string{"New message wnd"}) {
		t.Errorf("asleep: toast brailled %q, want [New message wnd]", got)
	}
}

// The banner's wording (bannerWords): VoiceOver says the app, then the
// notification's title, its subtitle (the origin without the scheme, its
// eTLD+1 when too long, as Chrome's CreateMacNotificationContext has it) and
// its body, empty items left out.
func TestBannerSpeech(t *testing.T) {
	for origin, want := range map[string]string{
		"https://chat.example.com":                                 "chat.example.com",
		"https://chat.example.com:443":                             "chat.example.com",
		"http://chat.example.com:80":                               "chat.example.com",
		"http://127.0.0.1:8080":                                    "127.0.0.1:8080",
		"https://chat.example.com:8443":                            "chat.example.com:8443",
		"https://a-very-long-subdomain.of.mail.example.co.uk":      "example.co.uk",
		"https://a-very-long-subdomain-name-for-testing.localhost": "a-very-long-subdomain-name-for-testing.localhost",
		"file://":                            "file://",
		"https://xn--bcher-kva.example":      "bücher.example",
		"https://xn--bcher-kva.example:8443": "bücher.example:8443",
		"https://xn--9dbne9b.example":        "xn--9dbne9b.example",
	} {
		if got := bannerSubtitle(origin); got != want {
			t.Errorf("bannerSubtitle(%q) = %q, want %q", origin, got, want)
		}
	}
	for _, c := range []struct {
		title, body string
		want        []string
	}{
		{"New message", "Ann: lunch?", []string{"Google Chrome", "New message", "chat.example", "Ann: lunch?"}},
		{"New  message", " Ann:\nlunch? ", []string{"Google Chrome", "New message", "chat.example", "Ann: lunch?"}},
		{"Reminder", "", []string{"Google Chrome", "Reminder", "chat.example"}},
	} {
		if got := bannerSpeech(c.title, c.body, "https://chat.example"); !reflect.DeepEqual(got, c.want) {
			t.Errorf("bannerSpeech(%q, %q) = %q, want %q", c.title, c.body, got, c.want)
		}
	}
	if bannerWords.app != "Google Chrome" || !reflect.DeepEqual(bannerWords.items, []string{"%[1]s", "%[3]s", "%[2]s"}) || bannerWords.subtitleMax != 28 {
		t.Errorf("bannerWords = %+v, want Google Chrome, then title, subtitle, body; subtitles up to 28 characters", bannerWords)
	}
}

// The alert's wording (alertWords): "Notification Alert", then the banner's
// items, the subtitle falling back to the eTLD+1 past 19 characters
// (kMaxDomainLengthAlert) rather than 28; its Actions menu's Close and
// Options. The Notifications menu lists an alert until it is closed, past a
// banner's five seconds.
func TestBannerSpeechAlert(t *testing.T) {
	if got, want := alertSpeech("New message", "Ann: lunch?", "https://chat.example"), []string{"Notification Alert", "Google Chrome", "New message", "chat.example", "Ann: lunch?"}; !reflect.DeepEqual(got, want) {
		t.Errorf("alertSpeech = %q, want %q", got, want)
	}
	// 24 characters: a banner shows it whole, an alert its eTLD+1.
	const origin = "https://chat.example-firm.com"
	if got := bannerSpeech("Hi", "", origin); !reflect.DeepEqual(got, []string{"Google Chrome", "Hi", "chat.example-firm.com"}) {
		t.Errorf("bannerSpeech(%q) = %q", origin, got)
	}
	if got := alertItems("Hi", "", origin); !reflect.DeepEqual(got, []string{"Google Chrome", "Hi", "example-firm.com"}) {
		t.Errorf("alertItems(%q) = %q", origin, got)
	}
	if got := alertItems("Hi", "", "http://127.0.0.1:65535"); !reflect.DeepEqual(got, []string{"Google Chrome", "Hi", "127.0.0.1:65535"}) {
		t.Errorf("alertItems for an IP address = %q", got)
	}
	if alertWords.announce != "Notification Alert" || alertWords.subtitleMax != 19 || !reflect.DeepEqual(voAlertActionNames(), []string{"Close", "Options"}) || alertWords.actions[0].act != voAlertClose {
		t.Errorf("alertWords = %+v", alertWords)
	}

	a := &announcer{vo: &voState{}}
	past := time.Now().Add(-time.Minute)
	al := &voAlert{id: "x", items: []string{"Google Chrome", "Hi"}}
	a.vo.alerts = []*voAlert{al}
	a.vo.alertAt = al
	a.vo.banners = []voBanner{{text: "Google Chrome, Hi", alert: "x"}, {text: "old banner", until: past}}
	if got := voShownBanners(a, time.Now()); !reflect.DeepEqual(got, []string{"Google Chrome, Hi"}) {
		t.Errorf("voShownBanners = %q, want the alert alone", got)
	}
	if !voOnAlert(a) || voDropAlert(a, "y") != nil {
		t.Error("dropping another id changed the alert")
	}
	if voDropAlert(a, "x") != al || voOnAlert(a) || len(a.vo.alerts) != 0 || len(voShownBanners(a, time.Now())) != 0 {
		t.Errorf("after closing it: alerts %v, cursor on it %v, menu %q", a.vo.alerts, voOnAlert(a), voShownBanners(a, time.Now()))
	}

	// The keys that take the cursor back into the page.
	for _, c := range []struct {
		key string
		nav bool
	}{
		{"VO+ArrowRight", true},
		{"VO+Shift+ArrowUp", true},
		{"VO+Fn+ArrowLeft", true},
		{"VO+Command+ArrowDown", true},
		{"VO+Shift+Fn+F4", true},
		{"VO+Command+Shift+ArrowUp", false},
		{"VO+Fn+F3", false},
		{"VO+Command+Space", false},
		{"VO+Space", false},
	} {
		if got := voAlertNavKey(voFnArrow(parseKey(c.key))); got != c.nav {
			t.Errorf("voAlertNavKey(%s) = %v, want %v", c.key, got, c.nav)
		}
	}
}
