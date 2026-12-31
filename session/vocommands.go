package session

import (
	"fmt"
	"slices"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// VoiceOver's User command set, from Apple's "Customize key commands and
// trackpad gestures" (https://support.apple.com/guide/voiceover/vo14096/mac):
// VoiceOver Utility > Commands > "Command set" at User ("Use your custom
// VoiceOver commands") rather than Built-in, its Command Assignments browser
// giving commands inputs of four kinds (preset.Preset's VoiceOverCommands,
// SetVoiceOverCommands):
//
//   - "Listen for key", a VO key: pressed, it runs its command, whatever the
//     key did by default (voiceOverKey).
//   - "Quick Nav", a Quick Nav key: a character while single-key Quick Nav is
//     on, outside a text field, or an arrow (or two together) while
//     arrow-key Quick Nav is on; it overrides or extends voSingleKeys, the
//     find letters and the arrows' commands (voQuickNavKey). Apple's Quick
//     Nav page (vo27943): you can "view and change the default single-key
//     assignments, and add your own".
//   - "Option Key", an Option-key command: it runs while VO-Shift-K ("Turn
//     the option to control VoiceOver with Option keys on or off", cpvokys01)
//     has turned Option-key commands on for the session (or the preset's
//     Commands > "Also control VoiceOver with" Option Key started it with
//     them on, vocommandscategory.go), pressed with the Option key "Which
//     option key" picks (the right one by default: RightOption+J); it then
//     reaches neither the page nor NVDA. Off, and the other side's Option
//     keys while on (Option+J, the left key), are the page's (and NVDA's)
//     as ever.
//   - "Trackpad", a modifier with a Trackpad Commander gesture (the
//     voGesture action's modifier; votrackpad.go): the standard gestures
//     can't be changed.
//
// A command runs as its own key does where the VoiceOver cursor is (its
// wording and sounds the key's): a find target ("Find the next button") as
// single-key Quick Nav's letter does, a command with no key (Toggle
// announcements for web region, Toggle Web Navigation DOM or Group) as the
// Commands menu runs it. Keyboard help
// (VO-K) and the Commands menu (VO-H-H, its Quick Nav category too) describe
// the user's inputs (voKeyHelpKey, voOpenCommands). Apple prints no words for
// VO-Shift-K: "Option key commands on" / "off" are an approximation (voWords,
// low confidence), as "Trackpad Commander on" is. NVDA is unaffected: VO keys
// and Quick Nav keys never reach it, and its own gestures are
// NVDASettings.Gestures.

// SetVoiceOverCommands sets VoiceOver's User command set for b
// (preset.Preset's VoiceOverCommands): nil is Built-in. An assignment whose
// command, input or key isn't one (preset.Validate refuses them) does
// nothing.
func SetVoiceOverCommands(b *Browser, cmds []preset.VoiceOverCommandAssignment) {
	cmds = slices.Clone(cmds)
	if a := b.announcer; a != nil {
		a.mu.Lock()
		a.voCommands = cmds
		a.mu.Unlock()
	}
	b.voiceOverCommands = cmds
}

// voInputNames name the inputs in a result.
var voInputNames = map[preset.VoiceOverCommandInput]string{
	preset.VoiceOverInputKey:       "VO key",
	preset.VoiceOverInputOptionKey: "Option-key command",
	preset.VoiceOverInputQuickNav:  "Quick Nav key",
	preset.VoiceOverInputTrackpad:  "trackpad gesture",
}

// voArrowNames are the arrows as keys write them.
var voArrowNames = []string{"ArrowDown", "ArrowLeft", "ArrowRight", "ArrowUp"}

// voUserKeyText is an assignment's key s with its arrows written as keys
// write them ("arrowleft" is "ArrowLeft"), for arrowChord and voKeyName.
func voUserKeyText(s string) string {
	parts := splitKeyParts(strings.ReplaceAll(s, " ", ""))
	for i, p := range parts {
		for _, n := range voArrowNames {
			if strings.EqualFold(p, n) {
				parts[i] = n
			}
		}
	}
	if len(parts) > 1 && parts[len(parts)-1] == "+" {
		return strings.Join(parts[:len(parts)-1], "+") + "++"
	}
	return strings.Join(parts, "+")
}

// voPunctuationNames are the punctuation keys an assignment can name, with
// the character each stands for.
var voPunctuationNames = map[string]string{
	"slash": "/", "comma": ",", "period": ".", "quote": "'", "minus": "-",
	"backquote": "`", "bracketleft": "[", "bracketright": "]",
	"semicolon": ";", "equal": "=", "backslash": "\\",
}

// voUserBase is k with its key named as a character where it is one
// ("KeyY" is "y", "Digit1" "1", "Comma" ",").
func voUserBase(k key) key {
	if ch, ok := voPunctuationNames[strings.ToLower(k.base)]; ok {
		k.base = ch
	} else if c, ok := strings.CutPrefix(k.base, "Key"); ok && len(c) == 1 {
		k.base = strings.ToLower(c)
	} else if d, ok := strings.CutPrefix(k.base, "Digit"); ok && len(d) == 1 {
		k.base = d
	}
	return k
}

// voUserMatches reports whether assignment c's input is key k (chord its two
// arrows, if any): a VO key or Option key as voCommandID names it, a Quick
// Nav key as voQuickNavID does.
func voUserMatches(c preset.VoiceOverCommandAssignment, k key, chord string) bool {
	switch c.Input {
	case preset.VoiceOverInputKey, preset.VoiceOverInputOptionKey:
		ck := voUserBase(parseKey(voUserKeyText(c.Key)))
		vo := c.Input == preset.VoiceOverInputKey
		if k.vo != vo || ck.vo != vo || chord != "" || k.nvda {
			return false
		}
		if !vo && !k.alt {
			return false
		}
		return voCommandID(ck) == voCommandID(voUserBase(k))
	case preset.VoiceOverInputQuickNav:
		s := voUserKeyText(c.Key)
		if cc := arrowChord(s); cc != "" || chord != "" {
			return cc == chord
		}
		ck, uk := voUserBase(parseKey(s)), voUserBase(k)
		if uk.vo || uk.nvda || uk.ctrl || uk.alt || uk.meta || uk.cmd || uk.fn {
			return false
		}
		return voQuickNavID(ck) == voQuickNavID(uk)
	}
	return false
}

// voUserCommand is the assignment of a's User command set whose input of
// kind input is key k (chord its two arrows, if any), and whether there is
// one.
func voUserCommand(a *announcer, input preset.VoiceOverCommandInput, k key, chord string) (preset.VoiceOverCommandAssignment, bool) {
	if a == nil {
		return preset.VoiceOverCommandAssignment{}, false
	}
	for _, c := range a.voCommands {
		if c.Input == input && voUserMatches(c, k, chord) {
			return c, true
		}
	}
	return preset.VoiceOverCommandAssignment{}, false
}

// voUserGesture is the assignment of a's User command set for gesture g made
// with modifier mod, and whether there is one.
func voUserGesture(a *announcer, mod action.VOGestureModifier, g action.VOGestureName) (preset.VoiceOverCommandAssignment, bool) {
	want := preset.VoiceOverTrackpadInput(mod, g)
	for _, c := range a.voCommands {
		if c.Input == preset.VoiceOverInputTrackpad && strings.EqualFold(strings.ReplaceAll(c.Key, " ", ""), want) {
			return c, true
		}
	}
	return preset.VoiceOverCommandAssignment{}, false
}

// voUserInputOf is the kind of input key s (as a menu item writes it) is: a
// VO key, an Option-key command or a Quick Nav key.
func voUserInputOf(s string) preset.VoiceOverCommandInput {
	k := parseKey(s)
	switch {
	case k.vo:
		return preset.VoiceOverInputKey
	case k.alt:
		return preset.VoiceOverInputOptionKey
	}
	return preset.VoiceOverInputQuickNav
}

// voUserCommandOfKey is the assignment of a's User command set whose input
// is key s, as a menu item writes it, and whether there is one.
func voUserCommandOfKey(a *announcer, s string) (preset.VoiceOverCommandAssignment, bool) {
	if s == "" {
		return preset.VoiceOverCommandAssignment{}, false
	}
	s = voUserKeyText(s)
	return voUserCommand(a, voUserInputOf(s), parseKey(s), arrowChord(s))
}

// voQuickNavUserCommand is the assignment of a's User command set for Quick
// Nav key k (chord its two arrows, if any) while Quick Nav takes it: an
// arrow, or two, while arrow-key Quick Nav is on, a character while
// single-key Quick Nav is, outside a text field.
func voQuickNavUserCommand(a *announcer, k key, chord string) (preset.VoiceOverCommandAssignment, bool) {
	if a.vo == nil || k.vo || k.nvda {
		return preset.VoiceOverCommandAssignment{}, false
	}
	arrow := chord != "" || voQuickNavArrow(k) || voShiftArrow(k)
	switch {
	case arrow && a.vo.arrows:
	case !arrow && a.vo.single && k.isChar() && !k.cmd && !k.fn && !voTypesInField(a):
	default:
		return preset.VoiceOverCommandAssignment{}, false
	}
	return voUserCommand(a, preset.VoiceOverInputQuickNav, k, chord)
}

// voShiftArrow reports whether k is Shift with an arrow, nothing else.
func voShiftArrow(k key) bool {
	return k.shift && !k.ctrl && !k.alt && !k.meta && !k.cmd && !k.fn && !k.nvda && !k.vo && slices.Contains(voArrowNames, k.base)
}

// voOptionKeyCommand is the assignment of a's User command set for Option
// key k while Option-key commands are on (VO-Shift-K, or the preset's
// "Also control VoiceOver with" Option Key), k's Option being on the side
// "Which option key" picks (right by default, voOptionSideTakes), and
// whether there is one. Option-D with no assignment is the built-in default,
// "Start the Text Checker" (voOptionKeyDefault). The other side's Option keys
// have none: they reach the page and NVDA as typed keys.
func voOptionKeyCommand(a *announcer, k key, chord string) (preset.VoiceOverCommandAssignment, bool) {
	if a == nil || a.vo == nil || !a.vo.optionKeys || k.vo || !k.alt || chord != "" || !voOptionSideTakes(a, k) {
		return preset.VoiceOverCommandAssignment{}, false
	}
	if u, ok := voUserCommand(a, preset.VoiceOverInputOptionKey, k, ""); ok {
		return u, true
	}
	if desc := voOptionKeyDefault(k); desc != "" {
		return preset.VoiceOverCommandAssignment{Command: desc, Input: preset.VoiceOverInputOptionKey}, true
	}
	return preset.VoiceOverCommandAssignment{}, false
}

// voOptionKeyDefault is the built-in command of Option key k, "" for none:
// Option-D starts the Text Checker (Apple's vo14098: "Press Right Option-D
// (the default) to launch the Text Checker"; votextcheck.go). Its
// assignment has no Key (voOptionKeyBuiltIn): a User command set's always
// has one.
func voOptionKeyDefault(k key) string {
	if k.alt && strings.EqualFold(k.base, "d") && !k.shift && !k.ctrl && !k.meta && !k.cmd && !k.fn && !k.nvda && !k.vo {
		return preset.VoiceOverStartTextCheckerCommand
	}
	return ""
}

// voOptionKeyBuiltIn reports whether assignment u is voOptionKeyCommand's
// built-in default rather than the User command set's.
func voOptionKeyBuiltIn(u preset.VoiceOverCommandAssignment) bool {
	return u.Input == preset.VoiceOverInputOptionKey && u.Key == ""
}

// voCommandNamed is the built-in command named name (a description of the
// Commands menu's, or of a single-key Quick Nav command's), and whether
// there is one; the first of the table's, then the find commands', then
// single-key Quick Nav's, then the command an earlier description names
// (preset.VoiceOverCommandAliases: "Open the rotor", "Jump to hot spot 3").
func voCommandNamed(name string) (voCommand, bool) {
	for _, c := range append(voAllCommands(), voSingleKeyCommands()...) {
		if c.desc == name {
			return c, true
		}
	}
	if c, ok := preset.VoiceOverCommandAliases()[name]; ok {
		return voCommand{key: c.Key, category: c.Category, desc: c.Desc}, true
	}
	return voCommand{}, false
}

// voRunKeyless runs the keyless command described by desc and reports what
// happened; false when desc is not one.
func voRunKeyless(a *announcer, desc string) (string, bool) {
	switch desc {
	case voToggleRegionDesc:
		return voToggleWebRegion(a), true
	case voToggleWebNavDesc:
		return voToggleWebNavigation(a), true
	case preset.VoiceOverDropMarkedItemCommand:
		return voAskDropHotSpot(a), true // vodragdrop.go
	}
	return voTextCheckerKeyless(a, desc) // votextcheck.go
}

// voRunCommand runs built-in command c as its key does (from the Commands
// menu, or for a user's input), with VoiceOver on and taking the key, and
// reports what happened: a VO key's through voKey (pressed twice through
// voKeyAgain), a Quick Nav key's as Quick Nav runs it, the commands
// with no key as the Commands menu runs them.
func voRunCommand(a *announcer, c voCommand) (*string, error) {
	if c.key == "" {
		if s, ok := voRunKeyless(a, c.desc); ok {
			return &s, nil
		}
		return nil, nil
	}
	var msg *string
	var err error
	if parseKey(c.key).vo {
		// A table command runs only on a table cell (VO+R off a table does
		// nothing); the Text row of VO+C / VO+C+C reads the character even
		// on a cell.
		if voTableCommands[c.desc] && !voCursorOnTableKey(a, c.desc) {
			where := "a table cell"
			if c.desc == voOutlineParentDesc {
				where = "a tree item or a treegrid row or cell" // voutline.go
			}
			s := "The VoiceOver cursor isn't on " + where + ": this table command did nothing (" + c.desc + "). " + voHandled
			return &s, nil
		}
		if c.category == "Text" && a.vo != nil {
			a.vo.textCommand = true
			defer func() { a.vo.textCommand = false }()
		}
	}
	_, double := voDoubleOf(c.key)
	switch {
	case voDoubleH(c.key):
		_, msg, err = voOpenCommands(a)
	case !parseKey(c.key).vo:
		_, msg, err = voRunQuickNav(a, c.key) // a Quick Nav command
	case double:
		_, msg, err = voKeyAgain(a, parseKey(c.key), voPresses(c.key)) // its last press
	default:
		// A single press never counts as a second one of an earlier
		// user command on the same key, nor sets one up.
		cur := voCursorOf(a)
		cur.lastKey, cur.repeats = "", 0
		_, msg, err = voKey(a, parseKey(c.key))
		cur.lastKey, cur.repeats = "", 0
	}
	return msg, err
}

// voRunUser runs assignment u's command, pressed as pressed, and reports
// what happened, as voiceOverKey reports it.
func voRunUser(a *announcer, u preset.VoiceOverCommandAssignment, pressed string) (bool, *string, error) {
	c, ok := voCommandNamed(u.Command)
	if !ok {
		msg := fmt.Sprintf("%s is assigned %q in VoiceOver's User command set, which isn't one of its commands: nothing happened, and it reached neither the page nor NVDA.", pressed, u.Command)
		return true, &msg, nil
	}
	msg, err := voRunCommand(a, c)
	if err != nil || msg == nil {
		return true, msg, err
	}
	if voOptionKeyBuiltIn(u) {
		s := fmt.Sprintf("%s is VoiceOver's default Option-key command for %q (it reached neither the page nor NVDA): %s", pressed, u.Command, *msg)
		return true, &s, nil
	}
	s := fmt.Sprintf("%s is the %s for %q in VoiceOver's User command set (it reached neither the page nor NVDA): %s", pressed, voInputNames[u.Input], u.Command, *msg)
	return true, &s, nil
}

// voToggleOptionKeys is VO-Shift-K, "Turn the option to control VoiceOver
// with Option keys on or off" (cpvokys01): Option-key commands on or off for
// the session. Apple prints no words for it (voWords, low confidence).
func voToggleOptionKeys(a *announcer) string {
	a.vo.optionKeys = !a.vo.optionKeys
	var n int
	for _, c := range a.voCommands {
		if c.Input == preset.VoiceOverInputOptionKey {
			n++
		}
	}
	assigned := fmt.Sprintf("the User command set assigns %d of them", n)
	if n == 0 {
		assigned = "the Built-in command set assigns none, and a preset's User command set (VoiceOverCommands) none either"
	}
	if a.vo.optionKeys {
		sayVOOwn(a, voWords["optionKeysOn"])
		return fmt.Sprintf("VoiceOver turned Option-key commands on (the words are low confidence: Apple prints none): in every NVDA mode, an assigned Option-key command %s runs its VoiceOver command and reaches neither the page nor NVDA (%s); VO+Shift+K turns them off.", voOptionSideText(a), assigned)
	}
	sayVOOwn(a, voWords["optionKeysOff"])
	return "VoiceOver turned Option-key commands off: Option keys reach the page and NVDA again."
}

// voUserDoc is the description keyboard help says for key k (chord its two
// arrows, if any) from a's User command set: a VO key's, an Option key's
// while Option-key commands are on, and whether it has one. Quick Nav keys'
// come from voQuickNavDoc.
func voUserDoc(a *announcer, k key, chord string) (string, bool) {
	if k.vo {
		if u, ok := voUserCommand(a, preset.VoiceOverInputKey, k, chord); ok {
			return u.Command, true
		}
		return "", false
	}
	if u, ok := voOptionKeyCommand(a, k, chord); ok {
		return u.Command, true
	}
	return "", false
}

// voUserCategory is the Commands menu's category for a user's input of
// command name: its own command's, a single-key Quick Nav find target's
// being Find.
func voUserCategory(name string) string {
	c, ok := voCommandNamed(name)
	if !ok || c.category == voQuickNavCategory {
		return "Find"
	}
	return c.category
}

// voAllCommandsFor is the Commands menu's list for a (voAllCommands): a
// built-in VO key a user's VO key replaces left out, and a's VO keys and
// Option-key commands added, each under its command's category.
func voAllCommandsFor(a *announcer) []voCommand {
	all := voAllCommands()
	if a == nil || len(a.voCommands) == 0 {
		return all
	}
	all = slices.DeleteFunc(all, func(c voCommand) bool {
		if c.key == "" {
			return false
		}
		if _, double := voDoubleOf(c.key); double {
			return false
		}
		_, ok := voUserCommand(a, preset.VoiceOverInputKey, parseKey(c.key), "")
		return ok
	})
	for _, u := range a.voCommands {
		if u.Input == preset.VoiceOverInputKey || u.Input == preset.VoiceOverInputOptionKey {
			all = append(all, voCommand{key: voUserKeyText(u.Key), category: voUserCategory(u.Command), desc: u.Command})
		}
	}
	return all
}

// voQuickNavCommandsFor is voQuickNavCommands for a: ArrowLeft+ArrowRight's
// as "Left and right arrow keys" has it (voLeftRightCommands), and a's Quick
// Nav keys replacing the built-in commands of their keys, or added, arrows
// while arrows is on, characters while single is.
func voQuickNavCommandsFor(a *announcer, arrows, single bool) []voCommand {
	out := voQuickNavCommands(arrows, single)
	if a == nil {
		return out
	}
	out = voLeftRightCommands(a, out)
	for _, u := range a.voCommands {
		if u.Input != preset.VoiceOverInputQuickNav {
			continue
		}
		s := voUserKeyText(u.Key)
		k, chord := parseKey(s), arrowChord(s)
		if arrow := chord != "" || slices.Contains(voArrowNames, k.base); arrow && !arrows || !arrow && !single {
			continue
		}
		out = slices.DeleteFunc(out, func(c voCommand) bool {
			return voUserMatches(u, parseKey(c.key), arrowChord(c.key))
		})
		out = append(out, voCommand{key: s, category: voQuickNavCategory, desc: u.Command})
	}
	return out
}

// voiceOverUserGesture makes gesture g with modifier mod held, a Trackpad
// input of the User command set: with Trackpad Commander on, it runs the
// command the set assigns it, as voiceOverGesture runs a standard gesture's,
// and reports what happened. It reaches neither NVDA nor the page.
func voiceOverUserGesture(b *Browser, g action.VOGestureName, mod action.VOGestureModifier) (*string, error) {
	msg := func(s string) (*string, error) { return &s, nil }
	if err := action.ValidateVOGestureModifier(g, mod); err != nil {
		return nil, err
	}
	if _, ok := voTrackpadCommands[g]; !ok {
		return nil, fmt.Errorf("unknown VoiceOver gesture %q", g)
	}
	name := preset.VoiceOverTrackpadInput(mod, g)
	a := b.announcer
	if a == nil {
		return msg("VoiceOver isn't running in this session: the gesture did nothing, and it reached neither NVDA nor the page.")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	open := a.vo != nil && a.vo.menu != nil
	if !open {
		processLocked(a) // where focus is now, and NVDA's mode
	}
	if a.cdp == nil || (open && a.page.URL() != a.vo.menu.url) {
		if open {
			a.vo.menu = nil // it closed with its page
		}
		if a.cdp == nil {
			return msg("VoiceOver has no page: the gesture did nothing.")
		}
	}
	if a.vo == nil || !a.vo.trackpad {
		return msg(fmt.Sprintf("VoiceOver's Trackpad Commander is off: the gesture did nothing (the %s gesture, VO with a two-finger rotate clockwise, turns it on), and it reached neither NVDA nor the page.", action.VOGestureVORotateClockwise))
	}
	// VoiceOver's menus, Find field, custom label field, keyboard help and
	// scrolling take only the scrub, as a standard gesture's.
	if open || a.vo.findOpen || a.vo.labelOpen || a.vo.keyHelp || a.vo.scrolling {
		return msg("VoiceOver's menu, Find field, custom label field, keyboard help or scrolling has the keys: the gesture isn't simulated there, and nothing happened (twoFingerScrub, Escape, closes it).")
	}
	u, ok := voUserGesture(a, mod, g)
	if !ok && g == action.VOGestureDrag && mod == action.VOGestureModifierCommand {
		// Apple's table: "Press Command while dragging your finger around
		// on the trackpad in a text field or while interacting with a text
		// element" changes the granularity (word, line, sentence or
		// paragraph) VoiceOver reads text by: on the text field or text
		// element (a static text or paragraph) the VoiceOver cursor is on,
		// interacting with it or not, the next of voGranularities, kept on
		// that item for the flicks right / left (voCursor.gran,
		// vocontrol.go). Apple prints no words for it: the unit's name is
		// said (low confidence).
		cur := voCursorOf(a)
		if cur.window == nil {
			t, n, err := voCursorItem(a)
			if err != nil {
				return nil, err
			}
			if field, ok := voGranularityText(a, t, n); n >= 0 && ok {
				a.hint = nil
				voTakeKey(a)
				id := t.nodes[n].id
				g, set := voGranOf(cur, id)
				if !set {
					voClearGran(cur)
				}
				cur.gran, cur.granItem = (g+1)%len(voGranularities), id
				unit := voTextUnits[voGranularities[cur.gran]]
				sayVOOwn(a, voWords[voGranularityWords[voGranularities[cur.gran]]])
				if cur.control != "" && cur.control == id {
					return msg(fmt.Sprintf("Trackpad Commander, %s (change the granularity with which VoiceOver reads text): VoiceOver reads the text field by %s now: flickRight / flickLeft read the next / previous %s from its position in the text (the VO arrows on the keyboard still read by word and line). It reached neither NVDA nor the page.", name, unit, unit))
				}
				what, from := "text element (its paragraph's text)", "from the item's own start in it"
				if field {
					what, from = "text field", "from the caret when the field is focused, else from the start of its text"
				}
				return msg(fmt.Sprintf("Trackpad Commander, %s (change the granularity with which VoiceOver reads text): VoiceOver reads the %s under its cursor by %s now, without interacting: flickRight / flickLeft read the next / previous %s of its text from VoiceOver's position in it (%s; the cursor stays on the item), until the cursor leaves the item, which moves it by item again (the VO arrows on the keyboard still move by item). It reached neither NVDA nor the page.", name, what, unit, unit, from))
			}
		}
		return msg(fmt.Sprintf("Trackpad Commander, %s: VoiceOver changes the reading granularity (word, line, sentence or paragraph) with this gesture in a text field or while interacting with a text element, but the VoiceOver cursor isn't on a text field or text element (a static text or paragraph): nothing happened, nothing was said, and it reached neither NVDA nor the page.", name))
	}
	if !ok {
		return msg(fmt.Sprintf("Trackpad Commander, %s: VoiceOver has no command for this gesture with %s (a standard gesture takes no modifier; a preset's User command set, VoiceOverCommands, can assign one): nothing happened, and it reached neither NVDA nor the page.", name, mod))
	}
	a.hint = nil
	voTakeKey(a)
	_, res, err := voRunUser(a, u, name)
	if err != nil || res == nil {
		return res, err
	}
	s := "Trackpad Commander, " + *res
	return &s, nil
}
