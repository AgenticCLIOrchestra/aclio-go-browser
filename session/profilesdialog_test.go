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
	step("Tab", "Manual deactivate", "button")
	if got := step("Space"); !strings.Contains(got, "deactivated the Say all profile") || editedProfileName(st) != "chrome" {
		t.Errorf("Manual deactivate: %q, edited %q", got, editedProfileName(st))
	}
	open("Configuration Profiles", "dialog", "list", "chrome (editing, triggered)")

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
	step("Delete")
	step("Tab", "OK", "button")
	step("Enter", "Configuration Profiles", "dialog", "list", "(normal configuration)")
	if profileNamed(st, "web") != nil || len(st.profiles.list) != 2 {
		t.Errorf("web wasn't deleted: %d profiles", len(st.profiles.list))
	}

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
}
