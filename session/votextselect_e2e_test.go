package session

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

// votextSelectPage is a text area to select in, with the page's keys
// recorded.
const votextSelectPage = `<!doctype html><title>Notes</title>
<textarea id="n" aria-label="Notes" cols="40" rows="4">Hi there
Second line

End</textarea>
<script>window.keys = []; document.addEventListener('keydown', (e) => window.keys.push(e.key), true);</script>`

// fieldSelection is the text area #n's selection, "start,end".
func fieldSelection(t *testing.T, b *Browser) string {
	t.Helper()
	v, err := b.active.Evaluate(`() => { const n = document.getElementById('n'); return n.selectionStart + ',' + n.selectionEnd; }`)
	if err != nil {
		t.Fatal(err)
	}
	s, _ := v.(string)
	return s
}

// TestE2EVoiceOverTextSelection: VO+Return selects the text read in the
// field, as Apple's "Select text" says ("The text that was read is
// selected"), so Backspace deletes it, with VoiceOver's deletion echo.
// NVDA's feed is unchanged apart from the selection echo: it is the same as
// for a script selecting that text (setSelectionRange), and empty for the
// VO keys. A contenteditable gets a DOM Range over the text read. While
// VoiceOver interacts with the field, the rotor offers Characters, Words
// and Lines, and arrow-key Quick Nav's Shift+ArrowDown / Shift+ArrowUp
// select / deselect the item read.
func TestE2EVoiceOverTextSelection(t *testing.T) {
	e2e(t)
	// The same selection made by script, for NVDA's feed and the Backspace
	// echoes to compare with.
	ref := openAnnouncing(t, pageServer(t, votextSelectPage), "/")
	SetVoiceOverTabInteract(ref, false)
	browseStep(t, ref, press("Tab"))
	if _, err := ref.active.Evaluate(`() => document.getElementById('n').setSelectionRange(0, 0)`); err != nil {
		t.Fatal(err)
	}
	browseStep(t, ref)
	if _, err := ref.active.Evaluate(`() => document.getElementById('n').setSelectionRange(3, 15)`); err != nil {
		t.Fatal(err)
	}
	refSelNVDA, _, _ := browseStep(t, ref)
	refDelNVDA, refDelVO, _ := browseStep(t, ref, press("Backspace"))
	if len(refSelNVDA) == 0 || len(refDelVO) == 0 {
		t.Fatalf("script selection: NVDA %q, then Backspace VoiceOver %q; want both heard", refSelNVDA, refDelVO)
	}

	b := openAnnouncing(t, pageServer(t, votextSelectPage), "/")
	SetVoiceOverTabInteract(b, false) // Tab only focuses the field: VO+Shift+ArrowDown interacts
	browseStep(t, b, press("Tab"))
	if _, err := b.active.Evaluate(`() => document.getElementById('n').setSelectionRange(0, 0)`); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	for _, c := range []struct {
		key    string
		want   []string
		result string
	}{
		{"VO+Shift+ArrowDown", []string{voSoundInteract}, "interacting with the text field"},
		{"VO+ArrowRight", []string{"Hi"}, "next word"},
		{"VO+ArrowRight", []string{"there"}, "next word"},
		{"VO+Return", []string{"Start text selection"}, "started a text selection"},
		{"VO+ArrowRight", []string{"Second"}, "next word"},
		{"VO+Return", []string{"there\nSecond", "selected"}, "selection in the page"},
	} {
		nvda, vo, results := browseStep(t, b, press(c.key))
		var wantNVDA []string
		if c.result == "selection in the page" {
			wantNVDA = refSelNVDA // the selection echo, as for the script's
		}
		if !slices.Equal(nvda, wantNVDA) || !reflect.DeepEqual(vo, c.want) || len(results) != 1 || !strings.Contains(results[0], c.result) {
			t.Errorf("%s: NVDA %q, VoiceOver %q, results %q; want NVDA %q, VoiceOver %q, %q", c.key, nvda, vo, results, wantNVDA, c.want, c.result)
		}
	}
	if got := fieldSelection(t, b); got != "3,15" {
		t.Errorf("after VO+Return: the page's selection is %s, want 3,15 (\"there\\nSecond\", the words read)", got)
	}
	nvda, vo, _ := browseStep(t, b, press("Backspace"))
	if !slices.Equal(nvda, refDelNVDA) || !reflect.DeepEqual(vo, refDelVO) {
		t.Errorf("Backspace: NVDA %q, VoiceOver %q; want as after a script's selection, NVDA %q, VoiceOver %q", nvda, vo, refDelNVDA, refDelVO)
	}
	if v, err := b.active.Evaluate(`() => document.getElementById('n').value`); err != nil || v != "Hi  line\n\nEnd" {
		t.Errorf("after Backspace: the value is %q (%v), want the words read deleted", v, err)
	}
	if keys := pageKeys(t, b); !reflect.DeepEqual(keys, []any{"Tab", "Backspace"}) {
		t.Errorf("the page got keys %v, want only Tab and Backspace", keys)
	}

	// A contenteditable: a DOM Range over the text read.
	b = openAnnouncing(t, pageServer(t, `<!doctype html><title>Draft</title>
<div contenteditable="true" aria-label="Draft"><p>One two</p><p>Three</p></div>`), "/")
	SetVoiceOverTabInteract(b, false)
	browseStep(t, b, press("Tab"))
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"VO+Shift+ArrowDown", []string{voSoundInteract}},
		{"VO+ArrowRight", []string{"One"}},
		{"VO+ArrowRight", []string{"two"}},
		{"VO+Return", []string{"Start text selection"}},
		{"VO+ArrowRight", []string{"Three"}},
		{"VO+Return", []string{"two\nThree", "selected"}},
	} {
		_, vo, results := browseStep(t, b, press(c.key))
		if !reflect.DeepEqual(vo, c.want) {
			t.Errorf("contenteditable %s: VoiceOver %q, results %q; want %q", c.key, vo, results, c.want)
		}
	}
	if v, err := b.active.Evaluate(`() => getSelection().toString().replace(/\s+/g, ' ')`); err != nil || v != "two Three" {
		t.Errorf("contenteditable VO+Return: the page's selection is %q (%v), want \"two Three\"", v, err)
	}

	// The rotor's text units, and Quick Nav's Shift+ArrowDown / ArrowUp.
	b = openAnnouncing(t, pageServer(t, votextSelectPage), "/")
	SetVoiceOverTabInteract(b, false)
	browseStep(t, b, press("Tab"))
	if _, err := b.active.Evaluate(`() => document.getElementById('n').setSelectionRange(0, 0)`); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	steps := []struct {
		key  string
		want []string
		sel  string // the page's selection after the key, "" unchecked
	}{
		// Not interacting: the web lists, as before.
		{"VO+Command+ArrowRight", []string{"Links"}, ""},
		{"VO+Command+ArrowLeft", []string{"Headings"}, ""},
		{"VO+Shift+ArrowDown", []string{voSoundInteract}, ""},
		// Interacting: Characters, Words, Lines and Misspelled (vo14098;
		// the text has none: the boundary sound) come first.
		{"VO+Command+ArrowLeft", []string{"Misspelled"}, ""},
		{"VO+Command+ArrowDown", []string{voSoundBoundary}, ""},
		{"VO+Command+ArrowLeft", []string{"Lines"}, ""},
		{"VO+Command+ArrowLeft", []string{"Words"}, ""},
		{"VO+Command+ArrowLeft", []string{"Characters"}, ""},
		{"VO+Command+ArrowDown", []string{"(higher pitch)", "H"}, ""},
		{"VO+Command+ArrowDown", []string{"i"}, ""},
		{"VO+Command+ArrowUp", []string{"(higher pitch)", "H"}, ""},
		{"VO+Command+ArrowUp", []string{voSoundBoundary}, ""},
		{"VO+Command+ArrowRight", []string{"Words"}, ""},
		{"VO+Command+ArrowDown", []string{"there"}, ""},
		{"VO+Command+ArrowRight", []string{"Lines"}, ""},
		{"VO+Command+ArrowDown", []string{"Second line"}, ""},
		// Arrow-key Quick Nav: Left+Up turns the rotor, Up / Down move by it,
		// Shift+Down selects the item read, Shift+Up deselects it.
		{"VO+Shift+Q", []string{"Quick Nav on"}, ""},
		{"ArrowLeft+ArrowUp", []string{"Words"}, ""},
		{"ArrowUp", []string{"there"}, ""},
		{"Shift+ArrowDown", []string{"there", "selected"}, "3,8"},
		{"ArrowDown", []string{"Second"}, "3,8"},
		{"Shift+ArrowDown", []string{"Second", "selected"}, "3,15"},
		{"Shift+ArrowUp", []string{"Second", "unselected"}, "3,8"},
	}
	for _, c := range steps {
		nvda, vo, results := browseStep(t, b, press(c.key))
		if !reflect.DeepEqual(vo, c.want) {
			t.Errorf("rotor %s: VoiceOver %q, results %q; want %q", c.key, vo, results, c.want)
		}
		if c.sel == "" && len(nvda) != 0 {
			t.Errorf("rotor %s: NVDA %q, want nothing", c.key, nvda)
		}
		if c.sel != "" {
			if got := fieldSelection(t, b); got != c.sel {
				t.Errorf("rotor %s: the page's selection is %s, want %s", c.key, got, c.sel)
			}
		}
	}
	// The page's selection changes under VoiceOver (a click, Shift+arrows): the
	// next Shift+ArrowDown selects the item read (16,20) alone, not joined to the old pick.
	if _, err := b.active.Evaluate(`() => document.getElementById('n').setSelectionRange(0, 2)`); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		key  string
		want []string
		sel  string
	}{
		{"ArrowDown", []string{"line"}, "0,2"},
		{"Shift+ArrowDown", []string{"line", "selected"}, "16,20"},
	} {
		if _, vo, results := browseStep(t, b, press(c.key)); !reflect.DeepEqual(vo, c.want) {
			t.Errorf("after a page selection change %s: VoiceOver %q, results %q; want %q", c.key, vo, results, c.want)
		}
		if got := fieldSelection(t, b); got != c.sel {
			t.Errorf("after a page selection change %s: the page's selection is %s, want %s", c.key, got, c.sel)
		}
	}
	if keys := pageKeys(t, b); !reflect.DeepEqual(keys, []any{"Tab"}) {
		t.Errorf("rotor: the page got keys %v, want only Tab", keys)
	}
}
