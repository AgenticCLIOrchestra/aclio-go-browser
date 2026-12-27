package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// fieldChildrenPage has a focusable role="button" <div> inside a heading
// whose name is its content, its click and Enter handlers swapping it for a
// <textarea> holding the name, focused and selected; and a link inside a
// heading.
const fieldChildrenPage = `<!doctype html><title>Rename</title>
<button aria-label="Back to documents">←</button>
<div role="heading" aria-level="1">
  <div id="rename" tabindex="0" role="button" aria-label="Rename document Audit walkthrough document"><div>Audit walkthrough document</div></div>
</div>
<button>Cancel</button>
<h2>Intro <a href="#more">more</a></h2>
<p id="more">Text</p>
<script>
const b = document.getElementById('rename');
function edit() {
  const t = document.createElement('textarea');
  t.setAttribute('aria-label', 'Rename document Audit walkthrough document');
  t.value = 'Audit walkthrough document';
  b.replaceWith(t);
  t.focus();
  t.select();
}
b.addEventListener('click', edit);
b.addEventListener('keydown', e => { if (e.key === 'Enter') { e.preventDefault(); edit(); } });
</script>`

// A focusable element inside a heading whose name is its content has a
// place of its own in NVDA's buffer, inside the heading's field: Tab onto it
// reads it, then the heading ("… button heading level 1"), and puts the
// cursor on it, so NVDA+ArrowUp reads its line (the heading first, by line)
// and Enter activates it, not what the cursor was on before.
func TestE2EFocusableInHeadingNVDA(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, fieldChildrenPage), "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	// Focus on "Back to documents", the cursor with it (Space focuses it
	// first, _focusLastFocusableObject, then presses it): NVDA set that
	// focus itself, at its cursor, so it says nothing; VoiceOver hears the
	// focus move.
	if nvda, vo, _ := browseStep(t, b, press("Space")); len(nvda) != 0 || !reflect.DeepEqual(vo, []string{"Back to documents", "button", "You are currently on a button.", buttonHint}) {
		t.Errorf("Space: NVDA %q, VoiceOver %q", nvda, vo)
	}
	want := []string{"Rename document Audit walkthrough document", "button", "heading", "level 1"}
	if nvda, _, _ := browseStep(t, b, press("Tab")); !reflect.DeepEqual(nvda, want) {
		t.Errorf("Tab onto the heading's button: NVDA %q, want %q", nvda, want)
	}
	line := []string{"heading", "level 1", "button", "Rename document Audit walkthrough document"}
	if nvda, _, _ := browseStep(t, b, press("NVDA+ArrowUp")); !reflect.DeepEqual(nvda, line) {
		t.Errorf("NVDA+ArrowUp: NVDA %q, want %q", nvda, line)
	}
	// The heading, the same node though its name is now the text area's
	// text, isn't entered again.
	edit := []string{"Rename document Audit walkthrough document", "edit", "multi line", "selected Audit walkthrough document", "(sound: focus mode)"}
	if nvda, _, _ := browseStep(t, b, press("Enter")); !reflect.DeepEqual(nvda, edit) {
		t.Errorf("Enter: NVDA %q, want %q", nvda, edit)
	}
	var tag string
	if v, err := b.active.Evaluate(`() => document.activeElement.tagName`); err != nil {
		t.Fatal(err)
	} else {
		tag, _ = v.(string)
	}
	if tag != "TEXTAREA" {
		t.Errorf("focus after Enter on %q, want the text area", tag)
	}
}

// By line, the heading's role and level come before its content, the
// button inside it after them; B and quick navigation by heading read its
// content first, then the heading. A link inside a heading reads as a link,
// the heading after it on Tab and K, before it by line.
func TestE2EFieldsInHeadingNVDA(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, fieldChildrenPage), "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"ArrowDown", []string{"heading", "level 1", "button", "Rename document Audit walkthrough document"}},
		{"ArrowDown", []string{"button", "Cancel"}},
		{"ArrowDown", []string{"heading", "level 2", "Intro", "same page", "link", "more"}},
		{"Control+Home", []string{"button", "Back to documents"}},
		{"b", []string{"Rename document Audit walkthrough document", "button", "heading", "level 1"}},
		{"h", []string{"Intro", "more", "same page", "link", "heading", "level 2"}},
		{"Shift+h", []string{"Rename document Audit walkthrough document", "button", "heading", "level 1"}},
		{"k", []string{"more", "same page", "link", "heading", "level 2"}},
		// Tab goes on from the cursor (browseMode's _tabOverride).
		{"Control+Home", []string{"button", "Back to documents"}},
		{"Tab", []string{"Rename document Audit walkthrough document", "button", "heading", "level 1"}},
		{"Tab", []string{"Cancel", "button"}},
		{"Tab", []string{"more", "same page", "link", "heading", "level 2"}},
	} {
		if nvda, _, _ := browseStep(t, b, press(c.key)); !reflect.DeepEqual(nvda, c.want) {
			t.Errorf("%s: NVDA %q, want %q", c.key, nvda, c.want)
		}
	}
}
