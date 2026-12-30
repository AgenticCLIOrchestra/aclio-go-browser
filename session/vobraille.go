package session

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// VoiceOver's Braille Keyboard Input (macOS 26), Apple's
// https://support.apple.com/guide/voiceover/braille-keyboard-input-vo1caec52b00/mac:
// "With VoiceOver on, press VO-Y to turn Braille Keyboard Input on or off."
// It lets you "type braille and execute braille commands—just like you
// would on an external braille display", "using the letter keys
// corresponding to each of the eight braille dots and the Space key": "On a
// U.S. English keyboard, use ASDF and JKL; for the 8 braille dots". The
// dots are the Perkins layout (AppleVis, macOS Tahoe: "F, D, S, J, K, L, A
// and semicolon act as braille dots 1–8"): F, D, S dots 1-3, J, K, L dots
// 4-6, A dot 7 and ; dot 8 (voBrailleDotKeys).
//
// VO-Y turns it on or off for the session (voState.braille), saying
// "Braille keyboard input on" / "off": Apple prints no words for it, so
// they are an approximation (low confidence), kept in voWords as NumPad
// Commander's are. While it is on, a chord of those keys pressed together,
// written as the session writes two arrows together ("f+j", "d+k+Space"),
// is VoiceOver's: it reaches neither NVDA nor the page as a key, and cuts
// VoiceOver's speech off. Keys with a modifier, and every other key, keep
// their meaning. Where NVDA's browse mode (or another of its modes that
// look at the keys) would take the key, it wins, as it does over Quick
// Nav's letters (voiceOverKey): the keys are then NVDA's, as with the mode
// off. A type action's characters go one at a time, each a key alone.
//
//   - Without Space a chord types a character: "By default, VoiceOver uses
//     uncontracted six-dot braille to display braille output and interpret
//     braille input" (Apple, vo15607), so the chord's dots 1-6 are a cell
//     of uncontracted English braille (UEB grade 1, voBrailleCells), with
//     its capital (dot 6) and numeric (dots 3-4-5-6) indicators for the
//     next letter and the digits up to the next space. Space alone types a
//     space. The character goes into the focused text field as if typed,
//     the field's input events firing (no key events: VoiceOver isn't a
//     keyboard), and VoiceOver echoes it at its typing echo
//     (Preset.VoiceOverTypingEcho, voiceover_editing.go). Outside a text
//     field a character chord does nothing. While VoiceOver's menus, Find
//     field, label field or scrolling have the keys, the character goes to
//     them as its key would.
//   - With Space a chord is one of Apple's braille display commands
//     (https://support.apple.com/en-us/103560, voBrailleCommands): most run
//     the session's VO key for them, said as that key says it (Find VO-F,
//     Read contents VO-A, text attributes VO-T, Select all VO-Shift-A,
//     Help VO-H, Keyboard Help VO-K, custom label VO-/, Screen Curtain
//     VO-Shift-Fn-F11, VoiceOver Utility VO-Fn-F8 and Go to Desktop
//     VO-Shift-D, the last two leaving the browser); pausing and muting
//     speech, scrolling a page and saying the page number run Trackpad
//     Commander's gesture for them, Read page starting at the top the
//     two-finger flick up's reading from the first item (voBrailleDo);
//     Select left / right press Shift-ArrowLeft / Shift-ArrowRight in a
//     focused text field (voBrailleSelectKey); Escape,
//     Delete, Return and Tab are those keys (the last three reaching the
//     page, VoiceOver echoing a field's change); panning moves the braille
//     display along its line, and on to the next or previous one, with
//     preset.Preset's VoiceOverBraille on
//     (voBraillePanned), and has no braille display to pan with it off; the
//     announcement history shows VoiceOver's last 30 announcements on the
//     display, Up Arrow and Down Arrow going through them
//     (voBrailleToggleHistory), and has no display to show them on with it
//     off; the modifier mappings add Shift, Command, Control, Option or Fn
//     to the next braille key, or latch it, the key then pressed on the
//     page as a press action of it is (voBrailleMapModifier); the volume,
//     Translate and contracted braille aren't simulated. Dot 7 alone is
//     Delete and dot 8 alone Return, as on Apple's 8-dot list.
//
// NVDA hears none of the keys, only their effects through its own rules (a
// focus change, the page's reaction). Keyboard help (VO-K) says a chord's
// name ("Dots 1-4-5 + Space", low confidence) and its command or
// character, and the Commands menu (VO-H-H) lists the commands under
// "Braille Keyboard Input" while it is on.

// voBrailleDotKeys are the keys of the eight dots, by key name as a press
// action writes it (lowercase; Semicolon too), as AppleVis gives them.
var voBrailleDotKeys = map[string]int{
	"f": 1, "d": 2, "s": 3,
	"j": 4, "k": 5, "l": 6,
	"a": 7, ";": 8,
}

// voBrailleKeyOf is the key of each dot, 1 to 8.
var voBrailleKeyOf = [9]string{"", "f", "d", "s", "j", "k", "l", "a", ";"}

// voBrailleCells are uncontracted English braille's (UEB grade 1) cells,
// by their dots in order ("145"), as VoiceOver's default braille table
// reads them: the letters, then the punctuation. The single place to
// correct them.
var voBrailleCells = map[string]rune{
	"1": 'a', "12": 'b', "14": 'c', "145": 'd', "15": 'e',
	"124": 'f', "1245": 'g', "125": 'h', "24": 'i', "245": 'j',
	"13": 'k', "123": 'l', "134": 'm', "1345": 'n', "135": 'o',
	"1234": 'p', "12345": 'q', "1235": 'r', "234": 's', "2345": 't',
	"136": 'u', "1236": 'v', "2456": 'w', "1346": 'x', "13456": 'y', "1356": 'z',
	"2": ',', "23": ';', "25": ':', "256": '.', "235": '!', "236": '?',
	"3": '\'', "36": '-',
}

// UEB's indicators: dot 6 makes the next letter a capital, dots 3-4-5-6
// make the letters a to j digits 1 to 0 until a space.
const (
	voBrailleCapital = "6"
	voBrailleNumeric = "3456"
)

// voBrailleDigits are the digits the letters a to j are after the numeric
// indicator.
var voBrailleDigits = map[rune]rune{
	'a': '1', 'b': '2', 'c': '3', 'd': '4', 'e': '5',
	'f': '6', 'g': '7', 'h': '8', 'i': '9', 'j': '0',
}

// voBrailleChord is keys pressed together: the dots (bit n-1 for dot n)
// and Space.
type voBrailleChord struct {
	dots  uint8
	space bool
}

// voBrailleChordOf is key s, as a press action writes it, as a chord of
// the dot keys and Space, each once ("f+j", "d+k+Space", " " for Space),
// and whether it is one.
func voBrailleChordOf(s string) (voBrailleChord, bool) {
	var c voBrailleChord
	if s != "" && strings.TrimSpace(s) == "" {
		return voBrailleChord{space: true}, s == " "
	}
	parts := strings.Split(strings.ReplaceAll(s, " ", ""), "+")
	for _, p := range parts {
		if p == "Space" {
			if c.space {
				return voBrailleChord{}, false
			}
			c.space = true
			continue
		}
		if p == "Semicolon" {
			p = ";"
		}
		dot, ok := voBrailleDotKeys[p]
		if !ok || c.dots&(1<<(dot-1)) != 0 {
			return voBrailleChord{}, false
		}
		c.dots |= 1 << (dot - 1)
	}
	return c, true
}

// voBrailleChordFor is the chord of dots ("145", in any order) and space.
func voBrailleChordFor(dots string, space bool) voBrailleChord {
	c := voBrailleChord{space: space}
	for _, r := range dots {
		c.dots |= 1 << (r - '1')
	}
	return c
}

// voBrailleList is c's dots, in order.
func voBrailleList(c voBrailleChord) []int {
	var out []int
	for d := 1; d <= 8; d++ {
		if c.dots&(1<<(d-1)) != 0 {
			out = append(out, d)
		}
	}
	return out
}

// voBrailleCell is c's dots written in order ("145").
func voBrailleCell(c voBrailleChord) string {
	var b strings.Builder
	for _, d := range voBrailleList(c) {
		b.WriteString(strconv.Itoa(d))
	}
	return b.String()
}

// voBrailleWritten is c as a press action writes it: its keys in dot order, then
// Space ("f+j", "d+k+Space", "Space").
func voBrailleWritten(c voBrailleChord) string {
	var parts []string
	for _, d := range voBrailleList(c) {
		parts = append(parts, voBrailleKeyOf[d])
	}
	if c.space {
		parts = append(parts, "Space")
	}
	return strings.Join(parts, "+")
}

// voBrailleName is c as VoiceOver's keyboard help and Commands menu name it, as
// Apple writes a braille display's keys: "Dot 1", "Dots 1-4", "Dots 1-4-5
// + Space", "Space" (low confidence: Apple prints none of them).
func voBrailleName(c voBrailleChord) string {
	ds := voBrailleList(c)
	var s string
	switch len(ds) {
	case 0:
		return "Space"
	case 1:
		s = fmt.Sprintf("Dot %d", ds[0])
	default:
		var ns []string
		for _, d := range ds {
			ns = append(ns, strconv.Itoa(d))
		}
		s = "Dots " + strings.Join(ns, "-")
	}
	if c.space {
		s += " + Space"
	}
	return s
}

// voBrailleKind is what a command chord does.
type voBrailleKind int

const (
	voBrailleKey            voBrailleKind = iota // the VO key's command (as the key does)
	voBrailleEscape                              // Escape
	voBraillePage                                // a key reaching the page (Tab, Delete, Return)
	voBraillePan                                 // panning the braille display (VoiceOverBraille on; else there is none)
	voBrailleSpeechPause                         // pause or continue speech, as Trackpad Commander's two-finger tap
	voBrailleSpeechMute                          // speech on or off, as Trackpad Commander's three-finger double-tap
	voBrailleScroll                              // scroll the page one page (voBrailleScrollBy), as a three-finger flick
	voBrailleScrollPage                          // say the scroll page, as Trackpad Commander's three-finger tap
	voBrailleReadTop                             // read the page from its first item, as VO-Home then VO-A
	voBrailleSelect                              // Shift plus an arrow (its key) sent to the focused text field
	voBrailleHistory                             // the announcement history on the braille display, open or closed
	voBrailleModifier                            // the next braille key gets this modifier (its key)
	voBrailleModifierToggle                      // this modifier (its key) latched on or off for every braille key
	voBrailleNotSimulated                        // Apple's command, which the session has no key for
)

// voBrailleScrollBy is the way each scroll command moves the page, by its
// words in Apple's list: dx, dy in pages.
var voBrailleScrollBy = map[string][2]int{
	"Scroll left one page":  {-1, 0},
	"Scroll right one page": {1, 0},
	"Scroll up one page":    {0, -1},
	"Scroll down one page":  {0, 1},
}

// voBrailleKeyless reports whether cmd is a command with no VO key the
// session runs it by, its gesture's command run instead (voBrailleDo).
func voBrailleKeyless(cmd voBrailleCommand) bool {
	switch cmd.kind {
	case voBrailleSpeechPause, voBrailleSpeechMute, voBrailleScroll, voBrailleScrollPage, voBrailleReadTop, voBrailleSelect:
		return true
	}
	return false
}

// voBrailleDo runs keyless command chord c (voBrailleKeyless) with
// VoiceOver on and taking it, as Trackpad Commander's gesture for it does
// (votrackpad.go's voTrackpadDo): pause or continue speech as the
// two-finger tap, speech on or off as the three-finger double-tap, a page
// scrolled as a three-finger flick (voScrolled, the boundary sound when it
// can't move), the scroll page said as the three-finger tap, the page read
// from the top as the two-finger flick up (voReadFromTop). Select left /
// right send their Shift-arrow to the focused text field
// (voBrailleSelectKey). open is
// whether VoiceOver's rotor menus, Item Chooser or Actions menu have the
// keys; they, its Find and label fields and scrolling keep them, the
// command doing nothing, as the gestures do. At the window level
// (vowindow.go) all but pausing and muting do nothing, as there. pt is
// voBeforePauseTap's, taken before the chord cut VoiceOver's speech off.
// Call it with a's lock held.
func voBrailleDo(a *announcer, c voBrailleChord, cmd voBrailleCommand, open bool, pt voPauseTap) (*string, error) {
	label := voBrailleLabel(c, cmd)
	msg := func(s string) (*string, error) { s = label + s; return &s, nil }
	if open || a.vo.findOpen || a.vo.labelOpen || a.vo.scrolling {
		return msg("VoiceOver's menu, Find field, custom label field or scrolling has the keys: this command isn't simulated there, and nothing happened; the keys reached neither NVDA nor the page (f+d+Space, Escape, closes it).")
	}
	if (cmd.kind == voBrailleScroll || cmd.kind == voBrailleScrollPage || cmd.kind == voBrailleReadTop || cmd.kind == voBrailleSelect) && voAtWindow(a) {
		return msg(voWindowRefuse(a, voCursorOf(a).window))
	}
	switch cmd.kind {
	case voBrailleReadTop:
		res, err := voReadFromTop(a)
		if err != nil || res == nil {
			return res, err
		}
		return msg(*res)
	case voBrailleSelect:
		return msg(voBrailleSelectKey(a, cmd))
	case voBrailleSpeechPause:
		return msg(voPauseSpeech(a, pt, voBrailleName(c), "another press of "+voBrailleName(c), "keys"))
	case voBrailleSpeechMute:
		return msg(voToggleMute(a, "another press of Dots 1-3-4 + Space or Dots 1-3-4-7 + Space", "keys"))
	case voBrailleScroll:
		d := voBrailleScrollBy[cmd.what]
		r, err := voScrollBy(a, d[0], d[1], true, false)
		if err != nil {
			return nil, err
		}
		return msg(voScrolled(a, r, d[0], d[1], true))
	}
	res, err := voSayScrollPage(a)
	if err != nil || res == nil {
		return res, err
	}
	return msg(*res)
}

// voBrailleCommand is the command a chord is: its kind, the key it stands
// for (as a press action writes it, "" for none) and Apple's words for it.
type voBrailleCommand struct {
	kind voBrailleKind
	key  string
	what string
}

// voBrailleCommandRow is a chord of Apple's list, by its dots, with its
// command.
type voBrailleCommandRow struct {
	dots  string
	space bool
	cmd   voBrailleCommand
}

// voBrailleCommands are Apple's braille display commands (103560), in its
// order: Navigation, Scrolling, Rotor, Interaction, Reading, Editing,
// Control, Braille, 8-dot. A command the session has a VO key for runs
// that key (voBrailleKey); pausing and muting speech, scrolling a page and
// the page number, which have only a Trackpad Commander gesture, run its
// command (voBrailleDo), as do Read page starting at the top (VO-Home's
// first item, then VO-A's reading to the end: medium confidence) and
// Select left / right (Shift-ArrowLeft / Shift-ArrowRight sent to the
// focused text field: low confidence, Apple gives the names only). The
// announcement history shows VoiceOver's recent announcements on the
// braille display (voBrailleToggleHistory), and the modifier mappings add
// Shift, Command, Control, Option or Fn to the next braille key, or latch
// it (voBrailleMapModifier; low confidence). The volume, Translate and
// contracted braille, which the session has nothing for, are not
// simulated (README, Braille Keyboard Input).
var voBrailleCommands = []voBrailleCommandRow{
	// Navigation.
	{"1", true, voBrailleCommand{voBrailleKey, "VO+ArrowLeft", "Move to previous item"}},
	{"4", true, voBrailleCommand{voBrailleKey, "VO+ArrowRight", "Move to next item"}},
	{"3", true, voBrailleCommand{voBrailleKey, "VO+ArrowUp", "Move up"}},
	{"6", true, voBrailleCommand{voBrailleKey, "VO+ArrowDown", "Move down"}},
	{"123", true, voBrailleCommand{voBrailleKey, "VO+Home", "Go to first item"}},
	{"456", true, voBrailleCommand{voBrailleKey, "VO+End", "Go to last item"}},
	{"236", true, voBrailleCommand{voBrailleKey, "VO+Shift+ArrowDown", "Start Interacting"}},
	{"356", true, voBrailleCommand{voBrailleKey, "VO+Shift+ArrowUp", "Stop Interacting"}},
	{"24", true, voBrailleCommand{voBrailleKey, "VO+I", "Item Chooser"}},
	{"124", true, voBrailleCommand{voBrailleKey, "VO+F", "Find"}},
	{"234", true, voBrailleCommand{voBrailleKey, "VO+M", "Go to Menu bar"}},
	{"25", true, voBrailleCommand{voBrailleKey, "VO+Shift+M", "Open Shortcut Menu"}},
	{"12", true, voBrailleCommand{voBrailleEscape, "Escape", "Escape"}},
	// Scrolling.
	{"246", true, voBrailleCommand{voBrailleScroll, "", "Scroll left one page"}},
	{"135", true, voBrailleCommand{voBrailleScroll, "", "Scroll right one page"}},
	{"3456", true, voBrailleCommand{voBrailleScroll, "", "Scroll up one page"}},
	{"1456", true, voBrailleCommand{voBrailleScroll, "", "Scroll down one page"}},
	{"34", true, voBrailleCommand{voBrailleScrollPage, "", "Speak page number or rows being displayed"}},
	// Rotor.
	{"23", true, voBrailleCommand{voBrailleKey, "VO+Command+ArrowLeft", "Select previous rotor setting"}},
	{"56", true, voBrailleCommand{voBrailleKey, "VO+Command+ArrowRight", "Select next rotor setting"}},
	// Interaction.
	{"36", true, voBrailleCommand{voBrailleKey, "VO+Space", "Perform action for item"}},
	{"345", true, voBrailleCommand{voBrailleNotSimulated, "", "Increase Volume"}},
	{"126", true, voBrailleCommand{voBrailleNotSimulated, "", "Decrease Volume"}},
	// Reading.
	{"2456", true, voBrailleCommand{voBrailleReadTop, "", "Read page starting at the top"}},
	{"1235", true, voBrailleCommand{voBrailleKey, "VO+A", "Read contents of the VoiceOver Cursor"}},
	{"23456", true, voBrailleCommand{voBrailleKey, "VO+T", "Read text attributes"}},
	// Editing.
	{"2356", true, voBrailleCommand{voBrailleKey, "VO+Shift+A", "Select all"}},
	{"235", true, voBrailleCommand{voBrailleSelect, "Shift+ArrowLeft", "Select left"}},
	{"256", true, voBrailleCommand{voBrailleSelect, "Shift+ArrowRight", "Select right"}},
	// Control.
	{"136", true, voBrailleCommand{voBrailleKey, "VO+Fn+F8", "Open VoiceOver Utility"}},
	{"123456", true, voBrailleCommand{voBrailleKey, "VO+Shift+Fn+F11", "Toggle Screen Curtain on and off"}},
	{"1234", true, voBrailleCommand{voBrailleSpeechPause, "", "Pause or continue speech"}},
	{"134", true, voBrailleCommand{voBrailleSpeechMute, "", "Toggle speech on or off"}},
	{"125", true, voBrailleCommand{voBrailleKey, "VO+H", "Open VoiceOver Help"}},
	{"13", true, voBrailleCommand{voBrailleKey, "VO+K", "Keyboard Help"}},
	{"12346", true, voBrailleCommand{voBrailleKey, "VO+Slash", "Create custom label"}},
	{"12345", true, voBrailleCommand{voBrailleKey, "VO+Shift+Q", "Toggle QuickNav"}},
	// Braille.
	{"2", true, voBrailleCommand{voBraillePan, "", "Pan braille to the left"}},
	{"5", true, voBrailleCommand{voBraillePan, "", "Pan braille to the right"}},
	{"1345", true, voBrailleCommand{voBrailleHistory, "", "Toggle announcement history"}},
	{"45", true, voBrailleCommand{voBrailleNotSimulated, "", "Translate"}},
	{"145", true, voBrailleCommand{voBraillePage, "Backspace", "Map Braille key to Delete key"}},
	{"15", true, voBrailleCommand{voBraillePage, "Enter", "Map Braille key to Return key"}},
	{"2345", true, voBrailleCommand{voBraillePage, "Tab", "Map Braille key to Tab key"}},
	{"1245", true, voBrailleCommand{voBrailleNotSimulated, "", "Switch between contracted and uncontracted braille"}},
	// 8-dot.
	{"2567", true, voBrailleCommand{voBrailleKey, "VO+Shift+D", "Go to Desktop"}},
	{"137", true, voBrailleCommand{voBrailleKey, "VO+K", "Keyboard Help"}},
	{"1347", true, voBrailleCommand{voBrailleSpeechMute, "", "Toggle Speech On or Off"}},
	{"47", true, voBrailleCommand{voBrailleModifier, "Shift", "Map Braille key to Shift key"}},
	{"48", true, voBrailleCommand{voBrailleModifierToggle, "Shift", "Map Braille key to toggle Shift key"}},
	{"17", true, voBrailleCommand{voBrailleModifier, "Meta", "Map Braille key to Command key"}},
	{"18", true, voBrailleCommand{voBrailleModifierToggle, "Meta", "Map Braille key to toggle Command key"}},
	{"37", true, voBrailleCommand{voBrailleModifier, "Control", "Map Braille key to Control key"}},
	{"38", true, voBrailleCommand{voBrailleModifierToggle, "Control", "Map Braille key to toggle Control key"}},
	{"27", true, voBrailleCommand{voBrailleModifier, "Alt", "Map Braille key to Option key"}},
	{"28", true, voBrailleCommand{voBrailleModifierToggle, "Alt", "Map Braille key to toggle Option key"}},
	{"57", true, voBrailleCommand{voBrailleModifier, "Fn", "Map Braille key to Fn key"}},
	{"58", true, voBrailleCommand{voBrailleModifierToggle, "Fn", "Map Braille key to toggle Fn key"}},
	{"7", false, voBrailleCommand{voBraillePage, "Backspace", "Map Braille key to Delete key"}},
	{"7", true, voBrailleCommand{voBraillePage, "Backspace", "Map Braille key to Delete key"}},
	{"8", false, voBrailleCommand{voBraillePage, "Enter", "Map Braille key to Return key"}},
	{"8", true, voBrailleCommand{voBraillePage, "Enter", "Map Braille key to Return key"}},
}

// voBrailleCommandOf is chord c's command, and whether Apple's list has
// one for it.
func voBrailleCommandOf(c voBrailleChord) (voBrailleCommand, bool) {
	for _, row := range voBrailleCommands {
		if voBrailleChordFor(row.dots, row.space) == c {
			return row.cmd, true
		}
	}
	return voBrailleCommand{}, false
}

// voBrailleTakes is chord s while Braille Keyboard Input is on, and
// whether VoiceOver takes s as one: every chord of the dot keys and Space,
// a command or not.
func voBrailleTakes(a *announcer, s string) (voBrailleChord, bool) {
	if a == nil || a.vo == nil || !a.vo.braille {
		return voBrailleChord{}, false
	}
	return voBrailleChordOf(s)
}

// voBrailleIsCommand reports whether chord c is a command (Space with
// dots, or dot 7 or dot 8 alone) rather than a character.
func voBrailleIsCommand(c voBrailleChord) bool {
	if c.space {
		return c.dots != 0
	}
	_, ok := voBrailleCommandOf(c)
	return ok
}

// voBrailleCharOf is what character chord c types, translated with a's
// indicators (capital, numeric), which it updates: the text ("" for none)
// and, for none, why. Call it with a's lock held.
func voBrailleCharOf(a *announcer, c voBrailleChord) (string, string) {
	vo := a.vo
	if c.space && c.dots == 0 {
		vo.brailleCap, vo.brailleNum = false, false
		return " ", ""
	}
	if c.dots&0xc0 != 0 {
		vo.brailleCap, vo.brailleNum = false, false
		return "", "dots 7 and 8 with others aren't a character in uncontracted six-dot braille, so VoiceOver typed nothing"
	}
	switch cell := voBrailleCell(c); cell {
	case voBrailleCapital:
		vo.brailleCap = true
		return "", "it is the capital indicator: VoiceOver typed nothing, and the next letter is a capital"
	case voBrailleNumeric:
		vo.brailleNum, vo.brailleCap = true, false
		return "", "it is the numeric indicator: VoiceOver typed nothing, and the letters a to j are the digits 1 to 0 up to the next space"
	default:
		r, ok := voBrailleCells[cell]
		capital, number := vo.brailleCap, vo.brailleNum
		vo.brailleCap = false
		if !ok {
			vo.brailleNum = false
			return "", "it is no character of uncontracted English braille here, so VoiceOver typed nothing"
		}
		if d, ok := voBrailleDigits[r]; number && ok {
			return string(d), ""
		}
		if r != ',' && r != '.' {
			vo.brailleNum = false
		}
		if capital {
			return strings.ToUpper(string(r)), ""
		}
		return string(r), ""
	}
}

// voBrailleLabel starts a result for chord c (with command cmd, if any).
func voBrailleLabel(c voBrailleChord, cmd voBrailleCommand) string {
	if cmd.what == "" {
		return fmt.Sprintf("Braille keyboard input, %s (%s): ", voBrailleWritten(c), voBrailleName(c))
	}
	return fmt.Sprintf("Braille keyboard input, %s (%s, %s): ", voBrailleWritten(c), voBrailleName(c), cmd.what)
}

// voBrailleNotDone is the result for command chord c that does nothing:
// one Apple's list lacks, panning, or a command the session has no key for.
func voBrailleNotDone(c voBrailleChord, cmd voBrailleCommand, ok bool) string {
	switch {
	case !ok:
		return voBrailleLabel(c, cmd) + "Apple's braille commands have no command for these keys, so VoiceOver did nothing; they reached neither NVDA nor the page (VO+Y turns Braille Keyboard Input off)."
	case cmd.kind == voBraillePan:
		return voBrailleLabel(c, cmd) + "there is no braille display to pan here: nothing happened, and the keys reached neither NVDA nor the page."
	case cmd.kind == voBrailleHistory:
		return voBrailleLabel(c, cmd) + "there is no braille display to show the announcement history on here: nothing happened, and the keys reached neither NVDA nor the page."
	}
	return voBrailleLabel(c, cmd) + "this command isn't simulated: nothing happened, and the keys reached neither NVDA nor the page."
}

// voToggleBraille is VO-Y: Braille Keyboard Input on or off for the
// session, VoiceOver saying which (voWords, low confidence); it reports
// what changed.
func voToggleBraille(a *announcer, k key) string {
	a.vo.braille = !a.vo.braille
	a.vo.brailleCap, a.vo.brailleNum = false, false
	a.vo.brailleHeld, a.vo.brailleLatched = 0, 0
	a.vo.historyOpen = false // its chord can't close it any more
	doc := voCommandDoc(k)
	if a.vo.braille {
		sayVOOwn(a, voWords["brailleOn"])
		return fmt.Sprintf("VO+Y (%q): VoiceOver turned Braille Keyboard Input on (the words are low confidence: Apple prints none). The home-row keys are braille dots now: f d s are dots 1 2 3, j k l dots 4 5 6, a dot 7 and ; dot 8. Press them together as one key: without Space a chord types a character of uncontracted English braille into the focused text field (f is \"a\", f+d \"b\", f+j \"c\"; Space alone a space; l, dot 6, makes the next letter a capital, s+j+k+l the letters a to j digits), VoiceOver echoing it; with Space it is a braille command (f+Space / j+Space previous / next item, s+Space / l+Space up / down, d+s+l+Space / s+k+l+Space start / stop interacting, s+l+Space performs the action, d+j+Space the Item Chooser, f+d+Space Escape, f+j+k+Space Delete, f+k+Space Return, d+s+j+k+Space Tab); a alone is Delete, ; alone Return. Where NVDA's browse mode takes the keys it still does; elsewhere they reach neither NVDA nor the page as keys. Other keys keep their meaning; VO+Y turns it off.", doc)
	}
	sayVOOwn(a, voWords["brailleOff"])
	return fmt.Sprintf("VO+Y (%q): VoiceOver turned Braille Keyboard Input off: the home-row keys and Space reach NVDA and the page again.", doc)
}

// voBrailleHelp is keyboard help (VO-K) for chord c while Braille Keyboard
// Input is on: VoiceOver says its name and its command or character, doing
// nothing (low confidence).
func voBrailleHelp(a *announcer, c voBrailleChord) string {
	sayVOOwn(a, voBrailleName(c))
	const rest = "nothing happened, and they reached neither the page nor NVDA (Escape leaves keyboard help)."
	if cmd, ok := voBrailleCommandOf(c); ok {
		sayVOOwn(a, cmd.what)
		return fmt.Sprintf("VoiceOver's keyboard help described these keys (Braille Keyboard Input's %s) instead of doing it: %s", cmd.what, rest)
	}
	if c.space && c.dots == 0 {
		sayVOOwn(a, voiceOverCharName(voSpeechOf(a).lang, ' '))
		return "VoiceOver's keyboard help said the braille character Space types (a space) instead of typing it: " + rest
	}
	if r, ok := voBrailleCells[voBrailleCell(c)]; ok && !c.space {
		sayVOOwn(a, voiceOverCharName(voSpeechOf(a).lang, r))
		return fmt.Sprintf("VoiceOver's keyboard help said the braille character these keys type (%q) instead of typing it: %s", string(r), rest)
	}
	return "VoiceOver's keyboard help said the keys' name instead of doing anything (Braille Keyboard Input has no command for them, nor a character in uncontracted English braille): " + rest
}

// voBrailleCategory is the Commands menu's category for Braille Keyboard
// Input's commands, there while it is on. Apple prints neither the
// category's name nor where it goes: low confidence.
const voBrailleCategory = "Braille Keyboard Input"

// voBrailleMenuCommands are Braille Keyboard Input's commands as the
// Commands menu lists them, in Apple's order, keys written as press actions
// write them.
func voBrailleMenuCommands() []voCommand {
	var out []voCommand
	for _, row := range voBrailleCommands {
		out = append(out, voCommand{key: voBrailleWritten(voBrailleChordFor(row.dots, row.space)), category: voBrailleCategory, desc: row.cmd.what})
	}
	return out
}

// voBrailleInField reports whether a's focus is in a text field of the
// page a braille character can go into.
func voBrailleInField(a *announcer) bool {
	fe := voFocused(a)
	return fe != nil && fe.Editable
}

// voBrailleType types character chord c into the focused text field, with
// VoiceOver taking it and a's lock held, and reports what happened.
func voBrailleType(a *announcer, c voBrailleChord) (bool, *string, error) {
	label := voBrailleLabel(c, voBrailleCommand{})
	text, why := voBrailleCharOf(a, c)
	if text == "" {
		s := label + why + "; the keys reached neither NVDA nor the page."
		return true, &s, nil
	}
	if chromeFieldFocused(a.nvda) {
		s := label + fmt.Sprintf("typing braille into Chrome's address bar or find bar isn't simulated: %q wasn't typed, and the keys reached neither NVDA nor the page.", text)
		return true, &s, nil
	}
	if a.page == nil || !voBrailleInField(a) {
		s := label + fmt.Sprintf("focus isn't in a text field, so VoiceOver typed nothing (%q); the keys reached neither NVDA nor the page.", text)
		return true, &s, nil
	}
	if err := voBrailleInsert(a, text); err != nil {
		return true, nil, err
	}
	s := label + fmt.Sprintf("VoiceOver typed %q into the focused field, as typed text (the field's input events fired; the page got no key events), and echoed it as its typing echo says; NVDA didn't hear the keys.", text)
	return true, &s, nil
}

// voBrailleInsert inserts text at the focused field's caret, as VoiceOver
// does with what Braille Keyboard Input typed, echoing it at its typing
// echo. Call it with a's lock held.
func voBrailleInsert(a *announcer, text string) error {
	vo := voiceOverStartIn(a, false, true) // a typed character changes the text
	err := gateRun(a.gate, func() error { return a.page.Keyboard().InsertText(text) })
	if err != nil {
		return err
	}
	if vo != nil {
		voiceOverEnd(a, vo, false, false)
	}
	textChanged(a)
	return nil
}

// voBraillePress presses page key name (Tab, Backspace, Enter) on the page
// for a braille command, VoiceOver echoing what it did in a field, NVDA not
// hearing the key. Call it with a's lock held.
func voBraillePress(a *announcer, name string) error {
	k := parseKey(name)
	var vo *voiceOverCaret
	echoes, line := voiceOverKeyEchoes(k)
	if echoes {
		vo = voiceOverStartIn(a, voiceOverKeyMoves(k), voiceOverKeyEdits(k))
	}
	err := gateRun(a.gate, func() error { return a.page.Keyboard().Press(name) })
	if err != nil {
		return err
	}
	if vo != nil {
		voiceOverEnd(a, vo, line, false)
	}
	if voiceOverKeyEdits(k) {
		textChanged(a)
	}
	return nil
}

// voBraillePageKey runs a command chord that is a key reaching the page
// (Tab, Delete, Return), with VoiceOver taking it and a's lock held.
func voBraillePageKey(a *announcer, c voBrailleChord, cmd voBrailleCommand) (*string, error) {
	label := voBrailleLabel(c, cmd)
	if chromeFieldFocused(a.nvda) {
		s := label + fmt.Sprintf("in Chrome's address bar or find bar this isn't simulated: no %s was pressed, and the keys reached neither NVDA nor the page.", cmd.key)
		return &s, nil
	}
	if a.page == nil {
		s := label + "VoiceOver has no page: nothing happened."
		return &s, nil
	}
	if err := voBraillePress(a, cmd.key); err != nil {
		return nil, err
	}
	s := label + fmt.Sprintf("VoiceOver pressed %s, which reached the page (VoiceOver echoing what it did in a field); NVDA didn't hear the key, only what it did.", cmd.key)
	return &s, nil
}

// voBrailleEscapeNothing runs the Escape chord with nothing of VoiceOver's
// open, as NumPad Commander's Escape: Escape goes on to the page
// (voEscapeToPage). Call it with a's lock held.
func voBrailleEscapeNothing(a *announcer, c voBrailleChord, cmd voBrailleCommand) (*string, error) {
	return voEscapeToPage(a, voBrailleLabel(c, cmd), "keys")
}

// voEscapeToPage is NumPad Commander's or Braille Keyboard Input's Escape
// with nothing of VoiceOver's open (no menu, Find field, label field,
// keyboard help or scrolling), label starting its result and what ("key" or
// "keys") naming what was pressed. Apple's NumPad Commander chart and its
// braille commands (https://support.apple.com/en-us/103560) give the action
// as Escape without saying it reaches the app; it is taken to (medium
// confidence), as that is how a keypad or braille-keyboard user dismisses a
// dialog. The page gets keydown/keyup Escape, VoiceOver echoing nothing of
// its own, and what the page does (a dialog closing and focus returning, a
// popup collapsing) is heard as any focus or state change; NVDA hears only
// that, never the key. With multiple selection on, VoiceOver stops it, saying
// nothing, and the Escape goes on to the page, as plain Escape does
// (voiceOverKeyTaken's stopMulti). In Chrome's address bar or find bar it
// isn't simulated, as with voBraillePageKey. Call it with a's lock held.
func voEscapeToPage(a *announcer, label, what string) (*string, error) {
	msg := func(s string) (*string, error) { return &s, nil }
	stopped := ""
	if voStopMultiSelect(voCursorOf(a)) {
		stopped = "VoiceOver stopped multiple selection, cursor tracking back as it was, saying nothing; "
	}
	if chromeFieldFocused(a.nvda) {
		return msg(label + stopped + "in Chrome's address bar or find bar this isn't simulated: no Escape was pressed, and the " + what + " reached neither NVDA nor the page.")
	}
	if a.page == nil {
		return msg(label + "VoiceOver has no page: nothing happened.")
	}
	if err := voBraillePress(a, "Escape"); err != nil {
		return nil, err
	}
	return msg(label + stopped + "VoiceOver has no menu, Find field, label field or keyboard help open for the Escape to close, so it pressed Escape, which reached the page; VoiceOver said nothing of its own, and NVDA didn't hear the key, only what the page did.")
}

// voBrailleRun runs chord s's command (from the Commands menu, the menu
// closed), with VoiceOver on and taking it, and reports what happened.
func voBrailleRun(a *announcer, s string) (*string, error) {
	msg := func(s string) (*string, error) { return &s, nil }
	c, _ := voBrailleChordOf(s)
	cmd, ok := voBrailleCommandOf(c)
	switch {
	case ok && cmd.kind == voBraillePan && a.brailleOut:
		return msg(voBraillePanned(a, c, cmd))
	case ok && cmd.kind == voBrailleHistory && a.brailleOut:
		return msg(voBrailleToggleHistory(a, c, cmd))
	case !ok, cmd.kind == voBraillePan, cmd.kind == voBrailleHistory, cmd.kind == voBrailleNotSimulated:
		return msg(voBrailleNotDone(c, cmd, ok))
	case cmd.kind == voBrailleModifier, cmd.kind == voBrailleModifierToggle:
		return msg(voBrailleMapModifier(a, c, cmd))
	case cmd.kind == voBrailleEscape:
		return voBrailleEscapeNothing(a, c, cmd)
	case cmd.kind == voBraillePage:
		return voBraillePageKey(a, c, cmd)
	case voBrailleKeyless(cmd):
		return voBrailleDo(a, c, cmd, false, voBeforePauseTap(a))
	}
	res, err := voRunCommand(a, voCommand{key: cmd.key})
	if err != nil || res == nil {
		return res, err
	}
	return msg(voBrailleLabel(c, cmd) + *res)
}

// voBrailleCharKey is text, one character Braille Keyboard Input typed, as
// the key VoiceOver's own windows take it as ("Space" for a space).
func voBrailleCharKey(text string) string {
	if text == " " {
		return "Space"
	}
	return text
}

// voBrailleChromeMenuKey handles chord s while Chrome's context menu
// (VO-Shift-M, Open Shortcut Menu) or the menu bar (VO-M, Go to Menu bar)
// has every key (chromeui.go, vomenubar.go), with Braille Keyboard Input
// on, and reports whether it did: a character chord is that character's
// key there (type-select), a command its key (Escape, Return, Tab, Delete,
// or the VO key), a chord doing nothing does nothing. typing is passed on
// to voChromeMenuKey.
func voBrailleChromeMenuKey(b *Browser, s string, typing vkTyping) (bool, *string, error) {
	if !voChromeMenuOpen(b) {
		return false, nil, nil
	}
	a := b.announcer
	a.mu.Lock()
	c, ok := voBrailleTakes(a, s)
	if !ok {
		a.mu.Unlock()
		return false, nil, nil
	}
	cmd, known := voBrailleCommandOf(c)
	label := voBrailleLabel(c, cmd)
	key := cmd.key
	if known && a.vo.historyOpen && a.brailleOut && voBrailleHistoryStep(c) != 0 {
		// The announcement history on the braille display takes Move up /
		// down whatever has the keys: it is the display's.
		voTakeKey(a)
		msg := voBrailleHistoryMove(a, voBrailleHistoryStep(c) > 0, label)
		a.mu.Unlock()
		return true, &msg, nil
	}
	modded, isModded := voBrailleModdedKey(a, c, cmd, known)
	switch {
	case isModded:
		// The key with the modifiers mapped to it: as that key in the menu.
		key = modded
		label += fmt.Sprintf("VoiceOver pressed %s (the braille key with the modifiers mapped to it): ", modded)
	case known && cmd.kind == voBrailleHistory && a.brailleOut:
		voTakeKey(a)
		msg := voBrailleToggleHistory(a, c, cmd)
		a.mu.Unlock()
		return true, &msg, nil
	case known && (cmd.kind == voBrailleModifier || cmd.kind == voBrailleModifierToggle):
		voTakeKey(a)
		msg := voBrailleMapModifier(a, c, cmd)
		a.mu.Unlock()
		return true, &msg, nil
	case !voBrailleIsCommand(c):
		text, why := voBrailleCharOf(a, c)
		if text == "" {
			voTakeKey(a)
			a.mu.Unlock()
			msg := label + why + "; the keys reached neither NVDA nor the page."
			return true, &msg, nil
		}
		key = voBrailleCharKey(text)
	case known && cmd.kind == voBraillePan && a.brailleOut:
		voTakeKey(a)
		msg := voBraillePanned(a, c, cmd)
		a.mu.Unlock()
		return true, &msg, nil
	case !known || cmd.kind == voBraillePan || cmd.kind == voBrailleHistory || cmd.kind == voBrailleNotSimulated:
		voTakeKey(a)
		a.mu.Unlock()
		msg := voBrailleNotDone(c, cmd, known)
		return true, &msg, nil
	case voBrailleKeyless(cmd):
		// Chrome's menu has every key, as it has VO keys: the command
		// does nothing there, as a Trackpad Commander gesture with no key
		// of the menu's does.
		voTakeKey(a)
		a.mu.Unlock()
		msg := label + "Chrome's menu has the keys: this command isn't simulated there, and nothing happened; the keys reached neither NVDA nor the page (f+d+Space, Escape, closes the menu)."
		return true, &msg, nil
	}
	a.mu.Unlock()
	handled, msg, err := voChromeMenuKey(b, key, typing)
	if handled && msg != nil {
		s := label + *msg
		msg = &s
	}
	return handled, msg, err
}

// voBrailleSendKey has VoiceOver press key (Shift+ArrowRight, Meta+a) once
// it lets go of the chord (a.vo.then, voRunThen): the key goes on as a
// press action of it does, through NVDA's rules and to the page, NVDA
// hearing that key and never the chord, VoiceOver echoing what it does in
// a field as for that key. why says what the key is. label starts the
// result, which ends with what the press reported. Call it with a's lock
// held.
func voBrailleSendKey(a *announcer, label, key, why string) string {
	a.vo.then = func(b *Browser) (string, error) {
		res, err := perform(b, action.Action{Data: action.Press{Key: key}})
		if err != nil {
			return "", err
		}
		if res == nil {
			return "The press reported nothing more.", nil
		}
		return "The press: " + *res, nil
	}
	return label + fmt.Sprintf("VoiceOver pressed %s (%s), which went on as a press action of %s does: NVDA heard that key, not the chord, and VoiceOver echoed what it did as for that key.", key, why, key)
}

// voBrailleSelectKey is Select left / Select right (Dots 2-3-5 / 2-5-6 +
// Space), cmd: in a focused text field of the page, Shift+ArrowLeft /
// Shift+ArrowRight (cmd.key) pressed there (voBrailleSendKey), VoiceOver's
// selection echo saying the selected text and "selected"; elsewhere
// nothing. Apple gives the names only (support.apple.com/en-us/103560):
// low confidence. Call it with a's lock held.
func voBrailleSelectKey(a *announcer, cmd voBrailleCommand) string {
	switch {
	case chromeFieldFocused(a.nvda):
		return "selecting in Chrome's address bar or find bar this way isn't simulated: nothing was selected, and the keys reached neither NVDA nor the page."
	case a.page == nil || !voBrailleInField(a):
		return "focus isn't in a text field, so VoiceOver selected nothing; the keys reached neither NVDA nor the page."
	}
	return voBrailleSendKey(a, "", cmd.key, "in the focused text field")
}

// voBrailleMods are the modifiers the "Map Braille key to …" chords map,
// by a press action's name for them (the order a key written with several
// has them), with the Mac's name, bit n for the nth.
var voBrailleMods = []struct{ key, mac string }{
	{"Control", "Control"}, {"Alt", "Option"}, {"Shift", "Shift"}, {"Meta", "Command"}, {"Fn", "Fn"},
}

// voBrailleModBit is modifier key's bit (voBrailleMods).
func voBrailleModBit(key string) uint8 {
	for i, m := range voBrailleMods {
		if m.key == key {
			return 1 << i
		}
	}
	return 0
}

// voBrailleModNames are the Mac's names of the modifiers in bits, "none"
// for none.
func voBrailleModNames(bits uint8) string {
	var names []string
	for i, m := range voBrailleMods {
		if bits&(1<<i) != 0 {
			names = append(names, m.mac)
		}
	}
	if len(names) == 0 {
		return "none"
	}
	return strings.Join(names, ", ")
}

// voBrailleFnKeys are the keys Fn makes another on a Mac keyboard: Fn-Delete
// is Forward Delete; with any other key Fn is dropped. No braille key's base
// is an arrow, so there are no arrow entries.
var voBrailleFnKeys = map[string]string{
	"Backspace": "Delete",
}

// voBrailleMapModifier runs a "Map Braille key to …" chord c (cmd, its
// modifier cmd.key): Dots 4-7, 1-7, 3-7, 2-7, 5-7 + Space add Shift,
// Command, Control, Option or Fn to the next braille key
// (voBrailleModdedKey), Dots 4-8, 1-8, 3-8, 2-8, 5-8 + Space latch it for
// every braille key until the same chord comes again. VoiceOver says
// nothing (low confidence: Apple gives the names only); the result says
// what is mapped. Call it with a's lock held.
func voBrailleMapModifier(a *announcer, c voBrailleChord, cmd voBrailleCommand) string {
	label := voBrailleLabel(c, cmd)
	const rest = " VoiceOver said nothing, and the keys reached neither NVDA nor the page."
	bit, name := voBrailleModBit(cmd.key), voBrailleModNames(voBrailleModBit(cmd.key))
	vo := a.vo
	var did string
	switch {
	case cmd.kind == voBrailleModifier:
		vo.brailleHeld |= bit
		did = fmt.Sprintf("VoiceOver mapped %s to the next braille key: that key (a character, Space, Tab, Delete, Return or Escape) goes to the page with it, as a press action of it does; any other command takes no modifier, and drops it.", name)
	case vo.brailleLatched&bit == 0:
		vo.brailleLatched |= bit
		did = fmt.Sprintf("VoiceOver latched %s: every braille key from here (a character, Space, Tab, Delete, Return or Escape) goes to the page with it, as a press action of it does, until %s again unlatches it.", name, voBrailleWritten(c))
	default:
		vo.brailleLatched &^= bit
		did = fmt.Sprintf("VoiceOver unlatched %s: braille keys no longer get it.", name)
	}
	return label + did + fmt.Sprintf(" Mapped to the next key: %s; latched: %s.", voBrailleModNames(vo.brailleHeld), voBrailleModNames(vo.brailleLatched)) + rest
}

// voBrailleModdedKey is chord c's key with the modifiers mapped to it
// (voBrailleMapModifier), written as a press action writes it ("Meta+a",
// "Shift+Tab"), and whether there is one: some modifier is mapped or
// latched, and c is a key that takes it, a character chord (its character,
// a capital as Shift with the letter, translated with a's indicators,
// which it updates), Space alone, or Tab, Delete, Return or Escape. The
// modifiers mapped to the next key are used up by it; and by any other
// command chord, which takes none (but a mapping's own). Call it with a's
// lock held.
func voBrailleModdedKey(a *announcer, c voBrailleChord, cmd voBrailleCommand, known bool) (string, bool) {
	vo := a.vo
	mods := vo.brailleHeld | vo.brailleLatched
	if mods == 0 {
		return "", false
	}
	var base string
	switch {
	case !voBrailleIsCommand(c):
		text, _ := voBrailleCharOf(a, c)
		if text == "" {
			return "", false // an indicator: the modifiers wait for the character
		}
		if low := strings.ToLower(text); low != text {
			mods |= voBrailleModBit("Shift")
			text = low
		}
		base = voBrailleCharKey(text)
	case known && (cmd.kind == voBraillePage || cmd.kind == voBrailleEscape):
		base = cmd.key
	case known && (cmd.kind == voBrailleModifier || cmd.kind == voBrailleModifierToggle):
		return "", false
	default:
		vo.brailleHeld = 0
		return "", false
	}
	vo.brailleHeld = 0
	orig := base
	if fn := voBrailleModBit("Fn"); mods&fn != 0 {
		if k, ok := voBrailleFnKeys[base]; ok {
			base = k
		}
		mods &^= fn
		if mods == 0 && base == orig {
			return "", false // Fn dropped: typed or run as with nothing mapped
		}
	}
	var parts []string
	for i, m := range voBrailleMods {
		if mods&(1<<i) != 0 {
			parts = append(parts, m.key)
		}
	}
	return strings.Join(append(parts, base), "+"), true
}

// voBrailleHistoryKept is how many announcements the braille display's
// announcement history keeps: "VoiceOver stores up to 30 announcements in
// the history, with the most recent one listed first" (Apple, "Use a
// braille display to review VoiceOver announcements on Mac",
// support.apple.com/guide/voiceover/review-announcements-vo15621/mac).
const voBrailleHistoryKept = 30

// voRecordHistory keeps text, an announcement VoiceOver made (what its
// Notifications menu keeps, voRecordNotification, and a web
// notification's banner or alert), in the braille display's announcement
// history, its last voBrailleHistoryKept. While the display shows the
// history it goes on showing the same one.
func voRecordHistory(a *announcer, text string) {
	if text == "" {
		return
	}
	if a.vo == nil {
		a.vo = newVOState(a)
	}
	vo := a.vo
	vo.history = append(vo.history, text)
	if vo.historyOpen {
		vo.historyAt++
	}
	if n := len(vo.history); n > voBrailleHistoryKept {
		vo.history = vo.history[n-voBrailleHistoryKept:]
	}
	vo.historyAt = min(vo.historyAt, len(vo.history)-1)
}

// voBrailleHistoryList is vo's announcement history, the most recent
// first.
func voBrailleHistoryList(vo *voState) []string {
	out := slices.Clone(vo.history)
	slices.Reverse(out)
	return out
}

// voBrailleShowText shows text on the braille display (a braille
// announcement, VoiceOverBrailleShow's first window of it), with no cursor
// dots: an announcement of the history, not an item.
func voBrailleShowText(a *announcer, text string) {
	row := preset.VoiceOverBrailleRow{Line: text, From: -1, To: -1, Insertion: -1}
	a.said = append(a.said, preset.Announcement{Text: preset.VoiceOverBrailleShow(row, 0, a.brailleLayout), Braille: true})
}

// voBrailleHistoryStep is how chord c moves through the announcement
// history while the display shows it: Dot 3 + Space (Move up, as Up Arrow)
// 1 toward the oldest, Dot 6 + Space (Move down, as Down Arrow) -1 toward
// the most recent, 0 for any other chord.
func voBrailleHistoryStep(c voBrailleChord) int {
	switch c {
	case voBrailleChordFor("3", true):
		return 1
	case voBrailleChordFor("6", true):
		return -1
	}
	return 0
}

// voBrailleToggleHistory is Toggle announcement history (Dots 1-3-4-5 +
// Space) with the braille display on: "press dots 1, 3, 4, 5 and Space"
// shows VoiceOver's announcement history on the display, the most recent
// first, and the same chord closes it, the display showing the current
// line again (vo15621). VoiceOver says nothing: braille only (low
// confidence). The status cell's dots for unread announcements aren't
// simulated, as status cells aren't. Call it with a's lock held.
func voBrailleToggleHistory(a *announcer, c voBrailleChord, cmd voBrailleCommand) string {
	label := voBrailleLabel(c, cmd)
	const rest = " VoiceOver said nothing, and the keys reached neither NVDA nor the page."
	vo := a.vo
	if vo.historyOpen {
		vo.historyOpen = false
		if d := vo.brailleShown; d != nil {
			a.said = append(a.said, preset.Announcement{Text: preset.VoiceOverBrailleShow(d.row, d.pan, a.brailleLayout), Braille: true})
			return label + "the braille display closed the announcement history and shows the current line again." + rest
		}
		return label + "the braille display closed the announcement history; it showed no line before it, and shows none now." + rest
	}
	list := voBrailleHistoryList(vo)
	if len(list) == 0 {
		return label + "VoiceOver's announcement history is empty (live regions, ariaNotify calls and notifications fill it): the braille display didn't change." + rest
	}
	vo.historyOpen, vo.historyAt = true, 0
	voBrailleShowText(a, list[0])
	return label + fmt.Sprintf("the braille display shows VoiceOver's announcement history, 1 of %d, the most recent: %q. ArrowUp or Dot 3 + Space (s+Space) goes to older announcements, ArrowDown or Dot 6 + Space (l+Space) to more recent ones; %s again closes it.", len(list), list[0], voBrailleWritten(c)) + rest
}

// voBrailleHistoryMove moves through the announcement history the display
// shows, toward the oldest (older: Up Arrow, Dot 3 + Space) or the most
// recent (Down Arrow, Dot 6 + Space), as vo15621 has them, and shows it;
// at either end it stays. VoiceOver says nothing (low confidence). label
// starts the result. Call it with a's lock held.
func voBrailleHistoryMove(a *announcer, older bool, label string) string {
	const rest = " VoiceOver said nothing, and the key reached neither NVDA nor the page."
	vo := a.vo
	list := voBrailleHistoryList(vo)
	if len(list) == 0 {
		vo.historyOpen = false
		return label + "VoiceOver's announcement history is empty: nothing happened." + rest
	}
	at := vo.historyAt
	switch {
	case older && at+1 < len(list):
		at++
	case !older && at > 0:
		at--
	case older:
		return label + fmt.Sprintf("the braille display already shows the oldest announcement of the history, %d of %d (%q): it didn't move.", at+1, len(list), list[at]) + rest
	default:
		return label + fmt.Sprintf("the braille display already shows the most recent announcement of the history (%q): it didn't move.", list[at]) + rest
	}
	vo.historyAt = at
	voBrailleShowText(a, list[at])
	return label + fmt.Sprintf("the braille display shows announcement %d of %d of the history (1 the most recent): %q.", at+1, len(list), list[at]) + rest
}

// VoiceOver's braille display output (preset.Preset's VoiceOverBraille,
// preset/voiceover_braille.go), off by default: with it on, each item the
// VoiceOver cursor (voSayItem) or focus (appendFocus, sayFocusVO) lands on,
// VoiceOver speaking it, is shown on a simulated braille display as well, an
// announcement with Braille set. Each item is the parts VoiceOver speaks of
// it, the name and the role word replaced by the element's
// aria-braillelabel and aria-brailleroledescription (preset.AXState's
// BrailleLabel and BrailleRoleDescription, which Chromium gives VoiceOver
// alone, verbatim); on focus, those of the ancestor context it speaks too.
// "By default, VoiceOver shows multiple items on a braille display and not
// just where the VoiceOver cursor is focused" (vo15607): the line is the
// items VO+Left / VO+Right walk through (the walk of voCursorKey) on the
// same visual line of the page as the cursor's (voBrailleSameLine), dots 7
// and 8 under the cursor's; the display shows the window of the line the
// cursor (or the text insertion point) is in. With Braille > Layout's "Show
// multiple items" off (preset.VoiceOverBrailleLayout) the line is the
// cursor's item alone. The panning chords of Braille Keyboard Input
// (d+Space, k+Space) move the display along that line and on to the next or
// previous one (voBraillePanned). NVDA never sees any of it.

// SetVoiceOverBraille turns VoiceOver's braille display output on or off
// for b (preset.Preset's VoiceOverBraille). Off, nothing is shown, and
// panning says there is no braille display.
func SetVoiceOverBraille(b *Browser, on bool) {
	if a := b.announcer; a != nil {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.brailleOut = on
		if !on && a.vo != nil {
			a.vo.brailleShown = nil
			a.vo.historyOpen = false
		}
	}
	b.voiceOverBraille = on
}

// SetVoiceOverBrailleLayout sets VoiceOver Utility's Braille > Layout for
// b's braille display output (preset.Preset's VoiceOverBrailleLayout), from
// the next line it shows.
func SetVoiceOverBrailleLayout(b *Browser, l preset.VoiceOverBrailleLayout) {
	if a := b.announcer; a != nil {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.brailleLayout = l
	}
	b.voiceOverBrailleLayout = l
}

// VoiceOverBraille reports whether b's VoiceOver shows what it lands on on
// a braille display.
func VoiceOverBraille(b *Browser) bool {
	return b != nil && b.voiceOverBraille
}

// voBrailleGroup is the CDP object group of the braille display's element
// references.
const voBrailleGroup = "aclio-voiceover-braille"

// voBrailleBox is where an item is drawn, in the document's CSS pixels: the
// top and bottom of its first and of its last line box; ok is false when it
// isn't drawn (or can't be read).
type voBrailleBox struct {
	ok                                      bool
	firstTop, firstBottom, lastTop, lastBot float64
}

// voBrailleBoxJS is the line boxes of this node (an element's client rects,
// a text node's through a Range), the first's and the last's top and bottom
// in the document's coordinates, null when none is drawn.
const voBrailleBoxJS = `function () {
  let rs;
  if (this.nodeType === 3) { const r = document.createRange(); r.selectNodeContents(this); rs = r.getClientRects(); }
  else if (this.nodeType === 1) rs = this.getClientRects();
  else return null;
  const b = Array.from(rs).filter((r) => r.width > 0 && r.height > 0);
  if (!b.length) return null;
  const f = b[0], l = b[b.length - 1], y = window.scrollY;
  return [f.top + y, f.bottom + y, l.top + y, l.bottom + y];
}`

// voBrailleAttrsJS is this element's aria-braillelabel and
// aria-brailleroledescription, as they are ("" for none).
const voBrailleAttrsJS = `function () {
  if (this.nodeType !== 1) return ['', ''];
  return [this.getAttribute('aria-braillelabel') || '', this.getAttribute('aria-brailleroledescription') || ''];
}`

// voBrailleCaretJS is where this text field's insertion point is, in
// characters (code points) of its value; -1 with a selection or no caret.
const voBrailleCaretJS = `function () {
  if (typeof this.selectionStart !== 'number' || this.selectionStart === null || this.selectionStart !== this.selectionEnd) return -1;
  return Array.from(String(this.value).slice(0, this.selectionStart)).length;
}`

// voBrailleCall calls fn on the node with backendDOMNodeId backend, its
// result into out, and reports whether it could.
func voBrailleCall(a *announcer, backend int, fn string, out any) bool {
	if a == nil || a.cdp == nil || backend == 0 {
		return false
	}
	obj, err := resolveBackend(a.cdp, backend, voBrailleGroup)
	if err != nil || obj == "" {
		return false
	}
	defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": voBrailleGroup}) //nolint:errcheck // best-effort cleanup
	return callOn(a, obj, fn, out) == nil
}

// voBrailleDisplay is what VoiceOver's braille display shows: row, from
// cell pan. The row is the items walk[lo:hi] of tree t (nil when the
// line's neighbours aren't known: the row is then the cursor's item
// alone); the VoiceOver cursor's item is walk[cursor] (-1 for none in walk),
// shown as cursorText, with the insertion point before its value's
// caret'th character (caret -1 for none).
type voBrailleDisplay struct {
	row        preset.VoiceOverBrailleRow
	pan        int
	t          *voTree
	walk       []int
	lo, hi     int
	cursor     int
	cursorText string
	value      string
	caret      int
	boxes      map[int]voBrailleBox
}

// voBrailleBoxOf is where item node n is drawn (voBrailleBoxJS), read once.
func voBrailleBoxOf(a *announcer, d *voBrailleDisplay, n int) voBrailleBox {
	if b, ok := d.boxes[n]; ok {
		return b
	}
	var v []float64
	b := voBrailleBox{}
	if voBrailleCall(a, d.t.nodes[n].backend, voBrailleBoxJS, &v) && len(v) == 4 {
		b = voBrailleBox{ok: true, firstTop: v[0], firstBottom: v[1], lastTop: v[2], lastBot: v[3]}
	}
	d.boxes[n] = b
	return b
}

// voBrailleSameLine reports whether item next, after item prev in the walk,
// goes on prev's visual line: next's first line box overlaps prev's last
// one from top to bottom (by over a pixel, so blocks stacked edge to edge
// don't). An item that isn't drawn is on a line of its own.
func voBrailleSameLine(prev, next voBrailleBox) bool {
	if !prev.ok || !next.ok {
		return false
	}
	return min(prev.lastBot, next.firstBottom)-max(prev.lastTop, next.firstTop) > 1
}

// voBrailleMaxSide is how many items beside the one a line is built around
// are read at most, on each side: a 40-cell window shows about five, and a
// paragraph of thousands of links would cost a page read for each.
const voBrailleMaxSide = 20

// voBrailleLineOf is the items of d's walk on the visual line of walk[at], lo to hi
// (excluded): walk[at] alone with "Show multiple items" off.
func voBrailleLineOf(a *announcer, d *voBrailleDisplay, at int) (lo, hi int) {
	lo, hi = at, at+1
	if a.brailleLayout.SingleItem {
		return lo, hi
	}
	for lo > 0 && at-lo < voBrailleMaxSide && voBrailleSameLine(voBrailleBoxOf(a, d, d.walk[lo-1]), voBrailleBoxOf(a, d, d.walk[lo])) {
		lo--
	}
	for hi < len(d.walk) && hi-at <= voBrailleMaxSide && voBrailleSameLine(voBrailleBoxOf(a, d, d.walk[hi-1]), voBrailleBoxOf(a, d, d.walk[hi])) {
		hi++
	}
	return lo, hi
}

// voBrailleShowItems makes d's row its walk's items lo to hi, the VoiceOver cursor's
// among them as d has it.
func voBrailleShowItems(a *announcer, d *voBrailleDisplay, lo, hi int) {
	d.lo, d.hi = lo, hi
	texts := make([]string, 0, hi-lo)
	at := -1
	for i := lo; i < hi; i++ {
		if i == d.cursor {
			at = i - lo
			texts = append(texts, d.cursorText)
			continue
		}
		texts = append(texts, voBrailleItemText(a, d.t, d.walk[i]))
	}
	d.row = preset.VoiceOverBrailleItems(texts, at)
	if at >= 0 && d.caret >= 0 {
		d.row = preset.VoiceOverBrailleInsertion(d.row, d.value, d.caret)
	}
}

// voBrailleItemText is item node n of t as the braille display shows it
// beside the VoiceOver cursor's: what the cursor says of it (voSpeak), its
// braille attributes in place of its name and role word.
func voBrailleItemText(a *announcer, t *voTree, n int) string {
	defer voBrailleScope(a)()
	return preset.VoiceOverBrailleLine(voSpeak(a, t, n), voBrailleItemSubs(a, t, n))
}

// voBrailleItemSubs is VoiceOverBrailleSubstitutions for t's node n as the
// VoiceOver cursor words it (nil for a static text).
func voBrailleItemSubs(a *announcer, t *voTree, n int) map[string]string {
	if t.nodes[n].role == "StaticText" {
		return nil
	}
	fe := voElementWith(a, t, n, nil)
	if fe == nil {
		return nil
	}
	defer voBrailleScope(a)()
	o := voOptions(a)
	o.Cursor = true
	return preset.VoiceOverBrailleSubstitutions(fe, a.lang, o)
}

// voBrailleAround is the display showing cursor, the braille of the item
// at t's node n (or the item n is in), with the items on its visual line
// around it (voBrailleLineOf), boxes those already read (nil for
// none). t nil, or n not in the cursor's walk, shows cursor alone.
func voBrailleAround(a *announcer, t *voTree, n int, cursor string, boxes map[int]voBrailleBox) *voBrailleDisplay {
	if boxes == nil {
		boxes = map[int]voBrailleBox{}
	}
	d := &voBrailleDisplay{cursor: -1, cursorText: cursor, caret: -1, boxes: boxes}
	at := -1
	if t != nil && n >= 0 && n < len(t.nodes) {
		d.walk = voDropFlatGroups(t, voFlat(t, t.root, nil))
		item, _ := voLocate(t, n)
		if at = slices.Index(d.walk, item); at < 0 {
			at = slices.Index(d.walk, n)
		}
	}
	if at < 0 {
		d.walk = nil
		d.row = preset.VoiceOverBrailleItems([]string{cursor}, 0)
		return d
	}
	d.t, d.cursor = t, at
	lo, hi := voBrailleLineOf(a, d, at)
	voBrailleShowItems(a, d, lo, hi)
	return d
}

// voShowBraille puts line on a's braille display, as the VoiceOver cursor's
// item alone, and adds what it shows to what a said (voShowDisplay).
func voShowBraille(a *announcer, line string) {
	voShowDisplay(a, voBrailleAround(a, nil, -1, line, nil))
}

// voShowDisplay puts d on a's braille display, the window of its line the
// VoiceOver cursor's item (or the insertion point) is in, and adds what it
// shows to what a said, as a braille announcement. Nothing with the display
// off or the line empty.
func voShowDisplay(a *announcer, d *voBrailleDisplay) {
	if a == nil || !a.brailleOut || d == nil || d.row.Line == "" {
		return
	}
	if a.vo == nil {
		a.vo = newVOState(a)
	}
	a.vo.historyOpen = false // the display shows this line, not the history
	follow := d.row.From
	if d.row.Insertion >= 0 {
		follow = min(d.row.Insertion, utf8.RuneCountInString(d.row.Line)-1)
	}
	d.pan = preset.VoiceOverBrailleWindowAt(d.row.Line, follow, !a.brailleLayout.WordWrapOff)
	a.vo.brailleShown = d
	a.said = append(a.said, preset.Announcement{Text: preset.VoiceOverBrailleShow(d.row, d.pan, a.brailleLayout), Braille: true})
}

// voBrailleItem shows on the braille display t's node n, the VoiceOver
// cursor having landed on it and VoiceOver spoken items of it.
func voBrailleItem(a *announcer, t *voTree, n int, items []string) {
	if a == nil || !a.brailleOut || n < 0 || n >= len(t.nodes) {
		return
	}
	line := preset.VoiceOverBrailleLine(items, voBrailleItemSubs(a, t, n))
	if line == "" {
		return
	}
	voShowDisplay(a, voBrailleAround(a, t, n, line, nil))
}

// voBrailleFocus shows on the braille display fe, focused now, VoiceOver
// having said its share of said (VoiceOver's labelled copy of fe, as
// voFocusItems words it), or high, its wording as at High when the speech was
// trimmed (nil otherwise), the VoiceOver cursor following it. Nothing when
// VoiceOver said nothing of it. Its braille attributes and those of the
// ancestors it speaks as context (voBrailleContextSubs) stand in for their
// names and role words; in a text field the insertion point is shown.
func voBrailleFocus(a *announcer, fe, voPrev *preset.FocusedElement, said, high []preset.Announcement) {
	if a == nil || !a.brailleOut || fe == nil {
		return
	}
	defer voBrailleScope(a)()
	if high != nil {
		// The speech was worded at a Low level; braille is worded as at High.
		said = high
	}
	var spoken []string
	for _, it := range said {
		if it.VoiceOver {
			spoken = append(spoken, it.Text)
		}
	}
	if len(spoken) == 0 {
		return
	}
	var t *voTree
	n := -1
	if id := voNodeID(fe); a.cdp != nil && a.page != nil && id != 0 {
		if tr, err := buildVoTree(a); err == nil {
			if i, ok := tr.byBackend[id]; ok {
				t, n = tr, i
			}
		}
	}
	sub := preset.VoiceOverBrailleSubstitutions(voLabelOnly(a, fe), a.lang, voOptions(a))
	for k, v := range voBrailleContextSubs(a, t, n, fe.Context) {
		if _, ok := sub[k]; !ok {
			if sub == nil {
				sub = map[string]string{}
			}
			sub[k] = v
		}
	}
	line := preset.VoiceOverBrailleLine(spoken, sub)
	if line == "" {
		return
	}
	d := voBrailleAround(a, t, n, line, nil)
	if d.t != nil && !a.brailleLayout.SingleItem {
		// Worded like its neighbours (voBrailleItemText), not as the focus
		// speech with its context.
		if text := voBrailleItemText(a, d.t, d.walk[d.cursor]); text != "" {
			d.cursorText = text
			voBrailleShowItems(a, d, d.lo, d.hi)
		}
	}
	if f := preset.VoiceOverFocus(fe); f != nil && f.Value != nil && f.NodeID != 0 {
		caret := -1
		if voBrailleCall(a, f.NodeID, voBrailleCaretJS, &caret) && caret >= 0 {
			d.value, d.caret = *f.Value, caret
			if d.t == nil {
				d.row = preset.VoiceOverBrailleInsertion(d.row, d.value, d.caret)
			} else {
				voBrailleShowItems(a, d, d.lo, d.hi)
			}
		}
	}
	voShowDisplay(a, d)
}

// voBrailleContextSubs is VoiceOverBrailleSubstitutions for the ancestors of
// t's node n that are ctx's items (VoiceOver speaking them as context of a
// focused element; matched by role and name, innermost first), read from
// the DOM: nil when none has a braille attribute, or t is nil. Where two
// replace the same word, the innermost wins.
func voBrailleContextSubs(a *announcer, t *voTree, n int, ctx []preset.ContextItem) map[string]string {
	if t == nil || n < 0 || len(ctx) == 0 {
		return nil
	}
	var sub map[string]string
	i := len(ctx) - 1
	for p := t.nodes[n].parent; p >= 0 && i >= 0; p = t.nodes[p].parent {
		node := t.nodes[p]
		if node.ignored || node.role != ctx[i].Role || collapseSpace(node.name) != collapseSpace(ctx[i].Name) {
			continue
		}
		c := ctx[i]
		i--
		var attrs []string
		if !voBrailleCall(a, node.backend, voBrailleAttrsJS, &attrs) || len(attrs) != 2 {
			continue
		}
		c.State.BrailleLabel, c.State.BrailleRoleDescription = attrs[0], attrs[1]
		for k, v := range preset.VoiceOverBrailleContextSubstitutions(c, a.lang, voOptions(a)) {
			if _, ok := sub[k]; !ok {
				if sub == nil {
					sub = map[string]string{}
				}
				sub[k] = v
			}
		}
	}
	return sub
}

// voBraillePanned is panning command chord c (cmd) with the braille display
// on: the display moves along its line to the next or previous window
// (preset.VoiceOverBrailleCells cells, a window with word wrap ending before
// a word it would split), showing it (a braille announcement), VoiceOver
// saying nothing and its cursor staying where it is. At the line's end it
// shows the next visual line's first window, at its start the previous
// line's last ("the braille display pans when necessary to follow it, even
// wrapping to the previous or next line", vo15607); at the page's first or
// last line it stays. It reports what happened.
func voBraillePanned(a *announcer, c voBrailleChord, cmd voBrailleCommand) string {
	label := voBrailleLabel(c, cmd)
	const rest = " Nothing was said, the VoiceOver cursor didn't move, and the keys reached neither NVDA nor the page."
	if a.vo == nil || a.vo.brailleShown == nil {
		return label + "the braille display shows nothing yet (it shows the item the VoiceOver cursor or focus lands on): nothing happened." + rest
	}
	a.vo.historyOpen = false // the display shows the line again, not the history
	d, wrap := a.vo.brailleShown, !a.brailleLayout.WordWrapOff
	left := c == voBrailleChordFor("2", true) // d+Space pans left, k+Space (dot 5) right
	starts := preset.VoiceOverBrailleWindows(d.row.Line, wrap)
	at := 0
	for i, s := range starts {
		if s <= d.pan {
			at = i
		}
	}
	crossed := ""
	switch {
	case left && at > 0:
		d.pan = starts[at-1]
	case !left && at+1 < len(starts):
		d.pan = starts[at+1]
	case left:
		ok, same := voBrailleCrossLine(a, d, false)
		if !ok {
			return label + fmt.Sprintf("the braille display already shows the start of the page's first line (%q): it didn't move.", preset.VoiceOverBrailleWindow(d.row.Line, d.pan, wrap)) + rest
		}
		starts = preset.VoiceOverBrailleWindows(d.row.Line, wrap)
		d.pan, crossed = starts[len(starts)-1], "previous"
		if same {
			crossed = "earlier part of the"
		}
	default:
		ok, same := voBrailleCrossLine(a, d, true)
		if !ok {
			return label + fmt.Sprintf("the braille display already shows the end of the page's last line (%q): it didn't move.", preset.VoiceOverBrailleWindow(d.row.Line, d.pan, wrap)) + rest
		}
		d.pan, crossed = 0, "next"
		if same {
			crossed = "rest of the"
		}
	}
	cells := preset.VoiceOverBrailleWindow(d.row.Line, d.pan, wrap)
	a.said = append(a.said, preset.Announcement{Text: preset.VoiceOverBrailleShow(d.row, d.pan, a.brailleLayout), Braille: true})
	where := fmt.Sprintf("cells %d-%d of the line's %d", d.pan+1, d.pan+utf8.RuneCountInString(cells), utf8.RuneCountInString(d.row.Line))
	if crossed != "" {
		return label + fmt.Sprintf("the braille display panned on to the %s line, %s: %q.", crossed, where, cells) + rest
	}
	return label + fmt.Sprintf("the braille display panned to %s: %q.", where, cells) + rest
}

// voBrailleCrossLine makes d's row the next visual line of its walk (forward) or
// the previous one, skipping lines that show nothing, and reports whether
// there was one.
//
// same reports that the row moved to continues the visual line d showed, which
// was cut at voBrailleMaxSide items.
func voBrailleCrossLine(a *announcer, d *voBrailleDisplay, forward bool) (ok, same bool) {
	if d.t == nil {
		return false, false
	}
	was, wasLo, wasHi := d.row, d.lo, d.hi
	lo, hi := d.lo, d.hi
	if a.brailleLayout.SingleItem {
		// every line is one item
	} else if forward && hi < len(d.walk) {
		same = voBrailleSameLine(voBrailleBoxOf(a, d, d.walk[hi-1]), voBrailleBoxOf(a, d, d.walk[hi]))
	} else if !forward && lo > 0 {
		same = voBrailleSameLine(voBrailleBoxOf(a, d, d.walk[lo-1]), voBrailleBoxOf(a, d, d.walk[lo]))
	}
	for {
		if forward {
			if hi >= len(d.walk) {
				break
			}
			_, end := voBrailleLineOf(a, d, hi)
			lo, hi = hi, end
		} else {
			if lo <= 0 {
				break
			}
			start, _ := voBrailleLineOf(a, d, lo-1)
			lo, hi = start, lo
		}
		if voBrailleShowItems(a, d, lo, hi); d.row.Line != "" {
			return true, same
		}
		same = false
	}
	d.row, d.lo, d.hi = was, wasLo, wasHi
	return false, false
}
