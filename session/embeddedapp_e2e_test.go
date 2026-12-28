package session

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// An application or dialog is outside the page's browse mode document, as
// NVDA's Chrome buffer has it: by line the page reads it as a marker, its
// name its text ("application", "Editor"), not its contents. Focus in the
// application has no browse mode document: keys reach the page, silently
// in focus mode, until NVDA+Space makes the application one of its own.
// A dialog is a document of its own: focus entering it says the dialog,
// and browse mode then reads only inside it.
func TestE2EEmbeddedApps(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/app")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	if nvda, _, _ := browseStep(t, b, press("Control+Home")); !reflect.DeepEqual(nvda, []string{"Before"}) {
		t.Errorf("top: NVDA %q", nvda)
	}
	steps := []struct {
		key  string
		want []string
		mode action.NVDAMode
	}{
		{"ArrowDown", []string{"application", "Editor"}, action.NVDAModeBrowse},
		{"ArrowDown", []string{"dialog", "Settings"}, action.NVDAModeBrowse},
		{"ArrowDown", []string{"After"}, action.NVDAModeBrowse},
		{"Shift+o", []string{"Settings", "dialog"}, action.NVDAModeBrowse}, // quick navigation: name first
		{"Control+Home", []string{"Before"}, action.NVDAModeBrowse},
		// Into the application: focus mode, no sound; a letter reaches the page.
		{"Tab", []string{"Editor", "Bold", "button"}, action.NVDAModeFocus},
		{"h", nil, action.NVDAModeFocus},
		// NVDA+Space: the application becomes a browse mode document.
		{"NVDA+Space", []string{"(sound: browse mode)"}, action.NVDAModeBrowse},
		{"ArrowDown", []string{"button", "Bold"}, action.NVDAModeBrowse}, // only the application's contents
		// Into the dialog: its own document, the dialog said first.
		{"Tab", []string{"Settings", "dialog", "OK", "button"}, action.NVDAModeBrowse},
		{"Control+Home", []string{"button", "OK"}, action.NVDAModeBrowse},
		{"ArrowDown", []string{"button", "OK"}, action.NVDAModeBrowse},
	}
	for _, s := range steps {
		nvda, _, _ := browseStep(t, b, press(s.key))
		if len(nvda)+len(s.want) > 0 && !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("%s: NVDA %q, want %q", s.key, nvda, s.want)
		}
		if got := NVDAMode(b); got != s.mode {
			t.Errorf("%s: mode %q, want %q", s.key, got, s.mode)
		}
	}
	// Back in the page's document, its cursor is where it was.
	browseStep(t, b, press("NVDA+Control+Space"))
	if nvda, _, _ := browseStep(t, b, press("ArrowDown")); !reflect.DeepEqual(nvda, []string{"application", "Editor"}) {
		t.Errorf("ArrowDown back in the page: NVDA %q", nvda)
	}
	// A role="document" in an application is a browse mode document of its
	// own: focus entering it the first time is a page load's first focus
	// (browse mode, its sound, the document's name, a say all); coming back
	// later, the document and the line at its cursor, then the sound.
	t.Run("document in application", func(t *testing.T) {
		b := openAnnouncing(t, liveServer(t), "/appdoc")
		browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
		if err := b.active.Focus("#s"); err != nil {
			t.Fatal(err)
		}
		if nvda, _, _ := browseStep(t, b); !reflect.DeepEqual(nvda, []string{"Search", "edit", "blank", "(sound: focus mode)"}) {
			t.Errorf("focus on Search: NVDA %q", nvda)
		}
		steps := []struct {
			key  string
			want []string
			mode action.NVDAMode
		}{
			{"Tab", []string{"(sound: browse mode)", "Message", "Hi"}, action.NVDAModeBrowse},
			{"ArrowDown", []string{"Hi"}, action.NVDAModeBrowse}, // only the document's contents: "After" isn't in it
			{"Shift+Tab", []string{"(sound: focus mode)", "Search", "edit", "blank"}, action.NVDAModeFocus},
			{"Tab", []string{"Message", "document", "Hi", "(sound: browse mode)"}, action.NVDAModeBrowse},
			// Left in focus mode with NVDA+Space: back in focus mode, only the focus spoken.
			{"NVDA+Space", []string{"(sound: focus mode)"}, action.NVDAModeFocus},
			{"Shift+Tab", []string{"Search", "edit", "blank"}, action.NVDAModeFocus},
			{"Tab", []string{"application", "Message", "document"}, action.NVDAModeFocus},
		}
		for _, s := range steps {
			nvda, _, _ := browseStep(t, b, press(s.key))
			if len(nvda)+len(s.want) > 0 && !reflect.DeepEqual(nvda, s.want) {
				t.Errorf("%s: NVDA %q, want %q", s.key, nvda, s.want)
			}
			if got := NVDAMode(b); got != s.mode {
				t.Errorf("%s: mode %q, want %q", s.key, got, s.mode)
			}
		}
	})
	// Entering the inner document on a link: spoken from the document's own
	// buffer (no "application" around it). Left in focus mode with NVDA+Space
	// and back to the page, whose own mode (browse) returns: its cursor line,
	// then the sound, then the link.
	t.Run("link in document in application", func(t *testing.T) {
		b := openAnnouncing(t, liveServer(t), "/appdoc2")
		browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
		if err := b.active.Focus("#l"); err != nil {
			t.Fatal(err)
		}
		nvda, _, _ := browseStep(t, b)
		if len(nvda) == 0 || nvda[0] != "Link" || slices.Contains(nvda, "application") {
			t.Errorf("first focus on the inner link: NVDA %q", nvda)
		}
		if got := NVDAMode(b); got != action.NVDAModeBrowse {
			t.Errorf("mode %q, want browse", got)
		}
		if nvda, _, _ := browseStep(t, b, press("NVDA+Space")); !reflect.DeepEqual(nvda, []string{"(sound: focus mode)"}) {
			t.Errorf("NVDA+Space: NVDA %q", nvda)
		}
		if err := b.active.Focus("#pl"); err != nil {
			t.Fatal(err)
		}
		nvda, _, _ = browseStep(t, b)
		if i := slices.Index(nvda, "(sound: browse mode)"); i < 1 {
			t.Errorf("back on the page link: NVDA %q, want the page's cursor line, then the browse mode sound", nvda)
		}
		if got := NVDAMode(b); got != action.NVDAModeBrowse {
			t.Errorf("page mode %q, want browse", got)
		}
	})
	// A dialog in an application has no browse mode document: focus in it
	// stays in focus mode, with no sound, keys reaching the page.
	t.Run("dialog in application", func(t *testing.T) {
		b := openAnnouncing(t, liveServer(t), "/appdialog")
		browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
		if err := b.active.Focus("#ok"); err != nil {
			t.Fatal(err)
		}
		nvda, _, _ := browseStep(t, b)
		if !reflect.DeepEqual(nvda, []string{"application", "D", "dialog", "OK", "button"}) {
			t.Errorf("focus on OK: NVDA %q", nvda)
		}
		if got := NVDAMode(b); got != action.NVDAModeFocus {
			t.Errorf("mode %q, want focus", got)
		}
		if nvda, _, _ := browseStep(t, b, press("h")); len(nvda) != 0 {
			t.Errorf("h: NVDA %q, want the key passed to the page", nvda)
		}
	})
	// NVDA 2027.1 (#20753): focus in an application is outside the page's
	// browse mode document (Chrome's application object makes no tree
	// interceptor), so the page's event_focusEntered passes the focus
	// entered events of the ancestors on instead of dropping them, whether
	// the page was in browse or focus mode: the enclosing landmark and
	// grouping are said, once each, then the application's name. Only the
	// ancestors past the focus difference level are entered: Tab from a
	// button already in the landmark doesn't say it again. VoiceOver is
	// unchanged.
	t.Run("landmark and group around application", func(t *testing.T) {
		b := openAnnouncing(t, liveServer(t), "/appland")
		browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
		const (
			voAppButton = "You are currently on a button, inside of an application."
			voClick     = "To click this button, press Control-Option-Space."
		)
		steps := []struct {
			key      string
			nvda, vo []string
			mode     action.NVDAMode
		}{
			{"Control+Home", []string{"Before"}, nil, action.NVDAModeBrowse},
			// From browse mode.
			{"Tab", []string{"Tools", "navigation landmark", "Format", "grouping", "Editor", "Bold", "button"},
				[]string{"Editor", "application", "Bold", "button", "Format", "group", "Tools", "navigation", voAppButton, voClick}, action.NVDAModeFocus},
			{"Tab", []string{"Search", "edit", "blank", "(sound: focus mode)"},
				[]string{"Search", "edit text", voSoundInteract, "You are currently on an edit text.", "To enter text in this field, type."}, action.NVDAModeFocus},
			// From focus mode.
			{"Shift+Tab", []string{"Tools", "navigation landmark", "Format", "grouping", "Editor", "Bold", "button"},
				[]string{"Editor", "application", "Bold", "button", "Format", "group", "Tools", "navigation", voAppButton, voClick}, action.NVDAModeFocus},
			{"Tab", []string{"Search", "edit", "blank"},
				[]string{"Search", "edit text", voSoundInteract, "You are currently on an edit text.", "To enter text in this field, type."}, action.NVDAModeFocus},
			{"Tab", []string{"Edit", "navigation landmark", "Tool", "button", "(sound: browse mode)"},
				[]string{"Tool", "button", "Edit", "navigation", "You are currently on a button, inside of a navigation.", voClick}, action.NVDAModeBrowse},
			// From inside the same landmark: only the application is new.
			{"Tab", []string{"Pad", "Paste", "button"},
				[]string{"Pad", "application", "Paste", "button", voAppButton, voClick}, action.NVDAModeFocus},
		}
		for _, s := range steps {
			nvda, vo, _ := browseStep(t, b, press(s.key))
			if !reflect.DeepEqual(nvda, s.nvda) {
				t.Errorf("%s: NVDA %q, want %q", s.key, nvda, s.nvda)
			}
			if len(vo)+len(s.vo) > 0 && !reflect.DeepEqual(vo, s.vo) {
				t.Errorf("%s: VoiceOver %q, want %q", s.key, vo, s.vo)
			}
			if got := NVDAMode(b); got != s.mode {
				t.Errorf("%s: mode %q, want %q", s.key, got, s.mode)
			}
		}
	})
}

// Focus in an application has no tree interceptor, so none of browse mode's
// scripts run there: Escape and the arrows reach the application, with
// nothing said and no mode sound, and NVDA+F7 (the Elements List) is
// unbound. After NVDA+Space twice (browse mode in the application's own
// document, then focus mode by hand), Escape reaches the page too.
func TestE2EEmbeddedAppKeys(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/appkeys")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	keys := func() string {
		v, err := b.active.Evaluate(`() => window.keys.join(',')`)
		if err != nil {
			t.Fatal(err)
		}
		s, _ := v.(string)
		return s
	}
	reset := func() {
		if _, err := b.active.Evaluate(`() => { window.keys = [] }`); err != nil {
			t.Fatal(err)
		}
	}
	for _, k := range []string{"Control+Home", "Tab", "Tab"} {
		browseStep(t, b, press(k))
	}
	if got := NVDAMode(b); got != action.NVDAModeFocus {
		t.Fatalf("in the application: mode %q, want focus", got)
	}
	reset()
	for _, k := range []string{"Escape", "ArrowDown"} {
		if nvda, _, _ := browseStep(t, b, press(k)); len(nvda) != 0 {
			t.Errorf("%s: NVDA %q, want nothing", k, nvda)
		}
		if got := NVDAMode(b); got != action.NVDAModeFocus {
			t.Errorf("%s: mode %q, want focus", k, got)
		}
	}
	if got := keys(); got != "Escape,ArrowDown" {
		t.Errorf("the application's keys %q, want Escape,ArrowDown", got)
	}
	// NVDA+F7: no Elements List; Escape afterwards still reaches the page.
	if nvda, _, _ := browseStep(t, b, press("NVDA+F7")); len(nvda) != 0 {
		t.Errorf("NVDA+F7: NVDA %q, want nothing", nvda)
	}
	reset()
	browseStep(t, b, press("Escape"))
	if got := keys(); got != "Escape" {
		t.Errorf("Escape after NVDA+F7: the application's keys %q, want Escape", got)
	}
	// NVDA+Space twice: focus mode by hand in the application's own
	// document, which Escape doesn't leave (disableAutoPassThrough).
	browseStep(t, b, press("NVDA+Space"))
	if nvda, _, _ := browseStep(t, b, press("NVDA+Space")); !reflect.DeepEqual(nvda, []string{"(sound: focus mode)"}) {
		t.Errorf("NVDA+Space again: NVDA %q", nvda)
	}
	reset()
	if nvda, _, _ := browseStep(t, b, press("Escape")); len(nvda) != 0 {
		t.Errorf("Escape after NVDA+Space twice: NVDA %q, want nothing", nvda)
	}
	if got := NVDAMode(b); got != action.NVDAModeFocus {
		t.Errorf("Escape after NVDA+Space twice: mode %q, want focus", got)
	}
	if got := keys(); got != "Escape" {
		t.Errorf("Escape after NVDA+Space twice: the application's keys %q, want Escape", got)
	}
}

// A modal dialog opened from a button in browse mode: focus entering its
// own document says the dialog once, its description with it, then the
// focus; closing it, the page's tree interceptor gaining focus again says
// the line at its cursor (still on the opener) in caret order, then the
// focus. An alert dialog's text is read once too.
func TestE2EModalDialogBrowse(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/modal")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	if err := b.active.Focus("#open"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	steps := []struct {
		key  string
		want []string
	}{
		{"Enter", []string{"Delete dashboard", "dialog", "This can't be undone.", "Cancel", "button"}},
		{"Escape", []string{"button", "Delete dashboard...", "Delete dashboard...", "button"}},
		{"Tab", []string{"Discard draft", "button"}},
		{"Enter", []string{"Discard draft", "dialog", "Your changes will be lost.", "Keep", "button"}},
		{"Escape", []string{"button", "Discard draft", "Discard draft", "button"}},
	}
	for _, s := range steps {
		nvda, _, _ := browseStep(t, b, press(s.key))
		if !reflect.DeepEqual(nvda, s.want) {
			t.Errorf("%s: NVDA %q, want %q", s.key, nvda, s.want)
		}
		if got := NVDAMode(b); got != action.NVDAModeBrowse {
			t.Errorf("%s: mode %q, want browse", s.key, got)
		}
	}
}

// Back from a dialog nested in another to the outer one: its root isn't
// spoken again, the line at its cursor is, then the focus.
func TestE2EModalDialogNestedBrowse(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/modal")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	if err := b.active.Focus("#open"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	browseStep(t, b, press("Enter"))
	if err := b.active.Focus("#more"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	browseStep(t, b, press("Enter"))
	nvda, _, _ := browseStep(t, b, press("Escape"))
	want := []string{"button", "Cancel", "button", "Delete", "button", "More", "More", "button"}
	if !reflect.DeepEqual(nvda, want) {
		t.Errorf("Escape: NVDA %q, want %q", nvda, want)
	}
}

// From a nested dialog to an unrelated top-level one: the new root isn't an
// ancestor of the old focus, so it is spoken, and no line before the focus.
func TestE2EModalDialogNestedToOtherBrowse(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/modal")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	if err := b.active.Focus("#open"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	browseStep(t, b, press("Enter"))
	if err := b.active.Focus("#more"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	browseStep(t, b, press("Enter"))
	if err := b.active.Focus("#go"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	nvda, _, _ := browseStep(t, b, press("Enter"))
	want := []string{"Toast", "dialog", "Done", "button"}
	if !reflect.DeepEqual(nvda, want) {
		t.Errorf("Enter: NVDA %q, want %q", nvda, want)
	}
}

// From one dialog nested in an outer one to a sibling nested in it, then back
// to the outer: the outer is an ancestor of both foci, so its root isn't
// spoken again, the line at its cursor is, then the focus.
func TestE2EModalDialogNestedSiblingBrowse(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/modal")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	if err := b.active.Focus("#open"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	browseStep(t, b, press("Enter"))
	if err := b.active.Focus("#more"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	browseStep(t, b, press("Enter"))
	if err := b.active.Focus("#sw"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	browseStep(t, b, press("Enter"))
	nvda, _, _ := browseStep(t, b, press("Escape"))
	want := []string{"button", "Cancel", "button", "Delete", "button", "More", "More", "button"}
	if !reflect.DeepEqual(nvda, want) {
		t.Errorf("Escape: NVDA %q, want %q", nvda, want)
	}
}

// dialogFocusModePage has a "More actions" button opening a non-modal
// dialog holding a menu, its first item focused, Escape closing it and
// focusing the button again; and a "Pick dates" button before a non-modal
// "Date range" dialog holding a text field, then a group of toggle buttons.
const dialogFocusModePage = `<!doctype html><title>Report</title>
<p>Top</p>
<p><button id="more" aria-haspopup="dialog" aria-expanded="false">More actions</button></p>
<div role="dialog" id="actions" aria-label="Actions" hidden><div role="menu" aria-label="Actions"><div role="menuitem" tabindex="-1">Rename</div><div role="menuitem" tabindex="-1">Duplicate</div></div></div>
<p><button id="pick">Pick dates</button></p>
<div role="dialog" aria-label="Date range"><p><label>From <input id="from"></label></p>
<div role="group" aria-label="Custom period type"><button aria-pressed="false" aria-haspopup="dialog" aria-expanded="false">Static period</button> <button aria-pressed="false">Relative period</button></div></div>
<script>
const more = document.getElementById('more'), dlg = document.getElementById('actions');
more.addEventListener('click', () => {
  dlg.hidden = false;
  more.setAttribute('aria-expanded', 'true');
  dlg.querySelector('[role=menuitem]').focus();
});
dlg.addEventListener('keydown', e => {
  if (e.key == 'Escape') {
    dlg.hidden = true;
    more.setAttribute('aria-expanded', 'false');
    more.focus();
  }
});
</script>`

// withoutSounds is said without its mode sounds.
func withoutSounds(said []string) []string {
	out := []string{}
	for _, s := range said {
		if !strings.HasPrefix(s, "(sound: ") {
			out = append(out, s)
		}
	}
	return out
}

// Focus entering a dialog in focus mode (its menu item, focused by the
// page, not by NVDA) is in the dialog's own document: leaving it, back on
// its opener, the page's tree interceptor gaining focus again says the line
// at its cursor (still on the opener) first, then the focus, as from browse
// mode in the dialog.
func TestE2EDialogFocusModeMenuItemLeave(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, dialogFocusModePage), "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	if err := b.active.Focus("#more"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	nvda, _, _ := browseStep(t, b, js(`document.getElementById("more").click()`))
	if want := []string{"Actions", "dialog", "Rename", "1 of 2"}; !reflect.DeepEqual(withoutSounds(nvda), want) {
		t.Errorf("Opening the dialog: NVDA %q, want %q", nvda, want)
	}
	if got := NVDAMode(b); got != action.NVDAModeFocus {
		t.Errorf("Opening the dialog: mode %q, want focus", got)
	}
	nvda, _, _ = browseStep(t, b, press("Escape"))
	want := []string{"button", "collapsed", "opens dialog", "More actions", "More actions", "button", "collapsed", "opens dialog"}
	if !reflect.DeepEqual(withoutSounds(nvda), want) {
		t.Errorf("Escape: NVDA %q, want %q", nvda, want)
	}
	if got := NVDAMode(b); got != action.NVDAModeBrowse {
		t.Errorf("Escape: mode %q, want browse", got)
	}
}

// Focus entering a dialog in focus mode (its text field), then leaving it
// for the page: the page's line at its cursor first, then the focus.
func TestE2EDialogFocusModeFieldLeave(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, dialogFocusModePage), "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	if err := b.active.Focus("#pick"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	nvda, _, _ := browseStep(t, b, press("Tab"))
	if want := []string{"Date range", "dialog", "From", "edit", "blank"}; !reflect.DeepEqual(withoutSounds(nvda), want) {
		t.Errorf("Tab: NVDA %q, want %q", nvda, want)
	}
	if got := NVDAMode(b); got != action.NVDAModeFocus {
		t.Errorf("Tab: mode %q, want focus", got)
	}
	nvda, _, _ = browseStep(t, b, press("Shift+Tab"))
	want := []string{"button", "Pick dates", "Pick dates", "button"}
	if !reflect.DeepEqual(withoutSounds(nvda), want) {
		t.Errorf("Shift+Tab: NVDA %q, want %q", nvda, want)
	}
}

// From focus mode in a dialog (its text field) to browse mode in it (a
// toggle button): the same document, so the dialog isn't said again.
func TestE2EDialogFocusModeToBrowseInside(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, dialogFocusModePage), "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	if err := b.active.Focus("#pick"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	nvda, _, _ := browseStep(t, b, press("Tab"))
	if want := []string{"Date range", "dialog", "From", "edit", "blank"}; !reflect.DeepEqual(withoutSounds(nvda), want) {
		t.Errorf("Tab: NVDA %q, want %q", nvda, want)
	}
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"Tab", []string{"Custom period type", "grouping", "Static period", "toggle button", "not pressed", "collapsed", "opens dialog"}},
		{"Tab", []string{"Relative period", "toggle button", "not pressed"}},
	} {
		nvda, _, _ := browseStep(t, b, press(s.key))
		if !reflect.DeepEqual(withoutSounds(nvda), s.want) {
			t.Errorf("%s: NVDA %q, want %q", s.key, nvda, s.want)
		}
		if got := NVDAMode(b); got != action.NVDAModeBrowse {
			t.Errorf("%s: mode %q, want browse", s.key, got)
		}
	}
}
