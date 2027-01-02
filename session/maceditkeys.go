package session

import (
	"strings"

	"github.com/mxschmitt/playwright-go"
)

// The Mac's text editing keys, for the VoiceOver user (VoiceOver runs on
// macOS, with Chrome): in an editable element, macOS's key bindings
// (NSStandardKeyBindingResponding) turn Option and Command with an arrow
// or Delete into editing commands, which Chromium runs as the keydown's
// default action (Apple's Mac keyboard shortcuts,
// support.apple.com/en-us/102650):
//
//   - Option+ArrowLeft / ArrowRight: to the beginning of the previous word,
//     the end of the next (moveWordLeft:, moveWordRight:); with Shift, the
//     selection extended so (…AndModifySelection:);
//   - Command+ArrowLeft / ArrowRight: to the beginning / end of the line
//     (moveToLeftEndOfLine:, moveToRightEndOfLine:);
//   - Command+ArrowUp / ArrowDown: to the beginning / end of the document
//     (moveToBeginningOfDocument:, moveToEndOfDocument:); Shift+Command
//     with an arrow selects to there;
//   - Option+ArrowUp / ArrowDown: to the beginning / end of the paragraph
//     (moveBackward: + moveToBeginningOfParagraph:, moveForward: +
//     moveToEndOfParagraph:); with Shift, the selection extended so
//     (moveParagraph…AndModifySelection:);
//   - Option+Backspace: the word left of the caret deleted
//     (deleteWordBackward:); Option+Delete: the word right of it
//     (deleteWordForward:); Command+Backspace: the text to the line's start
//     (deleteToBeginningOfLine:);
//   - Command+A: all of it selected (selectAll:);
//   - Command+Z, Shift+Command+Z, Command+X, Command+C, Command+V: the Edit
//     menu's key equivalents, undo:, redo:, cut:, copy: and paste:, which
//     Chrome (RenderWidgetHostViewMacEditCommandHelper) runs as
//     WebContents::Undo, Redo, Cut, Copy and Paste on the focused frame once
//     the page's keydown didn't cancel the key (performKeyEquivalent:). Cut,
//     Copy and Paste fire the page's trusted cut, copy and paste events, which
//     it can cancel, with Chrome's clipboard (the session's: the announcer
//     records what is copied, writeClipboard writes NVDA's). Copy acts outside
//     an editable element too, on the page's selection (macPageCommand).
//
// Playwright sends these commands with the key (CDP's
// Input.dispatchKeyEvent commands field) only on a Mac host, from its
// macEditingCommands table, which the names here follow; elsewhere
// Chromium has no binding for them, and Option isn't a key name Playwright
// knows. So pressOnPage sends them itself on every host, in an editable
// element (an input, a textarea or a contenteditable: keydownSeen's), as
// the key's commands: a page keydown calling preventDefault still cancels
// the edit. Outside one the key is pressed as before (Command+ArrowLeft is
// Chrome's back, see browserkeys.go). VoiceOver echoes them as it does the
// other caret keys (voiceover_editing.go). NVDA has no Option or Command
// key (it runs on Windows): it neither echoes them nor reports the
// selection they change (pressInField).

// macEditingCommands are the Chromium editing commands macOS's key bindings
// give k in an editable element, none for no binding (Playwright's
// macEditingCommands): Option (not Alt: that stays Chrome's Windows keys) or
// Command (Meta) with an arrow, Backspace or Delete, Command+A, and the Edit
// menu's Command+Z, Shift+Command+Z, Command+X, Command+C and Command+V.
func macEditingCommands(k key) []string {
	if k.ctrl || k.nvda || k.vo || k.fn || k.numLock {
		return nil
	}
	command := k.meta || k.cmd
	sel := ""
	if k.shift {
		sel = "AndModifySelection"
	}
	switch {
	case command && !k.alt:
		switch k.base {
		case "ArrowLeft":
			return []string{"MoveToLeftEndOfLine" + sel}
		case "ArrowRight":
			return []string{"MoveToRightEndOfLine" + sel}
		case "ArrowUp":
			return []string{"MoveToBeginningOfDocument" + sel}
		case "ArrowDown":
			return []string{"MoveToEndOfDocument" + sel}
		case "Backspace":
			return []string{"DeleteToBeginningOfLine"}
		case "a", "KeyA":
			if !k.shift {
				return []string{"SelectAll"}
			}
		case "z", "Z", "KeyZ":
			if k.shift {
				return []string{"Redo"}
			}
			return []string{"Undo"}
		}
		if !k.shift {
			switch k.base {
			case "x", "X", "KeyX":
				return []string{"Cut"}
			case "c", "C", "KeyC":
				return []string{"Copy"}
			case "v", "V", "KeyV":
				return []string{"Paste"}
			}
		}
	case k.option && !command:
		switch k.base {
		case "ArrowLeft":
			return []string{"MoveWordLeft" + sel}
		case "ArrowRight":
			return []string{"MoveWordRight" + sel}
		case "ArrowUp":
			if k.shift {
				return []string{"MoveParagraphBackwardAndModifySelection"}
			}
			return []string{"MoveBackward", "MoveToBeginningOfParagraph"}
		case "ArrowDown":
			if k.shift {
				return []string{"MoveParagraphForwardAndModifySelection"}
			}
			return []string{"MoveForward", "MoveToEndOfParagraph"}
		case "Backspace":
			return []string{"DeleteWordBackward"}
		case "Delete":
			return []string{"DeleteWordForward"}
		}
	}
	return nil
}

// macEditingCommand is the first of k's macEditingCommands, "" for none.
func macEditingCommand(k key) string {
	if c := macEditingCommands(k); len(c) > 0 {
		return c[0]
	}
	return ""
}

// macLineArrival reports whether k is a Mac move to a document's or a
// paragraph's start or end (Command or Option with ArrowUp / ArrowDown):
// VoiceOver reads the line arrived on when it is another line.
func macLineArrival(k key) bool {
	for _, c := range macEditingCommands(k) {
		if strings.Contains(c, "Document") || strings.Contains(c, "Paragraph") {
			return true
		}
	}
	return false
}

// optionAsAlt is key s with the Mac's Option modifier (Option, Opt) named
// Alt, the same physical key, a name Playwright knows; Option pressed alone
// is Alt too. A side's Option or Alt (RightOption, LeftOpt, AltRight,
// RightAlt) is Playwright's AltRight (code AltRight, location 2) or AltLeft
// (location 1); a bare Alt or Option stays Alt, Playwright's left key.
func optionAsAlt(s string) string {
	if strings.EqualFold(s, "option") || strings.EqualFold(s, "opt") {
		return "Alt"
	}
	if side := optionSide(s); side != "" {
		return side
	}
	parts := splitKeyParts(s)
	for i, m := range parts[:len(parts)-1] {
		if strings.EqualFold(m, "option") || strings.EqualFold(m, "opt") {
			parts[i] = "Alt"
		} else if side := altSide(m); side != "" {
			parts[i] = side
		}
	}
	return strings.Join(parts, "+")
}

// altSide is modifier m's side as Playwright's key name, "AltRight" for the
// right Option or Alt key (RightOption, RightOpt, OptionRight, AltRight,
// RightAlt), "AltLeft" for the left one's names, "" for any other key (a
// bare Alt or Option included).
func altSide(m string) string {
	switch strings.ToLower(m) {
	case "rightoption", "rightopt", "optionright", "altright", "rightalt":
		return "AltRight"
	case "leftoption", "leftopt", "optionleft", "altleft", "leftalt":
		return "AltLeft"
	}
	return ""
}

// optionSide is altSide for a side's Option key by its Option name
// (RightOption, LeftOpt), "" for its Alt names and any other key: pressed
// alone, an Alt name is the key Playwright names, as before.
func optionSide(s string) string {
	if strings.Contains(strings.ToLower(s), "opt") {
		return altSide(s)
	}
	return ""
}

// pressOnPage presses key on page: a Mac editing key in an editable element
// with its macOS editing command (see the file comment), anything else
// through Playwright's keyboard.
func pressOnPage(page playwright.Page, key string) error {
	if cmds := macEditingCommands(parseKey(key)); len(cmds) > 0 && (macPageCommand(cmds) || focusedEditable(page)) {
		return pressWithCommand(page, key, cmds)
	}
	return page.Keyboard().Press(optionAsAlt(key))
}

// macPageCommand reports whether cmds, a Mac editing key's commands, act
// outside an editable element too: Command+C's Copy (the Edit menu's copy:,
// WebContents::Copy) copies the page's selection wherever focus is.
func macPageCommand(cmds []string) bool {
	return len(cmds) == 1 && cmds[0] == "Copy"
}

// macPaste reports whether k is Command+V, the Edit menu's paste:.
func macPaste(k key) bool {
	return macEditingCommand(k) == "Paste"
}

// macEditKeyEdits reports whether k is one of the Edit menu's keys that
// change a field's text: Command+Z (Undo), Shift+Command+Z (Redo),
// Command+X (Cut) and Command+V (Paste). Command+C (Copy) changes nothing.
func macEditKeyEdits(k key) bool {
	switch macEditingCommand(k) {
	case "Undo", "Redo", "Cut", "Paste":
		return true
	}
	return false
}

// focusedEditable reports whether the element focus is in is editable: an
// input, a textarea or a contenteditable, as armKeydownScript tells them. It
// is found once, from the main frame, walking into same-origin frames; only
// when focus is in a frame the script can't enter (cross-origin) are the
// other frames asked.
func focusedEditable(page playwright.Page) bool {
	v, err := page.MainFrame().Evaluate(focusedEditableScript)
	if err != nil {
		return false
	}
	switch s, _ := v.(string); s {
	case "yes":
		return true
	case "cross":
		for _, f := range page.Frames() {
			if f == page.MainFrame() {
				continue
			}
			if r, err := f.Evaluate(focusedEditableScript); err == nil && r == "yes" {
				return true
			}
		}
	}
	return false
}

const focusedEditableScript = `() => {
	  if (!document.hasFocus()) return 'no';
	  let doc = document;
	  for (;;) {
	    let t = doc.activeElement;
	    while (t && t.shadowRoot && t.shadowRoot.activeElement) t = t.shadowRoot.activeElement;
	    if (t && (t.tagName === 'IFRAME' || t.tagName === 'FRAME')) {
	      if (!t.contentDocument) return 'cross';
	      doc = t.contentDocument;
	      continue;
	    }
	    return !!t && (!!t.isContentEditable || !!(t.matches && t.matches('input, textarea'))) ? 'yes' : 'no';
	  }
	}`

// keyEventInfo is a key's CDP Input.dispatchKeyEvent description: its key,
// code and Windows virtual key code (Playwright's US layout), and for a
// modifier its bit in the modifiers mask.
type keyEventInfo struct {
	key, code string
	vk, bit   int
}

var macModifierKeys = map[string]keyEventInfo{
	"alt":       {"Alt", "AltLeft", 18, 1},
	"altright":  {"Alt", "AltRight", 18, 1},
	"meta":      {"Meta", "MetaLeft", 91, 4},
	"metaright": {"Meta", "MetaRight", 92, 4},
	"shift":     {"Shift", "ShiftLeft", 16, 8},
}

var macEditingKeys = map[string]keyEventInfo{
	"ArrowLeft":  {"ArrowLeft", "ArrowLeft", 37, 0},
	"ArrowUp":    {"ArrowUp", "ArrowUp", 38, 0},
	"ArrowRight": {"ArrowRight", "ArrowRight", 39, 0},
	"ArrowDown":  {"ArrowDown", "ArrowDown", 40, 0},
	"Backspace":  {"Backspace", "Backspace", 8, 0},
	"Delete":     {"Delete", "Delete", 46, 0},
	"a":          {"a", "KeyA", 65, 0},
	"A":          {"a", "KeyA", 65, 0},
	"KeyA":       {"a", "KeyA", 65, 0},
	"c":          {"c", "KeyC", 67, 0},
	"C":          {"c", "KeyC", 67, 0},
	"KeyC":       {"c", "KeyC", 67, 0},
	"v":          {"v", "KeyV", 86, 0},
	"V":          {"v", "KeyV", 86, 0},
	"KeyV":       {"v", "KeyV", 86, 0},
	"x":          {"x", "KeyX", 88, 0},
	"X":          {"x", "KeyX", 88, 0},
	"KeyX":       {"x", "KeyX", 88, 0},
	"z":          {"z", "KeyZ", 90, 0},
	"Z":          {"z", "KeyZ", 90, 0},
	"KeyZ":       {"z", "KeyZ", 90, 0},
}

// pressWithCommand presses key on page as Playwright's keyboard does (its
// modifiers down in the order written, the key down and up, the modifiers
// up), the key's keydown carrying editing commands cmds, which Chromium runs
// unless the page cancels the keydown. No text is typed: with Command or
// Option the key types nothing.
func pressWithCommand(page playwright.Page, key string, cmds []string) error {
	parts := splitKeyParts(key)
	base, ok := macEditingKeys[parts[len(parts)-1]]
	if !ok {
		return page.Keyboard().Press(optionAsAlt(key))
	}
	var mods []keyEventInfo
	for _, m := range parts[:len(parts)-1] {
		name := strings.ToLower(m)
		switch name {
		case "option", "opt":
			name = "alt"
		case "metaleft":
			name = "meta"
		}
		switch metaSide(m) {
		case "MetaRight":
			name = "metaright"
		case "Meta":
			name = "meta"
		}
		switch altSide(m) {
		case "AltRight":
			name = "altright"
		case "AltLeft":
			name = "alt"
		}
		if info, ok := macModifierKeys[name]; ok {
			mods = append(mods, info)
		}
	}
	cdp, err := page.Context().NewCDPSession(page)
	if err != nil {
		return err
	}
	defer cdp.Detach() //nolint:errcheck
	mask := 0
	send := func(typ string, k keyEventInfo, commands []string) error {
		params := map[string]any{
			"type":                  typ,
			"modifiers":             mask,
			"key":                   k.key,
			"code":                  k.code,
			"windowsVirtualKeyCode": k.vk,
		}
		if k.bit != 0 {
			params["location"] = 1 // the left one, as Playwright's
			if k.code == "AltRight" || k.code == "MetaRight" {
				params["location"] = 2 // RightOption+, AltRight+, RightCommand+, MetaRight+
			}
		}
		if len(commands) > 0 {
			params["commands"] = commands
		}
		_, err := cdp.Send("Input.dispatchKeyEvent", params)
		return err
	}
	for _, m := range mods {
		mask |= m.bit
		if err := send("rawKeyDown", m, nil); err != nil {
			return err
		}
	}
	if err := send("rawKeyDown", base, cmds); err != nil {
		return err
	}
	if err := send("keyUp", base, nil); err != nil {
		return err
	}
	for i := len(mods) - 1; i >= 0; i-- {
		mask &^= mods[i].bit
		if err := send("keyUp", mods[i], nil); err != nil {
			return err
		}
	}
	return nil
}
