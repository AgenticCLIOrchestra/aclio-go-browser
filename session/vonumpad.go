package session

import (
	"fmt"
	"strings"
)

// VoiceOver's NumPad Commander: VoiceOver driven by the numeric keypad's
// keys. Apple's general commands (https://support.apple.com/guide/voiceover/cpvokys01/mac):
// VO-Clear turns "the option to control VoiceOver with numeric keypad keys
// on or off", "only available if your keyboard has a designated Clear key"
// (a Mac keypad's Clear key: Chrome reports its key as "Clear", its code
// "NumLock"). Its settings are VoiceOver Utility > Commanders > NumPad
// (https://support.apple.com/guide/voiceover/cpvounum/mac), and its default
// assignments Apple's NumPad Commander chart
// (https://help.apple.com/voiceover/vo/en/VONumPad.html): a table with no
// modifier, then one each for Command (reading text), Option (positioning),
// Control, Shift, and Keypad 0 held (web searching).
//
// VO-Clear turns it on or off for the session (voState.numPad), saying
// "NumPad Commander on" / "off": Apple prints no words for it, so they are an
// approximation (low confidence), kept in voWords as "Trackpad Commander on"
// is. While it is on, Playwright's keypad keys (Numpad0 … Numpad9,
// NumpadAdd, NumpadSubtract, NumpadMultiply, NumpadDivide, NumpadDecimal,
// NumpadEnter, NumpadEqual, and Clear or NumLock for the Clear key), alone,
// with one modifier or with Numpad0 held ("Numpad0+Numpad4"), are
// VoiceOver's: like Trackpad Commander's gestures (votrackpad.go), most run
// the command of a VO key the session already has (voNumPadCommands), as
// that key does where VoiceOver is (its menus, Find field and scrolling
// included), so the wording and sounds are the key's; a key whose command
// leaves the browser keeps that key's answer. They cut VoiceOver's speech
// off, and reach neither NVDA (in any of its modes, as with the VO lock) nor
// the page: they type no digits. NVDA+ keys stay NVDA's. Off, which is the
// default, the keypad's keys are NVDA's and the page's as ever (NVDA's
// review cursor keys, review.go).
//
// The assignments are Apple's chart's (high confidence); the commands they
// run are the session's VO keys for them, at medium confidence where the
// chart's few words leave the command open (Option's resize and move keys). Keys the chart leaves unassigned, and
// modifiers held together, do nothing. Keyboard help (VO-K) says a keypad
// key's command, and the Commands menu (VO-H-H) lists the assignments under
// "NumPad Commander", while it is on.

// voNumPadKind is what a keypad key does.
type voNumPadKind int

const (
	voNumPadKey          voNumPadKind = iota // the VO key's command (as the key does)
	voNumPadTable                            // a table command's VO key, on a table cell only
	voNumPadEscape                           // Escape
	voNumPadNotSimulated                     // Apple's command, which the session has no key for
	voNumPadChar                             // read the previous / next character (no VO key: voNumPadReadChar)
)

// voNumPadCommand is the command a keypad key is: its kind, the VO key it
// stands for (written as a press action has it, "" for none) and Apple's
// chart's words for it.
type voNumPadCommand struct {
	kind voNumPadKind
	key  string
	what string
}

// The keypad's modifiers, as voNumPadCommands groups the commands: none,
// one of the Mac's modifiers, or Keypad 0 held.
const (
	voNumPadPlain   = ""
	voNumPadCmd     = "Command"
	voNumPadOption  = "Option"
	voNumPadControl = "Control"
	voNumPadShift   = "Shift"
	voNumPadZero    = "Numpad0"
)

// voNumPadMods are the modifiers in the chart's order.
var voNumPadMods = []string{voNumPadPlain, voNumPadCmd, voNumPadOption, voNumPadControl, voNumPadShift, voNumPadZero}

// voNumPadKeys are the keypad's keys as Playwright names them (Clear for the
// Clear key, NumpadEqual for "=", which Playwright's layout lacks: VoiceOver
// takes it before the page would), in the chart's order: row by row, Clear
// = / *, 7 8 9 −, 4 5 6 +, 1 2 3 Enter, 0 and the decimal point.
var voNumPadKeys = []string{
	"Clear", "NumpadEqual", "NumpadDivide", "NumpadMultiply",
	"Numpad7", "Numpad8", "Numpad9", "NumpadSubtract",
	"Numpad4", "Numpad5", "Numpad6", "NumpadAdd",
	"Numpad1", "Numpad2", "Numpad3", "NumpadEnter",
	"Numpad0", "NumpadDecimal",
}

// voNumPadCommands are Apple's default assignments, by modifier and key; a
// key a modifier's table leaves out is unassigned there.
var voNumPadCommands = map[string]map[string]voNumPadCommand{
	voNumPadPlain: {
		"Clear":          {voNumPadKey, "VO+D", "Go to Dock"},
		"NumpadEqual":    {voNumPadKey, "VO+M", "Go to menu bar"},
		"NumpadDivide":   {voNumPadKey, "VO+Fn+F2+F2", "Window Chooser"},
		"NumpadMultiply": {voNumPadKey, "VO+Shift+D", "Go to desktop"},
		"Numpad7":        {voNumPadKey, "VO+Shift+ArrowUp", "Stop interacting"},
		"Numpad8":        {voNumPadKey, "VO+ArrowUp", "Move up"},
		"Numpad9":        {voNumPadKey, "VO+Shift+ArrowDown", "Start interacting"},
		"NumpadSubtract": {voNumPadKey, "VO+H", "VoiceOver Help menu"},
		"Numpad4":        {voNumPadKey, "VO+ArrowLeft", "Move left"},
		"Numpad5":        {voNumPadKey, "VO+Space", "Perform default action"},
		"Numpad6":        {voNumPadKey, "VO+ArrowRight", "Move right"},
		"NumpadAdd":      {voNumPadKey, "VO+Shift+M", "Shortcut menu"},
		"Numpad1":        {voNumPadKey, "VO+I", "Item Chooser"},
		"Numpad2":        {voNumPadKey, "VO+ArrowDown", "Move down"},
		"NumpadDecimal":  {voNumPadEscape, "Escape", "Escape"},
	},
	// Reading text: the Text table's and the find commands' keys.
	voNumPadCmd: {
		"Clear":          {voNumPadKey, "VO+Command+PageUp", "Read previous sentence"},
		"NumpadEqual":    {voNumPadKey, "VO+Command+PageDown", "Read next sentence"},
		"NumpadDivide":   {voNumPadKey, "VO+Command+Shift+U", "Find previous underline"},
		"NumpadMultiply": {voNumPadKey, "VO+Command+U", "Find next underline"},
		"Numpad7":        {voNumPadKey, "VO+ArrowLeft", "Read previous word"},
		"Numpad8":        {voNumPadKey, "VO+ArrowRight", "Read next word"},
		"Numpad9":        {voNumPadKey, "VO+Command+Shift+I", "Find previous italic text"},
		"NumpadSubtract": {voNumPadKey, "VO+Command+I", "Find next italic text"},
		"Numpad4":        {voNumPadKey, "VO+ArrowUp", "Read previous line"},
		"Numpad5":        {voNumPadKey, "VO+ArrowDown", "Read next line"},
		"Numpad6":        {voNumPadKey, "VO+Command+Shift+B", "Find previous bold text"},
		"NumpadAdd":      {voNumPadKey, "VO+Command+B", "Find next bold text"},
		"Numpad1":        {voNumPadChar, "", "Read previous character"},
		"Numpad2":        {voNumPadChar, "", "Read next character"},
		"Numpad3":        {voNumPadKey, "VO+F", "Find"},
		"NumpadEnter":    {voNumPadKey, "VO+Shift+A", "Select text in VoiceOver cursor"},
		"NumpadDecimal":  {voNumPadKey, "VO+T", "Read text attributes"},
	},
	// Positioning: the grid places the VoiceOver cursor on the screen, which
	// the session has none of.
	voNumPadOption: {
		"Numpad7":        {voNumPadNotSimulated, "", "Move to top left"},
		"Numpad8":        {voNumPadNotSimulated, "", "Move to top center"},
		"Numpad9":        {voNumPadNotSimulated, "", "Move to top right"},
		"Numpad4":        {voNumPadNotSimulated, "", "Move to middle left"},
		"Numpad5":        {voNumPadNotSimulated, "", "Move to middle center"},
		"Numpad6":        {voNumPadNotSimulated, "", "Move to middle right"},
		"Numpad1":        {voNumPadNotSimulated, "", "Move to bottom left"},
		"Numpad2":        {voNumPadNotSimulated, "", "Move to bottom center"},
		"Numpad3":        {voNumPadNotSimulated, "", "Move to bottom right"},
		"Clear":          {voNumPadKey, "VO+Command+~", "Resize item"},
		"NumpadEqual":    {voNumPadKey, "VO+~", "Resize window"},
		"NumpadDivide":   {voNumPadKey, "VO+Command+`", "Move item"},
		"NumpadMultiply": {voNumPadKey, "VO+`", "Move window"},
		"NumpadSubtract": {voNumPadKey, "VO+Fn+Command+F3", "Item size"},
		"NumpadAdd":      {voNumPadKey, "VO+Fn+Command+F3+F3", "Item position"},
	},
	voNumPadControl: {
		"Numpad5": {voNumPadKey, "VO+Shift+Space", "Click mouse"},
	},
	voNumPadShift: {
		"Clear":          {voNumPadKey, "VO+Shift+Fn+F5", "VoiceOver cursor to mouse"},
		"NumpadEqual":    {voNumPadKey, "VO+Fn+Command+F5", "Mouse to VoiceOver cursor"},
		"NumpadDivide":   {voNumPadKey, "VO+Shift+Fn+F4", "VoiceOver cursor to keyboard"},
		"NumpadMultiply": {voNumPadKey, "VO+Fn+Command+F4", "Keyboard to VoiceOver cursor"},
		"Numpad7":        {voNumPadKey, "VO+Command+Backslash", "Move to parent row"}, // in an outline (voutline.go)
		"Numpad9":        {voNumPadNotSimulated, "", "Jump to header"},
		"Numpad5":        {voNumPadTable, "VO+Shift+T", "Read row and column numbers"},
		"Numpad1":        {voNumPadTable, "VO+R", "Read row description"},
		"Numpad3":        {voNumPadTable, "VO+C", "Read column description"},
		"NumpadEnter":    {voNumPadNotSimulated, "", "Read header description"},
		"NumpadAdd":      {voNumPadKey, "VO+Backslash", "Open or close disclosure triangle"},
		"NumpadSubtract": {voNumPadKey, "VO+Fn+F8", "VoiceOver Utility"},
		"NumpadDecimal":  {voNumPadKey, "VO+Shift+W", "Read window contents"},
	},
	// Keypad 0 held, web searching: the find commands' and web spots' keys.
	voNumPadZero: {
		"Clear":          {voNumPadKey, "VO+Command+Shift+T", "Find previous table"},
		"NumpadEqual":    {voNumPadKey, "VO+Command+T", "Find next table"},
		"NumpadDivide":   {voNumPadKey, "VO+Command+Shift+G", "Find previous image"},
		"NumpadMultiply": {voNumPadKey, "VO+Command+G", "Find next image"},
		"Numpad7":        {voNumPadKey, "VO+Command+Shift+J", "Find previous control"},
		"Numpad8":        {voNumPadKey, "VO+Command+J", "Find next control"},
		"Numpad9":        {voNumPadKey, "VO+Command+[", "Find previous web spot"},
		"NumpadSubtract": {voNumPadKey, "VO+Command+]", "Find next web spot"},
		"Numpad4":        {voNumPadKey, "VO+Command+Shift+H", "Find previous heading"},
		"Numpad5":        {voNumPadKey, "VO+Command+H", "Find next heading"},
		"Numpad6":        {voNumPadKey, "VO+Command+Shift+N", "Find previous auto web spot"},
		"NumpadAdd":      {voNumPadKey, "VO+Command+N", "Find next auto web spot"},
		"Numpad1":        {voNumPadKey, "VO+Command+Shift+L", "Find previous link"},
		"Numpad2":        {voNumPadKey, "VO+Command+L", "Find next link"},
		"Numpad3":        {voNumPadKey, "VO+Command+Shift+V", "Find previous visited link"},
		"NumpadEnter":    {voNumPadKey, "VO+Command+V", "Find next visited link"},
		"NumpadDecimal":  {voNumPadKey, "VO+U", "Web rotor"},
	},
}

// voNumPadBase is keypad key name s as voNumPadKeys names it (NumLock, the
// Mac keypad's Clear key's code, being Clear), and whether it is one.
func voNumPadBase(s string) (string, bool) {
	if strings.EqualFold(s, "NumLock") {
		return "Clear", true
	}
	for _, n := range voNumPadKeys {
		if strings.EqualFold(s, n) {
			return n, true
		}
	}
	return "", false
}

// voNumPadKeyOf splits key s, as a press action writes it, into its keypad
// modifier (one of voNumPadMods; modifiers held together, or Fn, are none of
// them) and its keypad key, and reports whether s is a keypad key VoiceOver
// can take: no VO or NVDA modifier.
func voNumPadKeyOf(s string) (mod, base string, ok bool) {
	parts := splitKeyParts(strings.ReplaceAll(s, " ", ""))
	base, ok = voNumPadBase(parts[len(parts)-1])
	if !ok {
		return "", "", false
	}
	var mods []string
	for _, m := range parts[:len(parts)-1] {
		switch strings.ToLower(m) {
		case "vo", "nvda", "insert", "capslock":
			return "", "", false
		case "command", "cmd", "meta", "metaleft", "metaright", "leftmeta", "rightmeta", "leftcommand", "leftcmd", "commandleft", "rightcommand", "rightcmd", "commandright":
			mods = append(mods, voNumPadCmd)
		case "option", "opt", "alt":
			mods = append(mods, voNumPadOption)
		case "control", "ctrl", "controlormeta":
			mods = append(mods, voNumPadControl)
		case "shift":
			mods = append(mods, voNumPadShift)
		case "numpad0":
			mods = append(mods, voNumPadZero)
		default:
			mods = append(mods, m)
		}
	}
	switch len(mods) {
	case 0:
		return voNumPadPlain, base, true
	case 1:
		return mods[0], base, true
	}
	return strings.Join(mods, "+"), base, true
}

// voNumPadWritten is the keypad key base with modifier mod, as a press action
// writes it ("Numpad8", "Command+Numpad7", "Numpad0+Numpad4").
func voNumPadWritten(mod, base string) string {
	if mod == voNumPadPlain {
		return base
	}
	return mod + "+" + base
}

// voNumPadName is the keypad key base with modifier mod as VoiceOver's
// keyboard help names it ("Command-Keypad 7", "Keypad 0-Keypad 4"; low
// confidence, voKeyNames).
func voNumPadName(mod, base string) string {
	if mod == voNumPadZero {
		return voKeyName(key{base: "Numpad0"}) + "-" + voKeyName(key{base: base})
	}
	return voKeyName(parseKey(voNumPadWritten(mod, base)))
}

// voNumPadTakes is the command of key s while NumPad Commander is on, and
// whether VoiceOver takes s as one of its keypad keys: every keypad key
// without VO or NVDA, assigned or not.
func voNumPadTakes(a *announcer, s string) (cmd voNumPadCommand, mod, base string, ok bool) {
	if a == nil || a.vo == nil || !a.vo.numPad {
		return voNumPadCommand{}, "", "", false
	}
	mod, base, ok = voNumPadKeyOf(s)
	if !ok {
		return voNumPadCommand{}, "", "", false
	}
	cmd, assigned := voNumPadCommands[mod][base]
	if !assigned {
		cmd = voNumPadCommand{}
	}
	return cmd, mod, base, true
}

// voNumPadLabel starts a result for keypad key s's command cmd.
func voNumPadLabel(s string, cmd voNumPadCommand) string {
	if cmd.what == "" {
		return fmt.Sprintf("NumPad Commander, %s: ", s)
	}
	return fmt.Sprintf("NumPad Commander, %s (%s): ", s, cmd.what)
}

// voNumPadUnassigned is the result for keypad key s, which Apple's default
// assignments leave unassigned.
func voNumPadUnassigned(s string) string {
	return fmt.Sprintf("NumPad Commander, %s: Apple's default assignments leave this key unassigned, so VoiceOver did nothing; it reached neither NVDA nor the page (VO+Clear turns NumPad Commander off).", s)
}

// voNumPadNotDone is the result for a command of Apple's (cmd) the session
// has no key for, run by s.
func voNumPadNotDone(s string, cmd voNumPadCommand) string {
	return voNumPadLabel(s, cmd) + "this command isn't simulated (it needs the Mac's screen, or a command the session lacks): nothing happened, and the key reached neither NVDA nor the page."
}

// voNumPadOffTable is the result for a table command run off a table cell.
func voNumPadOffTable(s string, cmd voNumPadCommand) string {
	return voNumPadLabel(s, cmd) + "the VoiceOver cursor isn't on a table cell: this table command did nothing, and the key reached neither NVDA nor the page."
}

// voToggleNumPad is VO-Clear: NumPad Commander on or off for the session,
// VoiceOver saying which (voWords, low confidence); it reports what changed.
func voToggleNumPad(a *announcer, k key) string {
	a.vo.numPad = !a.vo.numPad
	doc := voCommandDoc(k)
	if a.vo.numPad {
		sayVOOwn(a, voWords["numPadOn"])
		return fmt.Sprintf("VO+Clear (%q): VoiceOver turned NumPad Commander on (the words are low confidence: Apple prints none). The keypad's keys are VoiceOver's now, with Apple's default assignments, in every NVDA mode: Numpad8 / Numpad2 / Numpad4 / Numpad6 move up / down / left / right, Numpad5 performs the default action, Numpad9 / Numpad7 start / stop interacting, Numpad1 opens the Item Chooser, NumpadAdd the shortcut menu, NumpadSubtract the VoiceOver Help menu, NumpadDecimal is Escape, Clear (or NumLock) goes to the Dock, NumpadEqual to the menu bar; with Command they read text, with Option they position, with Shift they link the cursors and read tables, and with Numpad0 held (\"Numpad0+Numpad5\") they find on the web. They reach neither NVDA (its numpad review keys included) nor the page, and type no digits; VO+Clear turns it off.", doc)
	}
	sayVOOwn(a, voWords["numPadOff"])
	return fmt.Sprintf("VO+Clear (%q): VoiceOver turned NumPad Commander off: the keypad's keys reach NVDA and the page again.", doc)
}

// voNumPadHelp is keyboard help (VO-K) for keypad key mod+base while NumPad
// Commander is on: VoiceOver says its name and its command, doing nothing.
func voNumPadHelp(a *announcer, cmd voNumPadCommand, mod, base string) string {
	sayVOOwn(a, voNumPadName(mod, base))
	if cmd.what == "" {
		return "VoiceOver's keyboard help said the key's name instead of doing anything (NumPad Commander leaves it unassigned): nothing happened, and it reached neither the page nor NVDA (Escape leaves keyboard help)."
	}
	sayVOOwn(a, cmd.what)
	return fmt.Sprintf("VoiceOver's keyboard help described this key (NumPad Commander's %s) instead of doing it: nothing happened, and it reached neither the page nor NVDA (Escape leaves keyboard help).", cmd.what)
}

// voNumPadCategory is the Commands menu's category for NumPad Commander's
// assignments, there while it is on. Apple prints neither the category's
// name nor where it goes: low confidence.
const voNumPadCategory = "NumPad Commander"

// voNumPadMenuCommands are NumPad Commander's assignments as the Commands
// menu lists them, in the chart's order, keys written as press actions
// write them.
func voNumPadMenuCommands() []voCommand {
	var out []voCommand
	for _, mod := range voNumPadMods {
		for _, base := range voNumPadKeys {
			if c, ok := voNumPadCommands[mod][base]; ok {
				out = append(out, voCommand{key: voNumPadWritten(mod, base), category: voNumPadCategory, desc: c.what})
			}
		}
	}
	return out
}

// voNumPadRun runs keypad key s's command (from the Commands menu, the menu
// closed), with VoiceOver on and taking it, and reports what happened.
func voNumPadRun(a *announcer, s string) (*string, error) {
	msg := func(s string) (*string, error) { return &s, nil }
	mod, base, _ := voNumPadKeyOf(s)
	cmd, ok := voNumPadCommands[mod][base]
	if !ok {
		return msg(voNumPadUnassigned(s))
	}
	switch cmd.kind {
	case voNumPadNotSimulated:
		return msg(voNumPadNotDone(s, cmd))
	case voNumPadChar:
		return voNumPadReadChar(a, s, cmd, base == "Numpad2")
	case voNumPadEscape:
		return voEscapeToPage(a, voNumPadLabel(s, cmd), "key")
	case voNumPadTable:
		if !voCursorOnCell(a) {
			return msg(voNumPadOffTable(s, cmd))
		}
	}
	res, err := voRunCommand(a, voCommand{key: cmd.key})
	if err != nil || res == nil {
		return res, err
	}
	return msg(voNumPadLabel(s, cmd) + *res)
}

// voClearCharPos forgets the item Command-Keypad 1 / 2 stepped through and
// VoiceOver's position in its text (voCursor.charItem).
func voClearCharPos(cur *voCursor) {
	cur.charItem, cur.charText = "", voTextPos{}
}

// voNumPadReadChar is Command-Keypad 1 / 2 (cmd, run by keypad key s): read
// the previous or next (forward) character. Apple's chart assigns them, but
// there is no VO key for them (cpvokys06 has only VO-C, the character under
// the cursor), so they move VoiceOver's position in the text by one
// character and say it as VO-C does (voGranStep's "c", the unit the rotor's
// Characters list moves by), the boundary sound past either end: in the
// text field VoiceOver interacts with, its position there (voCursor.text),
// whatever the rotor is on; otherwise, on a text field it doesn't interact
// with or a text element (voGranularityText), a position of its own in the
// item's text (voCursor.charItem), from where VO-C reads (a focused
// field's caret, else the start of the field's text; a static text's own
// start in its paragraph). That last is low confidence: Apple doesn't say
// what these keys do outside text VoiceOver interacts with. On any other
// item nothing happens, as for a command the session lacks. The caret
// never moves, so NVDA hears nothing.
func voNumPadReadChar(a *announcer, s string, cmd voNumPadCommand, forward bool) (*string, error) {
	label := voNumPadLabel(s, cmd)
	out := func(res *string) (*string, error) {
		r := label + *res
		return &r, nil
	}
	cur := voCursorOf(a)
	const by = "with NumPad Commander"
	if t, el, ok := voInteractedTextField(a); ok {
		ft := voFieldTextOf(a, t, el, &cur.text)
		res, _, _ := voGranStep(a, ft, &cur.text, "c", 0, forward, false, by)
		return out(res)
	}
	t, n, err := voCursorItem(a)
	if err != nil {
		return nil, err
	}
	field, ok := false, false
	if n >= 0 {
		field, ok = voGranularityText(a, t, n)
	}
	if !ok {
		r := voNumPadNotDone(s, cmd)
		return &r, nil
	}
	if id := t.nodes[n].id; cur.charItem != id {
		cur.charItem, cur.charText = id, voTextPos{}
	}
	p := &cur.charText
	if field {
		el := voElementOf(t, n)
		focused := t.nodes[el].backend != 0 && t.nodes[el].backend == voFocusID(a)
		ft := voFieldTextRead(a, t, el, p, focused)
		start := 0
		if focused {
			start = ft.caret
		}
		res, _, _ := voGranStep(a, ft, p, "c", start, forward, false, by)
		return out(res)
	}
	ft, start := voParagraphText(a, t, n, false)
	res, _, _ := voGranStep(a, ft, p, "c", start, forward, true, by)
	return out(res)
}
