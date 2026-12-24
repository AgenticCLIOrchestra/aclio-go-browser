package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// onIn is where an item with role (as VoiceOver speaks it; a radio button's
// with its place, "radio button, 1 of 3") is, inside the container in, as a
// VoiceOver hint starts (preset.VoiceOverHint): "You are currently on a
// link, inside of a list.", "an" before a vowel. onPage the same for an item
// in no group, directly in the web area, which VoiceOver with Chrome names
// no container for ("You are currently on a link."), and whose hint says
// nothing on leaving the web area.
func onIn(role, in string) string {
	if in == preset.VoiceOverWebArea {
		return "You are currently on " + article(role) + " " + role + "."
	}
	return "You are currently on " + article(role) + " " + role + ", inside of " + article(in) + " " + in + "."
}

func onPage(role string) string { return onIn(role, preset.VoiceOverWebArea) }

// inWindow is where an item of Chrome's window is with VoiceOver's cursor
// out of the web area (vowindow.go): inside of the window, by its title.
// webAreaHint is the web area's, with no article, then enterWebAreaHint.
func inWindow(role, window string) string {
	return "You are currently on " + article(role) + " " + role + ", inside of " + window + "."
}

func webAreaHint(window string) string {
	return "You are currently on web content, inside of " + window + "."
}

const enterWebAreaHint = "To enter the web area, press Control-Option-Shift-Down Arrow."

// inLandmark is the whole hint of a landmark VoiceOver reads through, its
// cursor on it with Grouping behavior Standard: "You are currently in a
// navigation.", no container nor instructions.
func inLandmark(role string) string {
	return "You are currently in " + article(role) + " " + role + "."
}

// article is "an" before a word starting with a vowel sound, else "a" ("a
// url"): the role words the tests meet need no more.
func article(word string) string {
	if word != "" && word != "url" && strings.ContainsRune("aeiou", rune(word[0])) {
		return "an"
	}
	return "a"
}

// VoiceOver's instructions for the roles the tests meet, which a hint has
// after where the item is (preset.VoiceOverHint).
const (
	linkHint     = "To click this link, press Control-Option-Space."
	buttonHint   = "To click this button, press Control-Option-Space."
	fieldHint    = "To enter text in this field, type."
	checkboxHint = "To select or deselect this checkbox, press Control-Option-Space."
	radioHint    = "To select this option, press Control-Option-Space."
	menuItemHint = "To choose this menu item, press Control-Option-Space."
	stepperHint  = "To begin interacting with this stepper, press Control-Option-Shift-Down Arrow."
	splitterHint = "To begin interacting with this splitter, press Control-Option-Shift-Down Arrow."
	listHint     = "To enter this list, press Control-Option-Shift-Down Arrow."
)

const hintsPage = `<!doctype html><title>Hints</title>
<p><button id="start">Start</button></p>
<p><button id="save" title="Saves the draft">Save</button></p>
<p><a href="#a" id="first">First</a> <a href="#b" id="second">Second</a></p>
<p><input id="name" aria-label="Name" aria-describedby="nh"></p><p id="nh">Enter your full name</p>
<p><input type="checkbox" id="agree" aria-label="Agree" aria-description="Required to go on"></p>
<p><select id="fruit" aria-label="Fruit"><option>Apples</option><option>Pears</option></select></p>
<fieldset tabindex="0" id="ship" aria-describedby="sh"><legend>Ship</legend></fieldset><p id="sh">Where to send it</p>
<details><summary>More</summary>Details</details>
<p><input type="range" aria-label="Volume"></p>
<p><input type="email" aria-label="Mail"> <input type="tel" aria-label="Phone"> <input type="url" aria-label="Site"></p>
<div id="seats" role="spinbutton" tabindex="0" aria-label="Seats" aria-valuemin="1" aria-valuemax="9" aria-valuenow="2"></div>
<input type="number" aria-label="Age" value="3">
<div id="panes" role="separator" tabindex="0" aria-label="Panes" aria-valuenow="50"></div>
<p><a href="#h" id="home" accesskey="s">Home</a></p>
<p><button role="switch" id="wifi" aria-checked="false">Wi-Fi</button></p>
<script>window.keys = []; document.addEventListener('keydown', (e) => window.keys.push(e.key), true);</script>`

func hintsServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, hintsPage)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// VoiceOver speaks an item's hint after a pause on it: the instructions for
// its role, then a description Chromium gives it as the help tag (a title),
// last. An aria-describedby or aria-description is spoken with the element,
// as before. Another announcement or key in the same batch drops the hint;
// a wait gives VoiceOver time to speak it. NVDA's feed has no hint.
func TestE2EVoiceOverHints(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, hintsServer(t), "/")
	focusOn := func(id string) {
		t.Helper()
		if err := b.active.Focus("#" + id); err != nil {
			t.Fatal(err)
		}
		browseStep(t, b)
	}
	check := func(what string, gotNVDA, gotVO, wantNVDA, wantVO []string) {
		t.Helper()
		if !reflect.DeepEqual(gotNVDA, wantNVDA) || !reflect.DeepEqual(gotVO, wantVO) {
			t.Errorf("%s: NVDA %q VoiceOver %q, want NVDA %q VoiceOver %q", what, gotNVDA, gotVO, wantNVDA, wantVO)
		}
	}

	focusOn("start")
	nvda, vo, _ := browseStep(t, b, press("Tab"))
	check("title-described button", nvda, vo,
		[]string{"Save", "button", "Saves the draft"},
		[]string{"Save", "button", onPage("button"), buttonHint, "Saves the draft"})

	nvda, vo, _ = browseStep(t, b, press("Tab"))
	check("a link that stays focused", nvda, vo, []string{"First", "link"}, []string{"link", "First", onPage("link"), linkHint})

	focusOn("save")
	nvda, vo, _ = browseStep(t, b, press("Tab"), press("Tab"))
	check("a link tabbed past", nvda, vo,
		[]string{"First", "link", "Second", "link"},
		[]string{"link", "First", "link", "Second", onPage("link"), linkHint})

	focusOn("save")
	nvda, vo, _ = browseStep(t, b, press("Tab"), action.Action{Type: action.TypeWait, Data: action.Wait{Milliseconds: 300}}, press("Tab"))
	check("a wait between", nvda, vo,
		[]string{"First", "link", "Second", "link"},
		[]string{"link", "First", onPage("link"), linkHint, "link", "Second", onPage("link"), linkHint})

	nvda, vo, _ = browseStep(t, b, press("Tab"))
	check("aria-describedby", nvda, vo,
		[]string{"Name", "edit", "Enter your full name", "blank"},
		[]string{"Name", "edit text", "Enter your full name", onPage("edit text"), fieldHint})

	nvda, vo, _ = browseStep(t, b, press("Tab"))
	check("aria-description", nvda, vo,
		[]string{"Agree", "check box", "not checked", "Required to go on"},
		[]string{"Agree", "unchecked", "checkbox", "Required to go on", onPage("checkbox"), "To select or deselect this checkbox, press Control-Option-Space."})

	nvda, vo, _ = browseStep(t, b, press("Tab"))
	check("select", nvda, vo,
		[]string{"Fruit", "combo box", "Apples", "collapsed"},
		[]string{"Apples", "Fruit", "menu pop-up", "collapsed", "button", onPage("button"), "To display a list of options, press Control-Option-Space."})

	// A fieldset's description is its help tag whatever its source.
	nvda, vo, _ = browseStep(t, b, press("Tab"))
	check("fieldset", nvda, vo,
		[]string{"Ship", "grouping", "Where to send it"},
		[]string{"Ship", "group", onPage("group"), "Where to send it"})

	// A <summary> (Chromium's DisclosureTriangle) and a slider have their own
	// instructions; NVDA reads them as before.
	nvda, vo, _ = browseStep(t, b, press("Tab"))
	check("summary", nvda, vo,
		[]string{"More", "button", "collapsed", "1 of 1"},
		[]string{"More", "collapsed", "summary", "group", onIn("summary", "group"), "To expand or collapse this disclosure triangle, press Control-Option-Space."})

	nvda, vo, _ = browseStep(t, b, press("Tab"))
	check("slider", nvda, vo,
		[]string{"Volume", "slider", "50"},
		[]string{"Volume", "50", "slider", onPage("slider"), "To begin interacting with this slider, press Control-Option-Shift-Down Arrow."})

	// The hint leads somewhere: VO+Shift+ArrowDown interacts with the slider,
	// VO+ArrowUp then increases its value, VO+Shift+ArrowUp stops. NVDA
	// hears the value change too.
	for _, c := range []struct {
		key  string
		want []string
		nvda []string
	}{
		{"VO+Shift+ArrowDown", []string{voSoundInteract}, []string{}},
		{"VO+ArrowUp", []string{"51"}, []string{"51"}},
		{"VO+ArrowDown", []string{"50"}, []string{"50"}},
		{"VO+Shift+ArrowUp", []string{voSoundStopInteracting, "out of slider"}, []string{}},
	} {
		nvda, vo, _ = browseStep(t, b, press(c.key))
		check("slider "+c.key, nvda, vo, c.nvda, c.want)
	}

	// Fields worded by their input type (Chromium's role descriptions) are
	// still text fields, with a text field's instructions; NVDA reads them
	// as any edit field.
	for _, f := range [][2]string{{"Mail", "email"}, {"Phone", "telephone"}, {"Site", "url"}} {
		nvda, vo, _ = browseStep(t, b, press("Tab"))
		check(f[1]+" field", nvda, vo, []string{f[0], "edit", "blank"}, []string{f[0], f[1], onPage(f[1]), fieldHint})
	}

	// A stepper (an ARIA spin button, and a number input: Chromium gives
	// VoiceOver both as AXIncrementor) and a splitter (a focusable
	// separator with a value) have the slider's kind of instructions, as
	// VO+Shift+ArrowDown interacts with them; VO+Shift+N reads them. NVDA
	// reads them as before.
	for _, c := range []struct {
		what     string
		hint     []string
		nvda, vo []string
	}{
		{"stepper", []string{onPage("stepper"), stepperHint}, []string{"Seats", "spin button", "2"}, []string{"Seats", "2", "stepper"}},
		{"number input", []string{onPage("stepper"), stepperHint}, []string{"Age", "spin button", "3"}, []string{"Age", "3", "stepper"}},
		{"splitter", []string{onPage("splitter"), splitterHint}, []string{"Panes", "separator", "50"}, []string{"Panes", "50", "splitter"}},
	} {
		nvda, vo, _ = browseStep(t, b, press("Tab"))
		check(c.what, nvda, vo, c.nvda, append(c.vo, c.hint...))
		nvda, vo, _ = browseStep(t, b, press("VO+Shift+N"))
		check(c.what+" VO+Shift+N", nvda, vo, []string{}, c.hint)
	}

	// A link with an accesskey (Chromium's AXAccessKey): "Access key
	// available: S" after its instructions, the key upper-cased. VO+Shift+N
	// reads it, hints off leaves it out, a key in the same batch drops it.
	// Focus speech (both readers) has the "Alt+s" Chromium gives as the key
	// shortcuts, as before; NVDA reads the link as before.
	accessHint := []string{onPage("link"), linkHint, "Access key available: S"}
	nvda, vo, _ = browseStep(t, b, press("Tab"))
	check("accesskey link", nvda, vo, []string{"Home", "link", "Alt plus s"}, append([]string{"link", "Home", "Alt plus s"}, accessHint...))
	nvda, vo, _ = browseStep(t, b, press("VO+Shift+N"))
	check("accesskey link VO+Shift+N", nvda, vo, []string{}, accessHint)
	nvda, vo, _ = browseStep(t, b, press("Shift+Tab"), press("Tab"))
	check("accesskey link, a key after", nvda, vo,
		[]string{"Panes", "separator", "50", "Home", "link", "Alt plus s"},
		append([]string{"Panes", "50", "splitter", "link", "Home", "Alt plus s"}, accessHint...))
	SetVoiceOverHints(b, false)
	nvda, vo, _ = browseStep(t, b, press("Shift+Tab"), action.Action{Type: action.TypeWait, Data: action.Wait{Milliseconds: 300}}, press("Tab"))
	check("accesskey link, hints off", nvda, vo,
		[]string{"Panes", "separator", "50", "Home", "link", "Alt plus s"},
		[]string{"Panes", "50", "splitter", "link", "Home", "Alt plus s"})
	SetVoiceOverHints(b, true)

	// A switch (Chromium's AXCheckBox with the subrole AXSwitch) has the
	// checkbox's instructions, "this checkbox" (Roselli; no source has
	// "this switch"); VO+Shift+N reads them. NVDA reads it
	// as before.
	switchHint := []string{onPage("switch"), checkboxHint}
	nvda, vo, _ = browseStep(t, b, press("Tab"))
	check("switch", nvda, vo, []string{"Wi-Fi", "switch", "off"}, append([]string{"Wi-Fi", "off", "switch"}, switchHint...))
	nvda, vo, _ = browseStep(t, b, press("VO+Shift+N"))
	check("switch VO+Shift+N", nvda, vo, []string{}, switchHint)

	// VO+Shift+N reads the hint again, VO+Shift+H the help tag; neither
	// reaches NVDA or the page.
	focusOn("save")
	if _, err := b.active.Evaluate(`() => { window.keys = []; }`); err != nil {
		t.Fatal(err)
	}
	nvda, vo, _ = browseStep(t, b, press("VO+Shift+N"))
	check("VO+Shift+N", nvda, vo, []string{}, []string{onPage("button"), buttonHint, "Saves the draft"})
	nvda, vo, _ = browseStep(t, b, press("VO+Shift+H"))
	check("VO+Shift+H", nvda, vo, []string{}, []string{"Saves the draft"})
	if keys, _ := b.active.Evaluate(`() => window.keys.length`); keys != 0 {
		t.Errorf("VoiceOver's keys reached the page: %v keydowns", keys)
	}
	focusOn("start")
	nvda, vo, results := browseStep(t, b, press("VO+Shift+H"))
	if len(nvda)+len(vo) > 0 || len(results) != 1 {
		t.Errorf("VO+Shift+H with no help tag: NVDA %q VoiceOver %q, results %q", nvda, vo, results)
	}

	// Hints off: none after a pause; VO+Shift+N still reads it.
	SetVoiceOverHints(b, false)
	nvda, vo, _ = browseStep(t, b, press("Tab"))
	check("hints off", nvda, vo, []string{"Save", "button", "Saves the draft"}, []string{"Save", "button"})
	_, vo, _ = browseStep(t, b, press("VO+Shift+N"))
	if want := []string{onPage("button"), buttonHint, "Saves the draft"}; !reflect.DeepEqual(vo, want) {
		t.Errorf("VO+Shift+N with hints off: VoiceOver %q, want %q", vo, want)
	}
	SetVoiceOverHints(b, true)

	// "When an item has a help tag": Do Nothing leaves the title out of the
	// hint, Speak Notification has a sound in its place; VO+Shift+N and
	// VO+Shift+H still read it, and NVDA's feed doesn't change.
	for _, c := range []struct {
		tags preset.VoiceOverHelpTags
		want []string
	}{
		{preset.VoiceOverHelpTagsDoNothing, []string{"Save", "button", onPage("button"), buttonHint}},
		{preset.VoiceOverHelpTagsSpeakNotification, []string{"Save", "button", onPage("button"), buttonHint, preset.VoiceOverHelpTagNotification}},
	} {
		SetVoiceOverHelpTags(b, c.tags)
		focusOn("start")
		nvda, vo, _ = browseStep(t, b, press("Tab"))
		check("help tags "+string(c.tags), nvda, vo, []string{"Save", "button", "Saves the draft"}, c.want)
		nvda, vo, _ = browseStep(t, b, press("VO+Shift+N"))
		check("VO+Shift+N, help tags "+string(c.tags), nvda, vo, []string{}, []string{onPage("button"), buttonHint, "Saves the draft"})
		nvda, vo, _ = browseStep(t, b, press("VO+Shift+H"))
		check("VO+Shift+H, help tags "+string(c.tags), nvda, vo, []string{}, []string{"Saves the draft"})
	}
	SetVoiceOverHelpTags(b, "")

	// "Speak instructions for using the item in the VoiceOver cursor" off:
	// the hint after a pause is the help tag alone, as "When an item has a
	// help tag" has it, without where the item is, its instructions (and
	// access key); an item with no help tag has none. VO+Shift+N and
	// VO+Shift+H still read the whole hint and the help tag; NVDA's feed
	// doesn't change.
	SetVoiceOverInstructions(b, false)
	for _, c := range []struct {
		tags preset.VoiceOverHelpTags
		want []string
	}{
		{"", []string{"Save", "button", "Saves the draft"}},
		{preset.VoiceOverHelpTagsSpeakHelp, []string{"Save", "button", "Saves the draft"}},
		{preset.VoiceOverHelpTagsSpeakNotification, []string{"Save", "button", preset.VoiceOverHelpTagNotification}},
		{preset.VoiceOverHelpTagsDoNothing, []string{"Save", "button"}},
	} {
		what := "instructions off, help tags " + string(c.tags)
		SetVoiceOverHelpTags(b, c.tags)
		focusOn("start")
		nvda, vo, _ = browseStep(t, b, press("Tab"))
		check(what, nvda, vo, []string{"Save", "button", "Saves the draft"}, c.want)
		nvda, vo, _ = browseStep(t, b, press("VO+Shift+N"))
		check("VO+Shift+N, "+what, nvda, vo, []string{}, []string{onPage("button"), buttonHint, "Saves the draft"})
		nvda, vo, _ = browseStep(t, b, press("VO+Shift+H"))
		check("VO+Shift+H, "+what, nvda, vo, []string{}, []string{"Saves the draft"})
		nvda, vo, _ = browseStep(t, b, press("Tab"))
		check("link, "+what, nvda, vo, []string{"First", "link"}, []string{"link", "First"})
	}
	// Hints off as well: nothing, the help tag spoken or not.
	SetVoiceOverHelpTags(b, preset.VoiceOverHelpTagsSpeakHelp)
	SetVoiceOverHints(b, false)
	focusOn("start")
	nvda, vo, _ = browseStep(t, b, press("Tab"))
	check("instructions and hints off", nvda, vo, []string{"Save", "button", "Saves the draft"}, []string{"Save", "button"})
	SetVoiceOverHints(b, true)
	SetVoiceOverInstructions(b, true)
	SetVoiceOverHelpTags(b, "")

	// VoiceOver, a separate program, is on whatever NVDA's mode: in browse
	// mode a focus change gets its hint (and help tag) as in focus mode.
	focusOn("start")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	if _, vo, _ := browseStep(t, b, press("Tab")); !reflect.DeepEqual(vo, []string{"Save", "button", onPage("button"), buttonHint, "Saves the draft"}) {
		t.Errorf("browse mode: VoiceOver %q, want the button, its hint and help tag", vo)
	}

	// aria-actions (Chromium's custom actions on macOS): "Actions
	// available" ends the tab's hint, as "When an item has custom actions"
	// has it; a tab without them has none. VO+Shift+N reads it whatever the
	// setting; NVDA's feed doesn't have it.
	c := openAnnouncing(t, pageServer(t, `<!doctype html><title>Tabs</title>
<p><button id="start">Start</button></p>
<div role="tablist">
<div role="tab" id="t" tabindex="0" aria-selected="true" aria-actions="close1">Inbox <button id="close1" tabindex="-1" aria-label="Close">x</button></div>
<div role="tab" id="u" tabindex="0" aria-selected="false">Sent</div>
</div>`), "/")
	tabHint := []string{onIn("tab", "tab group"), "To select this tab, press Control-Option-Space."}
	endsWith := func(what string, nvda, vo, tail []string) {
		t.Helper()
		if len(vo) < len(tail) || !reflect.DeepEqual(vo[len(vo)-len(tail):], tail) || slices.Contains(vo[:len(vo)-len(tail)], tabHint[0]) {
			t.Errorf("%s: VoiceOver %q, want it to end with %q", what, vo, tail)
		}
		if slices.Contains(nvda, preset.VoiceOverActionsAvailable) || slices.Contains(nvda, preset.VoiceOverActionsSound) {
			t.Errorf("%s: NVDA %q has VoiceOver's custom actions hint", what, nvda)
		}
	}
	focusTab := func() ([]string, []string) {
		t.Helper()
		if err := c.active.Focus("#start"); err != nil {
			t.Fatal(err)
		}
		browseStep(t, c)
		nvda, vo, _ := browseStep(t, c, press("Tab"))
		return nvda, vo
	}
	withActions := append(slices.Clone(tabHint), preset.VoiceOverActionsAvailable)
	nvda, vo = focusTab()
	endsWith("aria-actions tab", nvda, vo, withActions)
	nvda, vo, _ = browseStep(t, c, press("VO+Shift+N"))
	check("aria-actions tab VO+Shift+N", nvda, vo, []string{}, withActions)
	nvda, vo, _ = browseStep(t, c, press("Tab"))
	endsWith("tab without aria-actions", nvda, vo, tabHint)
	for _, s := range []struct {
		actions preset.VoiceOverCustomActions
		tail    []string
	}{
		{preset.VoiceOverCustomActionsSpeakActions, withActions},
		{preset.VoiceOverCustomActionsPlaySound, append(slices.Clone(tabHint), preset.VoiceOverActionsSound)},
		{preset.VoiceOverCustomActionsDoNothing, tabHint},
	} {
		SetVoiceOverCustomActions(c, s.actions)
		nvda, vo = focusTab()
		endsWith("custom actions "+string(s.actions), nvda, vo, s.tail)
		nvda, vo, _ = browseStep(t, c, press("VO+Shift+N"))
		check("VO+Shift+N, custom actions "+string(s.actions), nvda, vo, []string{}, withActions)
	}
	SetVoiceOverCustomActions(c, "")
	// Instructions off: it stays, as its own setting has it.
	SetVoiceOverInstructions(c, false)
	nvda, vo = focusTab()
	endsWith("instructions off", nvda, vo, []string{preset.VoiceOverActionsAvailable})
	SetVoiceOverInstructions(c, true)
	// Hints off: none.
	SetVoiceOverHints(c, false)
	nvda, vo = focusTab()
	if slices.Contains(vo, preset.VoiceOverActionsAvailable) || slices.Contains(vo, tabHint[0]) {
		t.Errorf("hints off: VoiceOver %q, want no hint", vo)
	}
	SetVoiceOverHints(c, true)

	// "When an item has more content": Speak Custom Content (the default)
	// says the aria-describedby description with the button, Play Sound
	// plays "(sound: more content)" in its place ("Mute sound effects"
	// silences it), Do Nothing leaves it out; in focus speech, VO+Fn+F3 /
	// F4 and the VoiceOver cursor alike. VO+Command+Slash reads it whatever
	// the setting, the fieldset's help tag is unchanged, and NVDA's feeds
	// are the same under all of them.
	d := openAnnouncing(t, pageServer(t, `<!doctype html><title>More content</title>
<p><button id="start">Start</button></p>
<button aria-describedby="d">Save</button><p id="d">Saves a draft</p>
<fieldset tabindex="0" aria-describedby="sh"><legend>Ship</legend></fieldset><p id="sh">Where to send it</p>`), "/")
	type feeds struct{ nvda, vo []string }
	var nvdaFeeds [][]string
	run := func(what string, steps ...action.Action) feeds {
		t.Helper()
		nvda, vo, _ := browseStep(t, d, steps...)
		nvdaFeeds = append(nvdaFeeds, nvda)
		return feeds{nvda, vo}
	}
	var defaultNVDA [][]string
	for _, s := range []struct {
		more preset.VoiceOverMoreContent
		said []string
	}{
		{"", []string{"Saves a draft"}},
		{preset.VoiceOverMoreContentSpeakCustomContent, []string{"Saves a draft"}},
		{preset.VoiceOverMoreContentPlaySound, []string{preset.VoiceOverMoreContentSound}},
		{preset.VoiceOverMoreContentDoNothing, nil},
	} {
		what := "more content " + string(s.more)
		SetVoiceOverMoreContent(d, s.more)
		nvdaFeeds = nil
		if err := d.active.Focus("#start"); err != nil {
			t.Fatal(err)
		}
		browseStep(t, d)
		item := append([]string{"Save", "button"}, s.said...)
		f := run(what, press("Tab"))
		check(what, f.nvda, f.vo, []string{"Save", "button", "Saves a draft"}, append(slices.Clone(item), onPage("button"), buttonHint))
		f = run(what, press("VO+Command+Slash"))
		check("VO+Command+Slash, "+what, f.nvda, f.vo, []string{}, []string{preset.VoiceOverCustomContentLabel, "Saves a draft"})
		f = run(what, press("VO+Fn+F4"))
		check("VO+Fn+F4, "+what, f.nvda, f.vo, []string{}, item)
		f = run(what, press("VO+Fn+F3"))
		check("VO+Fn+F3, "+what, f.nvda, f.vo, []string{}, item)
		// The VoiceOver cursor onto it, from the item before.
		run(what, press("VO+ArrowLeft"))
		f = run(what, press("VO+ArrowRight"))
		if len(f.vo) < len(item) || !reflect.DeepEqual(f.vo[:len(item)], item) {
			t.Errorf("VO+ArrowRight, %s: VoiceOver %q, want it to start with %q", what, f.vo, item)
		}
		if s.more != preset.VoiceOverMoreContentSpeakCustomContent && s.more != "" && slices.Contains(f.vo, "Saves a draft") {
			t.Errorf("VO+ArrowRight, %s: VoiceOver %q says the description", what, f.vo)
		}
		// The fieldset's description is its help tag, said in the hint.
		if err := d.active.Focus("#start"); err != nil {
			t.Fatal(err)
		}
		browseStep(t, d)
		f = run(what, press("Tab"), press("Tab"))
		check("fieldset, "+what, f.nvda, f.vo,
			[]string{"Save", "button", "Saves a draft", "Ship", "grouping", "Where to send it"},
			append(slices.Clone(item), "Ship", "group", onPage("group"), "Where to send it"))
		if s.more == "" {
			defaultNVDA = nvdaFeeds
		} else if !reflect.DeepEqual(nvdaFeeds, defaultNVDA) {
			t.Errorf("%s: NVDA's feeds %q, want %q as by default", what, nvdaFeeds, defaultNVDA)
		}
	}
	// "Mute sound effects" silences the sound.
	SetVoiceOverMoreContent(d, preset.VoiceOverMoreContentPlaySound)
	SetVoiceOverMuteSounds(d, true)
	if err := d.active.Focus("#start"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, d)
	f := run("muted", press("Tab"))
	check("more content play sound, sounds muted", f.nvda, f.vo, []string{"Save", "button", "Saves a draft"}, []string{"Save", "button", onPage("button"), buttonHint})
	SetVoiceOverMuteSounds(d, false)
	SetVoiceOverMoreContent(d, "")
}

// VO+Shift+N and VO+Shift+H read the item in VoiceOver's cursor, which moves
// onto items focus doesn't follow; the cursor landing on one without moving
// focus notes its hint, as a focus change does.
func TestE2EVoiceOverCursorHints(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Cursor hints</title>
<p><a href="#x" id="home">Home</a></p>
<h2>Section</h2>
<div role="button">Fake button</div>
<ul><li>Apples</li><li>Pears</li></ul>
<p><input type="radio" name="size" id="small" aria-label="Small"></p>
<p>End</p>
<div role="button" title="Opens help">Help</div>
<div role="spinbutton" tabindex="0" aria-label="Seats" aria-valuenow="2"></div>
<div role="separator" tabindex="0" aria-label="Panes" aria-valuenow="50"></div>
<p><a href="#y" accesskey="k">Keyed</a></p>
<div role="button" tabindex="0" aria-actions="del">Message</div>
<button id="del" onclick="window.deleted = true">Delete</button>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	if err := b.active.Focus("#home"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"VO+Shift+N", []string{onPage("link"), linkHint}},
		{"VO+ArrowRight", []string{"Section", "heading level 2", onPage("heading level 2")}},
		{"VO+Shift+N", []string{onPage("heading level 2")}},
		{"VO+Shift+H", []string{}},
		{"VO+ArrowRight", []string{"Fake button", "button", onPage("button"), buttonHint}},
		{"VO+Shift+N", []string{onPage("button"), buttonHint}},
		{"VO+ArrowRight", []string{"list", "2 items", onPage("list"), listHint}},
		{"VO+Shift+N", []string{onPage("list"), listHint}},
		{"VO+ArrowRight", []string{"bullet", "Apples", "1 of 2"}},
		{"VO+Shift+N", []string{}},
		{"VO+ArrowRight", []string{"bullet", "Pears", "2 of 2"}},
		{"VO+ArrowRight", []string{"Small", "unselected", "radio button", "1 of 1", onPage("radio button, 1 of 1"), radioHint}},
		{"VO+Shift+N", []string{onPage("radio button, 1 of 1"), radioHint}},
	} {
		if _, vo, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(vo, s.want) {
			t.Errorf("%s: VoiceOver %q, want %q", s.key, vo, s.want)
		}
	}
	// The cursor landing on an item with a help tag: "When an item has a
	// help tag" set to Do Nothing leaves it out of the hint; VO+Shift+N
	// still reads it.
	SetVoiceOverHelpTags(b, preset.VoiceOverHelpTagsDoNothing)
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"VO+ArrowRight", []string{"End"}},
		{"VO+ArrowRight", []string{"Help", "button", onPage("button"), buttonHint}},
		{"VO+Shift+N", []string{onPage("button"), buttonHint, "Opens help"}},
		{"VO+Shift+H", []string{"Opens help"}},
		// A stepper and a splitter the cursor lands on: their instructions.
		{"VO+ArrowRight", []string{"Seats", "2", "stepper", onPage("stepper"), stepperHint}},
		{"VO+Shift+N", []string{onPage("stepper"), stepperHint}},
		{"VO+ArrowRight", []string{"Panes", "50", "splitter", onPage("splitter"), splitterHint}},
		{"VO+Shift+N", []string{onPage("splitter"), splitterHint}},
		// A link with an accesskey the cursor lands on: "Access key
		// available: K" after its instructions.
		{"VO+ArrowRight", []string{"Keyed", "link", "Alt plus k", onPage("link"), linkHint, "Access key available: K"}},
		{"VO+Shift+N", []string{onPage("link"), linkHint, "Access key available: K"}},
	} {
		if _, vo, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(vo, s.want) {
			t.Errorf("help tags do nothing, %s: VoiceOver %q, want %q", s.key, vo, s.want)
		}
	}
	// Instructions off: the cursor landing on an item has the help tag
	// alone after the pause, as "When an item has a help tag" has it; no
	// location, instructions or access key. VO+Shift+N and VO+Shift+H still
	// read them.
	SetVoiceOverInstructions(b, false)
	for _, c := range []struct {
		tags preset.VoiceOverHelpTags
		help []string // the help button's hint
	}{
		{preset.VoiceOverHelpTagsSpeakHelp, []string{"Opens help"}},
		{preset.VoiceOverHelpTagsSpeakNotification, []string{preset.VoiceOverHelpTagNotification}},
		{preset.VoiceOverHelpTagsDoNothing, nil},
	} {
		SetVoiceOverHelpTags(b, c.tags)
		for _, s := range []struct {
			key  string
			want []string
		}{
			{"VO+ArrowLeft", []string{"Panes", "50", "splitter"}},
			{"VO+ArrowLeft", []string{"Seats", "2", "stepper"}},
			{"VO+ArrowLeft", append([]string{"Help", "button"}, c.help...)},
			{"VO+Shift+N", []string{onPage("button"), buttonHint, "Opens help"}},
			{"VO+Shift+H", []string{"Opens help"}},
			{"VO+ArrowRight", []string{"Seats", "2", "stepper"}},
			{"VO+ArrowRight", []string{"Panes", "50", "splitter"}},
			{"VO+ArrowRight", []string{"Keyed", "link", "Alt plus k"}},
			{"VO+Shift+N", []string{onPage("link"), linkHint, "Access key available: K"}},
		} {
			if _, vo, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(vo, s.want) {
				t.Errorf("instructions off, help tags %q, %s: VoiceOver %q, want %q", c.tags, s.key, vo, s.want)
			}
		}
	}
	// aria-actions on an item the cursor lands on: "Actions available"
	// after its instructions, as "When an item has custom actions" has it
	// (Do Nothing leaves it out); VO+Shift+N reads it either way, and the
	// Actions menu lists the target, which Return focuses and clicks, the
	// cursor following focus.
	SetVoiceOverInstructions(b, true)
	SetVoiceOverHelpTags(b, "")
	msgHint := []string{onPage("button"), buttonHint, preset.VoiceOverActionsAvailable}
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"VO+ArrowRight", append([]string{"Message", "button"}, msgHint...)},
		{"VO+Shift+N", msgHint},
		{"VO+Command+Space", []string{"Actions", "Press"}},
		{"ArrowDown", []string{"Delete"}},
		{"Enter", []string{"Delete", "button", onPage("button"), buttonHint}}, // focus moves to the target, the cursor follows
		{"VO+Shift+N", []string{onPage("button"), buttonHint}},
	} {
		if _, vo, _ := browseStep(t, b, press(s.key)); !reflect.DeepEqual(vo, s.want) {
			t.Errorf("aria-actions, %s: VoiceOver %q, want %q", s.key, vo, s.want)
		}
	}
	if v, _ := b.active.Evaluate(`() => window.deleted === true`); v != true {
		t.Errorf("the Actions menu's Delete didn't click the target")
	}
	SetVoiceOverCustomActions(b, preset.VoiceOverCustomActionsDoNothing)
	if _, vo, _ := browseStep(t, b, press("VO+ArrowLeft")); !reflect.DeepEqual(vo, []string{"Message", "button", onPage("button"), buttonHint}) {
		t.Errorf("custom actions do nothing, VO+ArrowLeft: VoiceOver %q", vo)
	}
	if _, vo, _ := browseStep(t, b, press("VO+Shift+N")); !reflect.DeepEqual(vo, msgHint) {
		t.Errorf("custom actions do nothing, VO+Shift+N: VoiceOver %q, want %q", vo, msgHint)
	}
	SetVoiceOverCustomActions(b, "")
}

const describedByRelationPage = `<!doctype html><title>Described by</title>
<p><button id="start">Start</button></p>
<p><a href="#x" aria-describedby="newwin">Docs</a><img id="newwin" alt="opens in a new window" src="data:image/gif;base64,R0lGODlhAQABAAAAACw="></p>
<p><button id="reflected">Send</button><span id="rd">Sends the form</span></p>
<p><button aria-describedby="empty" title="Saves the draft">Save</button><span id="empty"></span></p>
<script>document.getElementById('reflected').ariaDescribedByElements = [document.getElementById('rd')];</script>`

// A description from aria-describedby targets whose text Chromium computes
// (an <img>'s alt) or that are set by element reflection
// (ariaDescribedByElements) is from the related element, which Chromium on
// macOS gives VoiceOver as the description, spoken with the element, not as
// the help tag. A target with no text gives an empty description, the
// title left out (Blink takes no other source). NVDA reads them as before.
func TestE2EVoiceOverDescribedByRelation(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, describedByRelationPage), "/")
	if err := b.active.Focus("#start"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	for _, c := range []struct {
		what     string
		nvda, vo []string
	}{
		{"an <img alt> target", []string{"Docs", "link", "opens in a new window"},
			[]string{"link", "Docs", "opens in a new window", onPage("link"), linkHint}},
		{"ariaDescribedByElements", []string{"Send", "button", "Sends the form"},
			[]string{"Send", "button", "Sends the form", onPage("button"), buttonHint}},
		{"an empty target and a title", []string{"Save", "button"},
			[]string{"Save", "button", onPage("button"), buttonHint}},
	} {
		nvda, vo, _ := browseStep(t, b, press("Tab"))
		if !reflect.DeepEqual(nvda, c.nvda) || !reflect.DeepEqual(vo, c.vo) {
			t.Errorf("%s: NVDA %q VoiceOver %q, want NVDA %q VoiceOver %q", c.what, nvda, vo, c.nvda, c.vo)
		}
	}
}
