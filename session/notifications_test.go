package session

import (
	"reflect"
	"testing"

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
