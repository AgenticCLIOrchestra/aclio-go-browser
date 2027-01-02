package agent

import (
	"encoding/json"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	aclio "github.com/agenticcliorchestra/aclio-go"
	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
	"github.com/agenticcliorchestra/aclio-go-browser/voiceoverlocale"
	"github.com/agenticcliorchestra/aclio-go/claude"
	"github.com/agenticcliorchestra/aclio-go/codex"
	"github.com/agenticcliorchestra/aclio-go/jsonschema"
)

func state(dir string) preset.State {
	return preset.State{
		ScreenshotPath: filepath.Join(dir, "turns", "1.png"),
		DOMPath:        filepath.Join(dir, "turns", "1.html"),
		Tabs:           []preset.Tab{{Title: "Home", URL: "https://x.com", Active: true}},
	}
}

func initial(t *testing.T, p preset.Preset) InitialRequest {
	t.Helper()
	dir := t.TempDir()
	return InitialRequest{
		Prompt:  DefaultInitialPrompt,
		Task:    "find the price",
		Preset:  p,
		State:   state(dir),
		Request: aclio.Request{Provider: aclio.Claude, Dir: dir},
	}
}

// Our templates render cleanly under every built-in preset.
func TestDefaultPromptsRender(t *testing.T) {
	for _, p := range append(preset.Builtins(), preset.WithArtifacts(preset.Blind())) {
		req := initial(t, p)
		text, err := RenderInitial(req)
		if err != nil {
			t.Fatalf("%s initial: %v", p.Name, err)
		}
		for _, want := range []string{"find the price", `"taskComplete"`, "turns/1.png"} {
			if p.Perceive.Screenshot || want != "turns/1.png" {
				if !strings.Contains(text, want) {
					t.Errorf("%s: prompt lacks %q", p.Name, want)
				}
			}
		}
		if strings.Contains(text, req.Request.Dir) {
			t.Errorf("%s: prompt leaks the absolute working dir", p.Name)
		}

		sub, err := RenderSubsequent(SubsequentRequest{
			Prompt:    DefaultSubsequentPrompt,
			SessionID: "s",
			Performed: []action.Performed{{Action: action.Action{Type: action.TypeWait, Data: action.Wait{Milliseconds: 1}}, Attempted: true, Succeeded: true}},
			Preset:    p,
			State:     req.State,
			Request:   req.Request,
		})
		if err != nil {
			t.Fatalf("%s subsequent: %v", p.Name, err)
		}
		if !strings.Contains(sub, `"succeeded":true`) {
			t.Errorf("%s: subsequent prompt lacks the performed actions", p.Name)
		}
	}
}

func TestArtifactsGuideFollowsPreset(t *testing.T) {
	text, err := RenderInitial(initial(t, preset.Default()))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(text, "createArtifact") {
		t.Error("default preset has no artifacts, but the prompt explains them")
	}
	text, err = RenderInitial(initial(t, preset.Full()))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(text, "create-only") || !strings.Contains(text, "listArtifacts") {
		t.Error("full preset's prompt doesn't explain artifacts")
	}
}

// Only a preset that perceives the focused element is told about screen
// readers: Default and Motor hear none.
func TestScreenReaderGuideFollowsPreset(t *testing.T) {
	for _, p := range []preset.Preset{preset.Default(), preset.Motor()} {
		text, err := RenderInitial(initial(t, p))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(text, "screen reader") || strings.Contains(text, "NVDA") || strings.Contains(text, PlaceholderScreenReader) {
			t.Errorf("%s preset hears no screen reader, but the prompt explains one", p.Name)
		}
	}
	text, err := RenderInitial(initial(t, preset.Blind()))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(text, "VoiceOver and NVDA") || !strings.Contains(text, "A focused element, when given") {
		t.Error("blind preset's prompt doesn't explain the screen readers")
	}
	if !strings.Contains(text, "The nvdaChangeMode action sets NVDA's mode") || !strings.Contains(text, `"Native selection"`) {
		t.Error("blind preset's prompt doesn't explain nvdaChangeMode")
	}
	// The start page has had NVDA's first focus: browse mode, not focus.
	if !strings.Contains(text, "NVDA puts the page you start on, as every page it meets,\nin \"Browse\" mode by itself") || strings.Contains(text, `"Focus" is the default.`) {
		t.Error("blind preset's prompt doesn't say the start page is in browse mode")
	}
	if strings.Contains(text, `"Sleep"`) || strings.Contains(text, `"Speech"`) {
		t.Error("blind preset's prompt offers a mode it doesn't allow")
	}
	if !strings.Contains(text, `In "Browse" mode NVDA reads the page`) || !strings.Contains(text, "NVDA+ArrowDown") {
		t.Error("blind preset's prompt doesn't explain browse mode's keys")
	}
	if !strings.Contains(text, `"One-key pass-through" (or pressing NVDA+F2) lasts one key`) {
		t.Error("blind preset's prompt doesn't explain one-key pass-through")
	}
	if !strings.Contains(text, `"Input help" (or pressing NVDA+1) makes every key say what it would do`) {
		t.Error("blind preset's prompt doesn't explain input help")
	}
	if !strings.Contains(text, `"Review" puts NVDA's review cursor in document review`) || !strings.Contains(text, "NVDA's review cursor reads the page") ||
		!strings.Contains(text, "NVDA+Numpad8") || !strings.Contains(text, "NVDA+F9 marks the start") {
		t.Error("blind preset's prompt doesn't explain review mode, the review cursor and object navigation")
	}
	if !strings.Contains(text, "VoiceOver's keys are written VO+") || !strings.Contains(text, "VO+Shift+ArrowDown interacts") || !strings.Contains(text, "stepping over groups") {
		t.Error("blind preset's prompt doesn't explain VoiceOver's keys")
	}
	if !strings.Contains(text, "On a Mac, ArrowUp, ArrowDown and Space open Chrome's native") || !strings.Contains(text, "is not what a Mac user hears") {
		t.Error("blind preset's prompt doesn't say VoiceOver's speech for a closed <select>'s arrow keys isn't a Mac's")
	}
	if strings.Contains(text, "laptop keyboard layout") {
		t.Error("a desktop layout preset's prompt explains the laptop layout")
	}
	laptop := preset.Blind()
	laptop.Name = "laptop"
	laptop.NVDAKeyboardLayout = preset.NVDAKeyboardLaptop
	if text, err := RenderInitial(initial(t, laptop)); err != nil || !strings.Contains(text, "NVDA uses its laptop keyboard layout here") || !strings.Contains(text, "Say all is NVDA+A") {
		t.Errorf("a laptop layout preset's prompt should explain its keys (err %v)", err)
	}
	if strings.Contains(text, "NVDA speaks in its user's language") {
		t.Error("an English NVDA's prompt says it speaks another language")
	}
	german := preset.Blind()
	german.Name = "german"
	loc, err := nvdalocale.Load(nvdalocale.Files{Code: "de"}, nvdalocale.Files{Code: "en", Symbols: []byte("symbols:\n&\tand\tsome\n")})
	if err != nil {
		t.Fatal(err)
	}
	german.NVDALocale = loc
	if text, err := RenderInitial(initial(t, german)); err != nil || !strings.Contains(text, `NVDA speaks in its user's language here (NVDA's "de" locale)`) {
		t.Errorf("a German NVDA's prompt should say NVDA speaks German (err %v)", err)
	}
	if !strings.Contains(text, "NVDA+5 turns NVDA's reporting of live") || !strings.Contains(text, `"(sound: progress beep 40%)"`) {
		t.Error("blind preset's prompt doesn't explain NVDA's setting keys and progress beeps")
	}
	if strings.Contains(text, "NVDA's settings here differ") {
		t.Error("a preset with NVDA's default settings says they differ")
	}
	tuned := preset.Blind()
	tuned.Name = "tuned"
	s := preset.NVDADefaults()
	s.ReportLinks, s.ReportArticles, s.TrapNonCommandGestures = false, true, false
	s.FindHistory = false
	tuned.NVDASettings = &s
	if got, err := RenderInitial(initial(t, tuned)); err != nil || !strings.Contains(got, "NVDA doesn't announce links in browse mode") ||
		!strings.Contains(got, "NVDA announces articles in browse mode too") || !strings.Contains(got, "a key with no NVDA command reaches the page") ||
		!strings.Contains(got, "Find dialog (NVDA+Control+F) keeps no search history") {
		t.Errorf("a preset with changed NVDA settings should say how they differ (err %v)", err)
	}
	// Keys bound to NVDA's unbound quick navigation scripts (Input Gestures).
	bound := preset.NVDADefaults()
	bound.Gestures = map[string]string{"kb:j": "nextArticle", "kb:shift+j": "previousArticle", "kb:nvda+alt+t": "nextToggleButton"}
	tuned.NVDASettings = &bound
	if got, err := RenderInitial(initial(t, tuned)); err != nil || !strings.Contains(got, "j moves to the next article; NVDA+Alt+t moves to the next toggle button; Shift+j moves to the previous article") {
		t.Errorf("a preset binding quick navigation keys should name them (err %v)", err)
	}
	// And keys bound to globalCommands' unbound scripts.
	bound.Gestures = map[string]string{"kb:nvda+alt+l": "toggleReportLinks"}
	if got, err := RenderInitial(initial(t, tuned)); err != nil || !strings.Contains(got, "NVDA+Alt+l: Toggles on and off the reporting of links (toggleReportLinks)") ||
		strings.Contains(got, "quick navigation commands NVDA has no key for") {
		t.Errorf("a preset binding global scripts should name them (err %v)", err)
	}
	// globalCommands' unbound reporting scripts aren't worded as settings.
	bound.Gestures = map[string]string{"kb:nvda+alt+c": "reportCaretLanguage"}
	if got, err := RenderInitial(initial(t, tuned)); err != nil ||
		!strings.Contains(got, "NVDA+Alt+c: Reports the language for the text under the caret. If pressed twice, presents the information in browse mode (reportCaretLanguage)") ||
		!strings.Contains(got, "run NVDA commands that report something") || strings.Contains(got, "change NVDA settings NVDA has no key for") {
		t.Errorf("a preset binding reporting global scripts should name them as reports (err %v)", err)
	}
	// NVDA's default-bound commands rebound, toggleIncludeLayoutTables, and
	// default keys unbound ("None").
	bound.Gestures = map[string]string{"kb:nvda+shift+l": "toggleIncludeLayoutTables", "kb:nvda+shift+e": "elementsList", "kb:nvda+f7": "None"}
	if got, err := RenderInitial(initial(t, tuned)); err != nil ||
		!strings.Contains(got, "NVDA+Shift+e: Lists various types of elements in this document (elementsList); NVDA+Shift+l: Toggles on and off the inclusion of layout tables in browse mode (toggleIncludeLayoutTables)") ||
		!strings.Contains(got, `"layout tables on" / "layout tables off"`) || !strings.Contains(got, `unbound in NVDA's Input Gestures ("None"): they run nothing`) ||
		!strings.Contains(got, "reaching the page: NVDA+f7.") {
		t.Errorf("a preset rebinding and unbinding NVDA's own commands should say so (err %v)", err)
	}
	if !strings.Contains(text, `"Native selection" is browse mode with NVDA's native selection mode on`) || !strings.Contains(text, "Control+C copies the selection") {
		t.Error("blind preset's prompt doesn't explain selection and native selection")
	}
	if !strings.Contains(text, "NVDA's report commands work in browse and focus mode alike") || !strings.Contains(text, "NVDA+K the destination") {
		t.Error("blind preset's prompt doesn't explain NVDA's report commands")
	}
	// Every mode is simulated; Sleep is explained only to presets that allow
	// it, which Blind doesn't.
	if strings.Contains(text, "VoiceOver off: what NVDA does differently") ||
		strings.Contains(strings.ReplaceAll(text, "NVDA+Shift+Space", ""), "NVDA+Shift+S") { // the sleep key, not single letter navigation's
		t.Error("blind preset's prompt explains a mode it doesn't allow, or names one as unsimulated")
	}
	open := preset.Blind()
	open.Name = "open"
	open.NVDAModes = nil
	if text, err := RenderInitial(initial(t, open)); err != nil || !strings.Contains(text, `"Sleep" (or pressing NVDA+Shift+S) puts NVDA to sleep`) {
		t.Errorf("a preset allowing every mode should be told about sleep mode (err %v)", err)
	}
	// NVDA+Q really exits or restarts NVDA, and nvdaChangeMode starts it again.
	if !strings.Contains(text, "OK on Exit really exits NVDA") || !strings.Contains(text, `"(sound: exit)", "(sound: start)"`) ||
		!strings.Contains(text, "an nvdaChangeMode action does, as a restart") {
		t.Error("blind preset's prompt doesn't explain exiting and restarting NVDA")
	}
	// Input help names only the commands not performed; the elements list,
	// find, object navigation and the settings dialogs are.
	if strings.Contains(text, "this simulation doesn't perform (the elements list") ||
		!strings.Contains(text, "NVDA+Control+A, Remote Access") || !strings.Contains(text, `"NVDA command not simulated"`) {
		t.Error("blind preset's input help names simulated commands as not performed")
	}
	// Escape in focus mode reaches a menu item or grid cell (browseMode's
	// IGNORE_DISABLE_PASS_THROUGH_WHEN_FOCUSED_ROLES).
	if !strings.Contains(text, "focus is on a menu item (a check or radio menu item\ntoo) or a grid or table cell") {
		t.Error("blind preset's prompt doesn't note where Escape stays in focus mode")
	}
	// NVDA asleep still speaks live regions (nvdaControllerInternal_reportLiveRegion
	// stops only for SLEEP_FULL).
	sleeper := preset.Blind()
	sleeper.Name = "sleeper"
	sleeper.NVDAModes = []action.NVDAMode{action.NVDAModeFocus, action.NVDAModeBrowse, action.NVDAModeSleep}
	if text, err := RenderInitial(initial(t, sleeper)); err != nil || !strings.Contains(text, "but still speaks the page's live regions") ||
		strings.Contains(text, "ignores the page entirely") {
		t.Errorf("a preset allowing sleep should be told live regions are spoken while asleep (err %v)", err)
	}
	// NVDA+S: Blind cycles between talk and on-demand only.
	if !strings.Contains(text, `NVDA+S cycles NVDA's speech mode, whatever mode NVDA is in: "talk", "on-demand"`) {
		t.Error("blind preset's prompt doesn't explain NVDA+S with talk and on-demand")
	}
	talkOnly := preset.Blind()
	talkOnly.Name = "talk-only"
	talkOnly.NVDASpeechModes = []preset.NVDASpeechMode{preset.NVDASpeechTalk}
	if text, err := RenderInitial(initial(t, talkOnly)); err != nil || strings.Contains(text, "NVDA+S cycles") {
		t.Errorf("a preset that only talks shouldn't be told about NVDA+S (err %v)", err)
	}
	// A preset that hears the screen readers but can't change NVDA's mode
	// isn't told about the action.
	custom := preset.Blind()
	custom.Name = "listener"
	custom.Actions = []action.Type{action.TypePress}
	if text, err := RenderInitial(initial(t, custom)); err != nil || strings.Contains(text, "nvdaChangeMode") {
		t.Errorf("listener prompt mentions nvdaChangeMode (err %v)", err)
	}
}

func TestCustomTemplate(t *testing.T) {
	req := initial(t, preset.Default())

	req.Prompt = "Do this: {task}"
	if text, err := RenderInitial(req); err != nil || text != "Do this: find the price" {
		t.Errorf("subset template = %q, %v", text, err)
	}

	for name, tmpl := range map[string]string{
		"empty":               " ",
		"no task":             "Look at {page_state}",
		"unknown placeholder": "{task} {pagestate}",
	} {
		req.Prompt = tmpl
		if _, err := RenderInitial(req); err == nil {
			t.Errorf("%s: want error", name)
		}
	}
}

func TestRequestChecks(t *testing.T) {
	req := initial(t, preset.Default())

	r := req
	r.Task = ""
	if _, err := RenderInitial(r); err == nil {
		t.Error("empty task should fail")
	}
	r = req
	r.Request.Dir = "relative"
	if _, err := RenderInitial(r); err == nil {
		t.Error("relative dir should fail")
	}
	r = req
	r.State.DOMPath = filepath.Join(filepath.Dir(r.Request.Dir), "elsewhere.html")
	if _, err := RenderInitial(r); err == nil || !strings.Contains(err.Error(), "can't read it") {
		t.Errorf("snapshot outside the dir: err = %v", err)
	}
	r = req
	r.Preset = preset.Preset{}
	if _, err := RenderInitial(r); err == nil {
		t.Error("invalid preset should fail")
	}
	if _, err := Subsequent(SubsequentRequest{Prompt: DefaultSubsequentPrompt}); err == nil {
		t.Error("missing SessionID should fail")
	}
}

// Whatever tools the caller asks for, the agent only ever gets Read and Grep
// inside its working dir (Claude) or a read-only sandbox (Codex), and the caller's
// options are not modified.
func TestLockDown(t *testing.T) {
	callerClaude := &claude.RunOpts{AllowedTools: []string{"Bash", "Write"}, TempDir: "/tmp/dbg", MaxTurns: 3}
	got, err := lockDown(aclio.Request{Provider: aclio.Claude, Dir: "/abs", ClaudeOpts: callerClaude})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got.ClaudeOpts.AllowedTools, []string{"Read(./**)", "Grep(./**)"}) {
		t.Errorf("claude tools = %v", got.ClaudeOpts.AllowedTools)
	}
	if got.ClaudeOpts.TempDir != "/tmp/dbg" || got.ClaudeOpts.MaxTurns != 3 {
		t.Error("other claude extras were dropped")
	}
	if !slices.Equal(callerClaude.AllowedTools, []string{"Bash", "Write"}) {
		t.Error("the caller's ClaudeOpts were modified")
	}

	// No MCP server reaches the agent: the caller's are dropped, and strict
	// keeps the user's and the project's out.
	loose := false
	servers := map[string]aclio.MCPServer{"files": {Command: "files-mcp"}}
	got, err = lockDown(aclio.Request{Provider: aclio.Claude, Dir: "/abs", MCPServers: servers, StrictMCPConfig: &loose,
		ClaudeOpts: &claude.RunOpts{MCPServers: servers, StrictMCPConfig: &loose}})
	if err != nil {
		t.Fatal(err)
	}
	if got.MCPServers != nil || got.StrictMCPConfig == nil || !*got.StrictMCPConfig || got.ClaudeOpts.MCPServers != nil || got.ClaudeOpts.StrictMCPConfig != nil {
		t.Errorf("MCP: request %v %v, claude opts %v %v", got.MCPServers, got.StrictMCPConfig, got.ClaudeOpts.MCPServers, got.ClaudeOpts.StrictMCPConfig)
	}
	if loose {
		t.Error("the caller's StrictMCPConfig was modified")
	}

	got, err = lockDown(aclio.Request{Provider: aclio.Claude, Dir: "/abs"})
	if err != nil || !slices.Equal(got.ClaudeOpts.AllowedTools, []string{"Read(./**)", "Grep(./**)"}) {
		t.Errorf("nil ClaudeOpts: %+v, %v", got.ClaudeOpts, err)
	}

	callerCodex := &codex.RunOpts{Sandbox: codex.SandboxDangerFull, TempDir: "/tmp/dbg", MCPServers: map[string]codex.MCPServer{"fs": {Command: "fs-server"}},
		Config: map[string]string{"model_provider": `"proxy"`, "model_providers.proxy.base_url": `"http://proxy/v1"`}}
	got, err = lockDown(aclio.Request{Provider: aclio.Codex, Dir: "/abs", CodexOpts: callerCodex})
	if err != nil {
		t.Fatal(err)
	}
	if got.CodexOpts.Sandbox != codex.SandboxReadOnly || got.CodexOpts.TempDir != "/tmp/dbg" || !got.CodexOpts.SkipGitRepoCheck ||
		!got.CodexOpts.IgnoreUserConfig || got.CodexOpts.MCPServers != nil {
		t.Errorf("codex opts = %+v", got.CodexOpts)
	}
	// The caller's Config overrides reach the run (they apply with
	// IgnoreUserConfig), and the caller's map is left as it was.
	if want := map[string]string{"model_provider": `"proxy"`, "model_providers.proxy.base_url": `"http://proxy/v1"`}; !maps.Equal(got.CodexOpts.Config, want) || !maps.Equal(callerCodex.Config, want) {
		t.Errorf("Config = %v, the caller's %v", got.CodexOpts.Config, callerCodex.Config)
	}
	if callerCodex.Sandbox != codex.SandboxDangerFull || callerCodex.IgnoreUserConfig || callerCodex.SkipGitRepoCheck || len(callerCodex.MCPServers) != 1 {
		t.Error("the caller's CodexOpts were modified")
	}
	got, err = lockDown(aclio.Request{Provider: aclio.Codex, Dir: "/abs", MCPServers: servers, StrictMCPConfig: &loose})
	if err != nil || got.MCPServers != nil || got.StrictMCPConfig != nil {
		t.Errorf("codex MCP: %v %v, %v", got.MCPServers, got.StrictMCPConfig, err)
	}

	if _, err := lockDown(aclio.Request{Provider: "gemini", Dir: "/abs"}); err == nil {
		t.Error("unknown provider should fail")
	}
}

func TestResponseSchemaAndDecode(t *testing.T) {
	s, err := ResponseSchema(preset.Blind(), jsonschema.DialectClaude)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(s)
	if !strings.Contains(string(raw), `"press"`) || strings.Contains(string(raw), `"click"`) {
		t.Errorf("blind schema offers the wrong actions: %s", raw)
	}

	var r Response
	err = json.Unmarshal([]byte(`{"taskComplete":false,"actions":[{"type":"press","data":{"key":"Tab"}}]}`), &r)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Actions) != 1 || r.Actions[0].Data != (action.Press{Key: "Tab"}) {
		t.Errorf("decoded = %+v", r)
	}
}

func TestExamplesFor(t *testing.T) {
	for _, p := range preset.Builtins() {
		for _, e := range ExamplesFor(p, DefaultExamples()) {
			for _, a := range e.Actions {
				if err := preset.Check(p, a); err != nil {
					t.Errorf("%s shows an example it can't follow: %v", p.Name, err)
				}
			}
		}
	}
	if len(ExamplesFor(preset.Blind(), DefaultExamples())) == 0 {
		t.Error("blind gets no examples")
	}
	for _, e := range DefaultExamples() {
		for _, a := range e.Actions {
			if err := action.Validate(a); err != nil {
				t.Errorf("example %q is invalid: %v", e.Situation, err)
			}
		}
	}
}

func TestRenderExamples(t *testing.T) {
	got := RenderExamples([]Example{{
		Situation: "pressing tab",
		Actions:   []action.Action{{Type: action.TypePress, Data: action.Press{Key: "Tab"}}},
		Why:       "it moves focus",
	}})
	want := `When pressing tab, the actions could be: [{"type":"press","data":{"key":"Tab"}}]. It moves focus.`
	if got != want {
		t.Errorf("RenderExamples =\n%s\nwant\n%s", got, want)
	}
}

// The prompt lists the link type, multi-select, details, aria-description,
// typing alerts, speech interrupt, symbol level and typing echo settings a
// preset changes from NVDA's defaults.
func TestNVDAKeyboardAndAnnotationSettingsInPrompt(t *testing.T) {
	p := preset.Blind()
	p.Name = "tuned"
	s := preset.NVDADefaults()
	s.ReportLinkType, s.ReportDetails, s.ReportAriaDescription = false, false, false
	s.AlertForSpellingErrors, s.BeepForLowercaseWithCapsLock = false, false
	s.SpeechInterruptForCharacters, s.SpeechInterruptForEnter = false, false
	s.ReportMultiSelect, s.SpeakCommandKeys, s.CapsLockNVDAKey = true, true, true
	s.InsertNVDAKey, s.NumpadInsertNVDAKey = false, false
	s.SymbolLevel, s.SpeakTypedCharacters, s.SpeakTypedWords = preset.NVDASymbolAll, preset.NVDAEchoOff, preset.NVDAEchoAlways
	p.NVDASettings = &s
	got, err := RenderInitial(initial(t, p))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`"same page" for a link into the page`, `"has details"`, "aria-descriptions while reading",
		`an error sound ("(sound: text error)")`,
		`NVDA announces "multi-select" for a list box`, "command keys' names as they are pressed",
		"A typed character doesn't cut NVDA's speech off", "Enter doesn't cut NVDA's speech off",
		"Caps Lock is one of NVDA's modifier keys: CapsLock+ is NVDA+, and Caps Lock pressed alone does nothing.",
		"Insert is no NVDA modifier key: it is a plain key that reaches the page, and Insert+ is Insert pressed, then the key",
		"The numpad's Insert (Numpad0 with Num Lock off) is no NVDA modifier key",
		"NVDA doesn't beep for a lowercase letter typed with Caps Lock on.",
		`NVDA's symbol level is "all"`, `NVDA's typed character echo is "off"`, `NVDA's typed word echo is "always"`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("prompt doesn't say %q", want)
		}
	}
	// The beep and the modifier key have their own lines, said once, not in
	// the announce lists.
	if n := strings.Count(got, "lowercase letter typed with Caps Lock on"); n != 1 {
		t.Errorf("the beep is said %d times, want 1", n)
	}
	if strings.Contains(got, "NVDA announces Caps Lock") {
		t.Error("Caps Lock as an NVDA key is in the announce list")
	}
	d := preset.NVDADefaults()
	d.SymbolLevel, d.SpeakTypedCharacters, d.SpeakTypedWords = "", "", ""                               // the defaults, written as ""
	d.SpellingErrorReport, d.MaxLineLength, d.LinesPerPage, d.MaxSelectionReportingLength = "", 0, 0, 0 // and as 0
	d.SymbolRepeatAnnounceThreshold = 0
	p.NVDASettings = &d
	if got, err := RenderInitial(initial(t, p)); err != nil || strings.Contains(got, "NVDA's settings here differ") {
		t.Errorf(`"" settings said to differ (err %v)`, err)
	}
}

// The mouse audio coordinates settings are explained when a preset turns them on.
func TestNVDAAudioCoordinatesSettingsInPrompt(t *testing.T) {
	p := preset.Blind()
	p.Name = "tuned"
	s := preset.NVDADefaults()
	s.AudioCoordinatesOnMouseMove, s.AudioCoordinatesDetectBrightness = true, true
	p.NVDASettings = &s
	got, err := RenderInitial(initial(t, p))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`a beep as the mouse pointer moves ("(sound: audio coordinates 550 Hz, left 42, right 42)"`,
		"volume following the brightness under the mouse pointer",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("prompt doesn't say %q", want)
		}
	}
}

// Report mouse shape changes is explained when a preset turns it on, and
// not by default.
func TestNVDAMouseShapeChangesInPrompt(t *testing.T) {
	const want = "the mouse pointer's shape as it changes"
	p := preset.Blind()
	p.Name = "tuned"
	s := preset.NVDADefaults()
	p.NVDASettings = &s
	got, err := RenderInitial(initial(t, p))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, want) {
		t.Errorf("prompt says %q with the setting off", want)
	}
	s.ReportMouseShapeChanges = true
	if got, err = RenderInitial(initial(t, p)); err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{want, `"Unknown cursor" over a link`} {
		if !strings.Contains(got, w) {
			t.Errorf("prompt doesn't say %q", w)
		}
	}
}

// The OneCore voices installed besides English's are in the prompt; none
// (the default), nothing is said of them.
func TestNVDAOneCoreVoiceLanguagesInPrompt(t *testing.T) {
	p := preset.Blind()
	p.Name = "tuned"
	s := preset.NVDADefaults()
	p.NVDASettings = &s
	got, err := RenderInitial(initial(t, p))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, "besides English (United States): while NVDA speaks") {
		t.Errorf("default settings: the prompt names OneCore voice languages")
	}
	s.OneCoreVoiceLanguages = []string{"fr-FR", "de-DE"}
	if got, err = RenderInitial(initial(t, p)); err != nil {
		t.Fatal(err)
	}
	if want := `Windows has OneCore voices for fr-FR, de-DE too, besides English (United States)`; !strings.Contains(got, want) {
		t.Errorf("prompt doesn't say %q", want)
	}
}

// Windows Sticky Keys on is in the prompt, with its lock and beeps; off (the
// default), nothing is said of it.
func TestNVDAStickyKeysInPrompt(t *testing.T) {
	p := preset.Blind()
	p.Name = "tuned"
	s := preset.NVDADefaults()
	p.NVDASettings = &s
	got, err := RenderInitial(initial(t, p))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, "Sticky Keys") {
		t.Errorf("default settings: the prompt names Sticky Keys")
	}
	s.StickyKeys = true
	if got, err = RenderInitial(initial(t, p)); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Windows Sticky Keys is on", "Alt and Windows (Command on a Mac) keep the latch", "(Insert, then T, is NVDA+T)", "locks, staying for every key", "(sound: sticky NVDA key beep 496 Hz)"} {
		if !strings.Contains(got, want) {
			t.Errorf("prompt doesn't say %q", want)
		}
	}
	s.StickyKeysLockModifiers, s.StickyKeysAudibleFeedback = false, false
	if got, err = RenderInitial(initial(t, p)); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "Pressed again, it is released.") || strings.Contains(got, "sticky NVDA key beep") {
		t.Errorf("no tri-state, no audible feedback: the prompt says otherwise")
	}
}

// reportRevisions, reportSpellingErrors2's sound, the line length, lines per page, selection reporting length, the
// cldr dictionary and simple review mode, off their defaults, are in the prompt; the browse mode guide gives the page
// size and selection length in effect.
func TestNVDAReadingSettingsInPrompt(t *testing.T) {
	p := preset.Blind()
	p.Name = "tuned"
	s := preset.NVDADefaults()
	s.ReportRevisions, s.CLDRSymbols, s.SimpleReviewMode = false, false, false
	s.SpellingErrorReport = preset.NVDASpellingSound
	s.MaxLineLength, s.LinesPerPage, s.MaxSelectionReportingLength = 60, 10, 100
	p.NVDASettings = &s
	got, err := RenderInitial(initial(t, p))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`inserted and deleted content ("inserted", "deleted") in browse mode`,
		`NVDA plays its error sound ("(sound: text error)") instead of saying "spelling error"`,
		"NVDA's browse mode lines hold at most 60 characters (100 by default)",
		"In browse mode Page Down / Page Up move 10 lines (25 by default).",
		"From 100 characters on (512 by default), NVDA says how many characters a selection has",
		"Simple review mode is off: NVDA+Numpad8 / 2 / 4 / 6 (NVDA+Shift+arrows on a laptop) walk the plain object tree",
		"NVDA's Unicode CLDR symbol dictionary is off",
		"PageDown / PageUp move 10 lines,",
		`"… unselected"; from 100 characters,`, `"127 characters selected"), Control+A`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("prompt doesn't say %q", want)
		}
	}
	if !strings.Contains(got, "NVDA doesn't announce") || !strings.Contains(got, "inserted and deleted content") {
		t.Error("revisions off not in the announce list")
	}
	// enableOnPageLoad off: the start page is in focus mode, the default.
	s = preset.NVDADefaults()
	s.EnableOnPageLoad = false
	p.NVDASettings = &s
	if got, err := RenderInitial(initial(t, p)); err != nil || !strings.Contains(got, `"Focus" is the default.`) ||
		!strings.Contains(got, "A page that loads, and the page you start on, start in focus mode, not browse mode.") ||
		strings.Contains(got, "NVDA puts the page you start on") {
		t.Errorf("enableOnPageLoad off: the start page's focus mode not in the prompt (err %v)", err)
	}
	// NVDA's 0 characters a line: no limit.
	s = preset.NVDADefaults()
	s.MaxLineLength = preset.NVDAMaxLineLengthUnbounded
	p.NVDASettings = &s
	if got, err := RenderInitial(initial(t, p)); err != nil || !strings.Contains(got, "NVDA's browse mode lines aren't split by length") {
		t.Errorf("no line length limit not in the prompt (err %v)", err)
	}
	// "Count repeated symbols from": another threshold, and 0 (off).
	s = preset.NVDADefaults()
	s.SymbolRepeatAnnounceThreshold = 2
	p.NVDASettings = &s
	if got, err := RenderInitial(initial(t, p)); err != nil || !strings.Contains(got, `NVDA counts runs of 2 or more of one symbol (4 by default; "Count repeated symbols from"; a lone`) {
		t.Errorf("repeated symbols threshold 2 not in the prompt (err %v)", err)
	}
	s.SymbolRepeatAnnounceThreshold = 1
	if got, err := RenderInitial(initial(t, p)); err != nil || !strings.Contains(got, `NVDA counts runs of 2 or more of one symbol`) || !strings.Contains(got, `("2 star")`) {
		t.Errorf("repeated symbols threshold 1 not read as 2 in the prompt (err %v)", err)
	}
	s.SymbolRepeatAnnounceThreshold = preset.NVDASymbolRepeatAnnounceOff
	if got, err := RenderInitial(initial(t, p)); err != nil || !strings.Contains(got, `NVDA's "Count repeated symbols from" is 0 (off; 4 by default)`) {
		t.Errorf("repeated symbols off not in the prompt (err %v)", err)
	}
	s = preset.NVDADefaults()
	s.SpellingErrorReport = preset.NVDASpellingSpeechAndSound
	p.NVDASettings = &s
	if got, err := RenderInitial(initial(t, p)); err != nil || !strings.Contains(got, `("(sound: text error)") before saying "spelling error"`) {
		t.Errorf("speech and sound not in the prompt (err %v)", err)
	}
	// With the defaults, the guide's own numbers.
	p.NVDASettings = nil
	if got, err := RenderInitial(initial(t, p)); err != nil || !strings.Contains(got, "PageDown / PageUp move 25 lines,") ||
		!strings.Contains(got, `"… unselected"; from 512 characters,`) || !strings.Contains(got, `"539 characters selected"), Control+A`) {
		t.Errorf("default page size and selection length not in the prompt (err %v)", err)
	}
}

// The prompt explains VoiceOver's hints and keys, and says when a preset
// turns the hints off.
func TestVoiceOverHintsInPrompt(t *testing.T) {
	p := preset.Blind()
	got, err := RenderInitial(initial(t, p))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "VO+Shift+N reads the hint again and VO+Shift+H the help tag") {
		t.Error("prompt doesn't explain VoiceOver's hint keys")
	}
	if !strings.Contains(got, "To enter this list, press Control-Option-Shift-Down Arrow.") {
		t.Error("prompt doesn't give a group's hint")
	}
	if !strings.Contains(got, "are currently on a button.") || !strings.Contains(got, "an image, inside of a list.") {
		t.Error("prompt doesn't say a hint starts with where the item is")
	}
	for _, want := range []string{`"a radio button,
1 of 3"`, `"To select or deselect this checkbox,`, `"To select this option, …"`, `"To choose this
menu item, …"`, `"This item is dimmed."`} {
		if !strings.Contains(got, want) {
			t.Errorf("prompt doesn't give VoiceOver's hint wording %q", want)
		}
	}
	for _, gone := range []string{"inside of web content", "To exit this web area"} {
		if strings.Contains(got, gone) {
			t.Errorf("prompt gives %q, which VoiceOver with Chrome doesn't say in a hint", gone)
		}
	}
	if strings.Contains(got, "VoiceOver's hints are off here") {
		t.Error("prompt says hints are off with them on")
	}
	p.VoiceOverHintsOff = true
	if got, err = RenderInitial(initial(t, p)); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "VoiceOver's hints are off here") {
		t.Error("prompt doesn't say hints are off")
	}

	// The help tag setting and phonetic characters, only when set.
	p = preset.Blind()
	if got, err = RenderInitial(initial(t, p)); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, "leaves out the item's help tag") || strings.Contains(got, "this item has a help tag") || strings.Contains(got, "single character it says here") {
		t.Error("prompt names a hints setting left at its default")
	}
	for tags, want := range map[preset.VoiceOverHelpTags]string{
		preset.VoiceOverHelpTagsDoNothing:         "leaves out the item's help tag",
		preset.VoiceOverHelpTagsSpeakNotification: `"this item has a help tag" in place of the item's help tag`,
	} {
		p.VoiceOverHelpTags = tags
		if got, err = RenderInitial(initial(t, p)); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(got, want) {
			t.Errorf("help tags %q: prompt doesn't say %q", tags, want)
		}
	}
	p.VoiceOverHelpTags = ""

	// "When an item has custom actions" (aria-actions), only when set.
	if got, err = RenderInitial(initial(t, p)); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, "custom actions (aria-actions) here") {
		t.Error("prompt names the custom actions setting at its default")
	}
	if !strings.Contains(got, `"Actions available" for an item with
aria-actions`) {
		t.Error("prompt doesn't give the custom actions hint")
	}
	for actions, want := range map[preset.VoiceOverCustomActions]string{
		preset.VoiceOverCustomActionsDoNothing: `leaves out "Actions available" for an item with custom actions (aria-actions) here`,
		preset.VoiceOverCustomActionsPlaySound: `plays "(sound: actions available)" in place of "Actions available"`,
	} {
		p.VoiceOverCustomActions = actions
		if got, err = RenderInitial(initial(t, p)); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(got, want) {
			t.Errorf("custom actions %q: prompt doesn't say %q", actions, want)
		}
	}
	p.VoiceOverHintsOff = true
	if got, err = RenderInitial(initial(t, p)); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, "custom actions (aria-actions) here") {
		t.Error("hints off: prompt names the custom actions setting")
	}
	p.VoiceOverHintsOff, p.VoiceOverCustomActions = false, ""

	// "When an item has more content", only when set, marked low
	// confidence; it isn't part of the hint, so the hints off keep it.
	if got, err = RenderInitial(initial(t, p)); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, `"When an item has more content" is`) {
		t.Error("prompt names the more content setting at its default")
	}
	for more, want := range map[preset.VoiceOverMoreContent]string{
		preset.VoiceOverMoreContentSpeakCustomContent: "",
		preset.VoiceOverMoreContentDoNothing:          `"When an item has more content" is Do Nothing here, which doesn't change what it says`,
		preset.VoiceOverMoreContentPlaySound:          `"When an item has more content" is Play Sound here, which doesn't change what it says`,
	} {
		p.VoiceOverMoreContent = more
		for _, off := range []bool{false, true} {
			p.VoiceOverHintsOff = off
			if got, err = RenderInitial(initial(t, p)); err != nil {
				t.Fatal(err)
			}
			if want == "" {
				if strings.Contains(got, `"When an item has more content" is`) {
					t.Errorf("more content %q: prompt names the setting", more)
				}
				continue
			}
			if !strings.Contains(got, want) || !strings.Contains(got, "still says it with the item (low confidence") ||
				!strings.Contains(got, "VO+Command+Slash reads it too") {
				t.Errorf("more content %q, hints off %v: prompt doesn't say %q, low confidence, and VO+Command+Slash", more, off, want)
			}
		}
	}
	p.VoiceOverHintsOff, p.VoiceOverMoreContent = false, ""

	// "Speak instructions for using the item in the VoiceOver cursor" off,
	// only then, and not with the hints off altogether.
	const noInstructions = "VoiceOver speaks no instructions here"
	if strings.Contains(got, noInstructions) {
		t.Error("prompt says instructions are off with them on")
	}
	p.VoiceOverInstructionsOff = true
	for _, tags := range preset.VoiceOverHelpTagsSettings() {
		p.VoiceOverHelpTags = tags
		if got, err = RenderInitial(initial(t, p)); err != nil {
			t.Fatal(err)
		}
		if tags == preset.VoiceOverHelpTagsDoNothing {
			// No instructions and no help tag: one line, no contradiction.
			if !strings.Contains(got, "VoiceOver speaks no hint after a pause here") ||
				strings.Contains(got, noInstructions) || strings.Contains(got, "only the item's help tag") ||
				strings.Contains(got, "leaves out the item's help tag") {
				t.Errorf("instructions off, help tags %q: prompt doesn't give the single no-hint line", tags)
			}
			continue
		}
		if !strings.Contains(got, noInstructions) || !strings.Contains(got, "only the item's help tag") ||
			strings.Contains(got, "speaks no hint after a pause") {
			t.Errorf("instructions off, help tags %q: prompt doesn't say so", tags)
		}
	}
	p.VoiceOverHintsOff = true
	if got, err = RenderInitial(initial(t, p)); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, noInstructions) || !strings.Contains(got, "VoiceOver's hints are off here") {
		t.Error("hints off: prompt names instructions off instead of the hints off")
	}
	p.VoiceOverHintsOff, p.VoiceOverInstructionsOff, p.VoiceOverHelpTags = false, false, ""
	p.VoiceOverPhoneticCharacters = true
	if got, err = RenderInitial(initial(t, p)); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, `"a alpha"`) {
		t.Error("prompt doesn't say VoiceOver appends phonetic words")
	}
}

// The prompt explains VO+V's Verbosity rotor, and names VoiceOver's text
// verbosity settings a preset sets apart from the defaults, only then.
func TestVoiceOverTextVerbosityInPrompt(t *testing.T) {
	p := preset.Blind()
	got, err := RenderInitial(initial(t, p))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "VO+V opens VoiceOver's Verbosity rotor") {
		t.Error("prompt doesn't explain VO+V")
	}
	if strings.Contains(got, "VoiceOver's verbosity settings here differ") {
		t.Error("prompt names text verbosity settings at their defaults")
	}
	p.VoiceOverPunctuation = preset.VoiceOverPunctuationAll
	p.VoiceOverTypingEcho = preset.VoiceOverTypingWords
	p.VoiceOverCapitals = preset.VoiceOverCapitalsSpeakCap
	p.VoiceOverDeleting = preset.VoiceOverDeletingDoNothing
	p.VoiceOverLinks = preset.VoiceOverLinksDoNothing
	p.VoiceOverTextAttributes = preset.VoiceOverTextAttributesSpeak
	p.VoiceOverRepeatedPunctuation = preset.VoiceOverRepeatedPunctuationCount
	p.VoiceOverRepeatedSpaces = preset.VoiceOverRepeatedSpacesCount
	p.VoiceOverIndentation = preset.VoiceOverIndentationLevel
	p.VoiceOverMovingCursor = preset.VoiceOverMovingCursorRight
	p.VoiceOverMisspelled = preset.VoiceOverMisspelledSpeak
	p.VoiceOverNumbers = preset.VoiceOverNumbersDigits
	p.VoiceOverSpeechVerbosity = preset.VoiceOverSpeechVerbosityLow
	p.VoiceOverControlVerbosity = map[string]preset.VoiceOverControlSetting{
		preset.VoiceOverControlCheckbox:    {Verbosity: preset.VoiceOverControlCustom, Order: []preset.VoiceOverSpeechPart{preset.VoiceOverPartStatus, preset.VoiceOverPartName, preset.VoiceOverPartRole}}, // role: the alias of type
		preset.VoiceOverControlLink:        {Verbosity: preset.VoiceOverControlMedium},
		preset.VoiceOverControlHeading:     {Verbosity: preset.VoiceOverControlCustom, Order: []preset.VoiceOverSpeechPart{preset.VoiceOverPartType, preset.VoiceOverPartName}},
		preset.VoiceOverControlImage:       {Verbosity: preset.VoiceOverControlLow},
		preset.VoiceOverControlRadioButton: {Verbosity: preset.VoiceOverControlLow},
		preset.VoiceOverControlText:        {Verbosity: preset.VoiceOverControlLow},
		preset.VoiceOverControlTable:       {Verbosity: preset.VoiceOverControlMedium},
	}
	if got, err = RenderInitial(initial(t, p)); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"VoiceOver's verbosity settings here differ from its defaults.",
		`VoiceOver's default speech verbosity is "low", but this simulation speaks as at "high"`,
		`VoiceOver speaks a checkbox in a custom order (Additional options): status, name, type (VoiceOver's parts: name, status, content, type)`,
		`VoiceOver's speech verbosity for a link is "medium" (Additional options), but this simulation speaks it as at "high"`,
		`VoiceOver speaks a heading in a custom order (Additional options): type, name (VoiceOver's parts`,
		`VoiceOver's speech verbosity for an image is "low" (Additional options)`,
		`VoiceOver's speech verbosity for a radio button is "low" (Additional options), but this simulation speaks it as at "high" but for its selection state ("selected" / "unselected"), which VoiceOver leaves out at Low`,
		`VoiceOver's speech verbosity for text (static text said without a role word) is "low" (Additional options), but this simulation speaks it as at "high" but for "clickable", which VoiceOver leaves out at Low`,
		`for a control at Default, doesn't say a radio button's selection state`,
		`VoiceOver's table verbosity is "medium" (Additional options): VO+ArrowRight / VO+ArrowLeft pass over a table's blank columns`,
		`Below High, unless the table level of Additional options is High, VO+ArrowRight / VO+ArrowLeft pass over a table's blank columns`,
		"VoiceOver's punctuation level is All here",
		`VoiceOver's typing echo is "words"`,
		`VoiceOver says "cap" before a capital letter`,
		"VoiceOver doesn't say the text you delete",
		`don't say "link" before a link's text`,
		`VoiceOver says the text attributes that changed`,
		`"3 exclamation points"`,
		`repeated spaces inside text as a count ("4 spaces")`,
		`"indent level 1"`,
		`the character (after a word move, the word) to the right of the caret`,
		`VoiceOver says "misspelled" before a misspelled word`,
		`VoiceOver reads numbers as digits ("123" is "1 2 3")`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("prompt lacks %q", want)
		}
	}
	// The defaults, set explicitly, are no difference.
	p.VoiceOverPunctuation = preset.VoiceOverPunctuationSome
	p.VoiceOverTypingEcho = preset.VoiceOverTypingCharactersAndWords
	p.VoiceOverCapitals = preset.VoiceOverCapitalsChangePitch
	p.VoiceOverDeleting = preset.VoiceOverDeletingChangePitch
	p.VoiceOverLinks = preset.VoiceOverLinksSpeak
	p.VoiceOverTextAttributes = preset.VoiceOverTextAttributesDoNothing
	p.VoiceOverRepeatedPunctuation = preset.VoiceOverRepeatedPunctuationAlways
	p.VoiceOverRepeatedSpaces = preset.VoiceOverRepeatedSpacesDoNothing
	p.VoiceOverIndentation = preset.VoiceOverIndentationDoNothing
	p.VoiceOverMovingCursor = preset.VoiceOverMovingCursorPassed
	p.VoiceOverMisspelled = preset.VoiceOverMisspelledDoNothing
	p.VoiceOverNumbers = preset.VoiceOverNumbersWords
	p.VoiceOverSpeechVerbosity = preset.VoiceOverSpeechVerbosityHigh
	p.VoiceOverControlVerbosity = map[string]preset.VoiceOverControlSetting{
		preset.VoiceOverControlCheckbox: {Verbosity: preset.VoiceOverControlDefault},
		preset.VoiceOverControlLink:     {Verbosity: preset.VoiceOverControlHigh},
	}
	if got, err = RenderInitial(initial(t, p)); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, "VoiceOver's verbosity settings here differ") {
		t.Error("prompt names the default text verbosity settings as a difference")
	}
	// Deleting Text at Speak says "deleting" before the deleted text.
	p.VoiceOverDeleting = preset.VoiceOverDeletingSpeak
	if got, err = RenderInitial(initial(t, p)); err != nil {
		t.Fatal(err)
	}
	if want := `VoiceOver says "deleting" before the text you delete in a field ("deleting", "c").`; !strings.Contains(got, want) {
		t.Errorf("prompt lacks %q", want)
	}
	// Change Pitch for links and misspelled words, Do Nothing for capitals:
	// the pitch markers said, or their absence.
	p.VoiceOverLinks = preset.VoiceOverLinksChangePitch
	p.VoiceOverMisspelled = preset.VoiceOverMisspelledChangePitch
	p.VoiceOverCapitals = preset.VoiceOverCapitalsDoNothing
	if got, err = RenderInitial(initial(t, p)); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`"(different pitch)" just before it marks the link`,
		`"(lower pitch)" just before the word`,
		`VoiceOver gives a capital letter no cue: no "(higher pitch)" before it.`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("prompt lacks %q", want)
		}
	}
	if strings.Contains(got, `don't say "link" before a link's text`) {
		t.Error(`prompt says Change Pitch links have nothing before them`)
	}
}

// The prompt names VoiceOver's announcement settings for changes under its
// cursor only when a preset sets them apart from the defaults.
func TestVoiceOverAnnounceSettingsInPrompt(t *testing.T) {
	const intro = "VoiceOver's announcement settings here differ from its defaults."
	p := preset.Blind()
	got, err := RenderInitial(initial(t, p))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, intro) {
		t.Error("prompt names announcement settings at their defaults")
	}
	p.VoiceOverStatusChanges = preset.VoiceOverStatusDoNothing
	p.VoiceOverProgressChanges = preset.VoiceOverProgressPlayTone
	p.VoiceOverRowChanges = preset.VoiceOverRowsDoNothing
	if got, err = RenderInitial(initial(t, p)); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		intro,
		"doesn't say the text of a status under its cursor",
		`plays "(sound: progress tone)"`,
		"says nothing when the number of rows",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("prompt lacks %q", want)
		}
	}
	// The defaults, set explicitly, are no difference.
	p.VoiceOverStatusChanges = preset.VoiceOverStatusSpeakText
	p.VoiceOverProgressChanges = preset.VoiceOverProgressSpeakUpdate
	p.VoiceOverRowChanges = preset.VoiceOverRowsSpeakUpdate
	p.VoiceOverSizeUnits = preset.VoiceOverSizeInches
	if got, err = RenderInitial(initial(t, p)); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, intro) {
		t.Error("prompt names the default announcement settings as a difference")
	}
	// The keys pressed, a table row's header and text in dialog boxes are
	// announcement settings too.
	for _, c := range []struct {
		set  func(*preset.Preset)
		want string
	}{
		{func(p *preset.Preset) { p.VoiceOverTableRowHeaderOff = true }, "column header as it moves across a table row"},
		{func(p *preset.Preset) { p.VoiceOverCapsLockOff = true }, `doesn't say "caps lock on"`},
		{func(p *preset.Preset) { p.VoiceOverDialogTextOff = true }, `doesn't automatically speak text in dialog boxes`},
		{func(p *preset.Preset) { p.VoiceOverModifierKeys = true }, `"shift", "control", "option" (Alt), "command" (Meta)`},
		{func(p *preset.Preset) { p.VoiceOverSpeakUnderMouseOff = true }, `doesn't speak the text under the mouse`},
		{func(p *preset.Preset) { p.VoiceOverSizeUnits = preset.VoiceOverSizePoints }, `speaks size and position in points, not inches`},
		{func(p *preset.Preset) { p.VoiceOverSizeUnits = preset.VoiceOverSizeMillimeters }, `"Insertion point is 50 millimeters right`},
	} {
		p := preset.Blind()
		c.set(&p)
		got, err := RenderInitial(initial(t, p))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(got, intro) || !strings.Contains(got, c.want) {
			t.Errorf("prompt lacks %q", c.want)
		}
	}
}

// The prompt says VoiceOver's sound effects are muted only when a preset
// turns on "Mute sound effects".
func TestVoiceOverMuteSoundsInPrompt(t *testing.T) {
	const want = `VoiceOver's sound effects are muted here`
	p := preset.Blind()
	got, err := RenderInitial(initial(t, p))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, want) {
		t.Error("prompt says sound effects are muted at the default")
	}
	p.VoiceOverMuteSounds = true
	if got, err = RenderInitial(initial(t, p)); err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{want, "VO+ArrowRight past the last item says nothing", "Its speech is unchanged", "NVDA's sounds and beeps still"} {
		if !strings.Contains(got, w) {
			t.Errorf("prompt lacks %q", w)
		}
	}
}

// The prompt says Caps Lock is a VoiceOver modifier only when a preset's
// VoiceOverModifier includes it and NVDA's CapsLockNVDAKey doesn't keep it.
func TestVoiceOverModifierInPrompt(t *testing.T) {
	const want = `Caps Lock is one of VoiceOver's modifier keys here`
	for _, c := range []struct {
		m       preset.VoiceOverModifier
		nvdaKey bool
		in      bool
	}{
		{"", false, false},
		{preset.VoiceOverModifierControlOption, false, false},
		{preset.VoiceOverModifierEither, false, true},
		{preset.VoiceOverModifierCapsLock, false, true},
		{preset.VoiceOverModifierEither, true, false},
	} {
		p := preset.Blind()
		p.VoiceOverModifier = c.m
		if c.nvdaKey {
			s := preset.NVDADefaults()
			s.CapsLockNVDAKey = true
			p.NVDASettings = &s
		}
		got, err := RenderInitial(initial(t, p))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(got, want) != c.in {
			t.Errorf("%q, CapsLockNVDAKey %v: prompt says Caps Lock is VoiceOver's %v, want %v", c.m, c.nvdaKey, !c.in, c.in)
		}
		if c.in && !strings.Contains(got, "CapsLock+<key> is VO+<key>") {
			t.Errorf("%q: prompt lacks CapsLock+ as VO+", c.m)
		}
	}
}

// The prompt says native dropdowns take a Mac's keys only when a preset
// turns on VoiceOverMacSelectKeys.
func TestVoiceOverMacSelectKeysInPrompt(t *testing.T) {
	const want = "take a Mac's keys here"
	p := preset.Blind()
	got, err := RenderInitial(initial(t, p))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, want) {
		t.Error("prompt says dropdowns take a Mac's keys at the default")
	}
	p.VoiceOverMacSelectKeys = true
	if got, err = RenderInitial(initial(t, p)); err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{want, `"menu, 3 items, Medium, checkmark"`, "the value stays until you choose an option", "NVDA hears the same page"} {
		if !strings.Contains(got, w) {
			t.Errorf("prompt lacks %q", w)
		}
	}
}

// The prompt describes the Mac's Colors panel only when a preset turns on
// VoiceOverMacColorPanel.
func TestVoiceOverMacColorPanelInPrompt(t *testing.T) {
	const want = "AppKit's Colors panel"
	p := preset.Blind()
	got, err := RenderInitial(initial(t, p))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, want) {
		t.Error("prompt describes the Mac's Colors panel at the default")
	}
	p.VoiceOverMacColorPanel = true
	if got, err = RenderInitial(initial(t, p)); err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{want, "no OK and no Cancel", "fires `input`", "fires `change`", "Command+W", "NVDA hears the same panel and page"} {
		if !strings.Contains(got, w) {
			t.Errorf("prompt lacks %q", w)
		}
	}
}

// The prompt describes the Mac's print preview only when a preset turns on
// VoiceOverMacPrintPreview.
func TestVoiceOverMacPrintPreviewInPrompt(t *testing.T) {
	const want = "Chrome's print preview is the Mac's here"
	p := preset.Blind()
	got, err := RenderInitial(initial(t, p))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, want) {
		t.Error("prompt describes the Mac's print preview at the default")
	}
	p.VoiceOverMacPrintPreview = true
	if got, err = RenderInitial(initial(t, p)); err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{want, `"Save as PDF"`, `"Save", "button"`, "Cancel comes before Save", "NVDA hears the same dialog"} {
		if !strings.Contains(got, w) {
			t.Errorf("prompt lacks %q", w)
		}
	}
}

// The prompt says VoiceOver doesn't switch voices only when a preset turns
// "Detect Languages" off; the guide tells of the markers either way.
func TestVoiceOverDetectLanguagesInPrompt(t *testing.T) {
	const want = `VoiceOver's "Detect Languages" is off here`
	p := preset.Blind()
	got, err := RenderInitial(initial(t, p))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, want) {
		t.Error("prompt says Detect Languages is off at the default")
	}
	if !strings.Contains(got, `"(voice: French)"`) {
		t.Error("prompt doesn't tell of VoiceOver's voice changes")
	}
	p.VoiceOverDetectLanguagesOff = true
	if got, err = RenderInitial(initial(t, p)); err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{want, `no "(voice: …)" markers`, "NVDA's language switching is unchanged"} {
		if !strings.Contains(got, w) {
			t.Errorf("prompt lacks %q", w)
		}
	}
}

// The prompt says which language VoiceOver speaks (Preset.VoiceOverLocale), in
// the locale's own words; English, British included, gets no note.
func TestVoiceOverLocaleInPrompt(t *testing.T) {
	load := func(code string) *voiceoverlocale.Locale {
		t.Helper()
		l, err := voiceoverlocale.Load(voiceoverlocale.Files{Code: code, Strings: []byte(`<translationbundle lang="` + code + `">
<translation id="3557673793733683882">TITLE <ph name="HEADING_LEVEL" /></translation>
<translation id="3040011195152428237">LINK</translation>
<translation id="7740050170769002709">PAGE</translation>
</translationbundle>`)})
		if err != nil {
			t.Fatal(err)
		}
		return l
	}
	nvda, err := nvdalocale.Load(nvdalocale.Files{Code: "fr"}, nvdalocale.Files{Code: "en", Symbols: []byte("symbols:\n&\tand\tsome\n")})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ code, name, voice string }{
		{"de", "German", "German"}, {"pt-BR", "Brazilian Portuguese", "Portuguese"}, {"iw", "Hebrew", "Hebrew"},
		{"zh-CN", "Simplified Chinese", "Chinese"}, {"zh-TW", "Traditional Chinese", "Chinese"}, {"sr-Latn", "Serbian (Latin)", "Serbian"},
	} {
		p := preset.Blind()
		p.VoiceOverLocale, p.NVDALocale, p.VoiceOverDetectLanguagesOff = load(c.code), nvda, true
		got, err := RenderInitial(initial(t, p))
		if err != nil {
			t.Fatal(err)
		}
		for _, w := range []string{"VoiceOver speaks " + c.name + " here", `(Chrome's "` + c.code + `" locale)`, `"TITLE 2" for a heading level 2`, `"LINK" for a link`,
			`"button" for a button`, `"PAGE" for the page`, `"(voice: ` + c.voice + `)" marks it`, "(" + c.name + ") voice", "VoiceOver speaks " + c.name + ". The page's own text"} {
			if !strings.Contains(got, w) {
				t.Errorf("%s VoiceOver's prompt lacks %q", c.code, w)
			}
		}
	}
	for _, loc := range []*voiceoverlocale.Locale{nil, load("en-GB")} {
		p := preset.Blind()
		p.VoiceOverLocale = loc
		if got, err := RenderInitial(initial(t, p)); err != nil || strings.Contains(got, "as on a Mac set to it") {
			t.Errorf("an English VoiceOver's prompt has a language note (err %v)", err)
		}
	}
}

// The prompt names VoiceOver's Web > Navigation settings a preset sets to
// something other than VoiceOver's defaults, and only those.
func TestVoiceOverWebNavigationInPrompt(t *testing.T) {
	p := preset.Blind()
	got, err := RenderInitial(initial(t, p))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, "VoiceOver's web navigation settings here differ") {
		t.Error("prompt names web navigation settings at their defaults")
	}
	p.VoiceOverNavigateImages = preset.VoiceOverImagesWithDescriptions
	if got, err = RenderInitial(initial(t, p)); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, "VoiceOver's web navigation settings here differ") {
		t.Error("prompt names With Descriptions, the default, as a difference")
	}
	p.VoiceOverWebRotor = preset.VoiceOverRotorDefault()
	if got, err = RenderInitial(initial(t, p)); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, "VoiceOver's web navigation settings here differ") {
		t.Error("prompt names the default Web Rotor as a difference")
	}
	for _, c := range []struct {
		set  func(*preset.Preset)
		want string
	}{
		{func(p *preset.Preset) { p.VoiceOverNavigateImages = preset.VoiceOverImagesNever }, `"Navigate Images" is "never"`},
		{func(p *preset.Preset) { p.VoiceOverNavigateImages = preset.VoiceOverImagesAlways }, `neither alt text nor a src (an unlabelled <svg>, role="img" on a <div>), said as "image"`},
		{func(p *preset.Preset) { p.VoiceOverWebAnnouncementsOff = true }, "VoiceOver's web announcements are off"},
		{func(p *preset.Preset) { p.VoiceOverRowColumnNumbersOff = true }, "VO+Shift+T still says them"},
		{func(p *preset.Preset) { p.VoiceOverGroupTableItems = true }, "VoiceOver's table item grouping is on"},
		{func(p *preset.Preset) { p.VoiceOverAlwaysAllowKeyboardNav = true }, "VoiceOver always allows keyboard commands to navigate websites"},
		{func(p *preset.Preset) { p.VoiceOverNavigateBy = preset.VoiceOverNavigateGrouping }, "VoiceOver navigates webpages by grouping items"},
		{func(p *preset.Preset) {
			p.VoiceOverWebRotor = []preset.VoiceOverRotorList{preset.VoiceOverRotorImages, preset.VoiceOverRotorHeadings}
		}, "has these lists, in this order: Images, Headings"},
	} {
		p := preset.Blind()
		c.set(&p)
		got, err := RenderInitial(initial(t, p))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(got, "VoiceOver's web navigation settings here differ from its defaults.") || !strings.Contains(got, c.want) {
			t.Errorf("prompt lacks %q", c.want)
		}
	}
}

// The prompt names VoiceOver Utility's Navigation settings a preset sets to
// something other than the defaults, and only those.
func TestVoiceOverNavigationInPrompt(t *testing.T) {
	p := preset.Blind()
	p.VoiceOverGrouping = preset.VoiceOverGroupingStandard
	p.VoiceOverMousePointer = preset.VoiceOverPointerIgnores
	p.VoiceOverInitialPosition = preset.VoiceOverInitialFocused
	got, err := RenderInitial(initial(t, p))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, "VoiceOver's navigation settings here differ") {
		t.Error("prompt names navigation settings at their defaults")
	}
	for _, c := range []struct {
		set  func(*preset.Preset)
		want string
	}{
		{func(p *preset.Preset) { p.VoiceOverInitialPosition = preset.VoiceOverInitialFirstItem }, "initial position is the first item in the window"},
		{func(p *preset.Preset) { p.VoiceOverGrouping = preset.VoiceOverGroupingBookend }, `"end of" its role ("end of list")`},
		{func(p *preset.Preset) { p.VoiceOverGrouping = preset.VoiceOverGroupingAnnounce }, `"out of" its role ("out of list")`},
		{func(p *preset.Preset) { p.VoiceOverGrouping = preset.VoiceOverGroupingIgnore }, `grouping behavior is "ignore groups"`},
		{func(p *preset.Preset) { p.VoiceOverCursorTrackingOff = true }, "each tab starts with cursor tracking off"},
		{func(p *preset.Preset) { p.VoiceOverMousePointer = preset.VoiceOverPointerFollows }, "mouse pointer follows its cursor"},
		{func(p *preset.Preset) { p.VoiceOverMousePointer = preset.VoiceOverPointerMoves }, "mouse pointer moves its cursor"},
		{func(p *preset.Preset) { p.VoiceOverCursorWrapping = true }, "cursor wrapping is on"},
		{func(p *preset.Preset) { p.VoiceOverSkipRedundantLabels = true }, "skips redundant labels"},
		{func(p *preset.Preset) { p.VoiceOverTabInteractOff = true }, "doesn't interact automatically when Tab focuses"},
		{func(p *preset.Preset) { p.VoiceOverFastSearching = true }, "fast searching is on, on the left Command key"},
		{func(p *preset.Preset) {
			p.VoiceOverFastSearching, p.VoiceOverFastSearchKey = true, preset.VoiceOverFastSearchRight
		}, "fast searching is on, on the right Command key"},
	} {
		p := preset.Blind()
		c.set(&p)
		got, err := RenderInitial(initial(t, p))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(got, "VoiceOver's navigation settings here differ from its defaults.") || !strings.Contains(got, c.want) {
			t.Errorf("prompt lacks %q", c.want)
		}
	}
}

// The prompt says what VoiceOver says when a page loads, and when a preset
// turns on its webpage summary or automatic speaking.
func TestVoiceOverPageLoadInPrompt(t *testing.T) {
	p := preset.Blind()
	got, err := RenderInitial(initial(t, p))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, `its title, then "web content"`) {
		t.Error("prompt doesn't say what VoiceOver says on page load")
	}
	if strings.Contains(got, "webpage summary is on") || strings.Contains(got, "automatically speaks the webpage") {
		t.Error("prompt says a page load setting is on with both off")
	}
	p.VoiceOverSpeakSummary, p.VoiceOverAutoSpeak = true, true
	if got, err = RenderInitial(initial(t, p)); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "VoiceOver's webpage summary is on here") {
		t.Error("prompt doesn't say the webpage summary is on")
	}
	if !strings.Contains(got, "VoiceOver automatically speaks the webpage here") {
		t.Error("prompt doesn't say VoiceOver speaks the webpage")
	}
}

// The prompt says VoiceOver speaks a slow page's progress, and when a preset
// sets "While a webpage loads" to Play Tone or Do Nothing.
func TestVoiceOverPageLoadingInPrompt(t *testing.T) {
	p := preset.Blind()
	got, err := RenderInitial(initial(t, p))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, `"40 percent loaded"`) {
		t.Error("prompt doesn't say VoiceOver speaks a slow page's progress")
	}
	if strings.Contains(got, "page loading tone") || strings.Contains(got, "VoiceOver says nothing here") {
		t.Error("prompt names a non-default page loading setting at the default")
	}
	p.VoiceOverPageLoading = preset.VoiceOverPageLoadingPlayTone
	if got, err = RenderInitial(initial(t, p)); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, `VoiceOver plays a tone here, "(sound: page loading tone)"`) {
		t.Error("prompt doesn't say VoiceOver plays a tone while a page loads")
	}
	p.VoiceOverPageLoading = preset.VoiceOverPageLoadingDoNothing
	if got, err = RenderInitial(initial(t, p)); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "While a page loads, VoiceOver says nothing here") {
		t.Error("prompt doesn't say VoiceOver says nothing while a page loads")
	}
}

// The prompt says when a preset sets VoiceOver's punctuation level to All
// or None, and nothing extra at Some, the default.
func TestVoiceOverPunctuationInPrompt(t *testing.T) {
	p := preset.Blind()
	got, err := RenderInitial(initial(t, p))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, "VoiceOver's punctuation level is") {
		t.Error("prompt names a punctuation level at the default")
	}
	for level, want := range map[preset.VoiceOverPunctuation]string{
		preset.VoiceOverPunctuationAll:  "VoiceOver's punctuation level is All here",
		preset.VoiceOverPunctuationNone: "VoiceOver's punctuation level is None here",
	} {
		p.VoiceOverPunctuation = level
		if got, err = RenderInitial(initial(t, p)); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(got, want) {
			t.Errorf("prompt doesn't say %q", want)
		}
	}
	// A custom punctuation group: its base and each entry's action, and the
	// groups the Verbosity rotor offers.
	p.VoiceOverPunctuationGroups = []preset.VoiceOverPunctuationGroup{
		{Name: "Code", Base: preset.VoiceOverPunctuationAll, Entries: []preset.VoiceOverPunctuationEntry{
			{Symbol: "*", Action: preset.VoiceOverPunctuationReplace, Replacement: "star"},
			{Symbol: "!", Action: preset.VoiceOverPunctuationRemove},
			{Symbol: "?", Action: preset.VoiceOverPunctuationIgnore},
		}},
		{Name: "Email"},
	}
	p.VoiceOverPunctuation = "Code"
	if got, err = RenderInitial(initial(t, p)); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`VoiceOver's punctuation is the custom group "Code" here, based on All`,
		`"*" is said as "star"`, `"!" is removed`, `"?" is ignored (left unnamed, as written)`,
		`lists the custom punctuation groups "Code", "Email" after None`} {
		if !strings.Contains(got, want) {
			t.Errorf("prompt doesn't say %q", want)
		}
	}
	p.VoiceOverPunctuation = ""
	if got, err = RenderInitial(initial(t, p)); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, "VoiceOver's punctuation is the custom group") || !strings.Contains(got, `groups "Code", "Email" after None`) {
		t.Error("prompt at Some with groups: wants the rotor's groups alone")
	}
}

// The prompt names VoiceOver's pronunciation substitutions when a preset
// sets them, and says nothing of them otherwise.
func TestVoiceOverPronunciationInPrompt(t *testing.T) {
	p := preset.Blind()
	got, err := RenderInitial(initial(t, p))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, "pronunciation substitutions") {
		t.Error("prompt names pronunciation substitutions without any")
	}
	p.VoiceOverPronunciations = []preset.VoiceOverPronunciation{
		{Text: "FAQ", Substitution: "frequently asked questions"},
		{Text: "wifi", Substitution: "why fye", IgnoreCase: true},
	}
	if got, err = RenderInitial(initial(t, p)); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"VoiceOver has pronunciation substitutions here",
		`"FAQ" is said as "frequently asked questions"`, `"wifi" is said as "why fye" (ignoring case)`,
		"NVDA reads it as written"} {
		if !strings.Contains(got, want) {
			t.Errorf("prompt doesn't say %q", want)
		}
	}
}

// The prompt lists VoiceOver's interaction keys where keys may be pressed.
func TestVoiceOverInteractionKeysInPrompt(t *testing.T) {
	p := preset.Blind()
	if !preset.Allows(p, action.TypePress) {
		t.Skip("the Blind preset doesn't allow pressing keys")
	}
	got, err := RenderInitial(initial(t, p))
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"VO+Shift+Space", "VO+Return", "VO+Backslash", "VO+Command+Slash", "VO+Shift+L", "VO+Command+Space", "VO+Shift+Escape", "Actions menu",
		// Interacting with a slider, stepper or text field.
		"also interacts with a slider, stepper", "out of slider", "next / previous word", "Start text selection"} {
		if !strings.Contains(got, key) {
			t.Errorf("prompt doesn't mention %s", key)
		}
	}
}

// NVDA's math settings off their defaults are in the prompt: MathCAT's
// speech style, verbosity, beeps and navigation; the rate alone, which
// says no other words, isn't.
func TestNVDAMathSettingsInPrompt(t *testing.T) {
	p := preset.Blind()
	p.Name = "math"
	s := preset.NVDADefaults()
	s.Math.SpeechStyles = map[string]string{"en": "SimpleSpeak"}
	s.Math.Verbosity, s.Math.SpeechSound, s.Math.Overview = preset.NVDAMathVerbose, preset.NVDAMathBeep, true
	s.Math.NavMode, s.Math.CopyAs = preset.NVDAMathSimple, preset.NVDAMathCopySpeech
	p.NVDASettings = &s
	got, err := RenderInitial(initial(t, p))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"NVDA speaks math (MathCAT) with speech style SimpleSpeak, verbosity Verbose",
		`NVDA beeps before and after math's speech ("(sound: math start beep)", "(sound: math end beep)").`,
		"NVDA+Alt+M's math navigation runs with navigation mode Simple, Control+C copying as Speech, describing an equation",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("prompt doesn't say %q", want)
		}
	}
	s = preset.NVDADefaults()
	s.Math.MathRate = 50
	p.NVDASettings = &s
	if got, err := RenderInitial(initial(t, p)); err != nil || strings.Contains(got, "NVDA's settings here differ") {
		t.Errorf("the math rate alone said to differ (err %v)", err)
	}
}

// The prompt names a VoiceOver User command set's inputs, and nothing for
// the Built-in one.
func TestVoiceOverActivitiesInPrompt(t *testing.T) {
	p := preset.Blind()
	got, err := RenderInitial(initial(t, p))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, "VoiceOver has activities") {
		t.Error("prompt names activities for a preset with none")
	}
	off := false
	p.VoiceOverActivities = []preset.VoiceOverActivity{
		{Name: "Docs", Websites: []string{"https://example.com"}, Punctuation: preset.VoiceOverPunctuationAll, Hints: &off},
		{Name: "Quiet", TypingEcho: preset.VoiceOverTypingNothing, StatusChanges: preset.VoiceOverStatusDoNothing, DialogText: &off,
			ControlVerbosity: map[string]preset.VoiceOverControlSetting{preset.VoiceOverControlCheckbox: {Verbosity: preset.VoiceOverControlLow}}},
	}
	if got, err = RenderInitial(initial(t, p)); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"VoiceOver has activities", `"Docs" is in force on https://example.com and sets Punctuation, Hints`,
		`"Quiet" is in force on no website (VO+X chooses it) and sets TypingEcho, ControlVerbosity, DialogText, StatusChanges`, `VoiceOver's own settings above ("Default")`,
		"switching to a website's activity, VoiceOver says the activity's name", "not at Low speech verbosity",
		"leaving the site for its own settings says nothing",
		"VO+X opens the Activity Chooser", "VO+X+X switches to the previous activity", "NVDA is unaffected"} {
		if !strings.Contains(got, want) {
			t.Errorf("prompt lacks %q", want)
		}
	}
	if strings.Contains(got, "saying nothing as it switches") {
		t.Error("prompt says a switch to a website's activity is silent")
	}
}

func TestVoiceOverCommandsInPrompt(t *testing.T) {
	p := preset.Blind()
	got, err := RenderInitial(initial(t, p))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, "VoiceOver uses its User command set") {
		t.Error("prompt names a User command set for the Built-in one")
	}
	p.VoiceOverCommands = []preset.VoiceOverCommandAssignment{
		{Command: "Find the next heading", Input: preset.VoiceOverInputQuickNav, Key: "y"},
		{Command: "Open the VoiceOver rotor", Input: preset.VoiceOverInputOptionKey, Key: "Option+R"},
	}
	if got, err = RenderInitial(initial(t, p)); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"VoiceOver uses its User command set", `the Quick Nav key y runs "Find the next heading"`,
		`the Option-key command Option+R runs "Open the VoiceOver rotor" while Option-key commands are on (off until VO+Shift+K turns them on), pressed with the right Option key`, "a bare Option+ or Alt+ is the left key", "neither the page nor NVDA"} {
		if !strings.Contains(got, want) {
			t.Errorf("prompt lacks %q", want)
		}
	}
	// Braille Keyboard Input (VO+Y, macOS 26) is named, with its dots.
	if !strings.Contains(got, "VO+Y turns VoiceOver's Braille Keyboard Input on or off") || !strings.Contains(got, "f d s j k l a ;") {
		t.Error("prompt lacks Braille Keyboard Input")
	}

	// VoiceOver Utility's Commands > Quick Nav options: the defaults say
	// nothing; each other value is described.
	if strings.Contains(got, "Quick Nav options here differ") {
		t.Error("prompt names Quick Nav options for the defaults")
	}
	for _, c := range []struct {
		set  func(*preset.Preset)
		want []string
	}{
		{func(p *preset.Preset) { p.VoiceOverQuickNavTypingOff = true }, []string{"doesn't always allow typing in text fields", "unless VoiceOver is interacting with the field"}},
		{func(p *preset.Preset) { p.VoiceOverQuickNavLeftRight = preset.VoiceOverLeftRightSingle }, []string{"ArrowLeft+ArrowRight (pressed together) turns single-key Quick Nav on and off"}},
		{func(p *preset.Preset) { p.VoiceOverQuickNavLeftRight = preset.VoiceOverLeftRightBoth }, []string{"turns arrow-key and single-key Quick Nav on and off together"}},
		{func(p *preset.Preset) { p.VoiceOverQuickNavLeftRight = preset.VoiceOverLeftRightNothing }, []string{"ArrowLeft+ArrowRight (pressed together) does nothing for VoiceOver"}},
		{func(p *preset.Preset) { p.VoiceOverQuickNavToggleTone = true }, []string{`"(sound: quick nav on)" / "(sound: quick nav off)"`}},
		{func(p *preset.Preset) { p.VoiceOverQuickNavToggleTone, p.VoiceOverMuteSounds = true, true }, []string{"so turning Quick Nav on or off is silent"}},
	} {
		q := preset.Blind()
		c.set(&q)
		out, err := RenderInitial(initial(t, q))
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range append(c.want, "VoiceOver's Quick Nav options here differ from its defaults.") {
			if !strings.Contains(out, want) {
				t.Errorf("prompt lacks %q", want)
			}
		}
	}

	// VoiceOver Utility's Commands > Trackpad Options: the defaults (all
	// off) say nothing; each one on is described.
	if strings.Contains(got, "Trackpad Options here differ") {
		t.Error("prompt names Trackpad Options for the defaults")
	}
	for _, c := range []struct {
		set  func(*preset.Preset)
		want []string
	}{
		{func(p *preset.Preset) { p.VoiceOverTrackpadScrollContent = true }, []string{"moves content instead of the scroll bar", "threeFingerFlickDown scrolls the page up"}},
		{func(p *preset.Preset) { p.VoiceOverTrackpadAutoSelect = true }, []string{"automatically selects items in lists and tables", "as the finger lifts", "Flicks and VO keys don't select"}},
		{func(p *preset.Preset) { p.VoiceOverTrackpadPauseSpeech = true }, []string{"pauses speech when the finger isn't touching the trackpad", "what a drag says is paused as its finger lifts", "touch, drag or twoFingerTap resumes it"}},
	} {
		q := preset.Blind()
		c.set(&q)
		out, err := RenderInitial(initial(t, q))
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range append(c.want, "VoiceOver's Trackpad Options here differ from its defaults.") {
			if !strings.Contains(out, want) {
				t.Errorf("prompt lacks %q", want)
			}
		}
	}
}

func TestCheckCodexConfigToolKeys(t *testing.T) {
	for _, key := range []string{"web_search", "features.web_search_request", "features.web_search_cached", "tools.web_search", "tools",
		"agents.enabled", "agents.r.config_file", "plugins.p.enabled", "plugins.p.mcp_servers.s.enabled", "marketplaces.m.source",
		"apps.a.enabled", "skills.config", "tool_suggest.x", "browser_use.x", "computer_use.x", "permissions.p.network.x",
		"experimental_use_unified_exec_tool", "web_search_mode", "mcp_servers.x.command"} {
		cfg := map[string]string{"model_provider": `"proxy"`, key: "true"}
		if err := CheckCodexConfig(cfg); err == nil || !strings.Contains(err.Error(), key) {
			t.Errorf("%s: err = %v", key, err)
		}
		if _, err := lockDown(aclio.Request{Provider: aclio.Codex, Dir: "/abs", CodexOpts: &codex.RunOpts{Config: cfg}}); err == nil {
			t.Errorf("%s: lockDown should fail", key)
		}
	}
	if err := CheckCodexConfig(map[string]string{"model_provider": `"p"`, "model_providers.p.base_url": `"u"`, "model_reasoning_effort": `"low"`, "stream_idle_timeout_ms": "1000"}); err != nil {
		t.Errorf("allowed keys: %v", err)
	}
}

// NVDA's braille display guide names its width, keys and cursor marks only
// with the display on; a width or speakOnRouting apart from the defaults is
// said.
func TestNVDABrailleGuide(t *testing.T) {
	p := preset.Preset{Perceive: preset.Perception{Focused: true}}
	if got := screenReaderText(p); strings.Contains(got, "braille:") {
		t.Errorf("display off, the guide names braille keys:\n%s", got)
	}
	p.NVDABraille = true
	got := screenReaderText(p)
	for _, want := range []string{"40 cells wide", "braille:scrollForward", "braille:routing1 to braille:routing40", "braille:dots1+2", "⢀ (dot 8) for the review cursor",
		"braille:routing3+routing9", "braille:reportFormatting3", "braille:toggleControl", "toggleControlAltShift"} {
		if !strings.Contains(got, want) {
			t.Errorf("guide lacks %q", want)
		}
	}
	if strings.Contains(got, "cells wide here") {
		t.Error("the default width said as set")
	}
	p.NVDABrailleCells = 80
	s := preset.NVDADefaults()
	s.BrailleSpeakOnRouting = true
	p.NVDASettings = &s
	if got := screenReaderText(p); !strings.Contains(got, "80 cells wide here") || !strings.Contains(got, "braille:routing80") {
		t.Errorf("80 cells not said:\n%s", got)
	}
	if got := nvdaSettingsDiffGuide(p); !strings.Contains(got, "Speak character when routing cursor in text") {
		t.Errorf("speakOnRouting not said: %q", got)
	}
	if got := nvdaSettingsDiffGuide(p); strings.Contains(got, "Speak when navigating by line") || strings.Contains(got, "Interrupt speech while scrolling") {
		t.Errorf("the defaults of speakOnNavigatingByUnit and interruptSpeechWhileScrolling said: %q", got)
	}
	s.BrailleSpeakOnNavigatingByUnit, s.BrailleInterruptSpeechWhileScrolling = true, preset.NVDABoolFlagDisabled
	got = nvdaSettingsDiffGuide(p)
	for _, want := range []string{`"Speak when navigating by line or paragraph" is on`, `"Interrupt speech while scrolling" is Disabled`} {
		if !strings.Contains(got, want) {
			t.Errorf("guide lacks %q: %q", want, got)
		}
	}
	for _, unwanted := range []string{`"Show cursor"`, "braille cursor is", `"Show selection"`, "focus context", "Unicode normalization", `"Read by paragraph"`, "routing review cursor", "Text wrap"} {
		if strings.Contains(got, unwanted) {
			t.Errorf("a default presentation setting said (%s): %q", unwanted, got)
		}
	}
	s.BrailleCursorShapeFocus = 0xFF
	s.BrailleShowSelection, s.BrailleUnicodeNormalization = preset.NVDABoolFlagDisabled, preset.NVDABoolFlagEnabled
	s.BrailleFocusContextPresentation, s.BrailleReadByParagraph = preset.NVDABrailleContextScroll, true
	s.BrailleReviewRoutingMovesSystemCaret = preset.NVDAReviewRoutingAlways
	got = nvdaSettingsDiffGuide(p)
	for _, want := range []string{"cursor is ⣿ under the caret and ⢀ under the review cursor", `"Show selection" is Disabled`, `"Only when scrolling back"`, "Unicode normalization is Enabled", `"Read by paragraph" is on`, `"Move system caret when routing review cursor" is "Always"`} {
		if !strings.Contains(got, want) {
			t.Errorf("guide lacks %q: %q", want, got)
		}
	}
	// braille.textWrap other than its default behaviour.
	for wrap, want := range map[preset.NVDABrailleTextWrap]string{
		preset.NVDABrailleTextWrapNone:               `"Text wrap" is "Off"`,
		preset.NVDABrailleTextWrapMarkWordCuts:       `"Text wrap" is "Show mark when words are cut"`,
		preset.NVDABrailleTextWrapSyllableBoundaries: `"Text wrap" is "At word or syllable boundaries": each window ends at a word start, as At word boundaries, unless the word cut at the display's edge has a syllable (hyphenation) point before the edge in its language: then the window ends after that syllable with ⣀ (dots 7-8) after it`,
		preset.NVDABrailleTextWrapWordBoundaries:     "",
		preset.NVDABrailleTextWrapDefault:            "",
	} {
		s.BrailleTextWrap = wrap
		got := nvdaSettingsDiffGuide(p)
		if want == "" && strings.Contains(got, "Text wrap") || want != "" && !strings.Contains(got, want) {
			t.Errorf("text wrap %q: %q, want %q", wrap, got, want)
		}
		// The simulation hyphenates as NVDA does: no word of it not doing so.
		if strings.Contains(got, "does not do") {
			t.Errorf("text wrap %q: says the simulation doesn't hyphenate: %q", wrap, got)
		}
	}
	s.BrailleTextWrap = ""
	s.BrailleCursorShapeFocus, s.BrailleCursorShapeReview, s.BrailleReviewRoutingMovesSystemCaret = 0, 0, ""
	if got := nvdaSettingsDiffGuide(p); strings.Contains(got, "braille cursor is") || strings.Contains(got, "routing review cursor") {
		t.Errorf("zero shapes or empty routing said as set: %q", got)
	}
	s.BrailleShowCursor = false
	if got := nvdaSettingsDiffGuide(p); !strings.Contains(got, `"Show cursor" is off`) || strings.Contains(got, "cursor is ⣿") {
		t.Errorf("show cursor off: %q", got)
	}
	// With the display off, none is said.
	p.NVDABraille = false
	if got := nvdaSettingsDiffGuide(p); strings.Contains(got, "Speak when navigating") || strings.Contains(got, "Interrupt speech") || strings.Contains(got, "Read by paragraph") || strings.Contains(got, "Show cursor") {
		t.Errorf("display off, the braille settings said: %q", got)
	}
}

// The prompt says which of VoiceOver Utility's Commands > "Also control
// VoiceOver with" switches a preset turns on, and the Option key "Which
// option key" picks, nothing for the defaults.
func TestVoiceOverCommanderInPrompt(t *testing.T) {
	const head = `"Also control VoiceOver with" is set here`
	p := preset.Blind()
	got, err := RenderInitial(initial(t, p))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, head) {
		t.Error("prompt names Commands switches for the defaults")
	}
	for _, c := range []struct {
		set  func(*preset.Preset)
		want []string
	}{
		{func(p *preset.Preset) { p.VoiceOverNumPadCommander = true }, []string{head, "NumPad Commander is on from the start", "VO+Clear, which turns it off and on"}},
		{func(p *preset.Preset) { p.VoiceOverTrackpadCommander = true }, []string{head, "Trackpad Commander is on from the start", "so gestures work at once"}},
		{func(p *preset.Preset) { p.VoiceOverOptionKeyCommands = true }, []string{head, "Option-key commands are on from the start", "the right Option key", "RightOption+J"}},
		{func(p *preset.Preset) {
			p.VoiceOverOptionKeyCommands = true
			p.VoiceOverWhichOptionKey = preset.VoiceOverOptionKeyLeft
		}, []string{"the left Option key", `"Which option key" is left`}},
		{func(p *preset.Preset) {
			p.VoiceOverOptionKeyCommands = true
			p.VoiceOverWhichOptionKey = preset.VoiceOverOptionKeyEither
			p.VoiceOverCommands = []preset.VoiceOverCommandAssignment{{Command: "Open the VoiceOver rotor", Input: preset.VoiceOverInputOptionKey, Key: "Option+R"}}
		}, []string{"either Option key", "while Option-key commands are on (on from the start here"}},
	} {
		p := preset.Blind()
		c.set(&p)
		got, err := RenderInitial(initial(t, p))
		if err != nil {
			t.Fatal(err)
		}
		for _, w := range c.want {
			if !strings.Contains(got, w) {
				t.Errorf("prompt lacks %q", w)
			}
		}
	}
}
