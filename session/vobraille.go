package session

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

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
//     the session's VO key for them, said as that key says it; Escape,
//     Delete, Return and Tab are those keys (the last three reaching the
//     page, VoiceOver echoing a field's change); panning moves the braille
//     display along its line with preset.Preset's VoiceOverBraille on
//     (voBraillePanned), and has no braille display to pan with it off;
//     the rest aren't simulated. Dot 7 alone is Delete and
//     dot 8 alone Return, as on Apple's 8-dot list.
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
	voBrailleKey          voBrailleKind = iota // the VO key's command (as the key does)
	voBrailleEscape                            // Escape
	voBraillePage                              // a key reaching the page (Tab, Delete, Return)
	voBraillePan                               // panning the braille display (VoiceOverBraille on; else there is none)
	voBrailleNotSimulated                      // Apple's command, which the session has no key for
)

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
// Control, Braille, 8-dot. The task's commands run the session's VO key;
// those Apple lists that no display or no key of the session does are not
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
	{"124", true, voBrailleCommand{voBrailleNotSimulated, "", "Find"}},
	{"234", true, voBrailleCommand{voBrailleKey, "VO+M", "Go to Menu bar"}},
	{"25", true, voBrailleCommand{voBrailleKey, "VO+Shift+M", "Open Shortcut Menu"}},
	{"12", true, voBrailleCommand{voBrailleEscape, "Escape", "Escape"}},
	// Scrolling.
	{"246", true, voBrailleCommand{voBrailleNotSimulated, "", "Scroll left one page"}},
	{"135", true, voBrailleCommand{voBrailleNotSimulated, "", "Scroll right one page"}},
	{"3456", true, voBrailleCommand{voBrailleNotSimulated, "", "Scroll up one page"}},
	{"1456", true, voBrailleCommand{voBrailleNotSimulated, "", "Scroll down one page"}},
	{"34", true, voBrailleCommand{voBrailleNotSimulated, "", "Speak page number or rows being displayed"}},
	// Rotor.
	{"23", true, voBrailleCommand{voBrailleKey, "VO+Command+ArrowLeft", "Select previous rotor setting"}},
	{"56", true, voBrailleCommand{voBrailleKey, "VO+Command+ArrowRight", "Select next rotor setting"}},
	// Interaction.
	{"36", true, voBrailleCommand{voBrailleKey, "VO+Space", "Perform action for item"}},
	{"345", true, voBrailleCommand{voBrailleNotSimulated, "", "Increase Volume"}},
	{"126", true, voBrailleCommand{voBrailleNotSimulated, "", "Decrease Volume"}},
	// Reading.
	{"2456", true, voBrailleCommand{voBrailleNotSimulated, "", "Read page starting at the top"}},
	{"1235", true, voBrailleCommand{voBrailleNotSimulated, "", "Read contents of the VoiceOver Cursor"}},
	{"23456", true, voBrailleCommand{voBrailleNotSimulated, "", "Read text attributes"}},
	// Editing.
	{"2356", true, voBrailleCommand{voBrailleNotSimulated, "", "Select all"}},
	{"235", true, voBrailleCommand{voBrailleNotSimulated, "", "Select left"}},
	{"256", true, voBrailleCommand{voBrailleNotSimulated, "", "Select right"}},
	// Control.
	{"136", true, voBrailleCommand{voBrailleNotSimulated, "", "Open VoiceOver Utility"}},
	{"123456", true, voBrailleCommand{voBrailleNotSimulated, "", "Toggle Screen Curtain on and off"}},
	{"1234", true, voBrailleCommand{voBrailleNotSimulated, "", "Pause or continue speech"}},
	{"134", true, voBrailleCommand{voBrailleNotSimulated, "", "Toggle speech on or off"}},
	{"125", true, voBrailleCommand{voBrailleNotSimulated, "", "Open VoiceOver Help"}},
	{"13", true, voBrailleCommand{voBrailleNotSimulated, "", "Keyboard Help"}},
	{"12346", true, voBrailleCommand{voBrailleNotSimulated, "", "Create custom label"}},
	{"12345", true, voBrailleCommand{voBrailleKey, "VO+Shift+Q", "Toggle QuickNav"}},
	// Braille.
	{"2", true, voBrailleCommand{voBraillePan, "", "Pan braille to the left"}},
	{"5", true, voBrailleCommand{voBraillePan, "", "Pan braille to the right"}},
	{"1345", true, voBrailleCommand{voBrailleNotSimulated, "", "Toggle announcement history"}},
	{"45", true, voBrailleCommand{voBrailleNotSimulated, "", "Translate"}},
	{"145", true, voBrailleCommand{voBraillePage, "Backspace", "Map Braille key to Delete key"}},
	{"15", true, voBrailleCommand{voBraillePage, "Enter", "Map Braille key to Return key"}},
	{"2345", true, voBrailleCommand{voBraillePage, "Tab", "Map Braille key to Tab key"}},
	{"1245", true, voBrailleCommand{voBrailleNotSimulated, "", "Switch between contracted and uncontracted braille"}},
	// 8-dot.
	{"2567", true, voBrailleCommand{voBrailleNotSimulated, "", "Go to Desktop"}},
	{"137", true, voBrailleCommand{voBrailleNotSimulated, "", "Keyboard Help"}},
	{"1347", true, voBrailleCommand{voBrailleNotSimulated, "", "Toggle Speech On or Off"}},
	{"47", true, voBrailleCommand{voBrailleNotSimulated, "", "Map Braille key to Shift key"}},
	{"48", true, voBrailleCommand{voBrailleNotSimulated, "", "Map Braille key to toggle Shift key"}},
	{"17", true, voBrailleCommand{voBrailleNotSimulated, "", "Map Braille key to Command key"}},
	{"18", true, voBrailleCommand{voBrailleNotSimulated, "", "Map Braille key to toggle Command key"}},
	{"37", true, voBrailleCommand{voBrailleNotSimulated, "", "Map Braille key to Control key"}},
	{"38", true, voBrailleCommand{voBrailleNotSimulated, "", "Map Braille key to toggle Control key"}},
	{"27", true, voBrailleCommand{voBrailleNotSimulated, "", "Map Braille key to Option key"}},
	{"28", true, voBrailleCommand{voBrailleNotSimulated, "", "Map Braille key to toggle Option key"}},
	{"57", true, voBrailleCommand{voBrailleNotSimulated, "", "Map Braille key to Fn key"}},
	{"58", true, voBrailleCommand{voBrailleNotSimulated, "", "Map Braille key to toggle Fn key"}},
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
	}
	return voBrailleLabel(c, cmd) + "this command isn't simulated: nothing happened, and the keys reached neither NVDA nor the page."
}

// voToggleBraille is VO-Y: Braille Keyboard Input on or off for the
// session, VoiceOver saying which (voWords, low confidence); it reports
// what changed.
func voToggleBraille(a *announcer, k key) string {
	a.vo.braille = !a.vo.braille
	a.vo.brailleCap, a.vo.brailleNum = false, false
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

// voBrailleEscapeNothing is the result for the Escape chord with nothing of
// VoiceOver's open, as NumPad Commander's Escape.
func voBrailleEscapeNothing(a *announcer, c voBrailleChord, cmd voBrailleCommand) string {
	if voStopMultiSelect(voCursorOf(a)) {
		return voBrailleLabel(c, cmd) + "VoiceOver stopped multiple selection, cursor tracking back as it was; nothing was said, and Escape sent on to the page isn't simulated: the keys reached neither NVDA nor the page."
	}
	return voBrailleLabel(c, cmd) + "VoiceOver has no menu, Find field, label field or keyboard help open for the Escape to close, and Escape sent on to the page isn't simulated: nothing happened, and the keys reached neither NVDA nor the page."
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
	case !ok, cmd.kind == voBraillePan, cmd.kind == voBrailleNotSimulated:
		return msg(voBrailleNotDone(c, cmd, ok))
	case cmd.kind == voBrailleEscape:
		return msg(voBrailleEscapeNothing(a, c, cmd))
	case cmd.kind == voBraillePage:
		return voBraillePageKey(a, c, cmd)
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
	switch {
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
	case !known || cmd.kind == voBraillePan || cmd.kind == voBrailleNotSimulated:
		voTakeKey(a)
		a.mu.Unlock()
		msg := voBrailleNotDone(c, cmd, known)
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

// VoiceOver's braille display output (preset.Preset's VoiceOverBraille,
// preset/voiceover_braille.go), off by default: with it on, each item the
// VoiceOver cursor (voSayItem) or focus (appendFocus, sayFocusVO) lands on,
// VoiceOver speaking it, is shown on a simulated braille display as well, an
// announcement with Braille set: the parts VoiceOver speaks, the name and
// the role word replaced by the element's aria-braillelabel and
// aria-brailleroledescription (preset.AXState's BrailleLabel and
// BrailleRoleDescription, which Chromium gives VoiceOver alone, verbatim).
// The panning chords of Braille Keyboard Input (d+Space, k+Space) move the
// display along that line (voBraillePanned). NVDA never sees any of it.

// SetVoiceOverBraille turns VoiceOver's braille display output on or off
// for b (preset.Preset's VoiceOverBraille). Off, nothing is shown, and
// panning says there is no braille display.
func SetVoiceOverBraille(b *Browser, on bool) {
	if a := b.announcer; a != nil {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.brailleOut = on
		if !on && a.vo != nil {
			a.vo.brailleLine, a.vo.braillePan = "", 0
		}
	}
	b.voiceOverBraille = on
}

// VoiceOverBraille reports whether b's VoiceOver shows what it lands on on
// a braille display.
func VoiceOverBraille(b *Browser) bool {
	return b != nil && b.voiceOverBraille
}

// voShowBraille puts line on a's braille display, from its first cell, and
// adds what it shows to what a said, as a braille announcement. Nothing
// with the display off or line empty.
func voShowBraille(a *announcer, line string) {
	if a == nil || !a.brailleOut || line == "" {
		return
	}
	if a.vo == nil {
		a.vo = &voState{}
	}
	a.vo.brailleLine, a.vo.braillePan = line, 0
	a.said = append(a.said, preset.Announcement{Text: preset.VoiceOverBrailleWindow(line, 0), Braille: true})
}

// voBrailleItem shows on the braille display t's node n, the VoiceOver
// cursor having landed on it and VoiceOver spoken items of it.
func voBrailleItem(a *announcer, t *voTree, n int, items []string) {
	if a == nil || !a.brailleOut || n < 0 || n >= len(t.nodes) {
		return
	}
	var sub map[string]string
	if t.nodes[n].role != "StaticText" {
		o := voOptions(a)
		o.Cursor = true
		sub = preset.VoiceOverBrailleSubstitutions(voElementWith(a, t, n, nil), a.lang, o)
	}
	voShowBraille(a, preset.VoiceOverBrailleLine(items, sub))
}

// voBrailleFocus shows on the braille display fe, focused now, VoiceOver
// having said its share of said (VoiceOver's labelled copy of fe, as
// voFocusItems words it). Nothing when VoiceOver said nothing of it.
func voBrailleFocus(a *announcer, fe *preset.FocusedElement, said []preset.Announcement) {
	if a == nil || !a.brailleOut || fe == nil {
		return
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
	sub := preset.VoiceOverBrailleSubstitutions(voLabelOnly(a, fe), a.lang, voOptions(a))
	voShowBraille(a, preset.VoiceOverBrailleLine(spoken, sub))
}

// voBraillePanned is panning command chord c (cmd) with the braille display
// on: the display moves preset.VoiceOverBrailleCells cells along its line,
// left or right, showing them (a braille announcement), VoiceOver saying
// nothing; at the line's start or end it stays (VoiceOver moving on to the
// next or previous item isn't simulated). It reports what happened.
func voBraillePanned(a *announcer, c voBrailleChord, cmd voBrailleCommand) string {
	label := voBrailleLabel(c, cmd)
	const rest = " Nothing was said, and the keys reached neither NVDA nor the page."
	if a.vo == nil || a.vo.brailleLine == "" {
		return label + "the braille display shows nothing yet (it shows the item the VoiceOver cursor or focus lands on): nothing happened." + rest
	}
	line, cells := a.vo.brailleLine, preset.VoiceOverBrailleCells
	total := utf8.RuneCountInString(line)
	start := a.vo.braillePan
	if c == voBrailleChordFor("2", true) { // d+Space pans left, k+Space (dot 5) right
		if start == 0 {
			return label + fmt.Sprintf("the braille display already shows the start of the line (%q): it didn't move (moving on to the previous item isn't simulated).", preset.VoiceOverBrailleWindow(line, 0)) + rest
		}
		start = max(start-cells, 0)
	} else {
		if start+cells >= total {
			return label + fmt.Sprintf("the braille display already shows the end of the line (%q): it didn't move (moving on to the next item isn't simulated).", preset.VoiceOverBrailleWindow(line, start)) + rest
		}
		start += cells
	}
	a.vo.braillePan = start
	shown := preset.VoiceOverBrailleWindow(line, start)
	a.said = append(a.said, preset.Announcement{Text: shown, Braille: true})
	return label + fmt.Sprintf("the braille display panned to cells %d-%d of the line's %d: %q.", start+1, start+utf8.RuneCountInString(shown), total, shown) + rest
}
