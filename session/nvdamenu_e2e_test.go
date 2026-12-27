package session

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA+N pops up NVDA's menu ("NVDA menu"): the arrows move between its
// items, read as NVDA reads a focused menu item, Right arrow opens a
// submenu, an access letter chooses an item; Settings... opens the settings
// dialog on General, View log the Log Viewer, Save configuration and Reset
// configuration to factory defaults (with its undo box) run, Configuration
// profiles... opens the Configuration Profiles dialog, the other
// items aren't simulated; Escape goes back to the page. NVDA+Q opens the
// Exit dialog, whose OK restarts NVDA (the page met as a first focus, its
// in-process state reset) or exits it (silent from then on, every key
// reaching the page, until nvdaChangeMode starts it again). VoiceOver hears
// none of it, and no key reaches the page while NVDA runs.
func TestE2ENVDAMenu(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/doc")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	b.active.Evaluate(`() => window.keys.splice(0)`)
	step := func(key string, want ...string) []string {
		t.Helper()
		nvda, vo, results := browseStep(t, b, press(key))
		if len(vo) != 0 {
			t.Errorf("%s: VoiceOver heard %q", key, vo)
		}
		if want != nil && !reflect.DeepEqual(nvda, want) {
			t.Errorf("%s: NVDA %q, want %q", key, nvda, want)
		}
		if len(results) != 1 {
			t.Fatalf("%s: results %q", key, results)
		}
		return append(nvda, results[0])
	}

	step("NVDA+n", "NVDA", "menu")
	step("ArrowDown", "Preferences", "sub Menu", "P")
	step("ArrowDown", "Tools", "sub Menu", "T")
	step("ArrowRight", "View log", "l")
	step("ArrowDown", "Speech viewer", "not checked", "S")
	step("Escape", "Tools", "sub Menu", "T")
	step("ArrowUp", "Preferences", "sub Menu", "P")
	step("ArrowUp", "Exit", "x") // wrapping
	// NVDA's global commands work in it, and its report commands answer at
	// its selected item; the foreground window is NVDA's main frame.
	checkNVDAWindowGlobals(t, b, "NVDA", []string{"Exit", "menu item", "focused", "x"})
	if got := step("Escape"); !slices.Contains(got, "document") || !strings.Contains(got[len(got)-1], "back in the page") {
		t.Errorf("Escape: %q, want the document again", got)
	}

	// Settings... opens the settings dialog on its General panel.
	step("NVDA+n")
	step("p", "Settings dot dot dot", "S") // "...", a run shorter than 4: each dot on its own
	if got := step("Enter"); len(got) < 2 || !reflect.DeepEqual(got[:2], []string{"NVDA Settings: General (normal configuration)", "dialog"}) {
		t.Errorf("Settings...: %q, want the settings dialog on General", got)
	}
	// NVDA+N works over it; Settings... goes back to it.
	step("NVDA+n", "NVDA", "menu")
	if got := step("Escape"); len(got) < 2 || got[0] != "NVDA Settings: General (normal configuration)" {
		t.Errorf("Escape from the menu over the settings dialog: %q, want the dialog again", got)
	}
	step("NVDA+n")
	step("p")
	if got := step("s"); !strings.Contains(got[len(got)-1], "already open") || got[0] != "NVDA Settings: General (normal configuration)" {
		t.Errorf("Settings... over the settings dialog: %q", got)
	}
	step("Escape") // the settings dialog, Cancel
	if b.nvda.settingsPanel != nil {
		t.Fatal("the settings dialog is still open")
	}

	// A not simulated item closes the menu and says so.
	step("NVDA+n")
	if got := step("d"); !slices.Contains(got, "document") || !strings.Contains(got[len(got)-1], "isn't simulated") {
		t.Errorf("Donate: %q", got)
	}
	// Configuration profiles... opens the Configuration Profiles dialog on
	// the normal configuration; NVDA+Control+P over it says it's open;
	// Escape (Close) goes back to the page.
	step("NVDA+n")
	if got := step("c"); len(got) < 4 || !reflect.DeepEqual(got[:4], []string{"Configuration Profiles", "dialog", "list", "(normal configuration) (editing)"}) {
		t.Errorf("Configuration profiles...: %q", got)
	}
	if b.nvda.settingsPanel == nil || b.nvda.settingsPanel.profiles == nil {
		t.Fatal("the Configuration Profiles dialog isn't open")
	}
	if got := step("Escape"); !slices.Contains(got, "document") || b.nvda.settingsPanel != nil {
		t.Errorf("Close: %q, want the document again", got)
	}
	// Save configuration, and Reset configuration to factory defaults with
	// its undo box: Escape is Undo.
	s := NVDASettings(b)
	s.ReportArticles = true
	SetNVDASettings(b, &s)
	step("NVDA+n")
	if got := step("s"); got[len(got)-2] != "Configuration saved" {
		t.Errorf("Save configuration: %q", got)
	}
	step("NVDA+n")
	step("f", "Factory Defaults Restored", "dialog",
		"Your configuration has been reset to factory defaults. Choose OK to keep factory defaults, or Undo to restore your previous configuration.", "OK", "button")
	if NVDASettings(b).ReportArticles {
		t.Error("articles still on after the factory reset")
	}
	// A modal message box blocks NVDA+N; NVDA+Q isn't blocked, but stacking
	// the Exit dialog over the box isn't simulated.
	step("NVDA+n", "Action unavailable while a dialog requires a response")
	if got := step("NVDA+q"); len(got) != 1 || !strings.Contains(got[0], "isn't simulated") {
		t.Errorf("NVDA+Q over the box: %q", got)
	}
	step("Tab", "Undo", "button", "Alt plus U")
	if got := step("Escape"); got[len(got)-2] != "Factory reset undone. Previous configuration restored." || !NVDASettings(b).ReportArticles {
		t.Errorf("Undo: %q (articles %v)", got, NVDASettings(b).ReportArticles)
	}

	// NVDA+Q opens the Exit dialog; Escape is Cancel.
	step("NVDA+q", "Exit NVDA", "dialog", "What would you like to do?", "combo box", "Exit", "collapsed", "Alt plus D")
	step("ArrowDown", "Restart")
	step("ArrowDown", "Restart with add-ons disabled and debug logging enabled")
	step("ArrowDown", "Restart with debug logging enabled")
	step("Home", "Exit")
	step("r", "Restart")
	step("r", "Restart with add-ons disabled and debug logging enabled")
	step("e", "Exit")
	step("Tab", "OK", "button")
	if got := step("Escape"); !slices.Contains(got, "document") {
		t.Errorf("Escape from the Exit dialog: %q, want the document again", got)
	}
	// Alt+F4 (WM_CLOSE) closes the Exit dialog (Cancel), the "Factory
	// Defaults Restored" box (Undo, its fallback action) and the Log Viewer
	// as Escape (or Cancel) does, NVDA back in the page; the screen curtain's
	// warning has no fallback action, and stays. In the NVDA menu it isn't
	// simulated (the menu's close path ends in the main frame's onExitCommand,
	// or Chrome's window): the menu, submenu included, stays open.
	step("NVDA+n")
	step("ArrowDown")
	step("ArrowDown")
	step("ArrowRight", "View log", "l")
	if got := step("Alt+F4"); !strings.Contains(got[len(got)-1], "Alt+F4 isn't simulated") || b.nvda.nvdaMenu == nil || len(b.nvda.nvdaMenu.path) < 2 {
		t.Errorf("Alt+F4 in the menu's submenu: %q, want it not simulated, the submenu open", got)
	}
	step("Escape")
	if got := step("Escape"); !slices.Contains(got, "document") || b.nvda.nvdaMenu != nil {
		t.Errorf("Escape closing the menu after Alt+F4: %q", got)
	}
	step("NVDA+q", "Exit NVDA", "dialog", "What would you like to do?", "combo box", "Exit", "collapsed", "Alt plus D")
	if got := step("Alt+F4"); !slices.Contains(got, "document") || !strings.Contains(got[len(got)-1], "closed its Exit dialog (Cancel)") || b.nvda.exitDialog != nil {
		t.Errorf("Alt+F4 in the Exit dialog: %q, want the document again", got)
	}
	step("NVDA+n")
	step("f", "Factory Defaults Restored", "dialog",
		"Your configuration has been reset to factory defaults. Choose OK to keep factory defaults, or Undo to restore your previous configuration.", "OK", "button")
	if got := step("Alt+F4"); got[len(got)-2] != "Factory reset undone. Previous configuration restored." || !NVDASettings(b).ReportArticles || b.nvda.factoryUndo != nil {
		t.Errorf("Alt+F4 in the Factory Defaults Restored box: %q (articles %v)", got, NVDASettings(b).ReportArticles)
	}
	step("NVDA+n")
	step("t")
	if got := step("l"); got[0] != logViewerTitle {
		t.Errorf("View log: %q, want the Log Viewer", got)
	}
	if got := step("Alt+F4"); !slices.Contains(got, "document") || got[len(got)-1] != "NVDA closed its Log Viewer, back in the page." {
		t.Errorf("Alt+F4 in the Log Viewer: %q, want the document again", got)
	}
	if got := step("NVDA+Control+Escape"); !slices.Contains(got, "Warning") {
		t.Fatalf("NVDA+Control+Escape: %q, want the Warning dialog", got)
	}
	if got := step("Alt+F4", []string{}...); !strings.Contains(got[0], "Alt+F4 does nothing") || b.nvda.curtain.dialog == nil {
		t.Errorf("Alt+F4 in the screen curtain's warning: %q, want it to stay", got)
	}
	if got := step("Alt+n"); !slices.Contains(got, "document") || b.nvda.curtain.dialog != nil {
		t.Errorf("No in the screen curtain's warning: %q", got)
	}
	// The menu's Exit opens it too. OK on Restart: NVDA shuts down (the
	// temporary screen curtain going off, its exit sound), and a new copy
	// starts (its start sound) with only the saved configuration, which
	// saveConfigurationOnExit (on) has just written, and nothing of the old
	// process: the page is met as a first focus (browse mode, the title, say
	// all from the top, not where the cursor was), in talk mode, the
	// temporary dictionary empty, the curtain off.
	s = NVDASettings(b)
	s.ScreenCurtainWarnOnLoad = false
	s.TemporaryDictionary = []preset.NVDASpeechDictEntry{{Pattern: "Welcome", Replacement: "Hello"}}
	SetNVDASettings(b, &s)
	step("NVDA+Control+Escape", "(sound: screen curtain on)", "Temporary Screen curtain, enabled until next restart")
	step("NVDA+5", "report dynamic content changes off") // unsaved
	step("Control+End")
	step("NVDA+n")
	step("x", "Exit NVDA", "dialog", "What would you like to do?", "combo box", "Exit", "collapsed", "Alt plus D")
	step("ArrowDown", "Restart")
	b.nvda.speech = preset.NVDASpeechOff // the old process's speech mode
	before := slices.Clone(b.nvda.lastSpeech)
	got := step("Enter", append([]string{"(sound: screen curtain off)", "(sound: exit)", "(sound: start)", "(sound: browse mode)", "Doc"}, docSayAll...)...)
	if !strings.HasPrefix(got[len(got)-1], "NVDA restarted: it saved its configuration first") || NVDAExited(b) {
		t.Errorf("OK on Restart: %q (exited %v)", got[len(got)-1], NVDAExited(b))
	}
	st := b.nvda
	if NVDAMode(b) != action.NVDAModeBrowse || NVDASpeechMode(b) != preset.NVDASpeechTalk || st.curtain.running || st.exitDialog != nil ||
		len(NVDASettings(b).TemporaryDictionary) != 0 || NVDASettings(b).ReportDynamicContentChanges || reflect.DeepEqual(st.lastSpeech, before) {
		t.Errorf("after the restart: mode %q, speech %q, curtain %v, temporary dictionary %v, dynamic content %v, last speech %q (was %q)",
			NVDAMode(b), NVDASpeechMode(b), st.curtain.running, NVDASettings(b).TemporaryDictionary, NVDASettings(b).ReportDynamicContentChanges, st.lastSpeech, before)
	}
	// With saveConfigurationOnExit off, a restart drops unsaved changes;
	// "Restart with debug logging enabled" is a plain restart.
	s = NVDASettings(b)
	preset.SetNVDAInert(&s, preset.NVDASaveConfigurationOnExit, 0)
	SetNVDASettings(b, &s)
	step("NVDA+5", "report dynamic content changes on")
	step("NVDA+q")
	step("End", "Restart with debug logging enabled")
	got = step("Enter")
	if !reflect.DeepEqual(got[:4], []string{"(sound: exit)", "(sound: start)", "(sound: browse mode)", "Doc"}) ||
		!strings.Contains(got[len(got)-1], "dropped its unsaved configuration changes") || !strings.Contains(got[len(got)-1], "plain restart") {
		t.Errorf("Restart with debug logging enabled: %q", got)
	}
	if NVDASettings(b).ReportDynamicContentChanges {
		t.Error("the restart kept an unsaved change with saveConfigurationOnExit off")
	}

	// With Show exit options when exiting NVDA off, NVDA+Q exits at once,
	// but not while a modal message box waits (triggerNVDAExit refuses).
	// (Set with the box open: its factory reset turned it on again.)
	step("NVDA+n")
	step("f")
	s = NVDASettings(b)
	preset.SetNVDAInert(&s, preset.NVDAAskToExit, 0)
	SetNVDASettings(b, &s)
	if got := step("NVDA+q", []string{}...); !strings.Contains(got[0], "NVDA didn't exit") || NVDAExited(b) {
		t.Errorf("NVDA+Q with askToExit off over the box: %q", got)
	}
	step("Escape") // Undo, to the configuration just set
	b.active.Evaluate(`() => window.keys.splice(0)`)
	if got := step("NVDA+q", "(sound: exit)"); !strings.HasPrefix(got[len(got)-1], "NVDA exited") || !NVDAExited(b) || NVDAMode(b) != action.NVDAModeSleep {
		t.Errorf("NVDA+Q with askToExit off: %q (exited %v, mode %q)", got, NVDAExited(b), NVDAMode(b))
	}
	// NVDA is gone: it says nothing, every key reaches the page as pressed
	// (its NVDA key Insert, its sleep key and NVDA+N too), and live regions
	// go unheard by it.
	for _, k := range []string{"Control+Home", "h", "NVDA+Shift+s", "NVDA+n"} {
		step(k, []string{}...)
	}
	if v, err := b.active.Evaluate(`() => window.keys.join(",")`); err != nil || v != "Control,Home,h,Insert,Shift,s,Insert,n" {
		t.Errorf("the page got %v (%v), want every key as pressed", v, err)
	}
	if b.nvda.nvdaMenu != nil || NVDAMode(b) != action.NVDAModeSleep || !NVDAExited(b) {
		t.Errorf("keys with NVDA exited: menu %v, mode %q", b.nvda.nvdaMenu, NVDAMode(b))
	}
	b.active.Evaluate(`() => document.querySelector('main').insertAdjacentHTML('beforeend', '<div role="alert">Saved</div>')`)
	if nvda, _, _ := browseStep(t, b, action.Action{Type: action.TypeWait, Data: action.Wait{Milliseconds: 300}}); len(nvda) != 0 {
		t.Errorf("an alert with NVDA exited: NVDA %q", nvda)
	}
	// nvdaChangeMode starts it again, as a restart's new copy.
	nvda, vo, _ := browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	if len(nvda) < 3 || !reflect.DeepEqual(nvda[:3], []string{"(sound: start)", "(sound: browse mode)", "Doc"}) || len(vo) != 0 {
		t.Errorf("nvdaChangeMode starting NVDA: NVDA %q (VoiceOver %q)", nvda, vo)
	}
	if NVDAExited(b) || NVDAMode(b) != action.NVDAModeBrowse {
		t.Errorf("after nvdaChangeMode: exited %v, mode %q", NVDAExited(b), NVDAMode(b))
	}
}

// NVDA+N and NVDA+Q work from NVDA's own windows: the menu or the Exit
// dialog opens over the Elements List, and Escape goes back to it; in focus
// mode they work as in browse mode.
func TestE2ENVDAMenuOverWindows(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/doc")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	list, _, _ := browseStep(t, b, press("NVDA+F7"))
	if nvda, vo, _ := browseStep(t, b, press("NVDA+n")); !reflect.DeepEqual(nvda, []string{"NVDA", "menu"}) || len(vo) != 0 {
		t.Errorf("NVDA+N in the Elements List: NVDA %q (VoiceOver %q)", nvda, vo)
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+t")); !reflect.DeepEqual(nvda, []string{"Elements List"}) {
		t.Errorf("NVDA+T in the menu over the Elements List: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("Escape")); len(nvda) < 2 || !reflect.DeepEqual(nvda[:2], list[:2]) {
		t.Errorf("Escape from the menu: NVDA %q, want the Elements List again (%q)", nvda, list)
	}
	browseStep(t, b, press("NVDA+q"))
	if nvda, _, _ := browseStep(t, b, press("Escape")); len(nvda) < 2 || !reflect.DeepEqual(nvda[:2], list[:2]) {
		t.Errorf("Cancel in the Exit dialog: NVDA %q, want the Elements List again (%q)", nvda, list)
	}
	browseStep(t, b, press("Escape"))
	if d := b.nvda.dialog; d != nil {
		t.Fatal("the Elements List is still open")
	}
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	if nvda, vo, _ := browseStep(t, b, press("NVDA+n")); !reflect.DeepEqual(nvda, []string{"NVDA", "menu"}) || len(vo) != 0 {
		t.Errorf("NVDA+N in focus mode: NVDA %q (VoiceOver %q)", nvda, vo)
	}
	browseStep(t, b, press("Escape"))
	// View log opens the Log Viewer.
	browseStep(t, b, press("NVDA+n"), press("t"))
	if nvda, _, _ := browseStep(t, b, press("l")); len(nvda) < 1 || nvda[0] != logViewerTitle {
		t.Errorf("View log: NVDA %q, want the Log Viewer", nvda)
	}
	browseStep(t, b, press("Escape"))

	// NVDA+Control+Escape works in NVDA's other windows; No (and Yes) give
	// focus back to the window beneath it, the menu when it opened over one.
	curtain := func(what string, wantBack []string) {
		t.Helper()
		nvda, vo, _ := browseStep(t, b, press("NVDA+Control+Escape"))
		if !slices.Contains(nvda, "Warning") || len(vo) != 0 {
			t.Fatalf("%s: curtain key: NVDA %q (VoiceOver %q), want the Warning dialog", what, nvda, vo)
		}
		nvda, _, _ = browseStep(t, b, press("Alt+n"))
		if len(nvda) < len(wantBack) || !reflect.DeepEqual(nvda[:len(wantBack)], wantBack) {
			t.Errorf("%s: Alt+N: NVDA %q, want %q first", what, nvda, wantBack)
		}
	}
	// Over the Elements List's NVDA menu: back in the menu, then the list.
	browseStep(t, b, press("NVDA+F7"))
	browseStep(t, b, press("NVDA+n"))
	curtain("menu over the Elements List", []string{"NVDA", "menu"})
	if nvda, _, _ := browseStep(t, b, press("Escape")); len(nvda) < 2 || !reflect.DeepEqual(nvda[:2], list[:2]) {
		t.Errorf("Escape after the curtain dialog: NVDA %q, want the Elements List again (%q)", nvda, list)
	}
	// Directly over the Elements List: back in the list.
	curtain("Elements List", list[:2])
	browseStep(t, b, press("Escape"))
	// Over the Factory Defaults Restored box: back in the box.
	browseStep(t, b, press("NVDA+n"), press("f"))
	curtain("Factory Defaults box", []string{"OK", "button"})
	browseStep(t, b, press("Escape")) // Undo

	// OK on Restart over the Elements List: the list closes with the old
	// NVDA, and the new one meets the page as a first focus.
	browseStep(t, b, js(`document.activeElement.blur()`))
	browseStep(t, b, press("NVDA+F7"), press("NVDA+q"), press("ArrowDown"))
	nvda, vo, _ := browseStep(t, b, press("Enter"))
	if want := append([]string{"(sound: exit)", "(sound: start)", "(sound: browse mode)", "Doc"}, docSayAll...); !reflect.DeepEqual(nvda, want) || len(vo) != 0 {
		t.Errorf("Restart over the Elements List: NVDA %q (VoiceOver %q), want %q", nvda, vo, want)
	}
	if b.nvda.dialog != nil || NVDAMode(b) != action.NVDAModeBrowse {
		t.Errorf("after the restart: Elements List %v, mode %q", b.nvda.dialog, NVDAMode(b))
	}

	// Exit over the Elements List closes it too. VoiceOver, a separate
	// program, hears nothing of the exit, and then the page as it does in a
	// session whose NVDA never exited (focus mode: the keys reach the page
	// alike).
	other := openAnnouncing(t, liveServer(t), "/doc")
	browseStep(t, b, press("NVDA+F7"), press("NVDA+q"))
	nvda, vo, _ = browseStep(t, b, press("Enter"))
	if !reflect.DeepEqual(nvda, []string{"(sound: exit)"}) || len(vo) != 0 || !NVDAExited(b) || b.nvda.dialog != nil {
		t.Errorf("Exit over the Elements List: NVDA %q (VoiceOver %q), exited %v", nvda, vo, NVDAExited(b))
	}
	keys := []action.Action{press("Tab"), press("Tab")}
	nvda, voExited, _ := browseStep(t, b, keys...)
	_, voRunning, _ := browseStep(t, other, keys...)
	if len(nvda) != 0 || len(voExited) == 0 || !reflect.DeepEqual(voExited, voRunning) {
		t.Errorf("Tab with NVDA exited: NVDA %q, VoiceOver %q, want VoiceOver's %q as with NVDA running", nvda, voExited, voRunning)
	}
	// nvdaChangeMode starts NVDA again, on the focused field: focus mode,
	// the field spoken, no browse mode; VoiceOver hears nothing of it.
	nvda, vo, _ = browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	if want := []string{"(sound: start)", "main landmark", "Query", "edit", "blank"}; !reflect.DeepEqual(nvda, want) || slices.Contains(nvda, "(sound: browse mode)") || len(vo) != 0 {
		t.Errorf("nvdaChangeMode Focus starting NVDA on a field: NVDA %q (VoiceOver %q)", nvda, vo)
	}
	if NVDAExited(b) || NVDAMode(b) != action.NVDAModeFocus {
		t.Errorf("after starting NVDA: exited %v, mode %q", NVDAExited(b), NVDAMode(b))
	}
	_, voAfter, _ := browseStep(t, b, press("Shift+Tab"))
	_, voOther, _ := browseStep(t, other, press("Shift+Tab"))
	if !reflect.DeepEqual(voAfter, voOther) {
		t.Errorf("Shift+Tab after starting NVDA again: VoiceOver %q, want %q as in the other session", voAfter, voOther)
	}
}
