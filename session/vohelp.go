package session

import (
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// VoiceOver's help and its general commands' menus, from Apple's general
// commands (https://support.apple.com/guide/voiceover/cpvokys01/mac):
//
//   - VO-K starts keyboard help, as NVDA's input help (NVDA+1) does for
//     NVDA: each key says its name and, for a VO key, the description of
//     the command bound to it (voCommandTable), without doing it; Escape
//     leaves it ("keyboard help off").
//   - VO-H opens the VoiceOver Help menu, VO-H-H (H again, VO held) its
//     Commands menu, the simulated commands by Apple's categories (Left /
//     Right change category); VO-Shift-F the Find Commands menu, the
//     VO-Command-letter find commands; VO-N the Notifications menu,
//     VoiceOver's recent live region and ariaNotify announcements, newest
//     first, Return reading one again.
//   - VO-Semicolon locks the VO modifier ("VO lock on"): every key is then
//     VO and that key, until VO-Semicolon again ("VO lock off").
//
// The menus are voMenus, as the rotor's: Up / Down move, typing filters,
// Return or Space runs the selected item (the command, as its key would),
// Escape or Fn-Tab closes. While a menu is open, keyboard help or the VO
// lock is on, keys go to VoiceOver, not the page or NVDA (NVDA+ keys stay
// NVDA's); they cut VoiceOver's speech off and drop a waiting hint as VO
// keys do. Apple lists the commands but not what VoiceOver says for them:
// the menus' names and contents, the key names and the toggles' words are
// low confidence (voWords), the commands' descriptions medium to low.

// voMenuKind is one of VoiceOver's help menus.
type voMenuKind string

const (
	voHelpMenu          voMenuKind = "help"
	voCommandsMenu      voMenuKind = "commands"
	voFindCommandsMenu  voMenuKind = "find"
	voNotificationsMenu voMenuKind = "notifications"
	// voSoundsHelpMenu is the Help menu's Sounds Help submenu.
	voSoundsHelpMenu voMenuKind = "sounds"
)

// voMenuNames name the help menus in a result.
var voMenuNames = map[voMenuKind]string{
	voHelpMenu:          "VoiceOver's Help menu",
	voCommandsMenu:      "VoiceOver's Commands menu",
	voFindCommandsMenu:  "VoiceOver's Find Commands menu",
	voNotificationsMenu: "VoiceOver's Notifications menu",
	voSoundsHelpMenu:    "VoiceOver's Sounds Help menu",
}

// voNotificationsKept is how many announcements the Notifications menu
// keeps (low confidence: Apple doesn't say).
const voNotificationsKept = 20

// voCommand is one of VoiceOver's commands as its Commands menu and
// keyboard help give it: the key as written, Apple's category and the
// description, worded as Apple's command tables word the command
// (navigation cpvokys04, interaction cpvokys07, finding cpvokys08, web
// vo27972, general cpvokys01). Apple doesn't print what keyboard help says,
// so the descriptions are of medium (Apple's own words) to low (shortened
// or reworded) confidence.
type voCommand struct {
	key, category, desc string
}

// voCommandTable is every VO command the simulation performs, by category,
// in the Commands menu's order (preset.VoiceOverCommandTable, where the list
// is kept, so that a preset's User command set can name them). The find
// commands (VO-Command-letter) come from voFindKeys (voFindCommands). A key
// doing another command while VoiceOver interacts with a control (the VO
// arrows on a slider or in a text field, VO-Return there; vocontrol.go) is
// listed again under that command's category, as Apple's tables list it;
// keyboard help says its first.
var voCommandTable = voCommandsOf(preset.VoiceOverCommandTable())

// voCommandsOf is cs as voCommands.
func voCommandsOf(cs []preset.VoiceOverCommand) []voCommand {
	out := make([]voCommand, len(cs))
	for i, c := range cs {
		out[i] = voCommand{key: c.Key, category: c.Category, desc: c.Desc}
	}
	return out
}

// voHotSpotCommands are the hot spot number keys' commands (cpvokys04,
// vohotspot.go) of voCommandTable, for each number 1 to 9 then 0, in Apple's
// words with the number.
func voHotSpotCommands() []voCommand {
	var out []voCommand
	for _, c := range voCommandTable {
		if c.key != "" && voIsHotSpotKey(parseKey(c.key)) {
			out = append(out, c)
		}
	}
	return out
}

// voCommandCategories are the Commands menu's categories, in order.
var voCommandCategories = []string{"General", "Orientation", "Navigation", "Interaction", "Text", "Find", "Web"}

// voFindLetters are the find commands' letters, in the order the Find
// Commands menu lists them (alphabetical; Apple's order isn't known).
const voFindLetters = "bcdeghijklmopqstuvwx"

// voFindCommands are the find commands (voFindKeys), next then previous for
// each letter, as Apple words them ("Find the next heading").
func voFindCommands() []voCommand {
	var out []voCommand
	for _, r := range voFindLetters {
		f, ok := voFindKeys[string(r)]
		if !ok {
			continue
		}
		what := f.what
		if what == "colour change" {
			what = "color change" // Apple's wording
		}
		up := strings.ToUpper(string(r))
		out = append(out,
			voCommand{"VO+Command+" + up, "Find", "Find the next " + what},
			voCommand{"VO+Command+Shift+" + up, "Find", "Find the previous " + what})
	}
	return out
}

// voQuickNavCategory is the Commands menu's category for Quick Nav's own
// commands, there while Quick Nav is on (Apple's Use Quick Nav, vo27943:
// "When Quick Nav is on, the Quick Nav arrow-key and single-key commands are
// included in the Commands menu"). Apple prints neither the category's name
// nor where it goes: low confidence.
const voQuickNavCategory = "Quick Nav"

// voQuickNavArrowCommands are arrow-key Quick Nav's commands (voArrowKey),
// keys written as voiceOverKey takes them (two arrows together: arrowChord).
// Apple's words (vo27943) where it gives them, medium confidence; Shift
// with Left / Right, Up / Down and the Left+Right toggle in the words of the
// VO commands they are, low confidence.
var voQuickNavArrowCommands = []voCommand{
	{"ArrowRight", voQuickNavCategory, "Move around the screen"},
	{"ArrowLeft", voQuickNavCategory, "Move around the screen"},
	{"Shift+ArrowRight", voQuickNavCategory, "Move to next item without interacting with groups"},
	{"Shift+ArrowLeft", voQuickNavCategory, "Move to previous item without interacting with groups"},
	{"ArrowDown+ArrowUp", voQuickNavCategory, "Perform the default action on the item in the VoiceOver cursor"},
	{"ArrowRight+ArrowDown", voQuickNavCategory, "Start interacting with an item"},
	{"ArrowLeft+ArrowDown", voQuickNavCategory, "Stop interacting with an item"},
	{"ArrowLeft+ArrowUp", voQuickNavCategory, "Go to the previous category"},
	{"ArrowRight+ArrowUp", voQuickNavCategory, "Go to the next category"},
	{"ArrowDown", voQuickNavCategory, "Navigate items in the current category"},
	{"ArrowUp", voQuickNavCategory, "Navigate items in the current category"},
	{"ArrowLeft+ArrowRight", voQuickNavCategory, "Turn arrow-key Quick Nav on or off"},
}

// voSingleKeyCommands are single-key Quick Nav's commands (voSingleKey),
// next then previous (Shift) for each letter, alphabetical, its own
// (voSingleKeys) or the find command's (voFindKeys), then the heading levels
// 1-6 (Shift: ! @ # $ % ^), worded as the find commands are ("Find the next
// heading"); low confidence, Apple words none of them.
func voSingleKeyCommands() []voCommand {
	var out []voCommand
	add := func(k, what string) {
		out = append(out,
			voCommand{k, voQuickNavCategory, "Find the next " + what},
			voCommand{"Shift+" + k, voQuickNavCategory, "Find the previous " + what})
	}
	for r := 'a'; r <= 'z'; r++ {
		name := string(r)
		if def, ok := voSingleKeys[name]; ok {
			add(name, def.what)
		} else if f, ok := voFindKeys[name]; ok {
			what := f.what
			if what == "colour change" {
				what = "color change" // Apple's wording
			}
			add(name, what)
		}
	}
	for l := 1; l <= 6; l++ {
		add(fmt.Sprint(l), fmt.Sprintf("heading level %d", l))
	}
	return out
}

// voQuickNavCommands are the Quick Nav commands the Commands menu lists:
// arrow-key Quick Nav's while arrows is on, single-key Quick Nav's while
// single is, none with both off.
func voQuickNavCommands(arrows, single bool) []voCommand {
	var out []voCommand
	if arrows {
		out = append(out, voQuickNavArrowCommands...)
	}
	if single {
		out = append(out, voSingleKeyCommands()...)
	}
	return out
}

// voQuickNavID names Quick Nav key k for looking up its command: an arrow
// or a character, lower case, with Shift ("!" being Shift-1).
func voQuickNavID(k key) string {
	base, shift := strings.ToLower(k.base), k.shift
	if i := strings.Index("!@#$%^", base); i >= 0 {
		base, shift = string(rune('1'+i)), true
	}
	return fmt.Sprintf("%s/%v", base, shift)
}

// voQuickNavDoc is the description of the Quick Nav command key k (chord its
// two arrows, if any) does now, as keyboard help says it, or "" for none:
// an arrow's while arrow-key Quick Nav is on, a character's while single-key
// Quick Nav is, outside a text field.
func voQuickNavDoc(a *announcer, k key, chord string) string {
	if a.vo == nil || k.vo || k.nvda {
		return ""
	}
	arrows := a.vo.arrows && (chord != "" || voQuickNavArrow(k) || voShiftArrow(k))
	single := a.vo.single && chord == "" && k.isChar() && !k.cmd && !k.fn && !voTypesInField(a)
	for _, c := range voQuickNavCommandsFor(a, arrows, single) {
		if cc := arrowChord(c.key); chord != "" || cc != "" {
			if cc == chord {
				return c.desc
			}
		} else if voQuickNavID(voUserBase(parseKey(c.key))) == voQuickNavID(voUserBase(k)) {
			return c.desc
		}
	}
	return ""
}

// voAllCommands is the Commands menu's list: voCommandTable with the find
// commands after VO-Shift-G.
func voAllCommands() []voCommand {
	return append(append([]voCommand{}, voCommandTable...), voFindCommands()...)
}

// voCommandDoc is the description of the command bound to VO key k, as
// keyboard help says it, or "" for a key with none; off a table cell
// (voCommandDocIn).
func voCommandDoc(k key) string {
	return voCommandDocIn(k, false)
}

// voTableCommands are the commands of Apple's interaction table for a table
// (cpvokys07; votable.go), which their keys do on a table cell: keyboard
// help says them there, and a row of the key's other command elsewhere
// (VO-C's "Read the current character", VO-C-C's "Read the character at the
// cursor phonetically"); a key with no other command (VO-R) is described by
// its table command anywhere.
var voTableCommands = map[string]bool{
	"Read the row header in a table": true,
	"Read the contents of a table row from the location of the VoiceOver cursor to the end of the row": true,
	"Read the column header in a table": true,
	"Read the contents of a table column from the location of the VoiceOver cursor to the bottom of the column": true,
	"Read row and column numbers in a table":                          true,
	"Read the number of columns and rows (the dimensions) in a table": true,
	// VO-Command-Backslash's in an outline (mchlp2723; voutline.go): said
	// on an outline row rather than a table cell (voCursorOnTableKey).
	voOutlineParentDesc: true,
}

// voCommandDocIn is voCommandDoc with the VoiceOver cursor on a table cell
// (inTable) or not: the first row of the key whose command is one of
// voTableCommands just when inTable is set, else the key's first row.
func voCommandDocIn(k key, inTable bool) string {
	if !k.vo || k.nvda {
		return ""
	}
	want := voCommandID(k)
	doc := ""
	for _, c := range voAllCommands() {
		if _, double := voDoubleOf(c.key); double || voCommandID(parseKey(c.key)) != want {
			continue
		}
		if voTableCommands[c.desc] == inTable {
			return c.desc
		}
		if doc == "" {
			doc = c.desc
		}
	}
	return doc
}

// voCursorOnCell reports whether VoiceOver's cursor is on a table cell
// (voTableOf), where the table commands' keys do them (voTableCommands).
func voCursorOnCell(a *announcer) bool {
	if a == nil || a.vo == nil || a.cdp == nil {
		return false
	}
	t, n, err := voCursorItem(a)
	return err == nil && n >= 0 && voTableOf(t, n) >= 0
}

// voDoubleOf is the repeated last key of s when s is a key pressed twice,
// written as Apple writes it with its last key again ("VO+Fn+F2+F2" for
// VO-Fn-F2-F2), and reports whether it is.
func voDoubleOf(s string) (string, bool) {
	parts := splitKeyParts(strings.ReplaceAll(s, " ", ""))
	n := len(parts)
	if n < 3 || parts[n-1] == "" || !strings.EqualFold(parts[n-1], parts[n-2]) {
		return "", false
	}
	return parts[n-1], true
}

// voPresses is how many times key s presses its last key: 2 for
// "VO+Fn+F5+F5", 3 for "VO+Fn+F5+F5+F5" (VO-Fn-F5-F5-F5), 1 otherwise.
func voPresses(s string) int {
	last, ok := voDoubleOf(s)
	if !ok {
		return 1
	}
	parts := splitKeyParts(strings.ReplaceAll(s, " ", ""))
	n := 0
	for i := len(parts) - 1; i > 0 && strings.EqualFold(parts[i], last); i-- {
		n++
	}
	return n
}

// voPressedName is name, VoiceOver's name for the key s writes pressed
// several times, with its last key's name repeated as often as it is written
// again ("Control-Option-Fn-F5-F5"), as s writes it.
func voPressedName(name, s string) string {
	if last, ok := voDoubleOf(s); ok {
		for i := 1; i < voPresses(s); i++ {
			name += "-" + voKeyName(key{base: last})
		}
	}
	return name
}

// voDoubleCommand is the command of the table bound to key s pressed twice
// (VO-H-H, VO-Fn-F2-F2, VO-M-M; voDoubleOf), however s writes the key, and
// reports whether s is one; off a table cell (voDoubleCommandIn).
func voDoubleCommand(s string) (voCommand, bool) {
	return voDoubleCommandIn(s, false)
}

// voDoubleCommandIn is voDoubleCommand with the VoiceOver cursor on a table
// cell (inTable) or not, choosing among the key's rows as voCommandDocIn
// does (VO-C-C reads a table's column on a cell, spells the character
// phonetically elsewhere).
func voDoubleCommandIn(s string, inTable bool) (voCommand, bool) {
	if _, ok := voDoubleOf(s); !ok {
		return voCommand{}, false
	}
	want := voCommandID(parseKey(s))
	var found voCommand
	ok := false
	for _, c := range voCommandTable {
		if _, double := voDoubleOf(c.key); !double || voCommandID(parseKey(c.key)) != want || voPresses(c.key) != voPresses(s) {
			continue
		}
		if voTableCommands[c.desc] == inTable {
			return c, true
		}
		if !ok {
			found, ok = c, true
		}
	}
	return found, ok
}

// voCommandID names VO key k for looking up its command: voGestureID, with
// the ways of writing a key made one (Enter is Return, "/" Slash, a
// bracket by its character, Tilde Shift-Grave Accent, Comma and Period by
// their characters, Less Than / Greater Than Shift with them, Fn with an arrow the
// key it stands for: voFnArrow).
func voCommandID(k key) string {
	k = voFnArrow(k)
	if b := voBracket(k); b != "" {
		k.base, k.shift = b, b == "}" || b == "{"
	}
	if d, shift, ok := voHotSpotDigit(k); ok {
		k.base, k.shift = fmt.Sprint(d), shift
	}
	switch k.base {
	case "Enter":
		k.base = "Return"
	case "/":
		k.base = "Slash"
	case `\`:
		k.base = "Backslash"
	case "?", "QuestionMark":
		k.base, k.shift = "Slash", true // Question Mark is Shift-Slash
	case "~":
		k.base, k.shift = "`", true // Tilde is Shift-Grave Accent (Apple's VO-Tilde)
	case "Backquote":
		k.base = "`"
	case "Semicolon":
		k.base = ";"
	case "Equal":
		k.base = "="
	case "Comma":
		k.base = ","
	case "Period":
		k.base = "."
	case "<":
		k.base, k.shift = ",", true // Less Than is Shift-Comma (Apple's VO-Less Than)
	case ">":
		k.base, k.shift = ".", true // Greater Than is Shift-Period
	case "NumLock":
		k.base = "Clear" // a Mac keypad's Clear key, by its code
	}
	return voGestureID(k)
}

// voKeyNames are the names of keys as VoiceOver's keyboard help says them,
// in Apple's way of writing keys ("Control-Option-Shift-Down Arrow", as in
// its hints); low confidence.
var voKeyNames = map[string]string{
	"ArrowRight": "Right Arrow", "ArrowLeft": "Left Arrow", "ArrowUp": "Up Arrow", "ArrowDown": "Down Arrow",
	"Enter": "Return", "Return": "Return", "Escape": "Escape", "Space": "Space", "Tab": "Tab",
	"Backspace": "Delete", "Delete": "Forward Delete", "Home": "Home", "End": "End",
	"PageUp": "Page Up", "PageDown": "Page Down", "Slash": "Slash", "/": "Slash",
	"Backslash": "Backslash", `\`: "Backslash", ";": "Semicolon", "Semicolon": "Semicolon",
	"[": "Left Bracket", "]": "Right Bracket", "BracketLeft": "Left Bracket", "BracketRight": "Right Bracket",
	"{": "Left Brace", "}": "Right Brace", "|": "Vertical Line", ",": "Comma", ".": "Period",
	"Comma": "Comma", "Period": "Period", "<": "Less Than", ">": "Greater Than",
	"'": "Apostrophe", "-": "Hyphen", "=": "Equals", "Equal": "Equals", "`": "Grave Accent",
	"Backquote": "Grave Accent", "~": "Tilde", "?": "Question Mark",
	// The numeric keypad's (NumPad Commander, vonumpad.go), NumLock being
	// the Mac keypad's Clear key by its code.
	"NumLock": "Clear", "NumpadEqual": "Keypad Equals", "NumpadDivide": "Keypad Slash",
	"NumpadMultiply": "Keypad Asterisk", "NumpadSubtract": "Keypad Minus", "NumpadAdd": "Keypad Plus",
	"NumpadEnter": "Keypad Enter", "NumpadDecimal": "Keypad Period",
	"Numpad0": "Keypad 0", "Numpad1": "Keypad 1", "Numpad2": "Keypad 2", "Numpad3": "Keypad 3", "Numpad4": "Keypad 4",
	"Numpad5": "Keypad 5", "Numpad6": "Keypad 6", "Numpad7": "Keypad 7", "Numpad8": "Keypad 8", "Numpad9": "Keypad 9",
}

// voKeyName is k's name as VoiceOver's keyboard help says it: its
// modifiers, VO being Control-Option, then the key, joined by hyphens.
func voKeyName(k key) string {
	var parts []string
	if k.vo || k.ctrl {
		parts = append(parts, "Control")
	}
	if k.vo || k.alt {
		parts = append(parts, "Option")
	}
	if k.shift {
		parts = append(parts, "Shift")
	}
	if k.cmd || k.meta {
		parts = append(parts, "Command")
	}
	if k.fn {
		parts = append(parts, "Fn")
	}
	name, ok := voKeyNames[k.base]
	switch {
	case ok:
	case utf8.RuneCountInString(k.base) == 1:
		name = strings.ToUpper(k.base)
	case strings.HasPrefix(k.base, "Key") && len(k.base) == 4:
		name = k.base[3:]
	case strings.HasPrefix(k.base, "Digit") && len(k.base) == 6:
		name = k.base[5:]
	default:
		name = k.base
	}
	return strings.Join(append(parts, name), "-")
}

// voKeyHelpKey is key k (as written, raw; chord its two arrows, if any)
// while keyboard help is on: VoiceOver says its name, and a VO key's
// command (the VO lock making any key one), doing nothing else. Escape
// leaves keyboard help.
func voKeyHelpKey(a *announcer, k key, raw, chord string) (bool, *string, error) {
	handled := func(msg string) (bool, *string, error) { return true, &msg, nil }
	if k.plain() && !k.cmd && !k.fn && k.base == "Escape" && chord == "" {
		a.vo.keyHelp = false
		sayVOOwn(a, voWords["keyHelpOff"])
		return handled("VoiceOver left keyboard help: keys do what they do again. Escape didn't reach the page or NVDA.")
	}
	if a.vo.locked && !k.vo && chord == "" {
		k.vo = true // the VO lock
	}
	if chord != "" {
		sayVOOwn(a, voChordName(raw))
		// Two arrows together while arrow-key Quick Nav is on: its command.
		if doc := voQuickNavDoc(a, k, chord); doc != "" {
			sayVOOwn(a, doc)
			return handled(fmt.Sprintf("VoiceOver's keyboard help described these keys (%s) instead of doing it: nothing happened, and they reached neither the page nor NVDA (Escape leaves keyboard help).", doc))
		}
		return handled("VoiceOver's keyboard help said the keys' names instead of doing anything: nothing happened, and they reached neither the page nor NVDA (Escape leaves keyboard help).")
	}
	// Fn with an arrow is named as written, as Apple writes it
	// ("Control-Option-Fn-Left Arrow"), and described as the key it stands
	// for (VO-Fn-Left Arrow as VO-Home: voCommandID). A Quick Nav key, while
	// Quick Nav is on, is described as its command.
	// On a table cell a key doing a table command there (VO-C, VO-C-C) is
	// described as it (voTableCommands), and VO-Command-Backslash on an
	// outline row; the tree is read only for such a key.
	name := voKeyName(k)
	doc := voCommandDoc(k)
	inTable := false
	off, _ := voDoubleCommandIn(raw, false)
	on, _ := voDoubleCommandIn(raw, true)
	if in := voCommandDocIn(k, true); in != doc || on.desc != off.desc {
		// VO-Command-Backslash's on an outline row, the others' on a cell.
		inTable = voCursorOnTableKey(a, in)
	}
	doc = voCommandDocIn(k, inTable)
	if doc == "" {
		doc = voQuickNavDoc(a, k, "")
	}
	// The User command set's VO key, or Option-key command while they are
	// on (vocommands.go), over the built-in one.
	if u, ok := voUserDoc(a, k, ""); ok {
		doc = u
	}
	if c, ok := voDoubleCommandIn(raw, inTable); ok {
		// Written pressed twice (VO+H+H, VO+Fn+F2+F2): that command.
		doc = c.desc
		name = voPressedName(name, raw)
	}
	sayVOOwn(a, name)
	if doc != "" {
		sayVOOwn(a, doc)
		return handled(fmt.Sprintf("VoiceOver's keyboard help described this key (%s) instead of doing it: nothing happened, and it reached neither the page nor NVDA (Escape leaves keyboard help).", doc))
	}
	return handled("VoiceOver's keyboard help said the key's name instead of doing anything (VoiceOver has no command for it here): nothing happened, and it reached neither the page nor NVDA (Escape leaves keyboard help).")
}

// voDoubleH reports whether key s is VO-H-H written as one key ("VO+H+H").
func voDoubleH(s string) bool {
	return strings.EqualFold(strings.ReplaceAll(s, " ", ""), "VO+H+H")
}

// voSayMenu says items from menu m: VoiceOver's own wording in its help
// menus, the page's text in the Notifications menu and the others.
func voSayMenu(a *announcer, m *voMenu, items ...string) {
	if m.kind == voHelpMenu || m.kind == voSoundsHelpMenu || m.kind == voCommandsMenu || m.kind == voFindCommandsMenu || m.activities || m.recognition {
		sayVOOwn(a, items...)
		return
	}
	sayVO(a, items...)
}

// voOpenMenu opens help menu m (kind, lists) named name, saying its name
// and the selected item, and reports what it is and how to use it.
func voOpenMenu(a *announcer, kind voMenuKind, name string, lists []voList, about string) (bool, *string, error) {
	m := &voMenu{kind: kind, url: a.page.URL(), lists: lists}
	a.vo.menu = m
	voFilter(m)
	if kind == voNotificationsMenu {
		sayVOOwn(a, name)
		sayVO(a, voSelected(m))
	} else {
		voSayMenu(a, m, name, voSelected(m))
	}
	msg := fmt.Sprintf("VoiceOver opened %s (%s): %s ArrowUp / ArrowDown move through it, typing filters it, Return or Space runs the selected item, Escape closes. Keys go to it, not the page or NVDA.", strings.TrimPrefix(voMenuNames[kind], "VoiceOver's "), voCount(m), about)
	return true, &msg, nil
}

// voCommandItem is command c as a menu item: its description, then its key
// as VoiceOver names it; a command with no key (Toggle announcements for web
// region, Toggle Web Navigation DOM or Group) by its description alone.
func voCommandItem(c voCommand) voItem {
	if c.key == "" {
		return voItem{text: c.desc, name: c.desc}
	}
	name := voKeyName(parseKey(c.key))
	name = voPressedName(name, c.key) // pressed twice: "Control-Option-H-H"
	if arrowChord(c.key) != "" {
		name = voChordName(c.key) // two arrows together: "Down Arrow-Up Arrow"
	}
	if c.category == voNumPadCategory {
		mod, base, _ := voNumPadKeyOf(c.key)
		name = voNumPadName(mod, base) // "Keypad 0-Keypad 4"
	}
	if c.category == voBrailleCategory {
		br, _ := voBrailleChordOf(c.key)
		name = voBrailleName(br) // "Dots 1-4-5 + Space"
	}
	return voItem{text: c.desc + ", " + name, name: c.desc, key: c.key}
}

// voChordName is keys pressed together, written "ArrowDown+ArrowUp", as
// VoiceOver names them: each key's name, joined by hyphens, as Apple writes
// Quick Nav's ("Left Arrow-Up Arrow").
func voChordName(s string) string {
	var names []string
	for _, p := range strings.Split(s, "+") {
		names = append(names, voKeyName(key{base: p}))
	}
	return strings.Join(names, "-")
}

// voOpenHelp opens the VoiceOver Help menu (VO-H). Apple's pages (mchlp2687;
// the OS X 10.9 guide) name Keyboard Help, Commands Help, Sounds Help and a
// tutorial but give no list: the six items and their order are low
// confidence. Online Help, the Quick Start Tutorial (VO-Fn-Command-F8) and
// the Getting Started Guide (VO-?) leave the browser, as voOSKeys do;
// Commands opens the Commands menu (VO-H-H), Keyboard Help starts keyboard
// help (VO-K), and Sounds Help is a submenu (voOpenSoundsHelp). The item
// names are in voWords (low confidence; Commands keeps the name it had).
func voOpenHelp(a *announcer) (bool, *string, error) {
	items := []voItem{
		{text: voWords["onlineHelp"], name: voWords["onlineHelp"]},
		{text: "Commands", name: "Commands", key: "VO+H+H"},
		{text: "Keyboard Help", name: "Keyboard Help", key: "VO+K"},
		{text: voWords["soundsHelp"], name: voWords["soundsHelp"]},
		{text: voWords["quickStartTutorial"], name: voWords["quickStartTutorial"], key: "VO+Fn+Command+F8"},
		{text: voWords["gettingStartedGuide"], name: voWords["gettingStartedGuide"], key: "VO+?"},
	}
	return voOpenMenu(a, voHelpMenu, voWords["helpMenu"], []voList{{name: voWords["helpMenu"], items: items}},
		"Online Help, Quick Start Tutorial (as VO+Fn+Command+F8) and Getting Started Guide (as VO+?) leave the browser, which isn't simulated; Commands opens the Commands menu (as VO+H again does), Keyboard Help starts keyboard help, Sounds Help opens its list of sounds (Return, Space or ArrowRight; ArrowLeft comes back, Escape closes).")
}

// voSoundsHelpSounds are Sounds Help's items, in its order: each sound
// VoiceOver plays in the simulation (voSoundEffect's: the voSound…
// earcons, then the Verbosity "Play Tone" tones, the page loading tone and
// Quick Nav's tones), with the voWords key of its name and what it marks.
// The indent tone plays at level 1. NVDA's sounds aren't VoiceOver's and
// aren't listed.
var voSoundsHelpSounds = []struct{ word, sound string }{
	{"soundHelpNotFound", voSoundNotFound},
	{"soundHelpBlank", voSoundBlank},
	{"soundHelpBoundary", voSoundBoundary},
	{"soundHelpWrap", voSoundWrap},
	{"soundHelpInteract", voSoundInteract},
	{"soundHelpStopInter", voSoundStopInteracting},
	{"soundHelpSecure", voSoundSecureCharacter},
	{"soundHelpAlert", voSoundAlert},
	{"soundHelpRotor", voSoundRotor},
	{"soundHelpLink", voLinkTone},
	{"soundHelpCapital", voCapitalTone},
	{"soundHelpDelete", voDeleteTone},
	{"soundHelpAttribute", voAttributeTone},
	{"soundHelpMisspelled", voMisspelledTone},
	{"soundHelpSpaces", voSpacesTone},
	{"soundHelpIndent", fmt.Sprintf(voIndentTone, 1)},
	{"soundHelpProgress", voProgressTone},
	{"soundHelpStatus", voStatusTone},
	{"soundHelpRows", voRowsTone},
	{"soundHelpPageLoading", voWords["pageLoadingTone"]},
	{"soundHelpQuickNavOn", voWords["quickNavOnTone"]},
	{"soundHelpQuickNavOff", voWords["quickNavOffTone"]},
}

// voOnSoundsHelp reports whether Help menu m has Sounds Help selected.
func voOnSoundsHelp(m *voMenu) bool {
	return m.sel >= 0 && m.lists[m.list].items[m.shown[m.sel]].name == voWords["soundsHelp"]
}

// voOpenSoundsHelp opens Help menu m's Sounds Help submenu (Return, Space or
// ArrowRight on it; Apple: "navigate to the Sounds Help menu, then press the
// Return key or Space bar. Use the arrow keys to navigate the list of
// sounds"), saying its name, how many items it has ("when you open a
// submenu, VoiceOver announces how many items it contains") and the first.
func voOpenSoundsHelp(a *announcer, m *voMenu) string {
	var items []voItem
	for _, s := range voSoundsHelpSounds {
		items = append(items, voItem{text: voWords[s.word], name: voWords[s.word], sound: s.sound})
	}
	name := voWords["soundsHelp"]
	sub := &voMenu{kind: voSoundsHelpMenu, url: m.url, lists: []voList{{name: name, items: items}}, parent: m}
	a.vo.menu = sub
	voFilter(sub)
	voSayMenu(a, sub, name, voCount(sub), voSelected(sub))
	return fmt.Sprintf("VoiceOver opened Sounds Help (%s), the sounds it plays and what each marks: ArrowUp / ArrowDown move through it, typing filters it, Return or Space plays the selected sound, ArrowLeft goes back to the Help menu, Escape closes the menu. Keys go to it, not the page or NVDA.", voCount(sub))
}

// voCloseSubmenu closes submenu m (ArrowLeft), going back to the menu it
// was opened from, which says its selected item. Escape and Fn-Tab close the
// whole menu instead, as Apple says for the Help menu.
func voCloseSubmenu(a *announcer, m *voMenu, what string) string {
	p := m.parent
	a.vo.menu = p
	voSayMenu(a, p, voMenuItemSaid(a, p))
	return fmt.Sprintf("%s closed: back in %s, on %s.", what, voMenuName(p), voSelected(p))
}

// voCommandsCategories are the Commands menu's categories as it opens:
// voCommandCategories, with Quick Nav after General while arrow-key or
// single-key Quick Nav is on.
func voCommandsCategories(arrows, single bool) []string {
	if !arrows && !single {
		return voCommandCategories
	}
	return slices.Insert(slices.Clone(voCommandCategories), 1, voQuickNavCategory)
}

// voOpenCommands opens the Commands menu (VO-H-H): the simulated commands,
// one list for each of Apple's categories, Quick Nav's commands while it is
// on (voQuickNavCommands), and NumPad Commander's assignments while it is
// (voNumPadMenuCommands), after General and Quick Nav, and Braille Keyboard
// Input's commands while it is (voBrailleMenuCommands), after those.
func voOpenCommands(a *announcer) (bool, *string, error) {
	var lists []voList
	arrows, single := a.vo != nil && a.vo.arrows, a.vo != nil && a.vo.single
	all := append(voAllCommandsFor(a), voQuickNavCommandsFor(a, arrows, single)...)
	cats := voCommandsCategories(arrows, single)
	if a.vo != nil && a.vo.numPad {
		all = append(all, voNumPadMenuCommands()...)
		at := 1
		if arrows || single {
			at = 2
		}
		cats = slices.Insert(slices.Clone(cats), at, voNumPadCategory)
	}
	if a.vo != nil && a.vo.braille {
		all = append(all, voBrailleMenuCommands()...)
		at := 1
		if arrows || single {
			at++
		}
		if a.vo.numPad {
			at++
		}
		cats = slices.Insert(slices.Clone(cats), at, voBrailleCategory)
	}
	for _, cat := range cats {
		l := voList{name: cat}
		for _, c := range all {
			if c.category == cat {
				l.items = append(l.items, voCommandItem(c))
			}
		}
		lists = append(lists, l)
	}
	return voOpenMenu(a, voCommandsMenu, voWords["commandsMenu"], lists,
		"its categories are "+strings.Join(cats, ", ")+" (ArrowLeft / ArrowRight change category, saying it);")
}

// voOpenFindCommands opens the Find Commands menu (VO-Shift-F): the
// VO-Command-letter find commands.
func voOpenFindCommands(a *announcer) (bool, *string, error) {
	var items []voItem
	for _, c := range voFindCommands() {
		items = append(items, voCommandItem(c))
	}
	return voOpenMenu(a, voFindCommandsMenu, voWords["findCommandsMenu"], []voList{{name: voWords["findCommandsMenu"], items: items}},
		"Return finds from the VoiceOver cursor as the command's VO+Command+letter key does.")
}

// voOpenNotifications opens the Notifications menu (VO-N): the banners and
// alerts of web notifications still on the screen ("The VoiceOver Notifications menu
// lists notifications that are currently displayed on the screen"), then
// VoiceOver's recent announcements, each newest first.
func voOpenNotifications(a *announcer) (bool, *string, error) {
	var items []voItem
	for _, t := range voShownBanners(a, time.Now()) {
		items = append(items, voItem{text: t, name: t})
	}
	for i := len(a.vo.notifications) - 1; i >= 0; i-- {
		t := a.vo.notifications[i]
		items = append(items, voItem{text: t, name: t})
	}
	return voOpenMenu(a, voNotificationsMenu, voWords["notificationsMenu"], []voList{{name: voWords["notificationsMenu"], items: items}},
		"the web notifications' banners still shown and alerts not closed, then VoiceOver's recent live region and ariaNotify announcements, newest first (the menu's contents are low confidence); Return reads one again.")
}

// voBanner is a web notification's banner, as VoiceOver's Notifications
// menu lists it (its text), until it goes away; or, with alert its id, a
// notification alert, listed until it is closed (voalert.go).
type voBanner struct {
	text  string
	until time.Time
	alert string
}

// voRecordBanner keeps text, a web notification's banner shown now, for
// VoiceOver's Notifications menu while it is shown (bannerWords.shown),
// VoiceOver on or not: the banner is on the screen either way.
func voRecordBanner(a *announcer, text string) {
	if text == "" {
		return
	}
	if a.vo == nil {
		a.vo = newVOState(a)
	}
	now := time.Now()
	voShownBanners(a, now) // the banners gone are forgotten
	a.vo.banners = append(a.vo.banners, voBanner{text: text, until: now.Add(bannerWords.shown)})
	voRecordHistory(a, text) // the braille display's announcement history (vobraille.go)
}

// voShownBanners are the texts of the banners still shown at now, and of
// the alerts not closed, newest first; the banners gone are forgotten.
func voShownBanners(a *announcer, now time.Time) []string {
	if a.vo == nil {
		return nil
	}
	a.vo.banners = slices.DeleteFunc(a.vo.banners, func(b voBanner) bool { return b.alert == "" && !now.Before(b.until) })
	var texts []string
	for i := len(a.vo.banners) - 1; i >= 0; i-- {
		texts = append(texts, a.vo.banners[i].text)
	}
	return texts
}

// voRunMenuItem runs help menu m's selected item, the menu closed: its
// command, as its key would, or, in the Notifications menu, the
// announcement read again.
func voRunMenuItem(a *announcer, m *voMenu, what string) (string, error) {
	it := m.lists[m.list].items[m.shown[m.sel]]
	if m.kind == voNotificationsMenu {
		sayVO(a, it.text)
		return what + " closed and VoiceOver read the notification again.", nil
	}
	if m.kind == voSoundsHelpMenu {
		sayVO(a, it.sound) // a sound effect: "Mute sound effects" silences it
		return fmt.Sprintf("%s closed and %s", what, voSoundPhrase(a,
			fmt.Sprintf("VoiceOver played the sound %s (%s).", it.sound, it.text),
			fmt.Sprintf("VoiceOver would play the sound %s (%s), but sound effects are muted, so nothing was heard.", it.sound, it.text))), nil
	}
	if m.kind == voHelpMenu && it.name == voWords["onlineHelp"] {
		return fmt.Sprintf("%s closed: %s", what, voLeavesBrowser(it.name, "Open VoiceOver's online help", voOnlineHelpWhere)), nil
	}
	if it.key == "" {
		if s, ok, err := voRunKeyless(a, it.name); ok {
			if err != nil {
				return "", err
			}
			return fmt.Sprintf("%s closed and VoiceOver ran %s (it has no key): %s", what, it.name, s), nil
		}
	}
	if m.kind == voCommandsMenu && m.lists[m.list].name == voBrailleCategory {
		// Braille Keyboard Input's command (vobraille.go): its command.
		msg, err := voBrailleRun(a, it.key)
		if err != nil || msg == nil {
			return "", err
		}
		return fmt.Sprintf("%s closed and VoiceOver ran %s (%s): %s", what, it.key, it.name, *msg), nil
	}
	if _, _, ok := voNumPadKeyOf(it.key); ok && m.kind == voCommandsMenu {
		// NumPad Commander's assignment (vonumpad.go): its command.
		msg, err := voNumPadRun(a, it.key)
		if err != nil || msg == nil {
			return "", err
		}
		return fmt.Sprintf("%s closed and VoiceOver ran %s (%s): %s", what, it.key, it.name, *msg), nil
	}
	c := voCommand{key: it.key, desc: it.name}
	if u, ok := voUserCommandOfKey(a, it.key); ok && m.kind == voCommandsMenu {
		// The User command set's input (vocommands.go): its command.
		if uc, ok := voCommandNamed(u.Command); ok {
			c = uc
		}
	}
	msg, err := voRunCommand(a, c)
	if err != nil || msg == nil {
		return "", err
	}
	return fmt.Sprintf("%s closed and VoiceOver ran %s (%s): %s", what, it.key, it.name, *msg), nil
}

// voRunQuickNav runs Quick Nav command s (a key of voQuickNavCommands) from
// the Commands menu, as the key does with Quick Nav on; a letter runs in a
// text field too, the menu having had the keys.
func voRunQuickNav(a *announcer, s string) (bool, *string, error) {
	k, chord := parseKey(s), arrowChord(s)
	if chord == "" && k.isChar() {
		return voQuickNavRun(a, func() (bool, *string, error) { return voSingleKey(a, k) })
	}
	return voQuickNavChecked(a, k, chord)
}

// voRecordNotification keeps text, an announcement VoiceOver speaks (a live
// region's, an ariaNotify call's), for its Notifications menu, whatever
// NVDA's mode.
func voRecordNotification(a *announcer, text string) {
	if text == "" {
		return
	}
	if a.vo == nil {
		a.vo = newVOState(a)
	}
	a.vo.notifications = append(a.vo.notifications, text)
	if n := len(a.vo.notifications); n > voNotificationsKept {
		a.vo.notifications = a.vo.notifications[n-voNotificationsKept:]
	}
	voRecordHistory(a, text) // the braille display's announcement history (vobraille.go)
}
