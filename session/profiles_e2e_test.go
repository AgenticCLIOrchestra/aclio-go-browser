package session

import (
	"reflect"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// The synthesizer and its voice are a configuration profile's: a profile
// activated by hand whose voice has a voice dictionary entry reads the page
// with it, the normal configuration's voice back as it is deactivated; a
// say all profile set to No speech silences NVDA+Down arrow, and only it.
func TestE2ENVDAProfileSynth(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<p>Hello world</p>'`))
	s := preset.NVDADefaults()
	mark := preset.NVDAOneCoreVoices[1]
	s.VoiceDictionaries = map[string][]preset.NVDASpeechDictEntry{mark: {{Pattern: "hello", Replacement: "howdy", Type: preset.NVDADictWord}}}
	s.Profiles = []preset.NVDAProfile{{Name: "Reading"}, {Name: "Say all", Triggers: []preset.NVDAProfileTrigger{preset.NVDATriggerSayAll}}}
	SetNVDASettings(b, &s)
	TakeAnnouncements(b)
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	expect := func(label string, want []string, as ...action.Action) []string {
		t.Helper()
		nvda, _, results := browseStep(t, b, as...)
		if want != nil && !reflect.DeepEqual(nvda, want) {
			t.Errorf("%s: NVDA %q, want %q", label, nvda, want)
		}
		return results
	}
	expect("the normal configuration", []string{"Hello world"}, press("Control+Home"))

	// Reading, activated by hand, gets Mark's voice from the ring.
	browseStep(t, b, press("NVDA+Control+p"), press("ArrowDown"), press("Enter"))
	if got := editedProfileName(b.nvda); got != "Reading" {
		t.Fatalf("profile edited %q, want Reading", got)
	}
	expect("the ring's Voice", []string{"Voice Microsoft David - English (United States)"}, press("NVDA+Control+ArrowLeft"))
	expect("the ring's next voice", []string{"Voice " + mark}, press("NVDA+Control+ArrowUp"))
	expect("Reading's voice dictionary", []string{"howdy world"}, press("Control+Home"))
	// Deactivated: the normal configuration's voice, David's.
	browseStep(t, b, press("NVDA+Control+p"), press("Tab"), press("Space"))
	if got := editedProfileName(b.nvda); got != "" {
		t.Fatalf("profile edited %q after Manual deactivate", got)
	}
	expect("Reading deactivated", []string{"Hello world"}, press("Control+Home"))
	expect("the normal configuration's voice", []string{"Voice " + mark, "Voice Microsoft David - English (United States)"}, press("NVDA+Control+ArrowUp"), press("NVDA+Control+ArrowDown"))

	// Say all's profile set to No speech (activated by hand to edit it).
	browseStep(t, b, press("NVDA+Control+p"), press("End"), press("Enter"))
	browseStep(t, b, press("NVDA+Control+s"), press("End"), press("Enter"))
	if !synthSilent(b.nvda) {
		t.Fatal("No speech wasn't chosen in the Say all profile")
	}
	browseStep(t, b, press("NVDA+Control+p"), press("Tab"), press("Space"))
	expect("Say all deactivated", []string{"Hello world"}, press("Control+Home"))
	results := expect("NVDA+Down arrow under Say all's No speech", []string{}, press("NVDA+ArrowDown"))
	if len(results) != 1 || !strings.Contains(results[0], "say all configuration profile's synthesizer is No speech") {
		t.Errorf("NVDA+Down arrow: results %q", results)
	}
	expect("after say all", []string{"Hello world"}, press("Control+Home"))
}
