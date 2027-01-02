package session

import (
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/engine"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// VoiceOver Utility's Navigation settings (vonav.go), each changing
// VoiceOver's feed from its default as the preset sets it: Bookend,
// Announce and Ignore groups step into a list with no stop on it (saying
// "list" / "end of list", "list" / "out of list", nothing), a table still
// one item; cursor wrapping goes from the last item to the first; Skip
// redundant labels leaves out a field's name just said by its label;
// Synchronize off starts the tab untracked; Mouse pointer Follows moves the
// pointer with the cursor and Moves has a hover move the cursor; fast
// searching's Command-letter finds the next item starting with it;
// Initial position First item in window puts the cursor on the first item
// as the page loads; Tab auto-interact (on by default) starts interacting with a text
// field. NVDA hears none of it.
func TestE2EVoiceOverNavigationSettings(t *testing.T) {
	e2e(t)
	srv := pageServer(t, `<!doctype html><title>Nav</title>
<h1>Top</h1>
<ul><li>One</li><li>Two</li></ul>
<table><tr><th>A</th></tr><tr><td>1</td></tr></table>
<label for="e">Email</label> <input id="e">
<p id="end" onmouseover="document.title = 'over'">End</p>`)
	type step struct {
		key string
		vo  []string
	}
	run := func(name string, set func(*Browser), steps []step) {
		t.Run(name, func(t *testing.T) {
			b := openAnnouncing(t, srv, "/")
			SetVoiceOverHints(b, false)
			set(b)
			for i, s := range steps {
				nvda, vo, results := browseStep(t, b, press(s.key))
				if !reflect.DeepEqual(vo, s.vo) {
					t.Errorf("step %d, %s: VoiceOver %q, want %q (%q)", i+1, s.key, vo, s.vo, results)
				}
				// Wrapping moves the cursor onto no field: NVDA hears nothing.
				if strings.Contains(name, "cursor wrapping") && len(nvda) != 0 {
					t.Errorf("step %d, %s: NVDA %q, want nothing (VO keys never reach it)", i+1, s.key, nvda)
				}
			}
		})
	}
	run("standard", func(*Browser) {}, []step{
		{"VO+ArrowRight", []string{"Top", "heading level 1"}},
		{"VO+ArrowRight", []string{"list", "2 items"}},
		{"VO+ArrowRight", []string{"bullet", "One", "1 of 2"}},
	})
	run("bookend groups", func(b *Browser) { SetVoiceOverGrouping(b, preset.VoiceOverGroupingBookend) }, []step{
		{"VO+ArrowRight", []string{"Top", "heading level 1"}},
		{"VO+ArrowRight", []string{"list", "bullet", "One", "1 of 2"}},
		{"VO+ArrowRight", []string{"bullet", "Two", "2 of 2"}},
		{"VO+ArrowRight", []string{"end of list", "table", "1 column, 2 rows"}},
		{"VO+ArrowLeft", []string{"list", "bullet", "Two", "2 of 2"}},
	})
	run("announce groups", func(b *Browser) { SetVoiceOverGrouping(b, preset.VoiceOverGroupingAnnounce) }, []step{
		{"VO+ArrowRight", []string{"Top", "heading level 1"}},
		{"VO+ArrowRight", []string{"list", "bullet", "One", "1 of 2"}},
		{"VO+ArrowRight", []string{"bullet", "Two", "2 of 2"}},
		{"VO+ArrowRight", []string{"out of list", "table", "1 column, 2 rows"}},
	})
	run("ignore groups", func(b *Browser) { SetVoiceOverGrouping(b, preset.VoiceOverGroupingIgnore) }, []step{
		{"VO+ArrowRight", []string{"Top", "heading level 1"}},
		{"VO+ArrowRight", []string{"bullet", "One", "1 of 2"}},
		{"VO+ArrowRight", []string{"bullet", "Two", "2 of 2"}},
		{"VO+ArrowRight", []string{"table", "1 column, 2 rows"}},
		// Tables always require interaction.
		{"VO+ArrowRight", []string{"Email"}},
	})
	// Cursor wrapping: the wrap sound before the item landed on, never the
	// boundary sound.
	run("cursor wrapping", func(b *Browser) { SetVoiceOverCursorWrapping(b, true) }, []step{
		{"VO+Shift+End", []string{"End"}},
		{"VO+ArrowRight", []string{voSoundWrap, "Top", "heading level 1"}},
		{"VO+ArrowLeft", []string{voSoundWrap, "End"}},
		{"VO+Shift+ArrowRight", []string{voSoundWrap, "Top", "heading level 1"}},
		{"VO+Shift+ArrowLeft", []string{voSoundWrap, "End"}},
	})
	// Sound > "Mute sound effects" silences the wrap sound too.
	run("cursor wrapping, sound effects muted", func(b *Browser) {
		SetVoiceOverCursorWrapping(b, true)
		SetVoiceOverMuteSounds(b, true)
	}, []step{
		{"VO+Shift+End", []string{"End"}},
		{"VO+ArrowRight", []string{"Top", "heading level 1"}},
		{"VO+ArrowLeft", []string{"End"}},
	})
	t.Run("cursor wrapping by grouping items", func(t *testing.T) {
		b := openAnnouncing(t, srv, "/")
		SetVoiceOverHints(b, false)
		SetVoiceOverNavigateBy(b, preset.VoiceOverNavigateGrouping)
		SetVoiceOverCursorWrapping(b, true)
		browseStep(t, b, press("VO+Shift+End"))
		nvda, vo, results := browseStep(t, b, press("VO+ArrowDown"))
		if len(vo) < 2 || vo[0] != voSoundWrap || slices.Contains(vo, voSoundBoundary) || !strings.Contains(strings.Join(results, " "), "wrapped around") || !strings.Contains(strings.Join(results, " "), "wrap sound") {
			t.Errorf("VO+ArrowDown past the last group: VoiceOver %q (%q), want the wrap sound, then the group", vo, results)
		}
		if len(nvda) != 0 {
			t.Errorf("VO+ArrowDown past the last group: NVDA %q, want nothing", nvda)
		}
	})
	run("no cursor wrapping", func(*Browser) {}, []step{
		{"VO+Shift+End", []string{"End"}},
		{"VO+ArrowRight", []string{voSoundBoundary}},
	})
	// Sound > "Mute sound effects": the boundary sound isn't played.
	run("no cursor wrapping, sound effects muted", func(b *Browser) { SetVoiceOverMuteSounds(b, true) }, []step{
		{"VO+Shift+End", []string{"End"}},
		{"VO+ArrowRight", []string{}},
	})
	run("skip redundant labels", func(b *Browser) { SetVoiceOverSkipRedundantLabels(b, true) }, []step{
		{"VO+Shift+End", []string{"End"}},
		{"VO+ArrowLeft", []string{"Email", "edit text"}}, // "End" said last: the name stays
		{"VO+ArrowLeft", []string{"Email"}},
		{"VO+ArrowRight", []string{"edit text"}}, // the label just said it
	})
	run("fast searching", func(b *Browser) { SetVoiceOverFastSearching(b, true) }, []step{
		{"Meta+e", []string{"Email"}},
		{"Meta+Shift+t", []string{"bullet", "Two", "2 of 2"}},
		{"Meta+Shift+t", []string{"Top", "heading level 1"}},
		{"Meta+o", []string{"bullet", "One", "1 of 2"}},
		{"Meta+z", []string{voSoundNotFound}},
		{"Meta+e", []string{"Email"}},
		// The field takes focus: Command-letter is the field's again.
		{"Meta+e", []string{"Email", "edit text"}},
	})
	// The key pop-up: "Left Command Key" (the default) or "Right Command
	// Key"; "the other command key will behave normally", reaching Chrome
	// (Command+L its address bar) or the page as with fast searching off.
	for _, c := range []struct {
		name       string
		setting    preset.VoiceOverFastSearchKey
		own, other string // the setting's Command key and the other one
	}{
		{"default", "", "Meta", "RightCommand"},
		{"left", preset.VoiceOverFastSearchLeft, "LeftCommand", "MetaRight"},
		{"right", preset.VoiceOverFastSearchRight, "RightCommand", "Meta"},
	} {
		run("fast searching key "+c.name, func(b *Browser) {
			SetVoiceOverFastSearching(b, true)
			SetVoiceOverFastSearchKey(b, c.setting)
		}, []step{
			{c.own + "+e", []string{"Email"}},
			{c.own + "+Shift+t", []string{"bullet", "Two", "2 of 2"}},
		})
		t.Run("fast searching key "+c.name+", the other Command key", func(t *testing.T) {
			b := openAnnouncing(t, srv, "/")
			SetVoiceOverHints(b, false)
			SetVoiceOverFastSearching(b, true)
			SetVoiceOverFastSearchKey(b, c.setting)
			if _, err := b.active.Evaluate(`() => { window.__keys = []; addEventListener('keydown', e => window.__keys.push(e.code + ' ' + e.location)); }`); err != nil {
				t.Fatal(err)
			}
			// A key Chrome doesn't bind reaches the page, as its own key
			// (code MetaRight, location 2, for the right one).
			if _, vo, results := browseStep(t, b, press(c.other+"+e")); len(vo) != 0 || strings.Contains(strings.Join(results, " "), "fast searching") {
				t.Errorf("%s+e: VoiceOver %q (%q), want the page's key", c.other, vo, results)
			}
			code := "MetaLeft 1"
			if strings.Contains(c.other, "Right") {
				code = "MetaRight 2"
			}
			got, err := b.active.Evaluate(`() => window.__keys`)
			if err != nil {
				t.Fatal(err)
			}
			if keys, _ := got.([]any); len(keys) != 2 || keys[0] != code || keys[1] != "KeyE 0" {
				t.Errorf("%s+e: the page's keydowns %v, want %q, then KeyE", c.other, got, code)
			}
			// Command+L focuses Chrome's address bar.
			_, _, results := browseStep(t, b, press(c.other+"+l"))
			if !omniboxFocused(b) || len(results) != 1 || !strings.Contains(results[0], "Chrome focused its address bar") {
				t.Errorf("%s+l: results %q, want Chrome's address bar focused", c.other, results)
			}
		})
	}
	t.Run("skip redundant labels leaves NVDA alone", func(t *testing.T) {
		b := openAnnouncing(t, srv, "/")
		SetVoiceOverHints(b, false)
		SetVoiceOverSkipRedundantLabels(b, true)
		// The VoiceOver cursor reads the label, focus left where it was (cursor
		// tracking off); Tab then focuses the field.
		browseStep(t, b, press("VO+Shift+Fn+F3"), press("VO+Shift+End"), press("VO+ArrowLeft"), press("VO+ArrowLeft"))
		nvda, vo, _ := browseStep(t, b, press("Tab"))
		if !reflect.DeepEqual(vo, []string{"edit text"}) || !slices.Contains(nvda, "Email") {
			t.Errorf("focus on the field after its label: NVDA %q, VoiceOver %q, want NVDA to keep the name", nvda, vo)
		}
	})

	t.Run("fast searching in a text field", func(t *testing.T) {
		b := openAnnouncing(t, srv, "/")
		SetVoiceOverFastSearching(b, true)
		browseStep(t, b, press("Tab"))
		// Command+E: a letter Chrome doesn't bind here (Command+T opens a tab).
		if _, vo, results := browseStep(t, b, press("Meta+e")); len(vo) != 0 || len(results) != 0 {
			t.Errorf("Meta+e in a text field: VoiceOver %q, results %q, want the key the field's", vo, results)
		}
		// So is the right Command key's, with fast searching on it.
		SetVoiceOverFastSearchKey(b, preset.VoiceOverFastSearchRight)
		for _, k := range []string{"RightCommand+e", "MetaRight+Shift+e", "Meta+e"} {
			if _, vo, results := browseStep(t, b, press(k)); len(vo) != 0 || len(results) != 0 {
				t.Errorf("%s in a text field, the key Right Command: VoiceOver %q, results %q, want the key the field's", k, vo, results)
			}
		}
	})
	// "Automatically interact when using tab key" is on by default (Apple's
	// vo2753): Tab into the field starts interacting with it.
	run("tab auto-interact", func(*Browser) {}, []step{
		{"Tab", []string{"Email", "edit text", voSoundInteract}},
		{"VO+Shift+ArrowUp", []string{voSoundStopInteracting, "out of edit text"}},
	})
	// Off, Tab only focuses the field, and VO+ArrowRight moves on from it.
	run("no tab auto-interact", func(b *Browser) { SetVoiceOverTabInteract(b, false) }, []step{
		{"Tab", []string{"Email", "edit text"}},
		{"VO+ArrowRight", []string{"End"}},
	})
	t.Run("tab auto-interact reads the field", func(t *testing.T) {
		srv := pageServer(t, `<!doctype html><title>Field</title>
<label for="e">Email</label> <input id="e" value="hello world">
<p>End</p>`)
		b := openAnnouncing(t, srv, "/")
		SetVoiceOverHints(b, false)
		nvda, vo, _ := browseStep(t, b, press("Tab"))
		if len(vo) == 0 || vo[len(vo)-1] != voSoundInteract || slices.Contains(nvda, voSoundInteract) {
			t.Errorf("Tab into the field: NVDA %q, VoiceOver %q, want VoiceOver's focus speech then %q", nvda, vo, voSoundInteract)
		}
		for _, s := range []struct {
			key string
			vo  []string
		}{
			{"VO+ArrowRight", []string{"hello"}},
			{"VO+ArrowRight", []string{"world"}},
			{"VO+ArrowRight", []string{voSoundBoundary}},
		} {
			if _, got, results := browseStep(t, b, press(s.key)); !reflect.DeepEqual(got, s.vo) {
				t.Errorf("%s interacting with the field: VoiceOver %q, want %q (%q)", s.key, got, s.vo, results)
			}
		}
	})

	t.Run("not synchronised", func(t *testing.T) {
		// Set before the announcer starts, so the tab's cursor is made with it.
		b, _ := open(t, engine.Chromium)
		if err := Navigate(b, srv.URL+"/"); err != nil {
			t.Fatal(err)
		}
		SetVoiceOverCursorTracking(b, false)
		if err := StartAnnouncing(b, ""); err != nil {
			t.Fatal(err)
		}
		TakeAnnouncements(b)
		SetVoiceOverHints(b, false)
		browseStep(t, b, press("Tab")) // focus on the field: the cursor doesn't follow
		if _, vo, _ := browseStep(t, b, press("VO+ArrowRight")); !reflect.DeepEqual(vo, []string{"Top", "heading level 1"}) {
			t.Errorf("VO+ArrowRight after Tab with Synchronize off: VoiceOver %q, want the first item (the cursor didn't follow focus)", vo)
		}
		if _, vo, _ := browseStep(t, b, press("VO+Shift+Fn+F3")); !reflect.DeepEqual(vo, []string{voWords["trackingOn"]}) {
			t.Errorf("VO+Shift+Fn+F3 with Synchronize off: VoiceOver %q, want tracking turned on", vo)
		}
	})

	t.Run("mouse pointer follows", func(t *testing.T) {
		b := openAnnouncing(t, srv, "/")
		SetVoiceOverHints(b, false)
		SetVoiceOverMousePointer(b, preset.VoiceOverPointerFollows)
		if _, vo, _ := browseStep(t, b, press("VO+Shift+End")); !reflect.DeepEqual(vo, []string{"End"}) {
			t.Errorf("VO+Shift+End: VoiceOver %q", vo)
		}
		if title, _ := b.active.Title(); title != "over" {
			t.Errorf("title %q, want the pointer moved onto the cursor's item (mouseover)", title)
		}
	})

	t.Run("mouse pointer moves", func(t *testing.T) {
		b := openAnnouncing(t, srv, "/")
		SetVoiceOverHints(b, false)
		SetVoiceOverMousePointer(b, preset.VoiceOverPointerMoves)
		if _, vo, _ := browseStep(t, b, hover("h1")); !reflect.DeepEqual(vo, []string{"Top", "heading level 1"}) {
			t.Errorf("hover over the heading: VoiceOver %q, want the heading said", vo)
		}
		if _, vo, _ := browseStep(t, b, hover("h1")); len(vo) != 0 {
			t.Errorf("hover over the heading again: VoiceOver %q, want nothing", vo)
		}
		if _, vo, _ := browseStep(t, b, press("VO+ArrowRight")); !reflect.DeepEqual(vo, []string{"list", "2 items"}) {
			t.Errorf("VO+ArrowRight after the hover: VoiceOver %q, want the item after the heading", vo)
		}
	})

	t.Run("pointer ignored by default", func(t *testing.T) {
		// With Mouse pointer Ignores (the default), "Speak text under mouse
		// after delay" (on by default) says the item under the pointer as
		// VO+Fn+F5 does, the VoiceOver cursor staying; the same item again
		// says nothing, and NVDA's mouse tracking speaks as ever.
		b := openAnnouncing(t, srv, "/")
		SetVoiceOverHints(b, false)
		nvda, vo, _ := browseStep(t, b, hover("h1"))
		if !reflect.DeepEqual(vo, []string{"Top", "heading level 1"}) {
			t.Errorf("hover with Mouse pointer Ignores: VoiceOver %q, want the heading said", vo)
		}
		if !slices.Contains(nvda, "Top") {
			t.Errorf("hover with Mouse pointer Ignores: NVDA %q, want its mouse tracking's Top", nvda)
		}
		if _, vo, _ := browseStep(t, b, hover("h1")); len(vo) != 0 {
			t.Errorf("hover over the heading again: VoiceOver %q, want nothing", vo)
		}
		if _, vo, _ := browseStep(t, b, press("VO+ArrowRight")); !reflect.DeepEqual(vo, []string{"Top", "heading level 1"}) {
			t.Errorf("VO+ArrowRight after the hover: VoiceOver %q, want the first item (the cursor stayed)", vo)
		}
		if _, vo, _ := browseStep(t, b, hover("label")); !reflect.DeepEqual(vo, []string{"Email"}) {
			t.Errorf("hover over the label: VoiceOver %q, want Email", vo)
		}
		// A key after the hover in one batch cuts its speech off.
		Perform(b, []action.Action{hover("h1"), press("VO+ArrowRight")})
		time.Sleep(200 * time.Millisecond)
		said := TakeAnnouncements(b)
		cut := false
		for _, it := range said {
			if it.VoiceOver && it.Text == "heading level 1" {
				cut = it.VoiceOverCutOff
			}
		}
		if vo := preset.VoiceOverSaid(said); len(vo) < 3 || !reflect.DeepEqual(vo[:2], []string{"Top", "heading level 1"}) || !cut {
			t.Errorf("hover, then VO+ArrowRight: VoiceOver %q (heading cut off %v), want the heading said and cut off by the key", vo, cut)
		}
	})

	t.Run("speak text under mouse with pointer follows", func(t *testing.T) {
		b := openAnnouncing(t, srv, "/")
		SetVoiceOverHints(b, false)
		SetVoiceOverMousePointer(b, preset.VoiceOverPointerFollows)
		if _, vo, _ := browseStep(t, b, hover("h1")); !reflect.DeepEqual(vo, []string{"Top", "heading level 1"}) {
			t.Errorf("hover with Mouse pointer Follows: VoiceOver %q, want the heading said", vo)
		}
	})

	t.Run("speak text under mouse off", func(t *testing.T) {
		b := openAnnouncing(t, srv, "/")
		SetVoiceOverSpeakUnderMouse(b, false)
		nvda, vo, _ := browseStep(t, b, hover("h1"))
		if len(vo) != 0 {
			t.Errorf("hover with Speak text under mouse after delay off: VoiceOver %q, want nothing", vo)
		}
		if !slices.Contains(nvda, "Top") {
			t.Errorf("hover with Speak text under mouse after delay off: NVDA %q, want its mouse tracking's Top", nvda)
		}
	})

	t.Run("initial position first item", func(t *testing.T) {
		b := openAnnouncing(t, srv, "/")
		SetVoiceOverHints(b, false)
		SetVoiceOverInitialPosition(b, preset.VoiceOverInitialFirstItem)
		SetNVDAModes(b, []action.NVDAMode{action.NVDAModeFocus}) // VoiceOver stays on as the page loads
		nvda, vo, _ := browseStep(t, b, goTo(srv.URL+"/"))
		if want := []string{"Nav", preset.VoiceOverWebArea, "Top", "heading level 1"}; !reflect.DeepEqual(vo, want) {
			t.Errorf("page load: VoiceOver %q, want %q (NVDA %q)", vo, want, nvda)
		}
		if _, vo, results := browseStep(t, b, press("VO+ArrowRight")); !reflect.DeepEqual(vo, []string{"list", "2 items"}) {
			t.Errorf("VO+ArrowRight after the load: VoiceOver %q (%q), want the item after the first", vo, strings.Join(results, " "))
		}
	})
}

// A focusable item's focus speech names the groups it enters itself: with
// Bookend or Announce they aren't said twice, and with Ignore not at all.
func TestE2EVoiceOverNavigationFocusableGroups(t *testing.T) {
	e2e(t)
	srv := pageServer(t, `<!doctype html><title>Links</title>
<h2>Top</h2>
<nav><ul><li><a href="#a">Alpha</a></li><li><a href="#b">Beta</a></li></ul></nav>
<p>End</p>`)
	for _, c := range []struct {
		name string
		g    preset.VoiceOverGrouping
		want []string
	}{
		{"bookend", preset.VoiceOverGroupingBookend, []string{"list", "2 items", "Alpha", "link", "navigation"}},
		{"announce", preset.VoiceOverGroupingAnnounce, []string{"list", "2 items", "Alpha", "link", "navigation"}},
		{"ignore", preset.VoiceOverGroupingIgnore, []string{"Alpha", "link"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			b := openAnnouncing(t, srv, "/")
			SetVoiceOverHints(b, false)
			SetVoiceOverGrouping(b, c.g)
			browseStep(t, b, press("VO+ArrowRight"))
			_, vo, results := browseStep(t, b, press("VO+ArrowRight"))
			if !reflect.DeepEqual(vo, c.want) {
				t.Errorf("VoiceOver %q, want %q (%q)", vo, c.want, results)
			}
		})
	}
}

// With VoiceOver's default Grouping behavior (Standard), VO-Right reads
// through a landmark: it stops on it ("<name>", "<role>"), with the hint
// "You are currently in a <role>.", reads its items, then stops on "end of
// <name> <role>" before the next item. A named <section> (a region) is
// bookended too, an unnamed one isn't. The page and the stops are the
// issue's recording of VoiceOver (macOS 27.2.1) with Chrome, default
// settings. VO-Left crosses the same end stops going back. NVDA hears none
// of it.
func TestE2EVoiceOverLandmarkEnds(t *testing.T) {
	e2e(t)
	srv := pageServer(t, `<!doctype html><title>Landmarks</title>
<main>
<h2>Case 02</h2>
<nav aria-label="Primary"><p>Primary navigation content</p></nav>
<nav><p>Unlabelled navigation content</p></nav>
<section aria-label="Filters"><p>Named section (a region)</p></section>
<section><p>Unnamed section</p><aside aria-label="Related"><p>Complementary content</p></aside></section>
<p>End</p>
</main>`)
	b := openAnnouncing(t, srv, "/")
	SetVoiceOverHints(b, false)
	// From the web area: main, then the issue's 15 stops.
	right := [][]string{
		{"main"},
		{"Case 02", "heading level 2"},
		{"Primary", "navigation"},
		{"Primary navigation content"},
		{"end of Primary navigation"},
		{"navigation"},
		{"Unlabelled navigation content"},
		{"end of navigation"},
		{"Filters", "region"},
		{"Named section (a region)"},
		{"end of Filters region"},
		{"Unnamed section"},
		{"Related", "complementary"},
		{"Complementary content"},
		{"end of Related complementary"},
		{"End"},
	}
	for i, want := range right {
		nvda, vo, results := browseStep(t, b, press("VO+ArrowRight"))
		if !reflect.DeepEqual(vo, want) || len(nvda) != 0 {
			t.Fatalf("VO+ArrowRight %d: VoiceOver %q (NVDA %q), want %q (%q)", i+1, vo, nvda, want, results)
		}
	}
	// Back over the ends (not measured: taken to be the same stops).
	for i, want := range [][]string{
		{"end of Related complementary"},
		{"Complementary content"},
		{"Related", "complementary"},
		{"Unnamed section"},
		{"end of Filters region"},
	} {
		nvda, vo, results := browseStep(t, b, press("VO+ArrowLeft"))
		if !reflect.DeepEqual(vo, want) || len(nvda) != 0 {
			t.Fatalf("VO+ArrowLeft %d: VoiceOver %q (NVDA %q), want %q (%q)", i+1, vo, nvda, want, results)
		}
	}
	// On an end stop the cursor has left the landmark: no hint, no help tag.
	SetVoiceOverHints(b, true)
	for _, k := range []string{"VO+Shift+N", "VO+Shift+H"} {
		if _, vo, results := browseStep(t, b, press(k)); len(vo) != 0 {
			t.Errorf("%s on the end of Filters region: VoiceOver %q, want nothing (%q)", k, vo, results)
		}
	}
	SetVoiceOverHints(b, false)
	// The hint on a landmark: VoiceOver is in it, nothing to enter. Back
	// past the region and the unlabelled navigation's end and content.
	for range 4 {
		browseStep(t, b, press("VO+ArrowLeft"))
	}
	SetVoiceOverHints(b, true)
	_, vo, results := browseStep(t, b, press("VO+ArrowLeft"))
	if want := []string{"navigation", inLandmark("navigation")}; !reflect.DeepEqual(vo, want) {
		t.Errorf("VO+ArrowLeft onto the unlabelled navigation: VoiceOver %q, want %q (%q)", vo, want, results)
	}
	// Another Grouping behavior has no end stops.
	SetVoiceOverHints(b, false)
	SetVoiceOverGrouping(b, preset.VoiceOverGroupingIgnore)
	browseStep(t, b, press("VO+ArrowRight"))
	if _, vo, _ := browseStep(t, b, press("VO+ArrowRight")); !reflect.DeepEqual(vo, []string{"Named section (a region)"}) {
		t.Errorf("ignore groups, past the unlabelled navigation's content: VoiceOver %q, want the region's", vo)
	}
}

// With Grouping behavior Standard in DOM order, VO-Right stops on "end of
// list" after a list's last item (no name), "end of definition list" after a
// <dl>'s, the inner list's end first for a nested list, and a list's end
// before the navigation's it ends with. VO-Left comes back onto the same
// stops; VO-Shift-Right steps over a list without stopping on its end. A
// one-item list has no end. NVDA hears nothing on an end stop.
func TestE2EVoiceOverListEnds(t *testing.T) {
	e2e(t)
	srv := pageServer(t, `<!doctype html><title>Lists</title>
<ul aria-label="Repos"><li><a href="#a">Alpha</a></li><li><a href="#b">Beta</a></li></ul>
<p>After list</p>
<ul><li>Outer</li><li>Last<ul><li>Inner one</li><li>Inner two</li></ul></li></ul>
<nav><ul><li><a href="#h">Home</a></li><li><a href="#o">About</a></li></ul></nav>
<dl><dt>Term</dt><dd>Definition</dd><dt>Term two</dt><dd>Definition two</dd></dl>
<ul><li>Only</li></ul>
<p>End</p>`)
	b := openAnnouncing(t, srv, "/")
	SetVoiceOverHints(b, false)
	steps := func(key string, want [][]string) {
		t.Helper()
		for i, w := range want {
			nvda, vo, results := browseStep(t, b, press(key))
			// An end stop moves no focus: NVDA hears nothing (a link the
			// cursor lands on is focused, and NVDA says it).
			if len(nvda) != 0 && len(w) == 1 && strings.HasPrefix(w[0], "end of") {
				t.Fatalf("%s %d: NVDA %q, want nothing (%q)", key, i+1, nvda, results)
			}
			if w == nil {
				continue // an item whose words other tests cover
			}
			if !reflect.DeepEqual(vo, w) {
				t.Fatalf("%s %d: VoiceOver %q, want %q (%q)", key, i+1, vo, w, results)
			}
		}
	}
	onEnd := func(where string) {
		t.Helper()
		nvda, vo, _ := browseStep(t, b, press("VO+ArrowRight"))
		if !reflect.DeepEqual(vo, []string{"end of list"}) || len(nvda) != 0 {
			t.Fatalf("VO+ArrowRight %s: VoiceOver %q (NVDA %q), want \"end of list\"", where, vo, nvda)
		}
	}
	// The list: its stop, its two links, its end (no name), then the
	// paragraph.
	steps("VO+ArrowRight", [][]string{
		{"Repos", "list", "2 items"},
		{"Repos", "list", "2 items", "Alpha", "link"},
		{"Beta", "link"},
	})
	onEnd("after Beta")
	steps("VO+ArrowRight", [][]string{{"After list"}})
	// Back: the end first, then Beta.
	steps("VO+ArrowLeft", [][]string{{"end of list"}})
	_, vo, _ := browseStep(t, b, press("VO+ArrowLeft"))
	if len(vo) == 0 || !strings.Contains(strings.Join(vo, " "), "Beta") {
		t.Fatalf("VO+ArrowLeft from the list's end: VoiceOver %q, want Beta", vo)
	}
	// On the end stop: no hint, no help tag.
	steps("VO+ArrowRight", [][]string{{"end of list"}})
	SetVoiceOverHints(b, true)
	for _, k := range []string{"VO+Shift+N", "VO+Shift+H"} {
		if _, vo, results := browseStep(t, b, press(k)); len(vo) != 0 {
			t.Errorf("%s on the end of a list: VoiceOver %q, want nothing (%q)", k, vo, results)
		}
	}
	SetVoiceOverHints(b, false)
	steps("VO+ArrowRight", [][]string{{"After list"}})
	// until walks VO-Right onto the item whose words have text, failing on
	// an "end of list" before it or after 20 steps.
	until := func(text string) {
		t.Helper()
		for range 20 {
			_, vo, _ := browseStep(t, b, press("VO+ArrowRight"))
			if strings.Contains(strings.Join(vo, " "), text) {
				return
			}
			if slices.Contains(vo, "end of list") {
				t.Fatalf("VO+ArrowRight to %q: an end of list before it (%q)", text, vo)
			}
		}
		t.Fatalf("VO+ArrowRight never reached %q", text)
	}
	// The nested list: its end, then the outer one's, innermost first.
	until("Inner two")
	onEnd("after Inner two")
	onEnd("after the nested list's end")
	// The navigation's list: its end, then the navigation's.
	until("About")
	onEnd("after About")
	steps("VO+ArrowRight", [][]string{{"end of navigation"}})
	// The <dl>: "end of definition list".
	until("Definition two")
	steps("VO+ArrowRight", [][]string{{"end of definition list"}})
	// The one-item list: no end, straight on to the paragraph.
	until("Only")
	steps("VO+ArrowRight", [][]string{{"End"}})
	if _, vo, _ := browseStep(t, b, press("VO+ArrowLeft")); !strings.Contains(strings.Join(vo, " "), "Only") {
		t.Errorf("VO+ArrowLeft back onto the one-item list: VoiceOver %q, want its item", vo)
	}
	// VO-Shift-Right steps over a list and its end.
	browseStep(t, b, press("VO+Shift+Home"))
	_, vo, results := browseStep(t, b, press("VO+Shift+ArrowRight"))
	if !reflect.DeepEqual(vo, []string{"After list"}) {
		t.Errorf("VO+Shift+ArrowRight from the first list: VoiceOver %q, want the paragraph (%q)", vo, results)
	}
}
