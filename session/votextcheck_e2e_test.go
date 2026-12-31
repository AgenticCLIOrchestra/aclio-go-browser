package session

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// textCheckerPage is a text area with a misspelled word ("teh", under
// Chrome's spelling marker once focus has been in it), two spaces and a
// sentence starting with a lowercase letter; the page's keys kept as
// key:code:altKey (takePageKeys).
const textCheckerPage = `<!doctype html><title>Checker</title>
<textarea id="n" aria-label="Notes" rows="3" cols="40">teh cat.  the dog</textarea>
<script>
window.keys = [];
document.addEventListener('keydown', (e) => window.keys.push(e.key + ':' + e.code + ':' + e.altKey), true);
</script>`

// TestE2EVoiceOverTextChecker: interacting with the text area, the rotor's
// Misspelled list (after Characters, Words and Lines) steps through its
// misspelled words, the boundary sound past either end, and VO+U lists them
// as "Misspelled menu"; with Option-key commands on, Right Option+D opens
// the Text Checker on the Misspelled, Whitespace and Capitalization menus,
// and Return moves the caret to the issue; Find Next / Previous Text Issue,
// given keys by the User command set, step through the issues of every
// kind. With Option-key commands off Right Option+D reaches the page as a
// typed key; NVDA hears none of VoiceOver's menus or commands.
func TestE2EVoiceOverTextChecker(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, textCheckerPage), "/")
	SetVoiceOverTabInteract(b, false) // Tab only focuses the field: VO+Shift+ArrowDown interacts
	browseStep(t, b, press("Tab"))
	if _, err := b.active.Evaluate(`() => document.getElementById('n').setSelectionRange(0, 0)`); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	takePageKeys(t, b)

	// Off a text field VoiceOver interacts with, the Commands menu's Start
	// the Text Checker plays the not-found sound and says nothing.
	SetVoiceOverOptionKeyCommands(b, true)
	if nvda, vo, _ := browseStep(t, b, press("RightOption+D")); len(nvda) != 0 || !reflect.DeepEqual(vo, []string{voSoundNotFound}) {
		t.Errorf("RightOption+D before interacting: NVDA %q, VoiceOver %q; want the not-found sound alone", nvda, vo)
	}
	if got := takePageKeys(t, b); len(got) != 0 {
		t.Errorf("RightOption+D before interacting: the page got %q", got)
	}
	SetVoiceOverOptionKeyCommands(b, false)

	if _, vo, _ := browseStep(t, b, press("VO+Shift+ArrowDown")); !reflect.DeepEqual(vo, []string{voSoundInteract}) {
		t.Fatalf("VO+Shift+ArrowDown: VoiceOver %q", vo)
	}
	// VO+Command+ArrowRight reaches Misspelled, after Lines.
	var names []string
	for range 60 {
		_, vo, _ := browseStep(t, b, press("VO+Command+ArrowRight"))
		names = append(names, strings.Join(vo, " "))
		if slices.Contains(vo, "Misspelled") {
			break
		}
	}
	if i := slices.Index(names, "Misspelled"); i < 1 || names[i-1] != "Lines" {
		t.Fatalf("the rotor's lists: %q; want Misspelled after Lines", names)
	}
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"VO+Command+ArrowDown", []string{"teh"}},
		{"VO+Command+ArrowDown", []string{voSoundBoundary}},
		{"VO+Command+ArrowUp", []string{voSoundBoundary}},
		{"VO+U", []string{"Misspelled menu", "teh"}},
		{"Escape", nil},
	} {
		nvda, vo, _ := browseStep(t, b, press(c.key))
		if len(nvda) != 0 || !slices.Equal(vo, c.want) {
			t.Errorf("%s: NVDA %q, VoiceOver %q; want VoiceOver %q", c.key, nvda, vo, c.want)
		}
	}

	// Option-key commands off: Right Option+D is the page's typed key.
	if _, vo, _ := browseStep(t, b, press("RightOption+D")); len(vo) != 0 {
		t.Errorf("RightOption+D with Option-key commands off: VoiceOver %q", vo)
	}
	if got := takePageKeys(t, b); len(got) != 2 || got[0] != "Alt:AltRight:true" || !strings.HasSuffix(got[1], ":KeyD:true") {
		t.Errorf("RightOption+D with Option-key commands off: the page got %q, want Alt then d with Alt", got)
	}

	// On: the Text Checker.
	SetVoiceOverOptionKeyCommands(b, true)
	for _, c := range []struct {
		key    string
		want   []string
		result string
	}{
		{"RightOption+D", []string{"Misspelled menu", "teh"}, "Text Checker"},
		{"ArrowRight", []string{"Whitespace menu", "double space"}, "Whitespace"},
		{"ArrowRight", []string{"Capitalization menu", "capitalization: teh"}, "Capitalization"},
		{"ArrowDown", []string{"capitalization: the"}, "item 2 of 2"},
		{"Enter", []string{"the"}, "caret"},
	} {
		nvda, vo, results := browseStep(t, b, press(c.key))
		if len(nvda) != 0 || !reflect.DeepEqual(vo, c.want) || len(results) != 1 || !strings.Contains(results[0], c.result) {
			t.Errorf("%s: NVDA %q, VoiceOver %q, results %q; want VoiceOver %q, %q", c.key, nvda, vo, results, c.want, c.result)
		}
	}
	if got := fieldSelection(t, b); got != "10,10" {
		t.Errorf("after Return: the caret is at %s, want 10,10 (\"the\")", got)
	}
	if got := takePageKeys(t, b); len(got) != 0 {
		t.Errorf("the Text Checker's keys reached the page: %q", got)
	}
	// Escape closes it without moving.
	browseStep(t, b, press("RightOption+D"))
	if nvda, vo, results := browseStep(t, b, press("Escape")); len(nvda) != 0 || len(vo) != 0 || len(results) != 1 || !strings.Contains(results[0], "closed without moving") {
		t.Errorf("Escape: NVDA %q, VoiceOver %q, results %q", nvda, vo, results)
	}

	// Find Next / Previous Text Issue, from VoiceOver's position ("the").
	SetVoiceOverCommands(b, []preset.VoiceOverCommandAssignment{
		{Command: preset.VoiceOverFindNextTextIssueCommand, Input: preset.VoiceOverInputKey, Key: "VO+Command+Shift+E"},
		{Command: preset.VoiceOverFindPreviousTextIssueCommand, Input: preset.VoiceOverInputOptionKey, Key: "Option+E"},
	})
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"VO+Command+Shift+E", []string{voSoundNotFound}},
		{"RightOption+E", []string{"double space"}},
		{"RightOption+E", []string{"teh"}},
		{"RightOption+E", []string{voSoundNotFound}},
		{"VO+Command+Shift+E", []string{"double space"}},
		{"VO+Command+Shift+E", []string{"capitalization: the"}},
	} {
		nvda, vo, results := browseStep(t, b, press(c.key))
		if len(nvda) != 0 || !reflect.DeepEqual(vo, c.want) || len(results) != 1 || !strings.Contains(results[0], "User command set") {
			t.Errorf("%s: NVDA %q, VoiceOver %q, results %q; want VoiceOver %q", c.key, nvda, vo, results, c.want)
		}
	}
	if got := takePageKeys(t, b); len(got) != 0 {
		t.Errorf("the commands' keys reached the page: %q", got)
	}

	// Keyboard help names Right Option+D's command in Apple's words.
	browseStep(t, b, press("VO+K"))
	if nvda, vo, _ := browseStep(t, b, press("RightOption+D")); len(nvda) != 0 || len(vo) == 0 || vo[len(vo)-1] != preset.VoiceOverStartTextCheckerCommand {
		t.Errorf("keyboard help on RightOption+D: NVDA %q, VoiceOver %q", nvda, vo)
	}
	browseStep(t, b, press("Escape"))

	// The Commands menu's Text category runs Start the Text Checker.
	browseStep(t, b, press("VO+H+H"))
	found := false
	for range 20 {
		if _, vo, _ := browseStep(t, b, press("ArrowRight")); len(vo) > 0 && vo[0] == "Text" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("the Commands menu has no Text category")
	}
	if _, vo, _ := browseStep(t, b, typeKeys("text checker")); len(vo) == 0 || vo[len(vo)-1] != preset.VoiceOverStartTextCheckerCommand {
		t.Errorf("typing text checker: VoiceOver %q", vo)
	}
	if nvda, vo, _ := browseStep(t, b, press("Enter")); len(nvda) != 0 || !reflect.DeepEqual(vo, []string{"Misspelled menu", "teh"}) {
		t.Errorf("Start the Text Checker from the Commands menu: NVDA %q, VoiceOver %q", nvda, vo)
	}
	browseStep(t, b, press("Escape"))
	if got := takePageKeys(t, b); len(got) != 0 {
		t.Errorf("VoiceOver's menus' keys reached the page: %q", got)
	}
}
