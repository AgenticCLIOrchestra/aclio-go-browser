package preset

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go/jsonschema"
)

func ptr[T any](v T) *T { return &v }

func TestBuiltinsValidate(t *testing.T) {
	for _, p := range Builtins() {
		if err := Validate(p); err != nil {
			t.Errorf("%s: %v", p.Name, err)
		}
	}
}

// Modifying one returned preset must not leak into the next call.
func TestBuiltinsAreFreshCopies(t *testing.T) {
	for _, mk := range []func() Preset{Default, Full, Blind, Motor} {
		p := mk()
		p.Actions[0] = "mutated"
		if mk().Actions[0] == "mutated" {
			t.Errorf("%s shares its Actions between calls", p.Name)
		}
	}
}

func TestDefaultVersusFull(t *testing.T) {
	def, full := Default(), Full()
	if !Allows(def, action.TypeJavascript) {
		t.Error("default should allow javascript")
	}
	if UsesArtifacts(def) {
		t.Error("default should not use artifacts")
	}
	if want := slices.DeleteFunc(action.All(), action.IsScreenReader); !UsesArtifacts(full) || !slices.Equal(full.Actions, want) {
		t.Errorf("full should allow every action but the screen-reader one, got %v", full.Actions)
	}
	for _, typ := range []action.Type{action.TypeNVDAChangeMode, action.TypeVOGesture} {
		for _, p := range []Preset{def, full, Motor()} {
			if Allows(p, typ) {
				t.Errorf("%s hears no screen reader, but allows %s", p.Name, typ)
			}
		}
		if !Allows(Blind(), typ) {
			t.Errorf("blind should allow %s", typ)
		}
		bad := Default()
		bad.Actions = append(bad.Actions, typ)
		if err := Validate(bad); err == nil {
			t.Errorf("Validate should refuse %s without Perceive.Focused", typ)
		}
	}
}

func TestKeyboardOnlyPresets(t *testing.T) {
	for _, p := range []Preset{Blind(), Motor()} {
		for _, t2 := range []action.Type{action.TypeClick, action.TypeHover, action.TypeScroll} {
			if Allows(p, t2) {
				t.Errorf("%s allows %s", p.Name, t2)
			}
		}
		if p.Targeting != (action.Targeting{}) {
			t.Errorf("%s allows targeting", p.Name)
		}
		if UsesArtifacts(p) {
			t.Errorf("%s uses artifacts", p.Name)
		}
	}
}

func TestWithArtifacts(t *testing.T) {
	p := Blind()
	q := WithArtifacts(p)
	if UsesArtifacts(p) {
		t.Error("WithArtifacts modified its input")
	}
	for _, at := range action.ArtifactTypes() {
		if !Allows(q, at) {
			t.Errorf("missing %s", at)
		}
	}
	if err := Validate(q); err != nil {
		t.Error(err)
	}
	if got := WithArtifacts(q); len(got.Actions) != len(q.Actions) {
		t.Error("WithArtifacts added duplicates")
	}
}

func TestCheck(t *testing.T) {
	click := action.Action{Type: action.TypeClick, Data: action.Click{Target: action.Target{Selector: ptr("a")}}}
	tab := action.Action{Type: action.TypePress, Data: action.Press{Key: "Tab"}}
	typeInto := action.Action{Type: action.TypeType, Data: action.Typing{Text: "x", Target: &action.Target{Selector: ptr("input")}}}
	badWait := action.Action{Type: action.TypeWait, Data: action.Wait{}}

	if err := Check(Default(), click); err != nil {
		t.Errorf("default, selector click: %v", err)
	}
	if err := Check(Blind(), click); err == nil {
		t.Error("blind should refuse a click")
	}
	if err := Check(Blind(), tab); err != nil {
		t.Errorf("blind, Tab: %v", err)
	}
	if err := Check(Motor(), typeInto); err == nil {
		t.Error("motor should refuse a targeted type")
	}
	if err := Check(Default(), badWait); err == nil {
		t.Error("an invalid payload should be refused")
	}
}

func TestValidateCustom(t *testing.T) {
	ok := Preset{
		Name:     "custom",
		Actions:  []action.Type{action.TypeGoTo, action.TypeWait},
		Describe: DescribeTabs,
	}
	if err := Validate(ok); err != nil {
		t.Fatalf("valid custom preset: %v", err)
	}

	bad := Preset{Actions: []action.Type{action.TypeClick}}
	err := Validate(bad)
	if err == nil {
		t.Fatal("want error")
	}
	for _, want := range []string{"name is empty", "describe is nil", "needs a target"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q lacks %q", err, want)
		}
	}

	// VoiceOver's Verbosity > Text settings: "" (the default) or one of
	// VoiceOver Utility's.
	vo := ok
	vo.VoiceOverPunctuation = VoiceOverPunctuationAll
	vo.VoiceOverTypingEcho = VoiceOverTypingWords
	vo.VoiceOverCapitals = VoiceOverCapitalsSpeakCap
	vo.VoiceOverDeleting = VoiceOverDeletingDoNothing
	vo.VoiceOverLinks = VoiceOverLinksDoNothing
	vo.VoiceOverTextAttributes = VoiceOverTextAttributesSpeak
	vo.VoiceOverRepeatedPunctuation = VoiceOverRepeatedPunctuationCount
	vo.VoiceOverRepeatedSpaces = VoiceOverRepeatedSpacesPlayTone
	vo.VoiceOverIndentation = VoiceOverIndentationLevel
	vo.VoiceOverMovingCursor = VoiceOverMovingCursorRight
	vo.VoiceOverMisspelled = VoiceOverMisspelledSpeak
	vo.VoiceOverNumbers = VoiceOverNumbersDigits
	vo.VoiceOverSpeechVerbosity = VoiceOverSpeechVerbosityLow
	vo.VoiceOverMuteSounds = true         // Sound > "Mute sound effects", a switch
	vo.VoiceOverDetectLanguagesOff = true // Speech > Voices > "Detect Languages", a switch
	vo.VoiceOverInstructionsOff = true    // Hints > "Speak instructions for using the item in the VoiceOver cursor", a switch
	vo.VoiceOverHelpTags = VoiceOverHelpTagsSpeakHelp
	vo.VoiceOverCustomActions = VoiceOverCustomActionsPlaySound // Hints > "When an item has custom actions"
	vo.VoiceOverMoreContent = VoiceOverMoreContentPlaySound     // Hints > "When an item has more content"
	if err := Validate(vo); err != nil {
		t.Fatalf("valid VoiceOver text settings: %v", err)
	}
	vo.VoiceOverPunctuation = "most"
	vo.VoiceOverTypingEcho = "Words"
	vo.VoiceOverCapitals = "cap"
	vo.VoiceOverDeleting = "beep"
	vo.VoiceOverLinks = "say"
	vo.VoiceOverTextAttributes = "speak"
	vo.VoiceOverRepeatedPunctuation = "count"
	vo.VoiceOverRepeatedSpaces = "tone"
	vo.VoiceOverIndentation = "level"
	vo.VoiceOverMovingCursor = "right"
	vo.VoiceOverMisspelled = "speak"
	vo.VoiceOverNumbers = "Digits"
	vo.VoiceOverSpeechVerbosity = "Medium"
	vo.VoiceOverCustomActions = "speak"
	vo.VoiceOverMoreContent = "speak help"
	err = Validate(vo)
	if err == nil {
		t.Fatal("want error for unknown VoiceOver text settings")
	}
	for _, want := range []string{`VoiceOverPunctuation: unknown setting "most"`, `VoiceOverTypingEcho: unknown setting "Words"`,
		`VoiceOverCapitals: unknown setting "cap"`, `VoiceOverDeleting: unknown setting "beep"`, `VoiceOverLinks: unknown setting "say"`,
		`VoiceOverTextAttributes: unknown setting "speak"`, `VoiceOverRepeatedPunctuation: unknown setting "count"`,
		`VoiceOverRepeatedSpaces: unknown setting "tone"`, `VoiceOverIndentation: unknown setting "level"`,
		`VoiceOverMovingCursor: unknown setting "right"`, `VoiceOverMisspelled: unknown setting "speak"`,
		`VoiceOverNumbers: unknown setting "Digits"`, `VoiceOverSpeechVerbosity: unknown setting "Medium"`,
		`VoiceOverCustomActions: unknown setting "speak"`,
		`VoiceOverMoreContent: unknown setting "speak help"`} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q lacks %q", err, want)
		}
	}

	// VoiceOver's "Additional options": known controls, levels and parts,
	// each part once, an Order with Custom alone.
	ctl := ok
	ctl.VoiceOverControlVerbosity = map[string]VoiceOverControlSetting{
		VoiceOverControlCheckbox: {Verbosity: VoiceOverControlCustom, Order: []VoiceOverSpeechPart{VoiceOverPartStatus, VoiceOverPartName, VoiceOverPartType}},
		// The old names role and value are aliases of type and content.
		VoiceOverControlTextField: {Verbosity: VoiceOverControlCustom, Order: []VoiceOverSpeechPart{"role", "name", "value", "status"}},
		VoiceOverControlLink:      {Verbosity: VoiceOverControlLow},
		// Apple names headings and images among the items.
		VoiceOverControlHeading: {Verbosity: VoiceOverControlCustom, Order: []VoiceOverSpeechPart{VoiceOverPartType, VoiceOverPartName}},
		VoiceOverControlImage:   {Verbosity: VoiceOverControlCustom, Order: []VoiceOverSpeechPart{VoiceOverPartName}},
		VoiceOverControlButton:  {},
		// Text's parts are name and status.
		VoiceOverControlText: {Verbosity: VoiceOverControlCustom, Order: []VoiceOverSpeechPart{VoiceOverPartStatus, VoiceOverPartName}},
		// Table verbosity takes a level: below High blank columns are passed
		// over.
		VoiceOverControlTable: {Verbosity: VoiceOverControlMedium},
	}
	if err := Validate(ctl); err != nil {
		t.Fatalf("valid VoiceOver control verbosity: %v", err)
	}
	ctl.VoiceOverControlVerbosity = map[string]VoiceOverControlSetting{
		"checkbox":     {Verbosity: VoiceOverControlCustom, Order: []VoiceOverSpeechPart{"status", "label", "status"}},
		"dial":         {Verbosity: VoiceOverControlHigh},
		"link":         {Verbosity: "Low"},
		"menu item":    {Verbosity: VoiceOverControlCustom, Order: []VoiceOverSpeechPart{VoiceOverPartStatus, "position"}},
		"slider":       {Verbosity: VoiceOverControlCustom, Order: []VoiceOverSpeechPart{VoiceOverPartContent, "value"}},
		"switch":       {Verbosity: VoiceOverControlCustom, Order: []VoiceOverSpeechPart{VoiceOverPartName, "description"}},
		"tab":          {Verbosity: VoiceOverControlCustom, Order: []VoiceOverSpeechPart{VoiceOverPartType, VoiceOverPartRole}},
		"radio button": {Verbosity: VoiceOverControlCustom},
		"text field":   {Verbosity: VoiceOverControlMedium, Order: []VoiceOverSpeechPart{VoiceOverPartName}},
		"text":         {Verbosity: VoiceOverControlCustom, Order: []VoiceOverSpeechPart{VoiceOverPartStatus, VoiceOverPartType, "value"}},
		"table":        {Verbosity: VoiceOverControlCustom, Order: []VoiceOverSpeechPart{VoiceOverPartName}},
	}
	err = Validate(ctl)
	if err == nil {
		t.Fatal("want error for bad VoiceOver control verbosity")
	}
	for _, want := range []string{
		`VoiceOverControlVerbosity["checkbox"]: unknown part "label" in Order`,
		`VoiceOverControlVerbosity["checkbox"]: part "status" is listed twice in Order`,
		`VoiceOverControlVerbosity["dial"]: unknown control "dial"`,
		`VoiceOverControlVerbosity["link"]: unknown verbosity "Low"`,
		`VoiceOverControlVerbosity["menu item"]: Order must include name or type`,
		`VoiceOverControlVerbosity["menu item"]: part "position" in Order is no longer accepted: the position in its set`,
		`always said, after the ordered parts; remove it (the parts are [name status content type])`,
		`VoiceOverControlVerbosity["slider"]: Order must include name or type`,
		`VoiceOverControlVerbosity["slider"]: part "value" (content) is listed twice in Order`,
		`VoiceOverControlVerbosity["switch"]: part "description" in Order is no longer accepted`,
		`VoiceOverControlVerbosity["tab"]: part "role" (type) is listed twice in Order`,
		`unknown part "label" in Order: it must be one of [name status content type]`,
		`VoiceOverControlVerbosity["radio button"]: custom verbosity needs an Order`,
		`VoiceOverControlVerbosity["text field"]: Order is only used with the custom verbosity, not "medium"`,
		`VoiceOverControlVerbosity["text"]: Order must include name: text has no type`,
		`VoiceOverControlVerbosity["text"]: part "type" doesn't apply to text`,
		`VoiceOverControlVerbosity["text"]: part "value" (content) doesn't apply to text`,
		`VoiceOverControlVerbosity["table"]: custom verbosity doesn't apply to table`,
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q lacks %q", err, want)
		}
	}

	// VoiceOver's Web > Navigation settings: Navigate Images is "" (the
	// default) or one of VoiceOver Utility's; the others are switches.
	web := ok
	for _, v := range VoiceOverNavigateImagesSettings() {
		web.VoiceOverNavigateImages = v
		web.VoiceOverWebAnnouncementsOff, web.VoiceOverRowColumnNumbersOff = true, true
		web.VoiceOverAlwaysAllowKeyboardNav = true
		if err := Validate(web); err != nil {
			t.Fatalf("valid VoiceOver Web settings (%q): %v", v, err)
		}
	}
	// VoiceOver's Verbosity > Announcements switches for the keys and a
	// table row's header, and text in dialog boxes.
	keys := ok
	keys.VoiceOverCapsLockOff, keys.VoiceOverModifierKeys, keys.VoiceOverTableRowHeaderOff = true, true, true
	keys.VoiceOverDialogTextOff = true
	if err := Validate(keys); err != nil {
		t.Fatalf("valid VoiceOver announcement switches: %v", err)
	}
	// "Speak text under mouse after delay" is on by default (the zero
	// value), and off validates too.
	if (Preset{}).VoiceOverSpeakUnderMouseOff || Blind().VoiceOverSpeakUnderMouseOff {
		t.Error("Speak text under mouse after delay off by default, want on")
	}
	under := ok
	under.VoiceOverSpeakUnderMouseOff = true
	if err := Validate(under); err != nil {
		t.Fatalf("valid Speak text under mouse after delay off: %v", err)
	}
	// Navigate webpages by is "" (DOM order, the default) or one of
	// VoiceOver Utility's.
	for _, v := range VoiceOverNavigateBySettings() {
		by := ok
		by.VoiceOverNavigateBy = v
		if err := Validate(by); err != nil {
			t.Fatalf("valid VoiceOver Navigate webpages by (%q): %v", v, err)
		}
	}
	by := ok
	by.VoiceOverNavigateBy = "Grouping"
	if err := Validate(by); err == nil || !strings.Contains(err.Error(), `VoiceOverNavigateBy: unknown setting "Grouping"`) {
		t.Errorf("unknown Navigate webpages by: %v", err)
	}
	// While a webpage loads is "" (Speak Progress, the default) or one of
	// VoiceOver Utility's, in its order.
	if got := VoiceOverPageLoadingSettings(); !slices.Equal(got, []VoiceOverPageLoading{VoiceOverPageLoadingSpeakProgress, VoiceOverPageLoadingPlayTone, VoiceOverPageLoadingDoNothing}) {
		t.Errorf("page loading settings %q, want VoiceOver Utility's order", got)
	}
	for _, v := range VoiceOverPageLoadingSettings() {
		loading := ok
		loading.VoiceOverPageLoading = v
		if err := Validate(loading); err != nil {
			t.Fatalf("valid VoiceOver While a webpage loads (%q): %v", v, err)
		}
	}
	loading := ok
	loading.VoiceOverPageLoading = "Speak Progress"
	if err := Validate(loading); err == nil || !strings.Contains(err.Error(), `VoiceOverPageLoading: unknown setting "Speak Progress"`) {
		t.Errorf("unknown While a webpage loads: %v", err)
	}
	web.VoiceOverNavigateImages = "Always"
	if err := Validate(web); err == nil || !strings.Contains(err.Error(), `VoiceOverNavigateImages: unknown setting "Always"`) {
		t.Errorf("unknown Navigate Images: %v", err)
	}

	// VoiceOver's Web Rotor: nil (the default) or lists of VoiceOver's,
	// each once, at least one.
	rotor := ok
	rotor.VoiceOverWebRotor = VoiceOverRotorListsAll()
	if err := Validate(rotor); err != nil {
		t.Fatalf("valid Web Rotor: %v", err)
	}
	rotor.VoiceOverWebRotor = []VoiceOverRotorList{VoiceOverRotorImages, VoiceOverRotorHeadings}
	if err := Validate(rotor); err != nil {
		t.Fatalf("valid Web Rotor: %v", err)
	}
	// Non-Visited Links, Auto Web Spots and Lines can be chosen, off by
	// default.
	rotor.VoiceOverWebRotor = []VoiceOverRotorList{"Non-Visited Links", "Auto Web Spots", "Lines"}
	if err := Validate(rotor); err != nil {
		t.Fatalf("valid Web Rotor: %v", err)
	}
	for _, l := range rotor.VoiceOverWebRotor {
		if slices.Contains(VoiceOverRotorDefault(), l) {
			t.Errorf("%q is on by default", l)
		}
	}
	rotor.VoiceOverWebRotor = []VoiceOverRotorList{"images", VoiceOverRotorLinks, VoiceOverRotorLinks}
	err = Validate(rotor)
	for _, want := range []string{`VoiceOverWebRotor: unknown list "images"`, `VoiceOverWebRotor: list "Links" given twice`} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("bad Web Rotor: error %v lacks %q", err, want)
		}
	}
	rotor.VoiceOverWebRotor = []VoiceOverRotorList{}
	if err := Validate(rotor); err == nil || !strings.Contains(err.Error(), "VoiceOverWebRotor must include at least one list") {
		t.Errorf("empty Web Rotor: %v", err)
	}

	// VoiceOver's User command set: nil (Built-in) or assignments of known
	// commands to known keys and modified gestures, each input once.
	cmds := ok
	cmds.VoiceOverCommands = []VoiceOverCommandAssignment{}
	if err := Validate(cmds); err != nil {
		t.Fatalf("empty User command set: %v", err)
	}
	cmds.VoiceOverCommands = []VoiceOverCommandAssignment{
		{Command: "Open the rotor", Input: VoiceOverInputKey, Key: "VO+Shift+Y"},
		{Command: "Read the current line", Input: VoiceOverInputKey, Key: "VO+U"},
		{Command: "Open the image recognition menu", Input: VoiceOverInputKey, Key: "VO+Shift+J"},
		{Command: VoiceOverToggleRegionCommand, Input: VoiceOverInputKey, Key: "VO+Command+Fn+F12"},
		{Command: VoiceOverToggleWebNavigationCommand, Input: VoiceOverInputKey, Key: "VO+Command+Fn+F11"},
		{Command: VoiceOverToggleWebNavigationCommand, Input: VoiceOverInputTrackpad, Key: "Command+flickDown"},
		{Command: "Find the next heading", Input: VoiceOverInputOptionKey, Key: "Option+Shift+H"},
		{Command: "Find the next heading", Input: VoiceOverInputOptionKey, Key: "Option+H"},
		{Command: "Find the next button", Input: VoiceOverInputQuickNav, Key: "y"},
		{Command: "Find the previous button", Input: VoiceOverInputQuickNav, Key: "Shift+Y"},
		{Command: "Find the next landmark", Input: VoiceOverInputQuickNav, Key: "b"},
		{Command: "Find the next heading level 2", Input: VoiceOverInputQuickNav, Key: "@"},
		{Command: "Open the Item Chooser", Input: VoiceOverInputQuickNav, Key: "ArrowLeft+ArrowDown"},
		{Command: "Find the previous heading", Input: VoiceOverInputQuickNav, Key: "Shift+ArrowUp"},
		{Command: "Open the Item Chooser", Input: VoiceOverInputTrackpad, Key: "Command+flickRight"},
		{Command: "Turn the option to control VoiceOver with Option keys on or off", Input: VoiceOverInputTrackpad, Key: "Option+flickRight"},
	}
	if err := Validate(cmds); err != nil {
		t.Fatalf("valid User command set: %v", err)
	}
	cmds.VoiceOverCommands = []VoiceOverCommandAssignment{
		{Command: "Open the rotr", Input: VoiceOverInputKey, Key: "VO+Shift+Y"},
		{Command: "Open the rotor", Input: "gesture", Key: "VO+Y"},
		{Command: "Open the rotor", Input: VoiceOverInputKey, Key: "Shift+Y"},
		{Command: "Open the rotor", Input: VoiceOverInputKey, Key: "VO+Banana"},
		{Command: "Open the rotor", Input: VoiceOverInputOptionKey, Key: "J"},
		{Command: "Open the rotor", Input: VoiceOverInputQuickNav, Key: "Control+Y"},
		{Command: "Open the rotor", Input: VoiceOverInputQuickNav, Key: "ArrowLeft+ArrowRight"},
		{Command: "Open the rotor", Input: VoiceOverInputTrackpad, Key: "flickRight"},
		{Command: "Open the rotor", Input: VoiceOverInputTrackpad, Key: "Command+voTwoFingerRotateClockwise"},
		{Command: "Open the rotor", Input: VoiceOverInputTrackpad, Key: "Command+swipe"},
		{Command: "Open the rotor", Input: VoiceOverInputTrackpad, Key: "Fn+flickLeft"},
		{Command: "Open the rotor", Input: VoiceOverInputQuickNav, Key: "Y"},
		{Command: "Open the rotor", Input: VoiceOverInputQuickNav, Key: "Shift+y"},
		{Command: "Open the rotor", Input: VoiceOverInputKey, Key: "VO+?"},
		{Command: "Open the rotor", Input: VoiceOverInputKey, Key: "VO+Shift+Slash"},
	}
	err = Validate(cmds)
	for _, want := range []string{
		`VoiceOverCommands[0]: unknown command "Open the rotr"`,
		`VoiceOverCommands[1]: gesture "VO+Y": unknown input "gesture"`,
		`VoiceOverCommands[2]: key "Shift+Y": it must be pressed with vo`,
		`VoiceOverCommands[3]: key "VO+Banana": "Banana" isn't a key`,
		`VoiceOverCommands[4]: optionKey "J": it must be pressed with option`,
		`VoiceOverCommands[5]: quickNav "Control+Y": modifier "Control" can't be used here`,
		`VoiceOverCommands[6]: quickNav "ArrowLeft+ArrowRight": ArrowLeft+ArrowRight turns arrow-key Quick Nav on and off`,
		`VoiceOverCommands[7]: trackpad "flickRight": a standard gesture can't be changed`,
		`VoiceOverCommands[8]: trackpad "Command+voTwoFingerRotateClockwise": "voTwoFingerRotateClockwise" turns Trackpad Commander on or off, a standard gesture`,
		`VoiceOverCommands[9]: trackpad "Command+swipe": "swipe" isn't one of action.VOGestures`,
		`VoiceOverCommands[10]: trackpad "Fn+flickLeft": modifier "Fn" isn't one of Command, Option, Shift, Control`,
		`VoiceOverCommands[12]: quickNav "Shift+y" is VoiceOverCommands[11]'s input already`,
		`VoiceOverCommands[14]: key "VO+Shift+Slash" is VoiceOverCommands[13]'s input already`,
	} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("bad User command set: error %v lacks %q", err, want)
		}
	}
	if names := VoiceOverCommandNames(); !slices.Contains(names, "Find the next static text") || !slices.Contains(names, "Find the previous heading level 6") ||
		!slices.Contains(names, "Turn the option to control VoiceOver with Option keys on or off") || !slices.IsSorted(names) {
		t.Errorf("VoiceOverCommandNames: %q", names)
	}
	if names := VoiceOverCommandNames(); !slices.Contains(names, "Open the Activity Chooser") || !slices.Contains(names, "Switch to the previous activity") {
		t.Errorf("VoiceOverCommandNames lacks the Activity commands: %q", names)
	}
	// Apple's current words and the commands its tables list that the
	// simulation already did are assignable, and the earlier descriptions
	// still validate.
	cmds.VoiceOverCommands = []VoiceOverCommandAssignment{
		{Command: "Open the VoiceOver rotor", Input: VoiceOverInputKey, Key: "VO+Shift+Y"},
		{Command: "Double-click the mouse", Input: VoiceOverInputKey, Key: "VO+Command+Fn+F12"},
		{Command: "Spell the word at the cursor phonetically", Input: VoiceOverInputOptionKey, Key: "Option+W"},
		{Command: "Read the column header in a table", Input: VoiceOverInputQuickNav, Key: "Shift+C"},
		{Command: "Resize a window", Input: VoiceOverInputTrackpad, Key: "Command+flickLeft"},
		{Command: "Read the network status of your Mac", Input: VoiceOverInputOptionKey, Key: "Option+N"},
		{Command: "Move to next item", Input: VoiceOverInputOptionKey, Key: "Option+ArrowRight"},
		{Command: "Jump to hot spot 3", Input: VoiceOverInputOptionKey, Key: "Option+3"},
		{Command: "Create a web spot", Input: VoiceOverInputOptionKey, Key: "Option+S"},
	}
	if err := Validate(cmds); err != nil {
		t.Errorf("User command set with Apple's and earlier names: %v", err)
	}
	// Tilde is Shift-Grave Accent: one input.
	cmds.VoiceOverCommands = []VoiceOverCommandAssignment{
		{Command: "Move a window", Input: VoiceOverInputKey, Key: "VO+~"},
		{Command: "Move a window", Input: VoiceOverInputKey, Key: "VO+Shift+Backquote"},
	}
	if err := Validate(cmds); err == nil || !strings.Contains(err.Error(), `key "VO+Shift+Backquote" is VoiceOverCommands[0]'s input already`) {
		t.Errorf("VO+~ and VO+Shift+Backquote: %v", err)
	}
	// Drag and drop (vo14056): "Drop Marked Item", which has no key, can be
	// given one; VO-Less Than is VO-Shift-Comma, one input.
	cmds.VoiceOverCommands = []VoiceOverCommandAssignment{
		{Command: VoiceOverDropMarkedItemCommand, Input: VoiceOverInputKey, Key: "VO+Command+Comma"},
		{Command: "Mark an item for drag and drop", Input: VoiceOverInputOptionKey, Key: "Option+Comma"},
		{Command: "Drop the marked item after the cursor location", Input: VoiceOverInputTrackpad, Key: "Command+flickDown"},
	}
	if err := Validate(cmds); err != nil {
		t.Errorf("User command set with the drag and drop commands: %v", err)
	}
	cmds.VoiceOverCommands = []VoiceOverCommandAssignment{
		{Command: VoiceOverDropMarkedItemCommand, Input: VoiceOverInputKey, Key: "VO+<"},
		{Command: VoiceOverDropMarkedItemCommand, Input: VoiceOverInputKey, Key: "VO+Shift+Comma"},
	}
	if err := Validate(cmds); err == nil || !strings.Contains(err.Error(), `key "VO+Shift+Comma" is VoiceOverCommands[0]'s input already`) {
		t.Errorf("VO+< and VO+Shift+Comma: %v", err)
	}
	// Every earlier description names a command of the table.
	for old, c := range VoiceOverCommandAliases() {
		if !slices.Contains(voiceOverCommandTable, c) || c.Desc == old {
			t.Errorf("alias %q names %+v", old, c)
		}
		if slices.ContainsFunc(voiceOverCommandTable, func(t VoiceOverCommand) bool { return t.Desc == old }) {
			t.Errorf("alias %q is a current description", old)
		}
	}

	// VoiceOver's Activities: named, tied to websites (origins or URL
	// prefixes), each including some settings, checked as the plain
	// fields are; a punctuation group of the preset's may be named.
	on, off := true, false
	acts := ok
	acts.VoiceOverPunctuationGroups = []VoiceOverPunctuationGroup{{Name: "Code", Base: VoiceOverPunctuationAll}}
	acts.VoiceOverActivities = []VoiceOverActivity{
		{Name: "Docs", Websites: []string{"https://example.com", "http://127.0.0.1:8080/docs/"}, Punctuation: VoiceOverPunctuationAll,
			TypingEcho: VoiceOverTypingNothing, Links: VoiceOverLinksPlayTone, TextAttributes: VoiceOverTextAttributesSpeak,
			SpeechVerbosity: VoiceOverSpeechVerbosityLow, SizeUnits: VoiceOverSizePoints, Hints: &off, HelpTags: VoiceOverHelpTagsDoNothing, CustomActions: VoiceOverCustomActionsDoNothing, MoreContent: VoiceOverMoreContentDoNothing, DetectLanguages: &off,
			NavigateBy: VoiceOverNavigateGrouping, NavigateImages: VoiceOverImagesNever, WebAnnouncements: &on,
			ControlVerbosity: map[string]VoiceOverControlSetting{"checkbox": {Verbosity: VoiceOverControlCustom, Order: []VoiceOverSpeechPart{VoiceOverPartStatus, VoiceOverPartName}}, "button": {Verbosity: VoiceOverControlLow}, "heading": {Verbosity: VoiceOverControlCustom, Order: []VoiceOverSpeechPart{VoiceOverPartType, VoiceOverPartName}}, "image": {Verbosity: VoiceOverControlHigh}},
			ModifierKeys:     &on, CapsLock: &off, TableRowHeader: &off, DialogText: &off, StatusChanges: VoiceOverStatusDoNothing,
			ProgressChanges: VoiceOverProgressPlayTone, RowChanges: VoiceOverRowsSpeakUpdate, SpeakUnderMouse: &off},
		{Name: "Code", Punctuation: "Code"},
		{Name: "Spots", Websites: []string{"https://spots.example.com"}, HotSpots: &on},
	}
	if err := Validate(acts); err != nil {
		t.Fatalf("valid VoiceOver activities: %v", err)
	}
	acts.VoiceOverActivities = []VoiceOverActivity{
		{Name: "", Websites: []string{"example.com"}, Punctuation: "most"},
		{Name: " Docs", Websites: []string{"ftp://example.com"}, TypingEcho: "Words"},
		{Name: "default", NavigateBy: "dom"},
		{Name: "Mail", Websites: []string{"https://mail.example.com/"}, HelpTags: "beep", CustomActions: "beep", MoreContent: "beep", SpeechVerbosity: "Medium", SizeUnits: "cm"},
		{Name: "mail", Websites: []string{"https://MAIL.example.com"}, NavigateImages: "all",
			StatusChanges: "speak", ProgressChanges: "beep", RowChanges: "speak text",
			ControlVerbosity: map[string]VoiceOverControlSetting{"dial": {Verbosity: "loud"}, "checkbox": {Verbosity: VoiceOverControlCustom}}},
		{Name: "Empty", Websites: []string{"https://"}},
		{Name: "NoSpots", HotSpots: &off},
	}
	err = Validate(acts)
	for _, want := range []string{
		`VoiceOverActivities[0]: empty name`,
		`VoiceOverActivities[0].Websites[0]: "example.com" is not an http, https or file URL`,
		`VoiceOverActivities[0].Punctuation: unknown setting "most"`,
		`VoiceOverActivities[1]: name " Docs" has leading or trailing white space`,
		`VoiceOverActivities[1].Websites[0]: "ftp://example.com" is not an http, https or file URL`,
		`VoiceOverActivities[1].TypingEcho: unknown setting "Words"`,
		`VoiceOverActivities[2]: name "default" is the Activity Chooser's name for VoiceOver's own settings`,
		`VoiceOverActivities[2].NavigateBy: unknown setting "dom"`,
		`VoiceOverActivities[3].HelpTags: unknown setting "beep"`,
		`VoiceOverActivities[3].CustomActions: unknown setting "beep"`,
		`VoiceOverActivities[3].MoreContent: unknown setting "beep"`,
		`VoiceOverActivities[3].SpeechVerbosity: unknown setting "Medium"`,
		`VoiceOverActivities[3].SizeUnits: unknown setting "cm"`,
		`VoiceOverActivities[4]: name "mail" is VoiceOverActivities[3]'s already`,
		`VoiceOverActivities[4].Websites[0]: "https://MAIL.example.com" is an activity's website already (VoiceOverActivities[3])`,
		`VoiceOverActivities[4].NavigateImages: unknown setting "all"`,
		`VoiceOverActivities[4].StatusChanges: unknown setting "speak"`,
		`VoiceOverActivities[4].ProgressChanges: unknown setting "beep"`,
		`VoiceOverActivities[4].RowChanges: unknown setting "speak text"`,
		`VoiceOverActivities[4].ControlVerbosity["dial"]: unknown control "dial"`,
		`VoiceOverActivities[4].ControlVerbosity["dial"]: unknown verbosity "loud"`,
		`VoiceOverActivities[4].ControlVerbosity["checkbox"]: custom verbosity needs an Order`,
		`VoiceOverActivities[5].Websites[0]: "https://" has no host`,
		`VoiceOverActivities[5]: includes no setting`,
		`VoiceOverActivities[6]: includes no setting: it would be VoiceOver's own settings (HotSpots false keeps the session's hot spots)`,
	} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("bad VoiceOver activities: error %v lacks %q", err, want)
		}
	}
}

// An activity's website is an origin (every page of it) or a URL prefix;
// the first activity matching the page is used.
func TestVoiceOverActivityFor(t *testing.T) {
	acts := []VoiceOverActivity{
		{Name: "Docs", Websites: []string{"http://127.0.0.1:8080/docs/"}},
		{Name: "Site", Websites: []string{"http://127.0.0.1:8080", "https://Example.com/"}},
	}
	for page, want := range map[string]int{
		"http://127.0.0.1:8080/docs/a.html#top": 0,
		"http://127.0.0.1:8080/docs/":           0,
		"http://127.0.0.1:8080/doc":             1,
		"http://127.0.0.1:8080/":                1,
		"https://example.com/x?y=1":             1,
		"http://example.com/":                   -1, // another scheme, another origin
		"http://127.0.0.1:8081/docs/":           -1, // another port
		"about:blank":                           -1,
	} {
		if got := VoiceOverActivityFor(acts, page); got != want {
			t.Errorf("VoiceOverActivityFor(%s) = %d, want %d", page, got, want)
		}
	}
	on := true
	if got := (VoiceOverActivity{Punctuation: VoiceOverPunctuationAll, SizeUnits: VoiceOverSizeMillimeters, Hints: &on, NavigateBy: VoiceOverNavigateGrouping,
		ControlVerbosity: map[string]VoiceOverControlSetting{"checkbox": {Verbosity: VoiceOverControlLow}}, CapsLock: &on, StatusChanges: VoiceOverStatusDoNothing, SpeakUnderMouse: &on, HotSpots: &on}).Included(); !slices.Equal(got, []string{"Punctuation", "ControlVerbosity", "CapsLock", "StatusChanges", "SizeUnits", "SpeakUnderMouse", "Hints", "NavigateBy", "HotSpots"}) {
		t.Errorf("Included = %q", got)
	}
	off := false
	if got := (VoiceOverActivity{Hints: &on, HotSpots: &off}).Included(); !slices.Equal(got, []string{"Hints"}) {
		t.Errorf("Included with HotSpots false = %q", got)
	}
	if got := (VoiceOverActivity{HelpTags: VoiceOverHelpTagsDoNothing, CustomActions: VoiceOverCustomActionsPlaySound, MoreContent: VoiceOverMoreContentPlaySound, PhoneticCharacters: &on}).Included(); !slices.Equal(got, []string{"HelpTags", "CustomActions", "MoreContent", "PhoneticCharacters"}) {
		t.Errorf("Included with the Hints menus = %q", got)
	}
	if got := (VoiceOverActivity{MoreContent: VoiceOverMoreContentDoNothing}).Included(); !slices.Equal(got, []string{"MoreContent"}) {
		t.Errorf("Included with MoreContent alone = %q", got)
	}
}

func TestDescribe(t *testing.T) {
	s := State{
		ScreenshotPath: "shot.png",
		DOMPath:        "dom.html",
		Tabs:           []Tab{{Title: "Home", URL: "https://x", Active: true}},
	}

	def := Default().Describe(s)
	if !strings.Contains(def, "shot.png") || !strings.Contains(def, `"active":true`) {
		t.Errorf("default describe = %q", def)
	}

	blind := Blind().Describe(s)
	if strings.Contains(blind, "shot.png") {
		t.Errorf("blind describe leaks screenshot: %q", blind)
	}
	if !strings.Contains(blind, "VoiceOver and NVDA said nothing this turn.") || !strings.Contains(blind, `"active":true`) {
		t.Errorf("blind describe = %q", blind)
	}
	s.Announcement = []Announcement{{Text: "Save", VoiceOver: true, NVDA: true}, {Text: "button", VoiceOver: true, NVDA: true}}
	if got := Blind().Describe(s); !strings.Contains(got, "VoiceOver said, in order:\n- Save\n- button\nNVDA said the same.") {
		t.Errorf("blind describe with an announcement = %q", got)
	}

	s.Focused = &FocusedElement{Role: ptr("button"), Text: ptr("Save")}
	if got := DescribeFocused(s); !strings.Contains(got, `"text":"Save"`) {
		t.Errorf("DescribeFocused = %q", got)
	}

	if got := DescribeTabs(State{}); !strings.HasSuffix(got, "[]") {
		t.Errorf("DescribeTabs with no tabs = %q", got)
	}
}

// DescribeAnnouncement shows VoiceOver's feed, then NVDA's: in one line when
// NVDA said the same, in full when it heard more.
func TestDescribeAnnouncement(t *testing.T) {
	both := func(text string) Announcement { return Announcement{Text: text, VoiceOver: true, NVDA: true} }
	nvda := func(text string) Announcement { return Announcement{Text: text, NVDA: true} }
	cases := []struct {
		name string
		said []Announcement
		want string
	}{
		{"nothing", []Announcement{}, "VoiceOver and NVDA said nothing this turn."},
		{"nil", nil, "VoiceOver and NVDA said nothing this turn."},
		{"same", []Announcement{both("Save"), both("button")},
			"VoiceOver said, in order:\n- Save\n- button\nNVDA said the same."},
		{"NVDA heard more", []Announcement{both("Chat"), nvda("Hello"), both("log")},
			"VoiceOver said, in order:\n- Chat\n- log\nNVDA said, in order:\n- Chat\n- Hello\n- log"},
		{"only NVDA heard", []Announcement{nvda("Hello")},
			"VoiceOver said nothing this turn.\nNVDA said, in order:\n- Hello"},
		// Each reader's cut-off items are marked in its own feed.
		{"VoiceOver cut off", []Announcement{
			{Text: "First", VoiceOver: true, NVDA: true, VoiceOverCutOff: true},
			{Text: "link", VoiceOver: true, VoiceOverCutOff: true}, nvda("link"),
			both("Second")},
			"VoiceOver said, in order:\n- First (cut off)\n- link (cut off)\n- Second\nNVDA said, in order:\n- First\n- link\n- Second"},
		{"both cut off alike", []Announcement{
			{Text: "First", VoiceOver: true, NVDA: true, VoiceOverCutOff: true, NVDACutOff: true}, both("Second")},
			"VoiceOver said, in order:\n- First (cut off)\n- Second\nNVDA said the same."},
		{"NVDA alone cut off", []Announcement{
			{Text: "First", VoiceOver: true, NVDA: true, NVDACutOff: true}, both("Second")},
			"VoiceOver said, in order:\n- First\n- Second\nNVDA said, in order:\n- First (cut off)\n- Second"},
		// VoiceOver's braille display (Preset.VoiceOverBraille): its lines
		// after VoiceOver's feed, in neither reader's.
		{"braille", []Announcement{both("Okay"), both("button"), {Text: "OK btn", Braille: true}},
			"VoiceOver said, in order:\n- Okay\n- button\nVoiceOver braille: OK btn\nNVDA said the same."},
		{"braille panned alone", []Announcement{{Text: "dog.", Braille: true}},
			"VoiceOver said nothing this turn.\nVoiceOver braille: dog.\nNVDA said the same."},
		// The cursor's dots 7 and 8 lined up under its cells.
		{"braille cursor dots", []Announcement{{Text: "Home OK btn\n     ⣀⣀⣀⣀⣀⣀", Braille: true}},
			"VoiceOver said nothing this turn.\nVoiceOver braille: Home OK btn\n                        ⣀⣀⣀⣀⣀⣀\nNVDA said the same."},
	}
	for _, c := range cases {
		if got := DescribeAnnouncement(State{Announcement: c.said}); got != c.want {
			t.Errorf("%s: got\n%s\nwant\n%s", c.name, got, c.want)
		}
	}
}

// VoiceOver is a separate program: whatever NVDA's mode, the agent reads
// both feeds as in focus mode, and is never told VoiceOver is off.
func TestDescribeAnnouncementEveryNVDAMode(t *testing.T) {
	both := func(text string) Announcement { return Announcement{Text: text, VoiceOver: true, NVDA: true} }
	nvda := func(text string) Announcement { return Announcement{Text: text, NVDA: true} }
	vo := func(text string) Announcement { return Announcement{Text: text, VoiceOver: true} }
	for _, m := range action.NVDAModes() {
		for _, c := range []struct {
			name string
			said []Announcement
			want string
		}{
			{"silent", nil, "VoiceOver and NVDA said nothing this turn."},
			{"NVDA spoke", []Announcement{nvda("Save"), nvda("button")},
				"VoiceOver said nothing this turn.\nNVDA said, in order:\n- Save\n- button"},
			{"both spoke", []Announcement{both("Agree"), nvda("Save"), vo("Example"), vo("web content")},
				"VoiceOver said, in order:\n- Agree\n- Example\n- web content\nNVDA said, in order:\n- Agree\n- Save"},
		} {
			got := DescribeAnnouncement(State{Announcement: c.said, NVDAMode: m})
			if got != c.want {
				t.Errorf("mode %q, %s: got\n%s\nwant\n%s", m, c.name, got, c.want)
			}
			if strings.Contains(got, "VoiceOver is off") {
				t.Errorf("mode %q, %s: still says VoiceOver is off: %q", m, c.name, got)
			}
		}
	}
}

// Once NVDA has exited, the agent is told first, every turn, in place of the
// speech mode's reminder; VoiceOver's feed is described as ever.
func TestDescribeAnnouncementNVDAExited(t *testing.T) {
	vo := Announcement{Text: "Example", VoiceOver: true}
	got := DescribeAnnouncement(State{NVDAExited: true, NVDAMode: action.NVDAModeSleep, NVDASpeechMode: NVDASpeechOff, Announcement: []Announcement{vo}})
	want := "NVDA isn't running (it exited): it says nothing and every key reaches the page as pressed; VoiceOver goes on. An nvdaChangeMode action, where you have it, starts NVDA again; no key does.\n" +
		"VoiceOver said, in order:\n- Example\nNVDA said nothing this turn."
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	if got := DescribeAnnouncement(State{NVDAMode: action.NVDAModeSleep}); strings.Contains(got, "isn't running") {
		t.Errorf("sleep mode isn't exiting: %q", got)
	}
}

// When NVDA isn't talking normally, the agent is reminded of its speech mode
// first, every turn.
func TestDescribeAnnouncementSpeechMode(t *testing.T) {
	for m, want := range map[NVDASpeechMode]string{
		NVDASpeechOnDemand: `NVDA's speech mode is "on-demand" (NVDA+S changes it): NVDA speaks only when you ask it to report something`,
		NVDASpeechBeeps:    `NVDA's speech mode is "beeps" (NVDA+S changes it): NVDA beeps instead of speaking, shown as "(beep)".`,
		NVDASpeechOff:      `NVDA's speech mode is "off" (NVDA+S changes it): NVDA says nothing.`,
	} {
		got := DescribeAnnouncement(State{NVDASpeechMode: m})
		if !strings.HasPrefix(got, want) || !strings.HasSuffix(got, "VoiceOver and NVDA said nothing this turn.") {
			t.Errorf("%s: %q", m, got)
		}
	}
	for _, m := range []NVDASpeechMode{"", NVDASpeechTalk} {
		if got := DescribeAnnouncement(State{NVDASpeechMode: m}); got != "VoiceOver and NVDA said nothing this turn." {
			t.Errorf("%q: %q", m, got)
		}
	}
	bad := Blind()
	bad.NVDASpeechModes = []NVDASpeechMode{NVDASpeechOnDemand}
	if err := Validate(bad); err == nil {
		t.Error("Validate should require talk in NVDASpeechModes")
	}
	layout := Blind()
	layout.NVDAKeyboardLayout = NVDAKeyboardLaptop
	if err := Validate(layout); err != nil {
		t.Errorf("Validate laptop layout: %v", err)
	}
	layout.NVDAKeyboardLayout = "tablet"
	if err := Validate(layout); err == nil {
		t.Error("Validate should refuse an unknown NVDAKeyboardLayout")
	}
	punct := Blind()
	for _, level := range []VoiceOverPunctuation{"", VoiceOverPunctuationSome, VoiceOverPunctuationAll, VoiceOverPunctuationNone} {
		punct.VoiceOverPunctuation = level
		if err := Validate(punct); err != nil {
			t.Errorf("Validate VoiceOverPunctuation %q: %v", level, err)
		}
	}
	punct.VoiceOverPunctuation = "most"
	if err := Validate(punct); err == nil {
		t.Error("Validate should refuse an unknown VoiceOverPunctuation")
	}
	// Custom punctuation groups: VoiceOverPunctuation may name one; each
	// action, on each base.
	punct.VoiceOverPunctuationGroups = []VoiceOverPunctuationGroup{
		{Name: "Code", Base: VoiceOverPunctuationAll, Entries: []VoiceOverPunctuationEntry{
			{Symbol: "?", Action: VoiceOverPunctuationIgnore},
			{Symbol: "*", Action: VoiceOverPunctuationReplace, Replacement: "star"},
			{Symbol: "!", Action: VoiceOverPunctuationRemove},
		}},
		{Name: "Email", Entries: []VoiceOverPunctuationEntry{{Symbol: "?", Action: VoiceOverPunctuationRemove}}},
		{Name: "Quiet", Base: VoiceOverPunctuationNone},
	}
	for _, level := range []VoiceOverPunctuation{"Code", "Email", "Quiet", VoiceOverPunctuationAll} {
		punct.VoiceOverPunctuation = level
		if err := Validate(punct); err != nil {
			t.Errorf("Validate VoiceOverPunctuation %q with groups: %v", level, err)
		}
	}
	punct.VoiceOverPunctuation = "code"
	if err := Validate(punct); err == nil || !strings.Contains(err.Error(), `VoiceOverPunctuation: unknown setting "code"`) {
		t.Errorf("Validate should refuse a group name not given: %v", err)
	}
	punct.VoiceOverPunctuation = ""
	punct.VoiceOverPunctuationGroups = []VoiceOverPunctuationGroup{
		{Name: "Code", Base: "most", Entries: []VoiceOverPunctuationEntry{
			{Symbol: "", Action: VoiceOverPunctuationIgnore},
			{Symbol: "*", Action: VoiceOverPunctuationReplace},
			{Symbol: "!", Action: "skip"},
			{Symbol: "ab", Action: VoiceOverPunctuationRemove},
			{Symbol: "*", Action: VoiceOverPunctuationRemove},
			{Symbol: "a", Action: VoiceOverPunctuationRemove},
			{Symbol: " ", Action: VoiceOverPunctuationRemove},
			{Symbol: "\u2764\ufe0f", Action: VoiceOverPunctuationIgnore},
			{Symbol: "\u2764", Action: VoiceOverPunctuationRemove},
		}},
		{Name: "Code"},
		{Name: " "},
		{Name: "All"},
		{Name: " Pad "},
	}
	err := Validate(punct)
	if err == nil {
		t.Fatal("Validate should refuse bad punctuation groups")
	}
	for _, want := range []string{
		`VoiceOverPunctuationGroups[0]: unknown base "most"`,
		`VoiceOverPunctuationGroups[0].Entries[0]: empty symbol`,
		`VoiceOverPunctuationGroups[0].Entries[1]: replace without replacement text`,
		`VoiceOverPunctuationGroups[0].Entries[2]: unknown action "skip"`,
		`VoiceOverPunctuationGroups[0].Entries[3]: symbol "ab" is not one character`,
		`VoiceOverPunctuationGroups[0].Entries[4]: duplicate symbol "*"`,
		`Entries[5]: symbol "a" is not punctuation or a symbol`,
		`Entries[6]: symbol " " is not punctuation or a symbol`,
		`Entries[8]: duplicate symbol`,
		`VoiceOverPunctuationGroups[4]: name " Pad " has leading or trailing white space`,
		`VoiceOverPunctuationGroups[1]: duplicate name "Code"`,
		`VoiceOverPunctuationGroups[2]: empty name`,
		`VoiceOverPunctuationGroups[3]: name "All" is a built-in punctuation level`,
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q lacks %q", err, want)
		}
	}
}

// VoiceOver's Speech > Pronunciation substitutions: a word, an acronym or a
// symbol, by case or not; never an empty text or substitution, nor a text
// given twice (ignoring case when either entry does).
func TestValidateVoiceOverPronunciations(t *testing.T) {
	p := Blind()
	p.VoiceOverPronunciations = []VoiceOverPronunciation{
		{Text: "FAQ", Substitution: "frequently asked questions"},
		{Text: "faq", Substitution: "fack"}, // another case, both by case
		{Text: "wifi", Substitution: "why fye", IgnoreCase: true},
		{Text: "&", Substitution: "and"},
		{Text: ":-)", Substitution: "smiley"},
	}
	if err := Validate(p); err != nil {
		t.Errorf("Validate: %v", err)
	}
	p.VoiceOverPronunciations = []VoiceOverPronunciation{
		{Text: "", Substitution: "nothing"},
		{Text: " ", Substitution: "space"},
		{Text: "FAQ", Substitution: "frequently asked questions"},
		{Text: "FAQ", Substitution: "fack"},
		{Text: "WiFi", Substitution: "why fye"},
		{Text: "wifi", Substitution: "wiffy", IgnoreCase: true},
		{Text: "&", Substitution: " "},
		{Text: "OK"},
	}
	err := Validate(p)
	if err == nil {
		t.Fatal("Validate should refuse bad pronunciations")
	}
	for _, want := range []string{
		`VoiceOverPronunciations[0]: empty text`,
		`VoiceOverPronunciations[1]: empty text`,
		`VoiceOverPronunciations[3]: duplicate text "FAQ"`,
		`VoiceOverPronunciations[5]: duplicate text "wifi"`,
		`VoiceOverPronunciations[6]: empty substitution`,
		`VoiceOverPronunciations[7]: empty substitution`,
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q lacks %q", err, want)
		}
	}
	for _, unwanted := range []string{`VoiceOverPronunciations[2]`, `VoiceOverPronunciations[4]`} {
		if strings.Contains(err.Error(), unwanted) {
			t.Errorf("error %q names %s, a valid entry", err, unwanted)
		}
	}
}

func TestSaidFeeds(t *testing.T) {
	said := []Announcement{{Text: "a", VoiceOver: true, NVDA: true}, {Text: "b", NVDA: true}, {Text: "c", VoiceOver: true}}
	if got := VoiceOverSaid(said); !reflect.DeepEqual(got, []string{"a", "c"}) {
		t.Errorf("VoiceOverSaid = %q", got)
	}
	if got := NVDASaid(said); !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Errorf("NVDASaid = %q", got)
	}
	if got := NVDASaid(nil); got == nil || len(got) != 0 {
		t.Errorf("NVDASaid(nil) = %#v, want empty", got)
	}
}

// Blind can't set the modes a blind user can't work in (Sleep, Speech): the
// schema doesn't offer them and Check refuses them. A preset without
// NVDAModes allows every mode; one that sets them must include Focus.
func TestNVDAModesRestriction(t *testing.T) {
	mode := func(m action.NVDAMode) action.Action {
		return action.Action{Type: action.TypeNVDAChangeMode, Data: action.NVDAChangeMode{Mode: m}}
	}
	blind := Blind()
	for _, m := range []action.NVDAMode{action.NVDAModeSleep, "Speech"} { // Speech is no longer a mode at all
		if err := Check(blind, mode(m)); err == nil {
			t.Errorf("blind allows %q", m)
		}
	}
	for _, m := range []action.NVDAMode{"", action.NVDAModeFocus, action.NVDAModeBrowse, action.NVDAModeOneKeyPass,
		action.NVDAModeInputHelp, action.NVDAModeReview, action.NVDAModeNativeSelection} {
		if err := Check(blind, mode(m)); err != nil {
			t.Errorf("blind refuses %q: %v", m, err)
		}
	}
	s, err := Schema(blind, jsonschema.DialectClaude)
	if err != nil {
		t.Fatal(err)
	}
	enum := s["properties"].(map[string]any)["data"].(map[string]any)["properties"].(map[string]any)["mode"].(map[string]any)["enum"]
	if want := []any{"Focus", "Browse", "One-key pass-through", "Input help", "Review", "Native selection"}; !reflect.DeepEqual(enum, want) {
		t.Errorf("blind mode enum = %v, want %v", enum, want)
	}
	// In the strict dialect mode is nullable, in nvdaChangeMode's own variant:
	// the narrowed enum keeps null.
	s, err = Schema(blind, jsonschema.DialectOpenAIStrict)
	if err != nil {
		t.Fatal(err)
	}
	strictMode := schemaData(s, action.TypeNVDAChangeMode)["properties"].(map[string]any)["mode"].(map[string]any)
	if want := []any{"Focus", "Browse", "One-key pass-through", "Input help", "Review", "Native selection", nil}; !reflect.DeepEqual(strictMode["enum"], want) {
		t.Errorf("blind strict mode enum = %v, want %v", strictMode["enum"], want)
	}
	// Other presets aren't restricted: one without NVDAModes allows every mode.
	open := Blind()
	open.NVDAModes = nil
	if err := Check(open, mode(action.NVDAModeSleep)); err != nil {
		t.Errorf("unrestricted preset refuses Sleep: %v", err)
	}
	// Fresh copies: changing one Blind() doesn't change the next.
	blind.NVDAModes[0] = action.NVDAModeSleep
	if Blind().NVDAModes[0] != action.NVDAModeFocus {
		t.Error("Blind() shares its NVDAModes")
	}
	for _, modes := range [][]action.NVDAMode{{action.NVDAModeBrowse}, {action.NVDAModeFocus, "Hover"}} {
		bad := Blind()
		bad.NVDAModes = modes
		if err := Validate(bad); err == nil {
			t.Errorf("Validate accepts NVDAModes %q", modes)
		}
	}
}

// VoiceOverMacColorPanel is off by default, and needs Perceive.Focused: with
// no screen reader listening, no colour chooser opens.
func TestValidateMacColorPanel(t *testing.T) {
	if Blind().VoiceOverMacColorPanel {
		t.Error("VoiceOverMacColorPanel on by default")
	}
	p := Blind()
	p.VoiceOverMacColorPanel = true
	if err := Validate(p); err != nil {
		t.Errorf("VoiceOverMacColorPanel with Perceive.Focused: %v", err)
	}
	p.Perceive.Focused = false
	if err := Validate(p); err == nil || !strings.Contains(err.Error(), "VoiceOverMacColorPanel needs Perceive.Focused") {
		t.Errorf("VoiceOverMacColorPanel without Perceive.Focused: %v", err)
	}
	p.VoiceOverMacColorPanel = false
	if err := Validate(p); err != nil && strings.Contains(err.Error(), "VoiceOverMacColorPanel") {
		t.Errorf("VoiceOverMacColorPanel off: %v", err)
	}
}

// VoiceOverMacPrintPreview is off by default, and needs Perceive.Focused:
// with no screen reader listening, no print preview opens.
func TestValidateMacPrintPreview(t *testing.T) {
	if Blind().VoiceOverMacPrintPreview {
		t.Error("VoiceOverMacPrintPreview on by default")
	}
	p := Blind()
	p.VoiceOverMacPrintPreview = true
	if err := Validate(p); err != nil {
		t.Errorf("VoiceOverMacPrintPreview with Perceive.Focused: %v", err)
	}
	p.Perceive.Focused = false
	if err := Validate(p); err == nil || !strings.Contains(err.Error(), "VoiceOverMacPrintPreview needs Perceive.Focused") {
		t.Errorf("VoiceOverMacPrintPreview without Perceive.Focused: %v", err)
	}
	p.VoiceOverMacPrintPreview = false
	if err := Validate(p); err != nil && strings.Contains(err.Error(), "VoiceOverMacPrintPreview") {
		t.Errorf("VoiceOverMacPrintPreview off: %v", err)
	}
}
