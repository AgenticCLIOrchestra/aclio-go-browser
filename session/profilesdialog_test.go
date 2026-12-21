package session

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// profilesTestBrowser is a browser whose NVDA has a Say all profile
// (symbol level all, triggered by say all) and a chrome profile (links not
// reported, triggered by Chrome), with no page.
func profilesTestBrowser(t *testing.T) (*Browser, *announcer) {
	t.Helper()
	b := &Browser{}
	a := &announcer{nvda: nvdaOf(b)}
	b.announcer = a
	a.last = &preset.FocusedElement{} // focus mode with an announced element: closing needs no page
	s := preset.NVDADefaults()
	sayAll := preset.NVDAProfile{Name: "Say all", Override: []string{"SymbolLevel"}, Triggers: []preset.NVDAProfileTrigger{preset.NVDATriggerSayAll}}
	sayAll.Settings.SymbolLevel = preset.NVDASymbolAll
	web := preset.NVDAProfile{Name: "chrome", Override: []string{"ReportLinks"}, Triggers: []preset.NVDAProfileTrigger{preset.NVDATriggerChrome}}
	s.Profiles = []preset.NVDAProfile{sayAll, web}
	p := preset.Blind()
	p.NVDASettings = &s
	if err := preset.Validate(p); err != nil {
		t.Fatal(err)
	}
	SetNVDASettings(b, &s)
	return b, a
}

// profileScript runs one of globalCommands' profile scripts and returns
// what NVDA said.
func profileScript(t *testing.T, a *announcer, script string) []string {
	t.Helper()
	from := len(a.said)
	if _, err := runGlobalReport(a, a.nvda, script, action.NVDAModeBrowse, 0); err != nil {
		t.Fatal(err)
	}
	return preset.NVDASaid(a.said[from:])
}

// Configuration profiles stack as config.conf has them: Chrome's trigger
// is entered at start, Say all's while say all reads, on top; a setting
// changed goes to the profile being edited (profiles[-1]); disabling the
// triggers takes the triggered profiles off, enabling them enters Chrome's
// again; NVDA+Control+C saves the normal configuration and the profiles,
// NVDA+Control+R empties the stack and drops the profiles' unsaved changes.
// The base-only sections (General's) stay the normal configuration's.
func TestConfigProfilesStack(t *testing.T) {
	b, a := profilesTestBrowser(t)
	st := b.nvda
	want := func(what string, links bool, level preset.NVDASymbolLevel, active string) {
		t.Helper()
		s := NVDASettings(b)
		if s.ReportLinks != links || s.SymbolLevel != level {
			t.Errorf("%s: report links %v, symbol level %q; want %v, %q", what, s.ReportLinks, s.SymbolLevel, links, level)
		}
		msg := "normal configuration profile active"
		if active != "" {
			msg = active + " configuration profile active"
		}
		if got := profileScript(t, a, "reportActiveConfigurationProfile"); !reflect.DeepEqual(got, []string{msg}) {
			t.Errorf("%s: reportActiveConfigurationProfile said %q, want %q", what, got, msg)
		}
	}
	want("start (Chrome's trigger)", false, preset.NVDASymbolSome, "chrome")
	exit := sayAllProfile(st)
	want("say all", false, preset.NVDASymbolAll, "Say all")
	exit()
	want("say all over", false, preset.NVDASymbolSome, "chrome")
	if got := savedConfig(st).settings; !got.ReportLinks || got.Profiles != nil {
		t.Errorf("saved configuration: report links %v, profiles %v; want the normal configuration's", got.ReportLinks, got.Profiles)
	}

	// A setting changed (NVDA+P) goes to chrome, the profile edited; a
	// base-only one (General's Show exit options) to the normal
	// configuration.
	st.settings.SymbolLevel = preset.NVDASymbolMost
	preset.SetNVDAInert(&st.settings, preset.NVDAAskToExit, 0)
	if got := profileScript(t, a, "toggleConfigProfileTriggers"); !reflect.DeepEqual(got, []string{"Configuration profile triggers disabled"}) {
		t.Errorf("toggleConfigProfileTriggers said %q", got)
	}
	want("triggers disabled", true, preset.NVDASymbolSome, "")
	if preset.NVDAInertOf(NVDASettings(b), preset.NVDAAskToExit) != 0 {
		t.Error("triggers disabled: askToExit went back with chrome's profile")
	}
	// Say all's trigger does nothing with triggers disabled.
	exit = sayAllProfile(st)
	want("say all, triggers disabled", true, preset.NVDASymbolSome, "")
	exit()
	if got := profileScript(t, a, "toggleConfigProfileTriggers"); !reflect.DeepEqual(got, []string{"Configuration profile triggers enabled"}) {
		t.Errorf("toggleConfigProfileTriggers said %q", got)
	}
	want("triggers enabled", false, preset.NVDASymbolMost, "chrome")
	if web := profileNamed(st, "chrome"); !slices.Contains(web.cur.keys, "SymbolLevel") || slices.Contains(web.cur.keys, string(preset.NVDAAskToExit)) {
		t.Errorf("chrome's profile has %q", web.cur.keys)
	}

	// NVDA+Control+C: nvda.ini has the normal configuration, the profiles
	// their changes.
	configKey(a, st, gestureID(parseKey("NVDA+control+c")), 0)
	if got := savedConfig(st).settings; got.SymbolLevel != preset.NVDASymbolSome || !got.ReportLinks || preset.NVDAInertOf(got, preset.NVDAAskToExit) != 0 {
		t.Errorf("saved: symbol level %q, report links %v, askToExit %d", got.SymbolLevel, got.ReportLinks, preset.NVDAInertOf(got, preset.NVDAAskToExit))
	}
	// NVDA+Control+R: no profile active until Chrome's trigger enters again
	// (focus coming back from one of NVDA's windows); chrome's unsaved
	// change (report tables) dropped.
	st.settings.ReportTables = false
	configKey(a, st, gestureID(parseKey("NVDA+control+r")), 0)
	want("reverted", true, preset.NVDASymbolSome, "")
	returnToChrome(st)
	want("back in Chrome", false, preset.NVDASymbolMost, "chrome")
	if !NVDASettings(b).ReportTables {
		t.Error("back in Chrome: chrome's unsaved report tables kept")
	}

	// Factory defaults: nvda.ini's, the profiles' files kept.
	configKey(a, st, gestureID(parseKey("NVDA+control+r")), 2)
	want("factory defaults", true, preset.NVDASymbolSome, "")
	if len(st.profiles.list) != 2 {
		t.Errorf("factory defaults: %d profiles, want 2", len(st.profiles.list))
	}
}

// NVDA's Configuration Profiles dialog: its list reads as getProfileDisplay
// makes it, Manual activate activates the selected profile by hand and
// closes it, New (NewProfileDialog) refuses an empty name and one a profile
// has, Rename and Delete change the list, Triggers... gives a trigger
// another profile, and the check box disables the triggers as it closes.
func TestProfilesDialog(t *testing.T) {
	b, a := profilesTestBrowser(t)
	st := b.nvda
	step := func(k string, want ...string) string {
		t.Helper()
		from := len(a.said)
		result := settingsPanelKeyPressed(a, &vbuf{}, parseKey(k))
		if got := preset.NVDASaid(a.said[from:]); want != nil && !reflect.DeepEqual(got, want) {
			t.Errorf("%s: NVDA said %q, want %q", k, got, want)
		}
		return result
	}
	open := func(want ...string) {
		t.Helper()
		from := len(a.said)
		openProfilesDialog(a)
		if got := preset.NVDASaid(a.said[from:]); !reflect.DeepEqual(got, want) {
			t.Errorf("open: NVDA said %q, want %q", got, want)
		}
	}
	open("Configuration Profiles", "dialog", "list", "chrome (editing, triggered)")
	if got := settingsWindow(nil, st.settingsPanel).title; got != "Configuration Profiles" {
		t.Errorf("title %q", got)
	}
	step("Home", "(normal configuration)")
	// Manual activate is disabled on the normal configuration, and so are
	// Rename and Delete: Tab passes them.
	step("Tab", "New", "button", "Alt plus N")
	step("Shift+Tab", "list", "(normal configuration)")
	// The list's context menu (onContextMenu) on the normal configuration:
	// New and Triggers... alone. Escape closes it, nothing changed.
	if got := step("Applications", "context", "menu"); !strings.Contains(got, "(Down arrow moves to its items: New, Triggers...;") || st.settingsPanel.menu == nil {
		t.Errorf("the normal configuration's context menu: %q", got)
	}
	step("ArrowDown", "New", "N")
	// The navigator follows focus into the menu: NVDA+Numpad5 reads the
	// highlighted item, Numpad6 the next, Numpad8 the menu, and
	// NVDA+NumpadEnter presses Enter on the item.
	nav := func(cmd reviewCommand, want ...string) string {
		t.Helper()
		from := len(a.said)
		_, press, err := windowReviewKey(a, st, popupMenuTree(a, st.settingsPanel, "profiles"), cmd, 0)
		if err != nil {
			t.Fatal(err)
		}
		if got := preset.NVDASaid(a.said[from:]); want != nil && !reflect.DeepEqual(got, want) {
			t.Errorf("navigator %v: NVDA said %q, want %q", cmd, got, want)
		}
		return press
	}
	nav(navCurrent, "New", "menu item", "focused", "N")
	nav(navNext, "Triggers dot dot dot", "T")
	nav(navParent, "context", "menu")
	nav(navFirstChild, "New", "N")
	if press := nav(reviewActivate); press != "Enter" {
		t.Errorf("NVDA+NumpadEnter in the menu pressed %q, want Enter", press)
	}
	step("ArrowDown", "Triggers dot dot dot", "T")
	step("ArrowDown", "New", "N") // wrapping
	if got := step("Escape", "Configuration Profiles", "dialog", "list", "(normal configuration)"); !strings.Contains(got, "without choosing") || st.settingsPanel.menu != nil {
		t.Errorf("Escape in the context menu: %q", got)
	}
	if got := step("Enter"); !strings.Contains(got, "disabled") {
		t.Errorf("Enter on the normal configuration: %q", got)
	}
	step("End", "Say all")
	step("ArrowDown")
	step("Tab", "Manual activate", "button")
	step("Tab", "New", "button", "Alt plus N")
	step("Tab", "Rename", "button", "Alt plus R")
	step("Tab", "Delete", "button", "Alt plus D")
	step("Tab", "Triggers dot dot dot", "button", "Alt plus T")
	step("Tab", "Temporarily disable all triggers", "check box", "not checked", "Alt plus I")
	step("Tab", "Close", "button")
	step("Tab", "list", "Say all")
	// On a profile, it adds Manual activate, Rename and Delete.
	if got := step("Applications", "context", "menu"); !strings.Contains(got, "New, Triggers..., Manual activate, Rename, Delete") {
		t.Errorf("a profile's context menu: %q", got)
	}
	step("Escape", "Configuration Profiles", "dialog", "list", "Say all")
	// Enter is the default button, Manual activate: Say all on top, by
	// hand, Chrome's under it.
	if got := step("Enter"); !strings.Contains(got, "activated the Say all profile by hand") || st.settingsPanel != nil {
		t.Errorf("Manual activate: %q", got)
	}
	if got := profileScript(t, a, "reportActiveConfigurationProfile"); !reflect.DeepEqual(got, []string{"Say all configuration profile active"}) {
		t.Errorf("after Manual activate: %q", got)
	}
	if s := NVDASettings(b); s.SymbolLevel != preset.NVDASymbolAll || s.ReportLinks {
		t.Errorf("after Manual activate: symbol level %q, report links %v", s.SymbolLevel, s.ReportLinks)
	}
	// The settings dialog's title names the profile edited.
	if got := settingsDialogTitle(nil, &settingsPanel{kind: panelSpeech, nvda: st}); got != "NVDA Settings: Speech (Say all)" {
		t.Errorf("settings dialog title %q", got)
	}
	if got := settingsDialogTitle(nil, &settingsPanel{kind: panelGeneral, nvda: st}); got != "NVDA Settings: General (normal configuration)" {
		t.Errorf("settings dialog title %q", got)
	}
	// Say all's symbol level, all, is NVDA's now: the dialog is read with
	// it.
	open("Configuration Profiles", "dialog", "list", "Say all left paren(editing comma, manual right paren)")
	step("ArrowUp", "chrome left paren(triggered right paren)")
	step("ArrowDown", "Say all left paren(editing comma, manual right paren)")
	// On a profile activated by hand, the context menu says Manual
	// deactivate (isProfileManual), which deactivates it as the button does.
	if got := step("Applications", "context", "menu"); !strings.Contains(got, "New, Triggers..., Manual deactivate, Rename, Delete") {
		t.Errorf("a manual profile's context menu: %q", got)
	}
	step("End", "Delete", "D")
	step("ArrowUp", "Rename", "R")
	step("ArrowUp", "Manual deactivate")
	if got := step("Enter"); !strings.Contains(got, "deactivated the Say all profile") || editedProfileName(st) != "chrome" {
		t.Errorf("Manual deactivate: %q, edited %q", got, editedProfileName(st))
	}
	open("Configuration Profiles", "dialog", "list", "chrome (editing, triggered)")
	// The context menu's New opens the New Profile dialog.
	step("Shift+F10", "context", "menu")
	step("n", "New Profile", "dialog", "Profile name:", "edit", "blank")
	step("Escape", "Configuration Profiles", "dialog", "list", "chrome (editing, triggered)")

	// New: an empty name, then one a profile has (ignoring case).
	step("Alt+n", "New Profile", "dialog", "Profile name:", "edit", "blank")
	step("Tab", "Use this profile for:", "grouping", "Manual activation", "radio button", "checked", "1 of 3")
	step("Enter", "Error", "dialog", "You must choose a name for this profile.", "OK", "button")
	step("Enter", "New Profile", "dialog", "Profile name:", "edit", "blank")
	for _, k := range []string{"S", "a", "y", "Space", "A", "L", "L"} {
		step(k)
	}
	step("Enter", "Error", "dialog", "That profile already exists. Please choose a different name.", "OK", "button")
	step("Enter", "New Profile", "dialog", "Profile name:", "edit", "Say ALL")
	step("Escape", "Configuration Profiles", "dialog", "New", "button", "Alt plus N")
	// The current application's trigger fills the name: chrome's is
	// taken, so NVDA asks first.
	step("Alt+n", "New Profile", "dialog", "Profile name:", "edit", "blank")
	step("Tab")
	step("ArrowDown", "Current application (chrome)", "radio button", "checked", "2 of 3")
	if got := st.settingsPanel.texts[profNewName]; got != "chrome" {
		t.Errorf("name filled for the current application: %q", got)
	}
	step("ArrowDown", "Say all", "radio button", "checked", "3 of 3")
	step("ArrowUp")
	step("Shift+Tab", "Profile name:", "edit", "selected chrome")
	for _, k := range []string{"G", "m", "a", "i", "l"} {
		step(k)
	}
	step("Enter", "Warning", "dialog", "This trigger is already associated with another profile. If you continue, it will be removed from that profile and associated with this one. Are you sure you want to continue?", "Yes", "button")
	if got := step("y"); !strings.Contains(got, "created the Gmail profile") || st.settingsPanel != nil {
		t.Errorf("Yes: %q", got)
	}
	if got := st.profiles.triggers[preset.NVDATriggerChrome]; got != "Gmail" {
		t.Errorf("Chrome's trigger is %q's", got)
	}
	// Back in Chrome, its trigger enters Gmail instead of chrome.
	if got := editedProfileName(st); got != "Gmail" || len(st.profiles.stack) != 1 {
		t.Errorf("stack: edited %q, %d profiles", got, len(st.profiles.stack))
	}

	// Rename (F2): its name selected; Delete asks, Cancel the default.
	open("Configuration Profiles", "dialog", "list", "Gmail (editing, triggered)")
	step("Home")
	step("ArrowDown", "chrome")
	step("F2", "Rename Profile", "dialog", "New name:", "edit", "selected chrome")
	for _, k := range []string{"w", "e", "b"} {
		step(k)
	}
	step("Enter", "Configuration Profiles", "dialog", "list", "web")
	if profileNamed(st, "web") == nil {
		t.Error("chrome wasn't renamed web")
	}
	step("Delete", "Confirm Deletion", "dialog", "The profile web will be permanently deleted. This action cannot be undone.", "Cancel", "button")
	step("Escape", "Configuration Profiles", "dialog", "list", "web")
	// The list's context menu's Delete is the Delete button.
	step("Applications", "context", "menu")
	step("d", "Confirm Deletion", "dialog", "The profile web will be permanently deleted. This action cannot be undone.", "Cancel", "button")
	step("Tab", "OK", "button")
	step("Enter", "Configuration Profiles", "dialog", "list", "(normal configuration)")
	if profileNamed(st, "web") != nil || len(st.profiles.list) != 2 {
		t.Errorf("web wasn't deleted: %d profiles", len(st.profiles.list))
	}
	// The context menu's Triggers... opens the Profile Triggers dialog,
	// whose list has no context menu.
	step("Applications", "context", "menu")
	step("t", "Profile Triggers", "dialog", "Triggers", "list", "Current application (chrome)")
	if got := step("Applications", []string{}...); !strings.Contains(got, "no context menu") || st.settingsPanel.menu != nil {
		t.Errorf("Applications in the Triggers list: %q", got)
	}
	step("Escape", "Configuration Profiles", "dialog", "list", "(normal configuration)")

	// Triggers...: Say all's trigger given to Gmail.
	step("Alt+t", "Profile Triggers", "dialog", "Triggers", "list", "Current application (chrome)")
	step("ArrowDown", "Say all")
	step("Tab", "Profile", "combo box", "Say all", "collapsed")
	step("ArrowUp", "Gmail")
	step("Tab", "Close", "button")
	step("Enter", "Configuration Profiles", "dialog", "Triggers dot dot dot", "button", "Alt plus T")
	if got := st.profiles.triggers[preset.NVDATriggerSayAll]; got != "Gmail" {
		t.Errorf("Say all's trigger is %q's", got)
	}
	// The check box disables the triggers as the dialog closes: Gmail,
	// triggered, goes.
	step("Alt+i", "Temporarily disable all triggers", "check box", "checked", "Alt plus I")
	step("Escape")
	if !st.profiles.disabled || len(st.profiles.stack) != 0 || editedProfileName(st) != "" {
		t.Errorf("after Close: disabled %v, %d profiles, edited %q", st.profiles.disabled, len(st.profiles.stack), editedProfileName(st))
	}

	// Alt+F4 (WM_CLOSE) closes each of its dialogs as Escape does
	// (wxDialog's close handler: Cancel, or Close where that is the escape
	// button; a message box's fallback action): New Profile, Profile
	// Triggers, Confirm Deletion and Rename Profile, back in the dialog,
	// nothing changed, then the dialog itself.
	openProfilesDialog(a)
	step("Alt+n", "New Profile", "dialog", "Profile name:", "edit", "blank")
	step("x")
	step("Alt+F4", "Configuration Profiles", "dialog", "New", "button", "Alt plus N")
	step("Alt+t", "Profile Triggers", "dialog", "Triggers", "list", "Current application (chrome)")
	step("ArrowDown", "Say all")
	step("Tab", "Profile", "combo box", "Gmail", "collapsed")
	step("ArrowDown")
	step("Alt+F4", "Configuration Profiles", "dialog", "Triggers dot dot dot", "button", "Alt plus T")
	// The Triggers dialog's escape button is Close (EscapeId = wx.ID_CLOSE),
	// which keeps the change, as Escape does.
	if got := st.profiles.triggers[preset.NVDATriggerSayAll]; got != "Say all" {
		t.Errorf("Alt+F4 in Profile Triggers: Say all's trigger is %q's, want Say all's (Close)", got)
	}
	if got := step("Alt+F4"); st.settingsPanel != nil || !strings.Contains(got, "closed") {
		t.Fatalf("Alt+F4 in the Configuration Profiles dialog: %q", got)
	}
	openProfilesDialog(a)
	step("Home")
	step("ArrowDown", "Gmail")
	step("Delete", "Confirm Deletion", "dialog", "The profile Gmail will be permanently deleted. This action cannot be undone.", "Cancel", "button")
	step("Alt+F4", "Configuration Profiles", "dialog", "list", "Gmail")
	step("F2", "Rename Profile", "dialog", "New name:", "edit", "selected Gmail")
	step("z")
	step("Alt+F4", "Configuration Profiles", "dialog", "list", "Gmail")
	if profileNamed(st, "Gmail") == nil || len(st.profiles.list) != 2 {
		t.Errorf("Alt+F4 in Confirm Deletion or Rename Profile changed the profiles: %d", len(st.profiles.list))
	}
	step("Alt+F4")
	if st.settingsPanel != nil {
		t.Error("Alt+F4 left the Configuration Profiles dialog open")
	}
}

// The synthesizer and its settings are a profile's, as the rest of the
// speech section is (speech isn't one of BASE_ONLY_SECTIONS): the synth
// settings ring's keys, the Speech panel and the Select Synthesizer dialog
// write into the profile being edited, where the value differs; activating
// and deactivating a profile, by hand or by a trigger, switches to its
// synthesizer and voice (handlePostConfigProfileSwitch), so the voice
// dictionary and No speech's silence follow. NVDA+Control+C saves them per
// profile, NVDA+Control+R drops a profile's unsaved ones.
func TestConfigProfilesSynth(t *testing.T) {
	b, a := profilesTestBrowser(t)
	st := b.nvda
	david, mark := ringVoices[0], ringVoices[1]
	st.settings.VoiceDictionaries = map[string][]preset.NVDASpeechDictEntry{mark: {{Pattern: "hello", Replacement: "howdy", Type: preset.NVDADictWord}}}
	ring := func(k string) {
		t.Helper()
		if _, ok := synthRingKey(a, gestureID(parseKey(k))); !ok {
			t.Fatalf("%s isn't the ring's", k)
		}
	}
	heard := func(what, voice, text string) {
		t.Helper()
		if got := ringVoice(st); got != voice {
			t.Errorf("%s: voice %q, want %q", what, got, voice)
		}
		got := "hello world"
		if f := nvdaUserDicts(st); f != nil {
			got = f(got)
		}
		if got != text {
			t.Errorf("%s: %q spoken as %q, want %q", what, "hello world", got, text)
		}
	}
	sayAll := profileNamed(st, "Say all")
	heard("start", david, "hello world")

	// The ring's voice goes to Say all, activated by hand.
	manualActivate(st, sayAll)
	ring("NVDA+control+leftArrow") // Rate to Voice
	ring("NVDA+control+upArrow")
	heard("Say all, by hand", mark, "howdy world")
	if got := voiceDictFile(st); got != "oneCore-"+mark+".dic" {
		t.Errorf("voice dictionary %q", got)
	}
	manualActivate(st, nil)
	heard("Say all deactivated", david, "hello world")
	if st.ring.current != 0 {
		t.Errorf("the ring moved to %d as the profile went (loadSettings keeps it)", st.ring.current)
	}
	if !reflect.DeepEqual(sayAll.cur.voiceKeys, []string{"speech.oneCore.voice"}) || len(profileNamed(st, "chrome").cur.voiceKeys) != 0 {
		t.Errorf("voice keys: Say all %q, chrome %q", sayAll.cur.voiceKeys, profileNamed(st, "chrome").cur.voiceKeys)
	}
	// Say all's trigger.
	exit := sayAllProfile(st)
	heard("say all", mark, "howdy world")
	exit()
	heard("say all over", david, "hello world")

	// Chrome's profile, edited: a value that doesn't differ isn't written.
	ring("NVDA+control+upArrow")
	ring("NVDA+control+downArrow")
	manualActivate(st, nil)
	if keys := profileNamed(st, "chrome").cur.voiceKeys; len(keys) != 0 {
		t.Errorf("chrome's profile has %q, its voice back as it was", keys)
	}

	// The Speech panel: its voice goes to the profile edited.
	manualActivate(st, sayAll)
	openSettingsPanel(a, panelSpeech)
	d := st.settingsPanel
	d.focus = speechOwnCtls // Voice
	settingsPanelKeyPressed(a, &vbuf{}, parseKey("ArrowDown"))
	settingsPanelKeyPressed(a, &vbuf{}, parseKey("Enter"))
	zira := ringVoices[2]
	manualActivate(st, nil)
	heard("after the Speech panel", david, "hello world")
	if sayAll.cur.voice.ring.voice != 2 {
		t.Errorf("Say all's voice %q, want %q", ringVoices[sayAll.cur.voice.ring.voice], zira)
	}

	// NVDA+Control+C saves each profile's; NVDA+Control+R drops a
	// profile's unsaved change.
	configKey(a, st, gestureID(parseKey("NVDA+control+c")), 0)
	if c := savedConfig(st); c.synth != synthOneCore || c.ring.voice != 0 {
		t.Errorf("nvda.ini: synthesizer %v, voice %d; want the normal configuration's", c.synth, c.ring.voice)
	}
	if sayAll.disk.voice.ring.voice != 2 || !slices.Contains(sayAll.disk.voiceKeys, "speech.oneCore.voice") {
		t.Errorf("Say all's file: voice %d, keys %q", sayAll.disk.voice.ring.voice, sayAll.disk.voiceKeys)
	}
	manualActivate(st, sayAll)
	ring("NVDA+control+rightArrow") // Voice to Rate
	ring("NVDA+control+upArrow")
	configKey(a, st, gestureID(parseKey("NVDA+control+r")), 0)
	heard("reverted", david, "hello world")
	if r := ringNow(st); r.rate != 50 || r.current != ringInitial {
		t.Errorf("reverted: rate %d, ring on %d", r.rate, r.current)
	}
	manualActivate(st, sayAll)
	if r := ringNow(st); r.rate != 50 || ringVoice(st) != zira {
		t.Errorf("Say all again: rate %d (its unsaved 55 dropped), voice %q", r.rate, ringVoice(st))
	}

	// The Select Synthesizer dialog: No speech in Say all silences NVDA while
	// say all reads, and only then.
	synthCommand(a)
	settingsPanelKeyPressed(a, &vbuf{}, parseKey("End"))
	settingsPanelKeyPressed(a, &vbuf{}, parseKey("Enter"))
	if !synthSilent(st) {
		t.Fatal("No speech wasn't chosen")
	}
	manualActivate(st, nil)
	if synthSilent(st) || savedConfig(st).synth != synthOneCore {
		t.Error("No speech went beyond the Say all profile")
	}
	items := []preset.Announcement{{Text: "hello", NVDA: true}}
	exit = sayAllProfile(st)
	if !synthSilent(st) || len(synthFilter(st, items)) != 0 {
		t.Error("say all: NVDA not silenced by its profile's No speech")
	}
	exit()
	if synthSilent(st) || len(synthFilter(st, items)) != 1 {
		t.Error("say all over: NVDA still silent")
	}
	if !slices.Contains(sayAll.cur.voiceKeys, "speech.synth") {
		t.Errorf("Say all's keys %q, want speech.synth", sayAll.cur.voiceKeys)
	}

	// Factory defaults: OneCore, nothing active.
	configKey(a, st, gestureID(parseKey("NVDA+control+r")), 2)
	heard("factory defaults", david, "hello world")
	if synthSilent(st) {
		t.Error("factory defaults: No speech")
	}
	// The ring is unset now: a profile with a voice key keeps it on Rate.
	manualActivate(st, sayAll)
	if r := ringNow(st); r.current != ringInitial {
		t.Errorf("Say all after factory defaults: ring on %d, want %d", r.current, ringInitial)
	}
}
